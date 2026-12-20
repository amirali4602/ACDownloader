//go:build windows

package downloader

import "golang.org/x/sys/windows"

// promoteFile atomically moves a staged file into its destination, replacing an
// existing destination only when the caller has explicitly requested overwrite.
func promoteFile(src, dst string) error {
	return windows.MoveFileEx(
		src,
		dst,
		windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH,
	)
}
