//go:build linux || darwin || freebsd || netbsd || openbsd || dragonfly

package ui

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

// Unix: limpa IXON (Ctrl+S/Ctrl+Q como XOFF/XON na entrada) e IXOFF
// no termios do terminal controlador. O tcell já usa modo raw, mas o
// Orbe garante explicitamente e restaura o modo capturado ao sair.
func disableFlowControl() (*flowGuard, error) {
	target, original, err := openUnixFlowTarget()
	if err != nil {
		return nil, err
	}
	disabled := disabledTermios(*original)
	return newFlowGuard(
		func() error { return target.set(&disabled) },
		func() error { return target.set(original) },
	)
}

func disabledTermios(t unix.Termios) unix.Termios {
	t.Iflag &^= unix.IXON | unix.IXOFF
	return t
}

// unixFlowTarget é o terminal a ajustar: /dev/tty (o mesmo que o
// tcell usa) ou, sem ele, o stdin. Reabre a cada ajuste para não
// segurar descritor aberto durante a sessão.
type unixFlowTarget struct {
	path string // "" usa o stdin
}

func openUnixFlowTarget() (*unixFlowTarget, *unix.Termios, error) {
	var lastErr error
	for _, target := range []*unixFlowTarget{{path: "/dev/tty"}, {}} {
		termios, err := target.get()
		if err == nil {
			return target, termios, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = errors.New("terminal não encontrado")
	}
	return nil, nil, lastErr
}

func (t *unixFlowTarget) withFD(fn func(fd int) error) error {
	if t.path == "" {
		return fn(int(os.Stdin.Fd()))
	}
	f, err := os.OpenFile(t.path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	return fn(int(f.Fd()))
}

func (t *unixFlowTarget) get() (*unix.Termios, error) {
	var termios *unix.Termios
	err := t.withFD(func(fd int) error {
		var err error
		termios, err = unix.IoctlGetTermios(fd, ioctlGetTermios)
		return err
	})
	return termios, err
}

func (t *unixFlowTarget) set(termios *unix.Termios) error {
	return t.withFD(func(fd int) error {
		return unix.IoctlSetTermios(fd, ioctlSetTermios, termios)
	})
}
