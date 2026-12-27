package search

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, p, s string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}
func TestGitignoreESearch(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, ".gitignore"), "*.log\nbuild/\n!important.log\n")
	write(t, filepath.Join(root, "a.py"), "print('Orbe')\n")
	write(t, filepath.Join(root, "x.log"), "Orbe log\n")
	write(t, filepath.Join(root, "important.log"), "Orbe importante\n")
	write(t, filepath.Join(root, "build", "b.py"), "Orbe build\n")
	write(t, filepath.Join(root, ".env"), "SEGREDO=Orbe\n")
	write(t, filepath.Join(root, "chave.pem"), "SEGREDO\n")
	write(t, filepath.Join(root, ".ssh", "id_rsa"), "SEGREDO\n")
	files := ListFiles(root)
	seen := map[string]bool{}
	for _, f := range files {
		seen[f] = true
	}
	if !seen["a.py"] || seen["x.log"] || seen["build/b.py"] || !seen["important.log"] ||
		seen[".env"] || seen["chave.pem"] || seen[".ssh/id_rsa"] {
		t.Fatalf("gitignore: %v", files)
	}
	res := Search(root, "orbe", 10)
	for _, r := range res {
		if r.Path == ".env" || r.Path == "x.log" || r.Path == "build/b.py" {
			t.Fatalf("busca vazou ignorado/sensível: %+v", res)
		}
	}
	if len(res) != 2 {
		t.Fatalf("esperava 2 resultados: %+v", res)
	}
}

func TestSearchLegacyAndUTF16(t *testing.T) {
	root := t.TempDir()
	// Shift_JIS sem BOM: こんにちは
	if err := os.WriteFile(filepath.Join(root, "sj.txt"),
		[]byte{0x82, 0xB1, 0x82, 0xF1, 0x82, 0xC9, 0x82, 0xBF, 0x82, 0xCD, '\n'}, 0o644); err != nil {
		t.Fatal(err)
	}
	// UTF-16LE com BOM: "orbe"
	if err := os.WriteFile(filepath.Join(root, "u16.txt"),
		[]byte{0xFF, 0xFE, 'o', 0, 'r', 0, 'b', 0, 'e', 0, '\n', 0}, 0o644); err != nil {
		t.Fatal(err)
	}
	if res := Search(root, "こんにちは", 10); len(res) != 1 || res[0].Path != "sj.txt" {
		t.Errorf("busca Shift_JIS = %+v", res)
	}
	if res := Search(root, "orbe", 10); len(res) != 1 || res[0].Path != "u16.txt" {
		t.Errorf("busca UTF-16 = %+v", res)
	}
}

func TestListFilesContextCancelled(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	stop()
	if got := ListFilesContext(ctx, t.TempDir()); len(got) != 0 {
		t.Fatalf("cancelado devolveu %v", got)
	}
}
