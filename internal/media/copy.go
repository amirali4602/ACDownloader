package media

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/amirali4602/ACDownloader/internal/recording"
)

const (
	defaultCopyMaxBytes int64 = 32 << 30
	maxCopyMaxBytes     int64 = 128 << 30
	copyBufferSize            = 128 << 10
)

var (
	ErrCopyInvalidRequest = errors.New("invalid media copy request")
	ErrCopySourceChanged  = errors.New("media source changed during copy")
	ErrCopyTooLarge       = errors.New("media source exceeds the configured copy limit")
)

type CopyResult struct {
	SHA256           string
	SizeBytes        int64
	SourceValidation OutputValidation
	OutputValidation OutputValidation
}

// PublishValidatedCopy validates an MP4 source, copies its bytes to a temporary
// sibling, verifies source/staged digests, validates the staged copy and then
// atomically publishes it. The source is never modified.
func PublishValidatedCopy(
	ctx context.Context,
	source string,
	destination string,
	probe recording.FFprobeOptions,
	expected OutputExpectation,
	overwrite bool,
	maxBytes int64,
) (CopyResult, error) {
	return publishValidatedCopy(ctx, source, destination, probe, expected, overwrite, maxBytes, nil)
}

func publishValidatedCopy(
	ctx context.Context,
	source string,
	destination string,
	probe recording.FFprobeOptions,
	expected OutputExpectation,
	overwrite bool,
	maxBytes int64,
	afterFirstWrite func(),
) (CopyResult, error) {
	if ctx == nil || strings.TrimSpace(source) == "" || strings.TrimSpace(destination) == "" ||
		strings.ToLower(strings.TrimSpace(expected.Container)) != "mp4" || !validExpectation(expected) {
		return CopyResult{}, ErrCopyInvalidRequest
	}
	if maxBytes <= 0 {
		maxBytes = defaultCopyMaxBytes
	}
	if maxBytes > maxCopyMaxBytes {
		maxBytes = maxCopyMaxBytes
	}

	sourcePath, err := filepath.Abs(source)
	if err != nil {
		return CopyResult{}, ErrCopyInvalidRequest
	}
	destinationPath, err := filepath.Abs(destination)
	if err != nil || strings.ToLower(filepath.Ext(destinationPath)) != ".mp4" ||
		filepath.Clean(sourcePath) == filepath.Clean(destinationPath) {
		return CopyResult{}, ErrCopyInvalidRequest
	}
	if err := validateDestinationDirectory(filepath.Dir(sourcePath)); err != nil {
		return CopyResult{}, ErrCopyInvalidRequest
	}
	sourceInfo, err := lstatRegular(sourcePath)
	if err != nil || sourceInfo.Size() <= 0 || sourceInfo.Size() > maxBytes {
		if sourceInfo != nil && sourceInfo.Size() > maxBytes {
			return CopyResult{}, ErrCopyTooLarge
		}
		return CopyResult{}, ErrCopyInvalidRequest
	}
	destinationDir := filepath.Dir(destinationPath)
	if err := validateDestinationDirectory(destinationDir); err != nil {
		return CopyResult{}, ErrCopyInvalidRequest
	}
	destinationInfo, destinationExists, err := inspectDestination(destinationPath)
	if err != nil {
		return CopyResult{}, err
	}
	if destinationExists {
		if os.SameFile(sourceInfo, destinationInfo) {
			return CopyResult{}, ErrCopyInvalidRequest
		}
		if !overwrite {
			return CopyResult{}, ErrDestinationExists
		}
	}

	initialDigest, initialSize, err := digestFile(ctx, sourcePath, maxBytes)
	if err != nil {
		return CopyResult{}, err
	}
	if initialSize != sourceInfo.Size() {
		return CopyResult{}, ErrCopySourceChanged
	}
	sourceValidation, err := ValidateOutput(ctx, sourcePath, probe, expected)
	if err != nil {
		return CopyResult{}, err
	}
	if err := validateDestinationDirectory(filepath.Dir(sourcePath)); err != nil {
		return CopyResult{}, ErrCopySourceChanged
	}
	currentSourceInfo, err := lstatRegular(sourcePath)
	if err != nil || !os.SameFile(sourceInfo, currentSourceInfo) {
		return CopyResult{}, ErrCopySourceChanged
	}
	validatedDigest, validatedSize, err := digestFile(ctx, sourcePath, maxBytes)
	if err != nil || validatedDigest != initialDigest || validatedSize != initialSize {
		return CopyResult{}, ErrCopySourceChanged
	}

	extension := filepath.Ext(destinationPath)
	stem := strings.TrimSuffix(filepath.Base(destinationPath), extension)
	temporary, err := os.CreateTemp(destinationDir, "."+stem+"-*.tmp"+extension)
	if err != nil {
		return CopyResult{}, ErrCopyInvalidRequest
	}
	temporaryPath := temporary.Name()
	defer func() { _ = os.Remove(temporaryPath) }()

	if err := validateDestinationDirectory(filepath.Dir(sourcePath)); err != nil {
		_ = temporary.Close()
		return CopyResult{}, ErrCopySourceChanged
	}
	input, err := os.Open(sourcePath)
	if err != nil {
		_ = temporary.Close()
		return CopyResult{}, ErrCopyInvalidRequest
	}
	defer input.Close()
	openedInfo, err := input.Stat()
	if err != nil || !os.SameFile(sourceInfo, openedInfo) {
		_ = temporary.Close()
		return CopyResult{}, ErrCopySourceChanged
	}
	currentInfo, err := lstatRegular(sourcePath)
	if err != nil || !os.SameFile(sourceInfo, currentInfo) {
		_ = temporary.Close()
		return CopyResult{}, ErrCopySourceChanged
	}

	copyHash := sha256.New()
	writer := io.Writer(io.MultiWriter(temporary, copyHash))
	if afterFirstWrite != nil {
		writer = &firstWriteCallbackWriter{writer: writer, callback: afterFirstWrite}
	}
	written, err := io.CopyBuffer(
		writer,
		io.LimitReader(contextReader{ctx: ctx, reader: input}, maxBytes+1),
		make([]byte, copyBufferSize),
	)
	if err != nil {
		_ = temporary.Close()
		if ctx.Err() != nil {
			return CopyResult{}, ctx.Err()
		}
		return CopyResult{}, ErrCopyInvalidRequest
	}
	if written > maxBytes {
		_ = temporary.Close()
		return CopyResult{}, ErrCopyTooLarge
	}
	if written != initialSize {
		_ = temporary.Close()
		return CopyResult{}, ErrCopySourceChanged
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return CopyResult{}, ErrCopyInvalidRequest
	}
	if err := temporary.Close(); err != nil {
		return CopyResult{}, ErrCopyInvalidRequest
	}

	copyDigest := hex.EncodeToString(copyHash.Sum(nil))
	if copyDigest != initialDigest {
		return CopyResult{}, ErrCopySourceChanged
	}
	currentSourceInfo, err = lstatRegular(sourcePath)
	if err != nil || !os.SameFile(sourceInfo, currentSourceInfo) {
		return CopyResult{}, ErrCopySourceChanged
	}
	finalDigest, finalSize, err := digestFile(ctx, sourcePath, maxBytes)
	if err != nil || finalDigest != initialDigest || finalSize != initialSize {
		return CopyResult{}, ErrCopySourceChanged
	}
	stagedDigest, stagedSize, err := digestFile(ctx, temporaryPath, maxBytes)
	if err != nil || stagedDigest != initialDigest || stagedSize != initialSize {
		return CopyResult{}, ErrCopySourceChanged
	}

	outputValidation, err := ValidateOutput(ctx, temporaryPath, probe, expected)
	if err != nil {
		return CopyResult{}, err
	}
	if err := ctx.Err(); err != nil {
		return CopyResult{}, err
	}
	if err := validateDestinationDirectory(destinationDir); err != nil {
		return CopyResult{}, ErrCopyInvalidRequest
	}
	if err := recheckDestination(destinationPath, destinationInfo, destinationExists, overwrite); err != nil {
		return CopyResult{}, err
	}
	if err := promoteFile(temporaryPath, destinationPath, overwrite); err != nil {
		if errors.Is(err, os.ErrExist) {
			return CopyResult{}, ErrDestinationExists
		}
		return CopyResult{}, ErrCopyInvalidRequest
	}
	return CopyResult{
		SHA256:           initialDigest,
		SizeBytes:        initialSize,
		SourceValidation: sourceValidation,
		OutputValidation: outputValidation,
	}, nil
}

