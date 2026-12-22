package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/amirali4602/ACDownloader/internal/app"
)

func TestValidateCommandEmitsVersionedJSON(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "lecture.mp4"), []byte("synthetic media"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ACDOWNLOADER_APP_TEST_FFPROBE_MODE", "json")
	payload := `{"format":{"format_name":"mp4","duration":"12.5"},` +
		`"streams":[{"index":0,"codec_type":"video"},{"index":1,"codec_type":"audio"}]}`
	t.Setenv("ACDOWNLOADER_APP_TEST_FFPROBE_OUTPUT", payload)

	output := new(bytes.Buffer)
	validateCmd.SetOut(output)
	validateCmd.SetContext(context.Background())
	t.Cleanup(func() {
		validateCmd.SetOut(nil)
		for _, name := range []string{"container", "expect-video", "expect-audio", "ffprobe"} {
			_ = validateCmd.Flags().Set(name, map[string]string{
				"container": "", "expect-video": "-1", "expect-audio": "-1", "ffprobe": "",
			}[name])
		}
	})

	for name, value := range map[string]string{
		"container": "mp4", "expect-video": "1", "expect-audio": "1", "ffprobe": os.Args[0],
	} {
		if err := validateCmd.Flags().Set(name, value); err != nil {
			t.Fatal(err)
		}
	}
	validateContainer = "mp4"
	validateVideoStreams = 1
	validateAudioStreams = 1
	validateFFprobePath = os.Args[0]

	if err := validateCmd.RunE(validateCmd, []string{root, "lecture.mp4"}); err != nil {
		t.Fatalf("validate command error = %v", err)
	}
	var report app.ValidationReport
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatalf("validate command did not emit JSON: %v", err)
	}
	if report.SchemaVersion != app.ValidationReportSchemaVersion || report.Validation == nil {
		t.Fatalf("unexpected validation report: %#v", report)
	}
}
