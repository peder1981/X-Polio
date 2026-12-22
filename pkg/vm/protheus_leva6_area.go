package vm

import (
	"strconv"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 6 — grupo area: área de trabalho, tabela e SQL legado.

// l6areaEntry é uma área salva por SaveArea1: alias, ordem e recno.
type l6areaEntry struct {
	alias string
	ordem int
	recno int
}

// l6areaSelect seleciona a área pelo alias (erro se não existir).
func (v *VM) l6areaSelect(alias string) error {
	_, err := v.callNat("DBSELECTAREA", advplrt.NewString(alias))
	return err
}

// l6areaLe lê ordem e recno de uma área e devolve a área corrente anterior.
// Um alias que não existe devolve erro e não altera a área corrente.
func (v *VM) l6areaLe(alias string) (l6areaEntry, error) {
	anterior := v.currentAlias
	e := l6areaEntry{alias: strings.ToUpper(alias)}
	if err := v.l6areaSelect(alias); err != nil {
		if anterior != "" && anterior != alias {
			if rerr := v.l6areaSelect(anterior); rerr != nil {
				return e, rerr
			}
		}
		return e, err
	}
	ord, err := v.callNat("INDEXORD")
	if err != nil {
		return e, err
	}
	rec, err := v.callNat("RECNO")
	if err != nil {
		return e, err
	}
	e.ordem = int(advplrt.ToFloat(ord))
	e.recno = int(advplrt.ToFloat(rec))
	if anterior != "" && anterior != alias {
		if err := v.l6areaSelect(anterior); err != nil {
			return e, err
		}
	}
	return e, nil
}

func l6areaArray(e l6areaEntry) advplrt.Value {
	return advplrt.NewArray([]advplrt.Value{
		advplrt.NewString(e.alias),
		advplrt.NewNumber(float64(e.ordem)),
		advplrt.NewNumber(float64(e.recno)),
	})
}

// l6areaOrdem é RetOrder/RetOrdem: posição (ORDEM do SIX) do índice cuja
// chave é a informada. Sem SIX ou sem chave correspondente, devolve 1
// (medido no Protheus: chave inexistente, alias inexistente e sem chave).
func (v *VM) l6areaOrdem(args []advplrt.Value) (advplrt.Value, error) {
	alias := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
	chave := strings.ToUpper(strings.TrimSpace(getArgString(args, 1, "")))
	if alias == "" || chave == "" {
		return advplrt.NewNumber(1), nil
	}
	eng, ok := v.tcSQLEngine()
	have := tableCols(eng, "SIX")
	if !ok || !have["CHAVE"] {
		return advplrt.NewNumber(1), nil
	}
	rows, err := l4Query(eng, "SELECT ORDEM FROM SIX WHERE RTRIM(INDICE) = ? AND RTRIM(CHAVE) = ?"+notDel(have), alias, chave)
	if err != nil {
		return advplrt.Nil, catchable(err)
	}
	if len(rows) == 0 {
		return advplrt.NewNumber(1), nil
	}
	ord := l6areaOrdemNum(rowGet(rows[0], "ORDEM"))
	if ord <= 0 {
		return advplrt.Nil, advplrt.NewError("RetOrder: ORDEM inválida no SIX de " + alias)
	}
	return advplrt.NewNumber(float64(ord)), nil
}

// l6areaOrdemNum converte a ORDEM do SIX na posição: "1".."9" e depois
// "A".."Z" (A = 10), como o DBSETORDER; 0 se inválida.
func l6areaOrdemNum(s string) int {
	s = strings.ToUpper(strings.TrimSpace(s))
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	if len(s) == 1 && s[0] >= 'A' && s[0] <= 'Z' {
		return int(s[0]-'A') + 10
	}
	return 0
}

func (v *VM) registerLeva6Area(n map[string]nativeFn) {
	// SaveArea1(aAlias) -> {{alias, ordem, recno}, ...}: as áreas de aAlias
	// que existem, depois a área corrente por último. Alias inexistente é
	// ignorado; sem argumento (ou lista vazia) devolve só a área corrente.
	n["SAVEAREA1"] = func(args []advplrt.Value) (advplrt.Value, error) {
		var lista []advplrt.Value
		if a, ok := getArg(args, 0).(*advplrt.ArrayValue); ok {
			lista = a.Elements
		}
		res := []advplrt.Value{}
		for _, el := range lista {
			alias := strings.TrimSpace(advplrt.ToString(el))
			if alias == "" {
				continue
			}
			e, err := v.l6areaLe(alias)
			if err != nil {
				continue
			}
			res = append(res, l6areaArray(e))
		}
		if atual := v.currentAlias; atual != "" {
			e, err := v.l6areaLe(atual)
			if err != nil {
				return advplrt.Nil, catchable(err)
			}
			res = append(res, l6areaArray(e))
		}
		return advplrt.NewArray(res), nil
	}

	// RestArea1(aArea) -> .T.: para cada área salva, seleciona, aplica a
	// ordem e vai ao recno. A última área do array fica como corrente.
	n["RESTAREA1"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := getArg(args, 0).(*advplrt.ArrayValue)
		if !ok {
			return advplrt.True, nil
		}
		for _, el := range a.Elements {
			it, ok := el.(*advplrt.ArrayValue)
			if !ok || len(it.Elements) < 3 {
				return advplrt.Nil, advplrt.NewError("RestArea1: área inválida")
			}
			alias := advplrt.ToString(it.Elements[0])
			ordem := int(advplrt.ToFloat(it.Elements[1]))
			recno := int(advplrt.ToFloat(it.Elements[2]))
			if err := v.l6areaSelect(alias); err != nil {
				return advplrt.Nil, catchable(err)
			}
			if ordem > 0 {
				if _, err := v.callNat("DBSETORDER", advplrt.NewString(strconv.Itoa(ordem))); err != nil {
					return advplrt.Nil, catchable(err)
				}
			}
			if _, err := v.callNat("DBGOTO", advplrt.NewNumber(float64(recno))); err != nil {
				return advplrt.Nil, catchable(err)
			}
		}
		return advplrt.True, nil
	}

	n["RETORDER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.l6areaOrdem(args)
	}
	n["RETORDEM"] = n["RETORDER"]

	// TCInternal(nOpc): opção 89 (CLOB) medida = "CLOB_SUPPORTED". Opção
	// desconhecida medida (9999) = "". Demais opções não foram medidas.
	n["TCINTERNAL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if int(advplrt.ToFloat(getArg(args, 0))) == 89 {
			return advplrt.NewString("CLOB_SUPPORTED"), nil
		}
		return advplrt.NewString(""), nil
	}

	// MpDicInDB() = .T. no Protheus: o dicionário (SIX/SX3) fica no banco.
	n["MPDICINDB"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.True, nil
	}

	// Estado X31 sem atualização prévia (medido): sem erro e sem trace.
	// A atualização de estrutura (X31UpdTable) não existe ainda no X-Polio.
	n["__GETX31ERROR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.False, nil
	}
	n["__GETX31TRACE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewString(""), nil
	}
	n["__SETX31MODE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if len(args) > 0 {
			return advplrt.Nil, advplrt.NewError("__SetX31Mode: alteração do modo não implementada no X-Polio")
		}
		return advplrt.True, nil
	}

	// DbClearInd() é o alias de DbClearIndex (medido: IndexOrd() = 0 depois).
	n["DBCLEARIND"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.callNat("DBCLEARINDEX", args...)
	}

	// ChkVazio(cAlias): .T. se a tabela não tem registros. Alias inexistente
	// gera erro catchable "Alias does not exist <ALIAS>" (medido).
	n["CHKVAZIO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		alias := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
		if alias == "" {
			return advplrt.Nil, advplrt.NewError("ChkVazio: alias obrigatório")
		}
		anterior := v.currentAlias
		if err := v.l6areaSelect(alias); err != nil {
			if anterior != "" && anterior != alias {
				if rerr := v.l6areaSelect(anterior); rerr != nil {
					return advplrt.Nil, catchable(rerr)
				}
			}
			return advplrt.Nil, advplrt.NewError("Alias does not exist " + alias)
		}
		if _, err := v.callNat("DBGOTOP"); err != nil {
			return advplrt.Nil, catchable(err)
		}
		eof, err := v.callNat("EOF")
		if err != nil {
			return advplrt.Nil, catchable(err)
		}
		if anterior != "" && anterior != alias {
			if err := v.l6areaSelect(anterior); err != nil {
				return advplrt.Nil, catchable(err)
			}
		}
		return advplrt.NewBool(advplrt.ToBool(eof)), nil
	}
}
