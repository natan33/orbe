package fileio

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"orbe/internal/safety"
)

// Erros do fileio. Nenhum carrega conteúdo do arquivo (SPEC.md, seção 7.3);
// caminhos dentro de erros do sistema operacional devem passar por
// safety.Visible antes de ir à tela.
var (
	ErrBinary          = errors.New("fileio: arquivo binário recusado")
	ErrInvalidEncoding = errors.New("fileio: encoding inválido")
	ErrIsDirectory     = errors.New("fileio: caminho é um diretório")
	ErrReadOnly        = errors.New("fileio: arquivo somente leitura")
	ErrHardlink        = errors.New("fileio: substituição atômica separaria os hardlinks")
	ErrChangedOnDisk   = errors.New("fileio: arquivo mudou no disco desde a abertura")
	ErrSensitive       = errors.New("fileio: arquivo sensível sem cópia de recuperação")
)

// UnrepresentableError indica um caractere do buffer sem representação no
// encoding original (Windows-1252). A mensagem não traz o caractere, para
// não vazar conteúdo de arquivo sensível em log; quem pergunta ao usuário
// usa os campos.
type UnrepresentableError struct {
	Rune   rune
	Offset int // deslocamento em bytes no texto do buffer
}

func (e *UnrepresentableError) Error() string {
	return "fileio: caractere sem representação no encoding original"
}

func (e *UnrepresentableError) Is(target error) bool {
	return target == ErrUnrepresentable
}

// ErrUnrepresentable casa com *UnrepresentableError via errors.Is.
var ErrUnrepresentable = errors.New("fileio: caractere sem representação no encoding original")

// Options reúne as confirmações que só o usuário pode dar. Sem elas, Save
// recusa e a interface pergunta (SPEC.md, seções 7.1 e 7.5).
type Options struct {
	// AllowReadOnly grava mesmo em arquivo somente leitura, preservando
	// o atributo.
	AllowReadOnly bool
	// AllowHardlinkBreak aceita que a substituição atômica separe este
	// nome dos demais hardlinks, que ficam com o conteúdo antigo.
	AllowHardlinkBreak bool
	// AllowChanged sobrescreve mesmo se o arquivo mudou, foi substituído
	// ou apareceu no disco desde a abertura (ou se SaveAs aponta para um
	// arquivo existente).
	AllowChanged bool
}

// Document é um arquivo aberto: texto do buffer, formato original e a
// identidade do arquivo no disco para revalidar antes de gravar. Não é
// seguro para uso concorrente.
type Document struct {
	Path         string // como o usuário abriu (pode ser um link)
	ResolvedPath string // destino real, para mostrar na aba
	Text         string
	Format       Format
	Sensitive    bool // padrão da seção 7.3: aviso e sem recovery
	ReadOnly     bool
	IsSymlink    bool
	HardLinks    int

	info   os.FileInfo // identidade na abertura/última gravação
	exists bool
}

// NewDocument cria o documento de uma aba nova, ainda sem arquivo. Se o
// caminho já existir no disco, Save recusa sem Options.AllowChanged — para
// arquivo existente, o caminho é Load.
func NewDocument(path string, format Format) (*Document, error) {
	if err := safety.CheckPath(path); err != nil {
		return nil, err
	}
	return &Document{
		Path:         path,
		ResolvedPath: path,
		Format:       format,
		Sensitive:    safety.IsSensitive(path),
		HardLinks:    1,
	}, nil
}

// Load lê o arquivo, detecta encoding e fim de linha e registra a
// identidade dele. Dispositivo, ADS e binário são recusados. UNC não é
// recusado aqui: confirmar UNC de origem que não seja digitação do usuário
// (safety.IsUNC) é papel de quem chama, que sabe a origem do caminho.
func Load(path string) (*Document, error) {
	if err := safety.CheckPath(path); err != nil {
		return nil, err
	}
	linkInfo, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, ErrIsDirectory
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	text, format, err := Decode(data)
	if err != nil {
		return nil, err
	}

	// Destino real para a aba: resolve o link e também pastas ligadas.
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	if err := safety.CheckPath(resolved); err != nil {
		return nil, err
	}
	return &Document{
		Path:         path,
		ResolvedPath: resolved,
		Text:         text,
		Format:       format,
		Sensitive:    safety.IsSensitive(path) || safety.IsSensitive(resolved),
		ReadOnly:     isReadOnly(info),
		IsSymlink:    linkInfo.Mode()&os.ModeSymlink != 0,
		HardLinks:    hardLinkCount(resolved, info),
		info:         info,
		exists:       true,
	}, nil
}

