// Command orbe: editor de terminal (SPEC.md).
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"orbe/internal/safety"
	"orbe/internal/ui"
)

var version = "0.1.0"

func main() {
	var paths []string
	var lines []int
	for _, arg := range os.Args[1:] {
		switch arg {
		case "--version", "-v":
			fmt.Println("orbe", version)
			return
		case "--help", "-h":
			fmt.Println("uso: orbe [arquivo[:linha] ...]\n  Ctrl+P arquivos · F1 paleta · Ctrl+B explorer · Ctrl+` terminal · Ctrl+Q sair")
			return
		}
		p, line := arg, 0
		if i := strings.LastIndex(arg, ":"); i > 1 {
			if n, err := strconv.Atoi(arg[i+1:]); err == nil {
				p, line = arg[:i], n
			}
		}
		paths = append(paths, p)
		lines = append(lines, line)
	}
	if err := ui.Run(paths, lines); err != nil {
		fmt.Fprintln(os.Stderr, "orbe:", safety.Visible(err.Error()))
		os.Exit(1)
	}
}
