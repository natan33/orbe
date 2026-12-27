// Package admin coleta estado do sistema somente leitura (ADMIN_SPEC.md).
// Sem rede, sem shell, sem executar programas, sem argumentos/env de
// processo. Campo indisponível vira nota, não erro fatal.
package admin

import (
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"

	"orbe/internal/safety"
)

type Process struct {
	PID, PPID int
	State     string
	User      string // uid no Linux; vazio no Windows nesta etapa
	Name      string // nome do executável, nunca linha de comando
}

type Snapshot struct {
	Hostname, OS, Arch  string
	Uptime              time.Duration
	CPUPercent          *float64
	Load1               *float64
	MemTotal, MemUsed   uint64
	DiskPath            string
	DiskTotal, DiskFree uint64
	Processes           []Process
	Notes               []string // "indisponível: campo (motivo)"
}

func (s *Snapshot) note(field string, err error) {
	s.Notes = append(s.Notes, fmt.Sprintf("indisponivel: %s (%v)", field, err))
}

// Collect lê o estado atual. Erro só se nem o básico der; o resto é nota.
func Collect(withProcesses bool) Snapshot {
	s := Snapshot{OS: runtime.GOOS, Arch: runtime.GOARCH}
	if h, err := os.Hostname(); err == nil {
		s.Hostname = h
	} else {
		s.note("hostname", err)
	}
	collectPlatform(&s)
	if withProcesses {
		procs, err := listProcesses()
		if err != nil {
			s.note("processos", err)
		} else {
			sort.Slice(procs, func(i, j int) bool { return procs[i].PID < procs[j].PID })
			s.Processes = procs
		}
	}
	return s
}

const maxProcessLines = 50

func gib(b uint64) string { return fmt.Sprintf("%.1f GiB", float64(b)/(1<<30)) }

// Format monta a saída em texto. Todo texto do sistema passa por
// safety.Visible (anti-injeção de terminal).
func Format(s Snapshot, withProcesses bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "orbe-admin status - %s (%s/%s)\n", safety.Visible(s.Hostname), s.OS, s.Arch)
	if s.Uptime > 0 {
		fmt.Fprintf(&b, "uptime: %s\n", s.Uptime.Round(time.Minute))
	}
	if s.CPUPercent != nil {
		fmt.Fprintf(&b, "cpu: %.0f%%\n", *s.CPUPercent)
	}
	if s.Load1 != nil {
		fmt.Fprintf(&b, "load (1m): %.2f\n", *s.Load1)
	}
	if s.MemTotal > 0 {
		fmt.Fprintf(&b, "ram: %s usados de %s\n", gib(s.MemUsed), gib(s.MemTotal))
	}
	if s.DiskTotal > 0 {
		fmt.Fprintf(&b, "disco %s: %s livres de %s\n", safety.Visible(s.DiskPath), gib(s.DiskFree), gib(s.DiskTotal))
	}
	for _, n := range s.Notes {
		fmt.Fprintln(&b, safety.Visible(n))
	}
	if withProcesses {
		fmt.Fprintf(&b, "\nprocessos (%d, somente leitura, sem argumentos):\n", len(s.Processes))
		fmt.Fprintln(&b, "PID\tPPID\tESTADO\tUSUARIO\tNOME")
		for i, p := range s.Processes {
			if i >= maxProcessLines {
				fmt.Fprintf(&b, "... e mais %d\n", len(s.Processes)-maxProcessLines)
				break
			}
			fmt.Fprintf(&b, "%d\t%d\t%s\t%s\t%s\n", p.PID, p.PPID,
				safety.Visible(p.State), safety.Visible(p.User), safety.Visible(p.Name))
		}
	}
	return b.String()
}
