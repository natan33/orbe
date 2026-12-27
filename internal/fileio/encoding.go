package fileio

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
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
	EncodingUTF32LE // sempre com BOM
	EncodingUTF32BE // sempre com BOM
	EncodingISO88591
	EncodingShiftJIS
	EncodingGBK
	EncodingEUCJP
	EncodingEUCKR
)

// AllEncodings lista os encodings oferecidos para reabrir/converter.
func AllEncodings() []Encoding {
	return []Encoding{
		EncodingUTF8, EncodingUTF8BOM, EncodingUTF16LE, EncodingUTF16BE,
		EncodingUTF32LE, EncodingUTF32BE, EncodingWindows1252,
		EncodingISO88591, EncodingShiftJIS, EncodingGBK, EncodingEUCJP,
		EncodingEUCKR,
	}
}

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
	case EncodingUTF32LE:
		return "UTF-32 LE"
	case EncodingUTF32BE:
		return "UTF-32 BE"
	case EncodingISO88591:
		return "ISO-8859-1"
	case EncodingShiftJIS:
		return "Shift_JIS"
	case EncodingGBK:
		return "GBK"
	case EncodingEUCJP:
		return "EUC-JP"
	case EncodingEUCKR:
		return "EUC-KR"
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
	// EncodingReadOnly: salvar neste encoding está bloqueado até o
	// usuário confirmar (assumido) ou reabrir/converter (roundtrip).
	EncodingReadOnly bool
	// RoundTripMismatch: decode->encode não devolve os bytes originais;
	// gravar destruiria bytes que o buffer não representa.
	RoundTripMismatch bool
}

var (
	bomUTF8    = []byte{0xEF, 0xBB, 0xBF}
	bomUTF16LE = []byte{0xFF, 0xFE}
	bomUTF16BE = []byte{0xFE, 0xFF}
	bomUTF32LE = []byte{0xFF, 0xFE, 0x00, 0x00}
	bomUTF32BE = []byte{0x00, 0x00, 0xFE, 0xFF}
)

// Decode converte os bytes do disco para o texto do buffer (UTF-8, com CRLF
// uniforme virando LF) e descreve o formato original. Binário (byte NUL,
// fora de UTF-16/32) é recusado com ErrBinary.
//
// Detecção: BOM decide (UTF-32 antes de UTF-16, pois o BOM LE de UTF-32
// começa com o de UTF-16); sem BOM, UTF-8 válido é UTF-8 e o resto é
// assumido Windows-1252 — assumido é somente leitura para gravar até o
// usuário confirmar, porque Shift_JIS/GBK/etc. sem BOM caem aqui e
// salvar na interpretação errada danificaria o arquivo.
//
// Em todo caso o roundtrip decode->encode é conferido contra os bytes
// originais: se não devolver idêntico, o formato fica somente leitura
// (RoundTripMismatch) e gravar exige reabrir com outro encoding ou
// converter explicitamente.
func Decode(data []byte) (string, Format, error) {
	return decode(data, nil)
}

// DecodeAs força um encoding (reabrir com encoding): interpreta todos os
// bytes nele, sem detecção. BOM compatível com o encoding pedido é
// preservado; UTF-16/32 sem BOM decodifica, mas o roundtrip acusa (a
// gravação acrescentaria BOM) e fica somente leitura até converter.
func DecodeAs(data []byte, enc Encoding) (string, Format, error) {
	return decode(data, &enc)
}