type firstWriteCallbackWriter struct {
	writer   io.Writer
	callback func()
	called   bool
}

func (w *firstWriteCallbackWriter) Write(buffer []byte) (int, error) {
	written, err := w.writer.Write(buffer)
	if written > 0 && !w.called {
		w.called = true
		w.callback()
	}
	return written, err
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(buffer []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(buffer)
}

func digestFile(ctx context.Context, path string, maxBytes int64) (string, int64, error) {
	if err := ctx.Err(); err != nil {
		return "", 0, err
	}
	if err := validateDestinationDirectory(filepath.Dir(path)); err != nil {
		return "", 0, ErrCopyInvalidRequest
	}
	info, err := lstatRegular(path)
	if err != nil || info.Size() < 0 || info.Size() > maxBytes {
		return "", 0, ErrCopyInvalidRequest
	}
	file, err := os.Open(path)
	if err != nil {
		return "", 0, ErrCopyInvalidRequest
	}
	defer file.Close()
	openedInfo, err := file.Stat()
	if err != nil || !os.SameFile(info, openedInfo) {
		return "", 0, ErrCopySourceChanged
	}
	currentInfo, err := lstatRegular(path)
	if err != nil || !os.SameFile(info, currentInfo) {
		return "", 0, ErrCopySourceChanged
	}
	hash := sha256.New()
	written, err := io.CopyBuffer(
		hash,
		io.LimitReader(contextReader{ctx: ctx, reader: file}, maxBytes+1),
		make([]byte, copyBufferSize),
	)
	if err != nil {
		if ctx.Err() != nil {
			return "", 0, ctx.Err()
		}
		return "", 0, ErrCopyInvalidRequest
	}
	if written > maxBytes {
		return "", 0, ErrCopyTooLarge
	}
	if written != info.Size() {
		return "", 0, ErrCopySourceChanged
	}
	return hex.EncodeToString(hash.Sum(nil)), written, nil
}

func lstatRegular(path string) (os.FileInfo, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return nil, ErrCopyInvalidRequest
	}
	return info, nil
}

func validateDestinationDirectory(directory string) error {
	volume := filepath.VolumeName(directory)
	current := volume + string(filepath.Separator)
	rest := strings.TrimPrefix(directory, current)
	for component := range strings.SplitSeq(rest, string(filepath.Separator)) {
		if component == "" {
			continue
		}
		current = filepath.Join(current, component)
		info, err := os.Lstat(current)
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return ErrCopyInvalidRequest
		}
	}
	return nil
}

func inspectDestination(path string) (os.FileInfo, bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return nil, false, ErrCopyInvalidRequest
	}
	return info, true, nil
}

func recheckDestination(path string, original os.FileInfo, existed, overwrite bool) error {
	current, existsNow, err := inspectDestination(path)
	if err != nil {
		return err
	}
	if existsNow != existed {
		return ErrDestinationExists
	}
	if existed {
		if !overwrite || !os.SameFile(original, current) {
			return ErrDestinationExists
		}
	}
	return nil
}
