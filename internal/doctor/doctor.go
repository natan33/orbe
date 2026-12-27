// Package doctor: diagnóstico do ambiente de desenvolvimento
// (`orbe doctor`). Somente leitura e SEM executar programa algum:
// localiza Python/Node/Go/Git no PATH olhando o disco, avisa PATH
// problemático e ferramenta resolvida dentro do próprio projeto
// (shim/venv local pode mascarar a instalação do sistema).
// Versão não é consultada justamente para não executar nada.
package doctor

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"

	"orbe/internal/safety"
)

// Tool é uma ferramenta procurada no PATH.
type Tool struct {
	Name   string
	Found  string   // primeira ocorrência (a que o sistema usaria)
	All    []string // todas as ocorrências, em ordem do PATH
	Inside bool     // Found está dentro da pasta do projeto
}

// Report é o diagnóstico completo.
type Report struct {
	Root     string
	Tools    []Tool
	Warnings []string
}

var toolNames = []string{"python", "python3", "node", "go", "git"}

// Check diagnostica usando o ambiente atual.
func Check(root string) Report {
	return check(root, os.Getenv("PATH"), os.Getenv("PATHEXT"), runtime.GOOS)
}

func check(root, pathEnv, pathExt, goos string) Report {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		absRoot = filepath.Clean(root)
	}
	rep := Report{Root: absRoot}
	dirs := splitPath(pathEnv, goos)
	rep.Warnings = append(rep.Warnings, pathWarnings(dirs, goos)...)
	exts := extensions(pathExt, goos)
	for _, name := range toolNames {
		tool := Tool{Name: name}
		for _, dir := range dirs {
			dir = strings.Trim(strings.TrimSpace(dir), `"`)
			if dir == "" || !isAbsFor(dir, goos) {
				continue // entrada vazia/relativa: não resolver (risco)
			}
			for _, ext := range exts {
				p := filepath.Join(dir, name+ext)
				if isExecutable(p, goos) {
					dup := false
					for _, seen := range tool.All {
						if normalizeDirKey(seen, goos) == normalizeDirKey(p, goos) {
							dup = true
						}
					}
					if !dup {
						tool.All = append(tool.All, p)
					}
					break
				}
			}
		}
		if len(tool.All) > 0 {
			tool.Found = tool.All[0]
			tool.Inside = within(absRoot, tool.Found, goos)
		}
		rep.Tools = append(rep.Tools, tool)
	}
	return rep
}

func splitPath(pathEnv, goos string) []string {
	if pathEnv == "" {
		return nil
	}
	sep := ":"
	if goos == "windows" {
		sep = ";"
	}
	return strings.Split(pathEnv, sep)
}

func extensions(pathExt, goos string) []string {
	if goos != "windows" {
		return []string{""}
	}
	if pathExt == "" {
		pathExt = ".EXE;.CMD;.BAT;.COM"
	}
	var out []string
	for _, e := range strings.Split(pathExt, ";") {
		e = strings.TrimSpace(e)
		if e != "" {
			if !strings.HasPrefix(e, ".") {
				e = "." + e
			}
			out = append(out, strings.ToLower(e))
		}
	}
	return out
}

func isExecutable(p, goos string) bool {
	info, err := os.Stat(p)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	if goos == "windows" {
		return true // extensão executável já filtrada
	}
	return info.Mode().Perm()&0o111 != 0
}

// normalizeSlash troca separadores do Windows por "/" e colapsa
// separadores orfaos/repetidos (ex.: assets\\img, assets//img),
// preservando o prefixo UNC (//servidor/pasta).
func normalizeSlash(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	unc := strings.HasPrefix(p, "//")
	cleaned := path.Clean(p)
	if unc && !strings.HasPrefix(cleaned, "//") {
		cleaned = "/" + cleaned
	}
	return cleaned
}

// normalizeDirKey e a chave de comparacao de uma entrada do PATH:
// separadores normalizados, sem barra final, caixa ignorada no Windows.
// Assim C:/tools/assets\\img e c:\\tools\\assets/img sao a mesma pasta.
func normalizeDirKey(dir, goos string) string {
	key := normalizeSlash(strings.Trim(strings.TrimSpace(dir), `"`))
	if goos == "windows" {
		key = strings.ToLower(key)
	}
	return key
}

func isAbsFor(p, goos string) bool {
	if filepath.IsAbs(p) {
		return true // absoluto no host (testes simulam o outro sistema)
	}
	if goos == "windows" {
		q := normalizeSlash(p)
		return strings.HasPrefix(q, "//") ||
			(len(q) >= 3 && q[1] == ':' && q[2] == '/' &&
				((q[0] >= 'a' && q[0] <= 'z') || (q[0] >= 'A' && q[0] <= 'Z')))
	}
	return strings.HasPrefix(p, "/")
}

func within(root, p, goos string) bool {
	r := normalizeDirKey(root, goos)
	q := normalizeDirKey(p, goos)
	return q == r || strings.HasPrefix(q, strings.TrimSuffix(r, "/")+"/")
}

func pathWarnings(dirs []string, goos string) []string {
	if len(dirs) == 0 {
		return []string{"PATH vazio: nenhuma ferramenta sera encontrada"}
	}
	var warns []string
	seen := map[string]bool{}
	for _, dir := range dirs {
		switch {
		case dir == "":
			warns = append(warns, "PATH tem entrada vazia (equivale a pasta atual em alguns sistemas)")
		case !isAbsFor(dir, goos):
			warns = append(warns, "PATH tem entrada relativa (ignorada): "+normalizeSlash(dir))
		default:
			key := normalizeDirKey(dir, goos)
			if seen[key] {
				warns = append(warns, "PATH tem entrada duplicada: "+dir)
			}
			seen[key] = true
			if info, err := os.Stat(dir); err != nil || !info.IsDir() {
				warns = append(warns, "PATH aponta para pasta inexistente: "+dir)
			}
		}
	}
	return warns
}

// Format devolve o diagnóstico legível. Caminhos passam por
// safety.Visible (texto externo nunca vai cru ao terminal).
func (r Report) Format() string {
	var b strings.Builder
	fmt.Fprintf(&b, "orbe doctor - projeto: %s\n", safety.Visible(r.Root))
	b.WriteString("(somente leitura: nada foi executado; versao nao consultada)\n\n")
	for _, t := range r.Tools {
		if t.Found == "" {
			fmt.Fprintf(&b, "[x] %-8s nao encontrado no PATH\n", t.Name)
			continue
		}
		fmt.Fprintf(&b, "[ok] %-8s %s\n", t.Name, safety.Visible(t.Found))
		if t.Inside {
			b.WriteString("  [!] dentro do projeto: pode ser shim/venv local, nao a instalacao do sistema\n")
		}
		if len(t.All) > 1 {
			fmt.Fprintf(&b, "  (%d instalacoes no PATH; vale a primeira)\n", len(t.All))
			for _, extra := range t.All[1:] {
				fmt.Fprintf(&b, "    tambem: %s\n", safety.Visible(extra))
			}
		}
	}
	if len(r.Warnings) > 0 {
		b.WriteString("\nAvisos de PATH:\n")
		for _, w := range r.Warnings {
			fmt.Fprintf(&b, "  [!] %s\n", safety.Visible(w))
		}
	}
	return b.String()
}
