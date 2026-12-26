// Package terminal: painel inferior. Só executa comando digitado pelo
// usuário após abrir explicitamente (Ctrl+`). Nunca por config de projeto,
// arquivo aberto ou paleta automática. Sem PTY nesta versão: saída em texto.
package terminal

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"
)

type Panel struct {
	Open  bool
	Lines []string
	Input string
	mu    sync.Mutex
}

func shell() (string, []string) {
	if runtime.GOOS == "windows" {
		if p, err := exec.LookPath("pwsh.exe"); err == nil {
			return p, []string{"-NoLogo", "-NoProfile", "-Command"}
		}
		return "powershell.exe", []string{"-NoLogo", "-NoProfile", "-Command"}
	}
	sh := os.Getenv("SHELL")
	if sh == "" {
		sh = "/bin/sh"
	}
	return sh, []string{"-c"}
}

// Run executa uma linha digitada pelo usuário no diretório dir.
func (p *Panel) Run(dir, line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}
	p.append("$ " + line)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		name, args := shell()
		cmd := exec.CommandContext(ctx, name, append(args, line)...)
		cmd.Dir = dir
		out, err := cmd.StdoutPipe()
		if err != nil {
			p.append(err.Error())
			return
		}
		cmd.Stderr = cmd.Stdout
		if err := cmd.Start(); err != nil {
			p.append(err.Error())
			return
		}
		sc := bufio.NewScanner(out)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for sc.Scan() {
			p.append(sc.Text())
		}
		_ = cmd.Wait()
	}()
}
func (p *Panel) append(s string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Lines = append(p.Lines, s)
	if len(p.Lines) > 2000 {
		p.Lines = p.Lines[len(p.Lines)-2000:]
	}
}
func (p *Panel) Snapshot() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.Lines...)
}
