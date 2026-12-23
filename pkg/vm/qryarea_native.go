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

// Área de trabalho sobre query no banco local (`--db-path`): o idioma xBase
//
//	DbUseArea(.T., "TOPCONN", TCGenQry(,,cQuery), cAlias, .F., .T.)
//
// Sem DbConnection ativa, TCGenQry roda a query no banco local, devolve o
// array (extensão X-Polio, uso preservado) e guarda a query como pendente.
// Se o DbUseArea seguinte recebe ESSE array, o resultado é materializado numa
// tabela de trabalho XPQ_<pid>_<n> (o engine reabre áreas pelo nome da
// tabela) e a área abre sobre ela; DbCloseArea apaga a tabela.
//
// ponytail: tabela física, não TEMP — o pool do database/sql tem várias
// conexões e uma TEMP sumiria entre elas. Um processo que morre sem
// DbCloseArea deixa a XPQ_* no arquivo; limpar na abertura se isso pesar.

import (
	"fmt"
	"os"
	"strings"
	"sync/atomic"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

var (
	qryTabelaSeq int64
	aliasSeq     int64
)

type qryPendente struct {
	arr   *advplrt.ArrayValue
	query string
	binds []any
}

// queryAreaEngine é o motor que abre a consulta como área em memória, sem
// criar tabela (os motores remotos; o SQLite local usa a tabela XPQ_*).
type queryAreaEngine interface {
	OpenQueryArea(name, query string, args ...any) error
	DropQueryArea(name string)
}

// consultaLocal: TCGenQry roda direto no motor da VM (SQLite local ou motor
// remoto de DbConnection) em vez de passar pela conexão do dbstate.
func (v *VM) consultaLocal() bool {
	if _, conn := dbaccessActiveConn(); !conn {
		return true
	}
	_, remoto := v.dbEngine.(queryAreaEngine)
	return remoto
}

type sqlEngineOrdenado interface {
	QueryRowsOrdered(query string, args ...any) ([]string, []map[string]string, error)
}

// tcGenQryLocal roda a query no banco local; ok=false se não há banco local
// com consulta ordenada (aí vale o caminho DbConnection de sempre).
func (v *VM) tcGenQryLocal(query string, aBinds advplrt.Value) (*advplrt.ArrayValue, bool) {
	eng, ok := v.dbEngine.(sqlEngineOrdenado)
	if !ok || eng == nil || strings.TrimSpace(query) == "" {
		return nil, false
	}
	var binds []any
	if arr, ok := aBinds.(*advplrt.ArrayValue); ok && arr != nil {
		for _, el := range arr.Elements {
			binds = append(binds, dbaccessValueToAny(el))
		}
	}
	cols, rows, err := eng.QueryRowsOrdered(query, binds...)
	if err != nil {
		dbaccessSetSQLErr(err.Error())
		return advplrt.NewArray([]advplrt.Value{}), true
	}
	dbaccessSetSQLErr("")
	arr := dbaccessBuildArr(cols, rows)
	v.qryPendente = &qryPendente{arr: arr, query: query, binds: binds}
	return arr, true
}

func (v *VM) registerAreaQueryNatives(natives map[string]func(args []advplrt.Value) (advplrt.Value, error)) {
	genQry := natives["TCGENQRY"]
	natives["TCGENQRY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if v.consultaLocal() {
			if arr, ok := v.tcGenQryLocal(getArgString(args, 2, ""), nil); ok {
				return arr, nil
			}
		}
		return genQry(args)
	}
	genQry2 := natives["TCGENQRY2"]
	natives["TCGENQRY2"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if v.consultaLocal() {
			if arr, ok := v.tcGenQryLocal(getArgString(args, 2, ""), getArg(args, 3)); ok {
				return arr, nil
			}
		}
		return genQry2(args)
	}

	useArea := natives["DBUSEAREA"]
	natives["DBUSEAREA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		p := v.qryPendente
		arr, isArr := getArg(args, 2).(*advplrt.ArrayValue)
		if !isArr || p == nil || p.arr != arr {
			return useArea(args)
		}
		v.qryPendente = nil
		eng, ok := v.dbEngine.(SQLEngine)
		if !ok || eng == nil {
			return advplrt.Nil, fmt.Errorf("DbUseArea: sem banco para a query")
		}
		tabela := fmt.Sprintf("XPQ_%d_%d", os.Getpid(), atomic.AddInt64(&qryTabelaSeq, 1))
		if qe, isQA := eng.(queryAreaEngine); isQA {
			if err := qe.OpenQueryArea(tabela, p.query, p.binds...); err != nil {
				return advplrt.Nil, fmt.Errorf("DbUseArea: query: %w", err)
			}
		} else if err := eng.Exec("CREATE TABLE "+tabela+" AS "+p.query, p.binds...); err != nil {
			return advplrt.Nil, fmt.Errorf("DbUseArea: query: %w", err)
		}
		novos := append([]advplrt.Value{}, args...)
		novos[2] = advplrt.NewString(tabela)
		res, err := useArea(novos)
		if err != nil {
			if qe, isQA := eng.(queryAreaEngine); isQA {
				qe.DropQueryArea(tabela)
			} else {
				_ = eng.Exec("DROP TABLE IF EXISTS " + tabela)
			}
			return res, err
		}
		if v.qryTabelas == nil {
			v.qryTabelas = map[string]string{}
		}
		v.qryTabelas[v.dbGenAlias()] = tabela
		return res, nil
	}

	closeArea := natives["DBCLOSEAREA"]
	natives["DBCLOSEAREA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		alias := v.dbGenAlias()
		if tabela, ok := v.qryTabelas[alias]; ok {
			delete(v.qryTabelas, alias)
			if qe, ok := v.dbEngine.(queryAreaEngine); ok {
				qe.DropQueryArea(tabela)
			} else if eng, ok := v.dbEngine.(SQLEngine); ok && eng != nil {
				_ = eng.Exec("DROP TABLE IF EXISTS " + tabela)
			}
		}
		return closeArea(args)
	}

	// GetNextAlias() -> cAlias único no processo, para áreas temporárias.
	natives["GETNEXTALIAS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewString(fmt.Sprintf("XPA%05d", atomic.AddInt64(&aliasSeq, 1))), nil
	}
}
