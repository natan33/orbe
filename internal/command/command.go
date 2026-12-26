// Package command é a fonte única de comandos e atalhos (SPEC.md, seções
// 5, 5.1 e 6): o teclado e a paleta leem daqui, para o atalho mostrado na
// paleta ser sempre o atalho que funciona.
//
// O catálogo (Definitions) traz ID, título e atalho de cada ação da tabela
// da seção 5, sem comportamento: quem executa é a ui, que liga suas funções
// com Bind ou registra os comandos já com Run. Este pacote não conhece a
// interface nem o buffer.
package command

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"orbe/internal/fuzzy"
)

// Command é uma ação do editor: {ID, Título, Atalho, Executar} da SPEC
// (seção 6).
type Command struct {
	// ID é estável e único, no formato "grupo.acao" (ex.: "file.save").
	// É a chave para executar, ligar comportamento e remapear atalhos;
	// nunca muda depois de publicado.
	ID string
	// Title é o texto mostrado na paleta, em português.
	Title string
	// Shortcut é o atalho na forma canônica ("Ctrl+S", "Ctrl+K T",
	// "Alt+1"). Vazio significa sem atalho.
	Shortcut string
	// Hidden tira o comando da paleta sem tirar do teclado: tecla líder e
	// Alt+1..9 são atalhos, não itens de paleta.
	Hidden bool
	// Run executa o comando. Pode ser nil no catálogo; Execute devolve
	// ErrNoHandler nesse caso.
	Run func() error
}

var (
	ErrNotFound  = errors.New("command: comando não encontrado")
	ErrNoHandler = errors.New("command: comando sem função ligada")
	ErrDuplicate = errors.New("command: ID ou atalho duplicado")
	ErrInvalid   = errors.New("command: comando inválido")
)

// Registry guarda os comandos registrados, na ordem de registro.
type Registry struct {
	porID     map[string]*Command
	porAtalho map[string]string // atalho normalizado -> ID
	ordem     []string          // IDs, na ordem de registro
}

