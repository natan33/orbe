package syntax

import (
	"strconv"
	"strings"
	"testing"
)

func TestDetectPorExtensao(t *testing.T) {
	casos := map[string]Language{
		"a.py": Python, "a.pyw": Python, "a.pyi": Python,
		"a.html": HTML, "a.htm": HTML, "a.xhtml": HTML,
		"a.css": CSS,
		"a.js":  JavaScript, "a.mjs": JavaScript, "a.cjs": JavaScript, "a.jsx": JavaScript,
		"a.ts": TypeScript, "a.mts": TypeScript, "a.cts": TypeScript, "a.tsx": TypeScript,
		"a.r": R, "a.R": R,
		"a.rs": Rust,
		"a.go": Go,
		"a.sh": Shell, "a.bash": Shell, "a.zsh": Shell,
		"a.ps1": PowerShell, "a.psm1": PowerShell, "a.psd1": PowerShell,
		"a.md": Markdown, "a.markdown": Markdown,
		"a.sql": SQL,
		"a.php": PHP, "a.phtml": PHP,
		// Caixa e caminho não importam (Windows).
		"ARQUIVO.PY":                 Python,
		`C:\Users\nata\projeto\a.Go`: Go,
		"/home/nata/projeto/a.rs":    Rust,
		"pasta.com.ponto/a":          PlainText,
		// Fora da lista da SPEC: texto puro, mesmo o Chroma conhecendo.
		"a.rb": PlainText, "a.java": PlainText, "a.txt": PlainText,
		"a": PlainText, "a.": PlainText, "": PlainText,
		".bashrc": Shell, ".zshrc": Shell, ".profile": Shell,
	}
	for nome, quer := range casos {
		if got := Detect(nome, ""); got != quer {
			t.Errorf("Detect(%q) = %q, quer %q", nome, got, quer)
		}
	}
}

func TestDetectPorShebang(t *testing.T) {
	casos := map[string]Language{
		"#!/usr/bin/env python3\n":       Python,
		"#!/usr/bin/python3.11\n":        Python,
		"#!/usr/bin/env -S python3 -u\n": Python,
		"#!/usr/bin/env FOO=1 python\n":  Python,
		"#!/usr/bin/env node\n":          JavaScript,
		"#!/usr/bin/env ts-node\n":       TypeScript,
		"#!/usr/bin/env Rscript\n":       R,
		"#!/bin/bash\n":                  Shell,
		"#!/bin/sh\r\n":                  Shell,
		"#!/usr/bin/env pwsh\n":          PowerShell,
		"#!/usr/bin/env php8.2\n":        PHP,
		"\ufeff#!/usr/bin/env python\n":  Python, // BOM antes do shebang
		"#!/usr/bin/env ruby\n":          PlainText,
		"#!/usr/bin/env\n":               PlainText,
		"# comentário comum\n":           PlainText,
		" #!/usr/bin/env python\n":       PlainText, // shebang não é a 1ª coisa
		"":                               PlainText,
	}
	for head, quer := range casos {
		if got := Detect("script", head); got != quer {
			t.Errorf("Detect(script, %q) = %q, quer %q", head, got, quer)
		}
	}
	// Extensão conhecida vence o shebang.
	if got := Detect("a.py", "#!/bin/bash\n"); got != Python {
		t.Errorf("extensão deveria vencer: %q", got)
	}
	// Extensão desconhecida cai para o shebang.
	if got := Detect("a.txt", "#!/bin/bash\n"); got != Shell {
		t.Errorf("shebang deveria valer sem extensão conhecida: %q", got)
	}
}

var amostras = map[Language]string{
	Python:     "# oi\ndef f(x):\n    return \"a\" + str(42)\n",
	HTML:       "<p class=\"a\">oi</p>\n",
	CSS:        "p { color: #fff; margin: 0px; }\n",
	JavaScript: "const x = () => `a${1}`; // oi\n",
	TypeScript: "interface A { x: number }\nconst y: A = {x: 1};\n",
	R:          "x <- c(1, 2) # oi\n",
	Rust:       "fn main() { let x = 42; }\n",
	Go:         "package main\n\nfunc main() { x := 42 }\n",
	Shell:      "#!/bin/bash\necho \"oi $HOME\"\n",
	PowerShell: "Write-Host \"oi\" # c\n$x = 42\n",
	Markdown:   "# Título\n\ntexto **negrito** e `code`\n",
	SQL:        "SELECT nome FROM t WHERE id = 42; -- oi\n",
	PHP:        "<?php echo \"oi\"; $x = 42;\n",
}

func TestHighlightCobreTextoInteiro(t *testing.T) {
	paleta := map[string]bool{
		ColorForeground: true, ColorComment: true, ColorCyan: true,
		ColorGreen: true, ColorOrange: true, ColorPink: true,
		ColorPurple: true, ColorRed: true, ColorYellow: true,
		ColorCurrentLine: true, // GenericOutput do estilo dracula
	}
	if len(Languages()) != 13 {
		t.Fatalf("SPEC seção 9 tem 13 linguagens, Languages() tem %d", len(Languages()))
	}
	for _, lang := range Languages() {
		texto := amostras[lang]
		spans := Highlight(texto, lang)
		if len(spans) == 0 {
			t.Errorf("%s: nenhum span", lang)
			continue
		}
		pos := 0
		colorido := false
		for _, s := range spans {
			if s.Start != pos || s.End <= s.Start || s.End > len(texto) {
				t.Errorf("%s: span [%d:%d] quebra a cobertura em %d", lang, s.Start, s.End, pos)
			}
			if !paleta[s.Color] {
				t.Errorf("%s: cor fora da paleta Dracula: %s", lang, s.Color)
			}
			if s.Color != ColorForeground {
				colorido = true
			}
			pos = s.End
		}
		if pos != len(texto) {
			t.Errorf("%s: cobertura até %d, texto tem %d bytes", lang, pos, len(texto))
		}
		if !colorido {
			t.Errorf("%s: tudo na cor padrão, lexer não destacou nada", lang)
		}
	}
}

