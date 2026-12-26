//go:build windows

package clipboard

import (
	"errors"
	"io"
	"syscall"
	"unsafe"
)

// No Windows, a API do sistema (CF_UNICODETEXT) é o caminho principal por
// não depender do suporte a OSC 52 do terminal; OSC 52 é o fallback.
func Set(text string, term io.Writer, allowOSC52 bool) error {
	if err := setWindows(text); err != nil {
		if !allowOSC52 {
			return err
		}
		return OSC52(term, text)
	}
	return nil
}

// Get lê CF_UNICODETEXT (só Ctrl+V explícito). Acima do teto recusa
// inteiro com ErrTooLarge — nunca cola parcial sem avisar.
func Get() (string, error) {
	r, _, callErr := procOpenClip.Call(0)
	if r == 0 {
		return "", callErr
	}
	defer procCloseClip.Call()
	h, _, _ := procGetClipData.Call(cfUnicodeText)
	if h == 0 {
		return "", ErrUnavailable
	}
	size, _, _ := procGlobalSize.Call(h)
	if size > uintptr(MaxBytes*2+2) {
		return "", ErrTooLarge
	}
	ptr, _, callErr := procGlobalLock.Call(h)
	if ptr == 0 {
		return "", callErr
	}
	defer procGlobalUnlock.Call(h)
	n := int(size / 2)
	// ptr vem de GlobalLock (memória do sistema), não de objeto Go.
	units := unsafe.Slice((*uint16)(ptrToPointer(ptr)), n)
	for len(units) > 0 && units[len(units)-1] == 0 {
		units = units[:len(units)-1]
	}
	text := syscall.UTF16ToString(units)
	if len(text) > MaxBytes {
		return "", ErrTooLarge
	}
	return text, nil
}

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	procOpenClip     = user32.NewProc("OpenClipboard")
	procCloseClip    = user32.NewProc("CloseClipboard")
	procEmptyClip    = user32.NewProc("EmptyClipboard")
	procSetClipData  = user32.NewProc("SetClipboardData")
	procGetClipData  = user32.NewProc("GetClipboardData")
	procGlobalAlloc  = kernel32.NewProc("GlobalAlloc")
	procGlobalLock   = kernel32.NewProc("GlobalLock")
	procGlobalUnlock = kernel32.NewProc("GlobalUnlock")
	procGlobalFree   = kernel32.NewProc("GlobalFree")
	procGlobalSize   = kernel32.NewProc("GlobalSize")
)

const (
	cfUnicodeText = 13
	gmemMoveable  = 0x0002
	gmemZeroInit  = 0x0040
)

func setWindows(text string) error {
	utf16, err := syscall.UTF16FromString(text)
	if err != nil {
		return err
	}
	r, _, callErr := procOpenClip.Call(0)
	if r == 0 {
		return callErr
	}
	defer procCloseClip.Call()
	if r, _, callErr := procEmptyClip.Call(); r == 0 {
		return callErr
	}
	size := uintptr(len(utf16) * 2)
	h, _, callErr := procGlobalAlloc.Call(gmemMoveable|gmemZeroInit, size)
	if h == 0 {
		return callErr
	}
	ptr, _, callErr := procGlobalLock.Call(h)
	if ptr == 0 {
		procGlobalFree.Call(h)
		return callErr
	}
	dst := unsafe.Slice((*uint16)(ptrToPointer(ptr)), len(utf16))
	copy(dst, utf16)
	procGlobalUnlock.Call(h)
	if r, _, callErr := procSetClipData.Call(cfUnicodeText, h); r == 0 {
		procGlobalFree.Call(h)
		if callErr != nil {
			return callErr
		}
		return errors.New("clipboard: SetClipboardData falhou")
	}
	// Sucesso: a posse da memória passa ao sistema; não liberar.
	return nil
}

// ptrToPointer reinterpreta endereço devolvido pela API do Windows.
// Conversão direta uintptr->Pointer dispara o vet (unsafeptr), pensado
// para ponteiros Go; aqui a memória é do sistema (GlobalLock).
func ptrToPointer(ptr uintptr) unsafe.Pointer {
	var p unsafe.Pointer
	*(*uintptr)(unsafe.Pointer(&p)) = ptr
	return p
}
