package cmd

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/amirali4602/ACDownloader/internal/app"
	"github.com/amirali4602/ACDownloader/internal/downloader"
)

// infoRecorder captures Info messages logged by the progress callback.
type infoRecorder struct {
	messages []string
	keyvals  [][]any
}

func (r *infoRecorder) Info(msg any, keyvals ...any) {
	text, _ := msg.(string)
	r.messages = append(r.messages, text)
	r.keyvals = append(r.keyvals, keyvals)
}

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		name  string
		bytes int64
		want  string
	}{
		{"zero", 0, "0 B"},
		{"below one kilobyte", 1023, "1023 B"},
		{"exactly one kilobyte", 1024, "1.0 KB"},
		{"fractional kilobytes", 1536, "1.5 KB"},
		{"megabytes", 5 * 1024 * 1024, "5.0 MB"},
		{"gigabytes", 3 * 1024 * 1024 * 1024, "3.0 GB"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatBytes(tt.bytes); got != tt.want {
				t.Errorf("formatBytes(%d) = %q, want %q", tt.bytes, got, tt.want)
			}
		})
	}
}

func TestDeduplicateURLs(t *testing.T) {
	tests := []struct {
		name string
		urls []string
		want []string
	}{
		{"empty", nil, []string{}},
		{"no duplicates", []string{"a", "b"}, []string{"a", "b"}},
		{"keeps first occurrence order", []string{"b", "a", "b", "c", "a"}, []string{"b", "a", "c"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := deduplicateURLs(tt.urls); !slices.Equal(got, tt.want) {
				t.Errorf("deduplicateURLs(%v) = %v, want %v", tt.urls, got, tt.want)
			}
		})
	}
}

func TestReadURLsFromFile(t *testing.T) {
	t.Run("skips blanks and comments and trims whitespace", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "urls.txt")
		content := "# lecture recordings\n" +
			"https://example.com/rec1/\n" +
			"\n" +
			"   https://example.com/rec2/?session=abc  \n" +
			"  # indented comment\n" +
			"https://example.com/rec3/"
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write url file: %v", err)
		}

		got, err := readURLsFromFile(path)
		if err != nil {
			t.Fatalf("readURLsFromFile error: %v", err)
		}

		want := []string{
			"https://example.com/rec1/",
			"https://example.com/rec2/?session=abc",
			"https://example.com/rec3/",
		}
		if !slices.Equal(got, want) {
			t.Fatalf("readURLsFromFile() = %v, want %v", got, want)
		}
	})

	t.Run("empty file yields no urls", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "empty.txt")
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatalf("write url file: %v", err)
		}

		got, err := readURLsFromFile(path)
		if err != nil {
			t.Fatalf("readURLsFromFile error: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("expected no urls, got %v", got)
		}
	})

	t.Run("missing file", func(t *testing.T) {
		if _, err := readURLsFromFile(filepath.Join(t.TempDir(), "nope.txt")); err == nil {
			t.Fatal("expected error reading a missing file")
		}
	})
}

func TestMakeProgressCallback(t *testing.T) {
	const mb = 1024 * 1024
	recorder := &infoRecorder{}
	progress := makeProgressCallback("1/2", recorder)

	progress(0, 0)           // unknown total: ignored
	progress(0, 100*mb)      // first call always logs
	progress(5*mb, 100*mb)   // same 10% bucket: silent
	progress(10*mb, 100*mb)  // crosses into the 10% bucket
	progress(19*mb, 100*mb)  // same bucket: silent
	progress(55*mb, 100*mb)  // jumps several buckets: one log
	progress(100*mb, 100*mb) // completion

	want := []string{
		"video download: 0% (0.0/100.0 MB)",
		"video download: 10% (10.0/100.0 MB)",
		"video download: 55% (55.0/100.0 MB)",
		"video download: 100% (100.0/100.0 MB)",
	}
	if !slices.Equal(recorder.messages, want) {
		t.Fatalf("logged messages = %q, want %q", recorder.messages, want)
	}

	for i, keyvals := range recorder.keyvals {
		if len(keyvals) != 2 || keyvals[0] != "recording" || keyvals[1] != "1/2" {
			t.Fatalf("message %d keyvals = %v, want [recording 1/2]", i, keyvals)
		}
	}
}

func TestSafeURLForLogRedactsCredentialsAndSignedQuery(t *testing.T) {
	got := safeURLForLog(
		"https://user:password@example.com/recording/?token=secret&signature=private#fragment",
	)
	want := "https://example.com/recording/"
	if got != want {
		t.Fatalf("safeURLForLog() = %q, want %q", got, want)
	}
}

func TestSafeURLForLogRedactsInvalidOrRelativeURLs(t *testing.T) {
	for _, raw := range []string{"not a URL", "/relative/path", ""} {
		if got := safeURLForLog(raw); got != "[redacted URL]" {
			t.Errorf("safeURLForLog(%q) = %q, want fully redacted URL", raw, got)
		}
	}
}

