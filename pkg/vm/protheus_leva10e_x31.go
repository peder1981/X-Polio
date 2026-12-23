package vm

// Leva 10 (frente E) — atualização do dicionário: X31UpdTable acerta a tabela
// física pelo SX3; X31UpdHlp (help de campo) e FWTableAtt (visões e gráficos
// do browse) não têm efeito fora do Protheus.

import (
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// l10eX31UpdTable cria a tabela física do alias pelos campos reais do SX3 (com
// R_E_C_N_O_, D_E_L_E_T_ e R_E_C_D_E_L_) ou, se já existe, acrescenta as
// colunas que faltam. Campo virtual não vira coluna. Nunca apaga nem altera
// coluna existente.
func (v *VM) l10eX31UpdTable(alias string) error {
	alias = strings.ToUpper(strings.TrimSpace(alias))
	campos, err := v.sx3Campos(alias)
	if err != nil || len(campos) == 0 {
		return err
	}
	eng, ok := v.tcSQLEngine()
	if !ok {
		return nil
	}
	r, err := v.callNat("RETSQLNAME", advplrt.NewString(alias))
	if err != nil {
		return err
	}
	fis := strings.ToUpper(strings.TrimSpace(advplrt.ToString(r)))
	if !identRe.MatchString(fis) {
		return advplrt.NewError("X31UpdTable: nome físico inválido " + fis)
	}
	var campoVals [][]advplrt.Value
	for _, c := range campos {
		if c.virtual || !identRe.MatchString(c.campo) {
			continue
		}
		campoVals = append(campoVals, []advplrt.Value{advplrt.NewString(c.campo), advplrt.NewString(c.tipo),
			advplrt.NewNumber(float64(c.tam)), advplrt.NewNumber(float64(c.dec))})
	}
	var ultimo error
	for _, memo := range []string{"TEXT", "CLOB"} { // CLOB: Oracle
		if tableExists(eng, fis) {
			tem := tableCols(eng, fis)
			for _, f := range campoVals {
				col, e := tmpColumn(f, memo)
				if e != nil {
					return advplrt.NewError("X31UpdTable " + alias + ": " + e.Error())
				}
				if tem[strings.ToUpper(advplrt.ToString(f[0]))] {
					continue
				}
				if ultimo = eng.Exec("ALTER TABLE " + fis + " ADD " + col); ultimo != nil {
					break
				}
			}
		} else {
			cols := []string{"R_E_C_N_O_ INTEGER PRIMARY KEY", "D_E_L_E_T_ VARCHAR(1) DEFAULT ' '", "R_E_C_D_E_L_ INTEGER DEFAULT 0"}
			for _, f := range campoVals {
				col, e := tmpColumn(f, memo)
				if e != nil {
					return advplrt.NewError("X31UpdTable " + alias + ": " + e.Error())
				}
				cols = append(cols, col)
			}
			ultimo = eng.Exec("CREATE TABLE " + fis + " (" + strings.Join(cols, ", ") + ")")
		}
		if ultimo == nil {
			return nil
		}
	}
	return advplrt.NewError("X31UpdTable " + alias + ": " + ultimo.Error())
}

// l10eTableAtt é o FWTableAtt: guarda alias, visões e gráficos nas
// propriedades cAlias, aViews e aCharts (medido: nascem "" e {}; os três
// métodos devolvem NIL).
type l10eTableAtt struct{}

func (l10eTableAtt) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	add := func(prop string) {
		a, _ := obj.Props[prop].(*advplrt.ArrayValue)
		if a == nil {
			a = advplrt.NewArray(nil)
			obj.SetProp(prop, a)
		}
		a.Elements = append(a.Elements, getArg(args, 0))
	}
	switch method {
	case "NEW":
		obj.SetProp("CALIAS", advplrt.NewString(""))
		obj.SetProp("AVIEWS", advplrt.NewArray(nil))
		obj.SetProp("ACHARTS", advplrt.NewArray(nil))
		return obj, nil
	case "SETALIAS":
		obj.SetProp("CALIAS", getArg(args, 0))
	case "ADDVIEW":
		add("AVIEWS")
	case "ADDCHART":
		add("ACHARTS")
	}
	return advplrt.Nil, nil
}

func l10eNewTableAtt() *advplrt.ObjectValue {
	obj := advplrt.NewObject("FWTableAtt", nil)
	obj.Native = l10eTableAtt{}
	return obj
}

func init() { registerNativeBase("FWTABLEATT", l10eNewTableAtt) }

func (v *VM) registerLeva10eX31(n map[string]nativeFn) {
	n["X31UPDTABLE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, v.l10eX31UpdTable(getArgString(args, 0, ""))
	}
	// ponytail: o Protheus grava o help no dicionário de ajuda; aqui não há
	// ajuda de campo, então só devolve NIL (retorno não medido).
	n["X31UPDHLP"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	n["FWTABLEATT"] = func(args []advplrt.Value) (advplrt.Value, error) { return l10eNewTableAtt(), nil }
}
