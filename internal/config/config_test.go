package config

import (
	"path/filepath"
	"testing"
)

func TestTrust(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	c := Default()
	if c.IsTrusted("/tmp/projeto") {
		t.Fatal("não devia confiar")
	}
	if err := c.Trust("/tmp/projeto"); err != nil {
		t.Fatal(err)
	}
	if !Load().IsTrusted("/tmp/projeto/") {
		t.Fatal("trust não persistiu")
	}
}

func TestRecentFiles(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	c := Default()
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.py"), filepath.Join(dir, "b.py")
	for _, p := range []string{a, b, a} {
		if err := c.AddRecent(p); err != nil {
			t.Fatal(err)
		}
	}
	got := Load().RecentFiles
	if len(got) != 2 || got[0] != a || got[1] != b {
		t.Fatalf("recentes: %v", got)
	}
	for i := 0; i < 30; i++ {
		_ = c.AddRecent(filepath.Join(dir, "f"+string(rune('a'+i%26))+string(rune('0'+i/26))+".py"))
	}
	if len(c.RecentFiles) != maxRecent {
		t.Fatalf("teto: %d", len(c.RecentFiles))
	}
}
