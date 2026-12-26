//go:build !windows && !unix

package fileio

import "os"

// Plataformas fora do alvo (Windows) e dos testes (Unix): rename simples,
// sem contagem de hardlinks.
func platformReplace(temp, dest string, exists bool) error {
	return os.Rename(temp, dest)
}

func applyPerm(f *os.File, perm os.FileMode) error {
	return f.Chmod(perm)
}

func syncDir(dir string) {}

func hardLinkCount(path string, info os.FileInfo) int { return 1 }
