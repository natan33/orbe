// Package fuzzy implementa a correspondência da paleta e do Ctrl+P
// (SPEC.md, seção 5.1): subsequência, sem diferenciar acentos nem
// maiúsculas, com bônus para início de palavra, nome do arquivo, trechos
// contíguos e itens recentes.
//
// O pacote é puro: recebe strings e devolve pontuação e posições. Quem
// indexa arquivos, guarda os recentes e desenha a caixa é a ui/command.
package fuzzy

import (
	"slices"
	"strings"
	"unicode"
)

// Pontuação. Os valores são relativos: só a ordem entre candidatos importa.
const (
	pontosPorLetra   = 10 // cada letra da busca que casa
	bonusInicioPalav = 15 // letra no início de uma palavra (ou camelCase)
	bonusContiguo    = 15 // letra colada na anterior que casou
	bonusNomeArquivo = 5  // letra dentro do nome do arquivo (após o último / ou \)
	bonusCaixaExata  = 1  // mesma caixa (maiúscula/minúscula) da busca
	penalidadeSalto  = 1  // por letra pulada entre dois casamentos (e antes do primeiro)
)

// Result é um candidato que casou com a busca.
type Result struct {
	// Index é a posição do candidato na lista de entrada.
	Index int
	// Score é a pontuação; maior é melhor. Inclui o Boost do candidato.
	Score int
	// Positions são os offsets em bytes, no candidato original, das letras
	// que casaram, para a ui destacar. Vazio quando a busca é vazia.
	Positions []int
}

// Candidate é um item pesquisável. Boost é somado à pontuação e serve para
// o bônus de itens recentes da SPEC (seção 5.1): quem chama decide a escala
// (por exemplo, 30 para o mais recente, 20, 10...). Boost não faz um item
// que não casa aparecer; só reordena os que casam.
type Candidate struct {
	Text  string
	Boost int
}

// Score pontua candidate contra query. ok é false quando query não é
// subsequência de candidate (ignorando acentos e caixa). Busca vazia casa
// com tudo, com pontuação 0.
//
// O casamento escolhido é o de maior pontuação (programação dinâmica), não
// o primeiro que aparece: em "ab" contra "aab", casa o segundo "a" com o
// "b", pelo bônus de trecho contíguo.
func Score(query, candidate string) (score int, positions []int, ok bool) {
	return pontuar(dobrar(query), candidate)
}

// workspace reaproveita os buffers entre candidatos de um mesmo Rank:
// a paleta roda a cada tecla sobre milhares de caminhos.
type workspace struct {
	c   []letra
	dp  []int
	pai []int
}

func pontuar(q []letra, candidate string) (score int, positions []int, ok bool) {
	return pontuarWS(q, candidate, &workspace{})
}

func pontuarWS(q []letra, candidate string, ws *workspace) (score int, positions []int, ok bool) {
	if len(q) == 0 {
		return 0, nil, true
	}
	// Rejeição rápida sem alocar: a maioria dos candidatos do índice não
	// casa, e a paleta roda a cada tecla.
	if !ehSubsequencia(q, candidate) {
		return 0, nil, false
	}
	c := dobrarCandidatoEm(ws.c[:0], candidate)
	ws.c = c

	// dp[i*len(c)+j]: melhor pontuação casando q[:i+1] com q[i] em c[j].
	// -infinito quando não casa. pai guarda o j anterior para reconstruir.
	const negInf = -1 << 30
	if cap(ws.dp) < len(q)*len(c) {
		ws.dp = make([]int, len(q)*len(c))
		ws.pai = make([]int, len(q)*len(c))
	}
	dp := ws.dp[:len(q)*len(c)]
	pai := ws.pai[:len(q)*len(c)]
	for i := range dp {
		dp[i] = negInf
		pai[i] = -1
	}
	for i, qr := range q {
		// Melhor transição de um k não contíguo, em O(1) por j:
		// dp[i-1][k] - (j-k-1) = (dp[i-1][k] + k) - j + 1, então basta o
		// máximo de dp[i-1][k]+k para k <= j-2 (prefixo varrido com j).
		prefixoVal, prefixoK := negInf, -1
		for j, cr := range c {
			if i > 0 {
				if k := j - 2; k >= i-1 {
					if v := dp[(i-1)*len(c)+k]; v != negInf && v+k >= prefixoVal {
						prefixoVal, prefixoK = v+k, k // empate: k mais perto
					}
				}
			}
			if qr.dobrado != cr.dobrado {
				continue
			}
			base := pontosPorLetra
			if cr.inicioPalavra {
				base += bonusInicioPalav
			}
			if cr.nomeArquivo {
				base += bonusNomeArquivo
			}
			if qr.original == cr.original {
				base += bonusCaixaExata
			}
			if i == 0 {
				dp[j] = base - j*penalidadeSalto
				continue
			}
			melhor, melhorK := negInf, -1
			if prefixoK >= 0 {
				melhor, melhorK = prefixoVal-j+1+base, prefixoK
			}
			if k := j - 1; k >= i-1 {
				if v := dp[(i-1)*len(c)+k]; v != negInf {
					// >= : no empate, prefere o trecho contíguo.
					if s := v + base + bonusContiguo; s >= melhor {
						melhor, melhorK = s, k
					}
				}
			}
			dp[i*len(c)+j] = melhor
			pai[i*len(c)+j] = melhorK
		}
	}

	melhor, melhorJ := negInf, -1
	for j := range c {
		if v := dp[(len(q)-1)*len(c)+j]; v > melhor {
			melhor, melhorJ = v, j
		}
	}
	if melhorJ < 0 {
		return 0, nil, false
	}
	positions = make([]int, len(q))
	for i, j := len(q)-1, melhorJ; i >= 0; i-- {
		positions[i] = c[j].offset
		j = pai[i*len(c)+j]
	}
	return melhor, positions, true
}

