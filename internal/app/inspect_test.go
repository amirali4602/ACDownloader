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

	"github.com/amirali4602/ACDownloader/internal/recording"
)

const inspectHelperMode = "ACDOWNLOADER_APP_TEST_FFPROBE_MODE"
const inspectHelperOutput = "ACDOWNLOADER_APP_TEST_FFPROBE_OUTPUT"
const inspectHelperNoStartOutput = "ACDOWNLOADER_APP_TEST_FFPROBE_NO_START_OUTPUT"

func init() {
	switch os.Getenv(inspectHelperMode) {
	case "json":
		output := os.Getenv(inspectHelperOutput)
		for _, argument := range os.Args {
			if strings.Contains(argument, "z-no-start.mp4") {
				output = os.Getenv(inspectHelperNoStartOutput)
			}
		}
		_, _ = os.Stdout.WriteString(output)
		os.Exit(0)
	case "failure":
		_, _ = os.Stderr.WriteString("sensitive ffprobe stderr must not appear in reports")
		os.Exit(9)
	case "sleep":
		time.Sleep(2 * time.Second)
		os.Exit(0)
	}
}

func TestInspectEmptyDirectoryProducesDeterministicNoMediaReport(t *testing.T) {
	root := t.TempDir()
	service := NewInspectService()
	first, err := service.Inspect(context.Background(), InspectRequest{Directory: root})
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	second, err := service.Inspect(context.Background(), InspectRequest{Directory: root})
	if err != nil {
		t.Fatalf("second Inspect() error = %v", err)
	}
	firstJSON, err := json.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	secondJSON, err := json.Marshal(second)
	if err != nil {
		t.Fatal(err)
	}
	if string(firstJSON) != string(secondJSON) {
		t.Fatal("inspection report is not deterministic")
	}
	if first.SchemaVersion != InspectionReportSchemaVersion {
		t.Fatalf("schema version = %d", first.SchemaVersion)
	}
	if first.Plan == nil {
		t.Fatal("expected a no-media processing plan")
	}
}

func TestInspectReportsUnknownAssetWithoutReadingItsContents(t *testing.T) {
	root := t.TempDir()
	secret := []byte("private session=do-not-copy")
	if err := os.WriteFile(filepath.Join(root, "opaque.bin"), secret, 0o600); err != nil {
		t.Fatal(err)
	}
	report, err := NewInspectService().Inspect(context.Background(), InspectRequest{Directory: root})
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	if len(report.Manifest.Assets) != 1 || report.Manifest.Assets[0].Path != "opaque.bin" {
		t.Fatalf("unexpected manifest: %#v", report.Manifest)
	}
	encoded, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if contains := string(encoded); contains == "" || strings.Contains(contains, "do-not-copy") {
		t.Fatal("inspection report exposed arbitrary asset contents")
	}
}

func TestInspectRejectsInvalidRoot(t *testing.T) {
	_, err := NewInspectService().Inspect(context.Background(), InspectRequest{Directory: filepath.Join(t.TempDir(), "missing")})
	if err == nil {
		t.Fatal("expected invalid root error")
	}
}

func TestInspectHonorsCancellation(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "opaque.bin"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := NewInspectService().Inspect(ctx, InspectRequest{Directory: root})
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("Inspect() error = %v, want context.Canceled", err)
	}
}

func TestInspectBuildsEvidenceBackedPlansForMediaCandidates(t *testing.T) {
	payload := `{"format":{"format_name":"mov,mp4,m4a","start_time":"0.0","duration":"12.0"},"streams":[{"index":0,"codec_type":"video","codec_name":"h264"}]}`
	t.Setenv(inspectHelperMode, "json")
	t.Setenv(inspectHelperOutput, payload)

	for _, test := range []struct {
		name       string
		mediaFiles []string
		wantStatus string
	}{
		{name: "single mp4", mediaFiles: []string{"lecture.mp4"}, wantStatus: "validation_required"},
		{name: "multiple mp4", mediaFiles: []string{"a.mp4", "b.mp4"}, wantStatus: "ambiguous_media_candidates"},
		{name: "segments remain blocked", mediaFiles: []string{"camera.flv", "screen.f4v"}, wantStatus: "reconstruction_blocked"},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			xml := []byte(`<root><Message time="100"><Number>42</Number></Message></root>`)
			if err := os.WriteFile(filepath.Join(root, "indexstream.xml"), xml, 0o600); err != nil {
				t.Fatal(err)
			}
			for _, name := range test.mediaFiles {
				if err := os.WriteFile(filepath.Join(root, name), []byte("fake media"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			report, err := NewInspectService().Inspect(context.Background(), InspectRequest{
				Directory: root,
				FFprobe:   recording.FFprobeOptions{Executable: os.Args[0]},
			})
			if err != nil {
				t.Fatalf("Inspect() error = %v", err)
			}
			if report.Plan == nil || string(report.Plan.Status) != test.wantStatus {
				t.Fatalf("processing plan = %#v, want status %q", report.Plan, test.wantStatus)
			}
			if len(report.Diagnostics) != 0 {
				t.Fatalf("unexpected diagnostics: %#v", report.Diagnostics)
			}
		})
	}
}

func TestInspectReportsMalformedXMLAsSafeDiagnostic(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "indexstream.xml"), []byte("<root><Message>"), 0o600); err != nil {
		t.Fatal(err)
	}
	report, err := NewInspectService().Inspect(context.Background(), InspectRequest{Directory: root})
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	foundXMLFailure := false
	for _, diagnostic := range report.Diagnostics {
		if diagnostic.Code == "xml_parse_failed" {
			foundXMLFailure = true
		}
	}
	if !foundXMLFailure {
		t.Fatalf("missing XML parse diagnostic: %#v", report.Diagnostics)
	}
	if report.Plan != nil {
		t.Fatalf("expected incomplete evidence to omit the processing plan: %#v", report.Plan)
	}
	foundIncompletePlan := false
	for _, diagnostic := range report.Diagnostics {
		if diagnostic.Code == "processing_plan_incomplete_evidence" {
			foundIncompletePlan = true
		}
	}
	if !foundIncompletePlan {
		t.Fatalf("missing incomplete-plan diagnostic: %#v", report.Diagnostics)
	}
}

