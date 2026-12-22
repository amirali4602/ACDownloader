package downloader

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestDownloadFileResumesWithMatchingETag(t *testing.T) {
	var requests atomic.Int32
	payload := "abcdefghij"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch requests.Add(1) {
		case 1:
			if r.Header.Get("Range") != "" {
				t.Errorf("first request unexpectedly had Range: %q", r.Header.Get("Range"))
			}
			w.Header().Set("Accept-Ranges", "bytes")
			w.Header().Set("ETag", "\"v1\"")
			w.Header().Set("Content-Length", "10")
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, payload[:5])
			w.(http.Flusher).Flush()
			if h, ok := w.(http.Hijacker); ok {
				conn, _, err := h.Hijack()
				if err == nil {
					_ = conn.Close()
				}
			}
		case 2:
			if got := r.Header.Get("Range"); got != "bytes=5-" {
				t.Errorf("Range = %q", got)
			}
			if got := r.Header.Get("If-Range"); got != "\"v1\"" {
				t.Errorf("If-Range = %q", got)
			}
			w.Header().Set("ETag", "\"v1\"")
			w.Header().Set("Content-Range", "bytes 5-9/10")
			w.Header().Set("Content-Length", "5")
			w.WriteHeader(http.StatusPartialContent)
			_, _ = io.WriteString(w, payload[5:])
		default:
			t.Errorf("unexpected request %d", requests.Load())
		}
	}))
	defer server.Close()

	dest := filepath.Join(t.TempDir(), "asset.bin")
	dl := New(server.Client())
	err := dl.downloadFile(
		context.Background(),
		server.URL+"/asset?session=secret-token,
		dest,
		downloadOptions{Kind: fileKindBinary},
		nil,
	)
	if err == nil || !errors.Is(err, ErrTransient) {
		t.Fatalf("first download error = %v, want transient", err)
	}

	part, metadata := resumePaths(dest)
	if info, statErr := os.Stat(part); statErr != nil || info.Size() != 5 {
		t.Fatalf("partial file size/stat = %v, %v", info, statErr)
	}
	metaBytes, readErr := os.ReadFile(metadata)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if strings.Contains(string(metaBytes), server.URL) || strings.Contains(string(metaBytes), "secret") {
		t.Fatalf("metadata contains URL or credential: %s", metaBytes)
	}

	if err := dl.downloadFile(
		context.Background(),
		server.URL+"/asset?session=secret-token,
		dest,
		downloadOptions{Kind: fileKindBinary},
		nil,
	); err != nil {
		t.Fatalf("resumed download: %v", err)
	}
	assertFileContent(t, dest, []byte(payload))
	if _, err := os.Stat(part); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("partial file remains: %v", err)
	}
	if _, err := os.Stat(metadata); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("metadata remains: %v", err)
	}
	if requests.Load() != 2 {
		t.Fatalf("requests = %d, want 2", requests.Load())
	}
}

func TestDownloadFileRangeIgnoredRestartsFromZero(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := requests.Add(1)
		if n == 1 {
			w.Header().Set("Accept-Ranges", "bytes")
			w.Header().Set("ETag", "\"v1\"")
			w.Header().Set("Content-Length", "8")
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, "part")
			w.(http.Flusher).Flush()
			if h, ok := w.(http.Hijacker); ok {
				conn, _, err := h.Hijack()
				if err == nil {
					_ = conn.Close()
				}
			}
			return
		}
		if r.Header.Get("Range") != "bytes=4-" {
			t.Errorf("Range = %q", r.Header.Get("Range"))
		}
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("ETag", "\"v2\"")
		w.Header().Set("Content-Length", "8")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "new-data")
	}))
	defer server.Close()

	dest := filepath.Join(t.TempDir(), "asset.bin")
	dl := New(server.Client())
	if err := dl.downloadFile(
		context.Background(), server.URL, dest,
		downloadOptions{Kind: fileKindBinary}, nil,
	); err == nil {
		t.Fatal("expected interrupted first response")
	}
	if err := dl.downloadFile(
		context.Background(), server.URL, dest,
		downloadOptions{Kind: fileKindBinary}, nil,
	); err != nil {
		t.Fatal(err)
	}
	assertFileContent(t, dest, []byte("new-data"))
}

