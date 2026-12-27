package ui

import (
	"strings"
	"testing"

	"orbe/internal/buffer"
)

func tabAt(path string) *Tab {
	b, _ := buffer.New("x")
	return &Tab{Path: path, Buf: b, Anchor: -1}
}

func TestTabLabelsSameNameShowsFolder(t *testing.T) {
	labels := tabLabels([]*Tab{tabAt("/proj/api/main.go"), tabAt("/proj/web/main.go"), tabAt("/proj/readme.md")})
	if !strings.Contains(labels[0], "api/main.go") || !strings.Contains(labels[1], "web/main.go") {
		t.Fatalf("labels=%q", labels)
	}
	if strings.Contains(labels[2], "/readme") {
		t.Fatalf("sem colisão não mostra pasta: %q", labels[2])
	}
}

func TestTabLabelsSameParentShowsGrandparent(t *testing.T) {
	labels := tabLabels([]*Tab{tabAt("/a/api/main.go"), tabAt("/b/api/main.go")})
	if !strings.Contains(labels[0], "a/api/main.go") || !strings.Contains(labels[1], "b/api/main.go") {
		t.Fatalf("labels=%q", labels)
	}
}

func TestVisibleTabsScrollsToActive(t *testing.T) {
	labels := []string{" aaaa ", " bbbb ", " cccc ", " dddd "}
	start, end, _ := visibleTabs(labels, 3, 0, 16)
	if start > 3 || end <= 3 {
		t.Fatalf("ativa fora da janela: %d..%d", start, end)
	}
	start, end, _ = visibleTabs(labels, 0, 2, 16)
	if start != 0 || end < 1 {
		t.Fatalf("volta ao início: %d..%d", start, end)
	}
}

func TestExplorerScrollFollowsSelection(t *testing.T) {
	e := &Explorer{Sel: 20}
	e.EnsureVisible(10)
	if e.Scroll != 11 {
		t.Fatalf("scroll=%d", e.Scroll)
	}
	e.Sel = 3
	e.EnsureVisible(10)
	if e.Scroll != 3 {
		t.Fatalf("scroll=%d", e.Scroll)
	}
}

func TestReplaceTwoFieldsCountAndConfirm(t *testing.T) {
	b, _ := buffer.New("nome e nome")
	ed := &Editor{Tabs: []*Tab{{Buf: b, Anchor: -1}}}
	a := &App{ed: ed, mode: modeReplace, input: "nome"}
	if a.replaceCount() != 2 {
		t.Fatalf("count=%d", a.replaceCount())
	}
	a.confirmOverlay() // Enter no buscar: só troca de campo
	if a.mode != modeReplace || a.repField != 1 || b.String() != "nome e nome" {
		t.Fatalf("mode=%v field=%d text=%q", a.mode, a.repField, b.String())
	}
	a.input = "usuario"
	a.confirmOverlay()
	if b.String() != "usuario e usuario" {
		t.Fatalf("text=%q", b.String())
	}
}

func TestApplyIndexIgnoresStale(t *testing.T) {
	a := &App{indexGen: 2, indexing: true}
	a.applyIndex(indexResult{gen: 1, files: []string{"velho.go"}})
	if len(a.indexList) != 0 || !a.indexing {
		t.Fatal("resultado velho aceito")
	}
	a.applyIndex(indexResult{gen: 2, files: []string{"novo.go"}})
	if len(a.indexList) != 1 || a.indexing {
		t.Fatal("resultado atual recusado")
	}
}
