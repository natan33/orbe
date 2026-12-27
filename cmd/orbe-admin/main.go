// Command orbe-admin: estado do sistema somente leitura (ADMIN_SPEC.md).
// Binário separado do editor; sem rede, sem shell, sem escrita.
package main

import (
	"fmt"
	"os"

	"orbe/internal/admin"
	"orbe/internal/safety"
)

var version = "0.1.0"

func main() {
	args := os.Args[1:]
	withProcesses := false
	switch {
	case len(args) == 0 || args[0] == "status":
		for _, a := range args {
			if a == "--processes" {
				withProcesses = true
			}
		}
	case args[0] == "processes":
		withProcesses = true
	case args[0] == "--version" || args[0] == "-v":
		fmt.Println("orbe-admin", version)
		return
	case args[0] == "--help" || args[0] == "-h":
		fmt.Println("uso: orbe-admin [status [--processes] | processes]\n  somente leitura: cpu, ram, disco, uptime, processos (sem argumentos)")
		return
	default:
		fmt.Fprintln(os.Stderr, "orbe-admin: comando desconhecido:", safety.Visible(args[0]))
		os.Exit(2)
	}
	fmt.Print(admin.Format(admin.Collect(withProcesses), withProcesses))
}
