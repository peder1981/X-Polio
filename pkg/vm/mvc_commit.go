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

// engine com transação explícita (SQLite, Remote, ponte DBAccess)
type mvcTxEngine interface {
	BeginTx() error
	CommitTx() error
	RollbackTx() error
}

// mvcFail grava a mensagem (se o bloco não gravou uma) e devolve .F.
func (m *mvcModel) fail(idForm, msg string) bool {
	if m.Err[5] == nil || advplrt.ToString(m.Err[5]) == "" {
		m.setErr(idForm, "", msg)
	}
	return false
}

// mvcVld: bPre de cada sub, bLinePost de cada linha viva de grid, bPos de
// cada sub, bPos do modelo. O primeiro .F. para.
func (v *VM) mvcVld(m *mvcModel) (bool, error) {
	if !m.Active {
		return m.fail(m.ID, m.ID+": modelo não está ativo"), nil
	}
	m.setErr("", "", "")
	for _, s := range m.Subs {
		if s.Grid && s.ownerGrid() == nil {
			if ok, err := v.mvcVldGrid(m, s); err != nil || !ok {
				return ok, err
			}
		}
	}
	if m.Op != mvcOpDelete {
		for _, s := range m.Subs {
			if !v.mvcObrigat(s) {
				return false, nil
			}
		}
	}
	for _, s := range m.Subs {
		if s.OnlyView && len(s.Calc) > 0 {
			continue
		}
		ev := "FieldPosVld"
		if s.Grid {
			ev = "GridPosVld"
		}
		ok, err := v.runVld(s.bPos, s.obj)
		if err == nil && ok {
			ok, err = v.mvcFire(m, ev, s.obj, advplrt.NewString(s.ID))
		}
		if err == nil && ok {
			ok, err = v.mvcPE(m, s.obj, "FORMPOS")
		}
		if err != nil || !ok {
			return m.fail(s.ID, s.ID+": validação recusada"), err
		}
	}
	ok, err := v.runVld(m.bPos, m.obj)
	if err == nil && ok {
		ok, err = v.mvcFire(m, "ModelPosVld", m.obj, advplrt.NewString(m.ID))
	}
	if err == nil && ok {
		ok, err = v.mvcPE(m, m.obj, "MODELPOS")
	}
	if err != nil || !ok {
		return m.fail(m.ID, m.ID+": validação recusada"), err
	}
	return true, nil
}

// mvcVldGrid valida cada linha viva do grid (bLinePost, evento, PE) e,
// em cada uma, os grids filhos já carregados daquela linha.
func (v *VM) mvcVldGrid(m *mvcModel, s *mvcSub) (bool, error) {
	cur := s.Cur
	defer func() {
		s.Cur = cur
		_ = v.mvcFollow(s, false)
	}()
	for i, l := range s.Lines {
		if l.Deleted {
			continue
		}
		s.Cur = i
		if err := v.mvcFollow(s, false); err != nil {
			return false, err
		}
		if msg := s.l8dLinhaRepetida(i); msg != "" { // SetUniqueLine
			return m.fail(s.ID, msg), nil
		}
		n := advplrt.NewNumber(float64(i + 1))
		ok, err := v.runVld(s.bLinePost, s.obj, n)
		if err == nil && ok {
			ok, err = v.mvcFire(m, "GridLinePosVld", s.obj, advplrt.NewString(s.ID), n)
		}
		if err == nil && ok {
			ok, err = v.mvcPE(m, s.obj, "FORMLINEPOS", n)
		}
		if err != nil || !ok {
			return m.fail(s.ID, fmt.Sprintf("%s: linha %d recusada", s.ID, i+1)), err
		}
		for _, c := range m.children(s) {
			if c.Grid && !c.unloaded {
				if ok, err := v.mvcVldGrid(m, c); err != nil || !ok {
					return ok, err
				}
			}
		}
	}
	return true, nil
}

// mvcCommit: bCommit do modelo substitui a gravação padrão (FWFormCommit).
func (v *VM) mvcCommit(m *mvcModel) (bool, error) {
	if !m.Active {
		return m.fail(m.ID, m.ID+": modelo não está ativo"), nil
	}
	if isBlock(m.bCommit) {
		return v.runVld(m.bCommit, m.obj)
	}
	return v.fwFormCommit(m)
}

