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
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// fwMvcMenu: aRotina padrão de uma rotina MVC (linhas no formato do ADD
// OPTION: {cTitulo, cAcao, 0, nOperacao, nAcesso}).
func fwMvcMenu(src string) advplrt.Value {
	view := "VIEWDEF." + strings.ToUpper(strings.TrimSpace(src))
	opts := []struct {
		t, a string
		op   int
	}{{"Pesquisar", "PesqBrw", 1}, {"Visualizar", view, 2}, {"Incluir", view, 3}, {"Alterar", view, 4},
		{"Excluir", view, 5}, {"Imprimir", view, 8}, {"Copiar", view, 9}}
	rows := make([]advplrt.Value, len(opts))
	for i, o := range opts {
		rows[i] = advplrt.NewArray([]advplrt.Value{advplrt.NewString(o.t), advplrt.NewString(o.a),
			advplrt.NewNumber(0), advplrt.NewNumber(float64(o.op)), advplrt.NewNumber(0)})
	}
	return advplrt.NewArray(rows)
}

// pairs lê {{cCampo, xValor, ...}, ...}.
func autoPairs(x advplrt.Value) [][]advplrt.Value {
	a, _ := x.(*advplrt.ArrayValue)
	if a == nil {
		return nil
	}
	var out [][]advplrt.Value
	for _, e := range a.Elements {
		if p, ok := e.(*advplrt.ArrayValue); ok && len(p.Elements) >= 2 {
			out = append(out, p.Elements)
		}
	}
	return out
}

// fwMvcRotAuto: FWMVCRotAuto(oModel, cAlias, nOperacao, aDados, lSeek, lPos)
// com aDados = {{cIdSubmodelo, aCampos}, ...}; num grid aCampos é uma lista de
// linhas, cada uma {{cCampo, xValor, Nil}, ...}, com {"LINPOS", cCampos,
// xChave} para localizar a linha e {"AUTDELETA", "S", Nil} para apagá-la.
// Grava pelo modelo (validações, eventos e PE) e o desativa ao final; em
// falha devolve .F., deixa a mensagem em GetErrorMessage e marca lMsErroAuto.
func (v *VM) fwMvcRotAuto(args []advplrt.Value) (advplrt.Value, error) {
	m, ok := mvcModelOf(getArg(args, 0))
	if !ok || m == nil {
		return advplrt.Nil, advplrt.NewError("FWMVCRotAuto: o primeiro parâmetro não é um modelo MVC")
	}
	alias := strings.TrimSpace(getArgString(args, 1, ""))
	op := int(advplrt.ToFloat(getArg(args, 2)))
	lSeek := advplrt.IsNil(getArg(args, 4)) || advplrt.ToBool(getArg(args, 4))
	fail := func(err error) (advplrt.Value, error) {
		if _, ok := v.dynEnv["LMSERROAUTO"]; ok {
			v.dynEnv["LMSERROAUTO"] = advplrt.True
		}
		if m.Active {
			v.mvcDeActivate(m)
		}
		return advplrt.False, err
	}
	if m.Active {
		v.mvcDeActivate(m)
	}
	dados, _ := getArg(args, 3).(*advplrt.ArrayValue)
	type entry struct {
		s    *mvcSub
		data advplrt.Value
	}
	var ents []entry
	if dados != nil {
		for _, e := range dados.Elements {
			p, ok := e.(*advplrt.ArrayValue)
			if !ok || len(p.Elements) < 2 {
				continue
			}
			id := advplrt.ToString(p.Elements[0])
			s := m.sub(id)
			if s == nil {
				m.setErr(id, "", "submodelo "+strings.TrimSpace(id)+" não existe")
				return fail(nil)
			}
			ents = append(ents, entry{s, p.Elements[1]})
		}
	}
	if op != mvcOpInsert && lSeek && alias != "" {
		var cab [][]advplrt.Value
		if mst := m.master(); mst != nil {
			for _, e := range ents {
				if e.s == mst {
					cab = autoPairs(e.data)
				}
			}
		}
		found, err := v.mvcAutoSeek(m, alias, cab)
		if err != nil {
			return fail(err)
		}
		if !found {
			m.setErr(m.ID, "", m.ID+": registro não encontrado em "+alias)
			return fail(nil)
		}
	}
	m.Op = op
	if ok, err := v.mvcActivate(m); err != nil || !ok {
		return fail(err)
	}
	if op == mvcOpInsert || op == mvcOpUpdate {
		for _, e := range ents {
			if ok, err := v.mvcAutoApply(e.s, e.data); err != nil || !ok {
				return fail(err)
			}
		}
	}
	if ok, err := v.mvcVld(m); err != nil || !ok {
		return fail(err)
	}
	if ok, err := v.mvcCommit(m); err != nil || !ok {
		return fail(err)
	}
	v.mvcDeActivate(m)
	return advplrt.True, nil
}

// mvcSubCall chama um método do submodelo e devolve o valor empilhado.
func (v *VM) mvcSubCall(s *mvcSub, method string, args ...advplrt.Value) (advplrt.Value, error) {
	if err := v.callMvcSubMethod(s, method, args); err != nil {
		return advplrt.Nil, err
	}
	return v.pop(), nil
}

