package downloader

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseRecordingURLCases(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantID  string
		wantErr bool
	}{
		{name: "https recording", input: "https://example.com/room/recording-1/", wantID: "recording-1"},
		{name: "scheme is inferred", input: "example.com/room/recording-2", wantID: "recording-2"},
		{
			name:   "nested recording path uses final segment",
			input:  "https://example.com/a/b/recording-3",
			wantID: "recording-3",
		},
		{name: "missing host", input: "https:///recording", wantErr: true},
		{name: "missing recording ID", input: "https://example.com/", wantErr: true},
		{name: "malformed escape", input: "https://%zz", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseRecordingURL(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseRecordingURL(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if err == nil && got.ID != tt.wantID {
				t.Errorf("recording ID = %q, want %q", got.ID, tt.wantID)
			}
		})
	}
}

func TestRecordingPageDiscoveryVariants(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		wantTitle string
		wantVideo string
		wantVTT   string
	}{
		{
			name:      "HTML video and track elements",
			body:      `<title>HTML</title><video src="/media.mp4"><track src="/captions.vtt"></video>`,
			wantTitle: "HTML",
			wantVideo: "/media.mp4",
			wantVTT:   "/captions.vtt",
		},
		{
			name:      "JavaScript transcript filename fallback",
			body:      `<title>JS</title><script>var transcriptFilename = 'lecture\x20captions.vtt';</script>`,
			wantTitle: "JS",
			wantVTT:   "lecture captions.vtt",
		},
		{
			name:      "CAS stream takes precedence over video element",
			body:      `<title>CAS</title><video src="/fallback.mp4"></video><script>var casRecordingURL = '/signed.mp4?token=secret';</script>`,
			wantTitle: "CAS",
			wantVideo: "/signed.mp4?token=secret",
		},
		{
			name:      "malformed HTML returns available title without inventing media",
			body:      `<html><title>Partial page</title><video><track></html>`,
			wantTitle: "Partial page",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = fmt.Fprint(w, tt.body)
			}))
			defer server.Close()

			dl := New(server.Client())
			info, err := dl.fetchPageInfo(context.Background(), server.URL+"/recording/", "", nil)
			if err != nil {
				t.Fatalf("fetchPageInfo error: %v", err)
			}
			if info.Title != tt.wantTitle || info.VideoSrc != tt.wantVideo || info.VTTPath != tt.wantVTT {
				t.Fatalf("page info = %+v, want title=%q video=%q vtt=%q", info, tt.wantTitle, tt.wantVideo, tt.wantVTT)
			}
		})
	}
}
func TestFetchPageInfoHTTPStatuses(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		wantAuth bool
		wantErr  bool
	}{
		{name: "unauthorized", status: http.StatusUnauthorized, wantAuth: true, wantErr: true},
		{name: "forbidden", status: http.StatusForbidden, wantAuth: true, wantErr: true},
		{
			name:     "server error is treated as auth required by inherited behavior",
			status:   http.StatusInternalServerError,
			wantAuth: true,
			wantErr:  true,
		},
		{name: "not found is unexpected status", status: http.StatusNotFound, wantErr: true},
		{name: "bad gateway is unexpected status", status: http.StatusBadGateway, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
			}))
			defer server.Close()

			_, err := New(server.Client()).fetchPageInfo(context.Background(), server.URL+"/recording/", "", nil)
			if (err != nil) != tt.wantErr {
				t.Fatalf("fetchPageInfo error = %v, wantErr %v", err, tt.wantErr)
			}
			if errors.Is(err, ErrAuthRequired) != tt.wantAuth {
				t.Fatalf(
					"errors.Is(err, ErrAuthRequired) = %v, want %v (err=%v)",
					errors.Is(err, ErrAuthRequired), tt.wantAuth, err,
				)
			}
		})
	}
}

func TestFetchPageInfoFollowsRedirect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/recording/" {
			http.Redirect(w, r, "/actual-recording/", http.StatusFound)
			return
		}
		if r.URL.Path == "/actual-recording/" {
			_, _ = fmt.Fprint(w, `<html><title>Redirected recording</title><video src="/video.mp4"></video></html>`)
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	info, err := New(server.Client()).fetchPageInfo(context.Background(), server.URL+"/recording/", "", nil)
	if err != nil {
		t.Fatalf("fetchPageInfo error: %v", err)
	}
	if info.Title != "Redirected recording" || info.VideoSrc != "/video.mp4" {
		t.Fatalf("unexpected redirected page info: %+v", info)
	}
}

