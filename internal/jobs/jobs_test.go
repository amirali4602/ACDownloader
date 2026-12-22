package jobs

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/amirali4602/ACDownloader/internal/downloader"
	"github.com/amirali4602/ACDownloader/internal/media"
)

func newTestJob(t *testing.T) Job {
	t.Helper()
	job, err := New(
		"https://example.test/recording?id=secret&session=private#fragment",
		"Lecture",
		t.TempDir(),
		"out.mp4",
		time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatal(err)
	}
	return job
}

func TestNewRemovesCredentialsAndQueryFromRecordingURL(t *testing.T) {
	job := newTestJob(t)
	if strings.Contains(job.RecordingURL, "secret") ||
		strings.Contains(job.RecordingURL, "private") || strings.Contains(job.RecordingURL, "#") {
		t.Fatalf("sensitive URL material retained: %q", job.RecordingURL)
	}
	if job.RecordingURL != "https://example.test/recording" {
		t.Fatalf("sanitized URL = %q", job.RecordingURL)
	}
}

func TestJobTransitionsAndProcessingIsIndependent(t *testing.T) {
	job := newTestJob(t)
	now := time.Now().UTC()
	if err := job.Transition(StageAcquisition, StatusRunning, "", now); err != nil {
		t.Fatal(err)
	}
	if err := job.Transition(StageAcquisition, StatusSucceeded, "", now); err != nil {
		t.Fatal(err)
	}
	if job.Processing.Status != StatusPending {
		t.Fatalf("processing state changed: %+v", job.Processing)
	}
	if err := job.Transition(StageProcessing, StatusRunning, "", now); err != nil {
		t.Fatal(err)
	}
	if err := job.Transition(StageProcessing, StatusFailed, "ffmpeg_failed", now); err != nil {
		t.Fatal(err)
	}
	if job.Acquisition.Status != StatusSucceeded || job.Processing.Status != StatusFailed {
		t.Fatalf("unexpected stage states: %+v", job)
	}
	if err := job.Transition(StageProcessing, StatusPending, "", now); err != nil {
		t.Fatal(err)
	}
	if err := job.Transition(StageProcessing, StatusRunning, "", now); err != nil {
		t.Fatal(err)
	}
	if job.Acquisition.Attempts != 1 || job.Processing.Attempts != 2 {
		t.Fatalf(
			"unexpected attempts: acquisition=%d processing=%d",
			job.Acquisition.Attempts,
			job.Processing.Attempts,
		)
	}
	if err := job.Transition(StageAcquisition, StatusSucceeded, "", now); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("invalid transition error = %v", err)
	}
}

func TestStoreRoundTripAndRejectsCorruption(t *testing.T) {
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	job := newTestJob(t)
	if err := store.Save(context.Background(), job); err != nil {
		t.Fatal(err)
	}
	got, err := store.Load(context.Background(), job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != job.ID || got.RecordingURL != job.RecordingURL {
		t.Fatalf("round trip mismatch: %+v", got)
	}
	list, err := store.List(context.Background())
	if err != nil || len(list) != 1 {
		t.Fatalf("List() = %d, %v", len(list), err)
	}
	if _, err := store.Load(context.Background(), "../escape"); !errors.Is(err, ErrInvalidJob) {
		t.Fatalf("unsafe ID error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(store.dir, "corrupt.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.List(context.Background()); !errors.Is(err, ErrInvalidJob) {
		t.Fatalf("corrupt store error = %v", err)
	}
}

func TestStoreRejectsUnsupportedSchema(t *testing.T) {
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	job := newTestJob(t)
	job.SchemaVersion++
	if err := store.Save(context.Background(), job); !errors.Is(err, ErrInvalidJob) {
		t.Fatalf("schema error = %v", err)
	}
}

func TestRetryAfterParsing(t *testing.T) {
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	if got, ok := ParseRetryAfter("12", now); !ok || got != 12*time.Second {
		t.Fatalf("seconds = %v, %v", got, ok)
	}
	date := now.Add(25 * time.Second).Format(http.TimeFormat)
	if got, ok := ParseRetryAfter(date, now); !ok || got != 25*time.Second {
		t.Fatalf("date = %v, %v", got, ok)
	}
	if _, ok := ParseRetryAfter("not-a-date", now); ok {
		t.Fatal("invalid Retry-After accepted")
	}
	if _, ok := ParseRetryAfter("-1", now); ok {
		t.Fatal("negative Retry-After accepted")
	}
}

func TestRetryPolicyBoundedAndTransientOnly(t *testing.T) {
	policy := RetryPolicy{
		MaxAttempts:    3,
		BaseDelay:      time.Second,
		MaxDelay:       10 * time.Second,
		JitterFraction: 0.2,
		Random:         func() float64 { return 1 },
	}
	delay, ok := policy.NextDelay(1, downloader.ErrTransient, "", time.Now())
	if !ok || delay != 1200*time.Millisecond {
		t.Fatalf("delay = %v, %v", delay, ok)
	}
	delay, ok = policy.NextDelay(1, downloader.ErrTransient, "30", time.Now())
	if !ok || delay != 30*time.Second {
		t.Fatalf("Retry-After was not honored: %v, %v", delay, ok)
	}
	if _, ok := policy.NextDelay(3, downloader.ErrTransient, "", time.Now()); ok {
		t.Fatal("attempt limit ignored")
	}
	if _, ok := policy.NextDelay(1, errors.New("permanent"), "", time.Now()); ok {
		t.Fatal("permanent error retried")
	}
	if !IsTransient(media.ErrProcessTimeout) {
		t.Fatal("FFmpeg timeout was not classified as transient")
	}
}

func TestStoreCancelledSavePreservesPreviousRecord(t *testing.T) {
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	job := newTestJob(t)
	if err := store.Save(context.Background(), job); err != nil {
		t.Fatal(err)
	}
	updated := job
	if err := updated.Transition(StageAcquisition, StatusRunning, "", time.Now()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := store.Save(ctx, updated); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Save() error = %v", err)
	}
	stored, err := store.Load(context.Background(), job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Acquisition.Status != StatusPending {
		t.Fatalf("previous record was replaced: %+v", stored.Acquisition)
	}
}

func TestJobRejectsProcessingBeforeAcquisition(t *testing.T) {
	job := newTestJob(t)
	job.Processing.Status = StatusFailed
	job.Processing.LastErrorCode = "permanent_failure"
	if err := job.Validate(); !errors.Is(err, ErrInvalidJob) {
		t.Fatalf("invalid stage ordering error = %v", err)
	}
}

func TestNewNormalizesRecordingURLWithoutScheme(t *testing.T) {
	job, err := New("example.test/recording", "Lecture", "", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if job.RecordingURL != "https://example.test/recording" {
		t.Fatalf("normalized URL = %q", job.RecordingURL)
	}
}
