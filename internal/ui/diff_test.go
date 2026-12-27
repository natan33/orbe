package ui

import (
	"strings"
	"testing"
)

func TestPrevRestoreSemDisco(t *testing.T) {
	old := tab("antes\nlinha")
	nt := tab("depois\nlinha")
	if !nt.stashPrevFrom(old) || !nt.HasPrev {
		t.Fatal("guardar anterior")
	}
	if !nt.RestorePrev() || nt.Buf.String() != "antes\nlinha" {
		t.Fatalf("voltar: %q", nt.Buf.String())
	}
	if !nt.Buf.Dirty() {
		t.Fatal("restaurado em memória deve ficar sujo (não gravou)")
	}
	if !nt.RestorePrev() || nt.Buf.String() != "depois\nlinha" {
		t.Fatalf("voltar de novo: %q", nt.Buf.String())
	}
}

func TestPrevSensivelEGrandeFora(t *testing.T) {
	old := tab("segredo")
	old.Sensitive = true
	nt := tab("novo")
	if nt.stashPrevFrom(old) || nt.HasPrev {
		t.Fatal("sensível não guarda cópia")
	}
	big := tab(strings.Repeat("x", maxPrevBytes+1))
	if nt.stashPrevFrom(big) || nt.HasPrev {
		t.Fatal("acima do teto não guarda")
	}
	if nt.RestorePrev() {
		t.Fatal("sem anterior não restaura")
	}
}

func TestDiffLines(t *testing.T) {
	if diffLines("a\nb", "a\nb") != nil {
		t.Fatal("igual sem diff")
	}
	got := strings.Join(diffLines("a\nb\nc", "a\nB\nc\nd"), "\n")
	for _, want := range []string{"- b", "+ B", "+ d", "  a"} {
		if !strings.Contains(got, want) {
			t.Fatalf("diff sem %q:\n%s", want, got)
		}
	}
	// contexto limitado: arquivo longo, mudança no meio
	var sb strings.Builder
	for i := 0; i < 100; i++ {
		sb.WriteString("linha\n")
	}
	old := sb.String()
	lines := diffLines(old, strings.Replace(old, "linha\nlinha\nlinha\n", "linha\nMUDOU\nlinha\n", 1))
	if len(lines) > 12 {
		t.Fatalf("contexto estourou: %d linhas", len(lines))
	}
}
