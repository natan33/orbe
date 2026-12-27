package doctor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fakeExe(t *testing.T, dir, name string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestDoctorLocalizaSemExecutar(t *testing.T) {
	root := t.TempDir()
	bin := t.TempDir()
	py := fakeExe(t, bin, "python3")
	fakeExe(t, bin, "git")
	rep := check(root, bin, "", "linux")
	byName := map[string]Tool{}
	for _, tool := range rep.Tools {
		byName[tool.Name] = tool
	}
	if byName["python3"].Found != py || byName["python3"].Inside {
		t.Fatalf("python3: %+v", byName["python3"])
	}
	if byName["node"].Found != "" {
		t.Fatal("node não devia existir")
	}
	out := rep.Format()
	if !strings.Contains(out, "nao encontrado") || !strings.Contains(out, "nada foi executado") {
		t.Fatal(out)
	}
}

func TestDoctorDentroDoProjetoEAvisosPath(t *testing.T) {
	root := t.TempDir()
	local := fakeExe(t, filepath.Join(root, ".venv", "bin"), "python")
	sys := t.TempDir()
	fakeExe(t, sys, "python")
	pathEnv := strings.Join([]string{filepath.Join(root, ".venv", "bin"), "", "relativo", sys, sys, filepath.Join(root, "sumiu")}, ":")
	rep := check(root, pathEnv, "", "linux")
	var py Tool
	for _, tool := range rep.Tools {
		if tool.Name == "python" {
			py = tool
		}
	}
	if py.Found != local || !py.Inside || len(py.All) != 2 {
		t.Fatalf("python dentro do projeto: %+v", py)
	}
	joined := strings.Join(rep.Warnings, "\n")
	for _, want := range []string{"entrada vazia", "relativa", "duplicada", "inexistente"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("aviso %q faltando:\n%s", want, joined)
		}
	}
	if !strings.Contains(rep.Format(), "dentro do projeto") {
		t.Fatal("format sem aviso dentro do projeto")
	}
}

func TestDoctorWindowsExtensoes(t *testing.T) {
	root := t.TempDir()
	bin := t.TempDir()
	fakeExe(t, bin, "node.exe")
	fakeExe(t, bin, "go.bat")
	rep := check(root, bin, ".EXE;.BAT", "windows")
	byName := map[string]Tool{}
	for _, tool := range rep.Tools {
		byName[tool.Name] = tool
	}
	if !strings.HasSuffix(byName["node"].Found, "node.exe") {
		t.Fatalf("node windows: %+v", byName["node"])
	}
	if !strings.HasSuffix(byName["go"].Found, "go.bat") {
		t.Fatalf("go windows: %+v", byName["go"])
	}
}

func TestFormatASCII(t *testing.T) {
	out := Report{Root: "/tmp/proj", Tools: []Tool{{Name: "go"}},
		Warnings: []string{"PATH vazio"}}.Format()
	for _, r := range out {
		if r > 127 {
			t.Fatalf("saida do doctor nao-ASCII %q em:\n%s", r, out)
		}
	}
}