// ehSubsequencia confere, sem alocar, se q aparece em candidate na ordem
// (dobrando acento e caixa dos dois lados).
func ehSubsequencia(q []letra, candidate string) bool {
	i := 0
	for _, r := range candidate {
		if ehCombinante(r) {
			continue
		}
		if dobrarRune(r) == q[i].dobrado {
			i++
			if i == len(q) {
				return true
			}
		}
	}
	return false
}

// Rank ordena os candidatos que casam com query, do melhor para o pior.
// Empate mantém a ordem de entrada (é assim que "recentes primeiro" se
// preserva com busca vazia). Busca vazia devolve todos, na ordem dada.
func Rank(query string, candidates []string) []Result {
	cs := make([]Candidate, len(candidates))
	for i, text := range candidates {
		cs[i] = Candidate{Text: text}
	}
	return RankCandidates(query, cs)
}

// RankCandidates é Rank com Boost por candidato (itens recentes).
func RankCandidates(query string, candidates []Candidate) []Result {
	q := dobrar(query)
	ws := &workspace{}
	var out []Result
	for i, cand := range candidates {
		score, positions, ok := pontuarWS(q, cand.Text, ws)
		if !ok {
			continue
		}
		out = append(out, Result{Index: i, Score: score + cand.Boost, Positions: positions})
	}
	buscaVazia := len(q) == 0
	slices.SortStableFunc(out, func(a, b Result) int {
		if a.Score != b.Score {
			return b.Score - a.Score
		}
		if buscaVazia {
			return 0 // mantém a ordem de entrada (recentes primeiro)
		}
		// Desempate: candidato mais curto primeiro (busca mais específica).
		return len(candidates[a.Index].Text) - len(candidates[b.Index].Text)
	})
	return out
}

// letra é um rune já dobrado (minúsculo, sem acento) com sua origem.
type letra struct {
	dobrado       rune
	original      rune
	offset        int // offset em bytes no texto original
	inicioPalavra bool
	nomeArquivo   bool
}

func dobrar(s string) []letra {
	var out []letra
	for i, r := range s {
		if ehCombinante(r) {
			continue // acento solto (forma decomposta): o base já entrou
		}
		out = append(out, letra{dobrado: dobrarRune(r), original: r, offset: i})
	}
	return out
}

