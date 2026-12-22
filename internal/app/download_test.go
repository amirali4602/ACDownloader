package app

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/amirali4602/ACDownloader/internal/downloader"
)

type fakeRecordingDownloader struct {
	mu      sync.Mutex
	calls   []string
	failURL string
	block   <-chan struct{}
	started chan struct{}
}

func (f *fakeRecordingDownloader) Download(
	ctx context.Context,
	rawURL string,
	_ downloader.Options,
) (downloader.Result, error) {
	f.mu.Lock()
	f.calls = append(f.calls, rawURL)
	f.mu.Unlock()
	if f.started != nil {
		f.started <- struct{}{}
	}
	if f.block != nil {
		select {
		case <-ctx.Done():
			return downloader.Result{}, ctx.Err()
		case <-f.block:
		}
	}
	if rawURL == f.failURL {
		return downloader.Result{}, errors.New("synthetic failure")
	}
	return downloader.Result{Title: rawURL}, nil
}

func TestDownloadBatchPreservesInputOrderAndResults(t *testing.T) {
	fake := &fakeRecordingDownloader{failURL: "bad"}
	service, err := NewDownloadService(fake)
	if err != nil {
		t.Fatal(err)
	}
	got, err := service.DownloadBatch(context.Background(), DownloadRequest{
		URLs: []string{"one", "bad", "three"}, Concurrency: 2,
	})
	if !errors.Is(err, ErrBatchFailed) {
		t.Fatalf("expected aggregate batch error, got %v", err)
	}
	if len(got.Items) != 3 {
		t.Fatalf("got %d items, want 3", len(got.Items))
	}
	for i, want := range []string{"one", "bad", "three"} {
		if got.Items[i].Index != i || got.Items[i].URL != want {
			t.Fatalf("item %d = %#v", i, got.Items[i])
		}
	}
	if got.Items[1].Err == nil || got.Items[0].Err != nil || got.Items[2].Err != nil {
		t.Fatalf("unexpected item outcomes: %#v", got.Items)
	}
}

func TestDownloadBatchRejectsEmptyInput(t *testing.T) {
	service, _ := NewDownloadService(&fakeRecordingDownloader{})
	_, err := service.DownloadBatch(context.Background(), DownloadRequest{})
	if !errors.Is(err, ErrNoDownloadURLs) {
		t.Fatalf("got %v, want ErrNoDownloadURLs", err)
	}
}

func TestDownloadBatchPropagatesCancellationAndAccountsForEveryInput(t *testing.T) {
	block := make(chan struct{})
	fake := &fakeRecordingDownloader{block: block}
	service, _ := NewDownloadService(fake)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err := service.DownloadBatch(ctx, DownloadRequest{
		URLs: []string{"one", "two", "three"}, Concurrency: 1,
	})
	if !errors.Is(err, ErrBatchFailed) {
		t.Fatalf("got %v, want aggregate error", err)
	}
	if len(got.Items) != 3 {
		t.Fatalf("got %d results, want 3", len(got.Items))
	}
	for i, item := range got.Items {
		if item.Index != i || !errors.Is(item.Err, context.Canceled) {
			t.Fatalf("item %d did not retain cancellation: %#v", i, item)
		}
	}
}