// Save grava text no caminho do documento, no encoding e fim de linha
// originais, de forma atômica. Antes de gravar, revalida a identidade do
// arquivo (seção 7.5): se ele mudou, foi substituído, é somente leitura ou
// tem hardlinks, recusa sem a confirmação correspondente em Options e sem
// tocar no disco. Link simbólico é seguido até o destino, que é onde a
// gravação acontece; o link em si nunca é substituído.
func (d *Document) Save(text string, opts Options) error {
	return d.saveTo(d.Path, text, opts)
}

// SaveAs grava em outro caminho e passa a apontar para ele. Sobrescrever um
// arquivo existente exige Options.AllowChanged, após a confirmação da
// interface.
func (d *Document) SaveAs(path, text string, opts Options) error {
	return d.saveTo(path, text, opts)
}

func (d *Document) saveTo(path, text string, opts Options) error {
	resolved, exists, info, err := resolveForWrite(path)
	if err != nil {
		return err
	}
	if exists && info.IsDir() {
		return ErrIsDirectory
	}
	sameAsLoaded := d.exists && exists && os.SameFile(d.info, info)
	if exists && !sameAsLoaded && !opts.AllowChanged {
		// Arquivo novo que apareceu, arquivo substituído por outro ou
		// SaveAs sobre arquivo existente.
		return ErrChangedOnDisk
	}
	if sameAsLoaded && !opts.AllowChanged &&
		(info.Size() != d.info.Size() || !info.ModTime().Equal(d.info.ModTime())) {
		return ErrChangedOnDisk
	}
	if exists && isReadOnly(info) && !opts.AllowReadOnly {
		return ErrReadOnly
	}
	hardLinks := 1
	if exists {
		hardLinks = hardLinkCount(resolved, info)
		if hardLinks > 1 && !opts.AllowHardlinkBreak {
			return fmt.Errorf("%w: %d nomes", ErrHardlink, hardLinks)
		}
	}

	// Codifica antes de tocar no disco: caractere sem representação ou
	// NUL no buffer não pode deixar temporário nem arquivo pela metade.
	data, err := Encode(text, d.Format)
	if err != nil {
		return err
	}
	perm := os.FileMode(0o644)
	if safety.IsSensitive(path) || safety.IsSensitive(resolved) {
		perm = 0o600
	}
	if exists {
		perm = info.Mode().Perm()
	}
	if err := atomicWrite(resolved, data, perm, exists); err != nil {
		return err
	}

	// Atualiza a identidade para a próxima gravação não acusar a nossa
	// própria escrita como mudança externa.
	newInfo, err := os.Stat(resolved)
	if err != nil {
		return err
	}
	linkInfo, err := os.Lstat(path)
	if err != nil {
		return err
	}
	d.Path = path
	d.ResolvedPath = resolved
	if real, err := filepath.EvalSymlinks(resolved); err == nil {
		d.ResolvedPath = real
	}
	d.Text = text
	d.Format.FinalNewline = hasFinalNewline(text)
	d.Format.AssumedWindows1252 = false // agora o encoding é o gravado
	d.Sensitive = safety.IsSensitive(path) || safety.IsSensitive(resolved)
	d.ReadOnly = isReadOnly(newInfo)
	d.IsSymlink = linkInfo.Mode()&os.ModeSymlink != 0
	d.HardLinks = hardLinkCount(resolved, newInfo)
	d.info = newInfo
	d.exists = true
	return nil
}

func isReadOnly(info os.FileInfo) bool {
	// No Windows, o Go traduz FILE_ATTRIBUTE_READONLY para 0444; no Unix,
	// vale o bit de escrita do dono.
	return info.Mode().Perm()&0o200 == 0
}

// ChangedOnDisk diz se o arquivo mudou/foi substituído/apareceu desde a
// abertura ou última gravação (comparação por identidade, tamanho e mtime).
func (d *Document) ChangedOnDisk() bool {
	if d.Path == "" {
		return false
	}
	info, err := os.Stat(d.Path)
	if err != nil {
		return d.exists // sumiu depois de existir
	}
	if !d.exists {
		return true // apareceu
	}
	return !os.SameFile(d.info, info) || info.Size() != d.info.Size() ||
		!info.ModTime().Equal(d.info.ModTime())
}
