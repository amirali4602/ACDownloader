package downloader

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const resumeMetadataVersion = 1

type resumeMetadata struct {
	Version        int    `json:"version"`
	URLKey         string `json:"url_key"`
	ValidatorType  string `json:"validator_type"`
	ValidatorValue string `json:"validator_value"`
	TotalSize      int64  `json:"total_size"`
}

func resumePaths(dest string) (string, string) {
	return dest + ".resume.part", dest + ".resume.json"
}

func resumeURLKey(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", errors.New("invalid download URL")
	}
	// Query values and userinfo may contain short-lived credentials. The
	// fingerprint intentionally identifies only the resource location; the
	// server validator remains authoritative for byte continuity.
	u.User = nil
	u.RawQuery = ""
	u.Fragment = ""
	sum := sha256.Sum256([]byte(u.Scheme + "://" + u.Host + u.EscapedPath()))
	return hex.EncodeToString(sum[:]), nil
}

func responseValidator(h http.Header) (kind, value string) {
	if etag := strings.TrimSpace(h.Get("ETag")); strings.HasPrefix(etag, "\"") &&
		strings.HasSuffix(etag, "\"") && !strings.HasPrefix(strings.ToUpper(etag), "W/") {
		return "etag", etag
	}
	if modified := strings.TrimSpace(h.Get("Last-Modified")); modified != "" {
		if _, err := http.ParseTime(modified); err == nil {
			return "last-modified", modified
		}
	}
	return "", ""
}

func validatorMatches(meta resumeMetadata, h http.Header) bool {
	switch meta.ValidatorType {
	case "etag":
		return h.Get("ETag") == meta.ValidatorValue && !strings.HasPrefix(strings.ToUpper(h.Get("ETag")), "W/")
	case "last-modified":
		return h.Get("Last-Modified") == meta.ValidatorValue
	default:
		return false
	}
}

func supportsByteRanges(h http.Header) bool {
	for token := range strings.SplitSeq(h.Get("Accept-Ranges"), ",") {
		if strings.EqualFold(strings.TrimSpace(token), "bytes") {
			return true
		}
	}
	return false
}

func parseContentRange(raw string) (start, end, total int64, err error) {
	fields := strings.Fields(raw)
	if len(fields) != 2 || !strings.EqualFold(fields[0], "bytes") {
		return 0, 0, 0, errors.New("invalid Content-Range")
	}
	span := fields[1]
	parts := strings.Split(span, "/")
	if len(parts) != 2 || parts[1] == "*" {
		return 0, 0, 0, errors.New("invalid Content-Range")
	}
	bounds := strings.Split(parts[0], "-")
	if len(bounds) != 2 {
		return 0, 0, 0, errors.New("invalid Content-Range")
	}
	start, err = strconv.ParseInt(bounds[0], 10, 64)
	if err != nil {
		return 0, 0, 0, errors.New("invalid Content-Range start")
	}
	end, err = strconv.ParseInt(bounds[1], 10, 64)
	if err != nil {
		return 0, 0, 0, errors.New("invalid Content-Range end")
	}
	total, err = strconv.ParseInt(parts[1], 10, 64)
	if err != nil || start < 0 || end < start || total <= end {
		return 0, 0, 0, errors.New("invalid Content-Range bounds")
	}
	return start, end, total, nil
}

