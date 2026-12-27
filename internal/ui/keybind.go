package ui

import (
	"sort"
	"strings"

	"github.com/gdamore/tcell/v2"
	"orbe/internal/command"
)

// parseKeySpec normaliza "ctrl+shift+s"/"alt+e"; vazio se inválido.
func parseKeySpec(s string) string {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(s)), "+")
	if len(parts) < 2 || len(parts) > 3 {
		return ""
	}
	key := parts[len(parts)-1]
	if len([]rune(key)) != 1 {
		return ""
	}
	mods := map[string]bool{}
	for _, m := range parts[:len(parts)-1] {
		if m != "ctrl" && m != "shift" && m != "alt" {
			return ""
		}
		mods[m] = true
	}
	if !mods["ctrl"] && !mods["alt"] {
		return ""
	}
	var out []string
	for _, m := range []string{"ctrl", "alt", "shift"} {
		if mods[m] {
			out = append(out, m)
		}
	}
	return strings.Join(append(out, key), "+")
}

// remappedKeys: spec -> comando. Inválido, desconhecido ou em conflito
// com atalho padrão de outro comando é ignorado.
func remappedKeys(bindings map[string]string) map[string]string {
	known := map[string]bool{}
	defaults := map[string]string{}
	for _, d := range append(command.Definitions(), extraCommands()...) {
		known[d.ID] = true
		if d.Shortcut != "" {
			defaults[strings.ToLower(d.Shortcut)] = d.ID
		}
	}
	ids := make([]string, 0, len(bindings))
	for id := range bindings {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := map[string]string{}
	for _, id := range ids {
		spec := parseKeySpec(bindings[id])
		if spec == "" || !known[id] {
			continue
		}
		if owner, clash := defaults[spec]; clash && owner != id {
			continue
		}
		if _, dup := out[spec]; dup {
			continue
		}
		out[spec] = id
	}
	return out
}

func eventKeySpec(e *tcell.EventKey) string {
	mods := e.Modifiers()
	var key string
	if e.Key() >= tcell.KeyCtrlA && e.Key() <= tcell.KeyCtrlZ {
		key = string(rune('a' + e.Key() - tcell.KeyCtrlA))
	} else if e.Rune() != 0 {
		key = strings.ToLower(string(e.Rune()))
	} else {
		return ""
	}
	var out []string
	if mods&tcell.ModCtrl != 0 || (e.Key() >= tcell.KeyCtrlA && e.Key() <= tcell.KeyCtrlZ) {
		out = append(out, "ctrl")
	}
	if mods&tcell.ModAlt != 0 {
		out = append(out, "alt")
	}
	if mods&tcell.ModShift != 0 {
		out = append(out, "shift")
	}
	if len(out) == 0 {
		return ""
	}
	return strings.Join(append(out, key), "+")
}

// leaderCommand: sequências Ctrl+K. S/Q aqui são alternativa quando
// algum terminal/emulador intercepta Ctrl+S/Ctrl+Q antes do Orbe
// (o Orbe desliga o XON/XOFF do terminal dele ao abrir).
func leaderCommand(r rune) (string, bool) {
	switch r {
	case 't', 'T':
		return "tab.list", true
	case 'r', 'R':
		return "tab.reopenClosed", true
	case 's', 'S':
		return "file.saveAll", true
	case 'q', 'Q':
		return "app.quit", true
	}
	return "", false
}

// fallbackKeyCommand: F2 também salva, como alternativa ao Ctrl+S
// padrão. Sair sem Ctrl+Q: Ctrl+K Q ou paleta F1.
func fallbackKeyCommand(e *tcell.EventKey) (string, bool) {
	if e.Key() == tcell.KeyF2 {
		return "file.save", true
	}
	return "", false
}
