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

type nativeFn = func(args []advplrt.Value) (advplrt.Value, error)

// registerProtheusCompatNatives registra funções de framework Protheus muito
// usadas nos fontes reais e ausentes até aqui, por ordem de uso no corpus
// (RetSqlTab/Del/Fil, MPSysOpenQuery, FWIsInCallStack...). Roda por último:
// compõe as nativas já registradas (TCGENQRY, DBUSEAREA, RETSQLNAME...) em vez
// de duplicar a lógica delas.
func (v *VM) registerProtheusCompatNatives(natives map[string]nativeFn) {
	call := func(name string, args ...advplrt.Value) (advplrt.Value, error) {
		fn, ok := natives[name]
		if !ok {
			return advplrt.Nil, fmt.Errorf("%s indisponível", name)
		}
		return fn(args)
	}
	str := advplrt.NewString

	// Abreviações de 4+ letras aceitas pelo AdvPL (herança Clipper),
	// presentes no legado: Subs(), Repl(), Trans().
	for abrev, nome := range map[string]string{
		"SUBS": "SUBSTR", "SUBST": "SUBSTR", "REPL": "REPLICATE", "TRANS": "TRANSFORM",
	} {
		natives[abrev] = natives[nome]
	}

	// --- SQL: fragmentos de query por alias ---
	// RetSqlTab("SB1") -> "SB10101 SB1" (nome físico + alias de correlação).
	natives["RETSQLTAB"] = func(args []advplrt.Value) (advplrt.Value, error) {
		alias := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
		fis, err := call("RETSQLNAME", str(alias))
		if err != nil {
			return advplrt.Nil, err
		}
		return str(advplrt.ToString(fis) + " " + alias), nil
	}
	// RetSqlDel("SB1") -> "SB1.D_E_L_E_T_ = ' ' "
	natives["RETSQLDEL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		alias := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
		return str(alias + ".D_E_L_E_T_ = ' ' "), nil
	}
	// RetSqlFil("SB1") -> "SB1.B1_FILIAL = '<xFilial("SB1")>' "
	natives["RETSQLFIL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		alias := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
		fil, err := call("FWXFILIAL", str(alias))
		if err != nil {
			return advplrt.Nil, err
		}
		return str(alias + "." + prefixoCampo(alias) + "_FILIAL = '" + advplrt.ToString(fil) + "' "), nil
	}

	// MPSysOpenQuery(cQuery, [cAlias], [aSetField], [cDriver], [aBindParam]) -> cAlias
	// Equivale a TCQuery ... ALIAS ... NEW; sem cAlias usa GetNextAlias().
	// Não aplica ChangeQuery (igual ao Protheus).
	openQuery := func(args []advplrt.Value) (advplrt.Value, error) {
		query := getArgString(args, 0, "")
		alias := getArgString(args, 1, "")
		if strings.TrimSpace(alias) == "" {
			a, err := call("GETNEXTALIAS")
			if err != nil {
				return advplrt.Nil, err
			}
			alias = advplrt.ToString(a)
		}
		var arr advplrt.Value
		var err error
		if binds, ok := getArg(args, 4).(*advplrt.ArrayValue); ok && len(binds.Elements) > 0 {
			arr, err = call("TCGENQRY2", advplrt.Nil, advplrt.Nil, str(query), binds)
		} else {
			arr, err = call("TCGENQRY", advplrt.Nil, advplrt.Nil, str(query))
		}
		if err != nil {
			return advplrt.Nil, err
		}
		// TCGenQry devolve vazio e deixa a causa em TCSQLError
		if a, ok := arr.(*advplrt.ArrayValue); !ok || len(a.Elements) == 0 {
			dbstate.mu.Lock()
			sqlErr := dbstate.sqlErr
			dbstate.mu.Unlock()
			if sqlErr != "" {
				return advplrt.Nil, fmt.Errorf("consulta falhou: %s", sqlErr)
			}
		}
		if _, err := call("DBUSEAREA", advplrt.True, str("TOPCONN"), arr, str(alias), advplrt.False, advplrt.True); err != nil {
			return advplrt.Nil, err
		}
		if campos, ok := getArg(args, 2).(*advplrt.ArrayValue); ok {
			for _, c := range campos.Elements {
				if def, ok := c.(*advplrt.ArrayValue); ok {
					if _, err := call("TCSETFIELD", append([]advplrt.Value{str(alias)}, def.Elements...)...); err != nil {
						return advplrt.Nil, err
					}
				}
			}
		}
		return str(alias), nil
	}
	natives["MPSYSOPENQUERY"] = openQuery

	// MPSysExecScalar(cQuery, cColumn) -> valor da coluna na 1ª linha (Nil sem linhas).
	// Abre a query numa área temporária, lê e fecha, preservando a área corrente.
	natives["MPSYSEXECSCALAR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		anterior := v.currentAlias
		alias, err := openQuery([]advplrt.Value{getArg(args, 0)})
		if err != nil {
			return advplrt.Nil, err
		}
		var val advplrt.Value = advplrt.Nil
		if v.dbEngine != nil && !v.dbEngine.EOF() {
			if val, err = v.dbEngine.FieldGet(strings.ToUpper(getArgString(args, 1, ""))); err != nil {
				val = advplrt.Nil
			}
		}
		v.currentAlias = advplrt.ToString(alias)
		_, _ = call("DBCLOSEAREA")
		if anterior != "" {
			_, _ = call("RESTAREA", str(anterior))
		} else {
			v.currentAlias = ""
		}
		return val, nil
	}

	// --- Pilha de chamadas ---
	// FWIsInCallStack(cFunc) / IsInCallStack(cFunc): .T. se cFunc está na
	// pilha atual. O nome compara como o Protheus grava: User Function com U_.
	inStack := func(args []advplrt.Value) (advplrt.Value, error) {
		nome := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
		for _, f := range v.frames {
			n := strings.ToUpper(f.FuncName)
			if fi := v.bc.Functions[f.FuncName]; fi != nil && fi.IsUser && !strings.HasPrefix(n, "U_") {
				n = "U_" + n // o frame guarda o nome sem o U_ da User Function
			}
			if n == nome {
				return advplrt.True, nil
			}
		}
		return advplrt.False, nil
	}
	natives["FWISINCALLSTACK"] = inStack
	natives["ISINCALLSTACK"] = inStack

	// --- Áreas ---
	// Lj7GetArea({aliases}) / Lj7RestArea(aArea): salva e restaura a área
	// corrente. ponytail: guarda só a área selecionada (mesmo alcance do
	// GetArea() deste VM); posição por alias entra quando GetArea guardar recno.
	natives["LJ7GETAREA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return call("GETAREA")
	}
	natives["LJ7RESTAREA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return call("RESTAREA", getArg(args, 0))
	}

	// --- Conversão ---
	// AllToChar(xValor, [cPicture]) -> caractere de qualquer tipo.
	natives["ALLTOCHAR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		x := getArg(args, 0)
		if pic := getArgString(args, 1, ""); pic != "" {
			return call("TRANSFORM", x, str(pic))
		}
		if _, ok := x.(*advplrt.DateValue); ok {
			return call("DTOC", x)
		}
		if advplrt.IsNil(x) {
			return str(""), nil
		}
		return call("CVALTOCHAR", x)
	}
	// AvKey(xValor, cCampo) -> xValor ajustado (PadR) ao tamanho do campo no SX3.
	natives["AVKEY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		x := getArg(args, 0)
		tam, err := call("TAMSX3", str(getArgString(args, 1, "")))
		if err != nil {
			return x, nil
		}
		if a, ok := tam.(*advplrt.ArrayValue); ok && len(a.Elements) > 0 {
			if n := advplrt.ToFloat(a.Elements[0]); n > 0 {
				return call("PADR", str(advplrt.ToString(x)), advplrt.NewNumber(n))
			}
		}
		return x, nil
	}

	// --- Mensagens (FWAlert*/MsgBox) e processamento com bloco ---
	alerta := func(nativa string) nativeFn {
		return func(args []advplrt.Value) (advplrt.Value, error) {
			return call(nativa, getArg(args, 0), getArg(args, 1))
		}
	}
	natives["FWALERTERROR"] = alerta("MSGSTOP")
	natives["FWALERTWARNING"] = alerta("MSGALERT")
	natives["FWALERTINFO"] = alerta("MSGINFO")
	natives["FWALERTSUCCESS"] = alerta("MSGINFO")
	// MsgBox(cMsg, cTitulo, cTipo): tipos de pergunta devolvem a resposta.
	natives["MSGBOX"] = func(args []advplrt.Value) (advplrt.Value, error) {
		switch strings.ToUpper(strings.TrimSpace(getArgString(args, 2, "INFO"))) {
		case "YESNO", "OKCANCEL", "RETRYCANCEL", "YESNOCANCEL", "NOYES":
			return call("MSGYESNO", getArg(args, 0), getArg(args, 1))
		case "STOP", "ERROR":
			_, err := call("MSGSTOP", getArg(args, 0), getArg(args, 1))
			return advplrt.True, err
		case "ALERT", "WARNING":
			_, err := call("MSGALERT", getArg(args, 0), getArg(args, 1))
			return advplrt.True, err
		}
		_, err := call("MSGINFO", getArg(args, 0), getArg(args, 1))
		return advplrt.True, err
	}
	runBlock := func(b advplrt.Value, extra ...advplrt.Value) (advplrt.Value, error) {
		if _, ok := b.(*advplrt.CodeBlockValue); !ok {
			return advplrt.Nil, nil
		}
		return v.callBlockSync(b, extra...)
	}
	// MsgRun(cMsg, cTitulo, bAcao) e MsAguarde(bAcao, cTitulo, cMsg): executam o bloco.
	natives["MSGRUN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v.writeOut("[MSGRUN] " + getArgString(args, 0, ""))
		return runBlock(getArg(args, 2))
	}
	natives["MSAGUARDE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v.writeOut("[AGUARDE] " + getArgString(args, 2, ""))
		return runBlock(getArg(args, 0), advplrt.False)
	}
	// FWMsgRun(oComponente, bAcao, cTitulo, cMsg): antes só imprimia e NÃO
	// executava bAcao — o trabalho do bloco era perdido em silêncio.
	natives["FWMSGRUN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v.writeOut("[MSGRUN] " + getArgString(args, 3, ""))
		return runBlock(getArg(args, 1), advplrt.Nil)
	}
	// FWFormCommit(oModel): gravação padrão do modelo MVC (transacional).
	natives["FWFORMCOMMIT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m, ok := mvcModelOf(getArg(args, 0))
		if !ok {
			return advplrt.False, fmt.Errorf("FWFormCommit: o 1º argumento deve ser um modelo MVC")
		}
		r, err := v.fwFormCommit(m)
		return advplrt.NewBool(r), err
	}
	// FWLoadModel(cFonte): executa a Static ModelDef do fonte e devolve o modelo.
	natives["FWLOADMODEL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		src := strings.TrimSpace(getArgString(args, 0, ""))
		key := v.resolveDef(src, "MODELDEF")
		if key == "" {
			return advplrt.Nil, advplrt.NewError(fmt.Sprintf("FWLoadModel: ModelDef de %s não encontrado", src))
		}
		r, err := v.callFuncSync(key)
		if err != nil {
			return advplrt.Nil, err
		}
		if _, ok := mvcModelOf(r); !ok {
			return advplrt.Nil, fmt.Errorf("FWLoadModel: ModelDef de %s não devolveu um modelo", src)
		}
		return r, nil
	}
	// FWModelActive([oModel]) -> oModel ativo (com argumento, passa a ser o ativo).
	natives["FWMODELACTIVE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if m, ok := mvcModelOf(getArg(args, 0)); ok {
			v.mvcActive = m
		}
		if v.mvcActive == nil {
			return advplrt.Nil, nil
		}
		return v.mvcActive.obj, nil
	}
	// fldSub acha o submodelo que tem o campo (modelo informado ou ativo).
	fldSub := func(campo string, xModel advplrt.Value) *mvcSub {
		m, ok := mvcModelOf(xModel)
		if !ok {
			m = v.mvcActive
		}
		if m == nil {
			return nil
		}
		for _, s := range m.Subs {
			if s.St.field(campo) != nil {
				return s
			}
		}
		return nil
	}
	// noLinha executa fn com o grid posicionado em nLinha (se informada).
	noLinha := func(s *mvcSub, nLinha advplrt.Value, fn func()) {
		cur := s.Cur
		if n := int(advplrt.ToFloat(nLinha)) - 1; s.Grid && !advplrt.IsNil(nLinha) && n >= 0 && n < len(s.Lines) {
			s.Cur = n
		}
		fn()
		s.Cur = cur
	}
	// FWFldGet(cCampo, [nLinha], [oModel])
	natives["FWFLDGET"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s := fldSub(getArgString(args, 0, ""), getArg(args, 2))
		if s == nil {
			return advplrt.Nil, nil
		}
		var r advplrt.Value = advplrt.Nil
		if err := v.mvcRecalc(s); err != nil {
			return advplrt.Nil, err
		}
		noLinha(s, getArg(args, 1), func() { r = s.getValue(getArgString(args, 0, "")) })
		return r, nil
	}
	// FWFldPut(cCampo, xValor, [nLinha], [oModel], [lShowMsg], [lLoad])
	natives["FWFLDPUT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s := fldSub(getArgString(args, 0, ""), getArg(args, 3))
		if s == nil {
			return advplrt.False, nil
		}
		var ok bool
		var err error
		noLinha(s, getArg(args, 2), func() {
			ok, err = v.mvcSetValue(s, getArgString(args, 0, ""), getArg(args, 1), advplrt.ToBool(getArg(args, 5)))
		})
		return advplrt.NewBool(ok), err
	}
	// FWSaveRows([oModel]) -> {{cIdGrid, nLinha}}; FWRestRows(aRows, [oModel])
	natives["FWSAVEROWS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m, ok := mvcModelOf(getArg(args, 0))
		if !ok {
			m = v.mvcActive
		}
		var el []advplrt.Value
		if m != nil {
			for _, s := range m.Subs {
				if s.Grid {
					el = append(el, advplrt.NewArray([]advplrt.Value{advplrt.NewString(s.ID), advplrt.NewNumber(float64(s.Cur + 1))}))
				}
			}
		}
		return advplrt.NewArray(el), nil
	}
	natives["FWRESTROWS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m, ok := mvcModelOf(getArg(args, 1))
		if !ok {
			m = v.mvcActive
		}
		a, isArr := getArg(args, 0).(*advplrt.ArrayValue)
		if m == nil || !isArr {
			return advplrt.Nil, nil
		}
		for _, e := range a.Elements {
			if p, ok := e.(*advplrt.ArrayValue); ok && len(p.Elements) >= 2 {
				if s := m.sub(advplrt.ToString(p.Elements[0])); s != nil {
					if n := int(advplrt.ToFloat(p.Elements[1])) - 1; n >= 0 && n < len(s.Lines) {
						s.Cur = n
					}
				}
			}
		}
		return advplrt.Nil, nil
	}
	// Régua e teclas de atalho: sem tela, não há o que desenhar/capturar.
	natives["PROCREGUA"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	natives["SETKEY"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
}

// prefixoCampo devolve o prefixo de campo do alias Protheus: SB1 -> B1,
// ZZ1 -> ZZ1 (tabelas "S" de 3 letras perdem o S inicial).
func prefixoCampo(alias string) string {
	if len(alias) == 3 && alias[0] == 'S' {
		return alias[1:]
	}
	return alias
}