// fwFormCommit grava o modelo inteiro numa transação: falha em qualquer
// comando desfaz tudo e devolve .F. com a mensagem do banco.
func (v *VM) fwFormCommit(m *mvcModel) (bool, error) {
	if m.Op == mvcOpView {
		return true, nil
	}
	eng, ok := v.tcSQLEngine()
	if !ok {
		return m.fail(m.ID, m.ID+": nenhum banco de dados conectado"), nil
	}
	id := advplrt.NewString(m.ID)
	if _, err := v.mvcFire(m, "BeforeTTS", m.obj, id); err != nil {
		return false, err
	}
	// Mesma pilha do Begin Transaction: DisarmTransaction e InTransact
	// valem dentro do commit, e um Begin Transaction de fora o envolve.
	if err := v.beginTranOn(eng); err != nil {
		return m.fail(m.ID, m.ID+": "+err.Error()), nil
	}
	var err error
	for _, s := range m.Subs {
		if s.St.Alias == "" || s.OnlyView || s.l8d.onlyQuery {
			continue
		}
		ins := advplrt.NewBool(m.Op == mvcOpInsert)
		if _, err = v.mvcPE(m, s.obj, "FORMCOMMITTTSPRE", ins); err != nil {
			break
		}
		if err = v.mvcCommitSub(eng, m, s); err != nil {
			break
		}
		if _, err = v.mvcPE(m, s.obj, "FORMCOMMITTTSPOS", ins); err != nil {
			break
		}
	}
	if err == nil {
		if _, err = v.mvcFire(m, "InTTS", m.obj, id); err == nil {
			_, err = v.mvcPE(m, m.obj, "MODELCOMMITTTS")
		}
	}
	disarmed := v.tranDisarmed
	if cerr := v.endTran(err == nil); cerr != nil && err == nil {
		err = cerr
	}
	if err == nil && disarmed {
		err = fmt.Errorf("transação desfeita por DisarmTransaction")
	}
	if err != nil {
		return m.fail(m.ID, m.ID+": "+err.Error()), nil
	}
	for _, s := range m.Subs {
		s.settle()
		s.settleNested()
	}
	if _, err := v.mvcFire(m, "AfterTTS", m.obj, id); err != nil {
		return false, err
	}
	_, err = v.mvcPE(m, m.obj, "MODELCOMMITNTTS")
	return err == nil, err
}

// settle marca o estado gravado: sem pendências, apagadas saem.
func (s *mvcSub) settle() {
	vivas := s.Lines[:0]
	for _, l := range s.Lines {
		if l.Deleted {
			continue
		}
		l.Inserted, l.Upd = false, map[string]bool{}
		vivas = append(vivas, l)
	}
	s.Lines = vivas
	if s.Cur >= len(s.Lines) {
		s.Cur = len(s.Lines) - 1
	}
	if s.Cur < 0 {
		s.Cur = 0
	}
}

func (v *VM) mvcCommitSub(eng SQLEngine, m *mvcModel, s *mvcSub) error {
	fis, err := v.mvcPhys(s.St.Alias)
	if err != nil {
		return err
	}
	phys := v.mvcPhysCols(eng, fis)
	pls, groups, err := v.mvcCommitGroups(s)
	if err != nil {
		return err
	}
	for gi, lines := range groups {
		var relCols []string
		var relVals []any
		if s.Owner != "" && len(s.Rel) > 0 {
			if relCols, relVals, err = v.mvcRelValuesFor(s, pls[gi]); err != nil {
				return err
			}
		}
		for _, l := range lines {
			switch {
			case m.Op == mvcOpDelete || l.Deleted:
				if !l.Inserted {
					err = mvcSoftDelete(eng, fis, phys, l.Recno)
				}
			case l.Inserted:
				if len(l.Upd) == 0 && (s.Grid || m.Op == mvcOpUpdate) {
					continue // linha nunca preenchida (grid, ou complemento na alteração) não grava
				}
				err = v.mvcInsert(eng, fis, phys, s, l, relCols, relVals)
			case len(l.Upd) > 0:
				if l.Recno <= 0 {
					err = fmt.Errorf("registro a alterar sem R_E_C_N_O_ (não carregado do banco)")
				} else {
					err = mvcUpdate(eng, fis, phys, s, l)
				}
			}
			if err != nil {
				return fmt.Errorf("%s: %w", s.ID, err)
			}
		}
	}
	return nil
}

