package parser

import (
	"strings"

	"github.com/advpl/compiler/pkg/lexer"
)

// fonteBloco remonta o texto do bloco de código ({ ... }) como o Protheus o
// devolve em GetCBSource e em ProcName dentro do bloco (medido, sonda
// XP6CB): brancos entre tokens preservados; continuação de linha e
// comentário viram um espaço; tudo em maiúsculas, inclusive o texto das
// strings, que sai entre aspas duplas; .T./.F./.AND./.OR. ganham um espaço
// depois (e antes, se colados); .NOT. vira "!" e != vira "<>". Na macro (&)
// o texto fica como foi escrito.
func (p *Parser) fonteBloco(toks []lexer.Token) string {
	var b strings.Builder
	macro := p.fileName == "&macro"
	for i, t := range toks {
		pre, raw := t.Pre, t.Raw
		if raw == "" {
			raw = t.Value
			if t.Type == lexer.TOKEN_STRING {
				raw = `"` + raw + `"`
			}
		}
		if i == 0 {
			pre = ""
		} else if strings.Trim(pre, " \t") != "" {
			pre = " "
		}
		if macro {
			b.WriteString(pre + raw)
			continue
		}
		up := strings.ToUpper(raw)
		switch {
		case t.Type == lexer.TOKEN_STRING:
			q := `"`
			if strings.Contains(t.Value, `"`) {
				q = "'"
			}
			up = q + strings.ToUpper(t.Value) + q
		case up == ".NOT.":
			up = "!"
		case up == "!=":
			up = "<>"
		case up == ".T." || up == ".F." || up == ".AND." || up == ".OR.":
			if pre == "" {
				pre = " "
			}
			up += " "
		}
		b.WriteString(pre + up)
	}
	return b.String()
}
