package vm

import "strings"

import advplrt "github.com/advpl/compiler/pkg/runtime"

// campoPorPosicao devolve o nome do campo na posição 1-based da área
// corrente, ou "" sem área/fora da faixa (FieldGet/FieldPut/FieldName).
func (v *VM) campoPorPosicao(pos advplrt.Value) string {
	n := int(advplrt.ToFloat(pos))
	if c := v.camposVisiveis(); n >= 1 && n <= len(c) {
		return c[n-1]
	}
	return ""
}

// campoOculto: colunas de controle que o Protheus não mostra em FCount,
// FieldName, FieldPos e DbStruct (medido): D_E_L_E_T_ e R_E_C_D_E_L_
// sempre; R_E_C_N_O_ só aparece numa área de query que o selecionou.
func (v *VM) campoOculto(nome string) bool {
	switch strings.ToUpper(strings.TrimSpace(nome)) {
	case "D_E_L_E_T_", "R_E_C_D_E_L_":
		return true
	case "R_E_C_N_O_":
		_, query := v.qryTabelas[v.dbGenAlias()]
		return !query
	}
	return false
}

// camposVisiveis: campos da área corrente na ordem física, sem os ocultos.
func (v *VM) camposVisiveis() []string {
	if v.dbEngine == nil || v.currentAlias == "" {
		return nil
	}
	e, ok := v.dbEngine.(interface{ FieldName(int) string })
	if !ok {
		return nil
	}
	var out []string
	for i := 1; ; i++ {
		c := e.FieldName(i)
		if c == "" {
			return out
		}
		if !v.campoOculto(c) {
			out = append(out, c)
		}
	}
}
