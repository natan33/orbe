//go:build windows

package fileio

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

// Sem dependência nova: kernel32 via syscall, como a SPEC.md pede
// (ReplaceFileW para arquivo existente, MoveFileEx para arquivo novo).
var (
	kernel32                    = syscall.NewLazyDLL("kernel32.dll")
	procReplaceFileW            = kernel32.NewProc("ReplaceFileW")
	procMoveFileExW             = kernel32.NewProc("MoveFileExW")
	procGetFileAttributesW      = kernel32.NewProc("GetFileAttributesW")
	procSetFileAttributesW      = kernel32.NewProc("SetFileAttributesW")
	procGetFileInformationByHnd = kernel32.NewProc("GetFileInformationByHandle")
)

const (
	replaceFileWriteThrough = 0x00000001 // REPLACEFILE_WRITE_THROUGH
	moveFileWriteThrough    = 0x00000008 // MOVEFILE_WRITE_THROUGH
	fileAttributeReadOnly   = 0x00000001 // FILE_ATTRIBUTE_READONLY
	invalidFileAttributes   = 0xFFFFFFFF // INVALID_FILE_ATTRIBUTES
)

// platformReplace substitui dest pelo temporário. ReplaceFileW preserva
// atributos e ACL do arquivo original; para arquivo novo, MoveFileEx sem
// MOVEFILE_REPLACE_EXISTING falha se o destino apareceu no meio do caminho,
// em vez de sobrescrever o arquivo de outra pessoa.
// win32Path absolutiza caminho longo e aplica o prefixo \\?\ para as
// chamadas diretas ao kernel32 passarem do MAX_PATH.
func win32Path(path string) string {
	if len([]rune(path)) >= 240 && !filepath.IsAbs(path) {
		if abs, err := filepath.Abs(path); err == nil {
			path = abs
		}
	}
	return windowsExtendedPath(path)
}

func moveFileEx(tempPtr, destPtr *uint16) error {
	r, _, callErr := procMoveFileExW.Call(
		uintptr(unsafe.Pointer(tempPtr)),
		uintptr(unsafe.Pointer(destPtr)),
		uintptr(moveFileWriteThrough),
	)
	if r == 0 {
		return callError(callErr)
	}
	return nil
}

func platformReplace(temp, dest string, exists bool) error {
	tempPtr, err := syscall.UTF16PtrFromString(win32Path(temp))
	if err != nil {
		return err
	}
	destPtr, err := syscall.UTF16PtrFromString(win32Path(dest))
	if err != nil {
		return err
	}
	if !exists {
		// Arquivo novo: ReplaceFileW exige destino existente, então o
		// caminho é MoveFileEx sem REPLACE_EXISTING (ver acima).
		return moveFileEx(tempPtr, destPtr)
	}

	// ReplaceFileW não substitui arquivo somente leitura. Document.Save só
	// chega aqui com confirmação do usuário (Options.AllowReadOnly); o
	// atributo é limpo para a troca e reaplicado depois, ou restaurado em
	// caso de falha, para não alterar o arquivo em silêncio.
	attrs, attrErr := getFileAttributes(destPtr)
	readOnly := attrErr == nil && attrs&fileAttributeReadOnly != 0
	if readOnly {
		if err := setFileAttributes(destPtr, attrs&^fileAttributeReadOnly); err != nil {
			return err
		}
	}
	r, _, callErr := procReplaceFileW.Call(
		uintptr(unsafe.Pointer(destPtr)),
		uintptr(unsafe.Pointer(tempPtr)),
		0, // sem arquivo de backup
		uintptr(replaceFileWriteThrough),
		0, 0,
	)
	if r == 0 {
		err := callError(callErr)
		// Fallback arquivo novo: o destino sumiu entre a revalidação e a
		// troca (ReplaceFileW: ERROR_FILE_NOT_FOUND). MoveFileEx sem
		// REPLACE_EXISTING cria o arquivo; se outro apareceu no lugar,
		// ele falha e o erro sobe (vira ErrChangedOnDisk no chamador).
		var errno syscall.Errno
		if errors.As(err, &errno) && errno == 2 {
			if moveErr := moveFileEx(tempPtr, destPtr); moveErr != nil {
				return moveErr
			}
			if readOnly {
				setFileAttributes(destPtr, attrs)
			}
			return nil
		}
		if readOnly {
			setFileAttributes(destPtr, attrs) // restaura no original intacto
		}
		return err
	}
	if readOnly {
		setFileAttributes(destPtr, attrs) // reaplica no arquivo novo
	}
	return nil
}

// applyPerm no Windows é intencionalmente vazio: o temporário nasce com a
// ACL herdada da pasta e ReplaceFileW preserva atributos e ACL do original.
// Chmod aqui só ligaria o bit de somente leitura no temporário e quebraria
// a substituição.
func applyPerm(f *os.File, perm os.FileMode) error { return nil }

// syncDir no Windows é dispensável: REPLACEFILE_WRITE_THROUGH e
// MOVEFILE_WRITE_THROUGH já forçam a escrita.
func syncDir(dir string) {}

type byHandleFileInformation struct {
	FileAttributes     uint32
	CreationTime       syscall.Filetime
	LastAccessTime     syscall.Filetime
	LastWriteTime      syscall.Filetime
	VolumeSerialNumber uint32
	FileSizeHigh       uint32
	FileSizeLow        uint32
	NumberOfLinks      uint32
	FileIndexHigh      uint32
	FileIndexLow       uint32
}

func hardLinkCount(path string, info os.FileInfo) int {
	f, err := os.Open(path)
	if err != nil {
		return 1
	}
	defer f.Close()
	var data byHandleFileInformation
	r, _, _ := procGetFileInformationByHnd.Call(
		f.Fd(),
		uintptr(unsafe.Pointer(&data)),
	)
	if r == 0 || data.NumberOfLinks == 0 {
		return 1
	}
	return int(data.NumberOfLinks)
}

func getFileAttributes(pathPtr *uint16) (uint32, error) {
	r, _, callErr := procGetFileAttributesW.Call(uintptr(unsafe.Pointer(pathPtr)))
	if uint32(r) == invalidFileAttributes {
		return 0, callError(callErr)
	}
	return uint32(r), nil
}

func setFileAttributes(pathPtr *uint16, attrs uint32) error {
	r, _, callErr := procSetFileAttributesW.Call(
		uintptr(unsafe.Pointer(pathPtr)),
		uintptr(attrs),
	)
	if r == 0 {
		return callError(callErr)
	}
	return nil
}

func callError(err error) error {
	if err != nil {
		return err
	}
	return errors.New("fileio: chamada ao kernel32 falhou")
}
