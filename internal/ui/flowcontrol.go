package ui

// flowGuard desliga o controle de fluxo do terminal enquanto o Orbe
// está aberto, para Ctrl+S (XOFF) e Ctrl+Q (XON) chegarem ao editor
// como atalhos em vez de pausarem/retomarem a saída. O modo capturado
// na abertura é restaurado ao sair e ao suspender para o shell.
//
// A implementação de cada plataforma fica em flowcontrol_*.go. Se a
// plataforma/terminal não permitir o ajuste, disableFlowControl
// devolve erro e o editor continua com F2 como alternativa.
type flowGuard struct {
	disable func() error
	restore func() error
	active  bool
}

func newFlowGuard(disable, restore func() error) (*flowGuard, error) {
	g := &flowGuard{disable: disable, restore: restore}
	if err := g.Disable(); err != nil {
		return nil, err
	}
	return g, nil
}

// Disable desliga o controle de fluxo. Idempotente.
func (g *flowGuard) Disable() error {
	if g == nil || g.active {
		return nil
	}
	if err := g.disable(); err != nil {
		return err
	}
	g.active = true
	return nil
}

// Restore volta ao modo capturado na abertura. Idempotente e pode ser
// seguido de novo Disable (suspender/resumir para o shell).
func (g *flowGuard) Restore() error {
	if g == nil || !g.active {
		return nil
	}
	if err := g.restore(); err != nil {
		return err
	}
	g.active = false
	return nil
}
