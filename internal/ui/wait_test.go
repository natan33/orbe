package ui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestWaitCloseLastTabQuits(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "COMMIT_EDITMSG")
	if err := os.WriteFile(p, []byte("msg\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tab, err := OpenTab(p, 0)
	if err != nil {
		t.Fatal(err)
	}
	ed := &Editor{}
	ed.Add(tab)
	a := &App{ed: ed, wait: true}
	a.closeTab(0)
	if !a.quit || len(ed.Tabs) != 0 {
		t.Fatalf("wait fechar última aba: quit=%v tabs=%d", a.quit, len(ed.Tabs))
	}
	// Sem --wait, fechar a última abre uma vazia (editor continua).
	ed2 := &Editor{}
	tab2, _ := OpenTab(p, 0)
	ed2.Add(tab2)
	a2 := &App{ed: ed2}
	a2.closeTab(0)
	if a2.quit || len(ed2.Tabs) != 1 {
		t.Fatalf("sem wait: quit=%v tabs=%d", a2.quit, len(ed2.Tabs))
	}
}

func TestWaitDirtySaveAndQuitReturnsSaved(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "COMMIT_EDITMSG")
	if err := os.WriteFile(p, []byte("antes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tab, err := OpenTab(p, 0)
	if err != nil {
		t.Fatal(err)
	}
	tab.Insert("depois ")
	ed := &Editor{}
	ed.Add(tab)
	a := &App{ed: ed, wait: true, explorer: NewExplorer(dir)}
	a.quitAsk()
	if a.mode != modeConfirmQuit || a.quit {
		t.Fatalf("sujo devia confirmar: mode=%v quit=%v", a.mode, a.quit)
	}
	a.keyOverlay(tcell.NewEventKey(tcell.KeyRune, 's', tcell.ModNone))
	if !a.quit {
		t.Fatal("salvar e sair devia encerrar (retornar ao git)")
	}
	got, _ := os.ReadFile(p)
	if string(got) != "depois antes\n" {
		t.Fatalf("arquivo = %q", got)
	}
}
