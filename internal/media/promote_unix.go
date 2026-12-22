//go:build !windows

package media

import "os"

func promoteFile(source, destination string, overwrite bool) error {
	if overwrite {
		return os.Rename(source, destination)
	}
	if err := os.Link(source, destination); err != nil {
		return err
	}
	if err := os.Remove(source); err != nil {
		_ = os.Remove(destination)
		return err
	}
	return nil
}
