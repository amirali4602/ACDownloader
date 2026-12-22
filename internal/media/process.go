package media

import (
	"context"
	"errors"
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
	defaultTimeout           = 30 * time.Minute
	maxTimeout               = 6 * time.Hour
	defaultOutputLimit int64 = 1 << 20
	maxOutputLimit     int64 = 16 << 20
)

var (
	ErrExecutableNotFound    = errors.New("ffmpeg executable not found")
	ErrProcessFailed         = errors.New("ffmpeg process failed")
	ErrProcessTimeout        = errors.New("ffmpeg execution timed out")
	ErrProcessOutputTooLarge = errors.New("ffmpeg output exceeded the configured limit")
	ErrInvalidRequest        = errors.New("invalid media processing request")
	ErrDestinationExists     = errors.New("media output already exists")
	ErrValidationFailed      = errors.New("media output validation failed")
)

type FFmpegOptions struct {
	Executable     string
	Timeout        time.Duration
	MaxOutputBytes int64
	FFprobe        recording.FFprobeOptions
}

type OutputExpectation struct {
	Container    string
	StreamCounts map[string]int
	MinDuration  time.Duration
	MaxDuration  time.Duration
}

type OutputValidation struct {
	FormatName      string         `json:"format_name"`
	DurationSeconds float64        `json:"duration_seconds"`
	StreamCounts    map[string]int `json:"stream_counts"`
}

type ValidationReason string

const (
	ValidationReasonMissingOutput        ValidationReason = "missing_empty_or_non_regular_output"
	ValidationReasonProbeFailed          ValidationReason = "ffprobe_inspection_failed"
	ValidationReasonContainerMismatch    ValidationReason = "container_mismatch"
	ValidationReasonDurationMissing      ValidationReason = "duration_missing"
	ValidationReasonDurationInvalid      ValidationReason = "duration_invalid"
	ValidationReasonDurationTooShort     ValidationReason = "duration_below_minimum"
	ValidationReasonDurationTooLong      ValidationReason = "duration_above_maximum"
	ValidationReasonStreamCountsMismatch ValidationReason = "stream_counts_mismatch"
	ValidationReasonUnexpectedStreamType ValidationReason = "unexpected_stream_type"
)

type ValidationError struct {
	Reason ValidationReason
}

func (e *ValidationError) Error() string {
	return ErrValidationFailed.Error() + ": " + string(e.Reason)
}

func (e *ValidationError) Unwrap() error {
	return ErrValidationFailed
}

type boundedOutput struct {
	written int64
	limit   int64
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
// buildArgs supplies only processing options; the adapter appends the temporary
// output path itself so callers cannot redirect FFmpeg to the final destination.
// Arguments and diagnostics are never included in returned errors.
func Process(
	ctx context.Context,
	options FFmpegOptions,
	destination string,
	expected OutputExpectation,
	overwrite bool,
	buildArgs func() []string,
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
	defer func() { _ = os.Remove(temporaryPath) }()

	executable, err := resolveExecutable(options.Executable)
	if err != nil {
		return OutputValidation{}, err
	}
	args := buildArgs()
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
	args = append([]string{"-nostdin", "-y"}, args...)
	args = append(args, temporaryPath)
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
	validation, err := ValidateOutput(ctx, temporaryPath, options.FFprobe, expected)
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
		return OutputValidation{}, &ValidationError{Reason: ValidationReasonMissingOutput}
	}
	inspection, err := recording.InspectMedia(ctx, path, options)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return OutputValidation{}, err
		}
		return OutputValidation{}, &ValidationError{Reason: ValidationReasonProbeFailed}
	}
	formatName := strings.ToLower(inspection.Format.Name)
	if !containerMatches(formatName, expected.Container) {
		return OutputValidation{}, &ValidationError{Reason: ValidationReasonContainerMismatch}
	}
	if inspection.Format.DurationSeconds == nil {
		return OutputValidation{}, &ValidationError{Reason: ValidationReasonDurationMissing}
	}
	duration, err := strconv.ParseFloat(*inspection.Format.DurationSeconds, 64)
	if err != nil || math.IsNaN(duration) || math.IsInf(duration, 0) || duration <= 0 {
		return OutputValidation{}, &ValidationError{Reason: ValidationReasonDurationInvalid}
	}
	if expected.MinDuration > 0 && duration < expected.MinDuration.Seconds() {
		return OutputValidation{}, &ValidationError{Reason: ValidationReasonDurationTooShort}
	}
	if expected.MaxDuration > 0 && duration > expected.MaxDuration.Seconds() {
		return OutputValidation{}, &ValidationError{Reason: ValidationReasonDurationTooLong}
	}
	counts := make(map[string]int)
	for _, stream := range inspection.Streams {
		counts[stream.CodecType]++
	}
	total := 0
	for kind, count := range expected.StreamCounts {
		if counts[kind] != count {
			return OutputValidation{}, &ValidationError{Reason: ValidationReasonStreamCountsMismatch}
		}
		total += count
	}
	if total != len(inspection.Streams) {
		return OutputValidation{}, &ValidationError{Reason: ValidationReasonUnexpectedStreamType}
	}
	return OutputValidation{FormatName: inspection.Format.Name, DurationSeconds: duration, StreamCounts: counts}, nil
}

func validExpectation(expected OutputExpectation) bool {
	container := strings.ToLower(strings.TrimSpace(expected.Container))
	if (container != "mp4" && container != "mkv" && container != "matroska") || len(expected.StreamCounts) == 0 {
		return false
	}
	total := 0
	for kind, count := range expected.StreamCounts {
		switch kind {
		case "video", "audio", "subtitle", "data", "attachment":
		default:
			return false
		}
		if count < 0 {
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
	for candidate := range strings.SplitSeq(actual, ",") {
		candidate = strings.TrimSpace(candidate)
		switch strings.ToLower(strings.TrimSpace(expected)) {
		case "mp4":
			if candidate == "mp4" || candidate == "mov" || candidate == "m4a" {
				return true
			}
		case "mkv", "matroska":
			if candidate == "matroska" {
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
