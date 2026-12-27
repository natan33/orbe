package ui

import (
	"fmt"
	"os"
	"strings"

	"github.com/gdamore/tcell/v2"
	"orbe/internal/buffer"
	"orbe/internal/fileio"
	"orbe/internal/safety"
	"orbe/internal/syntax"
)

// Recovery ao iniciar: comparar / restaurar / descartar (SPEC 7.9).
// Nunca sobrescreve o original: restaurar só põe o texto numa aba suja.
func (a *App) refreshRecoveryLabels() {
	a.labels = nil
	for _, e := range a.recList {
		a.labels = append(a.labels, fmt.Sprintf("%s  (%s)",
			safety.Visible(e.OriginalPath), e.SavedAt.Format("02/01 15:04")))
	}
	if a.sel >= len(a.recList) {
		a.sel = max(0, len(a.recList)-1)
	}
}

// compareRecovery resume a diferença recuperação × disco (linhas).
func compareRecovery(recText, diskText string) string {
	if recText == diskText {
		return "idêntico ao disco"
	}
	rl, dl := strings.Split(recText, "\n"), strings.Split(diskText, "\n")
	diff := 0
	for i := 0; i < max(len(rl), len(dl)); i++ {
		var x, y string
		if i < len(rl) {
			x = rl[i]
		}
		if i < len(dl) {
			y = dl[i]
		}
		if x != y {
			diff++
		}
	}
	return fmt.Sprintf("recuperação %d linhas × disco %d linhas, %d linha(s) diferente(s)",
		len(rl), len(dl), diff)
}

func (a *App) keyRecovery(e *tcell.EventKey) {
	if len(a.recList) == 0 {
		a.mode = modeEdit
		return
	}
	entry := a.recList[a.sel]
	switch e.Key() {
	case tcell.KeyEsc:
		a.mode = modeEdit
		a.ed.Msg = "recuperações mantidas para depois"
		return
	case tcell.KeyUp:
		if a.sel > 0 {
			a.sel--
		}
		return
	case tcell.KeyDown:
		if a.sel < len(a.recList)-1 {
			a.sel++
		}
		return
	case tcell.KeyEnter:
		a.restoreRecovery(entry)
		return
	}
	switch e.Rune() {
	case 'c', 'C': // comparar
		full, err := a.recovery.Load(entry.ID)
		if err != nil {
			a.ed.Msg = safety.Visible(err.Error())
			return
		}
		disk := ""
		// Comparar no mesmo encoding da recuperação.
		if doc, err := fileio.LoadWithEncoding(entry.OriginalPath, full.Format.Encoding); err == nil {
			disk = doc.Text
		} else if !os.IsNotExist(err) {
			a.ed.Msg = safety.Visible(err.Error())
			return
		}
		a.ed.Msg = compareRecovery(full.Text, disk)
	case 'r', 'R':
		a.restoreRecovery(entry)
	case 'd', 'D': // descartar
		_ = a.recovery.Delete(entry.ID)
		a.recList = append(a.recList[:a.sel], a.recList[a.sel+1:]...)
		a.refreshRecoveryLabels()
		a.ed.Msg = "recuperação descartada"
		if len(a.recList) == 0 {
			a.mode = modeEdit
		}
	}
}

func (a *App) restoreRecovery(entry fileio.RecoveryEntry) {
	full, err := a.recovery.Load(entry.ID)
	if err != nil {
		a.ed.Msg = safety.Visible(err.Error())
		return
	}
	// Aba já aberta do mesmo arquivo: troca o buffer (fica suja).
	probe := &Tab{Path: entry.OriginalPath}
	if i := a.ed.Find(probe); i >= 0 {
		t := a.ed.Tabs[i]
		_ = t.Buf.Replace(0, t.Buf.Len(), full.Text)
		if t.Doc != nil {
			t.Doc.Format = full.Format // mesmo encoding da recuperação
		}
		t.Encoding, t.EOL = full.Format.Encoding.String(), full.Format.LineEnding.String()
		t.FormatDirty = true
		t.RecoveryID = entry.ID
		t.Cursor, t.Anchor = 0, -1
		a.ed.Active = i
	} else {
		t, err := OpenTab(entry.OriginalPath, 0)
		if err != nil {
			b, _ := buffer.New("")
			doc, _ := fileio.NewDocument(entry.OriginalPath, full.Format)
			t = &Tab{Path: entry.OriginalPath, Buf: b, Anchor: -1, Doc: doc,
				Encoding: full.Format.Encoding.String(), EOL: full.Format.LineEnding.String(),
				Lang: string(syntax.Detect(entry.OriginalPath, full.Text))}
		}
		_ = t.Buf.Replace(0, t.Buf.Len(), full.Text)
		if t.Doc != nil {
			t.Doc.Format = full.Format
		}
		t.Encoding, t.EOL = full.Format.Encoding.String(), full.Format.LineEnding.String()
		t.FormatDirty = true
		t.RecoveryID = entry.ID
		t.Cursor, t.Anchor = 0, -1
		a.ed.Add(t)
	}
	a.recList = append(a.recList[:a.sel], a.recList[a.sel+1:]...)
	a.refreshRecoveryLabels()
	a.ed.Msg = "recuperação restaurada em aba (não salvo no disco)"
	if len(a.recList) == 0 {
		a.mode = modeEdit
	}
}
