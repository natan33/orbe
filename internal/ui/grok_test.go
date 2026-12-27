package ui

import (
	"path/filepath"
	"strings"
	"testing"

	"orbe/internal/fileio"
)

func TestStatusWarningsElevatedSensitiveSymlink(t *testing.T) {
	tab := NewTab()
	tab.Path = filepath.Join("projeto", "link.txt")
	tab.Sensitive = true
	tab.Doc = &fileio.Document{}
	tab.Doc.IsSymlink = true
	tab.Doc.ResolvedPath = filepath.Join("outro", "real.txt")
	a := &App{ed: &Editor{Tabs: []*Tab{tab}}, elevated: true}
	a.ed.Msg = "pronto"
	got := a.statusWarnings(tab)
	for _, want := range []string{"processo elevado", "arquivo sensível", "link →", "real.txt", "pronto"} {
		if !strings.Contains(got, want) {
			t.Errorf("rodapé sem %q: %q", want, got)
		}
	}
	// Sem link/elevado, nenhum aviso inventado.
	plain := NewTab()
	plain.Path = filepath.Join("projeto", "a.txt")
	plain.Doc = &fileio.Document{}
	plain.Doc.ResolvedPath = plain.Path
	b := &App{ed: &Editor{Tabs: []*Tab{plain}}}
	if got := b.statusWarnings(plain); strings.Contains(got, "elevado") || strings.Contains(got, "link") {
		t.Errorf("aviso falso: %q", got)
	}
}

func TestDiscardRecoveryDeletesCopy(t *testing.T) {
	store, err := fileio.NewRecoveryStore(filepath.Join(t.TempDir(), "recovery"))
	if err != nil {
		t.Fatal(err)
	}
	id, err := store.Write(filepath.Join(t.TempDir(), "a.txt"), "rascunho\n", fileio.Format{}, fileio.RecoveryOptions{})
	if err != nil {
		t.Fatal(err)
	}
	tab := NewTab()
	tab.RecoveryID = id
	a := &App{recovery: store}
	a.discardRecovery(tab)
	if tab.RecoveryID != "" {
		t.Errorf("RecoveryID não limpo: %q", tab.RecoveryID)
	}
	if list, _ := store.List(); len(list) != 0 {
		t.Errorf("cópia de recuperação sobrou: %+v", list)
	}
	// Sem store/sem ID não quebra.
	(&App{}).discardRecovery(NewTab())
}
