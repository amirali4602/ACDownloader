//go:build !windows

package downloader

import "os"

// promoteFile atomically moves a staged file into its destination on the same filesystem.
func promoteFile(src, dst string) error {
	return os.Rename(src, dst)
}