func decode(data []byte, forced *Encoding) (string, Format, error) {
	var text string
	var format Format
	var err error
	if forced != nil {
		text, format.Encoding, err = decodeForced(data, *forced)
		if err != nil {
			return "", Format{}, err
		}
	} else {
		switch {
		case bytes.HasPrefix(data, bomUTF32LE):
			text, err = decodeUTF32(data[len(bomUTF32LE):], true)
			format.Encoding = EncodingUTF32LE
		case bytes.HasPrefix(data, bomUTF32BE):
			text, err = decodeUTF32(data[len(bomUTF32BE):], false)
			format.Encoding = EncodingUTF32BE
		case bytes.HasPrefix(data, bomUTF8):
			rest := data[len(bomUTF8):]
			if !utf8.Valid(rest) {
				return "", Format{}, fmt.Errorf("%w: UTF-8 inválido após o BOM", ErrInvalidEncoding)
			}
			text, format.Encoding = string(rest), EncodingUTF8BOM
		case bytes.HasPrefix(data, bomUTF16LE):
			text, err = decodeUTF16(data[len(bomUTF16LE):], true)
			format.Encoding = EncodingUTF16LE
		case bytes.HasPrefix(data, bomUTF16BE):
			text, err = decodeUTF16(data[len(bomUTF16BE):], false)
			format.Encoding = EncodingUTF16BE
		default:
			if bytes.IndexByte(data, 0) >= 0 {
				return "", Format{}, ErrBinary
			}
			if utf8.Valid(data) {
				text, format.Encoding = string(data), EncodingUTF8
			} else {
				text, format.Encoding = decodeWindows1252(data), EncodingWindows1252
				format.AssumedWindows1252 = true
				format.EncodingReadOnly = true
			}
		}
		if err != nil {
			return "", Format{}, err
		}
	}
	if strings.IndexByte(text, 0) >= 0 {
		return "", Format{}, ErrBinary
	}
	format.LineEnding, format.FinalNewline = classifyLineEndings(text)
	if format.LineEnding == LineEndingCRLF {
		text = strings.ReplaceAll(text, "\r\n", "\n")
	}
	// Roundtrip: só é seguro gravar se decode->encode devolve os bytes.
	if back, encErr := Encode(text, format); encErr != nil || !bytes.Equal(back, data) {
		format.RoundTripMismatch = true
		format.EncodingReadOnly = true
	}
	return text, format, nil
}

func decodeForced(data []byte, enc Encoding) (string, Encoding, error) {
	switch enc {
	case EncodingUTF8, EncodingUTF8BOM:
		body := data
		out := EncodingUTF8
		if bytes.HasPrefix(data, bomUTF8) {
			body, out = data[len(bomUTF8):], EncodingUTF8BOM
		}
		if !utf8.Valid(body) {
			return "", 0, fmt.Errorf("%w: não é UTF-8 válido", ErrInvalidEncoding)
		}
		return string(body), out, nil
	case EncodingUTF16LE:
		text, err := decodeUTF16(bytes.TrimPrefix(data, bomUTF16LE), true)
		return text, enc, err
	case EncodingUTF16BE:
		text, err := decodeUTF16(bytes.TrimPrefix(data, bomUTF16BE), false)
		return text, enc, err
	case EncodingUTF32LE:
		text, err := decodeUTF32(bytes.TrimPrefix(data, bomUTF32LE), true)
		return text, enc, err
	case EncodingUTF32BE:
		text, err := decodeUTF32(bytes.TrimPrefix(data, bomUTF32BE), false)
		return text, enc, err
	case EncodingWindows1252:
		return decodeWindows1252(data), enc, nil
	case EncodingISO88591:
		return decodeISO88591(data), enc, nil
	case EncodingShiftJIS, EncodingGBK, EncodingEUCJP, EncodingEUCKR:
		// Decodificador x/text troca sequência inválida por U+FFFD; o
		// roundtrip em decode() acusa e bloqueia a gravação.
		text, err := decodeLegacy(data, enc)
		return text, enc, err
	}
	return "", 0, fmt.Errorf("%w: encoding %d", ErrInvalidEncoding, int(enc))
}

func legacyEncoding(enc Encoding) encoding.Encoding {
	switch enc {
	case EncodingShiftJIS:
		return japanese.ShiftJIS
	case EncodingEUCJP:
		return japanese.EUCJP
	case EncodingGBK:
		return simplifiedchinese.GBK
	case EncodingEUCKR:
		return korean.EUCKR
	}
	return nil
}

func decodeLegacy(data []byte, enc Encoding) (string, error) {
	out, _, err := transform.Bytes(legacyEncoding(enc).NewDecoder(), data)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidEncoding, err)
	}
	return string(out), nil
}

