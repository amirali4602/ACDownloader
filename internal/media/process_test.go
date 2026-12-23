package media

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/amirali4602/ACDownloader/internal/recording"
)

const (
	mediaModeEnv         = "ACDOWNLOADER_TEST_MEDIA_MODE"
	mediaProbeEnv        = "ACDOWNLOADER_TEST_MEDIA_PROBE"
	mediaMutationPathEnv = "ACDOWNLOADER_TEST_MEDIA_MUTATION_PATH"
)

func init() {
	mode := os.Getenv(mediaModeEnv)
	if mode != "" && hasArgument("--label") {
		if argumentValue("--label") != "two arguments stay separate" {
			os.Exit(9)
		}
		switch mode {
		case "success":
			path := os.Args[len(os.Args)-1]
			_ = os.WriteFile(path, []byte("synthetic media bytes"), 0o600)
		case "empty":
			_ = os.WriteFile(os.Args[len(os.Args)-1], nil, 0o600)
		case "large_stderr":
			_, _ = os.Stderr.WriteString(strings.Repeat("x", 4096))
		case "failure":
			_, _ = os.Stderr.WriteString("secret diagnostic must not escape")
			os.Exit(7)
		case "sleep":
			time.Sleep(2 * time.Second)
		case "large":
			_, _ = os.Stdout.WriteString(strings.Repeat("x", 4096))
		default:
			os.Exit(8)
		}
		os.Exit(0)
	}
	if path := os.Getenv(mediaMutationPathEnv); path != "" {
		_ = os.WriteFile(path, []byte("mutated bytes"), 0o600)
	}
	if payload := os.Getenv(mediaProbeEnv); payload != "" {
		_, _ = os.Stdout.WriteString(payload)
		os.Exit(0)
	}
}

func hasArgument(want string) bool {
	return slices.Contains(os.Args[1:], want)
}

func argumentValue(want string) string {
	for index, arg := range os.Args[1:] {
		if arg == want && index+2 <= len(os.Args)-1 {
			return os.Args[index+2]
		}
	}
	return ""
}

func validProbeJSON() string {
	return `{"format":{"format_name":"mov,mp4,m4a","nb_streams":2,"duration":"12.5"},"streams":[{"index":0,"codec_type":"video","codec_name":"h264"},{"index":1,"codec_type":"audio","codec_name":"aac"}]}`
}

func testExpectation() OutputExpectation {
	return OutputExpectation{
		Container:    "mp4",
		StreamCounts: map[string]int{"video": 1, "audio": 1},
		MinDuration:  10 * time.Second,
		MaxDuration:  20 * time.Second,
	}
}

func testOptions(t *testing.T, mode string) FFmpegOptions {
	t.Helper()
	t.Setenv(mediaModeEnv, mode)
	t.Setenv(mediaProbeEnv, validProbeJSON())
	return FFmpegOptions{
		Executable:     os.Args[0],
		Timeout:        5 * time.Second,
		MaxOutputBytes: 1024,
		FFprobe: recording.FFprobeOptions{
			Executable:     os.Args[0],
			Timeout:        5 * time.Second,
			MaxOutputBytes: 4096,
		},
	}
}

func testArgs() []string {
	return []string{"--label", "two arguments stay separate"}
}

func TestProcessValidatesAndPublishesOutput(t *testing.T) {
	destination := filepath.Join(t.TempDir(), "lecture output.mp4")
	validation, err := Process(context.Background(), testOptions(t, "success"), destination,
		testExpectation(), false, testArgs)
	if err != nil {
		t.Fatalf("Process() error = %v", err)
	}
	if validation.DurationSeconds != 12.5 || validation.StreamCounts["video"] != 1 ||
		validation.StreamCounts["audio"] != 1 {
		t.Fatalf("unexpected validation: %+v", validation)
	}
	if info, err := os.Stat(destination); err != nil || info.Size() == 0 {
		t.Fatalf("published output is missing or empty: info=%v err=%v", info, err)
	}
}