func (v *VM) mvcAutoApply(s *mvcSub, data advplrt.Value) (bool, error) {
	set := func(pairs [][]advplrt.Value) (bool, error) {
		for _, p := range pairs {
			id := strings.ToUpper(strings.TrimSpace(advplrt.ToString(p[0])))
			if id == "LINPOS" || id == "AUTDELETA" {
				continue
			}
			r, err := v.mvcSubCall(s, "SETVALUE", advplrt.NewString(id), p[1])
			if err != nil || !advplrt.ToBool(r) {
				return false, err
			}
		}
		return true, nil
	}
	if !s.Grid {
		return set(autoPairs(data))
	}
	linhas, _ := data.(*advplrt.ArrayValue)
	if linhas == nil {
		return true, nil
	}
	for i, ln := range linhas.Elements {
		pairs := autoPairs(ln)
		var linpos []advplrt.Value
		del := false
		for _, p := range pairs {
			switch strings.ToUpper(strings.TrimSpace(advplrt.ToString(p[0]))) {
			case "LINPOS":
				linpos = p
			case "AUTDELETA":
				del = strings.EqualFold(strings.TrimSpace(advplrt.ToString(p[1])), "S")
			}
		}
		switch {
		case linpos != nil:
			n := s.findLine(advplrt.ToString(linpos[1]), linpos[2:])
			if n < 0 {
				s.model.setErr(s.ID, "", fmt.Sprintf("%s: linha não encontrada para LINPOS %s", s.ID, strings.TrimSpace(advplrt.ToString(linpos[1]))))
				return false, nil
			}
			if err := v.mvcSetCur(s, n); err != nil {
				return false, err
			}
		case i == 0 && len(s.Lines) == 1 && s.Lines[0].Inserted && len(s.Lines[0].Upd) == 0:
			s.Cur = 0 // a linha em branco com que o grid nasce na inclusão
		default:
			if r, err := v.mvcSubCall(s, "ADDLINE"); err != nil || advplrt.ToFloat(r) == 0 {
				return false, err
			}
		}
		if del {
			if r, err := v.mvcSubCall(s, "DELETELINE"); err != nil || !advplrt.ToBool(r) {
				return false, err
			}
			continue
		}
		if ok, err := set(pairs); err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}

// findLine: índice da linha cujos campos (cCampos = "A+B") concatenados
// batem com a chave (sem diferenciar espaços à direita); -1 se nenhuma.
func (s *mvcSub) findLine(campos string, chave []advplrt.Value) int {
	var want string
	for _, c := range chave {
		want += advplrt.ToString(c)
	}
	ids := strings.Split(strings.ToUpper(strings.ReplaceAll(campos, " ", "")), "+")
	for i, l := range s.Lines {
		var got string
		for _, id := range ids {
			got += advplrt.ToString(l.Vals[id])
		}
		if strings.TrimRight(got, " ") == strings.TrimRight(want, " ") {
			return i
		}
	}
	return -1
}

// mvcAutoSeek posiciona o alias pela chave do índice 1 (SIX), senão pela
// chave primária do modelo, com os valores do cabeçalho (a filial, se não
// vier, é a xFilial do alias). Sem chave conhecida, mantém a posição atual.
func (v *VM) mvcAutoSeek(m *mvcModel, alias string, cab [][]advplrt.Value) (bool, error) {
	vals := map[string]advplrt.Value{}
	for _, p := range cab {
		vals[strings.ToUpper(strings.TrimSpace(advplrt.ToString(p[0])))] = p[1]
	}
	parts := v.sixParts(alias, "1")
	if len(parts) == 0 {
		parts = m.PK
	}
	if len(parts) == 0 {
		return true, nil
	}
	mst := m.master()
	var key strings.Builder
	for _, part := range parts {
		id := strings.ToUpper(strings.TrimSpace(part))
		fn := ""
		if i := strings.Index(id, "("); i > 0 && strings.HasSuffix(id, ")") {
			fn, id = id[:i], strings.SplitN(id[i+1:len(id)-1], ",", 2)[0]
		}
		x, ok := vals[id]
		if !ok && strings.HasSuffix(id, "_FILIAL") {
			r, err := v.natives["XFILIAL"].Fn([]advplrt.Value{advplrt.NewString(alias)})
			if err != nil {
				return false, err
			}
			x, ok = r, true
		}
		if !ok {
			return true, nil // chave incompleta no cabeçalho: usa a posição atual
		}
		if mst != nil {
			if f := mst.St.field(id); f != nil {
				x = mvcConv(f, x)
			}
		}
		if fn == "DTOS" || x.Type() == "D" {
			r, err := v.natives["DTOS"].Fn([]advplrt.Value{x})
			if err != nil {
				return false, err
			}
			x = r
		}
		key.WriteString(advplrt.ToString(x))
	}
	found := false
	err := v.inArea(alias, 1, func() error {
		var err error
		found, err = v.seekArea(key.String())
		return err
	})
	return found, err
}

// sixParts: campos da chave do índice (SIX) do alias, ou nil.
func (v *VM) sixParts(alias, ordem string) []string {
	eng, ok := v.tcSQLEngine()
	if !ok {
		return nil
	}
	cands := []string{strings.ToUpper(alias)}
	if len(alias) > 3 {
		cands = append(cands, strings.ToUpper(alias[:3]))
	}
	for _, a := range cands {
		rows, err := eng.QueryRows("SELECT CHAVE FROM SIX WHERE INDICE = ? AND ORDEM = ?", a, ordem)
		if err == nil && len(rows) > 0 {
			if c := strings.TrimSpace(rowGet(rows[0], "CHAVE")); c != "" {
				return strings.Split(strings.ToUpper(strings.ReplaceAll(c, " ", "")), "+")
			}
		}
	}
	return nil
}

func registerMvcAutoNatives(v *VM, n map[string]nativeFn) {
	n["FWMVCMENU"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return fwMvcMenu(getArgString(args, 0, "")), nil
	}
	n["FWMVCROTAUTO"] = v.fwMvcRotAuto
}
