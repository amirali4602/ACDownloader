package acquisition

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/amirali4602/ACDownloader/desktop/history"
	"github.com/amirali4602/ACDownloader/internal/app"
	"github.com/amirali4602/ACDownloader/internal/downloader"
	"github.com/amirali4602/ACDownloader/internal/jobs"
)

type fakeRunner struct {
	entered chan app.DownloadRequest
}

func (f *fakeRunner) DownloadBatch(ctx context.Context, request app.DownloadRequest) (app.DownloadBatchResult, error) {
	if request.OnJobStarted != nil && len(request.JobIDs) > 0 {
		request.OnJobStarted(0, request.JobIDs[0])
	}
	if request.ProgressFor != nil {
		request.ProgressFor(0, request.URLs[0])(512, 1024)
	}
	f.entered <- request
	<-ctx.Done()
	return app.DownloadBatchResult{}, ctx.Err()
}

type memoryStore struct {
	mu    sync.Mutex
	items map[string]jobs.Job
}

func (s *memoryStore) Save(_ context.Context, job jobs.Job) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.items == nil {
		s.items = make(map[string]jobs.Job)
	}
	s.items[job.ID] = job
	return nil
}

type fakeHistory struct{}

func (fakeHistory) ListJobs() ([]history.JobSummary, error) { return nil, nil }
func (fakeHistory) GetJob(id string) (history.JobDetails, error) {
	now := time.Now().UTC()
	return history.JobDetails{
		ID:          id, Name:        "Recording",
		Acquisition: history.StageView{Status: string(jobs.StatusRunning), UpdatedAt: now},
		Processing:  history.StageView{Status: string(jobs.StatusPending), UpdatedAt: now},
		CreatedAt:   now, UpdatedAt:   now,
	}, nil
}

type emittedEvent struct {
	name string
	data any
}

type memoryEvents struct {
	mu    sync.Mutex
	items []emittedEvent
}

func (e *memoryEvents) Emit(name string, data ...any) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	var value any
	if len(data) > 0 {
		value = data[0]
	}
	e.items = append(e.items, emittedEvent{name: name, data: value})
	return false
}

func (e *memoryEvents) snapshot() []emittedEvent {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]emittedEvent(nil), e.items...)
}

func TestStartDownloadPersistsSanitizedJobAndSupportsCancellation(t *testing.T) {
	runner := &fakeRunner{entered: make(chan app.DownloadRequest, 1)}
	store := &memoryStore{}
	events := &memoryEvents{}
	outputRoot := t.TempDir()
	service, err := NewService(runner, store, fakeHistory{}, events, outputRoot)
	if err != nil {
		t.Fatal(err)
	}

	summary, err := service.StartDownload("https://connect.example.com/recording-123/?session=TOP_SECRET")
	if err != nil {
		t.Fatal(err)
	}
	if summary.AcquisitionStatus != string(jobs.StatusRunning) {
		t.Fatalf("initial acquisition status = %q, want running after persisted start", summary.AcquisitionStatus)
	}

	store.mu.Lock()
	persisted, ok := store.items[summary.ID]
	store.mu.Unlock()
	if !ok {
		t.Fatal("job was not persisted before StartDownload returned")
	}
	if strings.Contains(persisted.RecordingURL, "TOP_SECRET") || strings.Contains(persisted.RecordingURL, "?") {
		t.Fatalf("persisted URL contains credentials or query: %q", persisted.RecordingURL)
	}

	var request app.DownloadRequest
	select {
	case request = <-runner.entered:
	case <-time.After(time.Second):
		t.Fatal("download runner was not started")
	}
	if len(request.JobIDs) != 1 || request.JobIDs[0] != summary.ID {
		t.Fatalf("runner job IDs = %#v, want the persisted job ID", request.JobIDs)
	}
	if len(request.URLs) != 1 || !strings.Contains(request.URLs[0], "TOP_SECRET") {
		t.Fatal("raw URL was not passed to the downloader for this in-memory request")
	}
	if filepath.Base(request.Options.OutputDir) != summary.ID {
		t.Fatalf("download output directory = %q, want per-job directory ending in %q", request.Options.OutputDir, summary.ID)
	}

	if err := service.StartDownload("https://connect.example.com/recording-123/?session=OTHER_SECRET"); !errors.Is(err, ErrDownloadAlreadyRunning) {
		t.Fatalf("duplicate active URL error = %v, want ErrDownloadAlreadyRunning", err)
	}

	progressSnapshot := service.GetProgress(summary.ID)
	if progressSnapshot == nil || progressSnapshot.DownloadedBytes != 512 || progressSnapshot.TotalBytes != 1024 || !progressSnapshot.TotalKnown {
		t.Fatalf("unexpected progress snapshot: %#v", progressSnapshot)
	}

	if err := service.CancelDownload(summary.ID); err != nil {
		t.Fatalf("CancelDownload: %v", err)
	}
	service.Shutdown()

	if progressSnapshot := service.GetProgress(summary.ID); progressSnapshot != nil {
		t.Fatalf("completed job retained progress snapshot: %#v", progressSnapshot)
	}

	foundProgress := false
	for _, event := range events.snapshot() {
		if strings.Contains(fmt.Sprintf("%#v", event.data), "TOP_SECRET") || strings.Contains(fmt.Sprintf("%#v", event.data), "OTHER_SECRET") {
			t.Fatalf("event leaked a recording URL credential: %#v", event.data)
		}
		if event.name != EventDownloadProgress {
			continue
		}
		progress, ok := event.data.(Progress)
		if !ok {
			t.Fatalf("progress event payload type = %T", event.data)
		}
		if progress.JobID != summary.ID || progress.DownloadedBytes != 512 || progress.TotalBytes != 1024 || !progress.TotalKnown {
			t.Fatalf("unexpected progress payload: %#v", progress)
		}
		foundProgress = true
	}
	if !foundProgress {
		t.Fatal("expected a download progress event")
	}
}

