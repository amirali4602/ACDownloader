package jobs

import (
	"os"
	"path/filepath"
)

// DefaultStoreDir returns the per-user configuration directory for job records.
func DefaultStoreDir() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "AdobeConnectDownloader", "jobs"), nil
}
