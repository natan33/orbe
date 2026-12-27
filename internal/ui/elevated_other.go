//go:build !windows

package ui

// Fora do Windows não há UAC; rodar como root não é detectado aqui.
func processElevated() bool { return false }
