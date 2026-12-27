package ui

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf8"

	"orbe/internal/buffer"
	"orbe/internal/fileio"
)

type Tab struct {
	Path        string
	Buf         *buffer.Buffer
	Cursor      int // byte offset
	Anchor      int // -1 sem seleção
	Scroll      int // primeira linha visível
	HScroll     int
	Encoding    string
	EOL         string
	Lang        string
	Sensitive   bool
	Doc         *fileio.Document
	RecoveryID  string
	ExtChanged  bool   // mudou fora com edição local pendente
	FormatDirty bool   // encoding convertido, ainda não gravado
	PrevText    string // versão anterior à recarga externa (só memória)
	HasPrev     bool
	Extra       []cursorSel
	extWarned   string
}

// Dirty: edição de texto ou conversão de encoding pendente.
func (t *Tab) Dirty() bool { return t.FormatDirty || t.Buf.Dirty() }

func (t *Tab) Title() string {
	if t.Path == "" {
		return "sem título"
	}
	return filepath.Base(t.Path)
}
func (t *Tab) Lines() []string { return strings.Split(t.Buf.String(), "\n") }
func (t *Tab) LineCol() (int, int) {
	s := t.Buf.String()
	if t.Cursor > len(s) {
		t.Cursor = len(s)
	}
	before := s[:t.Cursor]
	line := strings.Count(before, "\n")
	col := utf8.RuneCountInString(before[strings.LastIndex(before, "\n")+1:])
	return line, col
}
func (t *Tab) offset(line, col int) int {
	lines := t.Lines()
	if line < 0 {
		line = 0
	}
	if line >= len(lines) {
		line = len(lines) - 1
	}
	off := 0
	for i := 0; i < line; i++ {
		off += len(lines[i]) + 1
	}
	// col em runes
	n := 0
	for i := range lines[line] {
		if n == col {
			return off + i
		}
		n++
	}
	return off + len(lines[line])
}
func (t *Tab) Move(dLine, dCol int, sel bool) {
	t.Extra = nil
	if sel && t.Anchor < 0 {
		t.Anchor = t.Cursor
	}
	if !sel {
		t.Anchor = -1
	}
	line, col := t.LineCol()
	if dLine != 0 {
		t.Cursor = t.offset(line+dLine, col)
		return
	}
	s := t.Buf.String()
	for dCol > 0 && t.Cursor < len(s) {
		_, sz := utf8.DecodeRuneInString(s[t.Cursor:])
		t.Cursor += sz
		dCol--
	}
	for dCol < 0 && t.Cursor > 0 {
		_, sz := utf8.DecodeLastRuneInString(s[:t.Cursor])
		t.Cursor -= sz
		dCol++
	}
}
func (t *Tab) WordMove(dir int, sel bool) {
	t.Extra = nil
	if sel && t.Anchor < 0 {
		t.Anchor = t.Cursor
	}
	if !sel {
		t.Anchor = -1
	}
	s := t.Buf.String()
	i := t.Cursor
	isW := func(r rune) bool {
		return r == '_' || ('a' <= r && r <= 'z') || ('A' <= r && r <= 'Z') || ('0' <= r && r <= '9') || r > 127
	}
	if dir > 0 {
		for i < len(s) {
			r, sz := utf8.DecodeRuneInString(s[i:])
			if isW(r) {
				break
			}
			i += sz
		}
		for i < len(s) {
			r, sz := utf8.DecodeRuneInString(s[i:])
			if !isW(r) {
				break
			}
			i += sz
		}
	} else {
		for i > 0 {
			r, sz := utf8.DecodeLastRuneInString(s[:i])
			if isW(r) {
				break
			}
			i -= sz
		}
		for i > 0 {
			r, sz := utf8.DecodeLastRuneInString(s[:i])
			if !isW(r) {
				break
			}
			i -= sz
		}
	}
	t.Cursor = i
}
func (t *Tab) SelRange() (int, int, bool) {
	if t.Anchor < 0 || t.Anchor == t.Cursor {
		return 0, 0, false
	}
	a, b := t.Anchor, t.Cursor
	if a > b {
		a, b = b, a
	}
	return a, b, true
}
func (t *Tab) Selected() string {
	a, b, ok := t.SelRange()
	if !ok {
		return ""
	}
	return t.Buf.String()[a:b]
}
func (t *Tab) Insert(s string) {
	if len(t.Extra) > 0 {
		t.applyRanges(func(a, b int) string { return s })
		return
	}
	if a, b, ok := t.SelRange(); ok {
		_ = t.Buf.Replace(a, b-a, s)
		t.Cursor = a + len(s)
	} else {
		_ = t.Buf.Insert(t.Cursor, s)
		t.Cursor += len(s)
	}
	t.Anchor = -1
}

