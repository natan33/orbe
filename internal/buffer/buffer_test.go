package buffer

import (
	"math/rand"
	"testing"
	"unicode/utf8"
)

func mustNew(t *testing.T, s string) *Buffer {
	t.Helper()
	b, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestEditUndoRedo(t *testing.T) {
	b := mustNew(t, "olá mundo")
	if err := b.Replace(0, len("olá"), "oi"); err != nil {
		t.Fatal(err)
	}
	if got := b.String(); got != "oi mundo" {
		t.Fatalf("got %q", got)
	}
	if !b.Undo() || b.String() != "olá mundo" {
		t.Fatalf("undo: %q", b.String())
	}
	if !b.Redo() || b.String() != "oi mundo" {
		t.Fatalf("redo: %q", b.String())
	}
}

func TestInvalid(t *testing.T) {
	b := mustNew(t, "ação")
	cases := []struct {
		name string
		err  error
		want error
	}{
		{"meio do rune", b.Insert(2, "x"), ErrUTF8},
		{"delete parcial", b.Delete(1, 1), ErrUTF8},
		{"negativo", b.Insert(-1, "x"), ErrRange},
		{"além do fim", b.Delete(0, 99), ErrRange},
		{"texto inválido", b.Insert(0, "\xff"), ErrUTF8},
	}
	for _, c := range cases {
		if c.err != c.want {
			t.Errorf("%s: got %v, want %v", c.name, c.err, c.want)
		}
	}
	if b.String() != "ação" || b.Dirty() {
		t.Error("erro não pode alterar o buffer")
	}
	if _, err := New("\xff"); err != ErrUTF8 {
		t.Error("New deve rejeitar UTF-8 inválido")
	}
}

func TestDirty(t *testing.T) {
	b := mustNew(t, "")
	b.Insert(0, "a")
	b.MarkSaved()
	b.Insert(1, "b")
	b.Undo()
	if b.Dirty() {
		t.Error("voltou ao estado salvo")
	}
	b.Undo()
	b.Insert(0, "z") // mesmo tamanho de histórico, conteúdo diferente
	if !b.Dirty() {
		t.Error("deveria estar sujo")
	}
}

// Compara milhares de edições aleatórias com uma string de referência.
func TestRandom(t *testing.T) {
	words := []string{"", "a", "ç", "\n", "🙂", "func ", "日本"}
	for seed := int64(0); seed < 50; seed++ {
		r := rand.New(rand.NewSource(seed))
		ref := "início\n"
		b := mustNew(t, ref)
		history := []string{ref}
		for i := 0; i < 200; i++ {
			var at []int
			for p := range ref {
				at = append(at, p)
			}
			at = append(at, len(ref))
			x := r.Intn(len(at))
			y := x + r.Intn(min(4, len(at)-x))
			s := words[r.Intn(len(words))]
			next := ref[:at[x]] + s + ref[at[y]:]
			if err := b.Replace(at[x], at[y]-at[x], s); err != nil {
				t.Fatal(seed, err)
			}
			if x != y || s != "" {
				history = append(history, next)
			}
			ref = next
			if b.String() != ref || b.Len() != len(ref) || !utf8.ValidString(ref) {
				t.Fatalf("seed %d passo %d: %q != %q", seed, i, b.String(), ref)
			}
		}
		for i := len(history) - 2; i >= 0; i-- {
			if !b.Undo() || b.String() != history[i] {
				t.Fatalf("seed %d: undo %d", seed, i)
			}
		}
		for _, want := range history[1:] {
			if !b.Redo() || b.String() != want {
				t.Fatalf("seed %d: redo", seed)
			}
		}
	}
}
