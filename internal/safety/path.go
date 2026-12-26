package safety

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Erros de caminho. Nenhum deles carrega o conteúdo de arquivo algum; quem
// exibir o caminho na interface deve passá-lo por Visible antes.
var (
	ErrEmptyPath   = errors.New("safety: caminho vazio")
	ErrInvalidPath = errors.New("safety: caminho inválido")
	ErrDevicePath  = errors.New("safety: caminho de dispositivo recusado")
	ErrADSPath     = errors.New("safety: Alternate Data Stream recusado")
	ErrOutsideRoot = errors.New("safety: caminho fora da raiz esperada")
)

// IsSensitive informa se o caminho casa com os padrões de arquivo sensível
// da SPEC.md, seção 7.3. A comparação ignora maiúsculas (Windows) e aceita
// separadores "/" e "\" em qualquer plataforma, pois o caminho pode vir de
// sessão ou projeto gravados em outro sistema.
//
// Arquivo sensível: aviso no rodapé, sem cópia de recuperação (salvo opt-in
// do usuário) e conteúdo fora de logs, erros e índice de busca. Quem chama
// é responsável por essas três coisas; aqui só se classifica o caminho.
func IsSensitive(path string) bool {
	comps := splitComponents(path)
	for _, c := range comps {
		if strings.EqualFold(c, ".ssh") || strings.EqualFold(c, ".aws") {
			return true
		}
	}
	if len(comps) == 0 {
		return false
	}
	// O Windows ignora pontos e espaços no fim do nome: "chave.pem." e
	// "chave.pem " abrem o mesmo arquivo que "chave.pem".
	base := strings.ToLower(strings.TrimRight(comps[len(comps)-1], " ."))
	switch {
	case strings.HasPrefix(base, ".env"):
		return true
	case strings.HasSuffix(base, ".pem"),
		strings.HasSuffix(base, ".key"),
		strings.HasSuffix(base, ".pfx"):
		return true
	case strings.HasPrefix(base, "id_rsa"),
		strings.HasPrefix(base, "id_ed25519"),
		strings.HasPrefix(base, "credentials"):
		return true
	}
	return false
}

