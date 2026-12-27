package ui

import (
	"fmt"
	"strings"

	"orbe/internal/command"
)

// helpLines é a tela de ajuda (F1 -> "Ajuda: atalhos", primeiro item
// da paleta): atalhos essenciais primeiro, depois o catálogo inteiro
// com o atalho que funciona (incl. remapeado na config do usuário).
func (a *App) helpLines() []string {
	lines := []string{
		"Orbe — editor de terminal leve (fácil como o nano, atalhos do VS Code)",
		"",
		"Essencial:",
		"  Ctrl+S salvar · Ctrl+Q sair · Ctrl+P abrir arquivo · F1 comandos",
		"  Ctrl+B explorer · Ctrl+F buscar · Ctrl+H substituir · Ctrl+G linha",
		"  Ctrl+D multicursor · Ctrl+Z desfazer · Ctrl+` terminal",
		"",
		"Como editor do git:  GIT_EDITOR=\"orbe --wait\"  (fecha com Ctrl+Q)",
		"",
		"Todos os comandos (↑↓/PgUp/PgDn rola · Esc fecha):",
	}
	defs := append(command.Definitions(), extraCommands()...)
	for _, d := range defs {
		if d.Hidden || d.ID == "app.help" {
			continue
		}
		shortcut := d.Shortcut
		for spec, id := range a.keys {
			if id == d.ID {
				shortcut = spec
			}
		}
		if shortcut == "" {
			shortcut = "—"
		}
		lines = append(lines, fmt.Sprintf("  %-18s %s", shortcut, d.Title))
	}
	lines = append(lines,
		"  F2                 Salvar (alternativa se o terminal interceptar Ctrl+S)",
		"  Ctrl+K S / Ctrl+K Q  Salvar tudo / sair (alternativas)",
		"  Alt+1..9           Ir para a aba",
		"",
		"Manual completo: docs/MANUAL.md no repositório.",
	)
	return lines
}

func (a *App) showHelp() {
	a.items, a.labels, a.sel, a.input = nil, a.helpLines(), 0, ""
	a.mode = modeHelp
}

// welcomeLines é a primeira tela da aba vazia: ninguém precisa decorar
// atalho nem ler manual para começar (diferença para o Vim).
func welcomeLines() []string {
	return []string{
		"Orbe — editor de terminal leve",
		"",
		"  Ctrl+P   abrir arquivo        F1       comandos e ajuda",
		"  Ctrl+S   salvar               Ctrl+Q   sair",
		"  Ctrl+B   explorer             Ctrl+F   buscar",
		"  Ctrl+D   multicursor          Ctrl+`   terminal",
		"",
		"Comece a digitar, ou abra um arquivo com Ctrl+P.",
		"Como editor do git: GIT_EDITOR=\"orbe --wait\"",
	}
}

func isWelcomeTab(t *Tab) bool {
	return t != nil && t.Path == "" && !t.Dirty() && strings.TrimSpace(t.Buf.String()) == ""
}
