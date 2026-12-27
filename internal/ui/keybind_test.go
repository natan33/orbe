package ui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestRemappedKeys(t *testing.T) {
	m := remappedKeys(map[string]string{
		"file.save":     "ctrl+shift+s",
		"view.explorer": "ctrl+s", // conflito com padrão de file.save
		"desconhecido":  "ctrl+e",
		"tab.new":       "shift+n", // sem ctrl/alt
	})
	if m["ctrl+shift+s"] != "file.save" || len(m) != 1 {
		t.Fatalf("%v", m)
	}
}

func TestFlowControlFallbackKeys(t *testing.T) {
	// Ctrl+S/Ctrl+Q podem ser consumidos como XOFF/XON pelo
	// terminal/SSH: F2 salva e Ctrl+K S/Q salvam/saem sem eles.
	if id, ok := fallbackKeyCommand(tcell.NewEventKey(tcell.KeyF2, 0, tcell.ModNone)); !ok || id != "file.save" {
		t.Errorf("F2 = %q, %v", id, ok)
	}
	if _, ok := fallbackKeyCommand(tcell.NewEventKey(tcell.KeyF3, 0, tcell.ModNone)); ok {
		t.Error("F3 nao devia mapear")
	}
	for r, want := range map[rune]string{'s': "file.saveAll", 'S': "file.saveAll", 'q': "app.quit", 'Q': "app.quit"} {
		if id, ok := leaderCommand(r); !ok || id != want {
			t.Errorf("Ctrl+K %c = %q, %v; want %q", r, id, ok, want)
		}
	}
}
