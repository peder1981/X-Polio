package vm

import (
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// campoDeMacro: nome do campo de `ALIAS->&(expr)`, calculado em execução.
// O texto da macro pode trazer o próprio alias (`&("SA1->A1_COD")`).
func campoDeMacro(aliasFixo string, nome advplrt.Value) (string, string) {
	n := strings.TrimSpace(advplrt.ToString(nome))
	if a, f, ok := strings.Cut(n, "->"); ok {
		return strings.TrimSpace(a), strings.TrimSpace(f)
	}
	return aliasFixo, n
}

// nomeMemvarDeMacro: nome da variável de memória de `M->&(expr)`.
func nomeMemvarDeMacro(nome advplrt.Value) string {
	n := strings.ToUpper(strings.TrimSpace(advplrt.ToString(nome)))
	for _, p := range []string{"M->", "MEMVAR->"} {
		n = strings.TrimSpace(strings.TrimPrefix(n, p))
	}
	return n
}

// macroGrava executa `&(src) := val`: o texto da macro é o alvo da
// atribuição (variável, ALIAS->CAMPO, elemento de array...). Compila um
// bloco `{|v| src := v}` com as Local do chamador visíveis e o executa.
func (v *VM) macroGrava(src string, val advplrt.Value) error {
	alvo := strings.TrimSpace(src)
	if alvo == "" {
		return advplrt.NewError("macro vazia como alvo de atribuição")
	}
	blk, err := v.evalMacroLocais("{|XPMACROVAL| "+alvo+" := XPMACROVAL}", v.current)
	if err != nil {
		if ev, ok := err.(*advplrt.ErrorValue); ok {
			return ev
		}
		return advplrt.NewError("alvo de macro inválido: " + alvo)
	}
	_, err = v.callBlockSync(blk, val)
	return err
}
