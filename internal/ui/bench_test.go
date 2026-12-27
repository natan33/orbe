package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Benchmarks de arquivo grande (docs/BENCHMARKS.md). Sem perfis de
// recurso ainda: isto mede o custo atual para decidir depois.

func benchFile(b *testing.B, size int) string {
	b.Helper()
	line := "def funcao(x): return x + 1  # linha de teste do Orbe\n"
	content := strings.Repeat(line, size/len(line)+1)[:size]
	p := filepath.Join(b.TempDir(), "grande.py")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		b.Fatal(err)
	}
	return p
}

func BenchmarkOpenTab1MB(b *testing.B) {
	p := benchFile(b, 1<<20)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := OpenTab(p, 0); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkOpenTab10MB(b *testing.B) {
	p := benchFile(b, 10<<20)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := OpenTab(p, 0); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkInsertTab1MB(b *testing.B) {
	p := benchFile(b, 1<<20)
	t, err := OpenTab(p, 0)
	if err != nil {
		b.Fatal(err)
	}
	t.Cursor = t.Buf.Len() / 2
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		t.Insert("x")
		t.Backspace()
	}
}

func BenchmarkDiffLines5k(b *testing.B) {
	var sb strings.Builder
	for i := 0; i < 5000; i++ {
		sb.WriteString("linha comum do arquivo\n")
	}
	old := sb.String()
	newText := strings.Replace(old, "linha comum", "linha MUDOU", 3)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = diffLines(old, newText)
	}
}
