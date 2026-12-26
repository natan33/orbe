package safety

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestIsSensitive(t *testing.T) {
	sensitive := []string{
		".env", ".env.local", "projeto/.env.production", `projeto\.ENV`,
		"chave.pem", "cert.PFX", "minha.key", "chave.pem.", "chave.pem ",
		"id_rsa", "id_rsa.pub", "id_ed25519", "id_ed25519_backup",
		"credentials", "credentials.json", "Credentials-prod.txt",
		".ssh/config", `C:\Users\ana\.ssh\known_hosts`,
		".aws/credentials", "projeto/.aws/config",
	}
	for _, p := range sensitive {
		if !IsSensitive(p) {
			t.Errorf("IsSensitive(%q) = false, want true", p)
		}
	}
	normal := []string{
		"main.go", "ambiente.env.txt", "env", "pem.txt", "monkey",
		"id_dsa", "meu-credentials.txt", "ssh/config", "aws/config",
		"pasta.pem/arquivo.txt", "",
	}
	for _, p := range normal {
		if IsSensitive(p) {
			t.Errorf("IsSensitive(%q) = true, want false", p)
		}
	}
}

func TestCheckPathDevicesAndADS(t *testing.T) {
	devices := []string{
		"CON", "con.txt", `pasta\NUL`, "aux.md", "PRN", "COM1", "com9.txt",
		"LPT1", "CON.", "nul ", `\\.\COM1`, `\\.\PhysicalDrive0`,
		`C:\projeto\CONIN$`,
	}
	for _, p := range devices {
		if err := CheckPath(p); !errors.Is(err, ErrDevicePath) {
			t.Errorf("CheckPath(%q) = %v, want ErrDevicePath", p, err)
		}
	}
	ads := []string{
		"arquivo.txt:oculto", `C:\projeto\arquivo.txt:$DATA`,
		`\\servidor\pasta\arquivo.txt:stream`, "ab:stream",
	}
	for _, p := range ads {
		if err := CheckPath(p); !errors.Is(err, ErrADSPath) {
			t.Errorf("CheckPath(%q) = %v, want ErrADSPath", p, err)
		}
	}
	ok := []string{
		"arquivo.txt", `C:\projeto\arquivo.txt`, "C:arquivo.txt",
		`\\servidor\pasta\arquivo.txt`, "COM10.txt", "console.txt",
		"pasta/com1-backup.txt", ".env",
	}
	for _, p := range ok {
		if err := CheckPath(p); err != nil {
			t.Errorf("CheckPath(%q) = %v, want nil", p, err)
		}
	}
	if err := CheckPath(""); !errors.Is(err, ErrEmptyPath) {
		t.Errorf("CheckPath(\"\") = %v, want ErrEmptyPath", err)
	}
}

func TestIsUNC(t *testing.T) {
	for _, p := range []string{`\\servidor\pasta\arq.txt`, "//servidor/pasta"} {
		if !IsUNC(p) {
			t.Errorf("IsUNC(%q) = false, want true", p)
		}
	}
	for _, p := range []string{`C:\pasta`, `\\.\COM1`, `\\?\C:\pasta`, "pasta/arq", ""} {
		if IsUNC(p) {
			t.Errorf("IsUNC(%q) = true, want false", p)
		}
	}
}

func TestCanonicalWithin(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "sub", "arq.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	canonRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}

	// Relativo, absoluto e cauda ainda inexistente ficam dentro.
	for _, p := range []string{
		"sub/arq.txt",
		filepath.Join(root, "sub", "arq.txt"),
		"sub/novo.txt",
		"sub/../sub/arq.txt",
		".",
	} {
		got, err := CanonicalWithin(root, p)
		if err != nil {
			t.Errorf("CanonicalWithin(root, %q) erro: %v", p, err)
			continue
		}
		if !withinComponents(canonRoot, got) {
			t.Errorf("CanonicalWithin(root, %q) = %q, fora da raiz %q", p, got, canonRoot)
		}
	}

	// Traversal e o truque do prefixo: "raiz2" não está dentro de "raiz".
	outside := []string{
		"../fora.txt",
		"sub/../../fora.txt",
		filepath.Join(filepath.Dir(root), filepath.Base(root)+"2", "arq.txt"),
		filepath.Dir(root),
	}
	for _, p := range outside {
		if _, err := CanonicalWithin(root, p); !errors.Is(err, ErrOutsideRoot) {
			t.Errorf("CanonicalWithin(root, %q) = %v, want ErrOutsideRoot", p, err)
		}
	}

	// Dispositivo e ADS também são recusados por aqui.
	for _, p := range []string{"CON.txt", "arq.txt:oculto"} {
		if _, err := CanonicalWithin(root, p); err == nil {
			t.Errorf("CanonicalWithin(root, %q) sem erro, want recusa", p)
		}
	}
}

func TestCanonicalWithinSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "segredo.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Link de diretório para fora, link de arquivo para fora e link
	// pendurado cujo destino (inexistente) também fica fora.
	links := map[string]string{
		"dir-link":      outside,
		"arq-link":      filepath.Join(outside, "segredo.txt"),
		"pendurado.txt": filepath.Join(outside, "ainda-nao-existe.txt"),
	}
	for name, target := range links {
		if err := os.Symlink(target, filepath.Join(root, name)); err != nil {
			t.Skipf("sem permissão para criar link simbólico: %v", err)
		}
	}
	for _, p := range []string{"dir-link/segredo.txt", "dir-link/novo.txt", "arq-link", "pendurado.txt"} {
		if _, err := CanonicalWithin(root, p); !errors.Is(err, ErrOutsideRoot) {
			t.Errorf("CanonicalWithin(root, %q) = %v, want ErrOutsideRoot", p, err)
		}
	}

	// Link que aponta para dentro da raiz é aceito e resolvido.
	if err := os.Mkdir(filepath.Join(root, "real"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "real"), filepath.Join(root, "dentro")); err != nil {
		t.Skipf("sem permissão para criar link simbólico: %v", err)
	}
	got, err := CanonicalWithin(root, "dentro/arq.txt")
	if err != nil {
		t.Fatalf("CanonicalWithin dentro: %v", err)
	}
	canonRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(canonRoot, "real", "arq.txt"); got != want {
		t.Errorf("CanonicalWithin dentro = %q, want %q", got, want)
	}
}
