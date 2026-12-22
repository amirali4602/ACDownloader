//go:build !windows

package downloader

import "os"

func replaceResumeMetadata(src, dst string) error {
	return os.Rename(src, dst)
}
