package recording

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const helperModeEnv = "ACDOWNLOADER_TEST_FFPROBE_MODE"
const helperOutputEnv = "ACDOWNLOADER_TEST_FFPROBE_OUTPUT"

func init() {
	mode := os.Getenv(helperModeEnv)
	if mode == "" {
		return
	}
	switch mode {
	case "json":
		_, _ = os.Stdout.WriteString(os.Getenv(helperOutputEnv))
	case "failure":
		_, _ = os.Stderr.WriteString("sensitive ffprobe diagnostic should not escape")
		os.Exit(9)
	case "sleep":
		time.Sleep(2 * time.Second)
	case "large":
		_, _ = os.Stdout.WriteString(strings.Repeat("x", 4096))
	case "large_stderr":
		_, _ = os.Stderr.WriteString(strings.Repeat("x", 4096))
	default:
		os.Exit(10)
	}
	os.Exit(0)
}

func helperOptions(t *testing.T, mode, output string) FFprobeOptions {
	t.Helper()
	t.Setenv(helperModeEnv, mode)
	t.Setenv(helperOutputEnv, output)
	return FFprobeOptions{Executable: os.Args[0], Timeout: 10 * time.Second, MaxOutputBytes: 4096}
}

func mediaFixture(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "recording with spaces.mp4")
	if err := os.WriteFile(
		path,
		[]byte("not a real media file; helper executable supplies probe data"),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestInspectMediaMapsAllowlistedMultiStreamFields(t *testing.T) {
	payload := `{
		"format": {"format_name":"mov,mp4,m4a", "format_long_name":"QuickTime / MOV", "nb_streams":2,
			"start_time":"0.000000", "duration":"12.500000", "size":"123456", "bit_rate":"79011",
			"tags":{"comment":"must not leak"}},
		"streams": [
			{"index":1, "codec_type":"audio", "codec_name":"aac", "sample_rate":"48000", "channels":2,
				"channel_layout":"stereo", "time_base":"1/48000", "duration":"12.5", "bit_rate":"128000",
				"tags":{"title":"secret"}},
			{"index":0, "codec_type":"video", "codec_name":"h264", "profile":"High", "width":1920,
				"height":1080, "pix_fmt":"yuv420p", "avg_frame_rate":"25/1", "r_frame_rate":"25/1",
				"time_base":"1/12800", "duration":"12.5"}
		]}`
	options := helperOptions(t, "json", payload)
	inspection, err := InspectMedia(context.Background(), mediaFixture(t), options)
	if err != nil {
		t.Fatalf("InspectMedia() error = %v", err)
	}
	if inspection.SchemaVersion != MediaInspectionSchemaVersion ||
		inspection.Format.Name != "mov,mp4,m4a" {
		t.Fatalf("unexpected inspection: %+v", inspection)
	}
	if len(inspection.Streams) != 2 || inspection.Streams[0].Index != 0 ||
		inspection.Streams[1].Index != 1 {
		t.Fatalf("streams were not normalized by index: %+v", inspection.Streams)
	}
	if inspection.Streams[0].WidthPixels == nil || *inspection.Streams[0].WidthPixels != 1920 ||
		inspection.Streams[1].SampleRateHz == nil || *inspection.Streams[1].SampleRateHz != "48000" {
		t.Fatalf("missing video/audio facts: %+v", inspection.Streams)
	}
	encoded, err := json.Marshal(inspection)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "must not leak") ||
		strings.Contains(string(encoded), "secret") {
		t.Fatalf("unapproved FFprobe tags leaked: %s", encoded)
	}
}

func TestInspectMediaHandlesOptionalFieldsAndStableJSON(t *testing.T) {
	payload := `{"streams":[{"index":0,"codec_type":"video","codec_name":"h264"}]}`
	options := helperOptions(t, "json", payload)
	first, err := InspectMedia(context.Background(), mediaFixture(t), options)
	if err != nil {
		t.Fatal(err)
	}
	second, err := InspectMedia(context.Background(), mediaFixture(t), options)
	if err != nil {
		t.Fatal(err)
	}
	one, err := json.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	two, err := json.Marshal(second)
	if err != nil {
		t.Fatal(err)
	}
	if string(one) != string(two) || first.Streams[0].WidthPixels != nil {
		t.Fatalf("unexpected optional/stability behavior: %s != %s", one, two)
	}
}

