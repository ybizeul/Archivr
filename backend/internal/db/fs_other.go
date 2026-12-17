//go:build !linux

package db

func checkNotNFS(string) error {
	return nil
}
