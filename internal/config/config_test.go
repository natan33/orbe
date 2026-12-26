package config

import "testing"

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
