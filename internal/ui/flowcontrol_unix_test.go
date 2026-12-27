//go:build linux || darwin || freebsd || netbsd || openbsd || dragonfly

package ui

import (
	"testing"

	"golang.org/x/sys/unix"
)

func TestDisabledTermiosClearsIXON(t *testing.T) {
	original := unix.Termios{Iflag: unix.IXON | unix.IXOFF | unix.ICRNL}
	disabled := disabledTermios(original)
	if disabled.Iflag&unix.IXON != 0 || disabled.Iflag&unix.IXOFF != 0 {
		t.Fatalf("IXON/IXOFF nao limpos: %#x", disabled.Iflag)
	}
	if disabled.Iflag&unix.ICRNL == 0 {
		t.Fatal("outras flags nao podem mudar")
	}
	if original.Iflag&unix.IXON == 0 {
		t.Fatal("original nao pode ser alterado (restore precisa dele)")
	}
}
