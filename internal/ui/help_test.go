package ui

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestPaletteHelpFirstAndOverlay(t *testing.T) {
	ed := &Editor{}
	ed.Add(NewTab())
	a := &App{ed: ed}
	a.openPalette(false)
	if len(a.items) == 0 || a.items[0] != "app.help" {
		t.Fatalf("primeiro item da paleta = %v", a.items)
	}
	a.exec("app.help")
	if a.mode != modeHelp {
		t.Fatalf("mode = %v", a.mode)
	}
	joined := strings.Join(a.labels, "\n")
	for _, want := range []string{"Ctrl+S", "Ctrl+Q", "GIT_EDITOR", "Salvar", "Sair"} {
		if !strings.Contains(joined, want) {
			t.Errorf("ajuda sem %q", want)
		}
	}
	a.keyOverlay(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone))
	if a.mode != modeEdit {
		t.Fatalf("Esc não fechou ajuda: %v", a.mode)
	}
}

func TestWelcomeOnlyEmptyCleanTab(t *testing.T) {
	if !isWelcomeTab(NewTab()) {
		t.Fatal("aba vazia devia mostrar boas-vindas")
	}
	tab := NewTab()
	tab.Insert("x")
	if isWelcomeTab(tab) {
		t.Fatal("digitar some com as boas-vindas")
	}
	joined := strings.Join(welcomeLines(), "\n")
	for _, want := range []string{"Ctrl+P", "Ctrl+S", "Ctrl+Q", "F1"} {
		if !strings.Contains(joined, want) {
			t.Errorf("boas-vindas sem %q", want)
		}
	}
}
