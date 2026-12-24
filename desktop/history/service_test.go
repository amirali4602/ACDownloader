package history

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/amirali4602/ACDownloader/internal/jobs"
)

type fakeReader struct {
	items []jobs.Job
	item  jobs.Job
	err   error
}

func (f fakeReader) List(context.Context) ([]jobs.Job, error) {
	return append([]jobs.Job(nil), f.items...), f.err
}

func (f fakeReader) Get(_ context.Context, id string) (jobs.Job, error) {
	if f.err != nil {
		return jobs.Job{}, f.err
	}
	if id != f.item.ID {
		return jobs.Job{}, jobs.ErrJobNotFound
	}
	return f.item, nil
}

func makeJob(t *testing.T) jobs.Job {
	t.Helper()
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	job, err := jobs.New("https://connect.example.test/recording?session=secret#fragment", "Lecture 01", "/private/assets", "/private/output.mp4", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := job.Transition(jobs.StageAcquisition, jobs.StatusRunning, "", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := job.Transition(jobs.StageAcquisition, jobs.StatusSucceeded, "", now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	return job
}

func TestListJobsKeepsAcquisitionAndProcessingSeparate(t *testing.T) {
	job := makeJob(t)
	service := NewService(fakeReader{items: []jobs.Job{job}})

	got, err := service.ListJobs()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d jobs, want 1", len(got))
	}
	if got[0].AcquisitionStatus != string(jobs.StatusSucceeded) {
		t.Fatalf("acquisition status = %q", got[0].AcquisitionStatus)
	}
	if got[0].ProcessingStatus != string(jobs.StatusPending) {
		t.Fatalf("processing status = %q, want pending", got[0].ProcessingStatus)
	}
}

func TestGetJobOmitsSensitiveFieldsAndRawDiagnostics(t *testing.T) {
	job := makeJob(t)
	job.Name = "https://connect.example.test/recording?token=secret"
	service := NewService(fakeReader{item: job})

	got, err := service.GetJob(job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Recording" {
		t.Fatalf("unsafe name was not replaced: %q", got.Name)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{
		"recording_url", "recordingURL", "asset_dir", "assetDir",
		"output_path", "outputPath", "secret", "private", "last_error",
	} {
		if strings.Contains(string(encoded), forbidden) {
			t.Errorf("serialized job details contain forbidden field/value %q: %s", forbidden, encoded)
		}
	}
}

func TestGetJobReturnsSafeNotFoundError(t *testing.T) {
	job := makeJob(t)
	service := NewService(fakeReader{item: job})

	_, err := service.GetJob("missing")
	if !errors.Is(err, ErrJobNotFound) {
		t.Fatalf("GetJob error = %v, want ErrJobNotFound", err)
	}
}

func TestStorageErrorsAreNotExposed(t *testing.T) {
	secret := errors.New("cannot read /home/user/private?token=secret")
	service := NewService(fakeReader{err: secret})

	_, err := service.ListJobs()
	if !errors.Is(err, ErrHistoryUnavailable) {
		t.Fatalf("ListJobs error = %v, want ErrHistoryUnavailable", err)
	}
	if strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "/home") {
		t.Fatalf("raw storage diagnostic leaked: %v", err)
	}
}

func TestUnavailableServiceReturnsUsefulError(t *testing.T) {
	service := NewService(nil)
	if _, err := service.ListJobs(); !errors.Is(err, ErrHistoryUnavailable) {
		t.Fatalf("ListJobs error = %v, want ErrHistoryUnavailable", err)
	}
	if _, err := service.GetJob("any"); !errors.Is(err, ErrHistoryUnavailable) {
		t.Fatalf("GetJob error = %v, want ErrHistoryUnavailable", err)
	}
}

func TestSafeNameRemovesControlsAndCapsLength(t *testing.T) {
	if got := safeName(" Lecture\n01 "); got != "Lecture01" {
		t.Fatalf("safeName control handling = %q", got)
	}
	if got := safeName(strings.Repeat("x", 130)); len([]rune(got)) != 120 {
		t.Fatalf("safeName length = %d, want 120", len([]rune(got)))
	}
}
