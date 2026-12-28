package ui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"errors"
	"github.com/gdamore/tcell/v2"
	"orbe/internal/buffer"
	"orbe/internal/clipboard"
	"orbe/internal/command"
	"orbe/internal/config"
	"orbe/internal/fileio"
	"orbe/internal/fuzzy"
	"orbe/internal/safety"
	"orbe/internal/search"
	"orbe/internal/syntax"
)

var (
	colBg     = tcell.GetColor(syntax.ColorBackground)
	colCur    = tcell.GetColor(syntax.ColorCurrentLine)
	colFg     = tcell.GetColor(syntax.ColorForeground)
	colMuted  = tcell.GetColor(syntax.ColorComment)
	colPink   = tcell.GetColor(syntax.ColorPink)
	colPurple = tcell.GetColor(syntax.ColorPurple)
	colGreen  = tcell.GetColor(syntax.ColorGreen)
	colYellow = tcell.GetColor(syntax.ColorYellow)
	colRed    = tcell.GetColor(syntax.ColorRed)
)

type mode int

const (
	modeEdit mode = iota
	modePalette
	modeFiles
	modeFind
	modeReplace
	modeGoto
	modeConfirmClose
	modeConfirmQuit
	modeSaveAs
	modeRecovery
	modeConfirmSave
	modeSearchFiles
	modeSearchResults
	modeConfirmOpen
	modeDiff
	modeHelp
)

type App struct {
	ed        *Editor
	explorer  *Explorer
	screen    tcell.Screen
	root      string
	mode      mode
	input     string
	sel       int
	items     []string // palette ids ou arquivos
	labels    []string
	leader    bool
	leaderAt  time.Time
	focusEx   bool
	findQ     string
	clip      string
	quit      bool
	recovery  *fileio.RecoveryStore
	lastEdit  time.Time
	dragging  bool
	pasting   bool
	pasteWarn bool
	hl        syntax.Cache
	cfg       config.Config
	recList   []fileio.RecoveryEntry
	pendTab   *Tab
	pendOpts  fileio.Options
	pendKind  string
	pendPath  string
	pendLine  int
	pendEnc   fileio.Encoding
	elevated  bool
	keys      map[string]string
	flow      *flowGuard
	wait      bool // --wait: fechar a última aba encerra (GIT_EDITOR)
	tabScroll int  // primeira aba visível quando não cabem todas
	repFind   string
	repWith   string
	repField  int // 0 buscar, 1 substituir por
	lastClick time.Time
	clickPos  int
	clicks    int
	indexGen  int
	indexStop context.CancelFunc
	indexList []string
	indexing  bool
}

func OpenTab(path string, line int) (*Tab, error) { return openTab(path, line, nil) }

// OpenTabWithEncoding abre forçando o encoding (reabrir com encoding).
func OpenTabWithEncoding(path string, line int, enc fileio.Encoding) (*Tab, error) {
	return openTab(path, line, &enc)
}

