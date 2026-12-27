package fileio

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
)

type sample struct {
	name   string
	data   []byte
	text   string
	format Format
}

var samples = []sample{
	{"vazio", nil, "", Format{EncodingUTF8, LineEndingNone, false, false, false, false}},
	{"ascii lf", []byte("ola\nmundo\n"), "ola\nmundo\n",
		Format{EncodingUTF8, LineEndingLF, true, false, false, false}},
	{"sem quebra final", []byte("ola"), "ola",
		Format{EncodingUTF8, LineEndingNone, false, false, false, false}},
	{"crlf uniforme", []byte("ola\r\nmundo\r\n"), "ola\nmundo\n",
		Format{EncodingUTF8, LineEndingCRLF, true, false, false, false}},
	{"crlf sem quebra final", []byte("ola\r\nmundo"), "ola\nmundo",
		Format{EncodingUTF8, LineEndingCRLF, false, false, false, false}},
	{"misto", []byte("a\r\nb\nc"), "a\r\nb\nc",
		Format{EncodingUTF8, LineEndingMixed, false, false, false, false}},
	{"misto com quebra final", []byte("a\nb\r\n"), "a\nb\r\n",
		Format{EncodingUTF8, LineEndingMixed, true, false, false, false}},
	{"cr solto", []byte("a\rb\r"), "a\rb\r",
		Format{EncodingUTF8, LineEndingMixed, true, false, false, false}},
	{"utf8 acentos e emoji", []byte("ação 🙂\n"), "ação 🙂\n",
		Format{EncodingUTF8, LineEndingLF, true, false, false, false}},
	{"utf8 bom", []byte("\xef\xbb\xbfa\xc3\xa7\xc3\xa3o\n"), "ação\n",
		Format{EncodingUTF8BOM, LineEndingLF, true, false, false, false}},
	{"utf8 só bom", []byte{0xEF, 0xBB, 0xBF}, "",
		Format{EncodingUTF8BOM, LineEndingNone, false, false, false, false}},
	{"utf16le crlf", []byte{
		0xFF, 0xFE, 'a', 0, 0xE7, 0, 0xE3, 0, 'o', 0, '\r', 0, '\n', 0,
	}, "ação\n", Format{EncodingUTF16LE, LineEndingCRLF, true, false, false, false}},
	{"utf16be emoji", []byte{
		0xFE, 0xFF, 0, 0xE9, 0xD8, 0x3D, 0xDE, 0x42, 0, '\n',
	}, "é🙂\n", Format{EncodingUTF16BE, LineEndingLF, true, false, false, false}},
	{"utf16le só bom", []byte{0xFF, 0xFE}, "",
		Format{EncodingUTF16LE, LineEndingNone, false, false, false, false}},
	{"utf16be só bom", []byte{0xFE, 0xFF}, "",
		Format{EncodingUTF16BE, LineEndingNone, false, false, false, false}},
	{"windows-1252", []byte{'a', 0xE7, 0xE3, 'o', ' ', 0x80, '\r', '\n'},
		"ação €\n", Format{EncodingWindows1252, LineEndingCRLF, true, true, true, false}},
	{"windows-1252 indefinido", []byte{'a', 0x81, 'b', '\n'}, "a\u0081b\n",
		Format{EncodingWindows1252, LineEndingLF, true, true, true, false}},
	{"windows-1252 aspas", []byte{0x93, 'o', 'i', 0x94, '\n'}, "“oi”\n",
		Format{EncodingWindows1252, LineEndingLF, true, true, true, false}},
}

func TestDecodeEncodeRoundTrip(t *testing.T) {
	for _, s := range samples {
		t.Run(s.name, func(t *testing.T) {
			text, format, err := Decode(s.data)
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			if text != s.text {
				t.Errorf("texto = %q, want %q", text, s.text)
			}
			if format != s.format {
				t.Errorf("formato = %+v, want %+v", format, s.format)
			}
			back, err := Encode(text, format)
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			if !bytes.Equal(back, s.data) {
				t.Errorf("bytes = %q, want idênticos a %q", back, s.data)
			}
		})
	}
}