func TestDownloadFileNoRangeSupportDoesNotPersistPartial(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "10")
		_, _ = io.WriteString(w, "short")
		w.(http.Flusher).Flush()
		if h, ok := w.(http.Hijacker); ok {
			conn, _, err := h.Hijack()
			if err == nil {
				_ = conn.Close()
			}
		}
	}))
	defer server.Close()

	dest := filepath.Join(t.TempDir(), "asset.bin")
	err := New(server.Client()).downloadFile(
		context.Background(), server.URL, dest,
		downloadOptions{Kind: fileKindBinary}, nil,
	)
	if err == nil {
		t.Fatal("expected interrupted response")
	}
	part, metadata := resumePaths(dest)
	for _, path := range []string{part, metadata} {
		if _, statErr := os.Stat(path); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("unexpected resumable artifact %s: %v", path, statErr)
		}
	}
}

func TestParseContentRange(t *testing.T) {
	tests := []struct {
		value   string
		wantErr bool
	}{
		{value: "bytes 5-9/10"},
		{value: "bytes 0-0/1"},
		{value: "bytes 5-4/10", wantErr: true},
		{value: "bytes 5-10/10", wantErr: true},
		{value: "bytes */10", wantErr: true},
		{value: "items 5-9/10", wantErr: true},
		{value: "bytes 5-9/*", wantErr: true},
		{value: "bytes 5-9/0", wantErr: true},
		{value: "bytes 5-9/10 trailing", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			_, _, _, err := parseContentRange(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseContentRange(%q) error = %v", tt.value, err)
			}
		})
	}
}

func TestDownloadFileResume416RestartsFromZero(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch requests.Add(1) {
		case 1:
			if r.Header.Get("Range") != "bytes=4-" {
				t.Errorf("Range = %q", r.Header.Get("Range"))
			}
			w.Header().Set("Content-Range", "bytes */8")
			w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
		case 2:
			if r.Header.Get("Range") != "" {
				t.Errorf("fallback request retained Range: %q", r.Header.Get("Range"))
			}
			w.Header().Set("Content-Length", "8")
			_, _ = io.WriteString(w, "fullfile")
		default:
			t.Errorf("unexpected request %d", requests.Load())
		}
	}))
	defer server.Close()

	dest := filepath.Join(t.TempDir(), "asset.bin")
	part, metadata := resumePaths(dest)
	if err := os.WriteFile(part, []byte("part"), 0o600); err != nil {
		t.Fatal(err)
	}
	key, err := resumeURLKey(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeResumeMetadata(metadata, resumeMetadata{
		Version:        resumeMetadataVersion,
		URLKey:         key,
		ValidatorType:  "etag",
		ValidatorValue: "\"v1\"",
		TotalSize:      8,
	}); err != nil {
		t.Fatal(err)
	}

	dl := New(server.Client())
	if err := dl.downloadFile(
		context.Background(), server.URL, dest,
		downloadOptions{Kind: fileKindBinary}, nil,
	); err != nil {
		t.Fatal(err)
	}
	assertFileContent(t, dest, []byte("fullfile"))
	if requests.Load() != 2 {
		t.Fatalf("requests = %d, want 2", requests.Load())
	}
}

func TestResumeMetadataRejectsMalformedContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "resume.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readResumeMetadata(path); err == nil {
		t.Fatal("expected malformed metadata error")
	}
}