func openTab(path string, line int, enc *fileio.Encoding) (*Tab, error) {
	var doc *fileio.Document
	var err error
	if enc != nil {
		doc, err = fileio.LoadWithEncoding(path, *enc)
	} else {
		doc, err = fileio.Load(path)
	}
	if err != nil {
		if os.IsNotExist(err) {
			doc, err = fileio.NewDocument(path, fileio.Format{})
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}
	b, err := buffer.New(doc.Text)
	if err != nil {
		return nil, err
	}
	t := &Tab{Path: path, Buf: b, Anchor: -1, Doc: doc, Sensitive: doc.Sensitive,
		Encoding: doc.Format.Encoding.String(), EOL: doc.Format.LineEnding.String(),
		Lang: string(syntax.Detect(path, doc.Text))}
	if line > 0 {
		t.GotoLine(line)
	}
	return t, nil
}
func NewTab() *Tab {
	b, _ := buffer.New("")
	doc, _ := fileio.NewDocument("", fileio.Format{})
	return &Tab{Buf: b, Anchor: -1, Doc: doc, Encoding: "UTF-8", EOL: "LF", Lang: "Texto"}
}

// reloadTab recarrega do disco no MESMO encoding da aba (mudança
// externa não troca a interpretação). Assumido continua assumido:
// recarregar não confirma encoding.
func reloadTab(t *Tab) (*Tab, error) {
	if t.Doc == nil {
		return OpenTab(t.Path, 0)
	}
	nt, err := OpenTabWithEncoding(t.Path, 0, t.Doc.Format.Encoding)
	if err != nil {
		return nil, err
	}
	if t.Doc.Format.AssumedWindows1252 {
		nt.Doc.Format.AssumedWindows1252 = true
		nt.Doc.Format.EncodingReadOnly = true
	}
	nt.FormatDirty = t.FormatDirty
	return nt, nil
}

// Options controla a sessão. Wait (--wait) é o modo GIT_EDITOR/EDITOR:
// o processo só retorna quando o usuário fecha tudo (Ctrl+Q ou fechar
// a última aba), para quem chamou ler o arquivo já salvo.
type Options struct {
	Wait bool
}

func Run(paths []string, lines []int) error { return RunWithOptions(paths, lines, Options{}) }

func RunWithOptions(paths []string, lines []int, opts Options) error {
	ed := &Editor{}
	root, _ := os.Getwd()
	for i, p := range paths {
		abs, _ := filepath.Abs(p)
		t, err := OpenTab(abs, lines[i])
		if err != nil {
			return err
		}
		ed.Add(t)
		if i == 0 {
			root = filepath.Dir(abs)
		}
	}
	if len(ed.Tabs) == 0 {
		ed.Add(NewTab())
	}
	scr, err := tcell.NewScreen()
	if err != nil {
		return err
	}
	if err := scr.Init(); err != nil {
		return err
	}
	defer scr.Fini()
	scr.EnableMouse()
	scr.EnablePaste()
	// Ctrl+S salva sempre: desliga XON/XOFF (Unix) ou o processed
	// input (Windows) enquanto o Orbe está aberto e restaura o modo
	// capturado ao sair (defer roda antes do Fini). Se o terminal não
	// permitir, avisa e F2 continua salvando.
	flow, flowErr := disableFlowControl()
	if flow != nil {
		defer flow.Restore()
	}
	a := &App{ed: ed, explorer: NewExplorer(root), screen: scr, root: root, lastEdit: time.Now(), cfg: config.Load(), elevated: processElevated(), flow: flow, wait: opts.Wait}
	if flowErr != nil {
		ed.Msg = "Ctrl+S pode ser consumido pelo terminal; F2 salva"
	}
	a.keys = remappedKeys(a.cfg.Keybindings)
	for _, t := range ed.Tabs {
		a.recordRecent(t)
	}
	if !a.cfg.IsTrusted(root) {
		msg := "pasta não confiável (restrito) · F1: Confiar nesta pasta"
		if ed.Msg != "" {
			msg += " · " + ed.Msg
		}
		ed.Msg = msg
	}
	if dir, err := fileio.DefaultRecoveryDir(); err == nil {
		a.recovery, _ = fileio.NewRecoveryStore(dir)
		if a.recovery != nil {
			_, _ = a.recovery.Prune(time.Now())
			// No --wait quem chamou (git) espera o arquivo, não um
			// prompt de recuperação de outra sessão: não bloquear.
			if list, _ := a.recovery.List(); len(list) > 0 && !a.wait {
				a.recList = list
				a.mode = modeRecovery
				a.refreshRecoveryLabels()
			}
		}
	}
	a.loop()
	return nil
}

func (a *App) loop() {
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	go func() {
		for range tick.C {
			a.screen.PostEvent(tcell.NewEventInterrupt(nil))
		}
	}()
	for !a.quit {
		a.draw()
		ev := a.screen.PollEvent()
		switch e := ev.(type) {
		case *tcell.EventResize:
			a.screen.Sync()
		case *tcell.EventInterrupt:
			if res, ok := e.Data().(indexResult); ok {
				a.applyIndex(res)
			}
			a.checkExternal()
			a.maybeRecovery()
		case *tcell.EventPaste:
			// bracketed paste: entre Start/End, teclas são texto colado,
			// nunca atalhos (SPEC 7.6).
			if e.Start() {
				a.pasting, a.pasteWarn = true, false
			} else {
				a.pasting = false
				if a.pasteWarn {
					a.ed.Msg = "⚠ colado original com controles/bidi (exibição neutralizada)"
				}
			}
		case *tcell.EventMouse:
			a.mouse(e)
		case *tcell.EventKey:
			a.key(e)
		}
	}
}

// pasteText insere o original (só CRLF/CR viram LF do buffer); controles/
// bidi ficam no texto e são neutralizados na exibição (safety.Visible).
// Devolve aviso se houver controle/bidi/invisível.
func pasteText(s string) (string, bool) {
	warn := false
	for _, r := range s {
		if (r < 0x20 && r != '\n' && r != '\t' && r != '\r') || (r >= 0x7f && r <= 0x9f) ||
			(r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) ||
			r == 0x200b || r == 0x200c || r == 0x200d || r == 0xfeff {
			warn = true
			break
		}
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return s, warn
}
func (a *App) insertPaste(raw string) {
	text, warn := pasteText(raw)
	a.ed.Cur().Insert(text)
	if warn {
		a.ed.Msg = "⚠ colado original com controles/bidi (exibição neutralizada)"
	}
}

func (a *App) copySelection(cut bool) {
	t := a.ed.Cur()
	sel := t.Selected()
	if sel == "" {
		return
	}
	err := clipboard.Set(sel, os.Stdout, a.cfg.OSC52)
	if err != nil {
		a.clip = sel
		if cut {
			// Recortar só apaga com sucesso no clipboard do sistema.
			a.ed.Msg = "⚠ recortar cancelado: clipboard do sistema recusou (texto mantido)"
			return
		}
		a.ed.Msg = "copiado só no Orbe (clipboard do sistema recusou)"
		return
	}
	a.clip = sel
	if t.Sensitive {
		a.ed.Msg = "⚠ seleção de arquivo sensível copiada"
	} else {
		a.ed.Msg = "copiado"
	}
	if cut {
		t.Backspace()
	}
}
func (a *App) pasteClipboard() {
	text, err := clipboard.Get()
	if errors.Is(err, clipboard.ErrTooLarge) {
		a.ed.Msg = "⚠ clipboard acima de 1 MiB: nada colado"
		return
	}
	if err != nil || text == "" {
		if a.clip != "" {
			a.insertPaste(a.clip)
		} else if err != nil {
			a.ed.Msg = "clipboard indisponível/vazio"
		}
		return
	}
	a.clip = text
	a.insertPaste(text)
}

// checkExternal: arquivo mudado por outro programa/agente. Sem edição
// local recarrega; com edição avisa e mantém (salvar pergunta depois).
func (a *App) checkExternal() {
	for i, t := range a.ed.Tabs {
		if t.Path == "" || t.Doc == nil || !t.Doc.ChangedOnDisk() {
			continue
		}
		info, err := os.Stat(t.Path)
		key := ""
		if err == nil {
			key = fmt.Sprintf("%d-%d", info.Size(), info.ModTime().UnixNano())
		}
		if key != "" && key == t.extWarned {
			continue
		}
		t.extWarned = key
		if t.Dirty() {
			t.ExtChanged = true
			a.ed.Msg = "⚠ " + safety.Visible(t.Title()) + " mudou fora; suas edições mantidas (salvar pergunta)"
			continue
		}
		if nt, err := reloadTab(t); err == nil {
			nt.Cursor = min(t.Cursor, nt.Buf.Len())
			nt.Scroll = t.Scroll
			kept := nt.stashPrevFrom(t)
			a.ed.Tabs[i] = nt
			a.ed.Msg = "recarregado: " + safety.Visible(nt.Title()) + " mudou fora"
			if kept {
				a.ed.Msg += " · F1: diff/voltar à versão anterior"
			}
		}
	}
}

// openPath confirma UNC ou destino fora da raiz (symlink) antes de abrir.
func (a *App) openPath(path string, line int) {
	need := safety.IsUNC(path)
	if !need {
		if resolved, err := filepath.EvalSymlinks(path); err == nil {
			if _, err := safety.CanonicalWithin(a.root, resolved); err != nil {
				need = true
			}
		}
	}
	if need {
		a.pendPath, a.pendLine, a.mode = path, line, modeConfirmOpen
		a.ed.Msg = safety.Visible(path)
		return
	}
	a.openPathNow(path, line)
}

// recordRecent guarda o arquivo nos recentes do Ctrl+P (config do
// usuário). Sensível fica fora; falha ao gravar não bloqueia abrir.
func (a *App) recordRecent(t *Tab) {
	if t == nil || t.Path == "" || t.Sensitive || safety.IsSensitive(t.Path) {
		return
	}
	_ = a.cfg.AddRecent(t.Path)
}

func (a *App) openPathNow(path string, line int) {
	if nt, err := OpenTab(path, line); err == nil {
		a.ed.Add(nt)
		a.recordRecent(nt)
		if line > 0 {
			a.ed.Cur().GotoLine(line)
		}
		a.focusEx = false
	} else {
		a.ed.Msg = safety.Visible(err.Error())
	}
}
func (a *App) maybeRecovery() {
	if a.recovery == nil || time.Since(a.lastEdit) < 2*time.Second {
		return
	}
	for _, t := range a.ed.Tabs {
		if t.Dirty() && !t.Sensitive && t.Path != "" {
			id, err := a.recovery.Write(t.Path, t.Buf.String(), t.Doc.Format, fileio.RecoveryOptions{ID: t.RecoveryID})
			if err == nil {
				t.RecoveryID = id
			}
		}
	}
	a.lastEdit = time.Now()
}

// discardRecovery apaga a cópia de recuperação da aba: descartar a
// edição (fechar aba suja / sair descartando) não pode deixar a cópia
// para reaparecer na próxima abertura (SPEC 7.9).
func (a *App) discardRecovery(t *Tab) {
	if a.recovery != nil && t != nil && t.RecoveryID != "" {
		_ = a.recovery.Delete(t.RecoveryID)
		t.RecoveryID = ""
	}
}

func (a *App) save(t *Tab) { a.saveOpts(t, fileio.Options{}) }
func (a *App) saveOpts(t *Tab, opts fileio.Options) {
	if t.Path == "" {
		a.mode = modeSaveAs
		a.input = ""
		return
	}
	err := t.Doc.Save(t.Buf.String(), opts)
	if err != nil {
		switch {
		case errors.Is(err, fileio.ErrChangedOnDisk) && !opts.AllowChanged:
			a.pendTab, a.pendOpts, a.pendKind = t, opts, "changed"
			a.mode = modeConfirmSave
			a.ed.Msg = "arquivo mudou no disco"
		case errors.Is(err, fileio.ErrReadOnly) && !opts.AllowReadOnly:
			a.pendTab, a.pendOpts, a.pendKind = t, opts, "readonly"
			a.mode = modeConfirmSave
		case errors.Is(err, fileio.ErrHardlink) && !opts.AllowHardlinkBreak:
			a.pendTab, a.pendOpts, a.pendKind = t, opts, "hardlink"
			a.mode = modeConfirmSave
		case errors.Is(err, fileio.ErrAssumedEncoding) && !opts.ConfirmAssumedEncoding:
			a.pendTab, a.pendOpts, a.pendKind = t, opts, "assumed"
			a.mode = modeConfirmSave
			a.ed.Msg = "Windows-1252 assumido: [C]onfirmar e salvar, ou F1 reabrir com outro encoding"
		case errors.Is(err, fileio.ErrEncodingReadOnly):
			a.ed.Msg = "encoding somente leitura (roundtrip não confere): F1 reabrir com encoding ou converter"
		case errors.Is(err, fileio.ErrUnrepresentable):
			a.pendTab, a.pendOpts, a.pendKind = t, opts, "encoding"
			a.mode = modeConfirmSave
		default:
			a.ed.Msg = "erro ao salvar: " + safety.Visible(err.Error())
		}
		return
	}
	t.Buf.MarkSaved()
	t.FormatDirty = false
	t.ExtChanged, t.extWarned = false, ""
	t.Encoding, t.EOL = t.Doc.Format.Encoding.String(), t.Doc.Format.LineEnding.String()
	if a.recovery != nil && t.RecoveryID != "" {
		_ = a.recovery.Delete(t.RecoveryID)
		t.RecoveryID = ""
	}
	a.ed.Msg = "salvo " + safety.Visible(t.Title())
	a.explorer.Refresh()
}
func (a *App) confirmSaveKey(r rune) {
	t, opts, kind := a.pendTab, a.pendOpts, a.pendKind
	a.mode = modeEdit
	if t == nil {
		return
	}
	switch kind {
	case "changed":
		if r == 's' || r == 'S' { // sobrescrever
			opts.AllowChanged = true
			a.saveOpts(t, opts)
		} else if r == 'r' || r == 'R' { // recarregar do disco
			if nt, err := reloadTab(t); err == nil {
				kept := nt.stashPrevFrom(t)
				for i, x := range a.ed.Tabs {
					if x == t {
						a.ed.Tabs[i] = nt
						a.ed.Active = i
					}
				}
				a.ed.Msg = "recarregado do disco (edições descartadas)"
				if kept {
					a.ed.Msg += " · F1: diff/voltar à versão anterior"
				}
			} else {
				a.ed.Msg = safety.Visible(err.Error())
			}
		}
	case "readonly":
		if r == 's' || r == 'S' {
			opts.AllowReadOnly = true
			a.saveOpts(t, opts)
		}
	case "hardlink":
		if r == 's' || r == 'S' {
			opts.AllowHardlinkBreak = true
			a.saveOpts(t, opts)
		}
	case "encoding":
		if r == 'u' || r == 'U' { // salvar como UTF-8 (conversão explícita)
			t.Doc.ConvertEncoding(fileio.EncodingUTF8)
			t.FormatDirty = true
			a.saveOpts(t, opts)
		}
	case "assumed":
		if r == 'c' || r == 'C' {
			opts.ConfirmAssumedEncoding = true
			a.saveOpts(t, opts)
		}
	case "reopen-encoding":
		if r == 'd' || r == 'D' { // descartar edições e reabrir
			a.reopenEncoding(t, a.pendEnc)
		}
	}
	a.pendTab = nil
}

func (a *App) saveAll() {
	for _, t := range a.ed.Tabs {
		if t.Dirty() && t.Path != "" {
			a.save(t)
		}
	}
}

func extraCommands() []command.Command {
	cmds := []command.Command{
		{ID: "app.help", Title: "Ajuda: atalhos"},
		{ID: "file.saveAll", Title: "Salvar tudo", Shortcut: "Ctrl+K S"},
		{ID: "view.explorer", Title: "Mostrar/ocultar explorer", Shortcut: "Ctrl+B"},
		{ID: "terminal.open", Title: "Terminal: abrir PowerShell", Shortcut: "Ctrl+`"},
		{ID: "edit.selectAll", Title: "Selecionar tudo", Shortcut: "Ctrl+A"},
		{ID: "edit.duplicateLine", Title: "Duplicar linha", Shortcut: "Shift+Alt+Down"},
		{ID: "edit.moveLineUp", Title: "Mover linha para cima", Shortcut: "Alt+Up"},
		{ID: "edit.moveLineDown", Title: "Mover linha para baixo", Shortcut: "Alt+Down"},
		{ID: "tab.closeOthers", Title: "Fechar outras abas"},
		{ID: "file.reveal", Title: "Explorer: revelar arquivo atual"},
		{ID: "search.files", Title: "Buscar nos arquivos…", Shortcut: "Ctrl+Shift+F"},
		{ID: "trust.folder", Title: "Confiar nesta pasta"},
		{ID: "edit.addNextOccurrence", Title: "Multicursor: próxima ocorrência", Shortcut: "Ctrl+D"},
		{ID: "file.diffPrevious", Title: "Diff: versão anterior × atual (mudança externa)"},
		{ID: "file.restorePrevious", Title: "Voltar à versão anterior (mudança externa)"},
	}
	for _, enc := range fileio.AllEncodings() {
		cmds = append(cmds,
			command.Command{ID: fmt.Sprintf("file.reopenEncoding.%d", int(enc)),
				Title: "Reabrir com encoding: " + enc.String()},
			command.Command{ID: fmt.Sprintf("file.convertEncoding.%d", int(enc)),
				Title: "Converter encoding para: " + enc.String() + " (grava ao salvar)"})
	}
	return cmds
}

// reopenEncoding relê o arquivo do disco interpretando no encoding
// escolhido. Edições pendentes já foram confirmadas por quem chama.
func (a *App) reopenEncoding(t *Tab, enc fileio.Encoding) {
	if t.Path == "" {
		a.ed.Msg = "aba sem arquivo: nada para reabrir"
		return
	}
	nt, err := OpenTabWithEncoding(t.Path, 0, enc)
	if err != nil {
		a.ed.Msg = "reabrir como " + enc.String() + ": " + safety.Visible(err.Error())
		return
	}
	nt.Cursor = min(t.Cursor, nt.Buf.Len())
	nt.Scroll = t.Scroll
	kept := nt.stashPrevFrom(t)
	for i, x := range a.ed.Tabs {
		if x == t {
			a.ed.Tabs[i] = nt
			a.ed.Active = i
		}
	}
	a.ed.Msg = "reaberto como " + enc.String()
	if nt.Doc.Format.RoundTripMismatch {
		a.ed.Msg += " (somente leitura: roundtrip não confere)"
	}
	if kept {
		a.ed.Msg += " · F1: diff/voltar à versão anterior"
	}
}

// showDiff mostra anterior × atual no overlay (somente leitura).
// Sensível fica fora e há teto de tamanho (ver diff.go).
func (a *App) showDiff(t *Tab) {
	if t.Sensitive {
		a.ed.Msg = "diff indisponível para arquivo sensível"
		return
	}
	if !t.HasPrev {
		a.ed.Msg = "sem versão anterior guardada (sem recarga externa, sensível ou >1 MiB)"
		return
	}
	if t.Buf.Len() > maxPrevBytes {
		a.ed.Msg = "diff indisponível: arquivo atual acima de 1 MiB"
		return
	}
	lines := diffLines(t.PrevText, t.Buf.String())
	if len(lines) == 0 {
		a.ed.Msg = "sem diferença para a versão anterior"
		return
	}
	a.items, a.labels, a.sel = nil, lines, 0
	a.mode = modeDiff
}

type indexResult struct {
	gen   int
	files []string
}

func (a *App) openPalette(files bool) {
	a.input = ""
	a.sel = 0
	if files {
		a.mode = modeFiles
		a.startIndex()
	} else {
		a.mode = modePalette
		a.cancelIndex()
	}
	a.refreshItems()
}

// startIndex varre a pasta em segundo plano: digitar no Ctrl+P não
// trava em pasta grande. Nova abertura cancela a varredura anterior.
func (a *App) startIndex() {
	a.cancelIndex()
	a.indexGen++
	gen := a.indexGen
	ctx, stop := context.WithCancel(context.Background())
	a.indexStop, a.indexList, a.indexing = stop, nil, true
	root, scr := a.root, a.screen
	go func() {
		files := search.ListFilesContext(ctx, root)
		if scr != nil {
			scr.PostEvent(tcell.NewEventInterrupt(indexResult{gen, files}))
		}
	}()
}

func (a *App) cancelIndex() {
	if a.indexStop != nil {
		a.indexStop()
		a.indexStop = nil
	}
	a.indexing = false
}

// applyIndex aceita só o resultado da varredura mais recente.
func (a *App) applyIndex(res indexResult) {
	if res.gen != a.indexGen {
		return
	}
	a.indexList, a.indexing = res.files, false
	if a.mode == modeFiles {
		a.refreshItems()
	}
}
func (a *App) refreshItems() {
	a.items, a.labels = nil, nil
	if a.mode == modeFiles {
		type cand struct {
			abs, label string
			boost      int
		}
		var list []cand
		seen := map[string]int{}
		add := func(abs, label string, boost int) {
			key := abs
			if runtime.GOOS == "windows" {
				key = strings.ToLower(key)
			}
			if i, ok := seen[key]; ok {
				if boost > list[i].boost {
					list[i].boost = boost
					list[i].label = label
				}
				return
			}
			seen[key] = len(list)
			list = append(list, cand{abs, label, boost})
		}
		// Recentes primeiro (boost decrescente), sem sensíveis e só
		// os que ainda existem.
		for i, rec := range a.cfg.RecentFiles {
			if safety.IsSensitive(rec) {
				continue
			}
			if info, err := os.Stat(rec); err != nil || !info.Mode().IsRegular() {
				continue
			}
			label := rec
			if rel, err := filepath.Rel(a.root, rec); err == nil && !strings.HasPrefix(rel, "..") {
				label = filepath.ToSlash(rel)
			}
			add(rec, "↺ "+label, 300-i*10)
		}
		for _, rel := range a.indexList {
			add(filepath.Join(a.root, filepath.FromSlash(rel)), rel, 0)
		}
		var cands []fuzzy.Candidate
		for _, c := range list {
			cands = append(cands, fuzzy.Candidate{Text: c.label, Boost: c.boost})
		}
		for _, r := range fuzzy.RankCandidates(a.input, cands) {
			c := list[r.Index]
			a.items = append(a.items, c.abs)
			a.labels = append(a.labels, Icon(c.abs, false)+" "+c.label)
			if len(a.items) >= 50 {
				break
			}
		}
		return
	}
	defs := append(command.Definitions(), extraCommands()...)
	// Ajuda primeiro na paleta vazia: quem abriu F1 sem saber o que
	// procurar vê os atalhos antes de qualquer comando.
	for i, d := range defs {
		if d.ID == "app.help" && i > 0 {
			copy(defs[1:i+1], defs[:i])
			defs[0] = d
			break
		}
	}
	var cands []fuzzy.Candidate
	byTitle := map[string]command.Command{}
	for _, d := range defs {
		if d.Hidden {
			continue
		}
		cands = append(cands, fuzzy.Candidate{Text: d.Title})
		byTitle[d.Title] = d
	}
	for _, r := range fuzzy.RankCandidates(a.input, cands) {
		d := byTitle[cands[r.Index].Text]
		a.items = append(a.items, d.ID)
		lbl := d.Title
		shortcut := d.Shortcut
		for spec, id := range a.keys {
			if id == d.ID {
				shortcut = spec
			}
		}
		if shortcut != "" {
			lbl += "  [" + shortcut + "]"
		}
		a.labels = append(a.labels, lbl)
	}
}
func (a *App) exec(id string) {
	t := a.ed.Cur()
	switch id {
	case "file.open":
		a.openPalette(true)
	case "palette.commands":
		a.openPalette(false)
	case "app.help":
		a.showHelp()
	case "file.save":
		a.save(t)
	case "file.saveAll":
		a.saveAll()
	case "tab.new":
		a.ed.Add(NewTab())
	case "tab.close":
		a.closeTab(a.ed.Active)
	case "tab.closeOthers":
		for i := len(a.ed.Tabs) - 1; i >= 0; i-- {
			if i != a.ed.Active && !a.ed.Tabs[i].Dirty() {
				a.ed.Close(i)
			}
		}
	case "tab.previous":
		a.ed.Next(-1)
	case "tab.next":
		a.ed.Next(1)
	case "tab.list":
		a.openPalette(false)
		a.input = "aba"
		a.refreshItems()
	case "tab.reopenClosed":
		if n := len(a.ed.Closed); n > 0 {
			p := a.ed.Closed[n-1]
			a.ed.Closed = a.ed.Closed[:n-1]
			a.openPath(p, 0)
		}
	case "edit.undo":
		t.Buf.Undo()
		t.Cursor = min(t.Cursor, t.Buf.Len())
	case "edit.redo":
		t.Buf.Redo()
		t.Cursor = min(t.Cursor, t.Buf.Len())
	case "edit.copy":
		a.copySelection(false)
	case "edit.cut":
		a.copySelection(true)
	case "edit.paste":
		a.pasteClipboard()
	case "edit.addNextOccurrence":
		if !t.AddNextOccurrence() {
			a.ed.Msg = "sem próxima ocorrência"
		}
	case "edit.selectAll":
		t.Anchor = 0
		t.Cursor = t.Buf.Len()
	case "file.diffPrevious":
		a.showDiff(t)
	case "file.restorePrevious":
		if t.RestorePrev() {
			a.ed.Msg = "versão anterior restaurada em memória (não salvo)"
		} else {
			a.ed.Msg = "sem versão anterior guardada (sensível/grande ou sem recarga externa)"
		}
	case "trust.folder":
		if err := a.cfg.Trust(a.root); err != nil {
			a.ed.Msg = "erro ao confiar: " + safety.Visible(err.Error())
		} else {
			a.ed.Msg = "pasta confiável: " + safety.Visible(a.root)
		}
	case "search.files":
		a.mode, a.input, a.sel = modeSearchFiles, "", 0
	case "edit.find":
		a.mode, a.input = modeFind, a.findQ
	case "edit.replace":
		a.mode, a.repField = modeReplace, 0
		a.repFind = t.Selected()
		if a.repFind == "" || strings.Contains(a.repFind, "\n") {
			a.repFind = a.findQ
		}
		a.repWith = ""
		a.input = a.repFind
	case "edit.goToLine":
		a.mode, a.input = modeGoto, ""
	case "edit.toggleLineComment":
		t.Comment()
	case "cursor.wordLeft":
		t.WordMove(-1, false)
	case "cursor.wordRight":
		t.WordMove(1, false)
	case "cursor.selectWordLeft":
		t.WordMove(-1, true)
	case "cursor.selectWordRight":
		t.WordMove(1, true)
	case "view.explorer":
		a.explorer.Open = !a.explorer.Open
		a.focusEx = a.explorer.Open
	case "file.reveal":
		a.explorer.Open, a.focusEx = true, true
	case "terminal.open":
		a.openTerminal()
	case "edit.duplicateLine":
		t.DuplicateLine()
	case "edit.moveLineUp", "edit.moveLineDown":
		a.moveLine(id == "edit.moveLineDown")
	case "app.quit":
		a.quitAsk()
	default:
		if strings.HasPrefix(id, "file.reopenEncoding.") || strings.HasPrefix(id, "file.convertEncoding.") {
			n, _ := strconv.Atoi(id[strings.LastIndex(id, ".")+1:])
			enc := fileio.Encoding(n)
			if strings.HasPrefix(id, "file.convertEncoding.") {
				t.Doc.ConvertEncoding(enc)
				t.FormatDirty = true
				t.Encoding = enc.String()
				a.ed.Msg = "encoding convertido para " + enc.String() + " (grava ao salvar; EOL preservado)"
			} else if t.Dirty() {
				a.pendTab, a.pendKind, a.pendEnc = t, "reopen-encoding", enc
				a.mode = modeConfirmSave
				a.ed.Msg = "reabrir como " + enc.String() + " descarta edições: [D]escartar · Esc cancela"
			} else {
				a.reopenEncoding(t, enc)
			}
		} else if strings.HasPrefix(id, "tab.activate.") {
			n, _ := strconv.Atoi(strings.TrimPrefix(id, "tab.activate."))
			if n >= 1 && n <= len(a.ed.Tabs) {
				a.ed.Active = n - 1
			}
		}
	}
	a.lastEdit = time.Now()
}
func (a *App) moveLine(down bool) {
	t := a.ed.Cur()
	lines := t.Lines()
	line, col := t.LineCol()
	other := line - 1
	if down {
		other = line + 1
	}
	if other < 0 || other >= len(lines) {
		return
	}
	lines[line], lines[other] = lines[other], lines[line]
	s := t.Buf.String()
	_ = t.Buf.Replace(0, len(s), strings.Join(lines, "\n"))
	t.Cursor = t.offset(other, col)
}

// afterClose: sem abas, o editor normal abre uma vazia; no --wait
// encerra e devolve o controle a quem chamou (git lê o arquivo salvo).
func (a *App) afterClose() {
	if len(a.ed.Tabs) > 0 {
		return
	}
	if a.wait {
		a.quit = true
		return
	}
	a.ed.Add(NewTab())
}

func (a *App) closeTab(i int) {
	if a.ed.Tabs[i].Dirty() {
		a.ed.Active = i
		a.mode = modeConfirmClose
		return
	}
	a.ed.Close(i)
	a.afterClose()
}
func (a *App) anyDirty() bool {
	for _, t := range a.ed.Tabs {
		if t.Dirty() {
			return true
		}
	}
	return false
}

func (a *App) quitAsk() {
	for _, t := range a.ed.Tabs {
		if t.Dirty() {
			a.mode = modeConfirmQuit
			return
		}
	}
	a.quit = true
}
func (a *App) openTerminal() {
	// MVP: suspende a tela e abre o shell do sistema no diretório atual.
	// Restaura o controle de fluxo para o shell e desliga de novo ao
	// voltar, para Ctrl+S continuar salvando no editor.
	_ = a.flow.Restore()
	a.screen.Suspend()
	dir := a.root
	if t := a.ed.Cur(); t.Path != "" {
		dir = filepath.Dir(t.Path)
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		name := "powershell.exe"
		if p, err := exec.LookPath("pwsh.exe"); err == nil {
			name = p
		}
		cmd = exec.Command(name, "-NoLogo")
	} else {
		sh := os.Getenv("SHELL")
		if sh == "" {
			sh = "/bin/sh"
		}
		cmd = exec.Command(sh)
	}
	cmd.Dir = dir
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	_ = cmd.Run()
	a.screen.Resume()
	_ = a.flow.Disable()
	a.screen.Sync()
}

func (a *App) key(e *tcell.EventKey) {
	if a.pasting {
		t := a.ed.Cur()
		switch e.Key() {
		case tcell.KeyEnter:
			t.Insert("\n")
		case tcell.KeyTab:
			t.Insert("\t")
		case tcell.KeyRune:
			_, warn := pasteText(string(e.Rune()))
			a.pasteWarn = a.pasteWarn || warn
			t.Insert(string(e.Rune()))
		default:
			a.pasteWarn = true // controle sem rune: não inserível, avisa
		}
		a.lastEdit = time.Now()
		return
	}
	if a.mode != modeEdit {
		a.keyOverlay(e)
		return
	}
	if a.leader {
		a.leader = false
		if time.Since(a.leaderAt) < 2*time.Second {
			if id, ok := leaderCommand(e.Rune()); ok {
				a.exec(id)
				return
			}
		}
		if e.Key() == tcell.KeyEsc {
			return
		}
	}
	t := a.ed.Cur()
	mods := e.Modifiers()
	ctrl := mods&tcell.ModCtrl != 0
	alt := mods&tcell.ModAlt != 0
	shift := mods&tcell.ModShift != 0
	if a.focusEx {
		switch e.Key() {
		case tcell.KeyUp:
			a.explorer.Move(-1)
			return
		case tcell.KeyDown:
			a.explorer.Move(1)
			return
		case tcell.KeyEnter:
			if p := a.explorer.Toggle(); p != "" {
				a.openPath(p, 0)
			}
			return
		case tcell.KeyEsc, tcell.KeyTab:
			a.focusEx = false
			return
		}
		if !(ctrl && e.Rune() == 'b') {
			// demais atalhos seguem abaixo
		}
	}
	if id, ok := a.keys[eventKeySpec(e)]; ok {
		a.exec(id)
		return
	}
	switch e.Key() {
	case tcell.KeyCtrlP:
		a.exec("file.open")
		return
	case tcell.KeyCtrlS:
		a.exec("file.save")
		return
	case tcell.KeyCtrlN:
		a.exec("tab.new")
		return
	case tcell.KeyCtrlW:
		a.exec("tab.close")
		return
	case tcell.KeyCtrlZ:
		a.exec("edit.undo")
		return
	case tcell.KeyCtrlY:
		a.exec("edit.redo")
		return
	case tcell.KeyCtrlF:
		if shift {
			a.exec("search.files")
		} else {
			a.exec("edit.find")
		}
		return
	case tcell.KeyCtrlH:
		a.exec("edit.replace")
		return
	case tcell.KeyCtrlG:
		a.exec("edit.goToLine")
		return
	case tcell.KeyCtrlQ:
		a.exec("app.quit")
		return
	case tcell.KeyCtrlA:
		a.exec("edit.selectAll")
		return
	case tcell.KeyCtrlB:
		a.exec("view.explorer")
		return
	case tcell.KeyCtrlD:
		a.exec("edit.addNextOccurrence")
		return
	case tcell.KeyCtrlK:
		a.leader, a.leaderAt = true, time.Now()
		a.ed.Msg = "Ctrl+K: T abas · R reabrir · S salvar tudo · Q sair · Esc cancela"
		return
	case tcell.KeyF1:
		a.exec("palette.commands")
		return
	case tcell.KeyF2:
		// Alternativa ao Ctrl+S padrão.
		if id, ok := fallbackKeyCommand(e); ok {
			a.exec(id)
		}
		return
	case tcell.KeyCtrlUnderscore: // Ctrl+/ em muitos terminais
		a.exec("edit.toggleLineComment")
		return
	case tcell.KeyPgUp:
		if ctrl {
			a.ed.Next(-1)
		} else {
			t.Move(-20, 0, shift)
		}
		return
	case tcell.KeyPgDn:
		if ctrl {
			a.ed.Next(1)
		} else {
			t.Move(20, 0, shift)
		}
		return
	case tcell.KeyUp:
		if alt && shift {
			a.exec("edit.duplicateLine")
		} else if alt {
			a.exec("edit.moveLineUp")
		} else {
			t.Move(-1, 0, shift)
		}
		return
	case tcell.KeyDown:
		if alt && shift {
			a.exec("edit.duplicateLine")
		} else if alt {
			a.exec("edit.moveLineDown")
		} else {
			t.Move(1, 0, shift)
		}
		return
	case tcell.KeyLeft:
		if ctrl {
			t.WordMove(-1, shift)
		} else {
			t.Move(0, -1, shift)
		}
		return
	case tcell.KeyRight:
		if ctrl {
			t.WordMove(1, shift)
		} else {
			t.Move(0, 1, shift)
		}
		return
	case tcell.KeyHome:
		line, _ := t.LineCol()
		if t.Anchor < 0 && shift {
			t.Anchor = t.Cursor
		}
		t.Cursor = t.offset(line, 0)
		if !shift {
			t.Anchor = -1
		}
		return
	case tcell.KeyEnd:
		line, _ := t.LineCol()
		if t.Anchor < 0 && shift {
			t.Anchor = t.Cursor
		}
		t.Cursor = t.offset(line, 1<<30)
		if !shift {
			t.Anchor = -1
		}
		return
	case tcell.KeyEnter:
		t.Newline() // autoindent; paste não passa por aqui
	case tcell.KeyTab:
		t.Insert("\t")
	case tcell.KeyBackspace2:
		t.Backspace()
	case tcell.KeyDelete:
		t.Delete()
	case tcell.KeyEsc:
		t.Anchor = -1
		t.Extra = nil
	case tcell.KeyRune:
		r := e.Rune()
		if ctrl && r == '`' {
			a.exec("terminal.open")
			return
		}
		if alt && r >= '1' && r <= '9' {
			a.exec(fmt.Sprintf("tab.activate.%d", r-'0'))
			return
		}
		if ctrl {
			switch r {
			case 'c':
				a.exec("edit.copy")
			case 'x':
				a.exec("edit.cut")
			case 'v':
				a.exec("edit.paste")
			case '/':
				a.exec("edit.toggleLineComment")
			}
			return
		}
		t.Insert(string(r))
	}
	a.lastEdit = time.Now()
}
func (a *App) keyOverlay(e *tcell.EventKey) {
	if a.mode == modeConfirmSave {
		a.confirmSaveKey(e.Rune())
		return
	}
	if a.mode == modeRecovery {
		a.keyRecovery(e)
		return
	}
	if a.mode == modeDiff || a.mode == modeHelp {
		switch e.Key() {
		case tcell.KeyEsc, tcell.KeyEnter, tcell.KeyF1:
			a.mode = modeEdit
		case tcell.KeyUp:
			if a.sel > 0 {
				a.sel--
			}
		case tcell.KeyDown:
			if a.sel < len(a.labels)-1 {
				a.sel++
			}
		case tcell.KeyPgDn:
			a.sel = min(len(a.labels)-1, a.sel+10)
		case tcell.KeyPgUp:
			a.sel = max(0, a.sel-10)
		}
		return
	}
	if a.mode == modeConfirmOpen {
		a.mode = modeEdit
		if e.Rune() == 's' || e.Rune() == 'S' {
			a.openPathNow(a.pendPath, a.pendLine)
		}
		a.pendPath = ""
		return
	}
	switch a.mode {
	case modeConfirmClose, modeConfirmQuit:
		switch e.Rune() {
		case 's', 'S':
			closing := a.mode == modeConfirmClose
			a.mode = modeEdit
			if closing {
				a.save(a.ed.Cur())
				// Só fecha se salvou mesmo: confirmação pendente
				// (mudou no disco, somente leitura) ou erro mantém
				// a aba aberta, em especial no --wait do git.
				if a.mode == modeEdit && !a.ed.Cur().Dirty() {
					a.ed.Close(a.ed.Active)
					a.afterClose()
				}
			} else {
				a.saveAll()
				if a.mode == modeEdit && !a.anyDirty() {
					a.quit = true
				}
			}
		case 'd', 'D':
			if a.mode == modeConfirmClose {
				a.discardRecovery(a.ed.Cur())
				a.ed.Close(a.ed.Active)
				a.afterClose()
			} else {
				for _, t := range a.ed.Tabs {
					if t.Dirty() {
						a.discardRecovery(t)
					}
				}
				a.quit = true
			}
			a.mode = modeEdit
		default:
			a.mode = modeEdit
		}
		return
	}
	if a.mode == modeReplace && (e.Key() == tcell.KeyTab || e.Key() == tcell.KeyBacktab) {
		a.switchReplaceField()
		return
	}
	switch e.Key() {
	case tcell.KeyEsc:
		a.cancelIndex()
		a.mode = modeEdit
	case tcell.KeyUp:
		if a.sel > 0 {
			a.sel--
		}
	case tcell.KeyDown:
		if a.sel < len(a.items)-1 {
			a.sel++
		}
	case tcell.KeyBackspace, tcell.KeyBackspace2: // o Backspace chega como ^H (0x08) ou DEL (0x7f), conforme o terminal
		if a.input != "" {
			_, sz := utf8.DecodeLastRuneInString(a.input)
			a.input = a.input[:len(a.input)-sz]
			a.sel = 0
			if a.mode == modePalette || a.mode == modeFiles {
				a.refreshItems()
			}
		}
	case tcell.KeyEnter:
		a.confirmOverlay()
	case tcell.KeyRune:
		a.input += string(e.Rune())
		a.sel = 0
		if a.mode == modePalette || a.mode == modeFiles {
			if a.mode == modeFiles && strings.HasPrefix(a.input, ">") {
				a.mode = modePalette
				a.input = strings.TrimPrefix(a.input, ">")
			}
			a.refreshItems()
		}
	}
}

// switchReplaceField alterna buscar/substituir guardando o texto.
func (a *App) switchReplaceField() {
	if a.repField == 0 {
		a.repFind, a.input, a.repField = a.input, a.repWith, 1
	} else {
		a.repWith, a.input, a.repField = a.input, a.repFind, 0
	}
}

// replaceCount conta ocorrências do campo buscar (ao vivo no overlay).
func (a *App) replaceCount() int {
	q := a.repFind
	if a.repField == 0 {
		q = a.input
	}
	if q == "" || a.ed.Cur() == nil {
		return 0
	}
	return strings.Count(a.ed.Cur().Buf.String(), q)
}

func (a *App) confirmOverlay() {
	t := a.ed.Cur()
	switch a.mode {
	case modePalette:
		a.mode = modeEdit
		if a.sel < len(a.items) {
			a.exec(a.items[a.sel])
		}
	case modeFiles:
		a.cancelIndex()
		a.mode = modeEdit
		if a.sel < len(a.items) {
			a.openPath(a.items[a.sel], 0)
		}
	case modeSearchFiles:
		res := search.Search(a.root, a.input, 100)
		a.items, a.labels, a.sel = nil, nil, 0
		for _, r := range res {
			a.items = append(a.items, fmt.Sprintf("%s:%d", filepath.Join(a.root, filepath.FromSlash(r.Path)), r.Line))
			a.labels = append(a.labels, fmt.Sprintf("%s:%d  %s", r.Path, r.Line, r.Text))
		}
		if len(res) == 0 {
			a.mode = modeEdit
			a.ed.Msg = "nada encontrado nos arquivos"
		} else {
			a.mode = modeSearchResults
		}
	case modeSearchResults:
		a.mode = modeEdit
		if a.sel < len(a.items) {
			item := a.items[a.sel]
			line := 0
			path := item
			if i := strings.LastIndex(item, ":"); i > 1 {
				line, _ = strconv.Atoi(item[i+1:])
				path = item[:i]
			}
			a.openPath(path, line)
		}
	case modeFind:
		a.findQ = a.input
		a.mode = modeEdit
		if !t.Find(a.findQ) {
			a.ed.Msg = "não encontrado"
		}
	case modeReplace:
		if a.repField == 0 {
			a.switchReplaceField() // Enter no buscar vai ao segundo campo
			return
		}
		a.repWith = a.input
		a.mode = modeEdit
		if a.repFind == "" {
			a.ed.Msg = "buscar vazio: nada substituído"
			return
		}
		a.findQ = a.repFind
		n := t.ReplaceAll(a.repFind, a.repWith)
		a.ed.Msg = fmt.Sprintf("%d substituição(ões)", n)
	case modeGoto:
		n, _ := strconv.Atoi(a.input)
		a.mode = modeEdit
		t.GotoLine(n)
	case modeSaveAs:
		p := a.input
		a.mode = modeEdit
		if p == "" {
			return
		}
		abs, _ := filepath.Abs(p)
		doc, err := fileio.NewDocument(abs, t.Doc.Format)
		if err != nil {
			a.ed.Msg = safety.Visible(err.Error())
			return
		}
		t.Doc, t.Path = doc, abs
		t.Sensitive = safety.IsSensitive(abs)
		t.Lang = string(syntax.Detect(abs, t.Buf.String()))
		a.save(t)
		a.recordRecent(t)
	}
}

func (a *App) mouse(e *tcell.EventMouse) {
	x, y := e.Position()
	btn := e.Buttons()
	w, _ := a.screen.Size()
	exW := 0
	if a.explorer.Open {
		exW = min(30, w/3)
	}
	if btn&tcell.WheelUp != 0 || btn&tcell.WheelDown != 0 {
		d := 3
		if btn&tcell.WheelUp != 0 {
			d = -3
		}
		if y == 0 {
			a.ed.Next(d / 3)
		} else if x < exW {
			a.explorer.Move(d / 3)
		} else {
			t := a.ed.Cur()
			t.Scroll = max(0, t.Scroll+d)
		}
		return
	}
	if btn == tcell.ButtonNone {
		return
	}
	if y == 0 { // abas
		labels := tabLabels(a.ed.Tabs)
		start, end, scroll := visibleTabs(labels, a.ed.Active, a.tabScroll, w-exW)
		a.tabScroll = scroll
		pos := exW
		if start > 0 {
			pos++
		}
		for i := start; i < end; i++ {
			label := labels[i]
			if x >= pos && x < pos+len([]rune(label)) {
				if btn&tcell.ButtonMiddle != 0 || x == pos+len([]rune(label))-2 {
					a.closeTab(i)
				} else {
					a.ed.Active = i
				}
				return
			}
			pos += len([]rune(label)) + 1
		}
		return
	}
	if x < exW && y > 0 {
		idx := a.explorer.Scroll + y - 1
		if idx < len(a.explorer.Nodes) {
			a.explorer.Sel = idx
			a.focusEx = true
			if e.Buttons()&tcell.Button1 != 0 {
				if p := a.explorer.Toggle(); p != "" {
					a.openPath(p, 0)
				}
			}
		}
		return
	}
	// editor
	t := a.ed.Cur()
	gutter := 6
	line := t.Scroll + y - 1
	col := max(0, x-exW-gutter)
	if btn&tcell.Button1 != 0 {
		if t.Anchor < 0 {
			// clique simples posiciona; arraste (eventos seguintes) seleciona
		}
		newPos := t.offset(line, col)
		if !a.dragging {
			if time.Since(a.lastClick) < 400*time.Millisecond && a.clickPos == newPos {
				a.clicks++
			} else {
				a.clicks = 1
			}
			a.lastClick, a.clickPos = time.Now(), newPos
			if a.clicks == 2 {
				t.SelectWordAt(newPos)
				a.dragging = true
				return
			}
			if a.clicks >= 3 {
				t.SelectLineAt(newPos)
				a.clicks = 0
				a.dragging = true
				return
			}
		}
		if a.dragging {
			if t.Anchor < 0 {
				t.Anchor = t.Cursor
			}
			t.Cursor = newPos
		} else {
			t.Cursor = newPos
			t.Anchor = -1
			a.dragging = true
		}
	} else {
		a.dragging = false
	}
}
