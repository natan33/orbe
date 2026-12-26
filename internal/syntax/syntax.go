// Package syntax faz o highlight com o tema Dracula (SPEC.md, seções 4, 6 e 9).
//
// Dependência: github.com/alecthomas/chroma/v2, como manda a SPEC (seção 6:
// "syntax: Chroma"). Escrever e manter lexers para as 13 linguagens da
// seção 9 à mão não é viável; o Chroma já traz os lexers e o estilo
// "dracula". A versão fixada no go.mod (v2.24.1) é a última compatível com
// o `go 1.22` do projeto; as seguintes exigem Go >= 1.25.
//
// O pacote não conhece a interface: recebe texto e linguagem e devolve
// trechos (Span) com offsets em bytes e cor em "#RRGGBB". Quem desenha é a
// ui, que também é responsável por passar o texto por safety.Visible antes
// de ir ao terminal (SPEC, seção 7.7); aqui nada é desenhado.
package syntax

import (
	"path"
	"strings"
	"sync"
	"unicode"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

// MaxHighlightBytes é o limite da SPEC (seção 9): arquivos acima de 2 MB
// abrem sem highlight. Exatamente 2 MB ainda recebe highlight.
const MaxHighlightBytes = 2 << 20

// Paleta Dracula da SPEC (seção 4), para a ui usar no fundo, na linha atual
// e nos demais elementos. As cores dos spans vêm do estilo "dracula" do
// Chroma, que usa esta mesma paleta (o laranja, por exemplo, não aparece
// nos tokens desse estilo; fica aqui para a ui).
const (
	ColorBackground  = "#282A36"
	ColorCurrentLine = "#44475A"
	ColorForeground  = "#F8F8F2"
	ColorComment     = "#6272A4"
	ColorCyan        = "#8BE9FD"
	ColorGreen       = "#50FA7B"
	ColorOrange      = "#FFB86C"
	ColorPink        = "#FF79C6"
	ColorPurple      = "#BD93F9"
	ColorRed         = "#FF5555"
	ColorYellow      = "#F1FA8C"
)

// Language é uma das linguagens da SPEC (seção 9). O valor é o nome de
// exibição, como aparece no rodapé. PlainText é a ausência de linguagem
// reconhecida: o arquivo abre sem highlight.
type Language string

const (
	PlainText  Language = "Texto"
	Python     Language = "Python"
	HTML       Language = "HTML"
	CSS        Language = "CSS"
	JavaScript Language = "JavaScript"
	TypeScript Language = "TypeScript"
	R          Language = "R"
	Rust       Language = "Rust"
	Go         Language = "Go"
	Shell      Language = "Shell/Bash"
	PowerShell Language = "PowerShell"
	Markdown   Language = "Markdown"
	SQL        Language = "SQL"
	PHP        Language = "PHP"
)

// Languages lista as linguagens com highlight, na ordem da SPEC (seção 9).
func Languages() []Language {
	return []Language{Python, HTML, CSS, JavaScript, TypeScript, R, Rust,
		Go, Shell, PowerShell, Markdown, SQL, PHP}
}

// chromaName é o nome do lexer no Chroma para cada linguagem.
var chromaName = map[Language]string{
	Python:     "Python",
	HTML:       "HTML",
	CSS:        "CSS",
	JavaScript: "JavaScript",
	TypeScript: "TypeScript",
	R:          "R",
	Rust:       "Rust",
	Go:         "Go",
	Shell:      "Bash",
	PowerShell: "PowerShell",
	Markdown:   "markdown",
	SQL:        "SQL",
	PHP:        "PHP",
}

// porExtensao mapeia a extensão (minúscula, sem ponto) para a linguagem.
// Só entram as linguagens da SPEC; o resto é PlainText, mesmo que o Chroma
// conheça outros lexers.
var porExtensao = map[string]Language{
	"py": Python, "pyw": Python, "pyi": Python,
	"html": HTML, "htm": HTML, "xhtml": HTML,
	"css": CSS,
	"js":  JavaScript, "mjs": JavaScript, "cjs": JavaScript, "jsx": JavaScript,
	"ts": TypeScript, "mts": TypeScript, "cts": TypeScript, "tsx": TypeScript,
	"r":  R,
	"rs": Rust,
	"go": Go,
	"sh": Shell, "bash": Shell, "zsh": Shell,
	"ps1": PowerShell, "psm1": PowerShell, "psd1": PowerShell,
	"md": Markdown, "markdown": Markdown, "mdown": Markdown,
	"sql": SQL,
	"php": PHP, "php3": PHP, "php4": PHP, "php5": PHP, "phps": PHP, "phtml": PHP,
}

// porNome são arquivos sem extensão conhecida cuja linguagem é pelo nome.
var porNome = map[string]Language{
	".bashrc":       Shell,
	".bash_profile": Shell,
	".bash_login":   Shell,
	".profile":      Shell,
	".zshrc":        Shell,
}

// Detect descobre a linguagem pelo nome do arquivo e, se a extensão não
// disser nada, pelo shebang no início de head (basta a primeira linha; o
// texto inteiro também serve). Extensão conhecida vence o shebang, como no
// VS Code. Sem correspondência, devolve PlainText.
//
// O nome pode vir com caminho do Windows ou POSIX; os dois separadores são
// aceitos. A extensão não diferencia maiúsculas (ARQUIVO.PY é Python).
func Detect(filename, head string) Language {
	base := filename
	if i := strings.LastIndexAny(base, `/\`); i >= 0 {
		base = base[i+1:]
	}
	if lang, ok := porNome[strings.ToLower(base)]; ok {
		return lang
	}
	if ext := path.Ext(base); len(ext) > 1 {
		if lang, ok := porExtensao[strings.ToLower(ext[1:])]; ok {
			return lang
		}
	}
	if lang, ok := porShebang(head); ok {
		return lang
	}
	return PlainText
}

// porShebang interpreta uma linha "#!..." e devolve a linguagem do
// interpretador. Aceita "/usr/bin/env python3", "env -S python3 -u",
// "env VAR=valor python" e caminho direto ("/bin/bash"). Só as linguagens
// da SPEC têm shebang reconhecido.
func porShebang(head string) (Language, bool) {
	head = strings.TrimPrefix(head, "\ufeff") // BOM
	if !strings.HasPrefix(head, "#!") {
		return PlainText, false
	}
	linha := head[2:]
	if i := strings.IndexByte(linha, '\n'); i >= 0 {
		linha = linha[:i]
	}
	campos := strings.Fields(strings.TrimRight(linha, "\r"))
	if len(campos) == 0 {
		return PlainText, false
	}
	interp := baseName(campos[0])
	args := campos[1:]
	if interp == "env" {
		// Pula opções do env (-S, -i, -u NOME...) e atribuições VAR=valor
		// até sobrar o interpretador de verdade.
		for len(args) > 0 {
			a := args[0]
			args = args[1:]
			switch {
			case a == "-u" || a == "--unset":
				if len(args) > 0 {
					args = args[1:]
				}
			case strings.HasPrefix(a, "-"), strings.Contains(a, "="):
				// opção ou atribuição: continua procurando
			default:
				interp = baseName(a)
				args = nil
			}
			if interp != "env" {
				break
			}
		}
		if interp == "env" {
			return PlainText, false
		}
	}
	return linguagemDoInterpretador(interp)
}

func baseName(p string) string {
	if i := strings.LastIndexAny(p, `/\`); i >= 0 {
		p = p[i+1:]
	}
	return strings.ToLower(p)
}

func linguagemDoInterpretador(interp string) (Language, bool) {
	// Tira sufixo de versão: python3.11 -> python, php8.2 -> php.
	nome := strings.TrimRightFunc(interp, func(r rune) bool {
		return unicode.IsDigit(r) || r == '.'
	})
	switch nome {
	case "python":
		return Python, true
	case "node", "nodejs":
		return JavaScript, true
	case "ts-node", "tsx":
		return TypeScript, true
	case "rscript":
		return R, true
	case "bash", "sh", "zsh", "dash", "ash", "ksh":
		return Shell, true
	case "pwsh", "powershell":
		return PowerShell, true
	case "php":
		return PHP, true
	}
	return PlainText, false
}

// Span é um trecho contíguo do texto com um único estilo. Start e End são
// offsets em bytes no texto original (End exclusivo), no mesmo sistema do
// buffer. Color é "#RRGGBB" maiúsculo.
type Span struct {
	Start, End              int
	Color                   string
	Bold, Italic, Underline bool
}

var (
	lexersOnce sync.Once
	lexerCache map[Language]chroma.Lexer
	dracula    *chroma.Style
)

func carregar() {
	lexersOnce.Do(func() {
		lexerCache = make(map[Language]chroma.Lexer, len(chromaName))
		for lang, nome := range chromaName {
			if lx := lexers.Get(nome); lx != nil {
				lexerCache[lang] = lx
			}
		}
		dracula = styles.Get("dracula")
	})
}

// Highlight devolve os spans de text na linguagem dada, com as cores do
// Dracula. Os spans são contíguos, estão em ordem, cobrem o texto inteiro
// ([0, len(text))) e trechos vizinhos com o mesmo estilo vêm fundidos.
//
// Devolve nil, sem erro, quando não há highlight: PlainText ou linguagem
// desconhecida, texto vazio e texto acima de MaxHighlightBytes (SPEC,
// seção 9). Se o lexer falhar no meio, também devolve nil: abrir sem cor é
// melhor do que abrir com cor errada ou não abrir.
//
// Custo: o lexer do Chroma é lento em arquivo inteiro (medido nesta
// máquina: ~0,45 s para 100 KB de Python, ~4,4 s para 1 MB). A ui não pode
// chamar Highlight a cada tecla num arquivo grande e manter o critério de
// 50 ms da SPEC (seção 11, marco 5): o caminho é destacar fora do caminho
// da tecla (cache por versão do buffer, região visível ou goroutine com
// descarte de resultado velho). Ver BenchmarkHighlightPython.
func Highlight(text string, lang Language) []Span {
	if text == "" || len(text) > MaxHighlightBytes {
		return nil
	}
	carregar()
	lx, ok := lexerCache[lang]
	if !ok || dracula == nil {
		return nil
	}
	// EnsureLF desligado: converter CRLF para LF deslocaria os offsets em
	// relação ao buffer. O texto entra e sai byte a byte.
	it, err := lx.Tokenise(&chroma.TokeniseOptions{State: "root", EnsureLF: false}, text)
	if err != nil {
		return nil
	}
	var spans []Span
	pos := 0
	for tok := it(); tok != chroma.EOF; tok = it() {
		if tok.Value == "" {
			continue
		}
		start, end := pos, pos+len(tok.Value)
		pos = end
		// Alguns lexers acrescentam uma quebra de linha final que não
		// existe no texto; corta no tamanho real.
		if start >= len(text) {
			break
		}
		if end > len(text) {
			end = len(text)
		}
		span := Span{Start: start, End: end}
		entry := dracula.Get(tok.Type)
		if entry.Colour.IsSet() {
			span.Color = strings.ToUpper(entry.Colour.String())
		} else {
			span.Color = ColorForeground
		}
		span.Bold = entry.Bold == chroma.Yes
		span.Italic = entry.Italic == chroma.Yes
		span.Underline = entry.Underline == chroma.Yes
		if n := len(spans); n > 0 && mesmoEstilo(spans[n-1], span) && spans[n-1].End == start {
			spans[n-1].End = end
		} else {
			spans = append(spans, span)
		}
	}
	if pos < len(text) {
		// O lexer não cobriu o texto inteiro (não deveria acontecer):
		// completa com a cor padrão para a ui poder confiar na cobertura.
		resto := Span{Start: pos, End: len(text), Color: ColorForeground}
		if n := len(spans); n > 0 && mesmoEstilo(spans[n-1], resto) && spans[n-1].End == pos {
			spans[n-1].End = len(text)
		} else {
			spans = append(spans, resto)
		}
	}
	return spans
}

func mesmoEstilo(a, b Span) bool {
	return a.Color == b.Color && a.Bold == b.Bold &&
		a.Italic == b.Italic && a.Underline == b.Underline
}
