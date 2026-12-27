//go:build !windows && !linux && !darwin && !freebsd && !netbsd && !openbsd && !dragonfly

package ui

import "errors"

// Plataforma sem ajuste conhecido: o modo raw do tcell continua
// valendo e F2 salva se Ctrl+S for consumido pelo terminal.
func disableFlowControl() (*flowGuard, error) {
	return nil, errors.New("controle de fluxo não ajustável nesta plataforma")
}
