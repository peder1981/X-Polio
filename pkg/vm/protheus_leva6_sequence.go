package vm

import advplrt "github.com/advpl/compiler/pkg/runtime"

// passaErrorBlock executa o ErrorBlock() no erro de execução, como o
// Protheus: o que o bloco passar ao Break vira o erro capturado (e o valor
// do Recover Using). Só roda quando há Begin Sequence/Try ativo; sem bloco,
// o erro segue como está.
// ponytail: sem Begin Sequence o X-Polio não roda o bloco (o padrão do
// Protheus é abortar com a tela de erro de qualquer jeito).
func (v *VM) passaErrorBlock(e *advplrt.ErrorValue) *advplrt.ErrorValue {
	blk, ok := v.errorBlock.(*advplrt.CodeBlockValue)
	if !ok || e.IsBreak || v.emErrorBlock || !v.temTryAtivo() {
		return e
	}
	v.emErrorBlock = true
	defer func() { v.emErrorBlock = false }()
	_, err := v.callBlockSync(blk, e)
	if err == nil {
		return e
	}
	if ev, ok := err.(*advplrt.ErrorValue); ok {
		return ev
	}
	return advplrt.NewError(err.Error())
}

func (v *VM) temTryAtivo() bool {
	for _, f := range v.frames {
		if len(f.TryCatches) > 0 {
			return true
		}
	}
	return false
}

func (v *VM) registerLeva6Motor(n map[string]nativeFn) {
	// Break(x) dentro de bloco de código ({|e| Break(e)}): mesmo efeito do
	// comando Break — x vai para o Recover Using.
	n["BREAK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		x := getArg(args, 0)
		e := advplrt.NewError(advplrt.ToString(x))
		if ev, ok := x.(*advplrt.ErrorValue); ok {
			e.Description = ev.Description
		}
		e.Payload, e.IsBreak = x, true
		return advplrt.Nil, e
	}
}
