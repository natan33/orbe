// Package buffer implementa o texto do Orbe como uma piece table.
//
// Posições são offsets em bytes e precisam cair no início de um rune UTF-8.
// Um Buffer não é seguro para uso concorrente.
package buffer

import (
	"errors"
	"strings"
	"unicode/utf8"
)

var (
	ErrRange = errors.New("buffer: posição fora dos limites")
	ErrUTF8  = errors.New("buffer: UTF-8 inválido ou corte no meio de um caractere")
)

type piece struct {
	added      bool // true: aponta para add; false: para orig
	start, len int
}

type edit struct {
	pos               int
	deleted, inserted string
	id, group         uint64
}

// Buffer é um texto editável com undo e redo.
type Buffer struct {
	orig       string
	add        []byte
	pieces     []piece
	size       int
	undo, redo []edit
	nextID     uint64
	savedID    uint64
	groupDepth int
	curGroup   uint64
}

// New cria um buffer. O conteúdo precisa ser UTF-8 válido.
func New(content string) (*Buffer, error) {
	if !utf8.ValidString(content) {
		return nil, ErrUTF8
	}
	b := &Buffer{orig: content, size: len(content)}
	if content != "" {
		b.pieces = []piece{{len: len(content)}}
	}
	return b, nil
}

// Len devolve o tamanho em bytes.
func (b *Buffer) Len() int { return b.size }

// String monta o texto completo.
func (b *Buffer) String() string { return b.slice(0, b.size) }

// Insert insere s na posição pos.
func (b *Buffer) Insert(pos int, s string) error { return b.Replace(pos, 0, s) }

// Delete remove n bytes a partir de pos.
func (b *Buffer) Delete(pos, n int) error { return b.Replace(pos, n, "") }

// Replace troca n bytes em pos por s, como um único passo de undo.
func (b *Buffer) Replace(pos, n int, s string) error {
	if pos < 0 || n < 0 || pos > b.size || n > b.size-pos {
		return ErrRange
	}
	if !utf8.ValidString(s) || !b.boundary(pos) || !b.boundary(pos+n) {
		return ErrUTF8
	}
	if n == 0 && s == "" {
		return nil
	}
	b.nextID++
	group := b.nextID
	if b.groupDepth > 0 {
		group = b.curGroup
	}
	e := edit{pos: pos, deleted: b.slice(pos, pos+n), inserted: s, id: b.nextID, group: group}
	b.splice(pos, n, s)
	b.undo = append(b.undo, e)
	b.redo = nil
	return nil
}

// Group executa fn agrupando as edições num único passo de undo/redo
// (ex.: uma digitação em vários cursores). Grupos aninhados reusam o externo.
func (b *Buffer) Group(fn func()) {
	if b.groupDepth == 0 {
		b.nextID++
		b.curGroup = b.nextID
	}
	b.groupDepth++
	defer func() { b.groupDepth-- }()
	fn()
}

// Undo desfaz a última edição (ou grupo inteiro). False se não houver nenhuma.
func (b *Buffer) Undo() bool {
	if len(b.undo) == 0 {
		return false
	}
	group := b.undo[len(b.undo)-1].group
	for len(b.undo) > 0 && b.undo[len(b.undo)-1].group == group {
		e := b.undo[len(b.undo)-1]
		b.undo = b.undo[:len(b.undo)-1]
		b.splice(e.pos, len(e.inserted), e.deleted)
		b.redo = append(b.redo, e)
	}
	return true
}

// Redo refaz a última edição (ou grupo inteiro) desfeita.
func (b *Buffer) Redo() bool {
	if len(b.redo) == 0 {
		return false
	}
	group := b.redo[len(b.redo)-1].group
	for len(b.redo) > 0 && b.redo[len(b.redo)-1].group == group {
		e := b.redo[len(b.redo)-1]
		b.redo = b.redo[:len(b.redo)-1]
		b.splice(e.pos, len(e.deleted), e.inserted)
		b.undo = append(b.undo, e)
	}
	return true
}

// Dirty informa se há mudanças desde o último MarkSaved.
func (b *Buffer) Dirty() bool { return b.stateID() != b.savedID }

// MarkSaved registra o estado atual como salvo.
func (b *Buffer) MarkSaved() { b.savedID = b.stateID() }

func (b *Buffer) stateID() uint64 {
	if len(b.undo) == 0 {
		return 0
	}
	return b.undo[len(b.undo)-1].id
}

func (b *Buffer) data(p piece) string {
	if p.added {
		return string(b.add[p.start : p.start+p.len])
	}
	return b.orig[p.start : p.start+p.len]
}

func (b *Buffer) boundary(pos int) bool {
	off := 0
	for _, p := range b.pieces {
		if pos < off+p.len {
			i := p.start + pos - off
			if p.added {
				return utf8.RuneStart(b.add[i])
			}
			return utf8.RuneStart(b.orig[i])
		}
		off += p.len
	}
	return pos == b.size
}

func (b *Buffer) slice(from, to int) string {
	var sb strings.Builder
	sb.Grow(to - from)
	off := 0
	for _, p := range b.pieces {
		lo, hi := max(from-off, 0), min(to-off, p.len)
		if lo < hi {
			sb.WriteString(b.data(piece{p.added, p.start + lo, hi - lo}))
		}
		off += p.len
	}
	return sb.String()
}

// splice troca n bytes em pos por s. Os argumentos já foram validados.
func (b *Buffer) splice(pos, n int, s string) {
	var left, right []piece
	end, off := pos+n, 0
	for _, p := range b.pieces {
		if k := min(pos-off, p.len); k > 0 {
			left = append(left, piece{p.added, p.start, k})
		}
		if k := max(end-off, 0); k < p.len {
			right = append(right, piece{p.added, p.start + k, p.len - k})
		}
		off += p.len
	}
	if s != "" {
		left = append(left, piece{true, len(b.add), len(s)})
		b.add = append(b.add, s...)
	}
	b.pieces = append(left, right...)
	b.size += len(s) - n
}
