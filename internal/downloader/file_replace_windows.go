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
	srcPath, err := windows.UTF16PtrFromString(src)
	if err != nil {
		return err
	}
	dstPath, err := windows.UTF16PtrFromString(dst)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(srcPath, dstPath, flags)
}