func TestDecodeBinaryAndInvalid(t *testing.T) {
	binary := [][]byte{
		[]byte("a\x00b"),
		{0xFF, 0xFE, 'a', 0, 0, 0}, // NUL como caractere em UTF-16
		{0xEF, 0xBB, 0xBF, 'a', 0}, // NUL após BOM UTF-8
		{'a', 0, 'b', 0},           // UTF-16 sem BOM: NUL, binário
	}
	for _, data := range binary {
		if _, _, err := Decode(data); !errors.Is(err, ErrBinary) {
			t.Errorf("Decode(%q) = %v, want ErrBinary", data, err)
		}
	}
	invalid := [][]byte{
		{0xEF, 0xBB, 0xBF, 0xE7, 0xE3},    // BOM UTF-8, resto inválido
		{0xFF, 0xFE, 'a'},                 // UTF-16 ímpar
		{0xFF, 0xFE, 0x3D, 0xD8, 'a', 0},  // surrogate alto sem par
		{0xFE, 0xFF, 0xDE, 0x42},          // surrogate baixo sozinho
		{0xFF, 0xFE, 0, 0, 'a', 0},        // UTF-32 LE truncado
		{0, 0, 0xFE, 0xFF, 0, 0x11, 0, 0}, // UTF-32 BE code point > U+10FFFF
	}
	for _, data := range invalid {
		if _, _, err := Decode(data); !errors.Is(err, ErrInvalidEncoding) {
			t.Errorf("Decode(%q) = %v, want ErrInvalidEncoding", data, err)
		}
	}
}

func TestEncodeErrors(t *testing.T) {
	win := Format{Encoding: EncodingWindows1252, LineEnding: LineEndingLF}
	_, err := Encode("ação 🙂", win)
	var unrep *UnrepresentableError
	if !errors.As(err, &unrep) || !errors.Is(err, ErrUnrepresentable) {
		t.Fatalf("Encode emoji em 1252 = %v, want UnrepresentableError", err)
	}
	if unrep.Rune != '🙂' || unrep.Offset != len("ação ") {
		t.Errorf("UnrepresentableError = %+v, want rune 🙂 no offset %d", unrep, len("ação "))
	}
	if _, err := Encode("a\xffb", Format{}); !errors.Is(err, ErrInvalidEncoding) {
		t.Errorf("Encode UTF-8 inválido = %v, want ErrInvalidEncoding", err)
	}
	if _, err := Encode("a\x00b", Format{}); !errors.Is(err, ErrBinary) {
		t.Errorf("Encode com NUL = %v, want ErrBinary", err)
	}
	if _, err := Encode("a", Format{Encoding: Encoding(99)}); !errors.Is(err, ErrInvalidEncoding) {
		t.Errorf("Encode encoding desconhecido = %v, want ErrInvalidEncoding", err)
	}
}

func TestEncodeLineEndings(t *testing.T) {
	crlf := Format{Encoding: EncodingUTF8, LineEnding: LineEndingCRLF, FinalNewline: true}
	// CRLF colado no buffer não duplica o CR; quebra final removida na
	// edição é respeitada, não forçada pelo formato original.
	got, err := Encode("a\r\nb", crlf)
	if err != nil || string(got) != "a\r\nb" {
		t.Errorf("Encode CRLF = %q, %v; want %q", got, err, "a\r\nb")
	}
	mixed := Format{Encoding: EncodingUTF8, LineEnding: LineEndingMixed}
	got, err = Encode("a\r\nb\nc\n", mixed)
	if err != nil || string(got) != "a\r\nb\nc\n" {
		t.Errorf("Encode misto = %q, %v; want verbatim", got, err)
	}
}