func dobrarCandidatoEm(buf []letra, s string) []letra {
	out := buf
	for i, r := range s {
		if ehCombinante(r) {
			continue
		}
		out = append(out, letra{dobrado: dobrarRune(r), original: r, offset: i})
	}
	// Nome do arquivo: tudo depois do último separador de caminho.
	inicioNome := 0
	if i := strings.LastIndexAny(s, `/\`); i >= 0 {
		inicioNome = i + 1
	}
	for i := range out {
		out[i].nomeArquivo = out[i].offset >= inicioNome
		if i == 0 {
			out[i].inicioPalavra = true
			continue
		}
		anterior := out[i-1].original
		atual := out[i].original
		switch {
		case ehSeparador(anterior):
			out[i].inicioPalavra = true
		case (ehMinusculaOuDigito(anterior)) && ehMaiuscula(atual):
			out[i].inicioPalavra = true // camelCase: o "A" de "abrirArquivo"
		}
	}
	return out
}

func ehSeparador(r rune) bool {
	switch r {
	case ' ', '\t', '/', '\\', '_', '-', '.', ':', ';', '(', ')', '[', ']', '{', '}', '\'', '"':
		return true
	}
	return false
}

// ehCombinante reconhece marcas combinantes (acentos soltos). Sem depender
// de golang.org/x/text: os intervalos principais bastam para o português e
// para os nomes de arquivo/comando que a paleta mostra.
func ehCombinante(r rune) bool {
	return (r >= 0x0300 && r <= 0x036F) || // Combining Diacritical Marks
		(r >= 0x1AB0 && r <= 0x1AFF) ||
		(r >= 0x1DC0 && r <= 0x1DFF) ||
		(r >= 0x20D0 && r <= 0x20FF) ||
		(r >= 0xFE20 && r <= 0xFE2F)
}

// dobrarRune passa para minúscula e tira o acento das letras latinas
// comuns. Não é normalização Unicode completa; cobre Latin-1 e os casos
// frequentes de Latin Extended-A. Rune desconhecido volta minúsculo.
func dobrarRune(r rune) rune {
	// Caminho rápido ASCII: é quase tudo num caminho de arquivo, e a
	// paleta roda a cada tecla sobre o índice inteiro.
	if r < 128 {
		if 'A' <= r && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}
	r = unicode.ToLower(r)
	switch r {
	case 'à', 'á', 'â', 'ã', 'ä', 'å', 'æ':
		return 'a'
	case 'ç':
		return 'c'
	case 'è', 'é', 'ê', 'ë':
		return 'e'
	case 'ì', 'í', 'î', 'ï':
		return 'i'
	case 'ñ':
		return 'n'
	case 'ò', 'ó', 'ô', 'õ', 'ö', 'ø', 'œ':
		return 'o'
	case 'ù', 'ú', 'û', 'ü':
		return 'u'
	case 'ý', 'ÿ':
		return 'y'
	}
	if sem, ok := semAcento[r]; ok {
		return sem
	}
	return r
}

var semAcento = map[rune]rune{
	'à': 'a', 'á': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a', 'å': 'a', 'æ': 'a', 'ā': 'a', 'ă': 'a', 'ą': 'a',
	'ç': 'c', 'ć': 'c', 'ĉ': 'c', 'ċ': 'c', 'č': 'c',
	'ď': 'd', 'đ': 'd', 'ð': 'd',
	'è': 'e', 'é': 'e', 'ê': 'e', 'ë': 'e', 'ē': 'e', 'ĕ': 'e', 'ė': 'e', 'ę': 'e', 'ě': 'e',
	'ĝ': 'g', 'ğ': 'g', 'ġ': 'g', 'ģ': 'g',
	'ĥ': 'h', 'ħ': 'h',
	'ì': 'i', 'í': 'i', 'î': 'i', 'ï': 'i', 'ĩ': 'i', 'ī': 'i', 'ĭ': 'i', 'į': 'i', 'ı': 'i',
	'ĵ': 'j',
	'ķ': 'k',
	'ĺ': 'l', 'ļ': 'l', 'ľ': 'l', 'ŀ': 'l', 'ł': 'l',
	'ñ': 'n', 'ń': 'n', 'ņ': 'n', 'ň': 'n',
	'ò': 'o', 'ó': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o', 'ø': 'o', 'ō': 'o', 'ŏ': 'o', 'ő': 'o', 'œ': 'o',
	'ŕ': 'r', 'ŗ': 'r', 'ř': 'r',
	'ś': 's', 'ŝ': 's', 'ş': 's', 'š': 's', 'ß': 's',
	'ţ': 't', 'ť': 't', 'ŧ': 't', 'þ': 't',
	'ù': 'u', 'ú': 'u', 'û': 'u', 'ü': 'u', 'ũ': 'u', 'ū': 'u', 'ŭ': 'u', 'ů': 'u', 'ű': 'u', 'ų': 'u',
	'ý': 'y', 'ÿ': 'y', 'ŷ': 'y',
	'ź': 'z', 'ż': 'z', 'ž': 'z',
}

func ehMinusculaOuDigito(r rune) bool {
	if r < 128 {
		return ('a' <= r && r <= 'z') || ('0' <= r && r <= '9')
	}
	return unicode.IsLower(r) || unicode.IsDigit(r)
}

func ehMaiuscula(r rune) bool {
	if r < 128 {
		return 'A' <= r && r <= 'Z'
	}
	return unicode.IsUpper(r)
}
