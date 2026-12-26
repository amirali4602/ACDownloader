package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/amirali4602/ACDownloader/internal/jobs"
)

func TestTrackedDownloadPersistsAcquisitionWithoutCompletingProcessing(t *testing.T) {
	store, err := jobs.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fake := &fakeRecordingDownloader{}
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	service, err := NewTrackedDownloadService(fake, store, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.DownloadBatch(context.Background(), DownloadRequest{
		URLs:        []string{"https://example.com/recording?token=secret#fragment"},
		Concurrency: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 1 || result.Items[0].JobID == "" {
		t.Fatalf("missing job identity: %#v", result)
	}
	job, err := store.Load(context.Background(), result.Items[0].JobID)
	if err != nil {
		t.Fatal(err)
	}
	if job.Acquisition.Status != jobs.StatusSucceeded || job.Acquisition.Attempts != 1 {
		t.Fatalf("acquisition state = %#v", job.Acquisition)
	}
	if job.Processing.Status != jobs.StatusPending || job.Processing.Attempts != 0 {
		t.Fatalf("processing stage was incorrectly completed: %#v", job.Processing)
	}
	if job.RecordingURL != "https://example.com/recording" {
		t.Fatalf("unsafe persisted URL: %q", job.RecordingURL)
	}
}

func TestTrackedDownloadPersistsFailureWithStableErrorCode(t *testing.T) {
	store, err := jobs.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fake := &fakeRecordingDownloader{failURL: "https://example.com/fail"}
	service, err := NewTrackedDownloadService(fake, store, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.DownloadBatch(context.Background(), DownloadRequest{
		URLs:        []string{fake.failURL},
		Concurrency: 1,
	})
	if !errors.Is(err, ErrBatchFailed) {
		t.Fatalf("batch error = %v", err)
	}
	job, loadErr := store.Load(context.Background(), result.Items[0].JobID)
	if loadErr != nil {
		t.Fatal(loadErr)
	}
	if job.Acquisition.Status != jobs.StatusFailed || job.Acquisition.LastErrorCode != "download_failed" {
		t.Fatalf("unexpected failure state: %#v", job.Acquisition)
	}
}

func TestTrackedDownloadPersistsCancellation(t *testing.T) {
	store, err := jobs.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fake := &fakeRecordingDownloader{
		block:   make(chan struct{}),
		started: make(chan struct{}, 1),
	}
	service, err := NewTrackedDownloadService(fake, store, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	var result DownloadBatchResult
	go func() {
		result, _ = service.DownloadBatch(ctx, DownloadRequest{
			URLs:        []string{"https://example.com/cancel"},
			Concurrency: 1,
		})
		close(done)
	}()
	<-fake.started
	cancel()
	<-done
	job, err := store.Load(context.Background(), result.Items[0].JobID)
	if err != nil {
		t.Fatal(err)
	}
	if job.Acquisition.Status != jobs.StatusCancelled {
		t.Fatalf("acquisition status = %s, want cancelled", job.Acquisition.Status)
	}
}

type failingJobPersister struct{}

func (failingJobPersister) Save(context.Context, jobs.Job) error {
	return errors.New("synthetic persistence failure")
}

func (failingJobPersister) Load(context.Context, string) (jobs.Job, error) {
	return jobs.Job{}, jobs.ErrJobNotFound
}

func TestTrackedDownloadDoesNotStartWhenInitialPersistenceFails(t *testing.T) {
	fake := &fakeRecordingDownloader{}
	service, err := NewTrackedDownloadService(fake, failingJobPersister{}, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.DownloadBatch(context.Background(), DownloadRequest{
		URLs:        []string{"https://example.com/recording"},
		Concurrency: 1,
	})
	if !errors.Is(err, ErrBatchFailed) {
		t.Fatalf("batch error = %v", err)
	}
	if len(result.Items) != 1 || result.Items[0].Err == nil {
		t.Fatalf("unexpected result: %#v", result)
	}
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if len(fake.calls) != 0 {
		t.Fatalf("download started despite persistence failure: %#v", fake.calls)
	}
}

func TestTrackedDownloadRetryReusesExistingJobID(t *testing.T) {
	store, err := jobs.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	retryURL := "https://example.com/retry"
	fake := &fakeRecordingDownloader{failURL: retryURL}
	service, err := NewTrackedDownloadService(fake, store, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	first, firstErr := service.DownloadBatch(context.Background(), DownloadRequest{
		URLs:        []string{retryURL},
		Concurrency: 1,
	})
	if !errors.Is(firstErr, ErrBatchFailed) {
		t.Fatalf("first attempt error = %v", firstErr)
	}
	id := first.Items[0].JobID
	if id == "" {
		t.Fatal("first attempt did not return a job ID")
	}
	fake.failURL = ""
	second, secondErr := service.DownloadBatch(context.Background(), DownloadRequest{
		URLs:        []string{retryURL},
		JobIDs:      []string{id},
		Concurrency: 1,
	})
	if secondErr != nil {
		t.Fatal(secondErr)
	}
	if second.Items[0].JobID != id {
		t.Fatalf("retry job ID = %q, want %q", second.Items[0].JobID, id)
	}
	job, err := store.Load(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if job.Acquisition.Status != jobs.StatusSucceeded || job.Acquisition.Attempts != 2 {
		t.Fatalf("unexpected retried job state: %#v", job.Acquisition)
	}
}

func TestTrackedDownloadRejectsRetryWithDifferentRecordingURL(t *testing.T) {
	store, err := jobs.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	job, err := jobs.New("https://example.com/original", "original", "", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Save(context.Background(), job); err != nil {
		t.Fatal(err)
	}
	fake := &fakeRecordingDownloader{}
	service, err := NewTrackedDownloadService(fake, store, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.DownloadBatch(context.Background(), DownloadRequest{
		URLs:        []string{"https://example.com/different"},
		JobIDs:      []string{job.ID},
		Concurrency: 1,
	})
	if !errors.Is(err, ErrBatchFailed) {
		t.Fatalf("batch error = %v", err)
	}
	if len(result.Items) != 1 || result.Items[0].Err == nil {
		t.Fatalf("unexpected result: %#v", result)
	}
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if len(fake.calls) != 0 {
		t.Fatalf("download started with mismatched job identity: %#v", fake.calls)
	}
}

func TestTrackedDownloadBatchPersistsEachInputAndPartialFailure(t *testing.T) {
	store, err := jobs.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fake := &fakeRecordingDownloader{failURL: "https://example.com/fail"}
	service, err := NewTrackedDownloadService(fake, store, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.DownloadBatch(context.Background(), DownloadRequest{
		URLs: []string{
			"https://example.com/success",
			"https://example.com/fail",
		},
		Concurrency: 2,
	})
	if !errors.Is(err, ErrBatchFailed) {
		t.Fatalf("batch error = %v", err)
	}
	if len(result.Items) != 2 || result.Items[0].JobID == "" || result.Items[1].JobID == "" {
		t.Fatalf("missing persisted job identities: %#v", result.Items)
	}
	if result.Items[0].JobID == result.Items[1].JobID {
		t.Fatal("batch inputs must have distinct job IDs")
	}
	success, err := store.Load(context.Background(), result.Items[0].JobID)
	if err != nil {
		t.Fatal(err)
	}
	failure, err := store.Load(context.Background(), result.Items[1].JobID)
	if err != nil {
		t.Fatal(err)
	}
	if success.Acquisition.Status != jobs.StatusSucceeded {
		t.Fatalf("success status = %s", success.Acquisition.Status)
	}
	if failure.Acquisition.Status != jobs.StatusFailed ||
		failure.Acquisition.LastErrorCode != "download_failed" {
		t.Fatalf("failure state = %#v", failure.Acquisition)
	}
}

func TestTrackedDownloadSignalsOnlyAfterRunningStateIsPersisted(t *testing.T) {
	store, err := jobs.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service, err := NewTrackedDownloadService(&fakeRecordingDownloader{}, store, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	type startedInfo struct {
		index int
		id    string
		state jobs.Status
	}
	started := make(chan startedInfo, 1)
	result, err := service.DownloadBatch(context.Background(), DownloadRequest{
		URLs:        []string{"https://example.com/started-callback"},
		Concurrency: 1,
		OnJobStarted: func(index int, id string) {
			job, loadErr := store.Load(context.Background(), id)
			if loadErr != nil {
				started <- startedInfo{index: index, id: id}
				return
			}
			started <- startedInfo{index: index, id: id, state: job.Acquisition.Status}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	info := <-started
	if info.index != 0 || info.id == "" || info.state != jobs.StatusRunning {
		t.Fatalf("start callback observed %#v, want input 0 with persisted running job", info)
	}
	if len(result.Items) != 1 || result.Items[0].JobID != info.id {
		t.Fatalf("result does not match started job: %#v", result.Items)
	}
}
