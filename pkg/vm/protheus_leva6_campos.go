package vm

import advplrt "github.com/advpl/compiler/pkg/runtime"

// campoPorPosicao devolve o nome do campo na posição 1-based da área
// corrente, ou "" sem área/fora da faixa (FieldGet/FieldPut/FieldName).
func (v *VM) campoPorPosicao(pos advplrt.Value) string {
	if v.dbEngine == nil || v.currentAlias == "" {
		return ""
	}
	e, ok := v.dbEngine.(interface{ FieldName(int) string })
	if !ok {
		return ""
	}
	return e.FieldName(int(advplrt.ToFloat(pos)))
}
