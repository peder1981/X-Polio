package vm

import (
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// varGancho: VarSetGet(cVar, bBloco, [lApenasUpdate]). Contagem de chamadas
// medida no Protheus: leitura = 2 chamadas sem argumento (vale a última);
// escrita = 2 sem argumento e 1 com o valor. Com soUpdate a leitura é
// direta e a escrita grava o retorno do bloco.
type varGancho struct {
	blk      advplrt.Value
	soUpdate bool
}

func (g *varGancho) le(v *VM) (advplrt.Value, error) {
	var x advplrt.Value = advplrt.Nil
	for range 2 {
		r, err := v.callBlockSync(g.blk)
		if err != nil {
			return nil, err
		}
		x = r
	}
	return x, nil
}

func (g *varGancho) grava(v *VM, x advplrt.Value) (advplrt.Value, error) {
	if !g.soUpdate {
		if _, err := g.le(v); err != nil {
			return nil, err
		}
		_, err := v.callBlockSync(g.blk, x)
		return x, err
	}
	return v.callBlockSync(g.blk, x)
}

func (v *VM) registerVarSetGet(n map[string]nativeFn) {
	existe := func(nome string) (string, bool) {
		nome = strings.ToUpper(strings.TrimSpace(nome))
		_, ok := v.dynEnv[nome]
		return nome, ok
	}
	n["VARSETGET"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if !isBlock(getArg(args, 1)) {
			return nil, l10eErr("argument #1 error, expected B->U,  function VarSetGet", 1)
		}
		nome, ok := existe(advplrt.ToString(getArg(args, 0)))
		if !ok {
			return advplrt.False, nil
		}
		if v.varGanchos == nil {
			v.varGanchos = map[string]*varGancho{}
		}
		g := &varGancho{blk: getArg(args, 1), soUpdate: advplrt.ToBool(getArg(args, 2))}
		v.varGanchos[nome] = g
		if g.soUpdate {
			v.dynEnv[nome] = advplrt.Nil // medido: o valor anterior se perde
		}
		return advplrt.True, nil
	}
	// VarRef(cVar, cRef): no JOB o Protheus só devolve .T. e a variável
	// passa a ler Nil (a ligação com cRef não acontece fora da interface).
	n["VARREF"] = func(args []advplrt.Value) (advplrt.Value, error) {
		nome, ok := existe(advplrt.ToString(getArg(args, 0)))
		if !ok {
			return advplrt.False, nil
		}
		v.dynEnv[nome] = advplrt.Nil
		return advplrt.True, nil
	}
}
