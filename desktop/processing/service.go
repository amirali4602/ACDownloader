package processing

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/amirali4602/ACDownloader/internal/app"
	"github.com/amirali4602/ACDownloader/internal/jobs"
	"github.com/amirali4602/ACDownloader/internal/media"
)

var (
	ErrUnavailable        = errors.New("desktop processing is unavailable")
	ErrAcquisitionPending = errors.New("recording acquisition has not succeeded")
	ErrProcessingRunning  = errors.New("recording processing is already running")
	ErrInvalidOutputName  = errors.New("enter a valid MP4 file name")
)

type JobStore interface {
	Load(context.Context, string) (jobs.Job, error)
	Save(context.Context, jobs.Job) error
}

type Inspector interface {
	Inspect(context.Context, app.InspectRequest) (app.InspectionReport, error)
}

type Validator interface {
	Validate(context.Context, app.ValidateRequest) (app.ValidationReport, error)
}

type Publisher interface {
	PublishMP4(context.Context, app.PublishRequest) (app.PublishReport, error)
}

type Service struct {
	store     JobStore
	inspector Inspector
	validator Validator
	publisher Publisher
	outputDir string
	now       func() time.Time

	mu     sync.Mutex
	active map[string]context.CancelFunc
	wg     sync.WaitGroup
}

func NewService(store JobStore, inspector Inspector, validator Validator, publisher Publisher, outputDir string, now func() time.Time) (*Service, error) {
	if store == nil || inspector == nil || validator == nil || publisher == nil || strings.TrimSpace(outputDir) == "" {
		return nil, ErrUnavailable
	}
	if now == nil {
		now = time.Now
	}
	return &Service{
		store: store, inspector: inspector, validator: validator, publisher: publisher,
		outputDir: filepath.Clean(outputDir), now: now, active: make(map[string]context.CancelFunc),
	}, nil
}

// InspectRecording is read-only and returns only the shared application's
// versioned, path-relative inspection report. Absolute job paths stay private.
func (s *Service) InspectRecording(jobID string) (app.InspectionReport, error) {
	if s == nil || s.store == nil || s.inspector == nil {
		return app.InspectionReport{}, ErrUnavailable
	}
	job, err := s.loadReadyJob(jobID)
	if err != nil {
		return app.InspectionReport{}, err
	}
	return s.inspector.Inspect(context.Background(), app.InspectRequest{Directory: job.AssetDir})
}

// ValidateMP4 re-runs the shared inspection/plan gate and validates only the
// single candidate currently authorized by that plan. It never writes files.
func (s *Service) ValidateMP4(jobID, candidatePath string, expectation media.OutputExpectation) (app.ValidationReport, error) {
	if s == nil || s.store == nil || s.validator == nil {
		return app.ValidationReport{}, ErrUnavailable
	}
	job, err := s.loadReadyJob(jobID)
	if err != nil {
		return app.ValidationReport{}, err
	}
	return s.validator.Validate(context.Background(), app.ValidateRequest{
		Directory: job.AssetDir, CandidatePath: candidatePath, Expectation: expectation,
	})
}

