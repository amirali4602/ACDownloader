package processing

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/amirali4602/ACDownloader/internal/app"
	"github.com/amirali4602/ACDownloader/internal/jobs"
	"github.com/amirali4602/ACDownloader/internal/media"
	"github.com/amirali4602/ACDownloader/internal/recording"
)

type memoryStore struct {
	job jobs.Job
}

func (s *memoryStore) Load(_ context.Context, id string) (jobs.Job, error) {
	if id != s.job.ID {
		return jobs.Job{}, jobs.ErrJobNotFound
	}
	return s.job, nil
}

func (s *memoryStore) Save(_ context.Context, job jobs.Job) error {
	s.job = job
	return nil
}

type fakeInspector struct {
	report app.InspectionReport
	err    error
}

func (f fakeInspector) Inspect(context.Context, app.InspectRequest) (app.InspectionReport, error) {
	return f.report, f.err
}

type fakeValidator struct {
	report app.ValidationReport
	err    error
}

func (f fakeValidator) Validate(context.Context, app.ValidateRequest) (app.ValidationReport, error) {
	return f.report, f.err
}

type fakePublisher struct {
	report  app.PublishReport
	err     error
	wait    <-chan struct{}
	started chan<- struct{}
}

func (f fakePublisher) PublishMP4(ctx context.Context, _ app.PublishRequest) (app.PublishReport, error) {
	if f.started != nil {
		f.started <- struct{}{}
	}
	if f.wait != nil {
		select {
		case <-ctx.Done():
			return app.PublishReport{}, ctx.Err()
		case <-f.wait:
		}
	}
	return f.report, f.err
}

func readyJob(t *testing.T) jobs.Job {
	t.Helper()
	job, err := jobs.New("https://example.com/recording/", "Lecture", t.TempDir(), "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := job.Transition(jobs.StageAcquisition, jobs.StatusRunning, "", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := job.Transition(jobs.StageAcquisition, jobs.StatusSucceeded, "", time.Now()); err != nil {
		t.Fatal(err)
	}
	return job
}

