//go:build !windows

package downloader

import "os"

// promoteFile atomically moves a staged file into its destination on the same filesystem.
func promoteFile(src, dst string, overwrite bool) error {
	if overwrite {
		return os.Rename(src, dst)
	}
	if err := os.Link(src, dst); err != nil {
		return err
	}
	return os.Remove(src)
}
