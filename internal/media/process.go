package media

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/amirali4602/ACDownloader/internal/recording"
)

const (
	defaultTimeout = 30 * time.Minute
	maxTimeout = 6 * time.Hour
	defaultOutputLimit int64 = 1 << 20
	maxOutputLimit int64 = 16 << 20
)

var (
	ErrExecutableNotFound = errors.New("ffmpeg executable not found")
	ErrProcessFailed = errors.New("ffmpeg process failed")
	ErrProcessTimeout = errors.New("ffmpeg execution timed out")
	ErrProcessOutputTooLarge = errors.New("ffmpeg output exceeded the configured limit")
	ErrInvalidRequest = errors.New("invalid media processing request")
	ErrDestinationExists = errors.New("media output already exists")
	ErrValidationFailed = errors.New("media output validation failed")
)

type FFmpegOptions struct {
	Executable string
	Timeout time.Duration
	MaxOutputBytes int64
	FFprobe recording.FFprobeOptions
}

type OutputExpectation struct {
	Container string
	StreamCounts map[string]int
	MinDuration time.Duration
	MaxDuration time.Duration
}

type OutputValidation struct {
	FormatName string
	DurationSeconds float64
	StreamCounts map[string]int
}

type boundedOutput struct {
	written int64
	limit int64
}

func (b *boundedOutput) Write(p []byte) (int, error) {
	remaining := b.limit - b.written
	if remaining <= 0 {
		return 0, ErrProcessOutputTooLarge
	}
	if int64(len(p)) > remaining {
		b.written += remaining
		return int(remaining), ErrProcessOutputTooLarge
	}
	b.written += int64(len(p))
	return len(p), nil
}