// mvcPhysCols devolve as colunas físicas da tabela (o RemoteSQLEngine
// emula PRAGMA table_info em Postgres/MSSQL/Oracle).
func (v *VM) mvcPhysCols(eng SQLEngine, fis string) map[string]bool {
	return tableCols(eng, fis)
}

func (s *mvcSub) persistable(f *mvcField, phys map[string]bool) bool {
	return !f.Virtual && (len(phys) == 0 || phys[f.ID])
}

func (v *VM) mvcInsert(eng SQLEngine, fis string, phys map[string]bool, s *mvcSub, l *mvcLine, relCols []string, relVals []any) error {
	vals := map[string]any{}
	var order []string
	put := func(c string, x any) {
		if _, ok := vals[c]; !ok {
			order = append(order, c)
		}
		vals[c] = x
	}
	for _, f := range s.St.Fields {
		if s.persistable(f, phys) {
			put(f.ID, mvcSQLValue(f, l.Vals[f.ID]))
		}
	}
	for i, c := range relCols {
		put(c, relVals[i])
		if f := s.St.field(c); f != nil {
			l.Vals[f.ID] = mvcConv(f, advplrt.NewString(fmt.Sprint(relVals[i])))
		}
	}
	if len(phys) == 0 || phys["D_E_L_E_T_"] {
		put("D_E_L_E_T_", " ")
	}
	if phys["R_E_C_D_E_L_"] {
		put("R_E_C_D_E_L_", 0)
	}
	if len(phys) == 0 || phys["R_E_C_N_O_"] {
		n, err := mvcNextRecno(eng, fis)
		if err != nil {
			return err
		}
		put("R_E_C_N_O_", n)
		l.Recno = int(n)
	}
	args := make([]any, len(order))
	marks := make([]string, len(order))
	for i, c := range order {
		args[i], marks[i] = vals[c], "?"
	}
	return eng.Exec("INSERT INTO "+fis+" ("+strings.Join(order, ", ")+") VALUES ("+strings.Join(marks, ", ")+")", args...)
}

func mvcNextRecno(eng SQLEngine, fis string) (int64, error) {
	if n, ok := eng.(interface{ NextRecno(string) (int64, error) }); ok {
		return n.NextRecno(fis)
	}
	rows, err := eng.QueryRows("SELECT MAX(R_E_C_N_O_) AS N FROM " + fis)
	if err != nil {
		return 0, err
	}
	var n float64
	if len(rows) > 0 {
		n, _ = strconv.ParseFloat(strings.TrimSpace(rowGet(rows[0], "N")), 64)
	}
	return int64(n) + 1, nil
}

func mvcUpdate(eng SQLEngine, fis string, phys map[string]bool, s *mvcSub, l *mvcLine) error {
	var sets []string
	var args []any
	for _, f := range s.St.Fields {
		if l.Upd[f.ID] && s.persistable(f, phys) {
			sets = append(sets, f.ID+" = ?")
			args = append(args, mvcSQLValue(f, l.Vals[f.ID]))
		}
	}
	if len(sets) == 0 {
		return nil
	}
	args = append(args, l.Recno)
	return eng.Exec("UPDATE "+fis+" SET "+strings.Join(sets, ", ")+" WHERE R_E_C_N_O_ = ?", args...)
}

func mvcSoftDelete(eng SQLEngine, fis string, phys map[string]bool, recno int) error {
	set := "D_E_L_E_T_ = '*'"
	if phys["R_E_C_D_E_L_"] {
		set += ", R_E_C_D_E_L_ = R_E_C_N_O_"
	}
	return eng.Exec("UPDATE "+fis+" SET "+set+" WHERE R_E_C_N_O_ = ?", recno)
}