// Marco 2 da SPEC.md: abrir e salvar sem editar gera bytes idênticos.
func TestLoadSaveIdenticalBytes(t *testing.T) {
	for _, s := range samples {
		t.Run(s.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "arq.txt")
			if err := os.WriteFile(path, s.data, 0o644); err != nil {
				t.Fatal(err)
			}
			doc, err := Load(path)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if doc.Text != s.text || doc.Format != s.format {
				t.Errorf("Load = %q %+v, want %q %+v", doc.Text, doc.Format, s.text, s.format)
			}
			if err := doc.Save(doc.Text, Options{}); err != nil {
				t.Fatalf("Save: %v", err)
			}
			back, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(back, s.data) {
				t.Errorf("bytes após salvar = %q, want idênticos a %q", back, s.data)
			}
			// Segunda gravação seguida também funciona (identidade nova);
			// assumido exige a confirmação explícita.
			opts := Options{ConfirmAssumedEncoding: doc.Format.AssumedWindows1252}
			if err := doc.Save(doc.Text+"x", opts); err != nil {
				t.Errorf("segundo Save: %v", err)
			}
		})
	}
}

func TestLoadRefusals(t *testing.T) {
	dir := t.TempDir()
	if _, err := Load(dir); !errors.Is(err, ErrIsDirectory) {
		t.Errorf("Load(pasta) = %v, want ErrIsDirectory", err)
	}
	if _, err := Load(filepath.Join(dir, "nao-existe.txt")); !os.IsNotExist(err) {
		t.Errorf("Load(inexistente) = %v, want não-existe", err)
	}
	for _, p := range []string{"CON.txt", "NUL", "arq.txt:oculto", `\\.\COM1`} {
		if _, err := Load(p); err == nil {
			t.Errorf("Load(%q) sem erro, want recusa de dispositivo/ADS", p)
		}
		if _, err := NewDocument(p, Format{}); err == nil {
			t.Errorf("NewDocument(%q) sem erro, want recusa", p)
		}
	}
	bin := filepath.Join(dir, "bin.dat")
	if err := os.WriteFile(bin, []byte{'a', 0, 'b'}, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(bin); !errors.Is(err, ErrBinary) {
		t.Errorf("Load(binário) = %v, want ErrBinary", err)
	}
}

func TestSaveNewFileAndAppearedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "novo.txt")
	doc, err := NewDocument(path, Format{Encoding: EncodingUTF8, LineEnding: LineEndingCRLF})
	if err != nil {
		t.Fatal(err)
	}
	// Outro programa cria o arquivo antes da primeira gravação.
	if err := os.WriteFile(path, []byte("de outro\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := doc.Save("meu\n", Options{}); !errors.Is(err, ErrChangedOnDisk) {
		t.Fatalf("Save sobre arquivo que apareceu = %v, want ErrChangedOnDisk", err)
	}
	if data, _ := os.ReadFile(path); string(data) != "de outro\n" {
		t.Errorf("arquivo do outro foi tocado: %q", data)
	}
	if err := doc.Save("meu\n", Options{AllowChanged: true}); err != nil {
		t.Fatalf("Save com AllowChanged: %v", err)
	}
	if data, _ := os.ReadFile(path); string(data) != "meu\r\n" {
		t.Errorf("conteúdo = %q, want CRLF %q", data, "meu\r\n")
	}
}

