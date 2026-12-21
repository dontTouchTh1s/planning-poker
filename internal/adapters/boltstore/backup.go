package boltstore

import (
	"os"
	"time"

	bolt "go.etcd.io/bbolt"
)

// Backup writes a consistent snapshot of srcPath to dstPath. It opens the
// source read-only, so it can run while a server is serving traffic.
func Backup(srcPath, dstPath string) error {
	src, err := bolt.Open(srcPath, 0o600, &bolt.Options{
		ReadOnly: true,
		Timeout:  2 * time.Second,
	})
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.OpenFile(dstPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer dst.Close()

	return src.View(func(tx *bolt.Tx) error {
		_, err := tx.WriteTo(dst)
		return err
	})
}
