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

// registerMvcDicNatives: as funções de dicionário que o MVC e as
// validações do SX3 usam (FWBuildFeature, FwStruTrigger, ReadVar, Vazio,
// NaoVazio, Positivo, Negativo, Pertence, Entre, ExistCpo, ExistChav,
// Posicione) e o Help() que, com modelo ativo, vira a mensagem do modelo.
func (v *VM) registerMvcDicNatives(natives map[string]nativeFn) {
	help := natives["HELP"]
	natives["HELP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		// Help(cRotina, nLinha, cHelp, cPar, cMensagem, ...)
		msg := strings.TrimSpace(getArgString(args, 4, ""))
		if msg == "" {
			msg = strings.TrimSpace(getArgString(args, 2, ""))
		}
		if m := v.mvcActive; m != nil && m.Active {
			m.setErr(m.curForm, m.curField, msg)
			return advplrt.Nil, nil
		}
		return help(args)
	}
	natives["FWFORMMODELSTRUCT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return newMvcStructObject(&mvcStruct{Kind: 1}), nil
	}
	natives["FWFORMVIEWSTRUCT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return newMvcStructObject(&mvcStruct{Kind: 2}), nil
	}
	// FWBuildFeature(nFeature, cExpressao) -> bloco (VALID, WHEN, INIPAD, PICTVAR)
	natives["FWBUILDFEATURE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.mvcExprBlock(getArgString(args, 1, ""))
	}
	// FwStruTrigger(cDom, cCDom, cRegra, lSeek, cAlias, nOrdem, cChave, cCondic, cSequen)
	// -> {cIdField, cTargetIdField, bPre, bSetValue} (MODEL_TRIGGER_*)
	natives["FWSTRUTRIGGER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, err := v.fwStruTrigger(getArgString(args, 0, ""), getArgString(args, 1, ""), getArgString(args, 2, ""),
			advplrt.ToBool(getArg(args, 3)), getArgString(args, 4, ""), int(advplrt.ToFloat(getArg(args, 5))),
			getArgString(args, 6, ""), getArgString(args, 7, ""))
		if err != nil {
			return advplrt.Nil, err
		}
		return advplrt.NewArray([]advplrt.Value{advplrt.NewString(t.Src), advplrt.NewString(t.Dst), t.Pre, t.SetV}), nil
	}
	// __MvcTrgSeek(n): gatilho com X7_SEEK — posiciona o alias pela chave e avalia a regra
	natives["__MVCTRGSEEK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		n := int(advplrt.ToFloat(getArg(args, 0)))
		if n < 1 || n > len(v.trgSeeks) {
			return advplrt.Nil, fmt.Errorf("__MvcTrgSeek: gatilho %d inexistente", n)
		}
		t := v.trgSeeks[n-1]
		var r advplrt.Value = advplrt.Nil
		err := v.inArea(t.alias, t.ordem, func() error {
			key, err := v.evalMacroString(t.chave)
			if err != nil {
				return fmt.Errorf("gatilho: chave %q: %w", t.chave, err)
			}
			if _, err := v.seekArea(advplrt.ToString(key)); err != nil {
				return err
			}
			if v.dbEngine.EOF() {
				return nil // não achou: o destino fica em branco
			}
			r, err = v.evalMacroString(t.regra)
			if err != nil {
				return fmt.Errorf("gatilho: regra %q: %w", t.regra, err)
			}
			return nil
		})
		return r, err
	}
	natives["READVAR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewString(v.readVar), nil
	}
	// arg ausente: o valor do campo em edição (&(ReadVar()))
	valOr := func(args []advplrt.Value, i int) advplrt.Value {
		if x := getArg(args, i); !advplrt.IsNil(x) {
			return x
		}
		name := strings.ToUpper(strings.TrimSpace(v.readVar))
		name = strings.TrimPrefix(strings.TrimPrefix(name, "M->"), "MEMVAR->")
		if x, ok := v.dynEnv[name]; ok {
			return x
		}
		return advplrt.Nil
	}
	helpID := func(id string) {
		_, _ = natives["HELP"]([]advplrt.Value{advplrt.NewString(" "), advplrt.NewNumber(1), advplrt.NewString(id)})
	}
	natives["VAZIO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(isEmptyValue(valOr(args, 0))), nil
	}
	natives["NAOVAZIO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if isEmptyValue(valOr(args, 0)) {
			helpID("NVAZIO")
			return advplrt.False, nil
		}
		return advplrt.True, nil
	}
	sinal := func(neg bool, id string) nativeFn {
		return func(args []advplrt.Value) (advplrt.Value, error) {
			n, ok := valOr(args, 0).(*advplrt.NumberValue)
			if !ok {
				return advplrt.False, nil
			}
			if (neg && n.Val > 0) || (!neg && n.Val < 0) {
				helpID(id)
				return advplrt.False, nil
			}
			return advplrt.True, nil
		}
	}
	natives["POSITIVO"] = sinal(false, "POSIT")
	natives["NEGATIVO"] = sinal(true, "NEGAT")
	// Pertence(cLista, [xValor]): caractere -> xValor $ cLista; numérico ->
	// algum item da lista (separada por / , ;) com o mesmo valor
	natives["PERTENCE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		lista := getArgString(args, 0, "")
		x := valOr(args, 1)
		ok := false
		if n, isNum := x.(*advplrt.NumberValue); isNum {
			for _, e := range strings.FieldsFunc(lista, func(r rune) bool { return r == '/' || r == ',' || r == ';' }) {
				if f, err := strconv.ParseFloat(strings.TrimSpace(e), 64); err == nil && f == n.Val {
					ok = true
				}
			}
		} else {
			ok = strings.Contains(lista, advplrt.ToString(x))
		}
		if !ok {
			helpID(strings.ToUpper(v.readVar))
		}
		return advplrt.NewBool(ok), nil
	}
	natives["ENTRE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		lo, hi, x := getArg(args, 0), getArg(args, 1), valOr(args, 2)
		if relCmp(x, lo) < 0 || relCmp(x, hi) > 0 {
			helpID(strings.ToUpper(v.readVar))
			return advplrt.False, nil
		}
		return advplrt.True, nil
	}
	// ExistCpo(cAlias, [cChave], [nOrdem], [cHelp]): a chave (com a filial
	// do alias na frente) existe no alias
	natives["EXISTCPO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		found, err := v.existKey(getArgString(args, 0, ""), valOr(args, 1), getArg(args, 2))
		if err != nil {
			return advplrt.False, err
		}
		if !found {
			helpID(getArgString(args, 3, "REGNOIS"))
		}
		return advplrt.NewBool(found), nil
	}
	// ExistChav(cAlias, [cChave], [nOrdem], [cHelp]): a chave ainda NÃO existe
	natives["EXISTCHAV"] = func(args []advplrt.Value) (advplrt.Value, error) {
		found, err := v.existKey(getArgString(args, 0, ""), valOr(args, 1), getArg(args, 2))
		if err != nil {
			return advplrt.False, err
		}
		if found {
			helpID(getArgString(args, 3, "JAGRAVADO"))
		}
		return advplrt.NewBool(!found), nil
	}
	// Posicione(cAlias, nOrdem, cChave, cCampo): posiciona o alias pela
	// chave e devolve a expressão cCampo avaliada nele (em branco se não achou)
	natives["POSICIONE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		var r advplrt.Value = advplrt.Nil
		err := v.inArea(getArgString(args, 0, ""), int(advplrt.ToFloat(getArg(args, 1))), func() error {
			if _, err := v.seekArea(getArgString(args, 2, "")); err != nil {
				return err
			}
			if v.dbEngine.EOF() {
				return nil
			}
			var err error
			r, err = v.evalMacroString(getArgString(args, 3, ""))
			return err
		})
		return r, err
	}
}

