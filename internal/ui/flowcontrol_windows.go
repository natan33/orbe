//go:build windows

package ui

import (
	"fmt"
	"syscall"
	"unsafe"
)

// Windows: limpa ENABLE_PROCESSED_INPUT no modo de entrada do
// console (CONIN$, o mesmo que o tcell lê), para Ctrl+S/Ctrl+Q
// chegarem como teclas ao editor. O modo capturado na abertura é
// restaurado ao sair e ao suspender para o shell.
const enableProcessedInput = 0x0001

func windowsFlowMode(mode uint32) uint32 {
	return mode &^ enableProcessedInput
}

func disableFlowControl() (*flowGuard, error) {
	original, err := consoleInputMode()
	if err != nil {
		return nil, err
	}
	disabled := windowsFlowMode(original)
	return newFlowGuard(
		func() error { return setConsoleInputMode(disabled) },
		func() error { return setConsoleInputMode(original) },
	)
}

func withConsoleInput(fn func(handle syscall.Handle) error) error {
	handle, err := syscall.Open("CONIN$", syscall.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer syscall.Close(handle)
	return fn(handle)
}

func consoleInputMode() (uint32, error) {
	var mode uint32
	err := withConsoleInput(func(handle syscall.Handle) error {
		proc := syscall.NewLazyDLL("kernel32.dll").NewProc("GetConsoleMode")
		r, _, callErr := proc.Call(uintptr(handle), uintptr(unsafe.Pointer(&mode)))
		if r == 0 {
			return fmt.Errorf("GetConsoleMode: %w", callErr)
		}
		return nil
	})
	return mode, err
}

func setConsoleInputMode(mode uint32) error {
	return withConsoleInput(func(handle syscall.Handle) error {
		proc := syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode")
		r, _, callErr := proc.Call(uintptr(handle), uintptr(mode))
		if r == 0 {
			return fmt.Errorf("SetConsoleMode: %w", callErr)
		}
		return nil
	})
}
