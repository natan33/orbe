package fileio

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
	"unicode/utf8"
)

// Amostras legadas com CRLF: reabrir forçando o encoding, sem editar os
// bytes voltam idênticos; editando uma linha, o resto se mantém.
var legacySamples = []struct {
	enc  Encoding
	data []byte
	text string
}{
	{EncodingISO88591, []byte{'a', 0xE7, 0xE3, 'o', '\r', '\n', 'c', 'a', 'f', 0xE9, '\r', '\n'},
		"ação\ncafé\n"},
	{EncodingShiftJIS, []byte{0x82, 0xB1, 0x82, 0xF1, 0x82, 0xC9, 0x82, 0xBF, 0x82, 0xCD, '\r', '\n'},
		"こんにちは\n"},
	{EncodingEUCJP, []byte{0xA4, 0xB3, 0xA4, 0xF3, 0xA4, 0xCB, 0xA4, 0xC1, 0xA4, 0xCF, '\r', '\n'},
		"こんにちは\n"},
	{EncodingGBK, []byte{0xD6, 0xD0, 0xCE, 0xC4, '\r', '\n', 0xCA, 0xC0, 0xBD, 0xE7, '\r', '\n'},
		"中文\n世界\n"},
	{EncodingEUCKR, []byte{0xC7, 0xD1, 0xB1, 0xB9, 0xBE, 0xEE, '\r', '\n'},
		"한국어\n"},
	{EncodingWindows1252, []byte{'a', 0xE7, 0xE3, 'o', ' ', 0x80, '\r', '\n'},
		"ação €\n"},
}

func TestDecodeAsLegacyRoundTrip(t *testing.T) {
	for _, s := range legacySamples {
		t.Run(s.enc.String(), func(t *testing.T) {
			text, format, err := DecodeAs(s.data, s.enc)
			if err != nil {
				t.Fatalf("DecodeAs: %v", err)
			}
			if text != s.text {
				t.Errorf("texto = %q, want %q", text, s.text)
			}
			if format.Encoding != s.enc || format.LineEnding != LineEndingCRLF {
				t.Errorf("formato = %+v", format)
			}
			if format.EncodingReadOnly || format.RoundTripMismatch || format.AssumedWindows1252 {
				t.Errorf("forçado válido não pode ser somente leitura: %+v", format)
			}
			back, err := Encode(text, format)
			if err != nil || !bytes.Equal(back, s.data) {
				t.Errorf("sem editar: bytes = %q, %v; want idênticos a %q", back, err, s.data)
			}
			// Editar uma linha mantém encoding e CRLF do resto.
			edited, err := Encode(text+"x\n", format)
			if err != nil {
				t.Fatalf("Encode editado: %v", err)
			}
			if !bytes.HasPrefix(edited, s.data) || !bytes.HasSuffix(edited, []byte("x\r\n")) {
				t.Errorf("editado = %q, want prefixo original + x CRLF", edited)
			}
		})
	}
}

func TestUTF32BOMBeforeUTF16(t *testing.T) {
	le := []byte{0xFF, 0xFE, 0, 0, 'a', 0, 0, 0, 0x42, 0xF6, 0x01, 0, '\r', 0, 0, 0, '\n', 0, 0, 0}
	text, format, err := Decode(le)
	if err != nil {
		t.Fatal(err)
	}
	if text != "a🙂\n" || format.Encoding != EncodingUTF32LE || format.LineEnding != LineEndingCRLF {
		t.Errorf("LE = %q %+v", text, format)
	}
	if back, _ := Encode(text, format); !bytes.Equal(back, le) {
		t.Errorf("LE roundtrip = %q, want %q", back, le)
	}
	be := []byte{0, 0, 0xFE, 0xFF, 0, 0, 0, 'a', 0, 0, 0, '\n'}
	text, format, err = Decode(be)
	if err != nil || text != "a\n" || format.Encoding != EncodingUTF32BE {
		t.Errorf("BE = %q %+v %v", text, format, err)
	}
	if back, _ := Encode(text, format); !bytes.Equal(back, be) {
		t.Errorf("BE roundtrip = %q, want %q", back, be)
	}
	for _, bom := range [][]byte{bomUTF32LE, bomUTF32BE, bomUTF16LE, bomUTF16BE, bomUTF8} {
		text, format, err := Decode(bom)
		if err != nil || text != "" {
			t.Errorf("só BOM %q = %q %v", bom, text, err)
		}
		if back, _ := Encode(text, format); !bytes.Equal(back, bom) {
			t.Errorf("só BOM roundtrip = %q, want %q", back, bom)
		}
	}
}

