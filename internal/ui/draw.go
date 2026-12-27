package ui

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/gdamore/tcell/v2"
	"orbe/internal/safety"
	"orbe/internal/syntax"
)

func tabLabel(t *Tab) string {
	dot := ""
	if t.Dirty() {
		dot = "●"
	}
	return fmt.Sprintf(" %s %s%s × ", Icon(t.Title(), false), safety.Visible(t.Title()), dot)
}
func (a *App) draw() {
	scr := a.screen
	w, h := scr.Size()
	base := tcell.StyleDefault.Foreground(colFg).Background(colBg)
	scr.Clear()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			scr.SetContent(x, y, ' ', nil, base)
		}
	}
	exW := 0
	if a.explorer.Open {
		exW = min(30, w/3)
		a.drawExplorer(exW, h)
	}
	a.drawTabs(exW, w)
	a.drawEditor(exW, w, h)
	a.drawStatus(exW, w, h)
	if a.mode != modeEdit {
		a.drawOverlay(w, h)
	}
	scr.Show()
}
func put(scr tcell.Screen, x, y int, s string, st tcell.Style, maxX int) int {
	for _, r := range s {
		if x >= maxX {
			break
		}
		scr.SetContent(x, y, r, nil, st)
		x++
	}
	return x
}
func (a *App) drawExplorer(exW, h int) {
	scr := a.screen
	st := tcell.StyleDefault.Foreground(colFg).Background(colBg)
	sel := tcell.StyleDefault.Foreground(colBg).Background(colPurple)
	put(scr, 0, 0, " EXPLORER", tcell.StyleDefault.Foreground(colPink).Background(colBg).Bold(true), exW)
	for i, n := range a.explorer.Nodes {
		y := i + 1
		if y >= h-1 {
			break
		}
		style := st
		if i == a.explorer.Sel {
			style = sel
			for x := 0; x < exW; x++ {
				scr.SetContent(x, y, ' ', nil, style)
			}
		}
		arrow := "  "
		if n.Dir {
			if n.Expanded {
				arrow = "▾ "
			} else {
				arrow = "▸ "
			}
		}
		label := strings.Repeat("  ", n.Depth) + arrow + Icon(n.Name, n.Dir) + " " + safety.Visible(n.Name)
		put(scr, 0, y, label, style, exW)
	}
	for y := 0; y < h; y++ {
		scr.SetContent(exW-1, y, '│', nil, tcell.StyleDefault.Foreground(colMuted).Background(colBg))
	}
}
func (a *App) drawTabs(exW, w int) {
	x := exW
	for i, t := range a.ed.Tabs {
		st := tcell.StyleDefault.Foreground(colMuted).Background(colBg)
		if i == a.ed.Active {
			st = tcell.StyleDefault.Foreground(colFg).Background(colCur).Bold(true)
		}
		x = put(a.screen, x, 0, tabLabel(t), st, w) + 1
		if x >= w {
			break
		}
	}
}
func (a *App) drawEditor(exW, w, h int) {
	t := a.ed.Cur()
	lines := t.Lines()
	curLine, curCol := t.LineCol()
	viewH := h - 2
	if curLine < t.Scroll+3 {
		t.Scroll = max(0, curLine-3)
	}
	if curLine >= t.Scroll+viewH-3 {
		t.Scroll = curLine - viewH + 4
	}
	spans := a.hl.Highlight(t.Buf.String(), syntax.Language(t.Lang))
	// mapa offset->cor por linha via spans globais
	lineStart := make([]int, len(lines))
	off := 0
	for i, l := range lines {
		lineStart[i] = off
		off += len(l) + 1
	}
	selRanges := t.ranges()
	spanIdx := 0
	gutter := 6
	if isWelcomeTab(t) && a.mode == modeEdit {
		st := tcell.StyleDefault.Foreground(colMuted).Background(colBg)
		title := tcell.StyleDefault.Foreground(colPink).Background(colBg).Bold(true)
		for i, line := range welcomeLines() {
			if i+2 >= h-1 {
				break
			}
			style := st
			if i == 0 {
				style = title
			}
			put(a.screen, exW+gutter+2, i+2, safety.Visible(line), style, w)
		}
		a.screen.ShowCursor(min(exW+gutter, w-1), 1)
		return
	}
	for row := 0; row < viewH; row++ {
		li := t.Scroll + row
		if li >= len(lines) {
			break
		}
		y := row + 1
		bg := colBg
		if li == curLine {
			bg = colCur
			for x := exW; x < w; x++ {
				a.screen.SetContent(x, y, ' ', nil, tcell.StyleDefault.Background(bg))
			}
		}
		num := fmt.Sprintf("%5d ", li+1)
		put(a.screen, exW, y, num, tcell.StyleDefault.Foreground(colMuted).Background(bg), w)
		// desenha runes com cor do span
		x := exW + gutter
		byteOff := lineStart[li]
		for _, r := range lines[li] {
			if x >= w {
				break
			}
			st := tcell.StyleDefault.Foreground(colFg).Background(bg)
			for spanIdx < len(spans) && byteOff >= spans[spanIdx].End {
				spanIdx++
			}
			if spanIdx < len(spans) {
				sp := spans[spanIdx]
				if byteOff >= sp.Start && byteOff < sp.End && sp.Color != "" {
					st = st.Foreground(tcell.GetColor(sp.Color))
					if sp.Bold {
						st = st.Bold(true)
					}
					if sp.Italic {
						st = st.Italic(true)
					}
				}
			}
			for _, sr := range selRanges {
				if byteOff >= sr[0] && byteOff < sr[1] {
					st = st.Background(colPurple).Foreground(colBg)
				}
			}
			vis := safety.Visible(string(r))
			if r == '\t' {
				vis = "    "
			}
			for _, vr := range vis {
				if x < w {
					a.screen.SetContent(x, y, vr, nil, st)
					x++
				}
			}
			byteOff += len(string(r))
		}
		if li == curLine && a.mode == modeEdit && !a.focusEx {
			a.screen.ShowCursor(min(exW+gutter+curCol, w-1), y)
		}
	}
}
func (a *App) drawStatus(exW, w, h int) {
	t := a.ed.Cur()
	line, col := t.LineCol()
	left := a.statusWarnings(t)
	right := fmt.Sprintf("Ln %d, Col %d  %s  %s  %s ", line+1, col+1, t.Lang, t.Encoding, t.EOL)
	if syntax.Disabled(t.Buf.Len()) {
		right = "sem highlight (>2 MB)  " + right
	}
	st := tcell.StyleDefault.Foreground(colBg).Background(colPink)
	for x := 0; x < w; x++ {
		a.screen.SetContent(x, h-1, ' ', nil, st)
	}
	put(a.screen, 0, h-1, " "+left, st, w)
	put(a.screen, max(0, w-len([]rune(right))), h-1, right, st, w)
}
func (a *App) drawOverlay(w, h int) {
	titles := map[mode]string{
		modePalette: "Paleta de comandos", modeFiles: "Abrir arquivo ( > comandos)",
		modeFind: "Buscar", modeReplace: "Substituir: buscar=>novo", modeGoto: "Ir para linha",
		modeSaveAs:      "Salvar como (caminho)",
		modeSearchFiles: "Buscar nos arquivos (Enter busca)", modeSearchResults: "Resultados (Enter abre)",
		modeConfirmClose: "Aba não salva: [S]alvar [D]escartar [Esc] cancelar",
		modeConfirmQuit:  "Sair sem salvar? [S]alvar tudo [D]escartar [Esc] cancelar",
		modeRecovery:     "Recuperação: [C]omparar [R]estaurar [D]escartar [Esc] depois",
		modeConfirmOpen:  "Abrir fora da pasta/UNC? [S]im [Esc] não",
		modeConfirmSave:  "Confirmar: mudou=[S]obrescrever [R]ecarregar · leitura/hardlink=[S]im · assumido=[C]onfirmar · sem representação=[U]TF-8 · reabrir=[D]escartar edições · Esc cancela",
		modeDiff:         "Diff versão anterior × atual (↑↓ rola · Esc fecha)",
		modeHelp:         "Ajuda: atalhos (↑↓ rola · Esc fecha)",
	}
	bw := min(70, w-4)
	bx := (w - bw) / 2
	by := 2
	st := tcell.StyleDefault.Foreground(colFg).Background(colCur)
	border := tcell.StyleDefault.Foreground(colPurple).Background(colCur)
	rows := 3
	if a.mode == modePalette || a.mode == modeFiles || a.mode == modeRecovery || a.mode == modeSearchResults || a.mode == modeDiff || a.mode == modeHelp {
		rows = 3 + min(12, len(a.labels))
	}
	for y := by; y < by+rows && y < h-1; y++ {
		for x := bx; x < bx+bw; x++ {
			a.screen.SetContent(x, y, ' ', nil, st)
		}
	}
	put(a.screen, bx+1, by, safety.Visible(titles[a.mode]), border.Bold(true), bx+bw-1)
	if a.mode != modeHelp {
		put(a.screen, bx+1, by+1, "> "+safety.Visible(a.input), st.Foreground(colYellow), bx+bw-1)
		a.screen.ShowCursor(min(bx+3+len([]rune(a.input)), bx+bw-2), by+1)
	}
	start := 0
	if (a.mode == modeDiff || a.mode == modeHelp) && a.sel >= 12 {
		start = a.sel - 11
	}
	for i, lbl := range a.labels[start:] {
		if i >= 12 {
			break
		}
		y := by + 2 + i
		style := st
		if start+i == a.sel {
			style = tcell.StyleDefault.Foreground(colBg).Background(colPurple)
			for x := bx; x < bx+bw; x++ {
				a.screen.SetContent(x, y, ' ', nil, style)
			}
		}
		put(a.screen, bx+1, y, safety.Visible(lbl), style, bx+bw-1)
	}
}