func seedResumeState(t *testing.T, dest, rawURL, validatorType, validatorValue string, total int64, partial string) {
	t.Helper()
	part, metadata := resumePaths(dest)
	if err := os.WriteFile(part, []byte(partial), 0o600); err != nil {
		t.Fatal(err)
	}
	key, err := resumeURLKey(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeResumeMetadata(metadata, resumeMetadata{
		Version: resumeMetadataVersion, URLKey: key, ValidatorType: validatorType,
		ValidatorValue: validatorValue, TotalSize: total,
	}); err != nil {
		t.Fatal(err)
	}
}

func TestDownloadFileResumesWithLastModified(t *testing.T) {
	const modified = "Mon, 02 Jan 2006 15:04:05 GMT"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") != "bytes=4-" || r.Header.Get("If-Range") != modified {
			t.Errorf("unexpected resume headers: Range=%q If-Range=%q", r.Header.Get("Range"), r.Header.Get("If-Range"))
		}
		w.Header().Set("Last-Modified", modified)
		w.Header().Set("Content-Range", "bytes 4-7/8")
		w.Header().Set("Content-Length", "4")
		w.WriteHeader(http.StatusPartialContent)
		_, _ = io.WriteString(w, "efgh")
	}))
	defer server.Close()

	dest := filepath.Join(t.TempDir(), "asset.bin")
	seedResumeState(t, dest, server.URL, "last-modified", modified, 8, "abcd")
	if err := New(server.Client()).downloadFile(
		context.Background(), server.URL, dest,
		downloadOptions{Kind: fileKindBinary}, nil,
	); err != nil {
		t.Fatal(err)
	}
	assertFileContent(t, dest, []byte("abcdefgh"))
}

func TestDownloadFileChangedValidatorAndMalformedRangeRestart(t *testing.T) {
	tests := []struct {
		name         string
		contentRange string
		responseETag string
	}{
		{name: "changed validator", contentRange: "bytes 4-7/8", responseETag: "\"v2\""},
		{name: "malformed range", contentRange: "bytes 4-7/*", responseETag: "\"v1\""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch requests.Add(1) {
				case 1:
					if r.Header.Get("Range") != "bytes=4-" {
						t.Errorf("Range = %q", r.Header.Get("Range"))
					}
					w.Header().Set("ETag", tt.responseETag)
					w.Header().Set("Content-Range", tt.contentRange)
					w.Header().Set("Content-Length", "4")
					w.WriteHeader(http.StatusPartialContent)
					_, _ = io.WriteString(w, "junk")
				case 2:
					if r.Header.Get("Range") != "" {
						t.Errorf("restart request retained Range: %q", r.Header.Get("Range"))
					}
					w.Header().Set("Content-Length", "8")
					_, _ = io.WriteString(w, "fullfile")
				default:
					t.Errorf("unexpected request %d", requests.Load())
				}
			}))
			defer server.Close()

			dest := filepath.Join(t.TempDir(), "asset.bin")
			seedResumeState(t, dest, server.URL, "etag", "\"v1\"", 8, "part")
			if err := New(server.Client()).downloadFile(
				context.Background(), server.URL, dest,
				downloadOptions{Kind: fileKindBinary}, nil,
			); err != nil {
				t.Fatal(err)
			}
			assertFileContent(t, dest, []byte("fullfile"))
			if requests.Load() != 2 {
				t.Fatalf("requests = %d, want 2", requests.Load())
			}
		})
	}
}

type resumeHTTPClient func(*http.Request) (*http.Response, error)

func (client resumeHTTPClient) Do(req *http.Request) (*http.Response, error) {
	return client(req)
}

type blockingResumeBody struct {
	ctx     context.Context
	started chan struct{}
	sent    bool
}

func (body *blockingResumeBody) Read(p []byte) (int, error) {
	if !body.sent {
		body.sent = true
		n := copy(p, "efg")
		close(body.started)
		return n, nil
	}
	<-body.ctx.Done()
	return 0, body.ctx.Err()
}

