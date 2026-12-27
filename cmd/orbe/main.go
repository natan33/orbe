// Command orbe: editor de terminal (SPEC.md).
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"orbe/internal/doctor"
	"orbe/internal/safety"
	"orbe/internal/ui"
)

var version = "0.1.0"

type cliOptions struct {
	paths   []string
	lines   []int
	wait    bool
	help    bool
	version bool
	doctor  bool
	root    string
}

// parseArgs aceita as formas que outras ferramentas usam para chamar um
// editor: --wait/-w (GIT_EDITOR/EDITOR, ex.: `orbe --wait arquivo`),
// +linha estilo Vim antes do arquivo, arquivo:linha e `--` para nome
// que começa com hífen. Flag desconhecida é erro, nunca um arquivo
// chamado "--qualquer-coisa" criado em silêncio.
func parseArgs(args []string) (cliOptions, error) {
	var o cliOptions
	if len(args) > 0 && args[0] == "doctor" {
		o.doctor = true
		o.root, _ = os.Getwd()
		if len(args) > 1 {
			o.root = args[1]
		}
		if len(args) > 2 {
			return o, fmt.Errorf("doctor aceita no máximo uma pasta")
		}
		return o, nil
	}
	pendingLine := 0
	onlyFiles := false
	for _, arg := range args {
		if !onlyFiles {
			switch arg {
			case "--":
				onlyFiles = true
				continue
			case "--wait", "-w":
				o.wait = true
				continue
			case "--version", "-v":
				o.version = true
				continue
			case "--help", "-h":
				o.help = true
				continue
			}
			if strings.HasPrefix(arg, "+") && len(arg) > 1 {
				if n, err := strconv.Atoi(arg[1:]); err == nil && n > 0 {
					pendingLine = n
					continue
				}
			}
			if strings.HasPrefix(arg, "-") && arg != "-" {
				return o, fmt.Errorf("opção desconhecida: %s (use --help)", arg)
			}
		}
		p, line := arg, pendingLine
		pendingLine = 0
		if i := strings.LastIndex(arg, ":"); i > 1 {
			if n, err := strconv.Atoi(arg[i+1:]); err == nil {
				p, line = arg[:i], n
			}
		}
		o.paths = append(o.paths, p)
		o.lines = append(o.lines, line)
	}
	return o, nil
}

const usage = `uso: orbe [--wait] [arquivo[:linha] ...] | orbe doctor [pasta]
  --wait, -w   espera fechar (Ctrl+Q ou fechar a última aba) e só então
               retorna; para GIT_EDITOR/EDITOR, ex.:
                 GIT_EDITOR="orbe --wait"   (Linux/macOS)
                 $env:GIT_EDITOR = 'orbe --wait'   (PowerShell)
  +linha       abre o próximo arquivo na linha (ex.: orbe +42 a.py)
  Ctrl+P arquivos | F1 paleta/ajuda | Ctrl+B explorer | Ctrl+S salvar | Ctrl+Q sair`

func main() {
	o, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "orbe:", safety.Visible(err.Error()))
		os.Exit(2)
	}
	switch {
	case o.doctor:
		fmt.Print(doctor.Check(o.root).Format())
	case o.version:
		fmt.Println("orbe", version)
	case o.help:
		fmt.Println(usage)
	default:
		if err := ui.RunWithOptions(o.paths, o.lines, ui.Options{Wait: o.wait}); err != nil {
			fmt.Fprintln(os.Stderr, "orbe:", safety.Visible(err.Error()))
			os.Exit(1)
		}
	}
}