func TestStartDownloadRejectsInvalidURL(t *testing.T) {
	runner := &fakeRunner{entered: make(chan app.DownloadRequest, 1)}
	service, err := NewService(runner, &memoryStore{}, fakeHistory{}, &memoryEvents{}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.StartDownload("not a URL"); !errors.Is(err, ErrInvalidRecordingURL) {
		t.Fatalf("StartDownload error = %v, want ErrInvalidRecordingURL", err)
	}
	service.Shutdown()
}

func TestShutdownCancelsActiveDownload(t *testing.T) {
	runner := &fakeRunner{entered: make(chan app.DownloadRequest, 1)}
	service, err := NewService(runner, &memoryStore{}, fakeHistory{}, &memoryEvents{}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	summary, err := service.StartDownload("https://connect.example.com/shutdown-test/")
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-runner.entered:
	case <-time.After(time.Second):
		t.Fatal("download runner was not started")
	}

	done := make(chan struct{})
	go func() {
		service.Shutdown()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Shutdown did not cancel and wait for the active download")
	}
	if err := service.CancelDownload(summary.ID); !errors.Is(err, ErrDownloadNotRunning) {
		t.Fatalf("CancelDownload after shutdown = %v, want ErrDownloadNotRunning", err)
	}
}

type blockingDownloader struct {
	started chan struct{}
}

func (d *blockingDownloader) Download(ctx context.Context, _ string, _ downloader.Options) (downloader.Result, error) {
	close(d.started)
	<-ctx.Done()
	return downloader.Result{}, ctx.Err()
}

func TestCancellationPersistsThroughSharedTrackedDownloadService(t *testing.T) {
	store, err := jobs.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	historyReader, err := app.NewJobHistoryService(store)
	if err != nil {
		t.Fatal(err)
	}
	historyService := history.NewService(historyReader)
	downloaderFake := &blockingDownloader{started: make(chan struct{})}
	downloadService, err := app.NewTrackedDownloadService(downloaderFake, store, nil)
	if err != nil {
		t.Fatal(err)
	}
	service, err := NewService(downloadService, store, historyService, &memoryEvents{}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	summary, err := service.StartDownload("https://connect.example.com/persist-cancel-test/")
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-downloaderFake.started:
	case <-time.After(time.Second):
		t.Fatal("shared downloader did not start")
	}
	if err := service.CancelDownload(summary.ID); err != nil {
		t.Fatalf("CancelDownload: %v", err)
	}
	service.Shutdown()

	details, err := historyService.GetJob(summary.ID)
	if err != nil {
		t.Fatal(err)
	}
	if details.Acquisition.Status != string(jobs.StatusCancelled) {
		t.Fatalf("acquisition status = %q, want cancelled", details.Acquisition.Status)
	}
	if details.Processing.Status != string(jobs.StatusPending) {
		t.Fatalf("processing status = %q, want pending", details.Processing.Status)
	}
}

func TestDesktopAcquisitionCapsConcurrentJobs(t *testing.T) {
	runner := &fakeRunner{entered: make(chan app.DownloadRequest, 2)}
	service, err := NewService(runner, &memoryStore{}, fakeHistory{}, &memoryEvents{}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.StartDownload("https://connect.example.com/recording-one/"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.StartDownload("https://connect.example.com/recording-two/"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		select {
		case <-runner.entered:
		case <-time.After(time.Second):
			t.Fatal("expected both permitted downloads to start")
		}
	}
	if _, err := service.StartDownload("https://connect.example.com/recording-three/"); !errors.Is(err, ErrTooManyActiveDownloads) {
		t.Fatalf("third active download error = %v, want ErrTooManyActiveDownloads", err)
	}
	service.Shutdown()
}
