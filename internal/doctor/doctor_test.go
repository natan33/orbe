package doctor

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// hostCheck roda o doctor como o sistema do host: no Windows o PATH
// separa com ";" e executavel tem extensao; simular "linux" num host
// Windows quebrava nos ":" de C:\\... (CI windows-latest).
func hostCheck(root string, dirs ...string) Report {
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".EXE"
	}
	return check(root, strings.Join(dirs, string(os.PathListSeparator)), ext, runtime.GOOS)
}

func hostExeName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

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
	py := fakeExe(t, bin, hostExeName("python3"))
	fakeExe(t, bin, hostExeName("git"))
	rep := hostCheck(root, bin)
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
	local := fakeExe(t, filepath.Join(root, ".venv", "bin"), hostExeName("python"))
	sys := t.TempDir()
	fakeExe(t, sys, hostExeName("python"))
	rep := hostCheck(root, filepath.Join(root, ".venv", "bin"), "", "relativo", sys, sys, filepath.Join(root, "sumiu"))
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

func TestNormalizeSlashOrfaos(t *testing.T) {
	cases := map[string]string{
		`assets\img`:           "assets/img",
		`assets\\img`:          "assets/img",
		"assets//img/":         "assets/img",
		`C:\tools\assets\img\`: "C:/tools/assets/img",
		`\\servidor\pasta\img`: "//servidor/pasta/img",
	}
	for in, want := range cases {
		if got := normalizeSlash(in); got != want {
			t.Errorf("normalizeSlash(%q) = %q, want %q", in, got, want)
		}
	}
	if normalizeDirKey(`C:\Tools\assets\img`, "windows") != normalizeDirKey("c:/tools/assets/img/", "windows") {
		t.Fatal("chave duplicada com separadores mistos nao normalizou")
	}
	if !within(`C:\proj`, `c:/proj/assets\img/python.exe`, "windows") {
		t.Fatal("within com separadores mistos falhou")
	}
	if within(`C:\proj`, `C:\projeto\python.exe`, "windows") {
		t.Fatal("within aceitou prefixo parcial")
	}
	// Entrada relativa com separador orfao avisa normalizada.
	joined := strings.Join(pathWarnings([]string{`assets\img`}, "windows"), "\n")
	if !strings.Contains(joined, "relativa (ignorada): assets/img") {
		t.Fatalf("aviso relativo nao normalizado: %s", joined)
	}
	// Duplicada so por separador/caixa conta como duplicada.
	joined = strings.Join(pathWarnings([]string{`C:\tools\assets\img`, "c:/tools/assets/img"}, "windows"), "\n")
	if !strings.Contains(joined, "duplicada") {
		t.Fatalf("duplicada por separador nao detectada: %s", joined)
	}
}
