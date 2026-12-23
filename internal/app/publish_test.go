package app

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/amirali4602/ACDownloader/internal/media"
	"github.com/amirali4602/ACDownloader/internal/recording"
)

const publishTestProbeJSON = `{"format":{"format_name":"mp4","duration":"12.5"},` +
	`"streams":[{"index":0,"codec_type":"video"},{"index":1,"codec_type":"audio"}]}`

func publishTestRequest(root, destination string) PublishRequest {
	return PublishRequest{
		Directory:     root,
		CandidatePath: "lecture.mp4",
		Destination:   destination,
		FFprobe:       validationTestOptions(),
		Expectation:   validationTestExpectation(),
	}
}

func publishTestRoot(t *testing.T, names ...string) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range names {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(strings.Repeat("synthetic MP4 fixture", 128)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestPublishMP4UsesFreshPlanAndPublishesBytePreservingCopy(t *testing.T) {
	t.Setenv(inspectHelperMode, "json")
	payload := `{"format":{"format_name":"mov,mp4,m4a","duration":"12.5"},` +
		`"streams":[{"index":0,"codec_type":"video"},{"index":1,"codec_type":"audio"}]}`
	t.Setenv(inspectHelperOutput, payload)
	root := publishTestRoot(t, "lecture.mp4")
	source := filepath.Join(root, "lecture.mp4")
	destinationDir := t.TempDir()
	destination := filepath.Join(destinationDir, "published.mp4")
	sourceBefore, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}

	report, err := NewPublishService().PublishMP4(context.Background(), publishTestRequest(root, destination))
	if err != nil {
		t.Fatalf("PublishMP4() error = %v", err)
	}
	if report.SchemaVersion != PublishReportSchemaVersion || report.SHA256 == "" ||
		report.SizeBytes != int64(len(sourceBefore)) || report.SourceValidation == nil ||
		report.OutputValidation == nil || report.OutputName != "published.mp4" {
		t.Fatalf("unexpected publication report: %#v", report)
	}
	if report.Plan == nil || report.Plan.Status != recording.ProcessingPlanValidationRequired {
		t.Fatalf("publication did not retain the current plan: %#v", report.Plan)
	}
	published, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	if string(published) != string(sourceBefore) {
		t.Fatal("published MP4 is not byte-for-byte identical")
	}
	sourceAfter, err := os.ReadFile(source)
	if err != nil || string(sourceAfter) != string(sourceBefore) {
		t.Fatalf("source was changed: %v", err)
	}
	entries, err := os.ReadDir(destinationDir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "published.mp4" {
		t.Fatalf("temporary files were not cleaned: %v, %v", entries, err)
	}
	encoded, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), destinationDir) || strings.Contains(string(encoded), root) {
		t.Fatalf("absolute path leaked into report: %s", encoded)
	}
}

func TestPublishMP4BlocksAmbiguousAndIncompleteEvidence(t *testing.T) {
	t.Setenv(inspectHelperMode, "json")
	payload := `{"format":{"format_name":"mp4","duration":"12.5"},` +
		`"streams":[{"index":0,"codec_type":"video"},{"index":1,"codec_type":"audio"}]}`
	t.Setenv(inspectHelperOutput, payload)
	for _, test := range []struct {
		name     string
		files    []string
		ffprobe  string
		wantCode string
	}{
		{
			name: "multiple MP4 candidates", files: []string{"lecture.mp4", "second.mp4"},
			wantCode: "candidate_not_authorized",
		},
		{
			name: "missing ffprobe", files: []string{"lecture.mp4"},
			ffprobe: filepath.Join(t.TempDir(), "missing-ffprobe"), wantCode: "inspection_incomplete",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := publishTestRoot(t, test.files...)
			request := publishTestRequest(root, filepath.Join(t.TempDir(), "out.mp4"))
			if test.ffprobe != "" {
				request.FFprobe.Executable = test.ffprobe
			}
			report, err := NewPublishService().PublishMP4(context.Background(), request)
			if err != nil {
				t.Fatalf("PublishMP4() error = %v", err)
			}
			if len(report.Diagnostics) == 0 || report.Diagnostics[len(report.Diagnostics)-1].Code != test.wantCode {
				t.Fatalf("diagnostics = %#v, want %q", report.Diagnostics, test.wantCode)
			}
			if _, err := os.Stat(request.Destination); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("blocked publication created output: %v", err)
			}
		})
	}
}

