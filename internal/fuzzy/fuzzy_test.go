package fuzzy

import (
	"reflect"
	"strconv"
	"testing"
)

func TestScoreSubsequencia(t *testing.T) {
	if _, _, ok := Score("abc", "aXbXc"); !ok {
		t.Error("abc é subsequência de aXbXc")
	}
	if _, _, ok := Score("abc", "acb"); ok {
		t.Error("abc não é subsequência de acb (ordem importa)")
	}
	if _, _, ok := Score("abcd", "abc"); ok {
		t.Error("busca maior que o candidato não casa")
	}
	score, pos, ok := Score("", "qualquer")
	if !ok || score != 0 || pos != nil {
		t.Errorf("busca vazia: score=%d pos=%v ok=%v", score, pos, ok)
	}
}

func TestScoreSemAcentoNemCaixa(t *testing.T) {
	casos := []struct{ busca, candidato string }{
		{"acao", "ação"},
		{"AÇÃO", "acao"},
		{"proxima", "Próxima aba"},
		{"proxima", "Pro\u0301xima aba"}, // acento decomposto (combinante)
		{"funcao", "função"},
		{"c", "ç"},
	}
	for _, c := range casos {
		if _, _, ok := Score(c.busca, c.candidato); !ok {
			t.Errorf("Score(%q, %q) deveria casar", c.busca, c.candidato)
		}
	}
	// Posições são offsets em bytes no candidato original.
	_, pos, ok := Score("acao", "ação")
	if !ok || !reflect.DeepEqual(pos, []int{0, 1, 3, 5}) {
		t.Errorf("posições em %q: %v, quer [0 1 3 5]", "ação", pos)
	}
}

func TestScoreBonus(t *testing.T) {
	maior := func(busca, a, b string) {
		t.Helper()
		sa, _, oka := Score(busca, a)
		sb, _, okb := Score(busca, b)
		if !oka || !okb {
			t.Fatalf("Score(%q): %q ok=%v, %q ok=%v", busca, a, oka, b, okb)
		}
		if sa <= sb {
			t.Errorf("Score(%q, %q)=%d deveria passar Score(%q, %q)=%d", busca, a, sa, busca, b, sb)
		}
	}
	// Trecho contíguo ganha de trecho espalhado.
	maior("ab", "ab", "aXb")
	// Início de palavra ganha de meio de palavra.
	maior("fb", "foo_bar", "fxxbxx")
	// camelCase conta como início de palavra.
	maior("aa", "abrirArquivo", "abrirarquivo")
	// Nome do arquivo ganha de pasta com o mesmo nome.
	maior("main", "src/main.go", "main/x.go")
	// Caixa exata ganha de caixa trocada.
	maior("A", "A", "a")
	// Prefixo ganha de casamento no meio.
	maior("salv", "Salvar", "Arquivo salvo")
}

func TestScoreMelhorAlinhamento(t *testing.T) {
	// Não é guloso: em "aab", o melhor "ab" é o segundo a com o b
	// (contíguo), não o primeiro a.
	_, pos, ok := Score("ab", "aab")
	if !ok || !reflect.DeepEqual(pos, []int{1, 2}) {
		t.Errorf("posições: %v, quer [1 2]", pos)
	}
}

func TestRank(t *testing.T) {
	candidatos := []string{"internal/ui/main.go", "main.go", "README.md", "cmd/orbe/main.go"}
	got := Rank("main", candidatos)
	if len(got) != 3 {
		t.Fatalf("esperava 3 casamentos, veio %d: %v", len(got), got)
	}
	if candidatos[got[0].Index] != "main.go" {
		t.Errorf("primeiro deveria ser main.go, foi %q", candidatos[got[0].Index])
	}
	for _, r := range got {
		if len(r.Positions) != 4 {
			t.Errorf("%q: %d posições, quer 4", candidatos[r.Index], len(r.Positions))
		}
	}
	// Sem casamento, lista vazia.
	if got := Rank("xyz", candidatos); len(got) != 0 {
		t.Errorf("xyz não casa com nada: %v", got)
	}
}

func TestRankBuscaVaziaMantemOrdem(t *testing.T) {
	// Ordem de entrada é a ordem dos recentes; busca vazia não reordena.
	candidatos := []string{"zzz.go", "a.go", "meio.go"}
	got := Rank("", candidatos)
	if len(got) != 3 || got[0].Index != 0 || got[1].Index != 1 || got[2].Index != 2 {
		t.Errorf("busca vazia reordenou: %v", got)
	}
}

func TestRankBoostRecentes(t *testing.T) {
	// Mesmo casamento: o recente (Boost) vem primeiro.
	got := RankCandidates("main", []Candidate{
		{Text: "a/main.go"},
		{Text: "b/main.go", Boost: 30},
	})
	if len(got) != 2 || got[0].Index != 1 {
		t.Errorf("recente deveria vir primeiro: %v", got)
	}
	// Boost não ressuscita quem não casa.
	got = RankCandidates("main", []Candidate{
		{Text: "outro.go", Boost: 1000},
		{Text: "main.go"},
	})
	if len(got) != 1 || got[0].Index != 1 {
		t.Errorf("boost não pode criar casamento: %v", got)
	}
	// Com busca vazia, Boost ordena os recentes.
	got = RankCandidates("", []Candidate{
		{Text: "velho.go"},
		{Text: "novo.go", Boost: 30},
		{Text: "meio.go", Boost: 10},
	})
	if len(got) != 3 || got[0].Index != 1 || got[1].Index != 2 || got[2].Index != 0 {
		t.Errorf("recentes com busca vazia: %v", got)
	}
}

func TestRankDesempateMaisCurto(t *testing.T) {
	got := Rank("abc", []string{"abcd", "abc"})
	if len(got) != 2 || got[0].Index != 1 {
		t.Errorf("empate deveria pôr o mais curto primeiro: %v", got)
	}
}

// BenchmarkRank10kPaths: a paleta precisa responder a cada tecla sobre o
// índice de arquivos (SPEC, seção 5.1).
func BenchmarkRank10kPaths(b *testing.B) {
	paths := make([]string, 10000)
	for i := range paths {
		paths[i] = "internal/pacote/arquivo_" + strconv.Itoa(i) + ".go"
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Rank("arqgo", paths)
	}
}
