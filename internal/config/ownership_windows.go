//go:build windows

package config

import "os"

func preserveOwnership(_ *os.File, _ os.FileInfo) error {
	return nil
}
