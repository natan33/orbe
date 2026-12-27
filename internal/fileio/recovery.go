package fileio

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"orbe/internal/safety"
)

// RecoveryMaxAge é o prazo de expiração das cópias de recuperação
// (SPEC.md, seção 7.9).
const RecoveryMaxAge = 30 * 24 * time.Hour

// RecoveryEntry é uma cópia de recuperação. Em List, Text vem vazio: listar
// não deve carregar o conteúdo de todos os buffers para a memória (nem para
// perto de um log). Load devolve a entrada completa.
type RecoveryEntry struct {
	ID           string
	OriginalPath string
	SavedAt      time.Time
	Format       Format
	Text         string
}

// RecoveryOptions reúne as decisões de quem grava a recuperação.
type RecoveryOptions struct {
	// AllowSensitive é o opt-in do usuário para arquivo sensível, que por
	// padrão não ganha cópia de recuperação (seção 7.3).
	AllowSensitive bool
	// ID reaproveita uma entrada existente, para a gravação periódica do
	// mesmo buffer atualizar o mesmo arquivo em vez de acumular cópias.
	ID string
	// SavedAt sobrescreve o instante gravado; zero significa agora.
	SavedAt time.Time
}

// RecoveryStore guarda cópias de recuperação numa pasta restrita ao usuário,
// uma por buffer sujo, com gravação atômica. O ritmo da seção 7.9 (2 s de
// pausa ou 30 s de digitação, só buffers sujos), oferecer
// comparar/restaurar/descartar ao iniciar e apagar ao salvar ou descartar
// são responsabilidades da interface; aqui ficam o formato e as defesas.
//
// O nome do arquivo é um ID aleatório, nunca o nome original, e o conteúdo
// vai em UTF-8 com o formato original ao lado, para restaurar sem perder
// encoding nem fim de linha.
type RecoveryStore struct {
	Dir string
}

// DefaultRecoveryDir devolve %LOCALAPPDATA%\Orbe\recovery no Windows (e o
// equivalente de cache do usuário nos demais sistemas, para os testes).
func DefaultRecoveryDir() (string, error) {
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		return filepath.Join(local, "Orbe", "recovery"), nil
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cache, "Orbe", "recovery"), nil
}

// NewRecoveryStore cria a store; dir vazio usa DefaultRecoveryDir.
func NewRecoveryStore(dir string) (*RecoveryStore, error) {
	if dir == "" {
		var err error
		dir, err = DefaultRecoveryDir()
		if err != nil {
			return nil, err
		}
	}
	return &RecoveryStore{Dir: dir}, nil
}

type recoveryFile struct {
	Version      int        `json:"version"`
	ID           string     `json:"id"`
	OriginalPath string     `json:"original_path"`
	SavedAt      time.Time  `json:"saved_at"`
	Encoding     Encoding   `json:"encoding"`
	LineEnding   LineEnding `json:"line_ending"`
	FinalNewline bool       `json:"final_newline"`
	Assumed      bool       `json:"assumed_windows1252,omitempty"`
	EncReadOnly  bool       `json:"encoding_read_only,omitempty"`
	Mismatch     bool       `json:"roundtrip_mismatch,omitempty"`
	Text         string     `json:"text"`
}

// Write grava (ou atualiza, com Options.ID) a cópia de recuperação e
// devolve o ID. Arquivo sensível sem opt-in é recusado com ErrSensitive e
// nada é gravado.
func (s *RecoveryStore) Write(originalPath, text string, format Format, opts RecoveryOptions) (string, error) {
	if safety.IsSensitive(originalPath) && !opts.AllowSensitive {
		return "", ErrSensitive
	}
	if !utf8.ValidString(text) {
		return "", fmt.Errorf("%w: texto do buffer não é UTF-8 válido", ErrInvalidEncoding)
	}
	if strings.IndexByte(text, 0) >= 0 {
		return "", ErrBinary
	}
	id := opts.ID
	if id != "" && !validRecoveryID(id) {
		return "", fmt.Errorf("%w: id de recuperação inválido", ErrInvalidEncoding)
	}
	if err := s.ensureDir(); err != nil {
		return "", err
	}
	if id == "" {
		var err error
		id, err = newRecoveryID()
		if err != nil {
			return "", err
		}
	}
	savedAt := opts.SavedAt
	if savedAt.IsZero() {
		savedAt = time.Now()
	}
	data, err := json.Marshal(recoveryFile{
		Version:      1,
		ID:           id,
		OriginalPath: originalPath,
		SavedAt:      savedAt.UTC(),
		Encoding:     format.Encoding,
		LineEnding:   format.LineEnding,
		FinalNewline: format.FinalNewline,
		Assumed:      format.AssumedWindows1252,
		EncReadOnly:  format.EncodingReadOnly,
		Mismatch:     format.RoundTripMismatch,
		Text:         text,
	})
	if err != nil {
		return "", err
	}
	dest := filepath.Join(s.Dir, id+".json")
	destInfo, statErr := os.Lstat(dest)
	exists := statErr == nil
	if statErr != nil && !os.IsNotExist(statErr) {
		return "", statErr
	}
	if err := atomicWrite(dest, data, 0o600, writeExpectation{exists: exists, info: destInfo}); err != nil {
		return "", err
	}
	return id, nil
}