// inArea roda fn com o alias selecionado (e a ordem, se > 0) e volta para
// a área anterior; a ordem escolhida fica no alias, como no DbSetOrder.
func (v *VM) inArea(alias string, ordem int, fn func() error) error {
	if v.dbEngine == nil {
		return fmt.Errorf("nenhum banco de dados conectado")
	}
	alias = strings.TrimSpace(alias)
	prev := v.currentAlias
	if alias != "" && !strings.EqualFold(alias, prev) {
		if err := v.dbEngine.SelectArea(alias); err != nil {
			return err
		}
		v.currentAlias = alias
	}
	if ordem > 0 {
		if _, err := v.natives["DBSETORDER"].Fn([]advplrt.Value{advplrt.NewNumber(float64(ordem))}); err != nil {
			return err
		}
	}
	err := fn()
	if !strings.EqualFold(v.currentAlias, prev) {
		if prev != "" {
			if e2 := v.dbEngine.SelectArea(prev); err == nil {
				err = e2
			}
		}
		v.currentAlias = prev
	}
	return err
}

func (v *VM) seekArea(key string) (bool, error) {
	r, err := v.natives["DBSEEK"].Fn([]advplrt.Value{advplrt.NewString(key)})
	return advplrt.ToBool(r), err
}

// existKey: a chave (precedida da filial do alias, exceto SM0/SM2/SX2)
// existe no alias, na ordem informada (padrão 1).
func (v *VM) existKey(alias string, chave, ordem advplrt.Value) (bool, error) {
	alias = strings.ToUpper(strings.TrimSpace(alias))
	fil := ""
	if p := alias; len(p) >= 3 && !strings.Contains("SM0#SM2#SX2", p[:3]) {
		r, err := v.natives["XFILIAL"].Fn([]advplrt.Value{advplrt.NewString(alias)})
		if err != nil {
			return false, err
		}
		fil = advplrt.ToString(r)
	}
	n := int(advplrt.ToFloat(ordem))
	if n <= 0 {
		n = 1
	}
	found := false
	err := v.inArea(alias, n, func() error {
		var err error
		found, err = v.seekArea(fil + advplrt.ToString(chave))
		return err
	})
	return found, err
}
