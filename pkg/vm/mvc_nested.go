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

// Submodelo cujo dono é um grid (grid dentro de grid, ou campos por linha):
// cada linha do dono guarda os próprios filhos em Kids, e o submodelo
// filho mostra (Lines/Cur) os filhos da linha corrente do dono — trocar a
// linha do dono troca os filhos (mvcFollow).
type mvcKids struct {
	Lines []*mvcLine
	Cur   int
}

func (m *mvcModel) children(s *mvcSub) []*mvcSub {
	var out []*mvcSub
	for _, c := range m.Subs {
		if c.Owner != "" && strings.EqualFold(c.Owner, s.ID) {
			out = append(out, c)
		}
	}
	return out
}

// ownerGrid devolve o dono de s quando ele é um grid.
func (s *mvcSub) ownerGrid() *mvcSub {
	if s.Owner == "" {
		return nil
	}
	if o := s.model.sub(s.Owner); o != nil && o.Grid {
		return o
	}
	return nil
}

// mvcFollow faz os filhos de grid de owner mostrarem os filhos da linha
// corrente dele (recursivo). load: carrega do banco os filhos de uma linha
// ainda não lida; sem load (validação) a linha fica sem filhos à vista.
func (v *VM) mvcFollow(owner *mvcSub, load bool) error {
	if !owner.Grid {
		return nil
	}
	target := owner.line()
	for _, c := range owner.model.children(owner) {
		if c.parent != target || c.parent == nil {
			if c.parent != nil && !c.unloaded {
				if c.parent.Kids == nil {
					c.parent.Kids = map[string]*mvcKids{}
				}
				c.parent.Kids[c.ID] = &mvcKids{c.Lines, c.Cur}
			}
			c.Lines, c.Cur, c.unloaded = nil, 0, false
			switch {
			case target == nil:
			case target.Kids[c.ID] != nil:
				k := target.Kids[c.ID]
				c.Lines, c.Cur = k.Lines, k.Cur
			case target.Inserted || !load:
				if target.Inserted || owner.model.Op == mvcOpInsert {
					c.Lines = []*mvcLine{c.blankLine()}
				} else {
					c.unloaded = true
				}
			default:
				lines, err := v.mvcQueryLines(c, target)
				if err != nil {
					return err
				}
				c.Lines = lines
				if len(c.Lines) == 0 {
					c.Lines = []*mvcLine{c.blankLine()}
				}
			}
			c.parent = target
			if target != nil && (target.Inserted || owner.model.Op == mvcOpInsert) {
				for _, l := range c.Lines {
					if l.Inserted && len(l.Upd) == 0 {
						if err := v.mvcRunInitsAt(c, l); err != nil {
							return err
						}
					}
				}
			}
		}
		if err := v.mvcFollow(c, load); err != nil {
			return err
		}
	}
	return nil
}

// mvcRunInitsAt roda os inicializadores numa linha nova sem mexer na
// linha corrente.
func (v *VM) mvcRunInitsAt(s *mvcSub, l *mvcLine) error {
	cur := s.Cur
	for i, x := range s.Lines {
		if x == l {
			s.Cur = i
		}
	}
	err := v.mvcRunInits(s, l, true)
	s.Cur = cur
	return err
}

// mvcSetCur muda a linha corrente de um grid e acompanha os filhos.
func (v *VM) mvcSetCur(s *mvcSub, n int) error {
	s.Cur = n
	return v.mvcFollow(s, true)
}

// parentLines: as linhas do dono de s, com cada linha do dono dele, até o
// topo — todas as que existem em memória, não só a corrente.
func (s *mvcSub) parentLines() []*mvcLine {
	o := s.ownerGrid()
	if o == nil {
		return nil
	}
	var out []*mvcLine
	if o.ownerGrid() == nil {
		return append(out, o.Lines...)
	}
	for _, pl := range o.parentLines() {
		out = append(out, o.linesOf(pl)...)
	}
	return out
}

// linesOf: filhos de s na linha pl do dono (nil se nunca carregados).
func (s *mvcSub) linesOf(pl *mvcLine) []*mvcLine {
	if s.parent == pl && !s.unloaded {
		return s.Lines
	}
	if k := pl.Kids[s.ID]; k != nil {
		return k.Lines
	}
	return nil
}

