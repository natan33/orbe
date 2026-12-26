package command

import (
	"errors"
	"fmt"
	"testing"
)

// A tabela da SPEC (seção 5), linha a linha.
func TestDefinitionsTabelaDaSpec(t *testing.T) {
	quer := map[string]struct{ titulo, atalho string }{
		"file.open":              {"Abrir arquivo…", "Ctrl+P"},
		"palette.commands":       {"Paleta de comandos", "F1"},
		"key.leader":             {"Tecla líder", "Ctrl+K"},
		"file.save":              {"Salvar", "Ctrl+S"},
		"tab.new":                {"Nova aba", "Ctrl+N"},
		"tab.close":              {"Fechar aba", "Ctrl+W"},
		"tab.previous":           {"Aba anterior", "Ctrl+PgUp"},
		"tab.next":               {"Próxima aba", "Ctrl+PgDn"},
		"tab.list":               {"Lista de abas", "Ctrl+K T"},
		"tab.reopenClosed":       {"Reabrir aba fechada", "Ctrl+K R"},
		"edit.undo":              {"Desfazer", "Ctrl+Z"},
		"edit.redo":              {"Refazer", "Ctrl+Y"},
		"edit.copy":              {"Copiar", "Ctrl+C"},
		"edit.cut":               {"Recortar", "Ctrl+X"},
		"edit.paste":             {"Colar", "Ctrl+V"},
		"edit.find":              {"Buscar…", "Ctrl+F"},
		"edit.replace":           {"Substituir…", "Ctrl+H"},
		"edit.goToLine":          {"Ir para a linha…", "Ctrl+G"},
		"cursor.wordLeft":        {"Mover por palavra para a esquerda", "Ctrl+Left"},
		"cursor.wordRight":       {"Mover por palavra para a direita", "Ctrl+Right"},
		"cursor.selectWordLeft":  {"Selecionar palavra à esquerda", "Ctrl+Shift+Left"},
		"cursor.selectWordRight": {"Selecionar palavra à direita", "Ctrl+Shift+Right"},
		"edit.toggleLineComment": {"Comentar linha", "Ctrl+/"},
		"app.quit":               {"Sair", "Ctrl+Q"},
	}
	for n := 1; n <= 9; n++ {
		quer[fmt.Sprintf("tab.activate.%d", n)] = struct{ titulo, atalho string }{
			fmt.Sprintf("Ir para a aba %d", n), fmt.Sprintf("Alt+%d", n),
		}
	}

	defs := Definitions()
	if len(defs) != len(quer) {
		t.Fatalf("Definitions tem %d comandos, a tabela pede %d", len(defs), len(quer))
	}
	for _, def := range defs {
		esperado, ok := quer[def.ID]
		if !ok {
			t.Errorf("ID fora da tabela: %q", def.ID)
			continue
		}
		if def.Title != esperado.titulo || def.Shortcut != esperado.atalho {
			t.Errorf("%s: {%q, %q}, quer {%q, %q}",
				def.ID, def.Title, def.Shortcut, esperado.titulo, esperado.atalho)
		}
		if def.Run != nil {
			t.Errorf("%s: catálogo não tem comportamento, Run deveria ser nil", def.ID)
		}
	}
	// O catálogo inteiro registra sem duplicidade de ID ou atalho.
	if _, err := NewRegistry(defs...); err != nil {
		t.Fatalf("catálogo não registra: %v", err)
	}
}

func TestPaletaEscondeLiderEAltNumeros(t *testing.T) {
	r, err := NewRegistry(Definitions()...)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.All()) != 33 {
		t.Errorf("All: %d, quer 33", len(r.All()))
	}
	paleta := r.Palette()
	if len(paleta) != 23 {
		t.Errorf("Palette: %d, quer 23 (33 menos líder e Alt+1..9)", len(paleta))
	}
	for _, cmd := range paleta {
		if cmd.Hidden {
			t.Errorf("%s é Hidden e apareceu na paleta", cmd.ID)
		}
	}
	// Mas o teclado enxerga os escondidos.
	for _, atalho := range []string{"Ctrl+K", "Alt+1", "Alt+9"} {
		if _, ok := r.ByShortcut(atalho); !ok {
			t.Errorf("atalho %q não encontrado", atalho)
		}
	}
}

