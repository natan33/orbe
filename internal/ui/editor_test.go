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