func TestPublishMP4RejectsUnsafeDestinationAndCandidateMismatch(t *testing.T) {
	t.Setenv(inspectHelperMode, "json")
	t.Setenv(inspectHelperOutput, publishTestProbeJSON)
	root := publishTestRoot(t, "lecture.mp4", "notes.txt")
	for _, test := range []struct {
		name, candidate, destination, wantCode string
	}{
		{
			name: "destination inside root", candidate: "lecture.mp4",
			destination: filepath.Join(root, "copy.mp4"), wantCode: "unsafe_destination",
		},
		{
			name: "candidate mismatch", candidate: "notes.txt",
			destination: filepath.Join(t.TempDir(), "copy.mp4"), wantCode: "candidate_mismatch",
		},
		{
			name: "absolute candidate", candidate: filepath.Join(root, "lecture.mp4"),
			destination: filepath.Join(t.TempDir(), "copy.mp4"), wantCode: "unsafe_candidate_path",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := publishTestRequest(root, test.destination)
			request.CandidatePath = test.candidate
			report, err := NewPublishService().PublishMP4(context.Background(), request)
			if err != nil {
				t.Fatalf("PublishMP4() error = %v", err)
			}
			if len(report.Diagnostics) == 0 || report.Diagnostics[0].Code != test.wantCode {
				t.Fatalf("diagnostics = %#v, want %q", report.Diagnostics, test.wantCode)
			}
		})
	}
}

func TestPublishMP4PreservesExistingDestinationUnlessOverwrite(t *testing.T) {
	t.Setenv(inspectHelperMode, "json")
	t.Setenv(inspectHelperOutput, publishTestProbeJSON)
	root := publishTestRoot(t, "lecture.mp4")
	destination := filepath.Join(t.TempDir(), "existing.mp4")
	if err := os.WriteFile(destination, []byte("keep previous output"), 0o600); err != nil {
		t.Fatal(err)
	}
	request := publishTestRequest(root, destination)
	report, err := NewPublishService().PublishMP4(context.Background(), request)
	if err != nil {
		t.Fatalf("PublishMP4() error = %v", err)
	}
	if len(report.Diagnostics) != 1 || report.Diagnostics[0].Code != "destination_exists" {
		t.Fatalf("unexpected report: %#v", report)
	}
	content, err := os.ReadFile(destination)
	if err != nil || string(content) != "keep previous output" {
		t.Fatalf("existing output was not preserved: %q, %v", content, err)
	}
	request.Overwrite = true
	report, err = NewPublishService().PublishMP4(context.Background(), request)
	if err != nil || len(report.Diagnostics) != 0 {
		t.Fatalf("explicit overwrite failed: report=%#v err=%v", report, err)
	}
	content, err = os.ReadFile(destination)
	source, sourceErr := os.ReadFile(filepath.Join(root, "lecture.mp4"))
	if err != nil || sourceErr != nil || string(content) != string(source) {
		t.Fatalf("destination does not match source after overwrite: %v, %v", err, sourceErr)
	}
}

func TestPublishMP4PropagatesCancellationAndRequiresExpectations(t *testing.T) {
	root := publishTestRoot(t, "lecture.mp4")
	request := publishTestRequest(root, filepath.Join(t.TempDir(), "out.mp4"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := NewPublishService().PublishMP4(ctx, request)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	request.Expectation = media.OutputExpectation{}
	if _, err := NewPublishService().PublishMP4(context.Background(), request); err == nil {
		t.Fatal("missing explicit expectations unexpectedly accepted")
	}
}
