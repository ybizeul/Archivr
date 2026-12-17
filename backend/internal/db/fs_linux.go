//go:build linux

package db

import (
	"fmt"
	"path/filepath"
	"syscall"
)

// nfsSuperMagic is the Linux statfs magic number for NFS mounts.
const nfsSuperMagic = 0x6969

func checkNotNFS(dbPath string) error {
	if dbPath == "" || dbPath == ":memory:" {
		return nil
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs(filepath.Dir(dbPath), &st); err != nil {
		return nil
	}
	if uint64(st.Type) == nfsSuperMagic {
		return fmt.Errorf("database path %q is on an NFS mount; SQLite must use a local (non-NFS) volume", dbPath)
	}
	return nil
}
