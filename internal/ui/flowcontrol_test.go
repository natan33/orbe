package ui

import (
	"errors"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestFlowGuardDisableRestore(t *testing.T) {
	disables, restores := 0, 0
	g, err := newFlowGuard(
		func() error { disables++; return nil },
		func() error { restores++; return nil },
	)
	if err != nil {
		t.Fatal(err)
	}
	if disables != 1 || !g.active {
		t.Fatalf("abertura: disables=%d active=%v", disables, g.active)
	}
	// Idempotente: suspender/resumir não reaplica à toa.
	if err := g.Disable(); err != nil || disables != 1 {
		t.Fatalf("disable repetido: err=%v disables=%d", err, disables)
	}
	if err := g.Restore(); err != nil || restores != 1 || g.active {
		t.Fatalf("restore: err=%v restores=%d active=%v", err, restores, g.active)
	}
	if err := g.Restore(); err != nil || restores != 1 {
		t.Fatalf("restore repetido: err=%v restores=%d", err, restores)
	}
	// Depois de suspender para o shell, resumir desliga de novo.
	if err := g.Disable(); err != nil || disables != 2 || !g.active {
		t.Fatalf("disable apos restore: err=%v disables=%d active=%v", err, disables, g.active)
	}
	if err := g.Restore(); err != nil || restores != 2 {
		t.Fatalf("restore final: err=%v restores=%d", err, restores)
	}
}

func TestFlowGuardErrors(t *testing.T) {
	boom := errors.New("boom")
	if g, err := newFlowGuard(func() error { return boom }, func() error { return nil }); g != nil || !errors.Is(err, boom) {
		t.Fatalf("disable falhando: g=%v err=%v", g, err)
	}
	g, err := newFlowGuard(func() error { return nil }, func() error { return boom })
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Restore(); !errors.Is(err, boom) || !g.active {
		t.Fatalf("restore falhando mantem ativo: err=%v active=%v", err, g.active)
	}
	var nilGuard *flowGuard
	if err := nilGuard.Disable(); err != nil {
		t.Fatal(err)
	}
	if err := nilGuard.Restore(); err != nil {
		t.Fatal(err)
	}
}

// Ctrl+S é o salvar padrão e F2 continua alternativa.
func TestCtrlSSavesAndF2Fallback(t *testing.T) {
	if id, ok := fallbackKeyCommand(tcell.NewEventKey(tcell.KeyF2, 0, tcell.ModNone)); !ok || id != "file.save" {
		t.Fatalf("F2 = %q, %v", id, ok)
	}
	// O caminho do Ctrl+S no loop é KeyCtrlS -> file.save (app.go);
	// aqui garantimos que o evento é reconhecido como ctrl+s.
	spec := eventKeySpec(tcell.NewEventKey(tcell.KeyCtrlS, 0, tcell.ModCtrl))
	if spec != "ctrl+s" {
		t.Fatalf("Ctrl+S spec = %q", spec)
	}
}