// Newline é o Enter do editor: quebra a linha copiando a indentação
// (espaços/tabs) da linha de cada cursor. Colar texto não passa por
// aqui — paste insere o original, sem autoindent.
func (t *Tab) Newline() {
	s := t.Buf.String()
	indent := func(at int) string {
		start := strings.LastIndex(s[:at], "\n") + 1
		end := start
		for end < len(s) && (s[end] == ' ' || s[end] == '\t') {
			end++
		}
		return s[start:end]
	}
	if len(t.Extra) > 0 {
		t.applyRanges(func(a, b int) string { return "\n" + indent(a) })
		return
	}
	at := t.Cursor
	if a, _, ok := t.SelRange(); ok {
		at = a
	}
	t.Insert("\n" + indent(at))
}
func (t *Tab) Backspace() {
	if len(t.Extra) > 0 {
		text := t.Buf.String()
		expand := func(anchor, cursor int) (int, int) {
			if anchor >= 0 && anchor != cursor {
				return anchor, cursor
			}
			if cursor > 0 {
				_, sz := utf8.DecodeLastRuneInString(text[:cursor])
				return cursor - sz, cursor
			}
			return cursor, cursor
		}
		t.Anchor, t.Cursor = expand(t.Anchor, t.Cursor)
		for i, e := range t.Extra {
			t.Extra[i].Anchor, t.Extra[i].Cursor = expand(e.Anchor, e.Cursor)
		}
		t.applyRanges(func(a, b int) string { return "" })
		return
	}
	if a, b, ok := t.SelRange(); ok {
		_ = t.Buf.Delete(a, b-a)
		t.Cursor = a
		t.Anchor = -1
		return
	}
	if t.Cursor > 0 {
		_, sz := utf8.DecodeLastRuneInString(t.Buf.String()[:t.Cursor])
		_ = t.Buf.Delete(t.Cursor-sz, sz)
		t.Cursor -= sz
	}
}
func (t *Tab) Delete() {
	if len(t.Extra) > 0 {
		text := t.Buf.String()
		expand := func(anchor, cursor int) (int, int) {
			if anchor >= 0 && anchor != cursor {
				return anchor, cursor
			}
			if cursor < len(text) {
				_, sz := utf8.DecodeRuneInString(text[cursor:])
				return cursor, cursor + sz
			}
			return cursor, cursor
		}
		t.Anchor, t.Cursor = expand(t.Anchor, t.Cursor)
		for i, e := range t.Extra {
			t.Extra[i].Anchor, t.Extra[i].Cursor = expand(e.Anchor, e.Cursor)
		}
		t.applyRanges(func(a, b int) string { return "" })
		return
	}
	if a, b, ok := t.SelRange(); ok {
		_ = t.Buf.Delete(a, b-a)
		t.Cursor = a
		t.Anchor = -1
		return
	}
	s := t.Buf.String()
	if t.Cursor < len(s) {
		_, sz := utf8.DecodeRuneInString(s[t.Cursor:])
		_ = t.Buf.Delete(t.Cursor, sz)
	}
}
func (t *Tab) GotoLine(n int) { t.Cursor = t.offset(n-1, 0); t.Anchor = -1 }

