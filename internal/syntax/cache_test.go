package syntax

import (
	"strings"
	"testing"
)

func TestCacheHitMiss(t *testing.T) {
	c := &Cache{}
	a := c.Highlight("x = 1\n", Python)
	b := c.Highlight("x = 1\n", Python)
	if len(a) == 0 || len(b) == 0 || c.Hits != 1 || c.Miss != 1 {
		t.Fatalf("hits=%d miss=%d spans=%d/%d", c.Hits, c.Miss, len(a), len(b))
	}
	c.Highlight("x = 2\n", Python)
	c.Highlight("x = 2\n", Go)
	if c.Miss != 3 {
		t.Fatalf("mudança de texto/linguagem deveria recalcular: miss=%d", c.Miss)
	}
}

func TestCacheDesligaAcima2MB(t *testing.T) {
	c := &Cache{}
	big := strings.Repeat("# a\n", (MaxHighlightBytes/4)+1)
	if spans := c.Highlight(big, Python); spans != nil {
		t.Fatalf("acima de 2 MB deveria ser nil, deu %d spans", len(spans))
	}
	if !Disabled(len(big)) || Disabled(MaxHighlightBytes) {
		t.Fatal("Disabled incorreto no limite")
	}
}
