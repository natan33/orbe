package safety

import "testing"

func TestVisible(t *testing.T) {
	cases := map[string]string{
		"ação 🙂":             "ação 🙂",
		"\x1b]52;c;eA==\x07": "<U+001B>]52;c;eA==<U+0007>",
		"\u009b31m":          "<U+009B>31m",
		"a\u202Eb":           "a<U+202E>b",
		"a\u200Bb\r\x7f":     "a<U+200B>b<U+000D><U+007F>",
		"x\xffy":             "x\uFFFDy",
	}
	for in, want := range cases {
		if got := Visible(in); got != want {
			t.Errorf("Visible(%q) = %q, want %q", in, got, want)
		}
	}
}