// DuplicateLine copia a linha atual para a linha de baixo, esteja o
// cursor onde estiver nela (antes inseria na posição do cursor e
// colava as duas linhas quando ele não estava no fim).
func (t *Tab) DuplicateLine() {
	line, col := t.LineCol()
	lines := t.Lines()
	t.Anchor = -1
	t.Extra = nil
	t.Cursor = t.offset(line, 1<<30) // fim da linha
	t.Insert("\n" + lines[line])
	t.Cursor = t.offset(line+1, col)
}

// SelectWordAt seleciona a palavra na posição (duplo clique).
func (t *Tab) SelectWordAt(pos int) {
	s := t.Buf.String()
	if pos > len(s) {
		pos = len(s)
	}
	isW := func(r rune) bool {
		return r == '_' || ('a' <= r && r <= 'z') || ('A' <= r && r <= 'Z') ||
			('0' <= r && r <= '9') || r > 127
	}
	a := pos
	for a > 0 {
		r, sz := utf8.DecodeLastRuneInString(s[:a])
		if !isW(r) {
			break
		}
		a -= sz
	}
	b := pos
	for b < len(s) {
		r, sz := utf8.DecodeRuneInString(s[b:])
		if !isW(r) {
			break
		}
		b += sz
	}
	t.Extra = nil
	if a == b {
		t.Cursor, t.Anchor = pos, -1
		return
	}
	t.Anchor, t.Cursor = a, b
}

// SelectLineAt seleciona a linha inteira (triplo clique), sem o \n.
func (t *Tab) SelectLineAt(pos int) {
	s := t.Buf.String()
	if pos > len(s) {
		pos = len(s)
	}
	a := strings.LastIndex(s[:pos], "\n") + 1
	b := strings.Index(s[pos:], "\n")
	if b < 0 {
		b = len(s)
	} else {
		b += pos
	}
	t.Extra = nil
	t.Anchor, t.Cursor = a, b
}

// Comment alterna comentário na linha ou em todas as linhas da
// seleção, com a sintaxe da linguagem: HTML <!-- -->, CSS /* */,
// Python/Shell/R/YAML #, SQL --, demais //.
func (t *Tab) Comment() {
	t.Extra = nil
	lines := t.Lines()
	startLine, _ := t.LineCol()
	endLine := startLine
	if a, b, ok := t.SelRange(); ok {
		startLine = strings.Count(t.Buf.String()[:a], "\n")
		endLine = strings.Count(t.Buf.String()[:b], "\n")
		if b > a && t.Buf.String()[b-1] == '\n' {
			endLine-- // seleção termina no início da linha seguinte
		}
	}
	if endLine >= len(lines) {
		endLine = len(lines) - 1
	}
	open, close := "", ""
	switch t.Lang {
	case "HTML":
		open, close = "<!-- ", " -->"
	case "CSS":
		open, close = "/* ", " */"
	}
	prefix := "// "
	switch t.Lang {
	case "Python", "Shell", "Bash", "PowerShell", "R", "YAML":
		prefix = "# "
	case "SQL":
		prefix = "-- "
	}
	seg := lines[startLine : endLine+1]
	allCommented := true
	for _, l := range seg {
		trim := strings.TrimSpace(l)
		if trim == "" {
			continue
		}
		if open != "" {
			if !strings.HasPrefix(trim, strings.TrimSpace(open)) || !strings.HasSuffix(trim, strings.TrimSpace(close)) {
				allCommented = false
			}
		} else if !strings.HasPrefix(strings.TrimLeft(l, " \t"), prefix) {
			allCommented = false
		}
	}
	out := make([]string, len(seg))
	for i, l := range seg {
		if strings.TrimSpace(l) == "" {
			out[i] = l
			continue
		}
		indent := l[:len(l)-len(strings.TrimLeft(l, " \t"))]
		body := strings.TrimLeft(l, " \t")
		if allCommented {
			if open != "" {
				body = strings.TrimSpace(body)
				body = strings.TrimSuffix(strings.TrimPrefix(body, strings.TrimSpace(open)), strings.TrimSpace(close))
				out[i] = indent + strings.TrimSpace(body)
			} else {
				out[i] = indent + strings.TrimPrefix(body, prefix)
			}
		} else if open != "" {
			out[i] = indent + open + body + close
		} else {
			out[i] = indent + prefix + body
		}
	}
	start := t.offset(startLine, 0)
	end := t.offset(endLine, 1<<30)
	_ = t.Buf.Replace(start, end-start, strings.Join(out, "\n"))
	t.Anchor = start
	t.Cursor = t.offset(endLine, 1<<30)
	if startLine == endLine {
		t.Anchor = -1
	}
}