func TestAssumedWindows1252ReadOnly(t *testing.T) {
	// Bytes Shift_JIS sem BOM caem no assumido: somente leitura.
	data := []byte{0x82, 0xB1, 0x82, 0xF1, '\n'}
	_, format, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if !format.AssumedWindows1252 || !format.EncodingReadOnly || format.RoundTripMismatch {
		t.Errorf("assumido = %+v, want assumido+somente leitura, roundtrip ok", format)
	}
}

func TestRoundTripMismatchReadOnly(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		enc  Encoding
	}{
		{"shift_jis truncado", []byte{0x82, '\n'}, EncodingShiftJIS},
		{"euc-jp truncado", []byte{0xA4, '\n'}, EncodingEUCJP},
		{"gbk truncado", []byte{0xD6, '\n'}, EncodingGBK},
		{"euc-kr truncado", []byte{0xC7, '\n'}, EncodingEUCKR},
		{"utf16 sem bom", []byte{'a', 0, '\n', 0}, EncodingUTF16LE},
		{"utf32 sem bom", []byte{'a', 0, 0, 0, '\n', 0, 0, 0}, EncodingUTF32LE},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, format, err := DecodeAs(c.data, c.enc)
			if err != nil {
				t.Fatalf("DecodeAs: %v", err)
			}
			if !format.RoundTripMismatch || !format.EncodingReadOnly {
				t.Errorf("formato = %+v, want mismatch+somente leitura", format)
			}
		})
	}
}

func TestEncodeLegacyUnrepresentable(t *testing.T) {
	for _, enc := range []Encoding{EncodingISO88591, EncodingShiftJIS, EncodingGBK, EncodingEUCJP, EncodingEUCKR} {
		_, err := Encode("ok 🙂\n", Format{Encoding: enc, LineEnding: LineEndingLF})
		var unrep *UnrepresentableError
		if !errors.As(err, &unrep) || unrep.Rune != '🙂' {
			t.Errorf("%s: Encode emoji = %v, want UnrepresentableError 🙂", enc, err)
		}
	}
	if _, err := Encode("€", Format{Encoding: EncodingISO88591}); !errors.Is(err, ErrUnrepresentable) {
		t.Errorf("ISO-8859-1 € = %v, want sem representação", err)
	}
}

func TestMixedEOLPreservedLegacy(t *testing.T) {
	data := []byte{'a', 0xE7, '\r', '\n', 'b', '\n', 'c', '\r', 'd'}
	text, format, err := DecodeAs(data, EncodingISO88591)
	if err != nil {
		t.Fatal(err)
	}
	if format.LineEnding != LineEndingMixed {
		t.Errorf("EOL = %v, want misto", format.LineEnding)
	}
	if back, _ := Encode(text, format); !bytes.Equal(back, data) {
		t.Errorf("misto roundtrip = %q, want %q", back, data)
	}
}

func FuzzDecode(f *testing.F) {
	for _, s := range samples {
		f.Add(s.data)
	}
	for _, s := range legacySamples {
		f.Add(s.data)
	}
	f.Add([]byte{0xFF, 0xFE, 0, 0, 'a', 0, 0, 0})
	f.Add([]byte{0x82, 0xB1, '\r', '\n'})
	f.Fuzz(func(t *testing.T, data []byte) {
		for _, enc := range append([]Encoding{-1}, AllEncodings()...) {
			var text string
			var format Format
			var err error
			if enc < 0 {
				text, format, err = Decode(data)
			} else {
				text, format, err = DecodeAs(data, enc)
			}
			if err != nil {
				continue
			}
			if !utf8.ValidString(text) || bytes.IndexByte([]byte(text), 0) >= 0 {
				t.Fatalf("enc %d: texto inválido %q de %q", enc, text, data)
			}
			back, encErr := Encode(text, format)
			identical := encErr == nil && bytes.Equal(back, data)
			if !identical && !(format.RoundTripMismatch && format.EncodingReadOnly) {
				t.Fatalf("enc %d: roundtrip de %q deu %q (%v) sem somente leitura (%+v)",
					enc, data, back, encErr, format)
			}
		}
	})
}

func TestSaveWithoutEditDoesNotRewrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "arq.txt")
	data := []byte("ola\r\nmundo\r\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	// Truncar: o Windows guarda mtime com resolução de 100ns, então
	// comparar com o instante exato de time.Now() falharia lá mesmo
	// sem regravar. O que importa é o mtime não mudar no Save.
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.Save(doc.Text, Options{}); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(path)
	if !info.ModTime().Equal(before.ModTime()) {
		t.Errorf("mtime = %v, want intacto %v (sem edição não regravar)", info.ModTime(), before.ModTime())
	}
}

