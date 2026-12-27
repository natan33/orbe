package ui

import (
	"sort"
	"strings"
	"unicode/utf8"
)

// Multicursor básico (Ctrl+D): seleções extras além da principal.
// Digitar/apagar aplica em todas; mover/Esc volta a um cursor só.
type cursorSel struct{ Anchor, Cursor int }

func (t *Tab) ranges() [][2]int {
	var out [][2]int
	add := func(anchor, cursor int) {
		a, b := anchor, cursor
		if a < 0 {
			a = b
		}
		if a > b {
			a, b = b, a
		}
		out = append(out, [2]int{a, b})
	}
	add(t.Anchor, t.Cursor)
	for _, e := range t.Extra {
		add(e.Anchor, e.Cursor)
	}
	sort.Slice(out, func(i, j int) bool { return out[i][0] < out[j][0] })
	// remove duplicados/sobrepostos
	var dedup [][2]int
	for _, r := range out {
		if len(dedup) > 0 && r[0] < dedup[len(dedup)-1][1] {
			continue
		}
		if len(dedup) > 0 && r == dedup[len(dedup)-1] {
			continue
		}
		dedup = append(dedup, r)
	}
	return dedup
}

func (t *Tab) applyRanges(repl func(a, b int) string) {
	ranges := t.ranges()
	// aplica de trás para frente; guarda novas posições
	type pos struct{ at int }
	news := make([]int, len(ranges))
	// uma ação em N cursores = um passo de undo/redo
	t.Buf.Group(func() {
		for i := len(ranges) - 1; i >= 0; i-- {
			a, b := ranges[i][0], ranges[i][1]
			s := repl(a, b)
			_ = t.Buf.Replace(a, b-a, s)
			news[i] = a + len(s)
		}
	})
	// posições antes de uma edição não mudam; as seguintes já foram
	// calculadas no texto antigo, mas edições anteriores deslocam:
	delta := 0
	for i, r := range ranges {
		news[i] += delta
		delta += len(repl(r[0], r[1])) - (r[1] - r[0])
	}
	t.Cursor, t.Anchor = news[0], -1
	t.Extra = nil
	for _, n := range news[1:] {
		t.Extra = append(t.Extra, cursorSel{Anchor: -1, Cursor: n})
	}
}

// AddNextOccurrence (Ctrl+D): sem seleção, seleciona a palavra no cursor;
// com seleção, adiciona a próxima ocorrência igual (com volta ao início).
func (t *Tab) AddNextOccurrence() bool {
	s := t.Buf.String()
	a, b, ok := t.SelRange()
	if !ok {
		// palavra ao redor do cursor
		isW := func(r rune) bool {
			return r == '_' || ('a' <= r && r <= 'z') || ('A' <= r && r <= 'Z') ||
				('0' <= r && r <= '9') || r > 127
		}
		start, end := t.Cursor, t.Cursor
		for start > 0 {
			r, sz := utf8.DecodeLastRuneInString(s[:start])
			if !isW(r) {
				break
			}
			start -= sz
		}
		for end < len(s) {
			r, sz := utf8.DecodeRuneInString(s[end:])
			if !isW(r) {
				break
			}
			end += sz
		}
		if start == end {
			return false
		}
		t.Anchor, t.Cursor = start, end
		return true
	}
	word := s[a:b]
	// próxima ocorrência em ordem cíclica a partir do fim da seleção
	// principal, pulando as já selecionadas: começar na última ou na
	// do meio ainda alcança todas (volta ao início do arquivo).
	ranges := t.ranges()
	overlaps := func(at int) bool {
		for _, r := range ranges {
			if at < r[1] && r[0] < at+len(word) {
				return true
			}
		}
		return false
	}
	var candidates []int
	for i := 0; i+len(word) <= len(s); {
		idx := strings.Index(s[i:], word)
		if idx < 0 {
			break
		}
		candidates = append(candidates, i+idx)
		i += idx + 1
	}
	sort.Slice(candidates, func(i, j int) bool {
		di := (candidates[i] - b + len(s)) % len(s)
		dj := (candidates[j] - b + len(s)) % len(s)
		return di < dj
	})
	for _, at := range candidates {
		if overlaps(at) {
			continue
		}
		t.Extra = append(t.Extra, cursorSel{Anchor: at, Cursor: at + len(word)})
		return true
	}
	return false
}