// NewRegistry cria um registro já com os comandos dados. Devolve erro se
// algum for inválido ou duplicado, sem registrar nenhum pela metade: em
// caso de erro o Registry devolvido é nil.
func NewRegistry(cmds ...Command) (*Registry, error) {
	r := &Registry{
		porID:     make(map[string]*Command),
		porAtalho: make(map[string]string),
	}
	for _, cmd := range cmds {
		if err := r.Register(cmd); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// Register acrescenta um comando. ID e título são obrigatórios; ID e
// atalho (quando houver) precisam ser únicos. Atalho duplicado é erro, não
// substituição silenciosa: remapear é decisão explícita de quem chama.
func (r *Registry) Register(cmd Command) error {
	if strings.TrimSpace(cmd.ID) == "" || strings.TrimSpace(cmd.Title) == "" {
		return fmt.Errorf("%w: ID e título são obrigatórios (ID %q)", ErrInvalid, cmd.ID)
	}
	if _, existe := r.porID[cmd.ID]; existe {
		return fmt.Errorf("%w: ID %q", ErrDuplicate, cmd.ID)
	}
	atalho := NormalizarAtalho(cmd.Shortcut)
	if atalho != "" {
		if outro, existe := r.porAtalho[atalho]; existe {
			return fmt.Errorf("%w: atalho %q já é de %q", ErrDuplicate, cmd.Shortcut, outro)
		}
	}
	copia := cmd
	r.porID[cmd.ID] = &copia
	r.ordem = append(r.ordem, cmd.ID)
	if atalho != "" {
		r.porAtalho[atalho] = cmd.ID
	}
	return nil
}

// Bind liga a função de um comando já registrado (o caminho normal da ui:
// NewRegistry(Definitions()...) e depois Bind em cada ID que ela sabe
// executar). Ligar de novo substitui a função anterior.
func (r *Registry) Bind(id string, run func() error) error {
	cmd, ok := r.porID[id]
	if !ok {
		return fmt.Errorf("%w: %q", ErrNotFound, id)
	}
	cmd.Run = run
	return nil
}

// Get devolve o comando pelo ID.
func (r *Registry) Get(id string) (Command, bool) {
	cmd, ok := r.porID[id]
	if !ok {
		return Command{}, false
	}
	return *cmd, true
}

// ByShortcut devolve o comando de um atalho, sem diferenciar maiúsculas nem
// espaços ao redor do "+": "ctrl + s", "Ctrl+S" e "CTRL+S" são o mesmo.
// Sequências da tecla líder vêm como "Ctrl+K T".
func (r *Registry) ByShortcut(shortcut string) (Command, bool) {
	id, ok := r.porAtalho[NormalizarAtalho(shortcut)]
	if !ok {
		return Command{}, false
	}
	return r.Get(id)
}

// All devolve todos os comandos, na ordem de registro, incluindo os Hidden.
func (r *Registry) All() []Command {
	out := make([]Command, 0, len(r.ordem))
	for _, id := range r.ordem {
		out = append(out, *r.porID[id])
	}
	return out
}

// Palette devolve os comandos que aparecem na paleta (sem os Hidden), na
// ordem de registro.
func (r *Registry) Palette() []Command {
	var out []Command
	for _, cmd := range r.All() {
		if !cmd.Hidden {
			out = append(out, cmd)
		}
	}
	return out
}

// Execute roda o comando pelo ID. Erro do Run volta como veio, para a ui
// mostrar no rodapé (passando por safety.Visible, SPEC seção 7.7).
func (r *Registry) Execute(id string) error {
	cmd, ok := r.porID[id]
	if !ok {
		return fmt.Errorf("%w: %q", ErrNotFound, id)
	}
	if cmd.Run == nil {
		return fmt.Errorf("%w: %q", ErrNoHandler, id)
	}
	return cmd.Run()
}

// ExecuteShortcut é Execute pelo atalho, para o caminho do teclado.
func (r *Registry) ExecuteShortcut(shortcut string) error {
	cmd, ok := r.ByShortcut(shortcut)
	if !ok {
		return fmt.Errorf("%w: atalho %q", ErrNotFound, shortcut)
	}
	return r.Execute(cmd.ID)
}

// Search filtra a paleta pela busca fuzzy (SPEC, seção 5.1), casando com o
// título, sem diferenciar acentos: "proxima" encontra "Próxima aba". Busca
// vazia devolve a paleta inteira, na ordem de registro.
func (r *Registry) Search(query string) []Command {
	paleta := r.Palette()
	titulos := make([]string, len(paleta))
	for i, cmd := range paleta {
		titulos[i] = cmd.Title
	}
	resultados := fuzzy.Rank(query, titulos)
	out := make([]Command, 0, len(resultados))
	for _, res := range resultados {
		out = append(out, paleta[res.Index])
	}
	return out
}

// NormalizarAtalho põe um atalho na forma de comparação: minúsculas, sem
// espaços ao redor do "+" e com um espaço só entre as teclas de uma
// sequência ("Ctrl+K  T" -> "ctrl+k t").
func NormalizarAtalho(shortcut string) string {
	// Junta os pedaços que o espaço ao redor do "+" separou:
	// "ctrl + s", "ctrl+ s" e "ctrl +s" viram um pedaço só, mas o espaço
	// da sequência ("Ctrl+K T") continua separando.
	var partes []string
	for _, campo := range strings.Fields(shortcut) {
		campo = strings.ToLower(campo)
		if n := len(partes); n > 0 &&
			(campo == "+" || strings.HasPrefix(campo, "+") || strings.HasSuffix(partes[n-1], "+")) {
			partes[n-1] += campo
		} else {
			partes = append(partes, campo)
		}
	}
	return strings.Join(partes, " ")
}

// Definitions é o catálogo da tabela da SPEC (seção 5): IDs, títulos e
// atalhos, sem Run. A ordem é a da tabela e é a ordem inicial da paleta.
//
// Decisões de modelagem:
//   - A tecla líder (Ctrl+K) é um comando Hidden: ela abre a sequência, e
//     as sequências (Ctrl+K T, Ctrl+K R) são comandos próprios.
//   - Alt+1..9 são nove comandos Hidden (tab.activate.1..9), para o
//     teclado despachar cada um sem poluir a paleta com nove itens.
//   - "Mover por palavra" vira quatro comandos (esquerda/direita, com e
//     sem Shift), porque cada atalho precisa de um ID próprio.
//   - A paleta também abre com ">" dentro do Ctrl+P (SPEC, seção 5); isso
//     é comportamento da caixa de busca da ui, não um atalho.
func Definitions() []Command {
	defs := []Command{
		{ID: "file.open", Title: "Abrir arquivo…", Shortcut: "Ctrl+P"},
		{ID: "palette.commands", Title: "Paleta de comandos", Shortcut: "F1"},
		{ID: "key.leader", Title: "Tecla líder", Shortcut: "Ctrl+K", Hidden: true},
		{ID: "file.save", Title: "Salvar", Shortcut: "Ctrl+S"},
		{ID: "tab.new", Title: "Nova aba", Shortcut: "Ctrl+N"},
		{ID: "tab.close", Title: "Fechar aba", Shortcut: "Ctrl+W"},
		{ID: "tab.previous", Title: "Aba anterior", Shortcut: "Ctrl+PgUp"},
		{ID: "tab.next", Title: "Próxima aba", Shortcut: "Ctrl+PgDn"},
	}
	for n := 1; n <= 9; n++ {
		defs = append(defs, Command{
			ID:       fmt.Sprintf("tab.activate.%d", n),
			Title:    fmt.Sprintf("Ir para a aba %d", n),
			Shortcut: fmt.Sprintf("Alt+%d", n),
			Hidden:   true,
		})
	}
	defs = append(defs,
		Command{ID: "tab.list", Title: "Lista de abas", Shortcut: "Ctrl+K T"},
		Command{ID: "tab.reopenClosed", Title: "Reabrir aba fechada", Shortcut: "Ctrl+K R"},
		Command{ID: "edit.undo", Title: "Desfazer", Shortcut: "Ctrl+Z"},
		Command{ID: "edit.redo", Title: "Refazer", Shortcut: "Ctrl+Y"},
		Command{ID: "edit.copy", Title: "Copiar", Shortcut: "Ctrl+C"},
		Command{ID: "edit.cut", Title: "Recortar", Shortcut: "Ctrl+X"},
		Command{ID: "edit.paste", Title: "Colar", Shortcut: "Ctrl+V"},
		Command{ID: "edit.find", Title: "Buscar…", Shortcut: "Ctrl+F"},
		Command{ID: "edit.replace", Title: "Substituir…", Shortcut: "Ctrl+H"},
		Command{ID: "edit.goToLine", Title: "Ir para a linha…", Shortcut: "Ctrl+G"},
		Command{ID: "cursor.wordLeft", Title: "Mover por palavra para a esquerda", Shortcut: "Ctrl+Left"},
		Command{ID: "cursor.wordRight", Title: "Mover por palavra para a direita", Shortcut: "Ctrl+Right"},
		Command{ID: "cursor.selectWordLeft", Title: "Selecionar palavra à esquerda", Shortcut: "Ctrl+Shift+Left"},
		Command{ID: "cursor.selectWordRight", Title: "Selecionar palavra à direita", Shortcut: "Ctrl+Shift+Right"},
		Command{ID: "edit.toggleLineComment", Title: "Comentar linha", Shortcut: "Ctrl+/"},
		Command{ID: "app.quit", Title: "Sair", Shortcut: "Ctrl+Q"},
	)
	return defs
}

// IDs devolve os IDs do catálogo ordenados. Serve para testes e para a ui
// conferir, na inicialização, que ligou função para tudo que prometeu.
func IDs() []string {
	defs := Definitions()
	ids := make([]string, len(defs))
	for i, def := range defs {
		ids[i] = def.ID
	}
	sort.Strings(ids)
	return ids
}
