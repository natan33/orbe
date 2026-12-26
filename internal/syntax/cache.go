package syntax

import "hash/fnv"

// Cache guarda o último highlight calculado. A ui redesenha a cada tecla e
// a cada evento de mouse; sem cache, o Chroma releria o arquivo inteiro em
// todos os quadros. A chave é hash do texto + linguagem + tamanho: mudou
// qualquer byte, recalcula. Acima de MaxHighlightBytes nem calcula.
type Cache struct {
	hash  uint64
	size  int
	lang  Language
	spans []Span
	Hits  int
	Miss  int
}

func hashText(text string, lang Language) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(lang))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(text))
	return h.Sum64()
}

// Highlight devolve os spans, reutilizando o cache quando o texto visível
// não mudou. Devolve nil acima de MaxHighlightBytes (SPEC seção 9).
func (c *Cache) Highlight(text string, lang Language) []Span {
	if len(text) > MaxHighlightBytes {
		c.spans, c.size = nil, len(text)
		return nil
	}
	h := hashText(text, lang)
	if c.spans != nil && c.hash == h && c.size == len(text) && c.lang == lang {
		c.Hits++
		return c.spans
	}
	c.Miss++
	c.hash, c.size, c.lang = h, len(text), lang
	c.spans = Highlight(text, lang)
	return c.spans
}

// Disabled informa se o tamanho desliga o highlight, para a ui avisar.
func Disabled(size int) bool { return size > MaxHighlightBytes }
