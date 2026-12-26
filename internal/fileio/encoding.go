package fileio

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Encoding é o encoding do arquivo em disco. O buffer trabalha sempre em
// UTF-8; a conversão acontece só na leitura e na gravação (SPEC.md, seção 8).
type Encoding int

const (
	EncodingUTF8 Encoding = iota
	EncodingUTF8BOM
	EncodingUTF16LE // sempre com BOM
	EncodingUTF16BE // sempre com BOM
	EncodingWindows1252
)

func (e Encoding) String() string {
	switch e {
	case EncodingUTF8:
		return "UTF-8"
	case EncodingUTF8BOM:
		return "UTF-8 BOM"
	case EncodingUTF16LE:
		return "UTF-16 LE"
	case EncodingUTF16BE:
		return "UTF-16 BE"
	case EncodingWindows1252:
		return "Windows-1252"
	}
	return "desconhecido"
}

// LineEnding é o fim de linha predominante do arquivo em disco.
type LineEnding int

const (
	LineEndingLF LineEnding = iota
	LineEndingCRLF
	// LineEndingMixed: CRLF e LF (ou CR solto) misturados. O texto do
	// buffer guarda os fins de linha como estão, e a gravação os devolve
	// sem tocar (SPEC.md, seção 8).
	LineEndingMixed
	// LineEndingNone: nenhuma quebra de linha no arquivo.
	LineEndingNone
)

func (l LineEnding) String() string {
	switch l {
	case LineEndingLF:
		return "LF"
	case LineEndingCRLF:
		return "CRLF"
	case LineEndingMixed:
		return "misto"
	case LineEndingNone:
		return "nenhuma"
	}
	return "desconhecido"
}

// Format descreve como o arquivo estava em disco, para a gravação devolver
// os mesmos bytes se nada foi editado.
type Format struct {
	Encoding   Encoding
	LineEnding LineEnding
	// FinalNewline registra se o arquivo terminava com quebra de linha.
	// É informativo: quem decide a quebra final ao gravar é o texto atual,
	// para uma edição que a remove (ou acrescenta) ser respeitada.
	FinalNewline bool
	// AssumedWindows1252 é true quando não havia BOM nem UTF-8 válido e o
	// Windows-1252 foi assumido; a interface avisa no rodapé.
	AssumedWindows1252 bool
}

var (
	bomUTF8    = []byte{0xEF, 0xBB, 0xBF}
	bomUTF16LE = []byte{0xFF, 0xFE}
	bomUTF16BE = []byte{0xFE, 0xFF}
)

// Decode converte os bytes do disco para o texto do buffer (UTF-8, com CRLF
// uniforme virando LF) e descreve o formato original. Binário (byte NUL,
// fora do UTF-16) é recusado com ErrBinary.
func Decode(data []byte) (string, Format, error) {
	var text string
	var format Format
	switch {
	case bytes.HasPrefix(data, bomUTF8):
		rest := data[len(bomUTF8):]
		if !utf8.Valid(rest) {
			return "", Format{}, fmt.Errorf("%w: UTF-8 inválido após o BOM", ErrInvalidEncoding)
		}
		text, format.Encoding = string(rest), EncodingUTF8BOM
	case bytes.HasPrefix(data, bomUTF16LE):
		s, err := decodeUTF16(data[len(bomUTF16LE):], true)
		if err != nil {
			return "", Format{}, err
		}
		text, format.Encoding = s, EncodingUTF16LE
	case bytes.HasPrefix(data, bomUTF16BE):
		s, err := decodeUTF16(data[len(bomUTF16BE):], false)
		if err != nil {
			return "", Format{}, err
		}
		text, format.Encoding = s, EncodingUTF16BE
	default:
		if bytes.IndexByte(data, 0) >= 0 {
			return "", Format{}, ErrBinary
		}
		if utf8.Valid(data) {
			text, format.Encoding = string(data), EncodingUTF8
		} else {
			text, format.Encoding = decodeWindows1252(data), EncodingWindows1252
			format.AssumedWindows1252 = true
		}
	}
	if strings.IndexByte(text, 0) >= 0 {
		return "", Format{}, ErrBinary
	}
	format.LineEnding, format.FinalNewline = classifyLineEndings(text)
	if format.LineEnding == LineEndingCRLF {
		text = strings.ReplaceAll(text, "\r\n", "\n")
	}
	return text, format, nil
}

// Encode converte o texto do buffer de volta para os bytes do disco, no
// encoding original. Caractere sem representação no Windows-1252 devolve
// *UnrepresentableError antes de qualquer byte ser gravado: perguntar ao
// usuário (trocar o encoding?) é papel da interface.
func Encode(text string, format Format) ([]byte, error) {
	if !utf8.ValidString(text) {
		return nil, fmt.Errorf("%w: texto do buffer não é UTF-8 válido", ErrInvalidEncoding)
	}
	if strings.IndexByte(text, 0) >= 0 {
		return nil, ErrBinary
	}
	if format.Encoding == EncodingWindows1252 {
		// Checa no texto original para o Offset apontar para o buffer,
		// sem o deslocamento que a conversão para CRLF causaria.
		for offset, r := range text {
			if _, ok := encodeWindows1252Rune(r); !ok {
				return nil, &UnrepresentableError{Rune: r, Offset: offset}
			}
		}
	}
	body := text
	if format.LineEnding == LineEndingCRLF {
		// Normaliza um CRLF colado no meio do texto para não duplicar o CR.
		body = strings.ReplaceAll(body, "\r\n", "\n")
		body = strings.ReplaceAll(body, "\n", "\r\n")
	}
	switch format.Encoding {
	case EncodingUTF8:
		return []byte(body), nil
	case EncodingUTF8BOM:
		return append(append([]byte{}, bomUTF8...), body...), nil
	case EncodingUTF16LE:
		return append(append([]byte{}, bomUTF16LE...), encodeUTF16(body, true)...), nil
	case EncodingUTF16BE:
		return append(append([]byte{}, bomUTF16BE...), encodeUTF16(body, false)...), nil
	case EncodingWindows1252:
		return encodeWindows1252(body)
	}
	return nil, fmt.Errorf("%w: encoding %d", ErrInvalidEncoding, int(format.Encoding))
}