func TestInspectMediaRejectsMalformedOrTrailingJSON(t *testing.T) {
	for _, payload := range []string{`{"streams":[`, `{} {}`, `{}`, `null`} {
		t.Run(payload, func(t *testing.T) {
			options := helperOptions(t, "json", payload)
			_, err := InspectMedia(context.Background(), mediaFixture(t), options)
			if !errors.Is(err, ErrFFprobeInvalidJSON) {
				t.Fatalf("error = %v, want ErrFFprobeInvalidJSON", err)
			}
		})
	}
}

func TestInspectMediaClassifiesProcessFailureWithoutLeakingStderr(t *testing.T) {
	options := helperOptions(t, "failure", "")
	_, err := InspectMedia(context.Background(), mediaFixture(t), options)
	if !errors.Is(err, ErrFFprobeFailed) || strings.Contains(err.Error(), "sensitive") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestInspectMediaClassifiesMissingExecutable(t *testing.T) {
	options := FFprobeOptions{Executable: filepath.Join(t.TempDir(), "missing-ffprobe")}
	_, err := InspectMedia(context.Background(), mediaFixture(t), options)
	if !errors.Is(err, ErrFFprobeNotFound) {
		t.Fatalf("error = %v, want ErrFFprobeNotFound", err)
	}
}

func TestInspectMediaTimeoutAndCancellation(t *testing.T) {
	t.Run("timeout", func(t *testing.T) {
		options := helperOptions(t, "sleep", "")
		options.Timeout = 30 * time.Millisecond
		_, err := InspectMedia(context.Background(), mediaFixture(t), options)
		if !errors.Is(err, ErrFFprobeTimeout) {
			t.Fatalf("error = %v, want ErrFFprobeTimeout", err)
		}
	})
	t.Run("cancel", func(t *testing.T) {
		options := helperOptions(t, "sleep", "")
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := InspectMedia(ctx, mediaFixture(t), options)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want context.Canceled", err)
		}
	})
}

func TestInspectMediaBoundsOutput(t *testing.T) {
	for _, mode := range []string{"large", "large_stderr"} {
		t.Run(mode, func(t *testing.T) {
			options := helperOptions(t, mode, "")
			options.MaxOutputBytes = 128
			_, err := InspectMedia(context.Background(), mediaFixture(t), options)
			if !errors.Is(err, ErrFFprobeOutputTooLarge) {
				t.Fatalf("error = %v, want ErrFFprobeOutputTooLarge", err)
			}
		})
	}
}

func TestInspectMediaRejectsNonLocalAndNonRegularInputs(t *testing.T) {
	if _, err := InspectMedia(
		context.Background(), "https://example.test/video.mp4", FFprobeOptions{},
	); !errors.Is(err, ErrMediaPathNotLocal) {
		t.Fatalf("URL error = %v", err)
	}
	directory := t.TempDir()
	if _, err := InspectMedia(
		context.Background(), directory, FFprobeOptions{},
	); !errors.Is(err, ErrMediaFileNotRegular) {
		t.Fatalf("directory error = %v", err)
	}
	if _, err := InspectMedia(
		context.Background(), "", FFprobeOptions{},
	); !errors.Is(err, ErrMediaPathEmpty) {
		t.Fatalf("empty path error = %v", err)
	}
}

func TestInspectMediaRejectsSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require elevated privileges on Windows")
	}
	file := mediaFixture(t)
	link := filepath.Join(t.TempDir(), "link.mp4")
	if err := os.Symlink(file, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	options := helperOptions(t, "json", `{}`)
	if _, err := InspectMedia(
		context.Background(), link, options,
	); !errors.Is(err, ErrMediaFileNotRegular) {
		t.Fatalf("symlink error = %v", err)
	}
}