// PublishMP4 publishes a byte-preserving, independently validated copy under
// <outputDir>/Published/<jobID>. The caller supplies a file name, never a path.
func (s *Service) PublishMP4(jobID, candidatePath, outputName string, expectation media.OutputExpectation, overwrite bool) (app.PublishReport, error) {
	if s == nil || s.store == nil || s.publisher == nil {
		return app.PublishReport{}, ErrUnavailable
	}
	name, err := safeMP4Name(outputName)
	if err != nil {
		return app.PublishReport{}, err
	}
	job, err := s.loadReadyJob(jobID)
	if err != nil {
		return app.PublishReport{}, err
	}

	s.mu.Lock()
	if _, exists := s.active[jobID]; exists {
		s.mu.Unlock()
		return app.PublishReport{}, ErrProcessingRunning
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.active[jobID] = cancel
	s.wg.Add(1)
	s.mu.Unlock()
	defer func() {
		cancel()
		s.mu.Lock()
		delete(s.active, jobID)
		s.mu.Unlock()
		s.wg.Done()
	}()

	if job.Processing.Status == jobs.StatusRunning {
		return app.PublishReport{}, ErrProcessingRunning
	}
	if job.Processing.Status == jobs.StatusFailed || job.Processing.Status == jobs.StatusCancelled {
		if err := job.Transition(jobs.StageProcessing, jobs.StatusPending, "", s.now()); err != nil {
			return app.PublishReport{}, ErrUnavailable
		}
	}
	if err := job.Transition(jobs.StageProcessing, jobs.StatusRunning, "", s.now()); err != nil {
		return app.PublishReport{}, ErrUnavailable
	}
	if err := s.store.Save(context.Background(), job); err != nil {
		return app.PublishReport{}, ErrUnavailable
	}

	destinationDir := filepath.Join(s.outputDir, "Published", jobID)
	if err := os.MkdirAll(destinationDir, 0o700); err != nil {
		s.finish(job, jobs.StatusFailed, "processing_failed")
		return app.PublishReport{}, ErrUnavailable
	}
	report, publishErr := s.publisher.PublishMP4(ctx, app.PublishRequest{
		Directory: job.AssetDir, CandidatePath: candidatePath,
		Destination: filepath.Join(destinationDir, name), Expectation: expectation, Overwrite: overwrite,
	})
	switch {
	case errors.Is(publishErr, context.Canceled), errors.Is(publishErr, context.DeadlineExceeded):
		s.finish(job, jobs.StatusCancelled, "")
		return report, publishErr
	case publishErr != nil:
		s.finish(job, jobs.StatusFailed, "processing_failed")
		return app.PublishReport{}, ErrUnavailable
	case len(report.Diagnostics) != 0:
		s.finish(job, jobs.StatusFailed, "processing_failed")
		return report, nil
	default:
		s.finish(job, jobs.StatusSucceeded, "")
		return report, nil
	}
}

func (s *Service) CancelProcessing(jobID string) error {
	if s == nil {
		return ErrUnavailable
	}
	s.mu.Lock()
	cancel, ok := s.active[jobID]
	s.mu.Unlock()
	if !ok {
		return ErrProcessingRunning
	}
	cancel()
	return nil
}

func (s *Service) Shutdown() {
	if s == nil {
		return
	}
	s.mu.Lock()
	for _, cancel := range s.active {
		cancel()
	}
	s.mu.Unlock()
	s.wg.Wait()
}

func (s *Service) loadReadyJob(jobID string) (jobs.Job, error) {
	job, err := s.store.Load(context.Background(), jobID)
	if err != nil {
		return jobs.Job{}, ErrUnavailable
	}
	if job.Acquisition.Status != jobs.StatusSucceeded || strings.TrimSpace(job.AssetDir) == "" {
		return jobs.Job{}, ErrAcquisitionPending
	}
	return job, nil
}

func (s *Service) finish(job jobs.Job, status jobs.Status, errorCode string) {
	if err := job.Transition(jobs.StageProcessing, status, errorCode, s.now()); err != nil {
		return
	}
	_ = s.store.Save(context.Background(), job)
}

func safeMP4Name(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || filepath.Base(value) != value || strings.ContainsAny(value, "/\\:") || value == "." || value == ".." {
		return "", ErrInvalidOutputName
	}
	for _, r := range value {
		if unicode.IsControl(r) || strings.ContainsRune(valueInvalidChars, r) {
			return "", ErrInvalidOutputName
		}
	}
	if !strings.EqualFold(filepath.Ext(value), ".mp4") {
		value += ".mp4"
	}
	if len([]rune(value)) > 120 {
		return "", ErrInvalidOutputName
	}
	return value, nil
}

const valueInvalidChars = `<>:"/\\|?*`