func TestProcessPreservesExistingOutputOnFailure(t *testing.T) {
	for _, mode := range []string{"failure", "empty"} {
		t.Run(mode, func(t *testing.T) {
			destination := filepath.Join(t.TempDir(), "existing.mp4")
			if err := os.WriteFile(destination, []byte("previous valid output"), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := Process(context.Background(), testOptions(t, mode), destination,
				testExpectation(), true, testArgs)
			if err == nil {
				t.Fatal("Process() unexpectedly succeeded")
			}
			content, readErr := os.ReadFile(destination)
			if readErr != nil || string(content) != "previous valid output" {
				t.Fatalf("previous output was not preserved: %q, %v", content, readErr)
			}
			entries, readErr := os.ReadDir(filepath.Dir(destination))
			if readErr != nil {
				t.Fatal(readErr)
			}
			if len(entries) != 1 {
				t.Fatalf("temporary output was not cleaned up: %v", entries)
			}
		})
	}
}

func TestProcessOverwritesOnlyWhenExplicitlyRequested(t *testing.T) {
	destination := filepath.Join(t.TempDir(), "existing.mp4")
	if err := os.WriteFile(destination, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Process(context.Background(), testOptions(t, "success"), destination,
		testExpectation(), true, testArgs); err != nil {
		t.Fatalf("explicit overwrite failed: %v", err)
	}
	content, err := os.ReadFile(destination)
	if err != nil || string(content) != "synthetic media bytes" {
		t.Fatalf("destination was not replaced: %q, %v", content, err)
	}
}

func TestProcessRejectsExistingOutputWithoutOverwrite(t *testing.T) {
	destination := filepath.Join(t.TempDir(), "existing.mp4")
	if err := os.WriteFile(destination, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Process(context.Background(), testOptions(t, "success"), destination,
		testExpectation(), false, testArgs)
	if !errors.Is(err, ErrDestinationExists) {
		t.Fatalf("error = %v, want ErrDestinationExists", err)
	}
}

func TestProcessTimeoutCancellationAndOutputLimit(t *testing.T) {
	t.Run("timeout", func(t *testing.T) {
		options := testOptions(t, "sleep")
		options.Timeout = 30 * time.Millisecond
		_, err := Process(context.Background(), options, filepath.Join(t.TempDir(), "out.mp4"),
			testExpectation(), false, testArgs)
		if !errors.Is(err, ErrProcessTimeout) {
			t.Fatalf("error = %v, want ErrProcessTimeout", err)
		}
	})
	t.Run("cancel", func(t *testing.T) {
		options := testOptions(t, "sleep")
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := Process(ctx, options, filepath.Join(t.TempDir(), "out.mp4"),
			testExpectation(), false, testArgs)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want context.Canceled", err)
		}
	})
	for _, mode := range []string{"large", "large_stderr"} {
		t.Run(mode, func(t *testing.T) {
			options := testOptions(t, mode)
			options.MaxOutputBytes = 128
			_, err := Process(context.Background(), options, filepath.Join(t.TempDir(), "out.mp4"),
				testExpectation(), false, testArgs)
			if !errors.Is(err, ErrProcessOutputTooLarge) {
				t.Fatalf("error = %v, want ErrProcessOutputTooLarge", err)
			}
		})
	}
}

func TestProcessDoesNotExposeChildDiagnostics(t *testing.T) {
	_, err := Process(context.Background(), testOptions(t, "failure"),
		filepath.Join(t.TempDir(), "out.mp4"), testExpectation(), false, testArgs)
	if !errors.Is(err, ErrProcessFailed) || strings.Contains(err.Error(), "secret diagnostic") {
		t.Fatalf("unsafe process error: %v", err)
	}
}

func TestValidateOutputChecksContainerStreamsAndDuration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "candidate.mp4")
	if err := os.WriteFile(path, []byte("synthetic"), 0o600); err != nil {
		t.Fatal(err)
	}
	options := recording.FFprobeOptions{Executable: os.Args[0]}
	t.Setenv(mediaProbeEnv, validProbeJSON())
	if _, err := ValidateOutput(context.Background(), path, options, testExpectation()); err != nil {
		t.Fatalf("valid output rejected: %v", err)
	}
	mkvExpectation := testExpectation()
	mkvExpectation.Container = "mkv"
	t.Setenv(
		mediaProbeEnv,
		`{"format":{"format_name":"matroska","duration":"12.5"},"streams":[{"index":0,"codec_type":"video"},{"index":1,"codec_type":"audio"}]}`,
	)
	if _, err := ValidateOutput(context.Background(), path, options, mkvExpectation); err != nil {
		t.Fatalf("valid MKV output rejected: %v", err)
	}
	tests := []struct {
		name     string
		payload  string
		expected OutputExpectation
	}{
		{
			"wrong container",
			`{"format":{"format_name":"matroska","duration":"12.5"},"streams":[{"index":0,"codec_type":"video"},{"index":1,"codec_type":"audio"}]}`,
			testExpectation(),
		},
		{
			"missing audio",
			`{"format":{"format_name":"mp4","duration":"12.5"},"streams":[{"index":0,"codec_type":"video"}]}`,
			testExpectation(),
		},
		{
			"zero duration",
			`{"format":{"format_name":"mp4","duration":"0"},"streams":[{"index":0,"codec_type":"video"},{"index":1,"codec_type":"audio"}]}`,
			testExpectation(),
		},
		{
			"truncated probe",
			`{"format":{"format_name":"mp4","duration":"12.5"},"streams":[`,
			testExpectation(),
		},
		{
			"duration implausible",
			`{"format":{"format_name":"mp4","duration":"99"},"streams":[{"index":0,"codec_type":"video"},{"index":1,"codec_type":"audio"}]}`,
			testExpectation(),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv(mediaProbeEnv, test.payload)
			_, err := ValidateOutput(context.Background(), path, options, test.expected)
			if !errors.Is(err, ErrValidationFailed) {
				t.Fatalf("error = %v, want ErrValidationFailed", err)
			}
		})
	}
}

func TestValidateOutputRejectsEmptyAndNonRegularFiles(t *testing.T) {
	empty := filepath.Join(t.TempDir(), "empty.mp4")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateOutput(context.Background(), empty,
		recording.FFprobeOptions{Executable: os.Args[0]}, testExpectation()); !errors.Is(err, ErrValidationFailed) {
		t.Fatalf("empty file error = %v", err)
	}
	if _, err := ValidateOutput(context.Background(), t.TempDir(),
		recording.FFprobeOptions{Executable: os.Args[0]}, testExpectation()); !errors.Is(err, ErrValidationFailed) {
		t.Fatalf("directory error = %v", err)
	}
}

func TestProcessRejectsInvalidRequestAndMissingExecutable(t *testing.T) {
	_, err := Process(context.Background(), FFmpegOptions{Executable: filepath.Join(t.TempDir(), "missing")},
		filepath.Join(t.TempDir(), "out.mp4"), testExpectation(), false, testArgs)
	if !errors.Is(err, ErrExecutableNotFound) {
		t.Fatalf("missing executable error = %v", err)
	}
	_, err = Process(context.Background(), testOptions(t, "success"),
		filepath.Join(t.TempDir(), "out.mp4"), OutputExpectation{}, false, testArgs)
	if !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("invalid request error = %v", err)
	}
}
