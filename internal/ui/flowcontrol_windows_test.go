//go:build windows

package ui

import "testing"

func TestWindowsFlowModeClearsProcessedInput(t *testing.T) {
	const mouse, resize, extended = 0x0010, 0x0008, 0x0080
	mode := windowsFlowMode(enableProcessedInput | mouse | resize | extended)
	if mode&enableProcessedInput != 0 {
		t.Fatalf("ENABLE_PROCESSED_INPUT nao limpo: %#x", mode)
	}
	if mode != mouse|resize|extended {
		t.Fatalf("outros modos nao podem mudar: %#x", mode)
	}
}
