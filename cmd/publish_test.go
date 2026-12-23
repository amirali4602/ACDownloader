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

func TestPublishMP4CommandEmitsVersionedJSON(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "lecture.mp4"), []byte("synthetic MP4"), 0o600); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(t.TempDir(), "published.mp4")
	t.Setenv(validateCommandHelperMode, "json")
	payload := `{"format":{"format_name":"mp4","duration":"12.5"},` +
		`"streams":[{"index":0,"codec_type":"video"},{"index":1,"codec_type":"audio"}]}`
	t.Setenv(validateCommandHelperOutput, payload)

	output := new(bytes.Buffer)
	publishMPCmd.SetOut(output)
	publishMPCmd.SetContext(context.Background())
	t.Cleanup(func() {
		publishMPCmd.SetOut(nil)
		for name, value := range map[string]string{
			"container": "", "expect-video": "-1", "expect-audio": "-1",
			"ffprobe": "", "overwrite": "false", "max-bytes": "0",
		} {
			_ = publishMPCmd.Flags().Set(name, value)
		}
		publishContainer = ""
		publishVideoStreams, publishAudioStreams = -1, -1
		publishFFprobePath = ""
		publishOverwrite, publishMaxBytes = false, 0
	})
	for name, value := range map[string]string{
		"container": "mp4", "expect-video": "1", "expect-audio": "1", "ffprobe": os.Args[0],
	} {
		if err := publishMPCmd.Flags().Set(name, value); err != nil {
			t.Fatal(err)
		}
	}
	publishContainer = "mp4"
	publishVideoStreams, publishAudioStreams = 1, 1
	publishFFprobePath = os.Args[0]

	if err := publishMPCmd.RunE(publishMPCmd, []string{root, "lecture.mp4", destination}); err != nil {
		t.Fatalf("publish-mp4 command error = %v", err)
	}
	var report app.PublishReport
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatalf("command did not emit JSON: %v", err)
	}
	if report.SchemaVersion != app.PublishReportSchemaVersion || report.SHA256 == "" ||
		report.OutputName != "published.mp4" {
		t.Fatalf("unexpected publication report: %#v", report)
	}
}