func TestSaveChangedAndReplacedOnDisk(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "arq.txt")
	if err := os.WriteFile(path, []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	// Mudança externa no mesmo arquivo.
	if err := os.WriteFile(path, []byte("mudado por fora, maior\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := doc.Save("minha edição\n", Options{}); !errors.Is(err, ErrChangedOnDisk) {
		t.Fatalf("Save após mudança externa = %v, want ErrChangedOnDisk", err)
	}
	if data, _ := os.ReadFile(path); string(data) != "mudado por fora, maior\n" {
		t.Errorf("mudança externa foi sobrescrita: %q", data)
	}

	// Substituição por outro arquivo (outro inode), mesmo conteúdo.
	doc, err = Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, filepath.Join(dir, "backup.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("mudado por fora, maior\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := doc.Save("minha edição\n", Options{}); !errors.Is(err, ErrChangedOnDisk) {
		t.Fatalf("Save após substituição = %v, want ErrChangedOnDisk", err)
	}
	if err := doc.Save("minha edição\n", Options{AllowChanged: true}); err != nil {
		t.Fatalf("Save com AllowChanged: %v", err)
	}
}

func TestSaveReadOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "arq.txt")
	if err := os.WriteFile(path, []byte("original\n"), 0o444); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o444); err != nil { // o umask pode ter tirado bits
		t.Fatal(err)
	}
	defer os.Chmod(path, 0o644)
	doc, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !doc.ReadOnly {
		t.Error("Load não marcou ReadOnly")
	}
	if err := doc.Save("novo\n", Options{}); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("Save somente leitura = %v, want ErrReadOnly", err)
	}
	if data, _ := os.ReadFile(path); string(data) != "original\n" {
		t.Errorf("arquivo somente leitura foi tocado: %q", data)
	}
	if err := doc.Save("novo\n", Options{AllowReadOnly: true}); err != nil {
		t.Fatalf("Save com AllowReadOnly: %v", err)
	}
	if data, _ := os.ReadFile(path); string(data) != "novo\n" {
		t.Errorf("conteúdo = %q, want %q", data, "novo\n")
	}
	if runtime.GOOS != "windows" {
		if info, _ := os.Stat(path); info.Mode().Perm() != 0o444 {
			t.Errorf("permissão = %o, want 444 preservada", info.Mode().Perm())
		}
	}
}

func TestSaveSymlinkWritesTarget(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real.txt")
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(target, []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("sem permissão para criar link simbólico: %v", err)
	}
	doc, err := Load(link)
	if err != nil {
		t.Fatal(err)
	}
	if !doc.IsSymlink {
		t.Error("Load não marcou IsSymlink")
	}
	if resolved, _ := filepath.EvalSymlinks(target); doc.ResolvedPath != resolved {
		t.Errorf("ResolvedPath = %q, want %q", doc.ResolvedPath, resolved)
	}
	if err := doc.Save("editado\n", Options{}); err != nil {
		t.Fatalf("Save pelo link: %v", err)
	}
	if info, _ := os.Lstat(link); info.Mode()&os.ModeSymlink == 0 {
		t.Error("o link foi substituído por arquivo comum")
	}
	if data, _ := os.ReadFile(target); string(data) != "editado\n" {
		t.Errorf("destino = %q, want %q", data, "editado\n")
	}
}

func TestSaveDanglingSymlinkRefused(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "ainda-nao-existe.txt")
	link := filepath.Join(dir, "link.txt")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("sem permissão para criar link simbólico: %v", err)
	}
	if _, err := Load(link); err == nil {
		t.Error("Load de link pendurado sem erro")
	}
	doc, err := NewDocument(link, Format{})
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.Save("texto\n", Options{AllowChanged: true}); err == nil {
		t.Error("Save em link pendurado sem erro")
	}
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Error("destino do link pendurado foi criado em silêncio")
	}
	if info, _ := os.Lstat(link); info.Mode()&os.ModeSymlink == 0 {
		t.Error("o link pendurado foi substituído")
	}
}

func TestSaveHardlink(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "arq.txt")
	other := filepath.Join(dir, "outro-nome.txt")
	if err := os.WriteFile(path, []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(path, other); err != nil {
		t.Skipf("sem suporte a hardlink: %v", err)
	}
	doc, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if doc.HardLinks != 2 {
		t.Fatalf("HardLinks = %d, want 2", doc.HardLinks)
	}
	if err := doc.Save("novo\n", Options{}); !errors.Is(err, ErrHardlink) {
		t.Fatalf("Save com hardlink = %v, want ErrHardlink", err)
	}
	if err := doc.Save("novo\n", Options{AllowHardlinkBreak: true}); err != nil {
		t.Fatalf("Save com AllowHardlinkBreak: %v", err)
	}
	if data, _ := os.ReadFile(other); string(data) != "original\n" {
		t.Errorf("outro nome = %q, want conteúdo antigo separado", data)
	}
	if data, _ := os.ReadFile(path); string(data) != "novo\n" {
		t.Errorf("conteúdo = %q, want %q", data, "novo\n")
	}
}