// List devolve os metadados das cópias existentes, da mais recente para a
// mais antiga. Arquivo corrompido não esconde os demais: ele entra no erro
// devolvido (errors.Join) e as entradas válidas vêm mesmo assim.
func (s *RecoveryStore) List() ([]RecoveryEntry, error) {
	entries, err := s.readAll(false)
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].SavedAt.After(entries[j].SavedAt)
	})
	return entries, err
}

// Load devolve a entrada completa, com o texto. O ID é validado antes de
// virar caminho: ID vindo de sessão não pode escapar da pasta (seção 7.4).
func (s *RecoveryStore) Load(id string) (*RecoveryEntry, error) {
	path, err := s.entryPath(id)
	if err != nil {
		return nil, err
	}
	entry, err := readRecoveryFile(path)
	if err != nil {
		return nil, err
	}
	if entry.ID != id {
		return nil, fmt.Errorf("%w: id de recuperação não confere", ErrInvalidEncoding)
	}
	return entry, nil
}

// Delete apaga a cópia. Apagar o que já não existe não é erro: salvar ou
// descartar o buffer chama Delete sem precisar saber se havia cópia.
func (s *RecoveryStore) Delete(id string) error {
	if _, err := os.Stat(s.Dir); os.IsNotExist(err) {
		return nil
	}
	path, err := s.entryPath(id)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// Prune apaga as cópias mais velhas que RecoveryMaxAge e devolve quantas
// foram apagadas. Arquivo corrompido expira pela data de modificação, para
// não ficar para sempre ocupando a pasta.
func (s *RecoveryStore) Prune(now time.Time) (int, error) {
	dirEntries, err := os.ReadDir(s.Dir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	cutoff := now.Add(-RecoveryMaxAge)
	removed := 0
	var errs []error
	for _, de := range dirEntries {
		id, ok := recoveryIDFromName(de.Name())
		if !ok {
			continue
		}
		path := filepath.Join(s.Dir, de.Name())
		entry, err := readRecoveryFile(path)
		expired := false
		if err != nil {
			if info, statErr := de.Info(); statErr == nil && info.ModTime().Before(cutoff) {
				expired = true
			}
		} else if entry.SavedAt.Before(cutoff) {
			expired = true
		}
		if !expired {
			continue
		}
		if err := s.Delete(id); err != nil {
			errs = append(errs, err)
			continue
		}
		removed++
	}
	return removed, errors.Join(errs...)
}

func (s *RecoveryStore) ensureDir() error {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	// Aperta uma pasta que já existia com permissão larga. No Windows quem
	// restringe é a ACL de %LOCALAPPDATA%; Chmod ali só mexe no bit de
	// somente leitura, então a falha é ignorada de propósito.
	os.Chmod(s.Dir, 0o700)
	return nil
}

func (s *RecoveryStore) entryPath(id string) (string, error) {
	if !validRecoveryID(id) {
		return "", fmt.Errorf("%w: id de recuperação inválido", ErrInvalidEncoding)
	}
	// Defesa em profundidade além da validação do ID: o caminho final
	// precisa ficar dentro da pasta da store.
	return safety.CanonicalWithin(s.Dir, id+".json")
}

func (s *RecoveryStore) readAll(withText bool) ([]RecoveryEntry, error) {
	dirEntries, err := os.ReadDir(s.Dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var entries []RecoveryEntry
	var errs []error
	for _, de := range dirEntries {
		if _, ok := recoveryIDFromName(de.Name()); !ok {
			continue // temporário ou arquivo estranho: não é recuperação
		}
		entry, err := readRecoveryFile(filepath.Join(s.Dir, de.Name()))
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if !withText {
			entry.Text = ""
		}
		entries = append(entries, *entry)
	}
	return entries, errors.Join(errs...)
}

func readRecoveryFile(path string) (*RecoveryEntry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var stored recoveryFile
	if err := json.Unmarshal(data, &stored); err != nil {
		return nil, fmt.Errorf("fileio: cópia de recuperação corrompida: %w", err)
	}
	if stored.Version != 1 || !validRecoveryID(stored.ID) {
		return nil, fmt.Errorf("%w: cópia de recuperação em formato desconhecido", ErrInvalidEncoding)
	}
	return &RecoveryEntry{
		ID:           stored.ID,
		OriginalPath: stored.OriginalPath,
		SavedAt:      stored.SavedAt,
		Format: Format{
			Encoding:           stored.Encoding,
			LineEnding:         stored.LineEnding,
			FinalNewline:       stored.FinalNewline,
			AssumedWindows1252: stored.Assumed,
			EncodingReadOnly:   stored.EncReadOnly,
			RoundTripMismatch:  stored.Mismatch,
		},
		Text: stored.Text,
	}, nil
}

func newRecoveryID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw[:]), nil
}

func validRecoveryID(id string) bool {
	if len(id) != 32 {
		return false
	}
	for _, c := range id {
		if !('0' <= c && c <= '9' || 'a' <= c && c <= 'f') {
			return false
		}
	}
	return true
}

func recoveryIDFromName(name string) (string, bool) {
	id := strings.TrimSuffix(name, ".json")
	if id == name || !validRecoveryID(id) {
		return "", false
	}
	return id, true
}
