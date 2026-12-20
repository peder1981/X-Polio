// X-Polio — compilador AdvPL/TLPP e toolchain
// Copyright (C) 2026 Peder Munksgaard
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package vm

import (
	"fmt"
	"strconv"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// mvcField é um campo de estrutura MVC (FWFormStruct).
type mvcField struct {
	ID, Tipo, Titulo string
	Tam, Dec         int
	Virtual          bool // X3_CONTEXT = "V": não existe na tabela, não grava
}

// mvcStruct é o estado nativo de um objeto FWFormStruct.
type mvcStruct struct {
	Alias  string
	Fields []*mvcField
}

func (s *mvcStruct) field(id string) *mvcField {
	id = strings.TrimSpace(id)
	for _, f := range s.Fields {
		if strings.EqualFold(f.ID, id) {
			return f
		}
	}
	return nil
}

// colunas de sistema que não entram na estrutura do modelo
var mvcColsSistema = map[string]bool{"R_E_C_N_O_": true, "D_E_L_E_T_": true, "R_E_C_D_E_L_": true}

// fwFormStruct monta a estrutura: SX3 local se houver linhas do alias,
// senão as colunas físicas da tabela. bAval (bloco) filtra por campo.
func (v *VM) fwFormStruct(alias string, bAval advplrt.Value) (*advplrt.ObjectValue, error) {
	alias = strings.ToUpper(strings.TrimSpace(alias))
	st := &mvcStruct{Alias: alias}
	if eng, ok := v.tcSQLEngine(); ok {
		if rows, err := eng.QueryRows(
			"SELECT X3_CAMPO, X3_TIPO, X3_TAMANHO, X3_DECIMAL, X3_TITULO FROM SX3 WHERE X3_ARQUIVO = ? ORDER BY X3_ORDEM",
			alias); err == nil && len(rows) > 0 {
			for _, r := range rows {
				tam, _ := strconv.Atoi(strings.TrimSpace(rowGet(r, "X3_TAMANHO")))
				dec, _ := strconv.Atoi(strings.TrimSpace(rowGet(r, "X3_DECIMAL")))
				st.Fields = append(st.Fields, &mvcField{ID: strings.ToUpper(strings.TrimSpace(rowGet(r, "X3_CAMPO"))),
					Tipo: strings.TrimSpace(rowGet(r, "X3_TIPO")), Tam: tam, Dec: dec, Titulo: strings.TrimSpace(rowGet(r, "X3_TITULO"))})
			}
		} else {
			st.Fields = v.mvcCamposFisicos(eng, alias)
		}
	}
	if _, ok := bAval.(*advplrt.CodeBlockValue); ok {
		kept := st.Fields[:0]
		for _, f := range st.Fields {
			r, err := v.callBlockSync(bAval, advplrt.NewString(f.ID))
			if err != nil {
				return nil, err
			}
			if advplrt.ToBool(r) {
				kept = append(kept, f)
			}
		}
		st.Fields = kept
	}
	obj := advplrt.NewObject("FWFormStruct", nil)
	obj.Native = st
	return obj, nil
}

// mvcCamposFisicos lê as colunas da tabela física (SQLite: PRAGMA;
// demais: information_schema). Tipo por afinidade: numérico -> N, resto C.
func (v *VM) mvcCamposFisicos(eng SQLEngine, alias string) []*mvcField {
	fis := alias
	if fn, ok := v.natives["RETSQLNAME"]; ok {
		if r, err := fn.Fn([]advplrt.Value{advplrt.NewString(alias)}); err == nil {
			fis = advplrt.ToString(r)
		}
	}
	if !identRe.MatchString(fis) {
		return nil
	}
	type col struct{ nome, tipo string }
	var cols []col
	if rows, err := eng.QueryRows(fmt.Sprintf("PRAGMA table_info(%s)", fis)); err == nil {
		for _, r := range rows {
			cols = append(cols, col{rowGet(r, "name"), rowGet(r, "type")})
		}
	} else if rows, err := eng.QueryRows(
		"SELECT column_name, data_type FROM information_schema.columns WHERE UPPER(table_name) = ? ORDER BY ordinal_position",
		strings.ToUpper(fis)); err == nil {
		for _, r := range rows {
			cols = append(cols, col{rowGet(r, "column_name"), rowGet(r, "data_type")})
		}
	}
	var out []*mvcField
	for _, c := range cols {
		nome := strings.ToUpper(c.nome)
		if mvcColsSistema[nome] {
			continue
		}
		tipo := "C"
		t := strings.ToUpper(c.tipo)
		for _, n := range []string{"INT", "REAL", "NUMERIC", "DECIMAL", "DOUBLE", "FLOAT"} {
			if strings.Contains(t, n) {
				tipo = "N"
			}
		}
		out = append(out, &mvcField{ID: nome, Tipo: tipo, Titulo: nome})
	}
	return out
}

func (v *VM) callMvcStructMethod(st *mvcStruct, method string, args []advplrt.Value) error {
	switch method {
	case "GETFIELDS":
		el := make([]advplrt.Value, 0, len(st.Fields))
		for _, f := range st.Fields {
			el = append(el, advplrt.NewArray([]advplrt.Value{advplrt.NewString(f.ID), advplrt.NewString(f.Tipo),
				advplrt.NewNumber(float64(f.Tam)), advplrt.NewNumber(float64(f.Dec)), advplrt.NewString(f.Titulo)}))
		}
		return v.push(advplrt.NewArray(el))
	case "ADDFIELD":
		// AddField(cTitulo, cTooltip, cIdField, cTipo, nTamanho, nDecimal, ...) — assinatura de modelo
		id := strings.ToUpper(strings.TrimSpace(getArgString(args, 2, "")))
		if id != "" && st.field(id) == nil {
			st.Fields = append(st.Fields, &mvcField{ID: id, Titulo: getArgString(args, 0, ""),
				Tipo: strings.ToUpper(getArgString(args, 3, "C")),
				Tam:  int(advplrt.ToFloat(getArg(args, 4))), Dec: int(advplrt.ToFloat(getArg(args, 5)))})
		}
		return v.push(advplrt.Nil)
	case "REMOVEFIELD":
		id := getArgString(args, 0, "")
		for i, f := range st.Fields {
			if strings.EqualFold(f.ID, strings.TrimSpace(id)) {
				st.Fields = append(st.Fields[:i], st.Fields[i+1:]...)
				break
			}
		}
		return v.push(advplrt.Nil)
	case "HASFIELD":
		return v.push(advplrt.NewBool(st.field(getArgString(args, 0, "")) != nil))
	case "SETPROPERTY", "ADDTRIGGER", "SETNOFOLDER", "SETNOGROUPS", "ADDINDEX", "SETPRIMARYKEY":
		// ponytail: propriedades de tela/gatilho aceitas sem efeito no headless
		return v.push(advplrt.Nil)
	}
	return fmt.Errorf("unknown method %s on object FWFormStruct", method)
}

// rowGet lê a coluna da linha sem depender da caixa da chave devolvida pelo engine.
func rowGet(r map[string]string, col string) string {
	if v, ok := r[col]; ok {
		return v
	}
	for k, v := range r {
		if strings.EqualFold(k, col) {
			return v
		}
	}
	return ""
}