func TestSaveAs(t *testing.T) {
	dir := t.TempDir()
	orig := filepath.Join(dir, "orig.txt")
	dest := filepath.Join(dir, "destino.txt")
	if err := os.WriteFile(orig, []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, []byte("já existe\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := Load(orig)
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.SaveAs(dest, "novo\n", Options{}); !errors.Is(err, ErrChangedOnDisk) {
		t.Fatalf("SaveAs sobre existente = %v, want ErrChangedOnDisk", err)
	}
	if data, _ := os.ReadFile(dest); string(data) != "já existe\n" {
		t.Errorf("destino foi tocado: %q", data)
	}
	if err := doc.SaveAs(dest, "novo\n", Options{AllowChanged: true}); err != nil {
		t.Fatalf("SaveAs com AllowChanged: %v", err)
	}
	if doc.Path != dest {
		t.Errorf("Path = %q, want %q", doc.Path, dest)
	}
	// Depois do SaveAs, Save comum grava no destino novo.
	if err := doc.Save("de novo\n", Options{}); err != nil {
		t.Fatalf("Save após SaveAs: %v", err)
	}
	if data, _ := os.ReadFile(dest); string(data) != "de novo\n" {
		t.Errorf("destino = %q, want %q", data, "de novo\n")
	}
}

func TestSaveSensitiveNewFilePerms(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	doc, err := NewDocument(path, Format{})
	if err != nil {
		t.Fatal(err)
	}
	if !doc.Sensitive {
		t.Error(".env não marcado como sensível")
	}
	if err := doc.Save("CHAVE=valor\n", Options{}); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
			t.Errorf("permissão de sensível novo = %o, want 600", info.Mode().Perm())
		}
	}
}

func TestSaveMissingDirFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nao-existe", "arq.txt")
	doc, err := NewDocument(path, Format{})
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.Save("texto\n", Options{}); err == nil {
		t.Error("Save em pasta inexistente sem erro")
	}
	if _, err := os.Lstat(filepath.Dir(path)); !os.IsNotExist(err) {
		t.Error("pasta foi criada em silêncio")
	}
}

func TestAtomicWriteFailureKeepsOriginal(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "arq.txt")
	if err := os.WriteFile(path, []byte("original\n"), 0o640); err != nil {
		t.Fatal(err)
	}

	// Falha na substituição: original intacto, temporário na mesma pasta
	// e apagado depois.
	origReplace := replaceFile
	var tempSeen string
	replaceFile = func(temp, dest string, exists bool) error {
		tempSeen = temp
		if _, err := os.Lstat(temp); err != nil {
			t.Errorf("temporário não existe na substituição: %v", err)
		}
		return errors.New("falha simulada")
	}
	err := AtomicWriteFile(path, []byte("novo\n"))
	replaceFile = origReplace
	if err == nil {
		t.Fatal("AtomicWriteFile com falha simulada sem erro")
	}
	if filepath.Dir(tempSeen) != dir {
		t.Errorf("temporário em %q, want mesma pasta %q", tempSeen, dir)
	}
	if !strings.HasPrefix(filepath.Base(tempSeen), ".orbe-") {
		t.Errorf("temporário %q sem prefixo esperado", tempSeen)
	}
	assertOriginalAndNoTemp(t, dir, path)

	// Falha no flush: mesmo desfecho.
	origSync := syncTempFile
	syncTempFile = func(f *os.File) error { return errors.New("falha simulada") }
	err = AtomicWriteFile(path, []byte("novo\n"))
	syncTempFile = origSync
	if err == nil {
		t.Fatal("AtomicWriteFile com falha de flush sem erro")
	}
	assertOriginalAndNoTemp(t, dir, path)

	// Sucesso preserva a permissão do arquivo substituído.
	if err := AtomicWriteFile(path, []byte("novo\n")); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if info, _ := os.Stat(path); info.Mode().Perm() != 0o640 {
			t.Errorf("permissão = %o, want 640 preservada", info.Mode().Perm())
		}
	}
}