// classifyLineEndings conta CRLF, LF solto e CR solto. Só CRLF é uniforme
// CRLF; só LF é uniforme LF; qualquer mistura (inclusive CR solto, do Mac
// clássico) é preservada como está.
func classifyLineEndings(text string) (LineEnding, bool) {
	var crlf, lf, cr int
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '\r':
			if i+1 < len(text) && text[i+1] == '\n' {
				crlf++
				i++
			} else {
				cr++
			}
		case '\n':
			lf++
		}
	}
	final := strings.HasSuffix(text, "\n") || strings.HasSuffix(text, "\r")
	switch {
	case crlf > 0 && lf == 0 && cr == 0:
		return LineEndingCRLF, final
	case lf > 0 && crlf == 0 && cr == 0:
		return LineEndingLF, final
	case crlf == 0 && lf == 0 && cr == 0:
		return LineEndingNone, final
	default:
		return LineEndingMixed, final
	}
}

func hasFinalNewline(text string) bool {
	return strings.HasSuffix(text, "\n") || strings.HasSuffix(text, "\r")
}

// --- UTF-16 ---

func decodeUTF16(data []byte, littleEndian bool) (string, error) {
	if len(data)%2 != 0 {
		return "", fmt.Errorf("%w: UTF-16 com número ímpar de bytes", ErrInvalidEncoding)
	}
	unit := func(i int) uint16 {
		if littleEndian {
			return uint16(data[i]) | uint16(data[i+1])<<8
		}
		return uint16(data[i])<<8 | uint16(data[i+1])
	}
	var b strings.Builder
	b.Grow(len(data))
	for i := 0; i < len(data); i += 2 {
		u := unit(i)
		switch {
		case 0xD800 <= u && u <= 0xDBFF: // surrogate alto: exige o baixo
			if i+4 > len(data) {
				return "", fmt.Errorf("%w: surrogate sem par em UTF-16", ErrInvalidEncoding)
			}
			lo := unit(i + 2)
			if lo < 0xDC00 || lo > 0xDFFF {
				return "", fmt.Errorf("%w: surrogate sem par em UTF-16", ErrInvalidEncoding)
			}
			r := 0x10000 + (rune(u-0xD800) << 10) + rune(lo-0xDC00)
			b.WriteRune(r)
			i += 2
		case 0xDC00 <= u && u <= 0xDFFF:
			return "", fmt.Errorf("%w: surrogate sem par em UTF-16", ErrInvalidEncoding)
		default:
			b.WriteRune(rune(u))
		}
	}
	return b.String(), nil
}

func encodeUTF16(text string, littleEndian bool) []byte {
	out := make([]byte, 0, len(text)*2)
	put := func(u uint16) {
		if littleEndian {
			out = append(out, byte(u), byte(u>>8))
		} else {
			out = append(out, byte(u>>8), byte(u))
		}
	}
	for _, r := range text {
		if r < 0x10000 {
			put(uint16(r))
			continue
		}
		r -= 0x10000
		put(uint16(0xD800 + (r >> 10)))
		put(uint16(0xDC00 + (r & 0x3FF)))
	}
	return out
}

// --- Windows-1252 ---

// win1252High mapeia os bytes 0x80–0x9F. Os cinco indefinidos na página de
// código (0x81, 0x8D, 0x8F, 0x90, 0x9D) viram o controle C1 de mesmo valor,
// para abrir e salvar sem editar devolver os bytes idênticos.
var win1252High = [32]rune{
	0x20AC, 0x0081, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
	0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0x008D, 0x017D, 0x008F,
	0x0090, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
	0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0x009D, 0x017E, 0x0178,
}

func decodeWindows1252(data []byte) string {
	var b strings.Builder
	b.Grow(len(data))
	for _, c := range data {
		switch {
		case c < 0x80 || c >= 0xA0:
			b.WriteRune(rune(c)) // ASCII e Latin-1 coincidem aqui
		default:
			b.WriteRune(win1252High[c-0x80])
		}
	}
	return b.String()
}

func encodeWindows1252Rune(r rune) (byte, bool) {
	switch {
	case r < 0x80:
		return byte(r), true
	case 0xA0 <= r && r <= 0xFF:
		return byte(r), true
	}
	for i, mapped := range win1252High {
		if mapped == r {
			return byte(0x80 + i), true
		}
	}
	return 0, false
}

func encodeWindows1252(text string) ([]byte, error) {
	out := make([]byte, 0, len(text))
	for offset, r := range text {
		c, ok := encodeWindows1252Rune(r)
		if !ok {
			return nil, &UnrepresentableError{Rune: r, Offset: offset}
		}
		out = append(out, c)
	}
	return out, nil
}
