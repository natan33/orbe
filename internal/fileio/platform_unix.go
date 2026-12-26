//go:build unix

package fileio

import (
	"os"
	"syscall"
)

// platformReplace substitui dest pelo temporário com rename, atômico dentro
// da mesma pasta. O parâmetro exists só importa no Windows.
func platformReplace(temp, dest string, exists bool) error {
	return os.Rename(temp, dest)
}

// applyPerm dá ao temporário as permissões do arquivo que ele vai
// substituir, para o rename não trocar um 0644 (ou um executável) por 0600.
func applyPerm(f *os.File, perm os.FileMode) error {
	return f.Chmod(perm)
}

func syncDir(dir string) {
	if d, err := os.Open(dir); err == nil {
		d.Sync()
		d.Close()
	}
}

func hardLinkCount(path string, info os.FileInfo) int {
	if st, ok := info.Sys().(*syscall.Stat_t); ok && st.Nlink > 1 {
		return int(st.Nlink)
	}
	return 1
}
