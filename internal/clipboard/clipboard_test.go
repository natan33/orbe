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

// OSC 52 desligado: nada vai ao terminal em nenhuma plataforma.
// No Windows o sucesso vem da API do sistema (primary simulado aqui,
// para o teste não sobrescrever o clipboard real de quem roda);
// fora do Windows (primary nil) retorna ErrOSC52Disabled.
func TestOSC52OffByDefault(t *testing.T) {
	var b bytes.Buffer
	called := false
	primary := func(string) error { called = true; return nil }
	if err := setWithPrimary("x", &b, false, primary); err != nil || !called || b.Len() != 0 {
		t.Fatalf("Windows sem OSC52: err=%v called=%v buf=%q", err, called, b.String())
	}

	b.Reset()
	if err := setWithPrimary("x", &b, false, nil); !errors.Is(err, ErrOSC52Disabled) || b.Len() != 0 {
		t.Fatalf("sem API e sem OSC52: err=%v buf=%q", err, b.String())
	}

	// API do sistema falhou e OSC 52 desligado: erro da API, sem
	// escrever sequência no terminal.
	b.Reset()
	apiErr := errors.New("api falhou")
	if err := setWithPrimary("x", &b, false, func(string) error { return apiErr }); !errors.Is(err, apiErr) || b.Len() != 0 {
		t.Fatalf("falha da API sem OSC52: err=%v buf=%q", err, b.String())
	}

	// OSC 52 opt-in continua sendo o fallback quando a API falha.
	b.Reset()
	if err := setWithPrimary("x", &b, true, func(string) error { return apiErr }); err != nil || b.Len() == 0 {
		t.Fatalf("fallback OSC52 opt-in: err=%v buf=%q", err, b.String())
	}
}
