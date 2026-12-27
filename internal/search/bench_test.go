package search

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Projeto sintético: 200 arquivos .py de ~5 KB (docs/BENCHMARKS.md).
func benchProject(b *testing.B) string {
	b.Helper()
	root := b.TempDir()
	body := strings.Repeat("def f(x): return x + 1\n", 200)
	for i := 0; i < 200; i++ {
		dir := filepath.Join(root, fmt.Sprintf("pkg%02d", i%10))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			b.Fatal(err)
		}
		p := filepath.Join(dir, fmt.Sprintf("mod%03d.py", i))
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			b.Fatal(err)
		}
	}
	return root
}

func BenchmarkListFiles200(b *testing.B) {
	root := benchProject(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if got := ListFiles(root); len(got) != 200 {
			b.Fatalf("arquivos: %d", len(got))
		}
	}
}

func BenchmarkSearch200(b *testing.B) {
	root := benchProject(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if got := Search(root, "return x", 100); len(got) != 100 {
			b.Fatalf("resultados: %d", len(got))
		}
	}
}
