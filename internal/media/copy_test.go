package media

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/amirali4602/ACDownloader/internal/recording"
)

func copyTestProbe(t *testing.T) recording.FFprobeOptions {
	t.Helper()
	t.Setenv(mediaProbeEnv, validProbeJSON())
	return recording.FFprobeOptions{Executable: os.Args[0], Timeout: 5 * time.Second}
}

func TestPublishValidatedCopyIsBytePreservingAndValidated(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "lecture.mp4")
	destination := filepath.Join(root, "published", "lecture.mp4")
	if err := os.Mkdir(filepath.Dir(destination), 0o700); err != nil {
		t.Fatal(err)
	}
	sourceBytes := []byte(strings.Repeat("synthetic MP4 fixture bytes", 1024))
	if err := os.WriteFile(source, sourceBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	result, err := PublishValidatedCopy(context.Background(), source, destination,
		copyTestProbe(t), testExpectation(), false, 0)
	if err != nil {
		t.Fatalf("PublishValidatedCopy() error = %v", err)
	}
	if result.SizeBytes != int64(len(sourceBytes)) || len(result.SHA256) != 64 {
		t.Fatalf("unexpected copy result: %#v", result)
	}
	if result.SourceValidation.DurationSeconds != 12.5 || result.OutputValidation.DurationSeconds != 12.5 {
		t.Fatalf("source/output were not both validated: %#v", result)
	}
	published, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	if string(published) != string(sourceBytes) {
		t.Fatal("published output is not byte-for-byte identical to source")
	}
	sourceAfter, err := os.ReadFile(source)
	if err != nil || string(sourceAfter) != string(sourceBytes) {
		t.Fatalf("source was changed: %v", err)
	}
	afterEntries, err := os.ReadDir(filepath.Dir(destination))
	if err != nil {
		t.Fatal(err)
	}
	if len(afterEntries) != 1 || afterEntries[0].Name() != filepath.Base(destination) {
		t.Fatalf("temporary output leaked: %#v", afterEntries)
	}
}

