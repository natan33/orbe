// Package clipboard acessa o clipboard somente por ação explícita:
// copiar/recortar grava; Ctrl+V lê (Windows). OSC 52 é opt-in desligado
// por padrão (SPEC 7.6 revisada).
package clipboard

import (
	"encoding/base64"
	"errors"
	"io"
)

// MaxBytes limita uma cópia. OSC 52 viaja dentro da sequência do terminal;
// seleções gigantes são recusadas para o clipboard do sistema e ficam só
// no buffer interno do editor (fallback da interface).
const MaxBytes = 1 << 20

var ErrTooLarge = errors.New("clipboard: seleção acima de 1 MiB")
var ErrOSC52Disabled = errors.New("clipboard: OSC 52 desligado")
var ErrUnavailable = errors.New("clipboard: indisponível nesta plataforma")

// OSC52 escreve a sequência de gravação OSC 52 (nunca a de leitura "?").
// O conteúdo vai em base64, então ESC/controles da seleção não escapam
// para o terminal.
func OSC52(w io.Writer, text string) error {
	if len(text) > MaxBytes {
		return ErrTooLarge
	}
	seq := "\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte(text)) + "\x07"
	_, err := io.WriteString(w, seq)
	return err
}

// SetWithFallback tenta primary e, em erro, fallback. Separado para teste.
func SetWithFallback(text string, primary, fallback func(string) error) error {
	if len(text) > MaxBytes {
		return ErrTooLarge
	}
	if err := primary(text); err != nil {
		return fallback(text)
	}
	return nil
}
