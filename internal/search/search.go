// Package search: listagem e busca de texto respeitando .gitignore
// simples (sem dependência). Arquivos sensíveis nunca entram na busca.
package search

import (
	"bytes"
	"os"
	"path"
	"path/filepath"
	"strings"

	"orbe/internal/safety"
)

type pattern struct {
	neg, dirOnly, anchored bool
	pat, base              string // base: dir do .gitignore, relativo à raiz (slash)
}

type ignore struct{ pats []pattern }

func parseIgnore(data []byte, base string) []pattern {
	var out []pattern
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		p := pattern{base: base}
		if strings.HasPrefix(line, "!") {
			p.neg, line = true, line[1:]
		}
		if strings.HasSuffix(line, "/") {
			p.dirOnly, line = true, strings.TrimSuffix(line, "/")
		}
		if strings.HasPrefix(line, "/") {
			p.anchored, line = true, line[1:]
		} else if strings.Contains(line, "/") {
			p.anchored = true
		}
		if line != "" {
			p.pat = line
			out = append(out, p)
		}
	}
	return out
}

// matchGlob casa com suporte a ** (qualquer profundidade), * e ? por segmento.
func matchGlob(pat, name string) bool {
	pp, nn := strings.Split(pat, "/"), strings.Split(name, "/")
	var rec func(i, j int) bool
	rec = func(i, j int) bool {
		if i == len(pp) {
			return j == len(nn)
		}
		if pp[i] == "**" {
			for k := j; k <= len(nn); k++ {
				if rec(i+1, k) {
					return true
				}
			}
			return false
		}
		if j >= len(nn) {
			return false
		}
		ok, err := path.Match(pp[i], nn[j])
		return err == nil && ok && rec(i+1, j+1)
	}
	return rec(0, 0)
}

func (ig *ignore) ignored(rel string, isDir bool) bool {
	rel = filepath.ToSlash(rel)
	ignored := false
	for _, p := range ig.pats {
		if p.dirOnly && !isDir {
			// arquivo dentro de pasta ignorada também sai
			if !strings.Contains(rel, "/") {
				continue
			}
		}
		sub := rel
		if p.base != "" {
			if !strings.HasPrefix(rel, p.base+"/") {
				continue
			}
			sub = rel[len(p.base)+1:]
		}
		hit := false
		if p.anchored {
			hit = matchGlob(p.pat, sub) || matchGlob(p.pat+"/**", sub)
		} else {
			for _, seg := range strings.Split(sub, "/") {
				if ok, _ := path.Match(p.pat, seg); ok {
					hit = true
					break
				}
			}
			hit = hit || matchGlob(p.pat, sub)
		}
		if hit {
			ignored = !p.neg
		}
	}
	return ignored
}

const maxFiles = 5000

// ListFiles devolve caminhos relativos (slash) não ignorados.
func ListFiles(root string) []string {
	var out []string
	var walk func(dir, rel string, ig *ignore)
	walk = func(dir, rel string, ig *ignore) {
		if len(out) >= maxFiles {
			return
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		// .gitignore desta pasta vale para ela e abaixo
		local := &ignore{pats: append([]pattern(nil), ig.pats...)}
		if data, err := os.ReadFile(filepath.Join(dir, ".gitignore")); err == nil {
			local.pats = append(local.pats, parseIgnore(data, rel)...)
		}
		for _, e := range entries {
			name := e.Name()
			childRel := name
			if rel != "" {
				childRel = rel + "/" + name
			}
			if e.IsDir() {
				if name == ".git" || name == "node_modules" || local.ignored(childRel, true) {
					continue
				}
				walk(filepath.Join(dir, name), childRel, local)
			} else if e.Type().IsRegular() && !local.ignored(childRel, false) {
				out = append(out, childRel)
				if len(out) >= maxFiles {
					return
				}
			}
		}
	}
	walk(root, "", &ignore{})
	return out
}

type Result struct {
	Path string // relativo à raiz
	Line int    // 1-based
	Text string
}

// Search busca texto simples (sem regex, sem diferenciar maiúsculas).
// Pula sensíveis, binários e arquivos >2 MB. Teto de resultados.
func Search(root, query string, limit int) []Result {
	if query == "" || limit <= 0 {
		return nil
	}
	q := strings.ToLower(query)
	var out []Result
	for _, rel := range ListFiles(root) {
		if safety.IsSensitive(rel) {
			continue
		}
		full := filepath.Join(root, filepath.FromSlash(rel))
		info, err := os.Stat(full)
		if err != nil || info.Size() > 2<<20 {
			continue
		}
		data, err := os.ReadFile(full)
		if err != nil || bytes.IndexByte(data, 0) >= 0 {
			continue
		}
		for i, line := range strings.Split(string(data), "\n") {
			if strings.Contains(strings.ToLower(line), q) {
				out = append(out, Result{Path: rel, Line: i + 1, Text: strings.TrimSpace(strings.TrimSuffix(line, "\r"))})
				if len(out) >= limit {
					return out
				}
			}
		}
	}
	return out
}
