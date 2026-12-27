package admin

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestFormatNeutralizaTextoDoSistema(t *testing.T) {
	cpu := 42.0
	s := Snapshot{
		Hostname: "host\x1b[31mruim", OS: "linux", Arch: "amd64",
		Uptime: time.Hour, CPUPercent: &cpu,
		MemTotal: 16 << 30, MemUsed: 8 << 30,
		DiskPath: "/", DiskTotal: 100 << 30, DiskFree: 40 << 30,
		Processes: []Process{{PID: 1, Name: "init\x1b]0;titulo\x07", State: "S", User: "0"}},
	}
	out := Format(s, true)
	if strings.Contains(out, "\x1b") {
		t.Fatalf("escape vazou para a saída:\n%q", out)
	}
	for _, want := range []string{"cpu: 42%", "ram:", "disco /:", "processos (1"} {
		if !strings.Contains(out, want) {
			t.Fatalf("saída sem %q:\n%s", want, out)
		}
	}
}

func TestIndisponivelViraNotaNaoErro(t *testing.T) {
	s := Snapshot{OS: "linux", Arch: "amd64"}
	s.note("processos", errors.New("permission denied"))
	out := Format(s, false)
	if !strings.Contains(out, "indisponivel: processos (permission denied)") {
		t.Fatalf("nota de indisponível ausente:\n%s", out)
	}
}

func TestCollectNaoFalhaInteiro(t *testing.T) {
	s := Collect(true)
	if s.OS == "" || s.Arch == "" {
		t.Fatalf("snapshot sem SO/arquitetura: %+v", s)
	}
	// Em Linux/Windows espera-se ao menos RAM ou uma nota explicando.
	if s.MemTotal == 0 && len(s.Notes) == 0 {
		t.Fatal("sem RAM e sem nota de indisponível")
	}
	for _, p := range s.Processes {
		if strings.Contains(p.Name, " ") && strings.Contains(p.Name, "=") {
			t.Fatalf("nome de processo parece linha de comando/env: %q", p.Name)
		}
	}
}

func TestFormatASCII(t *testing.T) {
	s := Snapshot{Hostname: "pc", OS: "windows", Arch: "amd64"}
	s.note("processos", errors.New("permission denied"))
	out := Format(s, true)
	for _, r := range out {
		if r > 127 {
			t.Fatalf("saida do admin nao-ASCII %q em:\n%s", r, out)
		}
	}
}