func TestAssumedSaveNeedsConfirmation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "arq.txt")
	original := []byte{'a', 0xE7, 0xE3, 'o', '\n'}
	if err := os.WriteFile(path, original, 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.Save(doc.Text+"x\n", Options{}); !errors.Is(err, ErrAssumedEncoding) {
		t.Fatalf("Save assumido sem confirmar = %v", err)
	}
	if back, _ := os.ReadFile(path); !bytes.Equal(back, original) {
		t.Errorf("arquivo tocado sem confirmação: %q", back)
	}
	if err := doc.Save(doc.Text+"x\n", Options{ConfirmAssumedEncoding: true}); err != nil {
		t.Fatalf("Save confirmado: %v", err)
	}
	if doc.Format.AssumedWindows1252 || doc.Format.EncodingReadOnly {
		t.Errorf("após confirmar/gravar: %+v", doc.Format)
	}
}

func TestMismatchReadOnlyUntilConvert(t *testing.T) {
	path := filepath.Join(t.TempDir(), "arq.txt")
	original := []byte{0x82, '\n'} // Shift_JIS truncado
	if err := os.WriteFile(path, original, 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := LoadWithEncoding(path, EncodingShiftJIS)
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.Save(doc.Text+"x\n", Options{ConfirmAssumedEncoding: true}); !errors.Is(err, ErrEncodingReadOnly) {
		t.Fatalf("Save mismatch = %v, want somente leitura", err)
	}
	if back, _ := os.ReadFile(path); !bytes.Equal(back, original) {
		t.Errorf("arquivo tocado: %q", back)
	}
	// Converter explicitamente libera e grava mesmo sem editar o texto.
	doc.ConvertEncoding(EncodingUTF8)
	if err := doc.Save(doc.Text, Options{}); err != nil {
		t.Fatalf("Save após converter: %v", err)
	}
	if back, _ := os.ReadFile(path); string(back) != doc.Text {
		t.Errorf("convertido = %q, want UTF-8 %q", back, doc.Text)
	}
}

func TestReopenShiftJISEditSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "arq.txt")
	original := []byte{0x82, 0xB1, 0x82, 0xF1, '\r', '\n'} // こん CRLF
	if err := os.WriteFile(path, original, 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := Load(path) // auto: assumido 1252, somente leitura
	if err != nil || !doc.Format.AssumedWindows1252 {
		t.Fatalf("auto = %+v %v", doc.Format, err)
	}
	doc, err = LoadWithEncoding(path, EncodingShiftJIS)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Text != "こん\n" {
		t.Fatalf("texto = %q", doc.Text)
	}
	if err := doc.Save("こんにちは\n", Options{}); err != nil {
		t.Fatal(err)
	}
	want := []byte{0x82, 0xB1, 0x82, 0xF1, 0x82, 0xC9, 0x82, 0xBF, 0x82, 0xCD, '\r', '\n'}
	if back, _ := os.ReadFile(path); !bytes.Equal(back, want) {
		t.Errorf("bytes = %q, want Shift_JIS CRLF %q", back, want)
	}
}

func TestConvertPreservesEOLAndBOMChoice(t *testing.T) {
	path := filepath.Join(t.TempDir(), "arq.txt")
	if err := os.WriteFile(path, []byte("ola\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	doc.ConvertEncoding(EncodingUTF16LE)
	if err := doc.Save(doc.Text, Options{}); err != nil {
		t.Fatal(err)
	}
	want := []byte{0xFF, 0xFE, 'o', 0, 'l', 0, 'a', 0, '\r', 0, '\n', 0}
	if back, _ := os.ReadFile(path); !bytes.Equal(back, want) {
		t.Errorf("convertido = %q, want UTF-16LE BOM CRLF %q", back, want)
	}
}

func TestRecoveryKeepsEncodingFlags(t *testing.T) {
	store, err := NewRecoveryStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	format := Format{Encoding: EncodingShiftJIS, LineEnding: LineEndingCRLF,
		FinalNewline: true, EncodingReadOnly: true, RoundTripMismatch: true}
	id, err := store.Write(filepath.Join(t.TempDir(), "arq.txt"), "こん\n", format, RecoveryOptions{})
	if err != nil {
		t.Fatal(err)
	}
	entry, err := store.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	if entry.Format != format || entry.Text != "こん\n" {
		t.Errorf("recovery = %+v %q, want %+v", entry.Format, entry.Text, format)
	}
}