func TestRegisterValidacao(t *testing.T) {
	r, err := NewRegistry(Command{ID: "a.b", Title: "AB", Shortcut: "Ctrl+S"})
	if err != nil {
		t.Fatal(err)
	}
	casos := []struct {
		cmd  Command
		quer error
	}{
		{Command{ID: "a.b", Title: "Outro"}, ErrDuplicate},
		{Command{ID: "a.c", Title: "Outro", Shortcut: "ctrl+s"}, ErrDuplicate},
		{Command{ID: "", Title: "Sem ID"}, ErrInvalid},
		{Command{ID: "a.d", Title: ""}, ErrInvalid},
	}
	for _, c := range casos {
		if err := r.Register(c.cmd); !errors.Is(err, c.quer) {
			t.Errorf("Register(%+v): erro %v, quer %v", c.cmd, err, c.quer)
		}
	}
	// Sem atalho pode repetir: vários comandos só de paleta.
	if err := r.Register(Command{ID: "a.e", Title: "Só paleta"}); err != nil {
		t.Error(err)
	}
	if err := r.Register(Command{ID: "a.f", Title: "Só paleta 2"}); err != nil {
		t.Error(err)
	}
	// NewRegistry com duplicado não devolve registro pela metade.
	if r2, err := NewRegistry(
		Command{ID: "x", Title: "X"}, Command{ID: "x", Title: "X2"},
	); err == nil || r2 != nil {
		t.Errorf("NewRegistry duplicado: r=%v err=%v", r2, err)
	}
}

func TestExecuteEBind(t *testing.T) {
	r, err := NewRegistry(Definitions()...)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Execute("file.save"); !errors.Is(err, ErrNoHandler) {
		t.Errorf("sem Bind: %v, quer ErrNoHandler", err)
	}
	if err := r.Execute("nao.existe"); !errors.Is(err, ErrNotFound) {
		t.Errorf("ID desconhecido: %v, quer ErrNotFound", err)
	}
	if err := r.Bind("nao.existe", func() error { return nil }); !errors.Is(err, ErrNotFound) {
		t.Errorf("Bind desconhecido: %v, quer ErrNotFound", err)
	}

	salvou := false
	if err := r.Bind("file.save", func() error { salvou = true; return nil }); err != nil {
		t.Fatal(err)
	}
	if err := r.Execute("file.save"); err != nil || !salvou {
		t.Errorf("Execute: err=%v salvou=%v", err, salvou)
	}

	// Pelo atalho, sem diferenciar caixa nem espaços; sequência do líder também.
	salvou = false
	if err := r.ExecuteShortcut("ctrl + s"); err != nil || !salvou {
		t.Errorf("ExecuteShortcut ctrl + s: err=%v salvou=%v", err, salvou)
	}
	listou := false
	if err := r.Bind("tab.list", func() error { listou = true; return nil }); err != nil {
		t.Fatal(err)
	}
	if err := r.ExecuteShortcut("CTRL+K  t"); err != nil || !listou {
		t.Errorf("sequência do líder: err=%v listou=%v", err, listou)
	}
	if err := r.ExecuteShortcut("Ctrl+Alt+Z"); !errors.Is(err, ErrNotFound) {
		t.Errorf("atalho desconhecido: %v, quer ErrNotFound", err)
	}

	// Erro do Run volta como veio.
	erroRun := errors.New("disco cheio")
	if err := r.Bind("file.save", func() error { return erroRun }); err != nil {
		t.Fatal(err)
	}
	if err := r.Execute("file.save"); !errors.Is(err, erroRun) {
		t.Errorf("erro do Run: %v, quer %v", err, erroRun)
	}
}

func TestSearchPaleta(t *testing.T) {
	r, err := NewRegistry(Definitions()...)
	if err != nil {
		t.Fatal(err)
	}
	// Sem acento na busca encontra título com acento.
	got := r.Search("proxima")
	if len(got) == 0 || got[0].ID != "tab.next" {
		t.Errorf("Search(proxima): %v", ids(got))
	}
	got = r.Search("salvar")
	if len(got) == 0 || got[0].ID != "file.save" {
		t.Errorf("Search(salvar): %v", ids(got))
	}
	// Busca vazia: paleta inteira, na ordem do catálogo.
	got = r.Search("")
	if len(got) != len(r.Palette()) || got[0].ID != "file.open" {
		t.Errorf("Search vazia: %v", ids(got))
	}
	// Hidden não aparece nem buscando pelo título dele.
	for _, cmd := range r.Search("lider") {
		if cmd.ID == "key.leader" {
			t.Error("tecla líder apareceu na busca da paleta")
		}
	}
	if got := r.Search("xyzzy"); len(got) != 0 {
		t.Errorf("busca sem casamento: %v", ids(got))
	}
}

func TestNormalizarAtalho(t *testing.T) {
	casos := map[string]string{
		"Ctrl+S":          "ctrl+s",
		" ctrl + s ":      "ctrl+s",
		"CTRL+K  T":       "ctrl+k t",
		"F1":              "f1",
		"":                "",
		"Ctrl+Shift+Left": "ctrl+shift+left",
	}
	for in, quer := range casos {
		if got := NormalizarAtalho(in); got != quer {
			t.Errorf("NormalizarAtalho(%q) = %q, quer %q", in, got, quer)
		}
	}
}

func ids(cmds []Command) []string {
	out := make([]string, len(cmds))
	for i, cmd := range cmds {
		out[i] = cmd.ID
	}
	return out
}
