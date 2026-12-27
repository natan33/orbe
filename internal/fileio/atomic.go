package fileio

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"orbe/internal/safety"
)

// Ganchos para os testes de falha (SPEC.md, seção 7.8: em falha, manter o
// original e apagar o temporário). Não são API pública.
var (
	replaceFile  = platformReplace
	syncTempFile = func(f *os.File) error { return f.Sync() }
	// beforeReplace é gancho de injeção de falha: roda com o temporário
	// fechado, imediatamente antes da revalidação e da troca.
	beforeReplace = func() {}
)

// ReplacePartialError é a falha parcial do ReplaceFileW (1176/1177): o
// destino pode já não existir ou ter mudado de nome, e o conteúdo novo
// ficou no temporário. Ele é preservado e o caminho vai no erro para a
// interface mostrar (via safety.Visible) onde recuperar.
type ReplacePartialError struct {
	Code     uintptr
	TempPath string
	DestPath string
	Err      error
}

func (e *ReplacePartialError) Error() string {
	return fmt.Sprintf("fileio: ReplaceFileW falhou parcialmente (erro %d); conteudo novo preservado em %s", e.Code, e.TempPath)
}
func (e *ReplacePartialError) Unwrap() error { return e.Err }

func partialReplaceCode(err error) (uintptr, bool) {
	var errno syscall.Errno
	if errors.As(err, &errno) && (errno == 1176 || errno == 1177) {
		return uintptr(errno), true
	}
	return 0, false
}

// writeExpectation é o estado observado no início da gravação, revalidado
// imediatamente antes da troca: identidade, tamanho, data e pasta-pai
// resolvida (junction/symlink redirecionado aborta).
type writeExpectation struct {
	exists         bool
	info           os.FileInfo
	parentResolved string
}

// AtomicWriteFile grava data em path de forma atômica: temporário de nome
// aleatório com criação exclusiva na mesma pasta, escrita, flush e
// substituição (ReplaceFileW no Windows; rename nos demais). Em qualquer
// falha o arquivo original fica intacto, o temporário é apagado e o erro é
// devolvido — nunca há queda para sobrescrita direta.
//
// É a gravação de baixo nível: segue link simbólico até o destino (sem
// substituir o link) e preserva as permissões do arquivo existente, mas não
// faz as checagens de encoding, identidade, somente leitura ou hardlink.
// Para o arquivo do usuário, use Document.Save; esta função serve ao
// recovery e a arquivos do próprio Orbe.
func AtomicWriteFile(path string, data []byte) error {
	resolved, exists, info, err := resolveForWrite(path)
	if err != nil {
		return err
	}
	perm := os.FileMode(0o644)
	if exists {
		if info.IsDir() {
			return ErrIsDirectory
		}
		perm = info.Mode().Perm()
	}
	return atomicWrite(resolved, data, perm, writeExpectation{exists: exists, info: info})
}

// atomicWrite é o núcleo da seção 7.8. dest já deve estar resolvido (sem
// link simbólico no último componente) e ter passado por safety.CheckPath.
func atomicWrite(dest string, data []byte, perm os.FileMode, expect writeExpectation) error {
	dir := filepath.Dir(dest)
	if resolvedDir, err := filepath.EvalSymlinks(dir); err == nil {
		expect.parentResolved = resolvedDir
	}
	tmp, err := os.CreateTemp(dir, ".orbe-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	// Em falha, apaga o temporário; em sucesso ele já virou o destino.
	done := false
	defer func() {
		if !done {
			os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := applyPerm(tmp, perm); err != nil {
		tmp.Close()
		return err
	}
	if err := syncTempFile(tmp); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	beforeReplace()
	if err := revalidateBeforeReplace(dest, expect); err != nil {
		return err
	}
	if err := replaceFile(tmpName, dest, expect.exists); err != nil {
		if code, partial := partialReplaceCode(err); partial {
			done = true // preservar: pode ser a única cópia do conteúdo novo
			return &ReplacePartialError{Code: code, TempPath: tmpName, DestPath: dest, Err: err}
		}
		return fmt.Errorf("fileio: substituir arquivo: %w", err)
	}
	done = true
	// Melhor esforço: a substituição já é visível; sincronizar a pasta é
	// só durabilidade contra queda de energia, e falhar aqui não desfaz
	// a gravação nem deve fingir que ela não aconteceu.
	syncDir(dir)
	return nil
}

// resolveForWrite valida o caminho e resolve o link simbólico do último
// componente, para a gravação ir ao destino sem substituir o link
// (SPEC.md, seção 7.5). Link pendurado é recusado: criar o destino dele em
// silêncio poderia gravar fora da pasta que o usuário está vendo.
func resolveForWrite(path string) (resolved string, exists bool, info os.FileInfo, err error) {
	if err := safety.CheckPath(path); err != nil {
		return "", false, nil, err
	}
	linkInfo, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return path, false, nil, nil
		}
		return "", false, nil, err
	}
	if linkInfo.Mode()&os.ModeSymlink == 0 {
		return path, true, linkInfo, nil
	}
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", false, nil, fmt.Errorf("fileio: link simbólico sem destino válido: %w", err)
	}
	if err := safety.CheckPath(target); err != nil {
		return "", false, nil, err
	}
	targetInfo, err := os.Stat(target)
	if err != nil {
		return "", false, nil, err
	}
	return target, true, targetInfo, nil
}

// revalidateBeforeReplace confere, imediatamente antes da troca, que o
// destino continua sendo o mesmo arquivo (identidade/tamanho/data) e que
// a pasta-pai resolvida não mudou (junction/symlink redirecionado no meio
// da gravação). Divergência aborta sem trocar; o temporário é apagado
// pelo chamador, pois o original continua no lugar.
func revalidateBeforeReplace(dest string, expect writeExpectation) error {
	if expect.parentResolved != "" {
		current, err := filepath.EvalSymlinks(filepath.Dir(dest))
		if err != nil {
			return fmt.Errorf("%w: pasta-pai nao resolve mais", ErrChangedOnDisk)
		}
		same := current == expect.parentResolved
		if runtime.GOOS == "windows" {
			same = strings.EqualFold(current, expect.parentResolved)
		}
		if !same {
			return fmt.Errorf("%w: pasta-pai redirecionada", ErrChangedOnDisk)
		}
	}
	info, err := os.Stat(dest)
	if !expect.exists {
		if err == nil {
			return ErrChangedOnDisk // apareceu durante a gravação
		}
		if !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err != nil {
		return fmt.Errorf("%w: destino sumiu", ErrChangedOnDisk)
	}
	if expect.info != nil && (!os.SameFile(expect.info, info) ||
		info.Size() != expect.info.Size() ||
		!info.ModTime().Equal(expect.info.ModTime())) {
		return ErrChangedOnDisk
	}
	return nil
}