func TestSanitizeOutputNames(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "  Lecture 1  ", want: "Lecture 1"},
		{input: `Lecture: Intro/Part\One?*`, want: "Lecture  Intro Part One"},
		{input: "name\x00with\ncontrols", want: "name with controls"},
		{input: "   ", want: "recording"},
		{input: ".", want: "recording"},
		{input: "..", want: "recording"},
		{input: "../", want: "recording"},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%q", tt.input), func(t *testing.T) {
			if got := sanitize(tt.input); got != tt.want {
				t.Errorf("sanitize(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestDownloadPreservesExistingOutputOnCollision(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/rec/":
			_, _ = fmt.Fprint(w, "<html><title>Existing Lecture</title></html>")
		case "/rec/output/rec.zip":
			http.NotFound(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	output := t.TempDir()
	root := filepath.Join(output, "Existing Lecture")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	existing := filepath.Join(root, "keep.txt")
	if err := os.WriteFile(existing, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := New(server.Client()).Download(context.Background(), server.URL+"/rec/", Options{OutputDir: output})
	if !errors.Is(err, ErrDirectoryExists) {
		t.Fatalf("Download error = %v, want ErrDirectoryExists", err)
	}
	assertFileContent(t, existing, []byte("original"))
}

func TestExtractZipRejectsPathTraversal(t *testing.T) {
	tmp := t.TempDir()
	zipPath := filepath.Join(tmp, "unsafe.zip")
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	entry, err := writer.Create("../escaped.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte("outside")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(zipPath, archive.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(tmp, "extracted")
	if err := extractZip(zipPath, dest); err == nil {
		t.Fatal("expected path traversal entry to be rejected")
	}
	if _, err := os.Stat(filepath.Join(tmp, "escaped.txt")); !os.IsNotExist(err) {
		t.Fatalf("path traversal created an outside file, stat error: %v", err)
	}
}

func TestRedactURLCredentialsAndSignedQueryValues(t *testing.T) {
	raw := "https://user:pass@example.com/recording?session=session-secret&cookie=cookie-secret&token=token-secret&X-Amz-Credential=credential-secret&X-Amz-Signature=signature-secret&Policy=policy-secret&download=zip#fragment-secret"
	got := redactURL(raw)

	for _, secret := range []string{
		"user", "pass", "session-secret", "cookie-secret", "token-secret", "credential-secret",
		"signature-secret", "policy-secret", "fragment-secret",
	} {
		if strings.Contains(got, secret) {
			t.Errorf("redacted URL %q still contains %q", got, secret)
		}
	}
	if !strings.Contains(got, "download=zip") {
		t.Errorf("redacted URL should retain non-sensitive query parameters: %q", got)
	}
	for _, marker := range []string{"session=%5BREDACTED%5D", "token=%5BREDACTED%5D"} {
		if !strings.Contains(got, marker) {
			t.Errorf("redacted URL %q does not contain %q", got, marker)
		}
	}
}

func TestTruncateURLAlsoRedactsCredentials(t *testing.T) {
	got := truncateURL("https://example.com/recording?session=do-not-log&token=also-secret")
	if strings.Contains(got, "do-not-log") || strings.Contains(got, "also-secret") {
		t.Fatalf("truncateURL leaked credentials: %q", got)
	}
}

func TestDownloadFailsWhenNoMediaAssetsAreAvailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rec/" {
			_, _ = fmt.Fprint(w, "<html><title>Metadata Only</title></html>")
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	output := t.TempDir()
	result, err := New(server.Client()).Download(context.Background(), server.URL+"/rec/", Options{OutputDir: output})
	if err == nil || !strings.Contains(err.Error(), "no assets could be downloaded") {
		t.Fatalf("Download error = %v, want no-assets error", err)
	}
	if result.MP4Path != "" || result.ZipPath != "" {
		t.Fatalf("unexpected asset paths for missing media: %+v", result)
	}
}

type captureLogger struct {
	entries []string
}

func (l *captureLogger) add(msg any, keyvals ...any) {
	l.entries = append(l.entries, fmt.Sprint(msg, " ", keyvals))
}
func (l *captureLogger) Debug(msg any, keyvals ...any) { l.add(msg, keyvals...) }
func (l *captureLogger) Info(msg any, keyvals ...any)  { l.add(msg, keyvals...) }
func (l *captureLogger) Warn(msg any, keyvals ...any)  { l.add(msg, keyvals...) }
func (l *captureLogger) Error(msg any, keyvals ...any) { l.add(msg, keyvals...) }

func TestPageDiscoveryLogsRedactSessionAndSignedURL(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		body := fmt.Sprintf(
			`<script>var casRecordingURL='%s/v?token=v-secret&Signature=s-secret';</script>`,
			server.URL,
		)
		_, _ = fmt.Fprint(w, body)
	}))
	defer server.Close()

	logger := &captureLogger{}
	pageURL := server.URL + "/recording/?session=page-secret"
	_, err := New(server.Client()).fetchPageInfo(context.Background(), pageURL, "", logger)
	if err != nil {
		t.Fatalf("fetchPageInfo error: %v", err)
	}

	logged := strings.Join(logger.entries, "\n")
	for _, secret := range []string{"page-secret", "v-secret", "s-secret"} {
		if strings.Contains(logged, secret) {
			t.Errorf("log output contains secret %q: %s", secret, logged)
		}
	}
}
func TestWriteMetadataSanitizesSourceURL(t *testing.T) {
	root := t.TempDir()
	info := recordingInfo{
		Source:   "https://user:password@example.com/recording/?session=TOP_SECRET&other=value#fragment",
		ID:       "recording",
		Hostname: "example.com",
	}
	if err := writeMetadata(root, info, Result{Title: "Recording"}); err != nil {
		t.Fatalf("writeMetadata: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, "metadata.json"))
	if err != nil {
		t.Fatalf("read metadata: %v", err)
	}
	content := string(data)
	for _, secret := range []string{"user", "password", "TOP_SECRET", "other=value", "fragment"} {
		if strings.Contains(content, secret) {
			t.Fatalf("metadata contains sensitive URL component %q: %s", secret, content)
		}
	}
	if !strings.Contains(content, `"source_url": "https://example.com/recording/"`) {
		t.Fatalf("metadata does not contain sanitized recording URL: %s", content)
	}
}

// Both the page and ZIP requests must observe the same cancelled context.
// This keeps the fixture deterministic without waiting for a network timeout.
func TestDownloadReturnsContextCancellationWhenNoAssetsArrive(t *testing.T) {
	started := make(chan struct{}, 2)
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-r.Context().Done()
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	d := New(server.Client())
	done := make(chan error, 1)
	go func() {
		_, err := d.Download(ctx, server.URL+"/recording/", Options{OutputDir: t.TempDir()})
		done <- err
	}()

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("download did not start its HTTP requests")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Download error = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("download did not return after cancellation")
	}
}