func readResumeMetadata(path string) (resumeMetadata, error) {
	var meta resumeMetadata
	info, err := os.Lstat(path)
	if err != nil {
		return meta, err
	}
	if !info.Mode().IsRegular() || info.Size() > 4096 {
		return meta, errors.New("invalid resume metadata file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return meta, err
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		return meta, err
	}
	if meta.Version != resumeMetadataVersion || meta.URLKey == "" ||
		(meta.ValidatorType != "etag" && meta.ValidatorType != "last-modified") ||
		meta.ValidatorValue == "" || meta.TotalSize <= 0 {
		return resumeMetadata{}, errors.New("invalid resume metadata")
	}
	return meta, nil
}

func writeResumeMetadata(path string, meta resumeMetadata) error {
	data, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".resume-meta-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return replaceResumeMetadata(name, path)
}

func clearResumeFiles(part, metadata string) {
	_ = os.Remove(part)
	_ = os.Remove(metadata)
}

func (d *Downloader) downloadFile(
	ctx context.Context,
	fileURL, dest string,
	opts downloadOptions,
	logger Logger,
) error {
	return d.downloadFileResumable(ctx, fileURL, dest, opts, logger, true)
}

// downloadFileResumable resumes only when a previous response explicitly
// advertised byte ranges and supplied a strong ETag or Last-Modified validator.
func (d *Downloader) downloadFileResumable(
	ctx context.Context,
	fileURL, dest string,
	opts downloadOptions,
	logger Logger,
	allowRestart bool,
) (retErr error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	urlKey, err := resumeURLKey(fileURL)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return fmt.Errorf("create download directory: %w", err)
	}
	partPath, metadataPath := resumePaths(dest)
	meta, metaErr := readResumeMetadata(metadataPath)
	partInfo, partErr := os.Lstat(partPath)
	resuming := metaErr == nil && partErr == nil && partInfo.Mode().IsRegular() &&
		meta.URLKey == urlKey && partInfo.Size() > 0 && partInfo.Size() <= meta.TotalSize
	if !resuming {
		clearResumeFiles(partPath, metadataPath)
	}

	var req *http.Request
	req, err = http.NewRequestWithContext(ctx, http.MethodGet, fileURL, nil)
	if err != nil {
		return err
	}
	reqOpts := requestOptions{Cookies: opts.Cookies, Referer: opts.Referer}
	if opts.Kind == fileKindVideo || opts.Kind == fileKindBinary {
		reqOpts.AcceptType = "video"
	}
	applyRequestOptions(req, reqOpts)
	if resuming && partInfo.Size() == meta.TotalSize {
		return d.promoteResumedFile(partPath, metadataPath, dest, meta.TotalSize, opts)
	}
	if resuming {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", partInfo.Size()))
		req.Header.Set("If-Range", meta.ValidatorValue)
	}
	resp, err := d.client.Do(req)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		return fmt.Errorf("%w: request failed: %w", ErrTransient, err)
	}
	defer resp.Body.Close()

	if resuming && resp.StatusCode == http.StatusRequestedRangeNotSatisfiable {
		clearResumeFiles(partPath, metadataPath)
		if !allowRestart {
			return fmt.Errorf("%w: server rejected resume range", ErrTransient)
		}
		return d.downloadFileWithoutResume(ctx, fileURL, dest, opts, logger)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		statusErr := &HTTPStatusError{StatusCode: resp.StatusCode, RetryAfter: resp.Header.Get("Retry-After")}
		if resp.StatusCode == http.StatusNotFound {
			return fmt.Errorf("%w: %w", ErrNotFound, statusErr)
		}
		if resp.StatusCode == http.StatusForbidden {
			return fmt.Errorf("returned 403 (token may be expired or already used): %w", statusErr)
		}
		if resp.StatusCode == http.StatusRequestTimeout ||
			resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			return fmt.Errorf("%w: %w", ErrTransient, statusErr)
		}
		return statusErr
	}

	appendMode := false
	var totalSize int64
	if resuming && resp.StatusCode == http.StatusPartialContent {
		start, end, total, rangeErr := parseContentRange(resp.Header.Get("Content-Range"))
		expectedStart := partInfo.Size()
		rangeLength := end - start + 1
		if rangeErr != nil || start != expectedStart || total != meta.TotalSize ||
			!validatorMatches(meta, resp.Header) ||
			(resp.ContentLength >= 0 && resp.ContentLength != rangeLength) {
			_ = resp.Body.Close()
			clearResumeFiles(partPath, metadataPath)
			if !allowRestart {
				return fmt.Errorf("%w: resumed response did not match saved range metadata", ErrTransient)
			}
			return d.downloadFileWithoutResume(ctx, fileURL, dest, opts, logger)
		}
		appendMode = true
		totalSize = total
	} else if resp.StatusCode == http.StatusPartialContent {
		_ = resp.Body.Close()
		clearResumeFiles(partPath, metadataPath)
		if !allowRestart {
			return fmt.Errorf("%w: unsolicited partial response", ErrTransient)
		}
		return d.downloadFileWithoutResume(ctx, fileURL, dest, opts, logger)
	}

	// A 200 after a Range request means the server ignored Range or If-Range
	// detected a changed representation. Treat it as a fresh full response.
	if !appendMode {
		if opts.Kind == fileKindVideo &&
			strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "text/html") {
			return errors.New("returned HTML instead of video")
		}
		kind, value := responseValidator(resp.Header)
		canResume := supportsByteRanges(resp.Header) && kind != "" && resp.ContentLength > 0
		if canResume {
			meta = resumeMetadata{
				Version:        resumeMetadataVersion,
				URLKey:         urlKey,
				ValidatorType:  kind,
				ValidatorValue: value,
				TotalSize:      resp.ContentLength,
			}
			if err := writeResumeMetadata(metadataPath, meta); err != nil {
				return fmt.Errorf("persist resume metadata: %w", err)
			}
			totalSize = resp.ContentLength
		} else {
			clearResumeFiles(partPath, metadataPath)
			meta = resumeMetadata{}
		}
	}

	openFlags := os.O_CREATE | os.O_WRONLY
	if appendMode {
		openFlags |= os.O_APPEND
	} else {
		openFlags |= os.O_TRUNC
	}
	target := partPath
	if !appendMode && (meta.ValidatorType == "" || meta.TotalSize <= 0) {
		tmp, createErr := os.CreateTemp(filepath.Dir(dest), "."+filepath.Base(dest)+".*.download")
		if createErr != nil {
			return fmt.Errorf("create temporary download: %w", createErr)
		}
		target = tmp.Name()
		if closeErr := tmp.Close(); closeErr != nil {
			_ = os.Remove(target)
			return closeErr
		}
	}
	out, err := os.OpenFile(target, openFlags, 0o600)
	if err != nil {
		return fmt.Errorf("open staged download: %w", err)
	}
	outClosed := false
	discardPartial := false
	defer func() {
		if !outClosed {
			if target == partPath {
				if syncErr := out.Sync(); syncErr != nil {
					discardPartial = true
					retErr = errors.Join(retErr, fmt.Errorf("sync partial download: %w", syncErr))
				}
			}
			if closeErr := out.Close(); closeErr != nil {
				discardPartial = true
				retErr = errors.Join(retErr, fmt.Errorf("close staged download: %w", closeErr))
			}
		}
		if discardPartial {
			clearResumeFiles(partPath, metadataPath)
		}
		if retErr != nil && target != partPath {
			_ = os.Remove(target)
		}
	}()

	var bodyReader io.Reader = resp.Body
	if opts.OnProgress != nil && resp.ContentLength > 0 {
		downloaded := int64(0)
		total := resp.ContentLength
		if appendMode {
			downloaded = partInfo.Size()
			total = totalSize
		}
		bodyReader = &progressReader{
			reader:     bodyReader,
			total:      total,
			downloaded: downloaded,
			onProgress: opts.OnProgress,
		}
		opts.OnProgress(downloaded, total)
	}
	written, copyErr := io.Copy(out, bodyReader)
	if copyErr != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		return fmt.Errorf("%w: transfer body: %w", ErrTransient, copyErr)
	}
	if err := out.Sync(); err != nil {
		return fmt.Errorf("sync staged download: %w", err)
	}
	if err := out.Close(); err != nil {
		outClosed = true
		discardPartial = true
		return fmt.Errorf("close staged download: %w", err)
	}
	outClosed = true
	if appendMode && resp.ContentLength >= 0 && written != resp.ContentLength {
		return fmt.Errorf("%w: incomplete resumed body", ErrTransient)
	}
	if target == partPath {
		info, err := os.Stat(partPath)
		if err != nil {
			return err
		}
		if info.Size() < totalSize {
			return fmt.Errorf("%w: received %d of %d bytes", ErrTransient, info.Size(), totalSize)
		}
		if info.Size() != totalSize {
			clearResumeFiles(partPath, metadataPath)
			return errors.New("download size mismatch")
		}
		if err := d.validateStagedDownload(partPath, opts.Kind); err != nil {
			clearResumeFiles(partPath, metadataPath)
			return err
		}
		if err := promoteFile(partPath, dest, opts.Overwrite); err != nil {
			if !opts.Overwrite && errors.Is(err, os.ErrExist) {
				return fmt.Errorf("%w: %s", ErrOutputExists, dest)
			}
			return fmt.Errorf("promote completed download: %w", err)
		}
		_ = os.Remove(metadataPath)
		return nil
	}
	if err := d.validateStagedDownload(target, opts.Kind); err != nil {
		return err
	}
	if err := promoteFile(target, dest, opts.Overwrite); err != nil {
		if !opts.Overwrite && errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%w: %s", ErrOutputExists, dest)
		}
		return fmt.Errorf("promote completed download: %w", err)
	}
	return nil
}

