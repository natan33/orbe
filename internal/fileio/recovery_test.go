package fileio

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestRecoveryWriteListLoadDelete(t *testing.T) {
	store := &RecoveryStore{Dir: filepath.Join(t.TempDir(), "recovery")}
	format := Format{Encoding: EncodingUTF16LE, LineEnding: LineEndingCRLF, FinalNewline: true}
	id, err := store.Write("/projeto/arq.txt", "ação\n", format, RecoveryOptions{})
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if !validRecoveryID(id) {
		t.Fatalf("id = %q, want 32 hexadecimais", id)
	}
	if runtime.GOOS != "windows" {
		if info, _ := os.Stat(store.Dir); info.Mode().Perm() != 0o700 {
			t.Errorf("permissão da pasta = %o, want 700", info.Mode().Perm())
		}
		if info, _ := os.Stat(filepath.Join(store.Dir, id+".json")); info.Mode().Perm() != 0o600 {
			t.Errorf("permissão da cópia = %o, want 600", info.Mode().Perm())
		}
	}

	entries, err := store.List()
	if err != nil || len(entries) != 1 {
		t.Fatalf("List = %v, %v; want 1 entrada", entries, err)
	}
	if entries[0].Text != "" {
		t.Error("List carregou o texto; want só metadados")
	}
	if entries[0].OriginalPath != "/projeto/arq.txt" || entries[0].Format != format {
		t.Errorf("metadados = %+v, want caminho e formato originais", entries[0])
	}

	entry, err := store.Load(id)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if entry.Text != "ação\n" {
		t.Errorf("texto = %q, want %q", entry.Text, "ação\n")
	}

	// Atualizar o mesmo buffer reaproveita a entrada.
	id2, err := store.Write("/projeto/arq.txt", "ação editada\n", format,
		RecoveryOptions{ID: id})
	if err != nil || id2 != id {
		t.Fatalf("Write com ID = %q, %v; want mesmo id", id2, err)
	}
	entry, err = store.Load(id)
	if err != nil || entry.Text != "ação editada\n" {
		t.Errorf("após atualizar = %+v, %v", entry, err)
	}
	if entries, _ := store.List(); len(entries) != 1 {
		t.Errorf("List após atualizar = %d entradas, want 1", len(entries))
	}

	if err := store.Delete(id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := store.Delete(id); err != nil {
		t.Errorf("Delete repetido = %v, want nil", err)
	}
	if entries, _ := store.List(); len(entries) != 0 {
		t.Errorf("List após Delete = %d, want 0", len(entries))
	}
}

func TestRecoverySensitiveRefused(t *testing.T) {
	store := &RecoveryStore{Dir: filepath.Join(t.TempDir(), "recovery")}
	for _, p := range []string{"/projeto/.env", "/casa/.ssh/config", "chave.pem"} {
		if _, err := store.Write(p, "segredo\n", Format{}, RecoveryOptions{}); !errors.Is(err, ErrSensitive) {
			t.Errorf("Write(%q) = %v, want ErrSensitive", p, err)
		}
	}
	if entries, _ := store.List(); len(entries) != 0 {
		t.Errorf("cópia de sensível foi gravada: %v", entries)
	}
	// Com o opt-in do usuário, grava.
	if _, err := store.Write("/projeto/.env", "segredo\n", Format{},
		RecoveryOptions{AllowSensitive: true}); err != nil {
		t.Errorf("Write sensível com opt-in: %v", err)
	}
}

func TestRecoveryIDTraversalRefused(t *testing.T) {
	store := &RecoveryStore{Dir: filepath.Join(t.TempDir(), "recovery")}
	if _, err := store.Write("/projeto/arq.txt", "texto\n", Format{}, RecoveryOptions{}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"../arq", "..\\arq", "/etc/passwd", "", "xyz"} {
		if _, err := store.Load(id); err == nil {
			t.Errorf("Load(%q) sem erro, want recusa", id)
		}
		if err := store.Delete(id); err == nil {
			t.Errorf("Delete(%q) sem erro, want recusa", id)
		}
	}
}

func TestRecoveryPrune(t *testing.T) {
	store := &RecoveryStore{Dir: filepath.Join(t.TempDir(), "recovery")}
	now := time.Now()
	old, err := store.Write("/projeto/velho.txt", "velho\n", Format{},
		RecoveryOptions{SavedAt: now.Add(-RecoveryMaxAge - time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := store.Write("/projeto/novo.txt", "novo\n", Format{},
		RecoveryOptions{SavedAt: now.Add(-time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	removed, err := store.Prune(now)
	if err != nil || removed != 1 {
		t.Fatalf("Prune = %d, %v; want 1 removida", removed, err)
	}
	if _, err := store.Load(old); !os.IsNotExist(err) {
		t.Errorf("cópia velha continua lá: %v", err)
	}
	if _, err := store.Load(fresh); err != nil {
		t.Errorf("cópia nova foi apagada: %v", err)
	}
}

func TestRecoveryCorruptDoesNotHideValid(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "recovery")
	store := &RecoveryStore{Dir: dir}
	id, err := store.Write("/projeto/arq.txt", "texto\n", Format{}, RecoveryOptions{})
	if err != nil {
		t.Fatal(err)
	}
	corrupt := filepath.Join(dir, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.json")
	if err := os.WriteFile(corrupt, []byte("{quebrado"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Arquivo estranho e temporário são ignorados, não são recuperação.
	if err := os.WriteFile(filepath.Join(dir, ".orbe-123.tmp"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	entries, err := store.List()
	if err == nil {
		t.Error("List com corrompido sem erro")
	}
	if len(entries) != 1 || entries[0].ID != id {
		t.Errorf("List = %v, want a entrada válida mesmo com corrompida ao lado", entries)
	}
}

func TestRecoveryMissingDir(t *testing.T) {
	store := &RecoveryStore{Dir: filepath.Join(t.TempDir(), "nao-existe")}
	if entries, err := store.List(); err != nil || len(entries) != 0 {
		t.Errorf("List sem pasta = %v, %v; want vazio sem erro", entries, err)
	}
	if removed, err := store.Prune(time.Now()); err != nil || removed != 0 {
		t.Errorf("Prune sem pasta = %d, %v; want 0 sem erro", removed, err)
	}
	if err := store.Delete("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"); err != nil {
		t.Errorf("Delete sem pasta = %v, want nil", err)
	}
}