func TestHighlightCoresDracula(t *testing.T) {
	texto := amostras[Python]
	quer := map[string]string{
		"# oi":   ColorComment,
		"def":    ColorPink,
		"f":      ColorGreen,
		"return": ColorPink,
		`"a"`:    ColorYellow,
		"42":     ColorPurple,
		"str":    ColorCyan,
	}
	achou := map[string]bool{}
	for _, s := range Highlight(texto, Python) {
		trecho := texto[s.Start:s.End]
		if cor, ok := quer[trecho]; ok {
			achou[trecho] = true
			if s.Color != cor {
				t.Errorf("%q: cor %s, quer %s", trecho, s.Color, cor)
			}
		}
	}
	for trecho := range quer {
		if !achou[trecho] {
			t.Errorf("trecho %q não apareceu como span", trecho)
		}
	}
}

func TestHighlightSemHighlight(t *testing.T) {
	if got := Highlight("x = 1\n", PlainText); got != nil {
		t.Errorf("PlainText deveria dar nil, deu %v", got)
	}
	if got := Highlight("x = 1\n", Language("Ruby")); got != nil {
		t.Errorf("linguagem fora da SPEC deveria dar nil, deu %v", got)
	}
	if got := Highlight("", Python); got != nil {
		t.Errorf("texto vazio deveria dar nil, deu %v", got)
	}
	acima := strings.Repeat("a", MaxHighlightBytes+1)
	if got := Highlight(acima, Python); got != nil {
		t.Errorf("acima de 2 MB deveria dar nil (SPEC seção 9), deu %d spans", len(got))
	}
}

func TestHighlightNoLimite(t *testing.T) {
	// Exatamente 2 MB ainda recebe highlight. Um comentário único mantém o
	// teste rápido; o custo real por tamanho está no benchmark.
	texto := "#" + strings.Repeat("a", MaxHighlightBytes-1)
	if len(texto) != MaxHighlightBytes {
		t.Fatalf("montagem do teste: %d bytes", len(texto))
	}
	spans := Highlight(texto, Python)
	if len(spans) == 0 || spans[len(spans)-1].End != len(texto) {
		t.Fatalf("2 MB exatos deveriam destacar até o fim: %d spans", len(spans))
	}
}

func TestHighlightOffsets(t *testing.T) {
	// Sem quebra final: o lexer acrescenta uma, o span não pode passar do texto.
	texto := "x = 42"
	spans := Highlight(texto, Python)
	if len(spans) == 0 || spans[len(spans)-1].End != len(texto) {
		t.Fatalf("cobertura sem quebra final: %v", spans)
	}

	// CRLF não desloca offsets (EnsureLF desligado).
	crlf := "def f():\r\n    return 1\r\n"
	achou := false
	for _, s := range Highlight(crlf, Python) {
		if crlf[s.Start:s.End] == "return" {
			achou = true
			if s.Start != strings.Index(crlf, "return") {
				t.Errorf("return em %d, quer %d", s.Start, strings.Index(crlf, "return"))
			}
		}
	}
	if !achou {
		t.Error("return não encontrado no CRLF")
	}

	// Offsets são em bytes, não em runes: "ação" tem 6 bytes.
	utf8 := "# ação\nx = 42\n"
	for _, s := range Highlight(utf8, Python) {
		if utf8[s.Start:s.End] == "42" && s.Start != strings.Index(utf8, "42") {
			t.Errorf("42 em %d, quer %d (bytes)", s.Start, strings.Index(utf8, "42"))
		}
	}
}

func TestPaletaDaSpec(t *testing.T) {
	// SPEC, seção 4. Se mudar, muda a SPEC junto.
	quer := map[string]string{
		"fundo": ColorBackground, "linha atual": ColorCurrentLine,
		"texto": ColorForeground, "comentário": ColorComment,
		"ciano": ColorCyan, "verde": ColorGreen, "laranja": ColorOrange,
		"rosa": ColorPink, "roxo": ColorPurple, "vermelho": ColorRed,
		"amarelo": ColorYellow,
	}
	esperado := map[string]string{
		"fundo": "#282A36", "linha atual": "#44475A", "texto": "#F8F8F2",
		"comentário": "#6272A4", "ciano": "#8BE9FD", "verde": "#50FA7B",
		"laranja": "#FFB86C", "rosa": "#FF79C6", "roxo": "#BD93F9",
		"vermelho": "#FF5555", "amarelo": "#F1FA8C",
	}
	for nome, cor := range quer {
		if cor != esperado[nome] {
			t.Errorf("%s: %s, quer %s", nome, cor, esperado[nome])
		}
	}
}

// BenchmarkHighlightPython mede o custo que a ui precisa esconder do
// caminho da tecla (critério de 50 ms, SPEC seção 11 marco 5).
func BenchmarkHighlightPython(b *testing.B) {
	linha := "def soma(a, b):\n    return a + b  # comentário\n\n"
	for _, kb := range []int{10, 100, 1024} {
		texto := strings.Repeat(linha, kb*1024/len(linha))
		b.Run(strconv.Itoa(kb)+"KB", func(b *testing.B) {
			b.SetBytes(int64(len(texto)))
			for i := 0; i < b.N; i++ {
				Highlight(texto, Python)
			}
		})
	}
}
