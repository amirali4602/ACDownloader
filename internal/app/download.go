package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/amirali4602/ACDownloader/internal/downloader"
	"github.com/amirali4602/ACDownloader/internal/jobs"
)

var (
	ErrNoDownloadURLs    = errors.New("at least one recording URL is required")
	ErrBatchFailed       = errors.New("one or more recording downloads failed")
	ErrEmptyRecordingURL = errors.New("recording URL must not be empty")
)

// RecordingDownloader is the acquisition capability required by DownloadService.
// It keeps the application layer independent of the concrete downloader.
type RecordingDownloader interface {
	Download(context.Context, string, downloader.Options) (downloader.Result, error)
}

// DownloadService coordinates one or more recording downloads. It performs no
// terminal I/O and does not depend on Cobra.
type DownloadService struct {
	downloader RecordingDownloader
	jobStore   JobPersister
	now        func() time.Time
}

// JobPersister is the persistence boundary required for tracked acquisition.
type JobPersister interface {
	Save(context.Context, jobs.Job) error
	Load(context.Context, string) (jobs.Job, error)
}

// NewDownloadService creates a service backed by the supplied downloader.
func NewDownloadService(d RecordingDownloader) (*DownloadService, error) {
	if d == nil {
		return nil, errors.New("recording downloader is required")
	}
	return &DownloadService{downloader: d}, nil
}

// NewTrackedDownloadService creates a download service that persists acquisition
// lifecycle records before and after each attempted download.
func NewTrackedDownloadService(
	d RecordingDownloader,
	store JobPersister,
	now func() time.Time,
) (*DownloadService, error) {
	if d == nil || store == nil {
		return nil, errors.New("recording downloader and job store are required")
	}
	if now == nil {
		now = time.Now
	}
	return &DownloadService{downloader: d, jobStore: store, now: now}, nil
}

// DownloadRequest describes one batch. URLs are kept in input order in Items.
type DownloadRequest struct {
	URLs        []string
	JobIDs      []string
	Options     downloader.Options
	Concurrency int
	ProgressFor  func(index int, url string) downloader.ProgressCallback
	// OnJobStarted runs after the tracked job has been persisted as running.
	OnJobStarted func(index int, jobID string)
}

// DownloadItemResult preserves the input index and URL alongside its outcome.
type DownloadItemResult struct {
	JobID  string
	Index  int
	URL    string
	Result downloader.Result
	Err    error
}

// DownloadBatchResult contains one outcome for every requested URL.
type DownloadBatchResult struct {
	Items []DownloadItemResult
}

// DownloadBatch runs a bounded batch and returns an aggregate error if any
// recording fails. Cancellation is passed unchanged to each active download;
// items not started after cancellation still receive a result.
func (s *DownloadService) DownloadBatch(
	ctx context.Context,
	request DownloadRequest,
) (DownloadBatchResult, error) {
	if s == nil || s.downloader == nil {
		return DownloadBatchResult{}, errors.New("download service is not initialized")
	}
	if len(request.URLs) == 0 {
		return DownloadBatchResult{}, ErrNoDownloadURLs
	}
	if ctx == nil {
		return DownloadBatchResult{}, errors.New("download context is required")
	}
	workers := request.Concurrency
	if workers <= 0 {
		workers = 1
	}
	if workers > len(request.URLs) {
		workers = len(request.URLs)
	}

	result := DownloadBatchResult{Items: make([]DownloadItemResult, len(request.URLs))}
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for index := range jobs {
				item := DownloadItemResult{Index: index, URL: request.URLs[index]}
				if strings.TrimSpace(item.URL) == "" {
					item.Err = ErrEmptyRecordingURL
				} else if err := ctx.Err(); err != nil {
					item.Err = err
				} else {
					options := request.Options
					if request.ProgressFor != nil {
						options.OnProgress = request.ProgressFor(index, item.URL)
					}
					if s.jobStore != nil {
						var jobID string
						if index < len(request.JobIDs) {
							jobID = request.JobIDs[index]
						}
						item = s.downloadTracked(ctx, item, options, jobID, request.OnJobStarted)
					} else {
						item.Result, item.Err = s.downloader.Download(ctx, item.URL, options)
					}
				}
				result.Items[index] = item
			}
		})
	}