func (d *Downloader) validateStagedDownload(path string, kind fileKind) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var head [4096]byte
	n, err := io.ReadFull(f, head[:])
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return err
	}
	if isHTMLResponse(http.Header{}, head[:n]) {
		return ErrNotFound
	}
	if kind == fileKindZip && n >= 4 && !isZipSignature(head[:n]) {
		return ErrInvalidZip
	}
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if kind == fileKindVideo && info.Size() < 1024 {
		return fmt.Errorf("file too small (%d bytes), likely an error page", info.Size())
	}
	if info.Size() == 0 {
		return errors.New("downloaded file is empty")
	}
	return nil
}

func (d *Downloader) promoteResumedFile(
	partPath, metadataPath, dest string,
	total int64,
	opts downloadOptions,
) error {
	info, err := os.Stat(partPath)
	if err != nil || info.Size() != total {
		return fmt.Errorf("%w: saved partial size does not match server total", ErrTransient)
	}
	if err := d.validateStagedDownload(partPath, opts.Kind); err != nil {
		clearResumeFiles(partPath, metadataPath)
		return err
	}
	if err := promoteFile(partPath, dest, opts.Overwrite); err != nil {
		if !opts.Overwrite && errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%w: %s", ErrOutputExists, dest)
		}
		return fmt.Errorf("promote completed download: %w", err)
	}
	_ = os.Remove(metadataPath)
	return nil
}

// downloadFileWithoutResume is the pre-resume transfer path used when the
// server does not provide trustworthy range metadata or a safe restart is needed.
func (d *Downloader) downloadFileWithoutResume(
	ctx context.Context,
	fileURL, dest string,
	opts downloadOptions,
	logger Logger,
) error {
	return d.downloadFileLegacy(ctx, fileURL, dest, opts, logger)
}
