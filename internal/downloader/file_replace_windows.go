//go:build windows

package downloader

import "golang.org/x/sys/windows"

// promoteFile atomically moves a staged file into its destination, replacing an
// existing destination only when the caller has explicitly requested overwrite.
func promoteFile(src, dst string, overwrite bool) error {
	flags := uint32(windows.MOVEFILE_WRITE_THROUGH)
	if overwrite {
		flags |= windows.MOVEFILE_REPLACE_EXISTING
	}
	return windows.MoveFileEx(src, dst, flags)
}
