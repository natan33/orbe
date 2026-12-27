package main

import "testing"

func TestParseArgsWaitGitEditor(t *testing.T) {
	o, err := parseArgs([]string{"--wait", ".git/COMMIT_EDITMSG"})
	if err != nil || !o.wait || len(o.paths) != 1 || o.paths[0] != ".git/COMMIT_EDITMSG" {
		t.Fatalf("parse = %+v, %v", o, err)
	}
	o, err = parseArgs([]string{"-w", "a.py:42", "+7", "b.md"})
	if err != nil || !o.wait || o.lines[0] != 42 || o.lines[1] != 7 {
		t.Fatalf("parse = %+v, %v", o, err)
	}
	o, err = parseArgs([]string{"--", "--estranho.txt"})
	if err != nil || len(o.paths) != 1 || o.paths[0] != "--estranho.txt" {
		t.Fatalf("parse = %+v, %v", o, err)
	}
	if _, err := parseArgs([]string{"--desconhecida"}); err == nil {
		t.Fatal("flag desconhecida devia ser erro")
	}
	// Caminho Windows com unidade não vira linha.
	o, err = parseArgs([]string{`C:\projeto\a.py`})
	if err != nil || o.paths[0] != `C:\projeto\a.py` || o.lines[0] != 0 {
		t.Fatalf("parse = %+v, %v", o, err)
	}
}
