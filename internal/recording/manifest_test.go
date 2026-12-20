package recording

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInspectDirectoryClassifiesAssetsAndUsesRelativePaths(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"recording.mp4":             "mp4",
		"raw.zip":                   "zip",
		"captions.vtt":              "WEBVTT",
		"transcript.txt":            "transcript",
		"chat.txt":                  "chat",
		"metadata.json":             `{"title":"Lecture","source_url":"https://example.test/?session=secret-token"}`,
		"raw/indexstream.xml":       "<root/>",
		"raw/transcriptstream.xml":  "<root/>",
		"raw/fttitle2.xml":          "<root/>",
		"raw/ftresource3.xml":       "<root/>",
		"raw/ftfileshare4.xml":      "<root/>",
		"raw/segment.flv":           "flv",
		"documents/slides.pdf":      "pdf",
		"misc/unrecognized.payload": "unknown",
		"raw/unrecognized.xml":      "<not valid xml",
		"empty.vtt":                 "",
	}
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("create fixture directory: %v", err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("write fixture %q: %v", name, err)
		}
	}

	manifest, err := InspectDirectory(root)
	if err != nil {
		t.Fatalf("InspectDirectory() error = %v", err)
	}
	if manifest.SchemaVersion != ManifestSchemaVersion {
		t.Fatalf("schema version = %d, want %d", manifest.SchemaVersion, ManifestSchemaVersion)
	}
	if len(manifest.Assets) != len(files) {
		t.Fatalf("asset count = %d, want %d", len(manifest.Assets), len(files))
	}

	got := make(map[string]Asset)
	for _, asset := range manifest.Assets {
		got[asset.Path] = asset
		if filepath.IsAbs(asset.Path) {
			t.Errorf("asset path %q must be relative", asset.Path)
		}
		if strings.Contains(asset.Path, "//") {
			t.Errorf("asset path %q contains duplicate separators", asset.Path)
		}
	}
	expectedKinds := map[string]AssetKind{
		"recording.mp4":             AssetCanonicalMedia,
		"raw.zip":                   AssetRawArchive,
		"captions.vtt":              AssetCaption,
		"empty.vtt":                 AssetCaption,
		"transcript.txt":            AssetTranscript,
		"chat.txt":                  AssetChat,
		"metadata.json":             AssetRecordingMetadata,
		"raw/indexstream.xml":       AssetAdobeConnectXML,
		"raw/transcriptstream.xml":  AssetAdobeConnectXML,
		"raw/fttitle2.xml":          AssetAdobeConnectXML,
		"raw/ftresource3.xml":       AssetAdobeConnectXML,
		"raw/ftfileshare4.xml":      AssetAdobeConnectXML,
		"raw/segment.flv":           AssetMediaSegment,
		"documents/slides.pdf":      AssetDocument,
		"misc/unrecognized.payload": AssetUnknown,
		"raw/unrecognized.xml":      AssetUnknown,
	}
	for path, want := range expectedKinds {
		asset, ok := got[path]
		if !ok {
			t.Errorf("manifest missing %q", path)
			continue
		}
		if asset.Kind != want {
			t.Errorf("%s kind = %q, want %q", path, asset.Kind, want)
		}
	}
	if got["empty.vtt"].SizeBytes != 0 {
		t.Errorf("empty file size = %d, want 0", got["empty.vtt"].SizeBytes)
	}
	if got["recording.mp4"].Extension != ".mp4" {
		t.Errorf("MP4 extension = %q, want .mp4", got["recording.mp4"].Extension)
	}
}