func newTestService(t *testing.T, store *memoryStore, publisher Publisher) *Service {
	t.Helper()
	service, err := NewService(store, fakeInspector{}, fakeValidator{}, publisher, t.TempDir(), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	return service
}

func TestInspectReturnsNarrowViewWithEvidenceCount(t *testing.T) {
	job := readyJob(t)
	store := &memoryStore{job: job}
	inspector := fakeInspector{report: app.InspectionReport{
		SchemaVersion: 1,
		XMLEvidence:   []recording.XMLEvidence{{
			SourcePath: "meeting.xml",
			Header:      recording.XMLHeader{Signature: "private-xml-signature"},
		}},
		Diagnostics: []app.InspectionDiagnostic{},
	}}
	service, err := NewService(store, inspector, fakeValidator{}, fakePublisher{}, t.TempDir(), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	view, err := service.InspectRecording(job.ID)
	if err != nil {
		t.Fatalf("InspectRecording error = %v", err)
	}
	if view.XMLEvidenceCount != 1 {
		t.Fatalf("XML evidence count = %d, want 1", view.XMLEvidenceCount)
	}
	if view.SchemaVersion != 1 {
		t.Fatalf("inspection schema version = %d, want 1", view.SchemaVersion)
	}
	encoded, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("marshal inspection view: %v", err)
	}
	if strings.Contains(string(encoded), job.AssetDir) || strings.Contains(string(encoded), "private-xml-signature") {
		t.Fatalf("inspection view leaked a local path or raw XML evidence: %s", encoded)
	}
}

func TestInspectAndValidateRequireSuccessfulAcquisition(t *testing.T) {
	job, err := jobs.New("https://example.com/recording/", "Lecture", "", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	store := &memoryStore{job: job}
	service, err := NewService(store, fakeInspector{}, fakeValidator{}, fakePublisher{}, t.TempDir(), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.InspectRecording(job.ID); !errors.Is(err, ErrAcquisitionPending) {
		t.Fatalf("Inspect error = %v", err)
	}
	if _, err := service.ValidateMP4(job.ID, "lecture.mp4", media.OutputExpectation{}); !errors.Is(err, ErrAcquisitionPending) {
		t.Fatalf("Validate error = %v", err)
	}
}

func TestPublishPersistsSeparateProcessingLifecycle(t *testing.T) {
	job := readyJob(t)
	store := &memoryStore{job: job}
	service := newTestService(t, store, fakePublisher{report: app.PublishReport{
		SchemaVersion: app.PublishReportSchemaVersion, OutputName: "lecture.mp4", SHA256: "abc",
	}})
	report, err := service.PublishMP4(job.ID, "lecture.mp4", "lecture", media.OutputExpectation{
		Container: "mp4", StreamCounts: map[string]int{"video": 1},
	}, false)
	if err != nil {
		t.Fatalf("PublishMP4 error = %v", err)
	}
	if report.OutputName != "lecture.mp4" {
		t.Fatalf("output name = %q", report.OutputName)
	}
	if store.job.Acquisition.Status != jobs.StatusSucceeded || store.job.Processing.Status != jobs.StatusSucceeded {
		t.Fatalf("unexpected stage states: acquisition=%s processing=%s", store.job.Acquisition.Status, store.job.Processing.Status)
	}
}

func TestPublishFailureDoesNotMarkProcessingSucceeded(t *testing.T) {
	job := readyJob(t)
	store := &memoryStore{job: job}
	service := newTestService(t, store, fakePublisher{report: app.PublishReport{
		Diagnostics: []app.PublishDiagnostic{{Code: "destination_exists"}},
	}})
	_, err := service.PublishMP4(job.ID, "lecture.mp4", "lecture.mp4", media.OutputExpectation{
		Container: "mp4", StreamCounts: map[string]int{"video": 1},
	}, false)
	if err != nil {
		t.Fatalf("PublishMP4 error = %v", err)
	}
	if store.job.Processing.Status != jobs.StatusFailed {
		t.Fatalf("processing status = %s, want failed", store.job.Processing.Status)
	}
}

func TestCancelProcessingCancelsActivePublisher(t *testing.T) {
	job := readyJob(t)
	store := &memoryStore{job: job}
	wait := make(chan struct{})
	started := make(chan struct{}, 1)
	service := newTestService(t, store, fakePublisher{wait: wait, started: started})
	done := make(chan error, 1)
	go func() {
		_, err := service.PublishMP4(job.ID, "lecture.mp4", "lecture.mp4", media.OutputExpectation{
			Container: "mp4", StreamCounts: map[string]int{"video": 1},
		}, false)
		done <- err
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("publisher did not start")
	}
	if err := service.CancelProcessing(job.ID); err != nil {
		t.Fatalf("CancelProcessing error = %v", err)
	}
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("Publish error = %v, want cancellation", err)
	}
	if store.job.Processing.Status != jobs.StatusCancelled {
		t.Fatalf("processing status = %s, want cancelled", store.job.Processing.Status)
	}
}

func TestPublishRecoversInterruptedProcessingState(t *testing.T) {
	job := readyJob(t)
	if err := job.Transition(jobs.StageProcessing, jobs.StatusRunning, "", time.Now()); err != nil {
		t.Fatal(err)
	}
	store := &memoryStore{job: job}
	service := newTestService(t, store, fakePublisher{report: app.PublishReport{
		SchemaVersion: app.PublishReportSchemaVersion, OutputName: "lecture.mp4", SHA256: "abc",
	}})
	if _, err := service.PublishMP4(job.ID, "lecture.mp4", "lecture.mp4", media.OutputExpectation{
		Container: "mp4", StreamCounts: map[string]int{"video": 1},
	}, false); err != nil {
		t.Fatalf("PublishMP4 error = %v", err)
	}
	if store.job.Processing.Status != jobs.StatusSucceeded || store.job.Processing.Attempts != 2 {
		t.Fatalf("processing state = %#v, want succeeded after a recovered second attempt", store.job.Processing)
	}
}

func TestSafeMP4Name(t *testing.T) {
	for _, value := range []string{"", "../escape.mp4", "C:\\temp\\file.mp4", "bad?.mp4", ".", ".."} {
		if _, err := safeMP4Name(value); err == nil {
			t.Errorf("safeMP4Name(%q) unexpectedly succeeded", value)
		}
	}
	if got, err := safeMP4Name("Lecture Final"); err != nil || got != "Lecture Final.mp4" {
		t.Fatalf("safeMP4Name = %q, %v", got, err)
	}
}

var _ Inspector = fakeInspector{}
var _ Validator = fakeValidator{}
var _ Publisher = fakePublisher{}
