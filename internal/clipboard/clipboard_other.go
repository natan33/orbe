//go:build !windows

package clipboard

import "io"

// Fora do Windows: sem leitura; gravação só via OSC 52 se opt-in.
func Set(text string, term io.Writer, allowOSC52 bool) error {
	if !allowOSC52 {
		return ErrOSC52Disabled
	}
	return OSC52(term, text)
}
func Get() (string, error) { return "", ErrUnavailable }
