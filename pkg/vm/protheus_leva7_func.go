package vm

import (
	"fmt"
	"strconv"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// registerLeva7Natives: funções medidas no Protheus (AppServer 7.00.210324P)
// e ausentes até a leva 6.
func (v *VM) registerLeva7Natives(n map[string]nativeFn) {
	str := advplrt.NewString

	// IsMoney(cForma): .T. quando a forma é o símbolo de uma moeda.
	// Medido: "R$", "r$" e "R$ " dão .T.; "M1", "TB", "CH", "$", "" dão .F.
	// ponytail: as moedas vêm de MV_SIMB1..MV_SIMB5 (só a 1, "R$", foi
	// medida); ler MV_MOEDAS se aparecer base com mais de 5 moedas.
	n["ISMONEY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		c := strings.ToUpper(strings.TrimSpace(advplrt.ToString(getArg(args, 0))))
		if c == "" {
			return advplrt.False, nil
		}
		for i := 1; i <= 5; i++ {
			def := ""
			if i == 1 {
				def = "R$"
			}
			s, err := v.callNat("SUPERGETMV", str(fmt.Sprintf("MV_SIMB%d", i)), advplrt.False, str(def))
			if err != nil {
				return advplrt.False, err
			}
			sim := strings.ToUpper(strings.TrimSpace(advplrt.ToString(s)))
			if sim == "" {
				sim = def
			}
			if sim != "" && sim == c {
				return advplrt.True, nil
			}
		}
		return advplrt.False, nil
	}

	// FWCutOff(cTexto, [lFlag]): tira CR, LF e TAB; espaços e tamanho ficam
	// (medido: 300 caracteres continuam 300; o 2º argumento não muda nada).
	n["FWCUTOFF"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return str(strings.NewReplacer("\r", "", "\n", "", "\t", "").Replace(advplrt.ToString(getArg(args, 0)))), nil
	}

	// GetFilRecnos(cEmp, cFilDe, cFilAte): {{cFilial, nRecnoSM0}, ...} das
	// filiais da empresa na faixa, em ordem de filial (medido).
	n["GETFILRECNOS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		fis := v.sm0Phys()
		if fis == "" {
			return advplrt.NewArray(nil), nil
		}
		have := v.l4Cols(fis)
		rows, err := v.l4Rows("SELECT M0_CODFIL, R_E_C_N_O_ FROM "+fis+
			" WHERE RTRIM(M0_CODIGO) = ? AND M0_CODFIL >= ? AND M0_CODFIL <= ?"+notDel(have)+" ORDER BY M0_CODFIL",
			strings.TrimSpace(getArgString(args, 0, v.dynStr("CEMPANT"))), getArgString(args, 1, ""), getArgString(args, 2, "ZZZZZZZZZZZZ"))
		if err != nil {
			return advplrt.Nil, advplrt.NewError("GetFilRecnos: " + err.Error())
		}
		out := make([]advplrt.Value, 0, len(rows))
		for _, r := range rows {
			rec, _ := strconv.ParseFloat(rowGet(r, "R_E_C_N_O_"), 64)
			out = append(out, advplrt.NewArray([]advplrt.Value{str(rowGet(r, "M0_CODFIL")), advplrt.NewNumber(rec)}))
		}
		return advplrt.NewArray(out), nil
	}

	// SQLToTrb(cQuery, aStru, cAlias): acrescenta as linhas da consulta no
	// alias (já aberto) pelos campos de aStru, convertendo pelo tipo;
	// devolve Nil. Medido: duas chamadas acumulam (12 + 12 = 24).
	n["SQLTOTRB"] = func(args []advplrt.Value) (advplrt.Value, error) {
		q := advplrt.ToString(getArg(args, 0))
		stru, _ := getArg(args, 1).(*advplrt.ArrayValue)
		alias := strings.TrimSpace(advplrt.ToString(getArg(args, 2)))
		if stru == nil || alias == "" {
			return advplrt.Nil, advplrt.NewError("SQLToTrb: argumentos inválidos")
		}
		rows, err := v.l4Rows(q)
		if err != nil {
			return advplrt.Nil, advplrt.NewError("SQLToTrb: " + err.Error())
		}
		prev, _ := v.callNat("ALIAS")
		if _, err := v.callNat("DBSELECTAREA", str(alias)); err != nil {
			return advplrt.Nil, err
		}
		defer func() {
			if p := strings.TrimSpace(advplrt.ToString(prev)); p != "" {
				v.callNat("DBSELECTAREA", str(p))
			}
		}()
		for _, r := range rows {
			if _, err := v.callNat("DBAPPEND"); err != nil {
				return advplrt.Nil, err
			}
			for _, e := range stru.Elements {
				f, ok := e.(*advplrt.ArrayValue)
				if !ok || len(f.Elements) < 2 {
					continue
				}
				nome := strings.ToUpper(strings.TrimSpace(advplrt.ToString(f.Elements[0])))
				pos, err := v.callNat("FIELDPOS", str(nome))
				if err != nil {
					return advplrt.Nil, err
				}
				if advplrt.ToString(pos) == "0" {
					continue
				}
				val, err := v.sqlToTrbVal(rowGet(r, nome), strings.ToUpper(advplrt.ToString(f.Elements[1])))
				if err != nil {
					return advplrt.Nil, err
				}
				if _, err := v.callNat("FIELDPUT", pos, val); err != nil {
					return advplrt.Nil, err
				}
			}
			if _, err := v.callNat("MSUNLOCK"); err != nil {
				return advplrt.Nil, err
			}
		}
		return advplrt.Nil, nil
	}
}

// sqlToTrbVal converte o texto da coluna para o tipo do campo de aStru.
func (v *VM) sqlToTrbVal(s, tipo string) (advplrt.Value, error) {
	switch tipo {
	case "N":
		f, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
		return advplrt.NewNumber(f), nil
	case "D":
		return v.callNat("STOD", advplrt.NewString(strings.ReplaceAll(strings.TrimSpace(s), "-", "")))
	case "L":
		t := strings.ToUpper(strings.TrimSpace(s))
		return advplrt.NewBool(t == "T" || t == ".T." || t == "1"), nil
	}
	return advplrt.NewString(s), nil
}