func TestDownloadCommandRetainsPublicFlags(t *testing.T) {
	tests := []struct {
		name      string
		shorthand string
	}{
		{name: "output", shorthand: "o"},
		{name: "session"},
		{name: "file", shorthand: "f"},
		{name: "overwrite", shorthand: "y"},
	}
	for _, tt := range tests {
		flag := downloadCmd.Flags().Lookup(tt.name)
		if flag == nil {
			t.Errorf("download command is missing --%s", tt.name)
			continue
		}
		if flag.Shorthand != tt.shorthand {
			t.Errorf("--%s shorthand = %q, want %q", tt.name, flag.Shorthand, tt.shorthand)
		}
	}
	if downloadCmd.Args == nil {
		t.Fatal("download command must retain argument validation")
	}
}

type fakeDownloadBatchRunner struct {
	responses []struct {
		result app.DownloadBatchResult
		err    error
	}
	requests []app.DownloadRequest
}

func (f *fakeDownloadBatchRunner) DownloadBatch(
	_ context.Context,
	request app.DownloadRequest,
) (app.DownloadBatchResult, error) {
	f.requests = append(f.requests, request)
	response := f.responses[0]
	f.responses = f.responses[1:]
	return response.result, response.err
}

func TestDownloadOneWithOverwriteDeclined(t *testing.T) {
	runner := &fakeDownloadBatchRunner{
		responses: []struct {
			result app.DownloadBatchResult
			err    error
		}{{
			result: app.DownloadBatchResult{},
			err:    downloader.ErrDirectoryExists,
		}},
	}
	var output bytes.Buffer
	result, skipped, err := downloadOneWithOverwrite(
		context.Background(),
		runner,
		"https://example.com/recording",
		downloader.Options{},
		bufio.NewReader(strings.NewReader("n\n")),
		&output,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !skipped {
		t.Fatal("expected declined overwrite to skip the recording")
	}
	if result.Title != "" || result.RootDir != "" {
		t.Fatalf("result = %#v, want empty result", result)
	}
	if len(runner.requests) != 1 {
		t.Fatalf("got %d attempts, want 1", len(runner.requests))
	}
	if !strings.Contains(output.String(), "Overwrite?") {
		t.Fatalf("overwrite prompt missing from output: %q", output.String())
	}
}

func TestDownloadOneWithOverwriteAccepted(t *testing.T) {
	want := downloader.Result{Title: "lecture"}
	runner := &fakeDownloadBatchRunner{
		responses: []struct {
			result app.DownloadBatchResult
			err    error
		}{
			{
				result: app.DownloadBatchResult{
					Items: []app.DownloadItemResult{{
						JobID: "existing-job",
						Err:   downloader.ErrDirectoryExists,
					}},
				},
				err: downloader.ErrDirectoryExists,
			},
			{result: app.DownloadBatchResult{Items: []app.DownloadItemResult{{JobID: "existing-job", Result: want}}}},
		},
	}
	var output bytes.Buffer
	got, skipped, err := downloadOneWithOverwrite(
		context.Background(),
		runner,
		"https://example.com/recording",
		downloader.Options{},
		bufio.NewReader(strings.NewReader("yes\n")),
		&output,
	)
	if err != nil {
		t.Fatal(err)
	}
	if skipped {
		t.Fatal("accepted overwrite must not skip the recording")
	}
	if got.Title != want.Title {
		t.Fatalf("result title = %q, want %q", got.Title, want.Title)
	}
	if len(runner.requests) != 2 {
		t.Fatalf("got %d attempts, want 2", len(runner.requests))
	}
	if runner.requests[0].Options.Overwrite {
		t.Fatal("initial attempt must not force overwrite")
	}
	if !runner.requests[1].Options.Overwrite {
		t.Fatal("approved retry must enable overwrite")
	}
	if len(runner.requests[1].JobIDs) != 1 ||
		runner.requests[1].JobIDs[0] != "existing-job" {
		t.Fatalf("approved retry did not reuse job identity: %#v", runner.requests[1].JobIDs)
	}
}

func TestDownloadOneWithOverwriteDoesNotPromptWhenAlreadyEnabled(t *testing.T) {
	runner := &fakeDownloadBatchRunner{
		responses: []struct {
			result app.DownloadBatchResult
			err    error
		}{{err: downloader.ErrDirectoryExists}},
	}
	var output bytes.Buffer
	_, skipped, err := downloadOneWithOverwrite(
		context.Background(),
		runner,
		"https://example.com/recording",
		downloader.Options{Overwrite: true},
		bufio.NewReader(strings.NewReader("")),
		&output,
	)
	if !errors.Is(err, downloader.ErrDirectoryExists) {
		t.Fatalf("got %v, want ErrDirectoryExists", err)
	}
	if skipped {
		t.Fatal("overwrite-enabled failure must not be reported as a skip")
	}
	if output.Len() != 0 {
		t.Fatalf("unexpected prompt output: %q", output.String())
	}
}