// symlinkTarget devolve o destino real quando a aba foi aberta por
// link (symlink/junction, inclusive pasta-pai ligada); "" se não.
func symlinkTarget(t *Tab) string {
	if t == nil || t.Doc == nil || t.Doc.ResolvedPath == "" || t.Path == "" {
		return ""
	}
	opened, resolved := filepath.Clean(t.Path), filepath.Clean(t.Doc.ResolvedPath)
	same := opened == resolved
	if runtime.GOOS == "windows" {
		same = strings.EqualFold(opened, resolved)
	}
	if !t.Doc.IsSymlink && same {
		return ""
	}
	if same {
		return ""
	}
	return resolved
}

// statusWarnings monta os avisos do rodapé (elevado, sensível, destino
// do link, mudança externa, encoding) antes da mensagem.
func (a *App) statusWarnings(t *Tab) string {
	left := safety.Visible(a.ed.Msg)
	if t.Doc != nil && t.Doc.Format.RoundTripMismatch {
		left = "⚠ encoding somente leitura (roundtrip) — F1 reabrir/converter  " + left
	} else if t.Doc != nil && t.Doc.Format.AssumedWindows1252 {
		left = "⚠ Windows-1252 assumido (confirmar ao salvar)  " + left
	}
	if t.ExtChanged {
		left = "⚠ mudou fora  " + left
	}
	if target := symlinkTarget(t); target != "" {
		left = "link → " + safety.Visible(target) + "  " + left
	}
	if t.Sensitive {
		left = "⚠ arquivo sensível  " + left
	}
	if a.elevated {
		left = "⚠ processo elevado (admin)  " + left
	}
	return left
}