func TestInspectDirectoryIsStableAndDoesNotExposeMetadataContents(t *testing.T) {
	root := t.TempDir()
	secret := "signed-session-secret"
	content := `{"source_url":"https://example.test/recording?session=` + secret + `","cookie":"` + secret + `"}`
	if err := os.WriteFile(filepath.Join(root, "metadata.json"), []byte(content), 0o600); err != nil {
		t.Fatalf("write metadata: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "b.bin"), []byte("b"), 0o600); err != nil {
		t.Fatalf("write b: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "a.bin"), []byte("a"), 0o600); err != nil {
		t.Fatalf("write a: %v", err)
	}

	first, err := InspectDirectory(root)
	if err != nil {
		t.Fatalf("first inspection: %v", err)
	}
	second, err := InspectDirectory(root)
	if err != nil {
		t.Fatalf("second inspection: %v", err)
	}
	firstJSON, err := json.Marshal(first)
	if err != nil {
		t.Fatalf("marshal first manifest: %v", err)
	}
	secondJSON, err := json.Marshal(second)
	if err != nil {
		t.Fatalf("marshal second manifest: %v", err)
	}
	if string(firstJSON) != string(secondJSON) {
		t.Fatalf("manifest is not stable:\n%s\n%s", firstJSON, secondJSON)
	}
	if strings.Contains(string(firstJSON), secret) {
		t.Fatal("manifest leaked metadata contents or credentials")
	}
	metadataAfter, err := os.ReadFile(filepath.Join(root, "metadata.json"))
	if err != nil {
		t.Fatalf("read metadata after inspection: %v", err)
	}
	if string(metadataAfter) != content {
		t.Fatal("inspection modified metadata.json")
	}
	if first.Assets[0].Path != "a.bin" || first.Assets[1].Path != "b.bin" {
		t.Fatalf("assets are not sorted by relative path: %+v", first.Assets)
	}
}

func TestInspectDirectoryUsesExistingDownloaderFixtures(t *testing.T) {
	root := filepath.Join("..", "downloader", "testdata", "lecture1")
	manifest, err := InspectDirectory(root)
	if err != nil {
		t.Fatalf("InspectDirectory(fixture) error = %v", err)
	}
	kinds := make(map[string]AssetKind)
	for _, asset := range manifest.Assets {
		kinds[asset.Path] = asset.Kind
	}
	for path, want := range map[string]AssetKind{
		"indexstream.xml":      AssetAdobeConnectXML,
		"transcriptstream.xml": AssetAdobeConnectXML,
		"ftfileshare10.xml":    AssetAdobeConnectXML,
		"fttitle2.xml":         AssetAdobeConnectXML,
		"captions.vtt":         AssetCaption,
		"raw_captions.vtt":     AssetCaption,
	} {
		if got := kinds[path]; got != want {
			t.Errorf("%s kind = %q, want %q", path, got, want)
		}
	}
}

func TestInspectDirectoryRejectsMissingAndNonDirectoryRoots(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	if _, err := InspectDirectory(missing); err == nil {
		t.Fatal("InspectDirectory(missing) returned nil error")
	}

	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, []byte("not a directory"), 0o600); err != nil {
		t.Fatalf("write root file: %v", err)
	}
	if _, err := InspectDirectory(file); err == nil {
		t.Fatal("InspectDirectory(file) returned nil error")
	}
}

func TestInspectDirectorySkipsSymlinksWithoutFollowingTargets(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	target := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(target, []byte("do not inventory"), 0o600); err != nil {
		t.Fatalf("write symlink target: %v", err)
	}
	link := filepath.Join(root, "linked.txt")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks are unavailable on %s: %v", runtime.GOOS, err)
	}
	directoryLink := filepath.Join(root, "linked-directory")
	if err := os.Symlink(outside, directoryLink); err != nil {
		t.Skipf("directory symlinks are unavailable on %s: %v", runtime.GOOS, err)
	}

	manifest, err := InspectDirectory(root)
	if err != nil {
		t.Fatalf("InspectDirectory() error = %v", err)
	}
	if len(manifest.Assets) != 0 {
		t.Fatalf("symlink was inventoried or followed: %+v", manifest.Assets)
	}
}

func TestInspectDirectoryReturnsEmptyArrayForEmptyRoot(t *testing.T) {
	manifest, err := InspectDirectory(t.TempDir())
	if err != nil {
		t.Fatalf("InspectDirectory() error = %v", err)
	}
	if manifest.Assets == nil || len(manifest.Assets) != 0 {
		t.Fatalf("empty manifest assets = %#v, want non-nil empty slice", manifest.Assets)
	}
}
