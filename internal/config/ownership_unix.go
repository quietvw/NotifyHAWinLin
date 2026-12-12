//go:build !windows

package config

import (
	"os"
	"syscall"
)

func preserveOwnership(file *os.File, existing os.FileInfo) error {
	stat, ok := existing.Sys().(*syscall.Stat_t)
	if !ok {
		return nil
	}
	return file.Chown(int(stat.Uid), int(stat.Gid))
}