// mvcRelValuesFor: colunas e valores da relação de s com o dono na linha pl
// (nil = linha corrente). Campo de um ancestral mais acima (ZZ4_NUM =
// ZZ1_COD num neto) vem da linha corrente daquele ancestral.
func (v *VM) mvcRelValuesFor(s *mvcSub, pl *mvcLine) ([]string, []any, error) {
	owner := s.model.sub(s.Owner)
	var cols []string
	var vals []any
	for _, r := range s.Rel {
		child := s.St.field(r[0])
		if child == nil {
			return nil, nil, fmt.Errorf("%s: campo de relação %s não existe", s.ID, r[0])
		}
		var x advplrt.Value
		found := false
		for o := owner; o != nil && !found; o = s.model.sub(o.Owner) {
			if f := o.St.field(r[1]); f != nil {
				l := o.line()
				if o == owner && pl != nil {
					l = pl
				}
				x, found = advplrt.Nil, true
				if l != nil {
					x = l.Vals[f.ID]
				}
			}
			if o.Owner == "" {
				break
			}
		}
		if !found {
			var err error
			if x, err = v.evalMacroString(r[1]); err != nil {
				return nil, nil, fmt.Errorf("%s: relação %s: %w", s.ID, r[1], err)
			}
		}
		x = mvcConv(child, x)
		cols = append(cols, child.ID)
		vals = append(vals, mvcSQLValue(child, x))
	}
	return cols, vals, nil
}

// mvcQueryLines lê do banco as linhas de s ligadas à linha pl do dono.
func (v *VM) mvcQueryLines(s *mvcSub, pl *mvcLine) ([]*mvcLine, error) {
	eng, ok := v.tcSQLEngine()
	if !ok || s.St.Alias == "" {
		return nil, nil
	}
	fis, err := v.mvcPhys(s.St.Alias)
	if err != nil {
		return nil, err
	}
	cols, binds, err := v.mvcRelValuesFor(s, pl)
	if err != nil {
		return nil, err
	}
	sel := make([]string, 0, len(s.St.Fields)+1)
	for _, f := range s.St.Fields {
		if !f.Virtual {
			sel = append(sel, f.ID)
		}
	}
	sel = append(sel, "R_E_C_N_O_")
	q := "SELECT " + strings.Join(sel, ", ") + " FROM " + fis + " WHERE D_E_L_E_T_ = ' '"
	for _, c := range cols {
		q += " AND " + c + " = ?"
	}
	q += s.l8dFiltroCarga() // SetLoadFilter
	if ob := mvcOrderBy(s.St, s.Order); ob != "" {
		q += " ORDER BY " + ob
	} else {
		q += " ORDER BY R_E_C_N_O_"
	}
	rows, err := eng.QueryRows(q, binds...)
	if err != nil {
		return nil, fmt.Errorf("%s: carga: %w", s.ID, err)
	}
	var out []*mvcLine
	for _, r := range rows {
		l := s.blankLine()
		l.Inserted = false
		l.Recno, _ = strconv.Atoi(strings.TrimSpace(rowGet(r, "R_E_C_N_O_")))
		for _, f := range s.St.Fields {
			if !f.Virtual {
				l.Vals[f.ID] = mvcConv(f, advplrt.NewString(rowGet(r, f.ID)))
			}
		}
		out = append(out, l)
	}
	return out, nil
}

// mvcCommitGroups devolve, para gravar s, cada grupo de linhas com a linha
// do dono a que pertence. Filhos de linha apagada (ou exclusão do modelo)
// que nunca foram lidos são carregados para serem apagados também.
func (v *VM) mvcCommitGroups(s *mvcSub) ([]*mvcLine, [][]*mvcLine, error) {
	if s.ownerGrid() == nil {
		return []*mvcLine{nil}, [][]*mvcLine{s.Lines}, nil
	}
	var pls []*mvcLine
	var groups [][]*mvcLine
	for _, pl := range s.parentLines() {
		lines := s.linesOf(pl)
		gone := pl.Deleted || s.model.Op == mvcOpDelete
		if lines == nil && gone && !pl.Inserted {
			var err error
			if lines, err = v.mvcQueryLines(s, pl); err != nil {
				return nil, nil, err
			}
		}
		if gone {
			for _, l := range lines {
				l.Deleted = true
			}
		}
		pls, groups = append(pls, pl), append(groups, lines)
	}
	return pls, groups, nil
}

// mvcSettleNested acerta, depois do commit, os filhos guardados nas linhas
// do dono (as linhas à vista já passaram por settle).
func (s *mvcSub) settleNested() {
	if s.ownerGrid() == nil {
		return
	}
	for _, pl := range s.parentLines() {
		if k := pl.Kids[s.ID]; k != nil && (s.parent != pl || s.unloaded) {
			tmp := &mvcSub{Lines: k.Lines, Cur: k.Cur}
			tmp.settle()
			k.Lines, k.Cur = tmp.Lines, tmp.Cur
		}
	}
}
