package app

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/amirali4602/ACDownloader/internal/media"
	"github.com/amirali4602/ACDownloader/internal/recording"
)

func validationTestExpectation() media.OutputExpectation {
	return media.OutputExpectation{
		Container:    "mp4",
		StreamCounts: map[string]int{"video": 1, "audio": 1},
	}
}

func validationTestOptions() recording.FFprobeOptions {
	return recording.FFprobeOptions{
		Executable: os.Args[0],
		Timeout:    5 * time.Second,
	}
}

func validationTestRoot(t *testing.T, names ...string) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(root, name), []byte("synthetic media bytes"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestValidateSinglePlanAuthorizedMP4ReadOnly(t *testing.T) {
	t.Setenv(inspectHelperMode, "json")
	payload := `{"format":{"format_name":"mov,mp4,m4a","duration":"12.5"},` +
		`"streams":[{"index":0,"codec_type":"video"},{"index":1,"codec_type":"audio"}]}`
	t.Setenv(inspectHelperOutput, payload)
	root := validationTestRoot(t, "lecture.mp4")
	path := filepath.Join(root, "lecture.mp4")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	report, err := NewValidateService().Validate(context.Background(), ValidateRequest{
		Directory: root, CandidatePath: "lecture.mp4",
		FFprobe: validationTestOptions(), Expectation: validationTestExpectation(),
	})
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if report.SchemaVersion != ValidationReportSchemaVersion || report.Validation == nil {
		t.Fatalf("unexpected validation report: %#v", report)
	}
	if report.Plan.Status != recording.ProcessingPlanValidationRequired {
		t.Fatalf("plan status = %q", report.Plan.Status)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("validation modified the source media")
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 {
		t.Fatalf("validation changed directory entries: %v, %v", entries, err)
	}
}

func TestValidateRejectsAmbiguousAndMismatchedCandidates(t *testing.T) {
	t.Setenv(inspectHelperMode, "json")
	payload := `{"format":{"format_name":"mp4","duration":"12.5"},` +
		`"streams":[{"index":0,"codec_type":"video"},` +
		`{"index":1,"codec_type":"audio"}]}`
	t.Setenv(inspectHelperOutput, payload)
	service := NewValidateService()
	for _, test := range []struct {
		name, candidate, wantCode string
		files                     []string
	}{
		{name: "multiple candidates", candidate: "a.mp4", wantCode: "candidate_not_authorized", files: []string{"a.mp4", "b.mp4"}},
		{name: "candidate mismatch", candidate: "notes.txt", wantCode: "candidate_mismatch", files: []string{"a.mp4", "notes.txt"}},
		{name: "segments blocked", candidate: "camera.flv", wantCode: "candidate_not_authorized", files: []string{"camera.flv"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := validationTestRoot(t, test.files...)
			report, err := service.Validate(context.Background(), ValidateRequest{
				Directory: root, CandidatePath: test.candidate,
				FFprobe: validationTestOptions(), Expectation: validationTestExpectation(),
			})
			if err != nil {
				t.Fatalf("Validate() error = %v", err)
			}
			if len(report.Diagnostics) == 0 || report.Diagnostics[0].Code != test.wantCode {
				t.Fatalf("diagnostics = %#v, want %q", report.Diagnostics, test.wantCode)
			}
			if report.Validation != nil {
				t.Fatal("unauthorized candidate was validated")
			}
		})
	}
}

func TestValidateRequiresExplicitExpectations(t *testing.T) {
	root := validationTestRoot(t, "lecture.mp4")
	_, err := NewValidateService().Validate(context.Background(), ValidateRequest{
		Directory: root, CandidatePath: "lecture.mp4",
		Expectation: media.OutputExpectation{},
	})
	if err == nil || !strings.Contains(err.Error(), "explicit supported container") {
		t.Fatalf("Validate() error = %v, want missing expectation error", err)
	}
}

func TestValidateReportsExpectationMismatchSafely(t *testing.T) {
	t.Setenv(inspectHelperMode, "json")
	payload := `{"format":{"format_name":"mp4","duration":"12.5"},` +
		`"streams":[{"index":0,"codec_type":"video"},{"index":1,"codec_type":"audio"}]}`
	t.Setenv(inspectHelperOutput, payload)
	root := validationTestRoot(t, "lecture.mp4")
	expectation := validationTestExpectation()
	expectation.StreamCounts["audio"] = 2
	report, err := NewValidateService().Validate(context.Background(), ValidateRequest{
		Directory: root, CandidatePath: "lecture.mp4",
		FFprobe: validationTestOptions(), Expectation: expectation,
	})
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if report.Validation != nil || len(report.Diagnostics) != 1 ||
		report.Diagnostics[0].Code != "media_validation_failed" ||
		report.Diagnostics[0].Reason != string(media.ValidationReasonStreamCountsMismatch) {
		t.Fatalf("unexpected validation failure report: %#v", report)
	}
}

func TestResolveRegularCandidateRejectsUnsafePathsAndSymlinks(t *testing.T) {
	root := validationTestRoot(t, "lecture.mp4")
	for _, candidate := range []string{"../outside.mp4", filepath.Join(root, "lecture.mp4")} {
		if _, err := resolveRegularCandidate(root, candidate); err == nil {
			t.Fatalf("resolveRegularCandidate(%q) unexpectedly succeeded", candidate)
		}
	}
	link := filepath.Join(root, "linked.mp4")
	if err := os.Symlink(filepath.Join(root, "lecture.mp4"), link); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	if _, err := resolveRegularCandidate(root, "linked.mp4"); err == nil {
		t.Fatal("symlink candidate unexpectedly accepted")
	}
}

func TestValidatePropagatesCancellation(t *testing.T) {
	root := validationTestRoot(t, "lecture.mp4")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := NewValidateService().Validate(ctx, ValidateRequest{
		Directory: root, CandidatePath: "lecture.mp4",
		FFprobe: validationTestOptions(), Expectation: validationTestExpectation(),
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Validate() error = %v, want context.Canceled", err)
	}
}

func TestValidatePreservesSafeFFprobeDiagnostics(t *testing.T) {
	root := validationTestRoot(t, "lecture.mp4")
	report, err := NewValidateService().Validate(context.Background(), ValidateRequest{
		Directory:     root,
		CandidatePath: "lecture.mp4",
		FFprobe:       recording.FFprobeOptions{Executable: filepath.Join(root, "missing-ffprobe")},
		Expectation:   validationTestExpectation(),
	})
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	found := false
	for _, diagnostic := range report.Diagnostics {
		if diagnostic.Code == "ffprobe_not_found" {
			found = true
		}
	}
	if !found || report.Validation != nil || report.Plan != nil {
		t.Fatalf("missing safe FFprobe diagnostic or unexpected plan: %#v", report)
	}
	encoded, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), `"processing_plan"`) {
		t.Fatalf("incomplete inspection emitted a placeholder plan: %s", encoded)
	}
}

func TestValidateDoesNotEchoAbsoluteCandidatePath(t *testing.T) {
	t.Setenv(inspectHelperMode, "json")
	payload := `{"format":{"format_name":"mp4","duration":"12.5"},` +
		`"streams":[{"index":0,"codec_type":"video"},{"index":1,"codec_type":"audio"}]}`
	t.Setenv(inspectHelperOutput, payload)
	root := validationTestRoot(t, "lecture.mp4")
	absolute := filepath.Join(root, "lecture.mp4")
	report, err := NewValidateService().Validate(context.Background(), ValidateRequest{
		Directory: root, CandidatePath: absolute,
		FFprobe: validationTestOptions(), Expectation: validationTestExpectation(),
	})
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	encoded, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), absolute) || report.CandidatePath != "" {
		t.Fatalf("absolute candidate path leaked: %s", encoded)
	}
}


func TestValidateReportsSymlinkCandidateAsUnsafe(t *testing.T) {
	root := validationTestRoot(t, "lecture.mp4")
	link := filepath.Join(root, "linked.mp4")
	if err := os.Symlink(filepath.Join(root, "lecture.mp4"), link); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	report, err := NewValidateService().Validate(context.Background(), ValidateRequest{
		Directory: root, CandidatePath: "linked.mp4",
		FFprobe: validationTestOptions(), Expectation: validationTestExpectation(),
	})
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if len(report.Diagnostics) != 1 || report.Diagnostics[0].Code != "unsafe_candidate_path" {
		t.Fatalf("symlink was not reported as unsafe: %#v", report.Diagnostics)
	}
}