// Find próximo a partir do cursor (wrap). Retorna false se não achar.
func (t *Tab) Find(q string) bool {
	if q == "" {
		return false
	}
	s := t.Buf.String()
	i := strings.Index(s[min(t.Cursor+1, len(s)):], q)
	if i >= 0 {
		t.Cursor = t.Cursor + 1 + i
		t.Anchor = t.Cursor + len(q)
		// seleção: anchor fim, cursor início p/ próxima busca avançar
		t.Cursor, t.Anchor = t.Anchor, t.Cursor
		return true
	}
	i = strings.Index(s, q)
	if i < 0 {
		return false
	}
	t.Anchor = i
	t.Cursor = i + len(q)
	return true
}
func (t *Tab) ReplaceAll(q, r string) int {
	if q == "" {
		return 0
	}
	s := t.Buf.String()
	n := strings.Count(s, q)
	if n == 0 {
		return 0
	}
	_ = t.Buf.Replace(0, len(s), strings.ReplaceAll(s, q, r))
	t.Cursor = min(t.Cursor, t.Buf.Len())
	t.Anchor = -1
	return n
}

type Editor struct {
	Tabs   []*Tab
	Active int
	Closed []string
	Msg    string
}

func (e *Editor) Cur() *Tab {
	if len(e.Tabs) == 0 {
		return nil
	}
	return e.Tabs[e.Active]
}

// SameFileIdentity: mesmo arquivo por caminho resolvido (case-insensitive
// no Windows) ou identidade no disco (symlink/hardlink, os.SameFile).
func SameFileIdentity(a, b *Tab) bool {
	if a == nil || b == nil || a.Path == "" || b.Path == "" {
		return false
	}
	pa, pb := a.Path, b.Path
	if a.Doc != nil && a.Doc.ResolvedPath != "" {
		pa = a.Doc.ResolvedPath
	}
	if b.Doc != nil && b.Doc.ResolvedPath != "" {
		pb = b.Doc.ResolvedPath
	}
	ca, err1 := filepath.Abs(filepath.Clean(pa))
	cb, err2 := filepath.Abs(filepath.Clean(pb))
	if err1 == nil && err2 == nil {
		if runtime.GOOS == "windows" {
			ca, cb = strings.ToLower(ca), strings.ToLower(cb)
		}
		if ca == cb {
			return true
		}
	}
	ia, err1 := os.Stat(pa)
	ib, err2 := os.Stat(pb)
	return err1 == nil && err2 == nil && os.SameFile(ia, ib)
}
func (e *Editor) Find(t *Tab) int {
	for i, x := range e.Tabs {
		if SameFileIdentity(x, t) {
			return i
		}
	}
	return -1
}
func (e *Editor) Add(t *Tab) int {
	if i := e.Find(t); i >= 0 {
		e.Active = i
		return i
	}
	if t.Anchor == 0 && t.Cursor == 0 {
		t.Anchor = -1
	}
	e.Tabs = append(e.Tabs, t)
	e.Active = len(e.Tabs) - 1
	return e.Active
}
func (e *Editor) Close(i int) {
	if i < 0 || i >= len(e.Tabs) {
		return
	}
	if p := e.Tabs[i].Path; p != "" {
		e.Closed = append(e.Closed, p)
	}
	e.Tabs = append(e.Tabs[:i], e.Tabs[i+1:]...)
	if e.Active >= len(e.Tabs) {
		e.Active = len(e.Tabs) - 1
	}
	if e.Active < 0 {
		e.Active = 0
	}
}
func (e *Editor) Next(d int) {
	if len(e.Tabs) == 0 {
		return
	}
	e.Active = (e.Active + d + len(e.Tabs)) % len(e.Tabs)
}
