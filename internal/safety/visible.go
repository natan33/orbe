// Package safety reúne as defesas usadas por todo o Orbe (SPEC.md, seção 7).
package safety

import (
	"fmt"
	"strings"
	"unicode"
)

// Visible torna seguro exibir um texto não confiável em uma linha do terminal:
// controles (inclusive ESC), controles bidirecionais, caracteres invisíveis e
// bytes inválidos viram marcadores visíveis. Só afeta a exibição, nunca o
// arquivo. Tabs e quebras de linha devem ser tratados antes, pelo renderizador.
func Visible(s string) string {
	var b strings.Builder
	for _, r := range s {
		// Cf inclui bidi (Trojan Source), zero-width e BOM.
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
			fmt.Fprintf(&b, "<U+%04X>", r)
			continue
		}
		b.WriteRune(r) // byte inválido chega aqui como U+FFFD
	}
	return b.String()
}
