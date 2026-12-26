package ui

import "testing"

func TestRemappedKeys(t *testing.T) {
	m := remappedKeys(map[string]string{
		"file.save":     "ctrl+shift+s",
		"view.explorer": "ctrl+s", // conflito com padrão de file.save
		"desconhecido":  "ctrl+e",
		"tab.new":       "shift+n", // sem ctrl/alt
	})
	if m["ctrl+shift+s"] != "file.save" || len(m) != 1 {
		t.Fatalf("%v", m)
	}
}