func TestInspectReportsMissingFFprobeAsSafeDiagnostic(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "lecture.mp4"), []byte("fake media"), 0o600); err != nil {
		t.Fatal(err)
	}
	report, err := NewInspectService().Inspect(context.Background(), InspectRequest{
		Directory: root,
		FFprobe: recording.FFprobeOptions{
			Executable: filepath.Join(root, "missing-ffprobe"),
		},
	})
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	found := false
	for _, diagnostic := range report.Diagnostics {
		if diagnostic.Code == "ffprobe_not_found" {
			found = true
		}
	}
	if !found || report.Plan != nil {
		t.Fatalf("missing FFprobe was not represented safely: %#v", report)
	}
}

func TestInspectDoesNotExposeFFprobeFailureDiagnostics(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "lecture.mp4"), []byte("fake media"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(inspectHelperMode, "failure")
	report, err := NewInspectService().Inspect(context.Background(), InspectRequest{
		Directory: root,
		FFprobe:   recording.FFprobeOptions{Executable: os.Args[0]},
	})
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	encoded, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "sensitive ffprobe stderr") {
		t.Fatal("raw FFprobe stderr leaked into inspection report")
	}
	found := false
	for _, diagnostic := range report.Diagnostics {
		if diagnostic.Code == "ffprobe_failed" {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing FFprobe failure diagnostic: %#v", report.Diagnostics)
	}
}

func TestInspectPropagatesFFprobeCancellation(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "lecture.mp4"), []byte("fake media"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(inspectHelperMode, "sleep")
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	_, err := NewInspectService().Inspect(ctx, InspectRequest{
		Directory: root,
		FFprobe:   recording.FFprobeOptions{Executable: os.Args[0]},
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Inspect() error = %v, want context.DeadlineExceeded", err)
	}
}

func TestInspectCorrelationPreservesNoCandidateIndexesAcrossMedia(t *testing.T) {
	t.Setenv(inspectHelperMode, "json")
	t.Setenv(inspectHelperOutput, `{
		"format": {"format_name": "mov,mp4,m4a", "start_time": "0.0"},
		"streams": [{"index": 0, "codec_type": "video", "codec_name": "h264"}]
	}`)
	t.Setenv(inspectHelperNoStartOutput, `{
		"format": {"format_name": "mov,mp4,m4a"},
		"streams": [{"index": 0, "codec_type": "video", "codec_name": "h264"}]
	}`)
	root := t.TempDir()
	xml := []byte(`<root><Message time="100"><Number>42</Number></Message></root>`)
	if err := os.WriteFile(filepath.Join(root, "indexstream.xml"), xml, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.mp4", "z-no-start.mp4"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("fake media"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	report, err := NewInspectService().Inspect(context.Background(), InspectRequest{
		Directory: root,
		FFprobe:   recording.FFprobeOptions{Executable: os.Args[0]},
	})
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	if report.Plan == nil || string(report.Plan.Status) != "ambiguous_media_candidates" {
		t.Fatalf("unexpected plan after no-candidate relationship: %#v", report.Plan)
	}
	foundNoCandidate := false
	for _, relationship := range report.Correlation.Relationships {
		if relationship.Status == recording.CorrelationNoCandidate {
			foundNoCandidate = true
			if relationship.MediaObservationIndex != -1 {
				t.Fatalf("no-candidate relationship index = %d, want -1", relationship.MediaObservationIndex)
			}
		}
	}
	if !foundNoCandidate {
		t.Fatalf("expected a no-candidate relationship: %#v", report.Correlation.Relationships)
	}
}
