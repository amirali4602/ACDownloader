// Package recording defines the domain model used to inspect downloaded recordings.
package recording

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ManifestSchemaVersion is the JSON schema version emitted by InspectDirectory.
const ManifestSchemaVersion = 1

// AssetKind describes the conservative classification of a recording file.
type AssetKind string

const (
	// AssetCanonicalMedia identifies the preferred MP4 recording file.
	AssetCanonicalMedia    AssetKind = "canonical_media"
	// AssetMediaSegment identifies a source media segment such as FLV.
	AssetMediaSegment      AssetKind = "media_segment"
	// AssetRawArchive identifies the downloaded ZIP archive.
	AssetRawArchive        AssetKind = "raw_archive"
	// AssetCaption identifies a subtitle or caption file.
	AssetCaption           AssetKind = "caption"
	// AssetTranscript identifies a generated plain-text transcript.
	AssetTranscript        AssetKind = "transcript"
	// AssetChat identifies a generated plain-text chat log.
	AssetChat              AssetKind = "chat"
	// AssetRecordingMetadata identifies the downloader metadata JSON file.
	AssetRecordingMetadata AssetKind = "recording_metadata"
	// AssetAdobeConnectXML identifies recognized Adobe Connect XML evidence files.
	AssetAdobeConnectXML   AssetKind = "adobe_connect_xml"
	// AssetDocument identifies a common office or PDF document.
	AssetDocument          AssetKind = "document"
	// AssetUnknown identifies a regular file not matched by a known rule.
	AssetUnknown           AssetKind = "unknown"
)

// Manifest is a stable inventory of files found under one recording directory.
// It intentionally contains no source URLs, request headers, cookies, or file contents.
type Manifest struct {
	SchemaVersion int     `json:"schema_version"`
	Assets        []Asset `json:"assets"`
}

// Asset describes one regular file relative to the inspected recording root.
type Asset struct {
	Path      string    `json:"path"`
	Kind      AssetKind `json:"kind"`
	SizeBytes int64     `json:"size_bytes"`
	Extension string    `json:"extension,omitempty"`
}

// InspectDirectory walks root without modifying it and returns a deterministic
// inventory. Symlinks and non-regular filesystem entries are deliberately skipped;
// symlink targets are never followed. Paths in the manifest always use slash separators.
func InspectDirectory(root string) (Manifest, error) {
	manifest := Manifest{
		SchemaVersion: ManifestSchemaVersion,
		Assets:        make([]Asset, 0),
	}

	rootInfo, err := os.Lstat(root)
	if err != nil {
		return Manifest{}, fmt.Errorf("inspect recording root: %w", err)
	}
	if !rootInfo.IsDir() {
		return Manifest{}, fmt.Errorf("inspect recording root: %q is not a directory", root)
	}

	rootPath, err := filepath.Abs(root)
	if err != nil {
		return Manifest{}, fmt.Errorf("resolve recording root: %w", err)
	}

	err = filepath.WalkDir(rootPath, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf("walk recording directory: %w", walkErr)
		}
		if path == rootPath || entry.IsDir() {
			return nil
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			return nil
		}

		info, infoErr := entry.Info()
		if infoErr != nil {
			return fmt.Errorf("inspect recording asset %q: %w", path, infoErr)
		}
		if !info.Mode().IsRegular() {
			return nil
		}

		relativePath, relErr := filepath.Rel(rootPath, path)
		if relErr != nil {
			return fmt.Errorf("make recording asset path relative: %w", relErr)
		}
		relativePath = filepath.ToSlash(relativePath)
		extension := strings.ToLower(filepath.Ext(relativePath))

		manifest.Assets = append(manifest.Assets, Asset{
			Path:      relativePath,
			Kind:      classifyAsset(relativePath, extension),
			SizeBytes: info.Size(),
			Extension: extension,
		})
		return nil
	})
	if err != nil {
		return Manifest{}, err
	}

	sort.Slice(manifest.Assets, func(i, j int) bool {
		return manifest.Assets[i].Path < manifest.Assets[j].Path
	})

	return manifest, nil
}

func classifyAsset(path, extension string) AssetKind {
	name := strings.ToLower(filepath.Base(path))

	switch extension {
	case ".mp4":
		return AssetCanonicalMedia
	case ".flv", ".f4v":
		return AssetMediaSegment
	case ".zip":
		return AssetRawArchive
	case ".vtt", ".srt":
		return AssetCaption
	case ".xml":
		if name == "indexstream.xml" || name == "transcriptstream.xml" ||
			strings.HasPrefix(name, "fttitle") ||
			strings.HasPrefix(name, "ftresource") ||
			strings.HasPrefix(name, "ftfileshare") {
			return AssetAdobeConnectXML
		}
	case ".json":
		if name == "metadata.json" {
			return AssetRecordingMetadata
		}
	case ".txt":
		if strings.HasPrefix(name, "transcript") {
			return AssetTranscript
		}
		if strings.HasPrefix(name, "chat") {
			return AssetChat
		}
	case ".pdf", ".doc", ".docx", ".ppt", ".pptx", ".xls", ".xlsx", ".odt", ".ods", ".odp":
		return AssetDocument
	}

	return AssetUnknown
}