func TestDownloadBatchHonorsConcurrencyBound(t *testing.T) {
	release := make(chan struct{})
	fake := &concurrencyTrackingDownloader{release: release}
	service, _ := NewDownloadService(fake)
	done := make(chan error, 1)
	go func() {
		_, err := service.DownloadBatch(context.Background(), DownloadRequest{
			URLs: []string{"1", "2", "3", "4"}, Concurrency: 2,
		})
		done <- err
	}()
	deadline := time.After(time.Second)
	for fake.maximum() < 2 {
		select {
		case <-deadline:
			close(release)
			t.Fatal("two workers did not start")
		default:
			time.Sleep(time.Millisecond)
		}
	}
	if maximum := fake.maximum(); maximum != 2 {
		close(release)
		t.Fatalf("maximum concurrency = %d, want 2", maximum)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

type concurrencyTrackingDownloader struct {
	mu      sync.Mutex
	active  int
	max     int
	release <-chan struct{}
}

func (f *concurrencyTrackingDownloader) Download(
	ctx context.Context,
	rawURL string,
	_ downloader.Options,
) (downloader.Result, error) {
	f.mu.Lock()
	f.active++
	if f.active > f.max {
		f.max = f.active
	}
	f.mu.Unlock()
	select {
	case <-ctx.Done():
		return downloader.Result{}, ctx.Err()
	case <-f.release:
	}
	f.mu.Lock()
	f.active--
	f.mu.Unlock()
	return downloader.Result{Title: rawURL}, nil
}

func (f *concurrencyTrackingDownloader) maximum() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.max
}

func TestNewDownloadServiceRejectsNilDownloader(t *testing.T) {
	if _, err := NewDownloadService(nil); err == nil {
		t.Fatal("expected nil downloader to be rejected")
	}
}

func TestDownloadBatchUsesPerItemProgressCallbacks(t *testing.T) {
	fake := &fakeRecordingDownloader{}
	service, err := NewDownloadService(fake)
	if err != nil {
		t.Fatal(err)
	}
	callbacks := make([]downloader.ProgressCallback, 2)
	callbackCalls := make(chan int, 2)
	got, err := service.DownloadBatch(context.Background(), DownloadRequest{
		URLs:        []string{"one", "two"},
		Concurrency: 2,
		ProgressFor: func(index int, _ string) downloader.ProgressCallback {
			callback := func(int64, int64) { callbackCalls <- index }
			callbacks[index] = callback
			return callback
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 2 {
		t.Fatalf("got %d items, want 2", len(got.Items))
	}
	if callbacks[0] == nil || callbacks[1] == nil {
		t.Fatal("each item must receive a progress callback")
	}
	callbacks[0](0, 0)
	callbacks[1](0, 0)
	if first, second := <-callbackCalls, <-callbackCalls; first == second {
		t.Fatalf("progress callbacks did not retain distinct recording identities: %d, %d", first, second)
	}
}

func TestDownloadBatchRejectsBlankRecordingURL(t *testing.T) {
	fake := &fakeRecordingDownloader{}
	service, err := NewDownloadService(fake)
	if err != nil {
		t.Fatal(err)
	}
	got, err := service.DownloadBatch(context.Background(), DownloadRequest{
		URLs: []string{"https://example.com/valid", "  "},
	})
	if !errors.Is(err, ErrBatchFailed) {
		t.Fatalf("got %v, want aggregate batch error", err)
	}
	if len(got.Items) != 2 || !errors.Is(got.Items[1].Err, ErrEmptyRecordingURL) {
		t.Fatalf("blank URL outcome = %#v", got.Items)
	}
}

func TestDownloadBatchCancelsActiveDownload(t *testing.T) {
	fake := &fakeRecordingDownloader{
		block:   make(chan struct{}),
		started: make(chan struct{}, 1),
	}
	service, err := NewDownloadService(fake)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	type outcome struct {
		result DownloadBatchResult
		err    error
	}
	done := make(chan outcome, 1)
	go func() {
		result, err := service.DownloadBatch(ctx, DownloadRequest{
			URLs:        []string{"https://example.com/recording"},
			Concurrency: 1,
		})
		done <- outcome{result: result, err: err}
	}()
	select {
	case <-fake.started:
	case <-time.After(time.Second):
		t.Fatal("download did not start")
	}
	cancel()
	select {
	case got := <-done:
		if !errors.Is(got.err, ErrBatchFailed) ||
			!errors.Is(got.result.Items[0].Err, context.Canceled) {
			t.Fatalf("unexpected cancellation outcome: %#v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("active download did not stop after cancellation")
	}
}
