package clipboard

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestOSC52EscapesContent(t *testing.T) {
	var b bytes.Buffer
	if err := OSC52(&b, "a\x1b]52;c;evil\x07ç"); err != nil {
		t.Fatal(err)
	}
	got := b.String()
	if !strings.HasPrefix(got, "\x1b]52;c;") || !strings.HasSuffix(got, "\x07") {
		t.Fatalf("sequência inesperada: %q", got)
	}
	if strings.Count(got, "\x1b") != 1 || strings.Contains(got, "evil") {
		t.Fatalf("conteúdo vazou sem base64: %q", got)
	}
}

func TestOSC52TooLarge(t *testing.T) {
	var b bytes.Buffer
	if err := OSC52(&b, strings.Repeat("a", MaxBytes+1)); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err=%v", err)
	}
	if b.Len() != 0 {
		t.Fatal("nada deveria ser escrito")
	}
}

func TestFallback(t *testing.T) {
	called := false
	err := SetWithFallback("x",
		func(string) error { return errors.New("api falhou") },
		func(string) error { called = true; return nil })
	if err != nil || !called {
		t.Fatalf("err=%v called=%v", err, called)
	}
	called = false
	err = SetWithFallback("x",
		func(string) error { return nil },
		func(string) error { called = true; return nil })
	if err != nil || called {
		t.Fatalf("fallback não deveria rodar: err=%v called=%v", err, called)
	}
}

func TestOSC52OffByDefault(t *testing.T) {
	var b bytes.Buffer
	if err := Set("x", &b, false); err == nil || b.Len() != 0 {
		t.Fatalf("OSC52 deveria estar desligado: err=%v buf=%q", err, b.String())
	}
}
