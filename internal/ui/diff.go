package ui

import "strings"

// Limites da versão anterior/diff: só em memória, nunca em disco.
// Acima disso não guardamos cópia (arquivo grande não dobra a RAM)
// e o diff não é calculado.
const (
	maxPrevBytes = 1 << 20 // 1 MiB
	maxDiffLines = 400     // linhas exibidas no overlay
	maxDiffLCS   = 1500    // linhas por lado para o LCS exato
	diffContext  = 2       // linhas de contexto ao redor de mudanças
)

// stashPrevFrom guarda em t a versão que estava aberta antes da
// recarga externa (old), para voltar/diff sem tocar no disco.
// Arquivo sensível fica fora: nenhuma cópia extra em memória.
func (t *Tab) stashPrevFrom(old *Tab) bool {
	if old == nil || old.Sensitive || t.Sensitive {
		return false
	}
	text := old.Buf.String()
	if len(text) > maxPrevBytes {
		return false
	}
	t.PrevText, t.HasPrev = text, true
	return true
}

// RestorePrev troca o conteúdo atual pela versão anterior guardada
// (e guarda a atual como anterior, então dá para voltar de novo).
// Não grava em disco: a aba fica suja até o usuário salvar.
func (t *Tab) RestorePrev() bool {
	if !t.HasPrev || t.Sensitive {
		return false
	}
	cur := t.Buf.String()
	if len(cur) > maxPrevBytes {
		return false
	}
	_ = t.Buf.Replace(0, len(cur), t.PrevText)
	t.PrevText = cur
	t.Cursor = min(t.Cursor, t.Buf.Len())
	t.Anchor, t.Extra = -1, nil
	return true
}

// diffLines devolve o diff linha a linha (prefixos " ", "-", "+")
// entre a versão anterior e a atual, com contexto limitado e teto
// de linhas exibidas. Sem mudanças, devolve nil.
func diffLines(oldText, newText string) []string {
	if oldText == newText {
		return nil
	}
	a := strings.Split(oldText, "\n")
	b := strings.Split(newText, "\n")
	var ops []diffOp
	if len(a) <= maxDiffLCS && len(b) <= maxDiffLCS {
		// LCS clássico; tamanhos limitados acima.
		dp := make([][]int, len(a)+1)
		for i := range dp {
			dp[i] = make([]int, len(b)+1)
		}
		for i := len(a) - 1; i >= 0; i-- {
			for j := len(b) - 1; j >= 0; j-- {
				if a[i] == b[j] {
					dp[i][j] = dp[i+1][j+1] + 1
				} else {
					dp[i][j] = max(dp[i+1][j], dp[i][j+1])
				}
			}
		}
		i, j := 0, 0
		for i < len(a) && j < len(b) {
			switch {
			case a[i] == b[j]:
				ops = append(ops, diffOp{' ', a[i]})
				i++
				j++
			case dp[i+1][j] >= dp[i][j+1]:
				ops = append(ops, diffOp{'-', a[i]})
				i++
			default:
				ops = append(ops, diffOp{'+', b[j]})
				j++
			}
		}
		for ; i < len(a); i++ {
			ops = append(ops, diffOp{'-', a[i]})
		}
		for ; j < len(b); j++ {
			ops = append(ops, diffOp{'+', b[j]})
		}
	} else {
		// Grande demais para LCS: apara prefixo/sufixo comuns e mostra
		// o bloco que mudou (sem fingir diff fino).
		p := 0
		for p < len(a) && p < len(b) && a[p] == b[p] {
			p++
		}
		s := 0
		for s < len(a)-p && s < len(b)-p && a[len(a)-1-s] == b[len(b)-1-s] {
			s++
		}
		for k := max(0, p-diffContext); k < p; k++ {
			ops = append(ops, diffOp{' ', a[k]})
		}
		for k := p; k < len(a)-s; k++ {
			ops = append(ops, diffOp{'-', a[k]})
		}
		for k := p; k < len(b)-s; k++ {
			ops = append(ops, diffOp{'+', b[k]})
		}
		for k := len(a) - s; k < min(len(a), len(a)-s+diffContext); k++ {
			ops = append(ops, diffOp{' ', a[k]})
		}
		return capDiff(ops)
	}
	// Mantém só contexto ao redor das mudanças.
	keep := make([]bool, len(ops))
	for i, o := range ops {
		if o.kind != ' ' {
			for k := max(0, i-diffContext); k <= min(len(ops)-1, i+diffContext); k++ {
				keep[k] = true
			}
		}
	}
	var out []diffOp
	gap := false
	for i, o := range ops {
		if keep[i] {
			if gap && len(out) > 0 {
				out = append(out, diffOp{' ', "…"})
			}
			gap = false
			out = append(out, o)
		} else {
			gap = true
		}
	}
	return capDiff(out)
}

type diffOp struct {
	kind byte
	text string
}

func capDiff(ops []diffOp) []string {
	var lines []string
	for _, o := range ops {
		if len(lines) >= maxDiffLines {
			lines = append(lines, "… (diff truncado)")
			break
		}
		lines = append(lines, string(o.kind)+" "+o.text)
	}
	return lines
}