dispatch:
	for index := range request.URLs {
		select {
		case <-ctx.Done():
			for remaining := index; remaining < len(request.URLs); remaining++ {
				result.Items[remaining] = DownloadItemResult{
					Index: remaining, URL: request.URLs[remaining], Err: ctx.Err(),
				}
			}
			break dispatch
		case jobs <- index:
		}
	}
	close(jobs)
	wg.Wait()

	var failures []error
	for _, item := range result.Items {
		if item.Err != nil {
			failures = append(failures, fmt.Errorf("recording %d: %w", item.Index+1, item.Err))
		}
	}
	if len(failures) > 0 {
		return result, errors.Join(append([]error{ErrBatchFailed}, failures...)...)
	}
	return result, nil
}

func (s *DownloadService) downloadTracked(
	ctx context.Context,
	item DownloadItemResult,
	options downloader.Options,
	jobID string,
	onJobStarted func(index int, jobID string),
) DownloadItemResult {
	var job jobs.Job
	var err error
	if jobID == "" {
		job, err = jobs.New(item.URL, "", "", "", s.now())
		if err != nil {
			item.Err = err
			return item
		}
		item.JobID = job.ID
	} else {
		job, err = s.jobStore.Load(context.Background(), jobID)
		if err != nil || job.RecordingURL == "" {
			item.Err = errors.New("could not resume persisted download attempt")
			return item
		}
		candidate, candidateErr := jobs.New(item.URL, "", "", "", s.now())
		if candidateErr != nil || candidate.RecordingURL != job.RecordingURL {
			item.Err = errors.New("download retry URL does not match persisted job")
			return item
		}
		item.JobID = job.ID
		if job.Acquisition.Status == jobs.StatusFailed || job.Acquisition.Status == jobs.StatusCancelled {
			if err := job.Transition(jobs.StageAcquisition, jobs.StatusPending, "", s.now()); err != nil {
				item.Err = err
				return item
			}
		}
		if job.Acquisition.Status != jobs.StatusPending {
			item.Err = errors.New("persisted download job is not retryable")
			return item
		}
	}
	if err := s.jobStore.Save(context.Background(), job); err != nil {
		item.Err = fmt.Errorf("persist pending download job: %w", err)
		return item
	}
	if err := job.Transition(jobs.StageAcquisition, jobs.StatusRunning, "", s.now()); err != nil {
		item.Err = err
		return item
	}
	if err := s.jobStore.Save(context.Background(), job); err != nil {
		item.Err = fmt.Errorf("persist running download job: %w", err)
		return item
	}
	if onJobStarted != nil {
		onJobStarted(item.Index, item.JobID)
	}

	item.Result, item.Err = s.downloader.Download(ctx, item.URL, options)
	if item.Err == nil {
		if strings.TrimSpace(item.Result.Title) != "" {
			job.Name = item.Result.Title
		}
		job.AssetDir = item.Result.RootDir
		job.OutputPath = item.Result.MP4Path
		if err := job.Transition(jobs.StageAcquisition, jobs.StatusSucceeded, "", s.now()); err != nil {
			item.Err = err
		}
	} else if errors.Is(item.Err, context.Canceled) ||
		errors.Is(item.Err, context.DeadlineExceeded) ||
		errors.Is(item.Err, downloader.ErrDirectoryExists) {
		if err := job.Transition(jobs.StageAcquisition, jobs.StatusCancelled, "", s.now()); err != nil {
			item.Err = errors.Join(item.Err, err)
		}
	} else {
		code := "download_failed"
		if jobs.IsTransient(item.Err) {
			code = "transient_failure"
		}
		if err := job.Transition(jobs.StageAcquisition, jobs.StatusFailed, code, s.now()); err != nil {
			item.Err = errors.Join(item.Err, err)
		}
	}
	if err := s.jobStore.Save(context.Background(), job); err != nil {
		item.Err = errors.Join(item.Err, fmt.Errorf("persist final download job state: %w", err))
	}
	return item
}
