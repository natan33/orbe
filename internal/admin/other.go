//go:build !linux && !windows

package admin

import "fmt"

func collectPlatform(s *Snapshot) {
	s.note("cpu/ram/disco/uptime", fmt.Errorf("plataforma nao suportada nesta etapa"))
}

func listProcesses() ([]Process, error) {
	return nil, fmt.Errorf("plataforma nao suportada nesta etapa")
}
