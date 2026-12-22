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
		server.URL+"/asset",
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
		server.URL+"/asset",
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
			w.Header().Set("Accept-Ranges", "bytes")
			w.Header().Set("ETag", "\"v1\"")
			w.Header().Set("Content-Length", "8")
			_, _ = io.WriteString(w, "part")
			w.(http.Flusher).Flush()
			if h, ok := w.(http.Hijacker); ok {
				conn, _, err := h.Hijack()
				if err == nil {
					_ = conn.Close()
				}
			}
		case 2:
			if r.Header.Get("Range") != "bytes=4-" {
				t.Errorf("Range = %q", r.Header.Get("Range"))
			}
			w.Header().Set("Content-Range", "bytes */8")
			w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
		case 3:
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
	assertFileContent(t, dest, []byte("fullfile"))
	if requests.Load() != 3 {
		t.Fatalf("requests = %d, want 3", requests.Load())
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
