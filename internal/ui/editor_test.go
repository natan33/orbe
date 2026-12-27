package ui

import (
	"os"
	"path/filepath"
	"testing"

	"orbe/internal/buffer"
)

func tab(s string) *Tab { b, _ := buffer.New(s); return &Tab{Buf: b, Anchor: -1} }
func TestEdit(t *testing.T) {
	x := tab("olá\nmundo")
	x.Cursor = 4
	x.Insert("!")
	if x.Buf.String() != "olá!\nmundo" {
		t.Fatal(x.Buf.String())
	}
	x.Backspace()
	x.Move(1, 0, false)
	if l, _ := x.LineCol(); l != 1 {
		t.Fatal(l)
	}
	x.WordMove(1, false)
	if x.Cursor != x.Buf.Len() {
		t.Fatal(x.Cursor)
	}
}
func TestFindComment(t *testing.T) {
	x := tab("a=1\nb=1")
	x.Lang = "Python"
	x.Comment()
	if x.Buf.String()[:2] != "# " {
		t.Fatal(x.Buf.String())
	}
	x.Comment()
	if !x.Find("1") || x.Selected() == "" && false {
		t.Fatal("find")
	}
	if n := x.ReplaceAll("1", "2"); n != 2 {
		t.Fatal(n)
	}
}
func TestDuplicateLine(t *testing.T) {
	for _, cursor := range []int{0, 3, 8} { // início, meio e fim da linha
		x := tab("print(1)\nprint(2)")
		x.Cursor = cursor
		x.DuplicateLine()
		if x.Buf.String() != "print(1)\nprint(1)\nprint(2)" {
			t.Fatalf("cursor %d: %q", cursor, x.Buf.String())
		}
	}
}
func TestTabs(t *testing.T) {
	e := &Editor{}
	a := tab("a")
	a.Path = "/x/a.py"
	e.Add(a)
	b := tab("b")
	b.Path = "/x/a.py"
	e.Add(b)
	if len(e.Tabs) != 1 {
		t.Fatal(len(e.Tabs))
	}
	e.Close(0)
	if len(e.Closed) != 1 {
		t.Fatal(e.Closed)
	}
}

func TestPasteOriginalWarn(t *testing.T) {
	text, warn := pasteText("a\x1b[31m\u202eb\r\nc")
	if text != "a\x1b[31m\u202eb\nc" || !warn {
		t.Fatalf("original alterado: %q warn=%v", text, warn)
	}
	if text, warn := pasteText("texto\tlimpo\n"); text != "texto\tlimpo\n" || warn {
		t.Fatalf("limpo: %q %v", text, warn)
	}
}
func TestDedupeSymlinkHardlink(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "a.py")
	os.WriteFile(real, []byte("x"), 0o644)
	link := filepath.Join(dir, "link.py")
	if err := os.Symlink(real, link); err != nil {
		t.Skip(err)
	}
	hard := filepath.Join(dir, "hard.py")
	if err := os.Link(real, hard); err != nil {
		t.Skip(err)
	}
	e := &Editor{}
	a := tab("x")
	a.Path = real
	e.Add(a)
	for _, p := range []string{link, hard, filepath.Join(dir, ".", "a.py")} {
		b := tab("y")
		b.Path = p
		e.Add(b)
		if len(e.Tabs) != 1 {
			t.Fatalf("%s duplicou aba", p)
		}
	}
}
func TestCompareRecovery(t *testing.T) {
	if compareRecovery("a\n", "a\n") == "" || compareRecovery("a\nb", "a\nc") == compareRecovery("a", "a") {
		t.Fatal("comparação")
	}
}

func TestMulticursorCtrlD(t *testing.T) {
	x := tab("foo bar foo baz foo")
	x.Cursor = 1
	if !x.AddNextOccurrence() || x.Selected() != "foo" {
		t.Fatal("selecionar palavra")
	}
	if !x.AddNextOccurrence() || !x.AddNextOccurrence() {
		t.Fatal("próximas ocorrências")
	}
	if x.AddNextOccurrence() {
		t.Fatal("não há quarta")
	}
	x.Insert("qux")
	if x.Buf.String() != "qux bar qux baz qux" {
		t.Fatal(x.Buf.String())
	}
	x.Backspace() // apaga 1 rune antes de cada cursor
	if x.Buf.String() != "qu bar qu baz qu" {
		t.Fatal("backspace multicursor: " + x.Buf.String())
	}
}

