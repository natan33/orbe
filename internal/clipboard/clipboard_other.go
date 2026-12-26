//go:build !windows

package clipboard

import "io"

// Fora do Windows: sem leitura; gravação só via OSC 52 se opt-in.
func Set(text string, term io.Writer, allowOSC52 bool) error {
	return setWithPrimary(text, term, allowOSC52, nil)
}
func Get() (string, error) { return "", ErrUnavailable }