func (body *blockingResumeBody) Close() error {
	return nil
}

func TestDownloadFileCancellationRetainsDurablePartialForResume(t *testing.T) {
	const modified = "Mon, 02 Jan 2006 15:04:05 GMT"
	started := make(chan struct{})
	client := resumeHTTPClient(func(req *http.Request) (*http.Response, error) {
		if req.Header.Get("Range") != "bytes=4-" {
			t.Errorf("Range = %q", req.Header.Get("Range"))
		}
		header := make(http.Header)
		header.Set("Last-Modified", modified)
		header.Set("Content-Range", "bytes 4-6/9")
		return &http.Response{
			StatusCode: http.StatusPartialContent,
			Header: header,
			Body: &blockingResumeBody{ctx: req.Context(), started: started},
			ContentLength: 5,
			Request: req,
		}, nil
	})

	dest := filepath.Join(t.TempDir(), "asset.bin")
	seedResumeState(t, dest, "https://example.test/asset", "last-modified", modified, 9, "abcd")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- New(client).downloadFile(
			ctx, "https://example.test/asset", dest,
			downloadOptions{Kind: fileKindBinary}, nil,
		)
	}()
	<-started
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled transfer error = %v", err)
	}

	part, _ := resumePaths(dest)
	if info, err := os.Stat(part); err != nil || info.Size() != 7 {
		t.Fatalf("durable partial size/stat = %v, %v", info, err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") != "bytes=7-" {
			t.Errorf("Range = %q", r.Header.Get("Range"))
		}
		w.Header().Set("Last-Modified", modified)
		w.Header().Set("Content-Range", "bytes 7-8/9")
		w.Header().Set("Content-Length", "2")
		w.WriteHeader(http.StatusPartialContent)
		_, _ = io.WriteString(w, "hi")
	}))
	defer server.Close()

	// The resource fingerprint excludes query strings, not the host/path.
	// Seed the same resource identity before the second request.
	clearResumeFiles(part, resumePaths(dest).1)
	seedResumeState(t, dest, server.URL, "last-modified", modified, 9, "abcdefg")
	if err := New(server.Client()).downloadFile(
		context.Background(), server.URL, dest,
		downloadOptions{Kind: fileKindBinary}, nil,
	); err != nil {
		t.Fatal(err)
	}
	assertFileContent(t, dest, []byte("abcdefghi"))
}

func TestDownloadFileResumeFailurePreservesExistingDestination(t *testing.T) {
	const modified = "Mon, 02 Jan 2006 15:04:05 GMT"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	dest := filepath.Join(t.TempDir(), "asset.bin")
	original := []byte("previous-complete-file")
	if err := os.WriteFile(dest, original, 0o600); err != nil {
		t.Fatal(err)
	}
	seedResumeState(t, dest, server.URL, "last-modified", modified, 8, "part")
	err := New(server.Client()).downloadFile(
		context.Background(), server.URL, dest,
		downloadOptions{Kind: fileKindBinary}, nil,
	)
	if err == nil || !errors.Is(err, ErrTransient) {
		t.Fatalf("resume error = %v, want transient", err)
	}
	assertFileContent(t, dest, original)
}

func TestDownloadFileRejectsUnsolicitedPartialResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Range", "bytes 0-3/8")
		w.Header().Set("Content-Length", "4")
		w.WriteHeader(http.StatusPartialContent)
		_, _ = io.WriteString(w, "part")
	}))
	defer server.Close()

	dest := filepath.Join(t.TempDir(), "asset.bin")
	err := New(server.Client()).downloadFile(
		context.Background(), server.URL, dest,
		downloadOptions{Kind: fileKindBinary}, nil,
	)
	if err == nil || !errors.Is(err, ErrTransient) {
		t.Fatalf("unsolicited partial response error = %v, want transient", err)
	}
	if _, statErr := os.Stat(dest); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("partial response was published: %v", statErr)
	}
}