// IsUNC informa se o caminho é UNC (\\servidor\pasta ou //servidor/pasta).
// Caminhos de dispositivo (\\.\, \\?\) não contam como UNC. Pela SPEC.md,
// seção 7.4, UNC vindo de qualquer fonte que não seja digitação do usuário
// exige confirmação antes do acesso; quem chama decide, pois só ele sabe a
// origem do caminho.
func IsUNC(path string) bool {
	p := strings.ReplaceAll(path, `\`, "/")
	if !strings.HasPrefix(p, "//") || strings.HasPrefix(p, "///") {
		return false
	}
	rest := p[2:]
	server := rest
	if i := strings.IndexByte(rest, '/'); i >= 0 {
		server = rest[:i]
	}
	return server != "" && server != "." && server != "?"
}

// CheckPath recusa caminhos que o Orbe nunca deve abrir ou gravar, venham de
// onde vierem (SPEC.md, seção 7.4): dispositivos do Windows (CON, NUL,
// COM1, \\.\ etc.) e Alternate Data Streams (arquivo.txt:oculto).
//
// CheckPath não recusa UNC (ver IsUNC) nem caminho fora de uma raiz (ver
// CanonicalWithin): o usuário pode abrir qualquer caminho que tenha
// permissão para ler. A checagem é lexical e conservadora — um nome com ":"
// que seria válido no Linux é recusado, porque o alvo é o Windows.
func CheckPath(path string) error {
	if path == "" {
		return ErrEmptyPath
	}
	if strings.IndexByte(path, 0) >= 0 {
		return ErrInvalidPath
	}
	p := strings.ReplaceAll(path, `\`, "/")
	lower := strings.ToLower(p)
	switch {
	case strings.HasPrefix(lower, "//./"), lower == "//.",
		strings.HasPrefix(lower, "/??/"),
		strings.HasPrefix(lower, "//?/globalroot"),
		strings.HasPrefix(lower, "/device/"):
		return ErrDevicePath
	}
	// \\?\C:\... e \\?\UNC\servidor\... são formas estendidas do mesmo
	// caminho: tira-se o prefixo e o restante passa pelas mesmas checagens.
	if strings.HasPrefix(lower, "//?/unc/") {
		p = "//" + p[len("//?/unc/"):]
	} else if strings.HasPrefix(lower, "//?/") {
		p = p[len("//?/"):]
	}

	comps := splitComponents(p)
	for i, c := range comps {
		// "C:" ou "C:arquivo" no primeiro componente é unidade, não ADS.
		if i == 0 && len(c) >= 2 && c[1] == ':' && isASCIILetter(c[0]) {
			c = c[2:]
			if c == "" {
				continue
			}
		}
		if strings.IndexByte(c, ':') >= 0 {
			return ErrADSPath
		}
		if isDeviceName(c) {
			return ErrDevicePath
		}
	}
	return nil
}

// CanonicalWithin canonicaliza path (absoluto ou relativo a root) e exige
// que o resultado fique dentro de root, comparando por componentes e não
// por prefixo de texto: /projeto2 não está dentro de /projeto. Links
// simbólicos e junctions são resolvidos, inclusive o de um componente
// intermediário e o de um link pendurado (destino ainda inexistente), e a
// cauda que ainda não existe é anexada depois de resolver o ancestral que
// existe. É a checagem para caminhos vindos de projeto, recovery ou sessão
// (SPEC.md, seção 7.4).
//
// Quem chama deve usar o caminho devolvido, não o original: é ele que foi
// validado. root precisa existir e ser um diretório.
func CanonicalWithin(root, path string) (string, error) {
	if root == "" || path == "" {
		return "", ErrEmptyPath
	}
	if err := CheckPath(path); err != nil {
		return "", err
	}
	// "C:arquivo" é relativo ao diretório corrente da unidade C:, que o
	// Orbe não conhece: ambíguo demais para um caminho não digitado.
	if len(path) >= 3 && path[1] == ':' && isASCIILetter(path[0]) &&
		path[2] != '/' && path[2] != '\\' {
		return "", ErrInvalidPath
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	canonRoot, err := canonicalize(absRoot, 0)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(canonRoot)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%w: raiz não é um diretório", ErrInvalidPath)
	}

	absPath := path
	if filepath.IsAbs(path) {
		absPath = filepath.Clean(path)
	} else {
		absPath = filepath.Join(canonRoot, path)
	}
	if vol, rootVol := filepath.VolumeName(absPath), filepath.VolumeName(canonRoot); vol != "" &&
		!strings.EqualFold(vol, rootVol) {
		return "", ErrOutsideRoot
	}
	canonPath, err := canonicalize(absPath, 0)
	if err != nil {
		return "", err
	}
	if err := CheckPath(canonPath); err != nil {
		return "", err
	}
	if !withinComponents(canonRoot, canonPath) {
		return "", ErrOutsideRoot
	}
	return canonPath, nil
}

// canonicalize resolve links de absPath mesmo que a cauda não exista.
func canonicalize(absPath string, depth int) (string, error) {
	if depth > 40 {
		return "", fmt.Errorf("%w: links demais", ErrInvalidPath)
	}
	cur := absPath
	var suffix []string
	for {
		info, err := os.Lstat(cur)
		if err == nil {
			if info.Mode()&os.ModeSymlink != 0 {
				target, err := os.Readlink(cur)
				if err != nil {
					return "", err
				}
				if !filepath.IsAbs(target) {
					target = filepath.Join(filepath.Dir(cur), target)
				}
				parts := append([]string{filepath.Clean(target)}, suffix...)
				return canonicalize(filepath.Join(parts...), depth+1)
			}
			resolved, err := filepath.EvalSymlinks(cur)
			if err != nil {
				return "", err
			}
			parts := append([]string{resolved}, suffix...)
			return filepath.Join(parts...), nil
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", err
		}
		suffix = append([]string{filepath.Base(cur)}, suffix...)
		cur = parent
	}
}

// withinComponents compara por componentes. No Windows a comparação ignora
// maiúsculas; nos demais sistemas, não.
func withinComponents(root, path string) bool {
	rootComps := splitComponents(root)
	pathComps := splitComponents(path)
	if len(pathComps) < len(rootComps) {
		return false
	}
	for i, rc := range rootComps {
		pc := pathComps[i]
		if runtime.GOOS == "windows" {
			if !strings.EqualFold(rc, pc) {
				return false
			}
		} else if rc != pc {
			return false
		}
	}
	return true
}

// splitComponents quebra o caminho nos dois separadores, descartando
// componentes vazios e "." (mas mantendo ".." e nomes como ".env").
func splitComponents(path string) []string {
	fields := strings.FieldsFunc(path, func(r rune) bool {
		return r == '/' || r == '\\'
	})
	comps := fields[:0]
	for _, f := range fields {
		if f != "." {
			comps = append(comps, f)
		}
	}
	return comps
}

func isDeviceName(comp string) bool {
	// "CON.txt", "con." e "CON " são o mesmo dispositivo que "CON".
	stem := comp
	if i := strings.IndexByte(comp, '.'); i >= 0 {
		stem = comp[:i]
	}
	stem = strings.ToUpper(strings.TrimRight(stem, " "))
	switch stem {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$", "CLOCK$":
		return true
	}
	if len(stem) == 4 && stem[3] >= '1' && stem[3] <= '9' {
		prefix := stem[:3]
		return prefix == "COM" || prefix == "LPT"
	}
	return false
}

func isASCIILetter(b byte) bool {
	return ('a' <= b && b <= 'z') || ('A' <= b && b <= 'Z')
}
