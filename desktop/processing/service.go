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
	"github.com/amirali4602/ACDownloader/internal/recording"
)

var (
	ErrUnavailable          = errors.New("desktop processing is unavailable")
	ErrAcquisitionPending   = errors.New("recording acquisition has not succeeded")
	ErrProcessingRunning    = errors.New("recording processing is already running")
	ErrProcessingNotRunning = errors.New("recording processing is not running")
	ErrInvalidOutputName    = errors.New("enter a valid MP4 file name")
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

// InspectionView is the deliberately narrow frontend projection of the shared
// inspection report. Raw XML observations and correlation payloads stay in Go.
type InspectionView struct {
	SchemaVersion    int                             `json:"schema_version"`
	Manifest         recording.Manifest              `json:"manifest"`
	XMLEvidenceCount int                             `json:"xml_evidence_count"`
	Media            []recording.InspectedMediaAsset `json:"media_inspections"`
	Plan             *recording.ProcessingPlan       `json:"processing_plan,omitempty"`
	Diagnostics      []app.InspectionDiagnostic      `json:"diagnostics"`
}

type Service struct {
	store        JobStore
	inspector    Inspector
	validator    Validator
	publisher    Publisher
	outputDir    string
	now          func() time.Time
	mu           sync.Mutex
	active       map[string]context.CancelFunc
	shuttingDown bool
	wg           sync.WaitGroup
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

// InspectRecording is read-only. Reports contain recording-relative asset paths;
// the persisted absolute asset directory is never returned to the frontend.
func (s *Service) InspectRecording(jobID string) (InspectionView, error) {
	if s == nil || s.store == nil || s.inspector == nil {
		return InspectionView{}, ErrUnavailable
	}
	job, err := s.loadReadyJob(jobID)
	if err != nil {
		return InspectionView{}, err
	}
	report, err := s.inspector.Inspect(context.Background(), app.InspectRequest{Directory: job.AssetDir})
	if err != nil {
		return InspectionView{}, err
	}
	return InspectionView{
		SchemaVersion:    report.SchemaVersion,
		Manifest:         report.Manifest,
		XMLEvidenceCount: len(report.XMLEvidence),
		Media:            report.Media,
		Plan:             report.Plan,
		Diagnostics:      report.Diagnostics,
	}, nil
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

// PublishMP4 writes a validated byte-preserving copy under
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
	if s.shuttingDown {
		s.mu.Unlock()
		return app.PublishReport{}, ErrUnavailable
	}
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
		// A running state without an in-process active operation is an interrupted
		// publication from a previous app lifetime. Persist that fact before retry.
		if err := job.Transition(jobs.StageProcessing, jobs.StatusFailed, "interrupted", s.now()); err != nil {
			return app.PublishReport{}, ErrUnavailable
		}
		if err := s.store.Save(context.Background(), job); err != nil {
			return app.PublishReport{}, ErrUnavailable
		}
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
		_ = s.finish(job, jobs.StatusFailed, "processing_failed")
		return app.PublishReport{}, ErrUnavailable
	}
	report, publishErr := s.publisher.PublishMP4(ctx, app.PublishRequest{
		Directory: job.AssetDir, CandidatePath: candidatePath,
		Destination: filepath.Join(destinationDir, name), Expectation: expectation, Overwrite: overwrite,
	})
	switch {
	case errors.Is(publishErr, context.Canceled), errors.Is(publishErr, context.DeadlineExceeded):
		if finishErr := s.finish(job, jobs.StatusCancelled, ""); finishErr != nil {
			return app.PublishReport{}, ErrUnavailable
		}
		return report, publishErr
	case publishErr != nil:
		_ = s.finish(job, jobs.StatusFailed, "processing_failed")
		return app.PublishReport{}, ErrUnavailable
	case len(report.Diagnostics) != 0:
		if finishErr := s.finish(job, jobs.StatusFailed, "processing_failed"); finishErr != nil {
			return app.PublishReport{}, ErrUnavailable
		}
		return report, nil
	default:
		if finishErr := s.finish(job, jobs.StatusSucceeded, ""); finishErr != nil {
			return app.PublishReport{}, ErrUnavailable
		}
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
		return ErrProcessingNotRunning
	}
	cancel()
	return nil
}

func (s *Service) Shutdown() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.shuttingDown = true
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

func (s *Service) finish(job jobs.Job, status jobs.Status, errorCode string) error {
	if err := job.Transition(jobs.StageProcessing, status, errorCode, s.now()); err != nil {
		return err
	}
	return s.store.Save(context.Background(), job)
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

const valueInvalidChars = "<>:\"/\\\\|?*"