// Process runs FFmpeg without a shell, writes to a unique sibling temporary
// file, validates it independently with FFprobe, then atomically publishes it.
// buildArgs receives the temporary output path; arguments and diagnostics are
// never included in returned errors.
func Process(
	ctx context.Context,
	options FFmpegOptions,
	destination string,
	expected OutputExpectation,
	overwrite bool,
	buildArgs func(outputPath string) []string,
) (OutputValidation, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if strings.TrimSpace(destination) == "" || buildArgs == nil || !validExpectation(expected) {
		return OutputValidation{}, ErrInvalidRequest
	}
	absolute, err := filepath.Abs(destination)
	if err != nil {
		return OutputValidation{}, ErrInvalidRequest
	}
	info, err := os.Lstat(absolute)
	if err == nil {
		if !info.Mode().IsRegular() {
			return OutputValidation{}, ErrInvalidRequest
		}
		if !overwrite {
			return OutputValidation{}, ErrDestinationExists
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return OutputValidation{}, ErrInvalidRequest
	}
	dir := filepath.Dir(absolute)
	dirInfo, err := os.Stat(dir)
	if err != nil || !dirInfo.IsDir() {
		return OutputValidation{}, ErrInvalidRequest
	}
	extension := filepath.Ext(absolute)
	if extension == "" {
		return OutputValidation{}, ErrInvalidRequest
	}
	stem := strings.TrimSuffix(filepath.Base(absolute), extension)
	temporary, err := os.CreateTemp(dir, "."+stem+"-*.tmp"+extension)
	if err != nil {
		return OutputValidation{}, ErrInvalidRequest
	}
	temporaryPath := temporary.Name()
	if err := temporary.Close(); err != nil {
		_ = os.Remove(temporaryPath)
		return OutputValidation{}, ErrInvalidRequest
	}
	if err := os.Remove(temporaryPath); err != nil {
		return OutputValidation{}, ErrInvalidRequest
	}
	defer func() { _ = os.Remove(temporaryPath) }()

	executable, err := resolveExecutable(options.Executable)
	if err != nil {
		return OutputValidation{}, err
	}
	args := buildArgs(temporaryPath)
	if len(args) == 0 {
		return OutputValidation{}, ErrInvalidRequest
	}
	timeout := options.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	if timeout > maxTimeout {
		timeout = maxTimeout
	}
	limit := options.MaxOutputBytes
	if limit <= 0 {
		limit = defaultOutputLimit
	}
	if limit > maxOutputLimit {
		limit = maxOutputLimit
	}
	commandContext, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	command := exec.CommandContext(commandContext, executable, args...)
	stdout := &boundedOutput{limit: limit}
	stderr := &boundedOutput{limit: limit}
	command.Stdout = stdout
	command.Stderr = stderr
	if err := command.Run(); err != nil {
		if errors.Is(err, ErrProcessOutputTooLarge) {
			return OutputValidation{}, ErrProcessOutputTooLarge
		}
		if errors.Is(commandContext.Err(), context.DeadlineExceeded) {
			return OutputValidation{}, ErrProcessTimeout
		}
		if errors.Is(commandContext.Err(), context.Canceled) {
			return OutputValidation{}, context.Canceled
		}
		return OutputValidation{}, ErrProcessFailed
	}
	validation, err := ValidateOutput(commandContext, temporaryPath, options.FFprobe, expected)
	if err != nil {
		return OutputValidation{}, err
	}
	if err := promoteFile(temporaryPath, absolute, overwrite); err != nil {
		if errors.Is(err, os.ErrExist) {
			return OutputValidation{}, ErrDestinationExists
		}
		return OutputValidation{}, ErrInvalidRequest
	}
	return validation, nil
}

func resolveExecutable(configured string) (string, error) {
	name := strings.TrimSpace(configured)
	if name == "" {
		name = "ffmpeg"
	}
	path, err := exec.LookPath(name)
	if err != nil {
		return "", ErrExecutableNotFound
	}
	return path, nil
}

// ValidateOutput checks file properties and independent FFprobe facts against
// explicit operation expectations. It never trusts an extension or exit code.
func ValidateOutput(
	ctx context.Context,
	path string,
	options recording.FFprobeOptions,
	expected OutputExpectation,
) (OutputValidation, error) {
	if !validExpectation(expected) {
		return OutputValidation{}, ErrInvalidRequest
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return OutputValidation{}, fmt.Errorf("%w: output is missing, empty or not regular", ErrValidationFailed)
	}
	inspection, err := recording.InspectMedia(ctx, path, options)
	if err != nil {
		return OutputValidation{}, fmt.Errorf("%w: media inspection failed", ErrValidationFailed)
	}
	formatName := strings.ToLower(inspection.Format.Name)
	if !containerMatches(formatName, expected.Container) {
		return OutputValidation{}, fmt.Errorf("%w: unsupported or unexpected container", ErrValidationFailed)
	}
	if inspection.Format.DurationSeconds == nil {
		return OutputValidation{}, fmt.Errorf("%w: duration is missing", ErrValidationFailed)
	}
	duration, err := strconv.ParseFloat(*inspection.Format.DurationSeconds, 64)
	if err != nil || math.IsNaN(duration) || math.IsInf(duration, 0) || duration <= 0 {
		return OutputValidation{}, fmt.Errorf("%w: duration is invalid", ErrValidationFailed)
	}
	if expected.MinDuration > 0 && duration < expected.MinDuration.Seconds() {
		return OutputValidation{}, fmt.Errorf("%w: duration is below the expected minimum", ErrValidationFailed)
	}
	if expected.MaxDuration > 0 && duration > expected.MaxDuration.Seconds() {
		return OutputValidation{}, fmt.Errorf("%w: duration exceeds the expected maximum", ErrValidationFailed)
	}
	counts := make(map[string]int)
	for _, stream := range inspection.Streams {
		counts[stream.CodecType]++
	}
	total := 0
	for kind, count := range expected.StreamCounts {
		if counts[kind] != count {
			return OutputValidation{}, fmt.Errorf("%w: expected stream counts do not match", ErrValidationFailed)
		}
		total += count
	}
	if total != len(inspection.Streams) {
		return OutputValidation{}, fmt.Errorf("%w: unexpected stream type", ErrValidationFailed)
	}
	return OutputValidation{FormatName: inspection.Format.Name, DurationSeconds: duration, StreamCounts: counts}, nil
}

func validExpectation(expected OutputExpectation) bool {
	if strings.TrimSpace(expected.Container) == "" || len(expected.StreamCounts) == 0 {
		return false
	}
	total := 0
	for kind, count := range expected.StreamCounts {
		if strings.TrimSpace(kind) == "" || count < 0 {
			return false
		}
		total += count
	}
	if total == 0 || (expected.MinDuration < 0) || (expected.MaxDuration < 0) {
		return false
	}
	return expected.MaxDuration == 0 || expected.MinDuration == 0 ||
		expected.MaxDuration >= expected.MinDuration
}

func containerMatches(actual, expected string) bool {
	for _, candidate := range strings.Split(actual, ",") {
		candidate = strings.TrimSpace(candidate)
		switch strings.ToLower(strings.TrimSpace(expected)) {
		case "mp4":
			if candidate == "mp4" || candidate == "mov" || candidate == "m4a" {
				return true
			}
		case "mkv", "matroska":
			if candidate == "matroska" || candidate == "webm" {
				return true
			}
		default:
			if candidate == strings.ToLower(strings.TrimSpace(expected)) {
				return true
			}
		}
	}
	return false
}
