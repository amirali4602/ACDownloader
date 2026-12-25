package acquisition

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"time"

	"github.com/amirali4602/ACDownloader/desktop/history"
	"github.com/amirali4602/ACDownloader/internal/app"
	"github.com/amirali4602/ACDownloader/internal/downloader"
	"github.com/amirali4602/ACDownloader/internal/jobs"
)

var (
	ErrUnavailable             = errors.New("desktop downloads are unavailable")
	ErrInvalidRecordingURL     = errors.New("enter a valid Adobe Connect recording URL")
	ErrDownloadAlreadyRunning  = errors.New("this recording is already downloading")
	ErrDownloadNotRunning      = errors.New("this download is not currently running")
	ErrTooManyActiveDownloads  = errors.New("the desktop download limit has been reached")
)

const (
	EventJobUpdated       = "desktop:job-updated"
	EventDownloadProgress = "desktop:download-progress"
	maxConcurrentDownloads = 2
)

type DownloadRunner interface {
	DownloadBatch(context.Context, app.DownloadRequest) (app.DownloadBatchResult, error)
}

type JobStore interface {
	Save(context.Context, jobs.Job) error
}

type JobHistory interface {
	ListJobs() ([]history.JobSummary, error)
	GetJob(string) (history.JobDetails, error)
}

type EventEmitter interface {
	Emit(string, ...any) bool
}

type Progress struct {
	JobID           string `json:"jobId"`
	DownloadedBytes int64  `json:"downloadedBytes"`
	TotalBytes      int64  `json:"totalBytes"`
	TotalKnown      bool   `json:"totalKnown"`
}

type Service struct {
	downloads DownloadRunner
	store     JobStore
	history   JobHistory
	events    EventEmitter
	outputDir string

	mu           sync.Mutex
	active       map[string]context.CancelFunc
	activeURLs   map[string]string
	progress     map[string]Progress
	shuttingDown bool
	wg           sync.WaitGroup
}

func NewService(downloads DownloadRunner, store JobStore, history JobHistory, events EventEmitter, outputDir string) (*Service, error) {
	if downloads == nil || store == nil || history == nil || events == nil {
		return nil, ErrUnavailable
	}
	if outputDir == "" {
		return nil, errors.New("desktop download output directory is required")
	}
	return &Service{
		downloads:  downloads,
		store:      store,
		history:    history,
		events:     events,
		outputDir:  filepath.Clean(outputDir),
		active:     make(map[string]context.CancelFunc),
		activeURLs: make(map[string]string),
		progress:   make(map[string]Progress),
	}, nil
}

func (s *Service) ListJobs() ([]history.JobSummary, error) {
	if s == nil || s.history == nil {
		return nil, ErrUnavailable
	}
	return s.history.ListJobs()
}

func (s *Service) GetProgress(jobID string) *Progress {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.progress[jobID]
	if !ok {
		return nil
	}
	return &value
}

func (s *Service) GetJob(id string) (history.JobDetails, error) {
	if s == nil || s.history == nil {
		return history.JobDetails{}, ErrUnavailable
	}
	return s.history.GetJob(id)
}

// StartDownload persists a sanitized pending job before starting network work.
// The raw URL is held only in memory for the active request and is never emitted.
func (s *Service) StartDownload(rawURL string) (history.JobSummary, error) {
	if s == nil || s.store == nil || s.downloads == nil {
		return history.JobSummary{}, ErrUnavailable
	}
	job, err := jobs.New(rawURL, "Recording", "", "", time.Now())
	if err != nil {
		return history.JobSummary{}, ErrInvalidRecordingURL
	}

	s.mu.Lock()
	if s.shuttingDown {
		s.mu.Unlock()
		return history.JobSummary{}, ErrUnavailable
	}
	if len(s.active) >= maxConcurrentDownloads {
		s.mu.Unlock()
		return history.JobSummary{}, ErrTooManyActiveDownloads
	}
	if _, exists := s.activeURLs[job.RecordingURL]; exists {
		s.mu.Unlock()
		return history.JobSummary{}, ErrDownloadAlreadyRunning
	}
	if err := s.store.Save(context.Background(), job); err != nil {
		s.mu.Unlock()
		return history.JobSummary{}, ErrUnavailable
	}

	ctx, cancel := context.WithCancel(context.Background())
	s.active[job.ID] = cancel
	s.activeURLs[job.RecordingURL] = job.ID
	s.wg.Add(1)

	summary := history.JobSummary{
		ID:                job.ID, Name:              job.Name,
		AcquisitionStatus: string(job.Acquisition.Status),
		ProcessingStatus:  string(job.Processing.Status),
		CreatedAt:         job.CreatedAt, UpdatedAt:         job.UpdatedAt,
	}
	started := make(chan struct{})
	go s.run(ctx, cancel, job.ID, job.RecordingURL, rawURL, started)
	<-started
	if details, err := s.history.GetJob(job.ID); err == nil {
		summary = history.JobSummary{
			ID:                details.ID, Name:              details.Name,
			AcquisitionStatus: details.Acquisition.Status,
			ProcessingStatus:  details.Processing.Status,
			CreatedAt:         details.CreatedAt, UpdatedAt:         details.UpdatedAt,
		}
	}
	s.mu.Unlock()
	return summary, nil
}

func (s *Service) CancelDownload(jobID string) error {
	if s == nil {
		return ErrUnavailable
	}
	s.mu.Lock()
	cancel, exists := s.active[jobID]
	s.mu.Unlock()
	if !exists {
		return ErrDownloadNotRunning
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

func (s *Service) run(ctx context.Context, cancel context.CancelFunc, jobID, safeURL, rawURL string, started chan<- struct{}) {
	defer s.wg.Done()
	defer cancel()
	var startedOnce sync.Once
	signalStarted := func() { startedOnce.Do(func() { close(started) }) }
	defer func() {
		s.mu.Lock()
		delete(s.active, jobID)
		delete(s.activeURLs, safeURL)
		delete(s.progress, jobID)
		s.mu.Unlock()
	}()

	_, _ = s.downloads.DownloadBatch(ctx, app.DownloadRequest{
		URLs:         []string{rawURL},
		JobIDs:       []string{jobID},
		Concurrency:  1,
		Options:      downloader.Options{OutputDir: filepath.Join(s.outputDir, jobID)},
		OnJobStarted: func(_ int, _ string) { signalStarted() },
		ProgressFor:  func(_ int, _ string) downloader.ProgressCallback {
			lastEmit := time.Time{}
			return func(downloaded, total int64) {
				value := Progress{
					JobID:           jobID,
					DownloadedBytes: downloaded,
					TotalBytes:      total,
					TotalKnown:      total > 0,
				}
				s.mu.Lock()
				s.progress[jobID] = value
				shouldEmit := time.Since(lastEmit) >= 250*time.Millisecond || (total > 0 && downloaded >= total)
				if shouldEmit {
					lastEmit = time.Now()
				}
				s.mu.Unlock()
				if shouldEmit {
					s.events.Emit(EventDownloadProgress, value)
				}
			}
		},
	})
	signalStarted()

	if details, err := s.history.GetJob(jobID); err == nil {
		s.events.Emit(EventJobUpdated, history.JobSummary{
			ID:                details.ID, Name:              details.Name,
			AcquisitionStatus: details.Acquisition.Status,
			ProcessingStatus:  details.Processing.Status,
			CreatedAt:         details.CreatedAt, UpdatedAt:         details.UpdatedAt,
		})
	}
}
