package ui

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Node struct {
	Path     string
	Name     string
	Dir      bool
	Depth    int
	Expanded bool
}

type Explorer struct {
	Root   string
	Nodes  []Node
	Sel    int
	Scroll int // primeiro nó visível
	Open   bool
}

func NewExplorer(root string) *Explorer {
	e := &Explorer{Root: root, Open: true}
	e.Refresh()
	return e
}
func (e *Explorer) Refresh() {
	expanded := map[string]bool{}
	for _, n := range e.Nodes {
		if n.Expanded {
			expanded[n.Path] = true
		}
	}
	e.Nodes = nil
	e.walk(e.Root, 0, expanded)
	if e.Sel >= len(e.Nodes) {
		e.Sel = max(0, len(e.Nodes)-1)
	}
	if e.Scroll > e.Sel {
		e.Scroll = e.Sel
	}
	if e.Scroll < 0 {
		e.Scroll = 0
	}
}

// EnsureVisible rola a árvore para a seleção caber na altura dada
// (linhas de nós, sem o título).
func (e *Explorer) EnsureVisible(height int) {
	if height < 1 {
		height = 1
	}
	if e.Sel < e.Scroll {
		e.Scroll = e.Sel
	}
	if e.Sel >= e.Scroll+height {
		e.Scroll = e.Sel - height + 1
	}
	if e.Scroll < 0 {
		e.Scroll = 0
	}
}
func (e *Explorer) walk(dir string, depth int, expanded map[string]bool) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	sort.Slice(ents, func(i, j int) bool {
		if ents[i].IsDir() != ents[j].IsDir() {
			return ents[i].IsDir()
		}
		return strings.ToLower(ents[i].Name()) < strings.ToLower(ents[j].Name())
	})
	for _, en := range ents {
		if en.Name() == ".git" || en.Name() == "node_modules" {
			// mostra, mas não expande por padrão
		}
		p := filepath.Join(dir, en.Name())
		n := Node{Path: p, Name: en.Name(), Dir: en.IsDir(), Depth: depth, Expanded: expanded[p]}
		e.Nodes = append(e.Nodes, n)
		if en.IsDir() && n.Expanded && depth < 12 {
			e.walk(p, depth+1, expanded)
		}
	}
}

// Toggle expande/recolhe diretório selecionado; arquivo retorna caminho.
func (e *Explorer) Toggle() string {
	if len(e.Nodes) == 0 {
		return ""
	}
	n := &e.Nodes[e.Sel]
	if !n.Dir {
		return n.Path
	}
	n.Expanded = !n.Expanded
	sel := e.Sel
	e.Refresh()
	e.Sel = sel
	return ""
}
func (e *Explorer) Move(d int) {
	e.Sel += d
	if e.Sel < 0 {
		e.Sel = 0
	}
	if e.Sel >= len(e.Nodes) {
		e.Sel = max(0, len(e.Nodes)-1)
	}
	if e.Scroll > e.Sel {
		e.Scroll = e.Sel
	}
	if e.Scroll < 0 {
		e.Scroll = 0
	}
}