func decodeISO88591(data []byte) string {
	var b strings.Builder
	b.Grow(len(data))
	for _, c := range data {
		b.WriteRune(rune(c))
	}
	return b.String()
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
	case EncodingUTF32LE:
		return append(append([]byte{}, bomUTF32LE...), encodeUTF32(body, true)...), nil
	case EncodingUTF32BE:
		return append(append([]byte{}, bomUTF32BE...), encodeUTF32(body, false)...), nil
	case EncodingISO88591:
		return encodeISO88591(text, body)
	case EncodingShiftJIS, EncodingGBK, EncodingEUCJP, EncodingEUCKR:
		return encodeLegacy(text, body, format.Encoding)
	}
	return nil, fmt.Errorf("%w: encoding %d", ErrInvalidEncoding, int(format.Encoding))
}

// encodeISO88591: original é o texto do buffer (para o Offset do erro),
// body já tem o fim de linha aplicado.
func encodeISO88591(original, body string) ([]byte, error) {
	for offset, r := range original {
		if r > 0xFF {
			return nil, &UnrepresentableError{Rune: r, Offset: offset}
		}
	}
	out := make([]byte, 0, len(body))
	for _, r := range body {
		out = append(out, byte(r))
	}
	return out, nil
}

// encodeLegacy codifica com x/text e confere decode(encode(body)) == body:
// o codificador troca caractere sem representação por '?' em silêncio, e
// isso nunca pode ir para o disco. Sem representação devolve
// *UnrepresentableError apontando para o texto do buffer.
func encodeLegacy(original, body string, enc Encoding) ([]byte, error) {
	out, _, err := transform.Bytes(legacyEncoding(enc).NewEncoder(), []byte(body))
	if err == nil {
		if back, derr := decodeLegacy(out, enc); derr == nil && back == body {
			return out, nil
		}
	}
	// Erro ou substituição silenciosa: localizar o rune culpado.
	for offset, r := range original {
		one, _, e := transform.Bytes(legacyEncoding(enc).NewEncoder(), []byte(string(r)))
		if e != nil {
			return nil, &UnrepresentableError{Rune: r, Offset: offset}
		}
		rt, e := decodeLegacy(one, enc)
		if e != nil || rt != string(r) {
			return nil, &UnrepresentableError{Rune: r, Offset: offset}
		}
	}
	// Cada rune isolado representa, mas o conjunto não (sequência de
	// escape/estado): recusar sem apontar um rune específico.
	return nil, fmt.Errorf("%w: texto sem representação fiel em %s", ErrUnrepresentable, enc)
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

// --- UTF-32 ---

func decodeUTF32(data []byte, littleEndian bool) (string, error) {
	if len(data)%4 != 0 {
		return "", fmt.Errorf("%w: UTF-32 truncado (bytes não múltiplos de 4)", ErrInvalidEncoding)
	}
	var b strings.Builder
	b.Grow(len(data) / 2)
	for i := 0; i < len(data); i += 4 {
		var v uint32
		if littleEndian {
			v = uint32(data[i]) | uint32(data[i+1])<<8 | uint32(data[i+2])<<16 | uint32(data[i+3])<<24
		} else {
			v = uint32(data[i])<<24 | uint32(data[i+1])<<16 | uint32(data[i+2])<<8 | uint32(data[i+3])
		}
		if v > 0x10FFFF || (0xD800 <= v && v <= 0xDFFF) {
			return "", fmt.Errorf("%w: code point inválido em UTF-32", ErrInvalidEncoding)
		}
		b.WriteRune(rune(v))
	}
	return b.String(), nil
}

func encodeUTF32(text string, littleEndian bool) []byte {
	out := make([]byte, 0, len(text)*4)
	for _, r := range text {
		v := uint32(r)
		if littleEndian {
			out = append(out, byte(v), byte(v>>8), byte(v>>16), byte(v>>24))
		} else {
			out = append(out, byte(v>>24), byte(v>>16), byte(v>>8), byte(v))
		}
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