func TestPublishValidatedCopyRequiresExplicitOverwrite(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source.mp4")
	destination := filepath.Join(root, "destination.mp4")
	if err := os.WriteFile(source, []byte("source"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(destination, []byte("existing"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := PublishValidatedCopy(context.Background(), source, destination,
		copyTestProbe(t), testExpectation(), false, 0)
	if !errors.Is(err, ErrDestinationExists) {
		t.Fatalf("error = %v, want ErrDestinationExists", err)
	}
	content, readErr := os.ReadFile(destination)
	if readErr != nil || string(content) != "existing" {
		t.Fatalf("existing destination was not preserved: %q, %v", content, readErr)
	}
}

func TestPublishValidatedCopyOverwritesOnlyWhenRequested(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source.mp4")
	destination := filepath.Join(root, "destination.mp4")
	if err := os.WriteFile(source, []byte("new source bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(destination, []byte("old destination"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := PublishValidatedCopy(context.Background(), source, destination,
		copyTestProbe(t), testExpectation(), true, 0)
	if err != nil {
		t.Fatalf("explicit overwrite failed: %v", err)
	}
	content, err := os.ReadFile(destination)
	if err != nil || string(content) != "new source bytes" {
		t.Fatalf("destination was not replaced: %q, %v", content, err)
	}
}

func TestPublishValidatedCopyRejectsUnsafePathsAndAliases(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source.mp4")
	if err := os.WriteFile(source, []byte("source"), 0o600); err != nil {
		t.Fatal(err)
	}
	probe := copyTestProbe(t)
	for _, test := range []struct {
		name, destination string
	}{
		{name: "same path", destination: source},
		{name: "missing parent", destination: filepath.Join(root, "missing", "out.mp4")},
		{name: "wrong extension", destination: filepath.Join(root, "out.mkv")},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := PublishValidatedCopy(context.Background(), source, test.destination,
				probe, testExpectation(), false, 0)
			if err == nil {
				t.Fatal("unsafe destination unexpectedly accepted")
			}
		})
	}

	linkDir := filepath.Join(root, "linked")
	if err := os.Symlink(root, linkDir); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	_, err := PublishValidatedCopy(context.Background(), source, filepath.Join(linkDir, "out.mp4"),
		probe, testExpectation(), false, 0)
	if err == nil {
		t.Fatal("symlinked destination parent unexpectedly accepted")
	}
}

func TestPublishValidatedCopyRejectsSymlinkSourceAndSizeLimit(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source.mp4")
	if err := os.WriteFile(source, []byte("source bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link.mp4")
	if err := os.Symlink(source, link); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	probe := copyTestProbe(t)
	if _, err := PublishValidatedCopy(context.Background(), link, filepath.Join(root, "out.mp4"),
		probe, testExpectation(), false, 0); err == nil {
		t.Fatal("symlink source unexpectedly accepted")
	}
	if _, err := PublishValidatedCopy(context.Background(), source, filepath.Join(root, "out.mp4"),
		probe, testExpectation(), false, 2); !errors.Is(err, ErrCopyTooLarge) {
		t.Fatalf("size-limit error = %v, want ErrCopyTooLarge", err)
	}
}

func TestPublishValidatedCopyRejectsDestinationSymlinkAndProbeFailure(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source.mp4")
	if err := os.WriteFile(source, []byte("source bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(root, "destination.mp4")
	if err := os.WriteFile(destination, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link.mp4")
	if err := os.Symlink(destination, link); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	probe := copyTestProbe(t)
	if _, err := PublishValidatedCopy(
		context.Background(), source, link, probe, testExpectation(), true, 0,
	); err == nil {
		t.Fatal("symlink destination unexpectedly accepted")
	}

	t.Setenv(mediaProbeEnv, `{"format":{"format_name":"mp4","duration":"12.5"},"streams":[`)
	_, err := PublishValidatedCopy(context.Background(), source, filepath.Join(t.TempDir(), "out.mp4"),
		probe, testExpectation(), false, 0)
	if !errors.Is(err, ErrValidationFailed) {
		t.Fatalf("source probe failure = %v, want ErrValidationFailed", err)
	}
}

func TestPublishValidatedCopyRejectsSourceMutationDuringValidation(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source.mp4")
	if err := os.WriteFile(source, []byte("original data"), 0o600); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(t.TempDir(), "out.mp4")
	probe := copyTestProbe(t)
	t.Setenv(mediaMutationPathEnv, source)
	_, err := PublishValidatedCopy(
		context.Background(), source, destination, probe, testExpectation(), false, 0,
	)
	if !errors.Is(err, ErrCopySourceChanged) {
		t.Fatalf("error = %v, want ErrCopySourceChanged", err)
	}
	if _, err := os.Stat(destination); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("output was published after source mutation: %v", err)
	}
}

func TestPublishValidatedCopyRejectsSourceMutationDuringCopy(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source.mp4")
	const sourceSize = 64 << 20
	if err := os.WriteFile(source, bytes.Repeat([]byte{0}, sourceSize), 0o600); err != nil {
		t.Fatal(err)
	}
	destinationDir := t.TempDir()
	destination := filepath.Join(destinationDir, "out.mp4")
	probe := copyTestProbe(t)
	mutated := make(chan error, 1)
	go func() {
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			entries, err := os.ReadDir(destinationDir)
			if err != nil {
				mutated <- err
				return
			}
			for _, entry := range entries {
				if !strings.HasPrefix(entry.Name(), ".out-") || !strings.HasSuffix(entry.Name(), ".tmp.mp4") {
					continue
				}
				info, err := entry.Info()
				if err != nil {
					mutated <- err
					return
				}
				if info.Size() == 0 || info.Size() >= sourceSize {
					continue
				}
				file, err := os.OpenFile(source, os.O_WRONLY, 0)
				if err == nil {
					_, err = file.WriteAt([]byte{1}, sourceSize-1)
					_ = file.Close()
				}
				mutated <- err
				return
			}
			time.Sleep(time.Millisecond)
		}
		mutated <- errors.New("temporary output was not observed while copying")
	}()
	_, err := PublishValidatedCopy(context.Background(), source, destination, probe, testExpectation(), false, 0)
	mutationErr := <-mutated
	if mutationErr != nil {
		t.Fatalf("could not mutate source during copy: %v", mutationErr)
	}
	if !errors.Is(err, ErrCopySourceChanged) {
		t.Fatalf("error = %v, want ErrCopySourceChanged", err)
	}
	if _, err := os.Stat(destination); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("output was published after source mutation: %v", err)
	}
	entries, err := os.ReadDir(destinationDir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("temporary output leaked after source mutation: %v, %v", entries, err)
	}
}

func TestPublishValidatedCopyCancellationAndTemporaryCleanup(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source.mp4")
	destination := filepath.Join(root, "out.mp4")
	if err := os.WriteFile(source, []byte("source bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := PublishValidatedCopy(ctx, source, destination, copyTestProbe(t), testExpectation(), false, 0)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("temporary output leaked: %#v", entries)
	}
}
