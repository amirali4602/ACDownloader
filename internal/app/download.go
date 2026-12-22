package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/amirali4602/ACDownloader/internal/downloader"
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
}

// NewDownloadService creates a service backed by the supplied downloader.
func NewDownloadService(d RecordingDownloader) (*DownloadService, error) {
	if d == nil {
		return nil, errors.New("recording downloader is required")
	}
	return &DownloadService{downloader: d}, nil
}

// DownloadRequest describes one batch. URLs are kept in input order in Results.
type DownloadRequest struct {
	URLs        []string
	Options     downloader.Options
	Concurrency int
	ProgressFor func(index int, url string) downloader.ProgressCallback
}

// DownloadItemResult preserves the input index and URL alongside its outcome.
type DownloadItemResult struct {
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
					item.Result, item.Err = s.downloader.Download(ctx, item.URL, options)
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