func TestMulticursorUndoRedoAgrupa(t *testing.T) {
	x := tab("x x x")
	x.Cursor = 0
	for i := 0; i < 3; i++ {
		if !x.AddNextOccurrence() {
			t.Fatalf("ocorrência %d", i)
		}
	}
	x.Insert("y")
	if x.Buf.String() != "y y y" {
		t.Fatal(x.Buf.String())
	}
	if !x.Buf.Undo() || x.Buf.String() != "x x x" {
		t.Fatalf("um Ctrl+Z deveria desfazer os 3 cursores: %q", x.Buf.String())
	}
	if !x.Buf.Redo() || x.Buf.String() != "y y y" {
		t.Fatalf("um redo deveria refazer os 3 cursores: %q", x.Buf.String())
	}
}

func TestCtrlDVoltaAoInicio(t *testing.T) {
	for _, cursor := range []int{17, 9, 1} { // última, do meio, primeira
		x := tab("foo bar foo baz foo")
		x.Cursor = cursor
		for i := 0; i < 3; i++ {
			if !x.AddNextOccurrence() {
				t.Fatalf("cursor %d: ocorrência %d não selecionada", cursor, i)
			}
		}
		if x.AddNextOccurrence() {
			t.Fatalf("cursor %d: quarta ocorrência não existe", cursor)
		}
		x.Insert("qux")
		if x.Buf.String() != "qux bar qux baz qux" {
			t.Fatalf("cursor %d: %q", cursor, x.Buf.String())
		}
	}
}

func TestAutoindent(t *testing.T) {
	x := tab("    print(1)")
	x.Cursor = x.Buf.Len()
	x.Newline()
	if x.Buf.String() != "    print(1)\n    " || x.Cursor != x.Buf.Len() {
		t.Fatalf("espaços: %q cursor %d", x.Buf.String(), x.Cursor)
	}
	y := tab("\t\tprint(1)\nsem")
	y.Cursor = 10 // fim da linha com tabs
	y.Newline()
	if y.Buf.String() != "\t\tprint(1)\n\t\t\nsem" {
		t.Fatalf("tabs: %q", y.Buf.String())
	}
	// multicursor: cada cursor copia a indentação da sua linha
	z := tab("  foo\n\tfoo")
	z.Cursor = 4 // fim do primeiro foo
	z.AddNextOccurrence()
	z.AddNextOccurrence()
	z.Newline()
	if z.Buf.String() != "  \n  \n\t\n\t" {
		t.Fatalf("multicursor: %q", z.Buf.String())
	}
	if !z.Buf.Undo() || z.Buf.String() != "  foo\n\tfoo" {
		t.Fatalf("undo multicursor newline: %q", z.Buf.String())
	}
	// sem indentação: só a quebra
	w := tab("abc")
	w.Cursor = 3
	w.Newline()
	if w.Buf.String() != "abc\n" {
		t.Fatalf("sem indent: %q", w.Buf.String())
	}
}

func TestSelectWordAndLine(t *testing.T) {
	x := tab("nome = usuario\nprint(nome)")
	x.SelectWordAt(8)
	if x.Selected() != "usuario" {
		t.Fatalf("palavra=%q", x.Selected())
	}
	x.SelectLineAt(8)
	if x.Selected() != "nome = usuario" {
		t.Fatalf("linha=%q", x.Selected())
	}
}

func TestCommentMultilineHTMLCSSPython(t *testing.T) {
	x := tab("<p>a</p>\n<p>b</p>")
	x.Lang = "HTML"
	x.Anchor, x.Cursor = 0, x.Buf.Len()
	x.Comment()
	if x.Buf.String() != "<!-- <p>a</p> -->\n<!-- <p>b</p> -->" {
		t.Fatal(x.Buf.String())
	}
	x.Comment()
	if x.Buf.String() != "<p>a</p>\n<p>b</p>" {
		t.Fatal(x.Buf.String())
	}
	y := tab("a { color: red; }\nb { }")
	y.Lang = "CSS"
	y.Anchor, y.Cursor = 0, y.Buf.Len()
	y.Comment()
	if y.Buf.String() != "/* a { color: red; } */\n/* b { } */" {
		t.Fatal(y.Buf.String())
	}
	z := tab("a=1\n\nb=2")
	z.Lang = "Python"
	z.Anchor, z.Cursor = 0, z.Buf.Len()
	z.Comment()
	if z.Buf.String() != "# a=1\n\n# b=2" {
		t.Fatal(z.Buf.String())
	}
	z.Comment()
	if z.Buf.String() != "a=1\n\nb=2" {
		t.Fatal(z.Buf.String())
	}
}
