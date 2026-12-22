package lexer

import "testing"

// `. And.` / `.AND .` / `. Or .` valem como .AND./.OR. (fontes padrão do
// Protheus escrevem assim); `.` seguido de outra coisa continua ponto.
func TestOperadorLogicoComEspacoNoPonto(t *testing.T) {
	casos := map[string]TokenType{
		"a . And. b": TOKEN_DOT_AND,
		"a .AND . b": TOKEN_DOT_AND,
		"a . Or . b": TOKEN_DOT_OR,
		"a .AND. b":  TOKEN_DOT_AND,
		"a . Not. b": TOKEN_DOT_NOT,
	}
	for src, want := range casos {
		toks, err := Tokenize(src, "t.prw")
		if err != nil {
			t.Fatal(err)
		}
		if len(toks) != 4 || toks[1].Type != want {
			t.Errorf("%q: tokens = %v", src, toks)
		}
	}
	// `x . Andar` não é operador: o ponto fica como está
	toks, _ := Tokenize("a . Andar", "t.prw")
	for _, tk := range toks {
		if tk.Type == TOKEN_DOT_AND {
			t.Errorf("`. Andar` virou .AND.: %v", toks)
		}
	}
}
