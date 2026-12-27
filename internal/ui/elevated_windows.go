//go:build windows

package ui

import (
	"syscall"
	"unsafe"
)

// processElevated informa se o token do processo está elevado (UAC).
// Só lê o próprio token: não pede elevação nem altera nada. Em erro,
// devolve false (sem aviso falso).
func processElevated() bool {
	advapi32 := syscall.NewLazyDLL("advapi32.dll")
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	openToken := advapi32.NewProc("OpenProcessToken")
	getInfo := advapi32.NewProc("GetTokenInformation")
	closeHandle := kernel32.NewProc("CloseHandle")
	getProcess := kernel32.NewProc("GetCurrentProcess")

	proc, _, _ := getProcess.Call()
	var token syscall.Handle
	const tokenQuery = 0x0008
	r, _, _ := openToken.Call(proc, tokenQuery, uintptr(unsafe.Pointer(&token)))
	if r == 0 {
		return false
	}
	defer closeHandle.Call(uintptr(token))
	// TokenElevation = 20; TOKEN_ELEVATION { DWORD TokenIsElevated }
	var elevation uint32
	var returned uint32
	r, _, _ = getInfo.Call(uintptr(token), 20,
		uintptr(unsafe.Pointer(&elevation)), unsafe.Sizeof(elevation),
		uintptr(unsafe.Pointer(&returned)))
	return r != 0 && elevation != 0
}
