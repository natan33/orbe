package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"orbe/internal/fileio"
)

func TestEncodingCommandsExist(t *testing.T) {
	titles := map[string]bool{}
	for _, c := range extraCommands() {
		titles[c.Title] = true
	}
	for _, want := range []string{
		"Reabrir com encoding: Shift_JIS",
		"Reabrir com encoding: ISO-8859-1",
		"Converter encoding para: UTF-8 (grava ao salvar)",
		"Converter encoding para: EUC-KR (grava ao salvar)",
	} {
		if !titles[want] {
			t.Errorf("comando ausente: %s", want)
		}
	}
}

func TestReloadKeepsAssumedAndEncoding(t *testing.T) {
	path := filepath.Join(t.TempDir(), "arq.txt")
	if err := os.WriteFile(path, []byte{'a', 0xE7, 0xE3, 'o', '\n'}, 0o644); err != nil {
		t.Fatal(err)
	}
	tab, err := OpenTab(path, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !tab.Doc.Format.AssumedWindows1252 {
		t.Fatal("esperava assumido")
	}
	nt, err := reloadTab(tab)
	if err != nil {
		t.Fatal(err)
	}
	if !nt.Doc.Format.AssumedWindows1252 || !nt.Doc.Format.EncodingReadOnly {
		t.Errorf("recarga confirmou assumido em silêncio: %+v", nt.Doc.Format)
	}
	// Reabrir forçado limpa o assumido e interpreta certo.
	sj := filepath.Join(t.TempDir(), "sj.txt")
	if err := os.WriteFile(sj, []byte{0x82, 0xB1, 0x82, 0xF1, '\n'}, 0o644); err != nil {
		t.Fatal(err)
	}
	tab, err = OpenTabWithEncoding(sj, 0, fileio.EncodingShiftJIS)
	if err != nil {
		t.Fatal(err)
	}
	if tab.Buf.String() != "こん\n" || tab.Encoding != "Shift_JIS" {
		t.Errorf("reaberto = %q %s", tab.Buf.String(), tab.Encoding)
	}
	if strings.Contains(tab.Buf.String(), "�") {
		t.Error("replacement char inesperado")
	}
}