func assertOriginalAndNoTemp(t *testing.T, dir, path string) {
	t.Helper()
	if data, _ := os.ReadFile(path); string(data) != "original\n" {
		t.Errorf("original = %q, want intacto", data)
	}
	left, _ := filepath.Glob(filepath.Join(dir, ".orbe-*.tmp"))
	if len(left) != 0 {
		t.Errorf("temporários esquecidos: %v", left)
	}
}

func TestChangedOnDisk(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.txt")
	os.WriteFile(p, []byte("um\n"), 0o644)
	d, err := Load(p)
	if err != nil || d.ChangedOnDisk() {
		t.Fatalf("recém-aberto: %v", err)
	}
	os.WriteFile(p, []byte("dois dois\n"), 0o644)
	if !d.ChangedOnDisk() {
		t.Fatal("mudança externa não detectada")
	}
}

func TestReplacePartialPreservesTemp(t *testing.T) {
	for _, code := range []syscall.Errno{1176, 1177} {
		dir := t.TempDir()
		path := filepath.Join(dir, "arq.txt")
		os.WriteFile(path, []byte("original\n"), 0o644)
		orig := replaceFile
		replaceFile = func(temp, dest string, exists bool) error { return code }
		err := AtomicWriteFile(path, []byte("novo\n"))
		replaceFile = orig
		var partial *ReplacePartialError
		if !errors.As(err, &partial) {
			t.Fatalf("erro %d: %v, want ReplacePartialError", code, err)
		}
		if partial.Code != uintptr(code) || !strings.Contains(err.Error(), partial.TempPath) {
			t.Errorf("erro nao mostra codigo/caminho: %v", err)
		}
		data, readErr := os.ReadFile(partial.TempPath)
		if readErr != nil || string(data) != "novo\n" {
			t.Errorf("temporario preservado = %q, %v", data, readErr)
		}
	}
}

func TestRevalidateBeforeReplaceChanged(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "arq.txt")
	os.WriteFile(path, []byte("original\n"), 0o644)
	orig := beforeReplace
	beforeReplace = func() { os.WriteFile(path, []byte("mudou por fora, maior\n"), 0o644) }
	err := AtomicWriteFile(path, []byte("novo\n"))
	beforeReplace = orig
	if !errors.Is(err, ErrChangedOnDisk) {
		t.Fatalf("err = %v, want ErrChangedOnDisk", err)
	}
	if data, _ := os.ReadFile(path); string(data) != "mudou por fora, maior\n" {
		t.Errorf("destino tocado: %q", data)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("temporario nao apagado: %v", entries)
	}
}

func TestRevalidateParentJunctionRetarget(t *testing.T) {
	base := t.TempDir()
	realA := filepath.Join(base, "a")
	realB := filepath.Join(base, "b")
	os.MkdirAll(realA, 0o755)
	os.MkdirAll(realB, 0o755)
	os.WriteFile(filepath.Join(realA, "arq.txt"), []byte("original\n"), 0o644)
	os.WriteFile(filepath.Join(realB, "arq.txt"), []byte("original\n"), 0o644)
	link := filepath.Join(base, "link")
	if err := os.Symlink(realA, link); err != nil {
		t.Skipf("sem privilegio para symlink/junction: %v", err)
	}
	orig := beforeReplace
	beforeReplace = func() {
		os.Remove(link)
		os.Symlink(realB, link)
	}
	err := AtomicWriteFile(filepath.Join(link, "arq.txt"), []byte("novo\n"))
	beforeReplace = orig
	if !errors.Is(err, ErrChangedOnDisk) {
		t.Fatalf("err = %v, want ErrChangedOnDisk (pasta-pai redirecionada)", err)
	}
	for _, d := range []string{realA, realB} {
		if data, _ := os.ReadFile(filepath.Join(d, "arq.txt")); string(data) != "original\n" {
			t.Errorf("%s tocado: %q", d, data)
		}
	}
}
