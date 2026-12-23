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
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Operações do modelo (FWMVCDEF.CH).
const (
	mvcOpView       = 1
	mvcOpInsert     = 3
	mvcOpUpdate     = 4
	mvcOpDelete     = 5
	mvcOpOnlyUpdate = 6
)

// mvcModel é o estado nativo de um MPFormModel/FWFormModel.
type mvcModel struct {
	ID, Desc                                string
	Op                                      int
	Active                                  bool
	prevActive                              *mvcModel                // FWModelActive anterior à ativação
	memPrev                                 map[string]advplrt.Value // valor de antes das M-> publicadas (nil: não existia)
	Subs                                    []*mvcSub
	PK                                      []string
	bPre, bPos, bCommit, bCancel, bActivate advplrt.Value
	bDeActivate, bVldActivate               advplrt.Value
	Err                                     [9]advplrt.Value
	obj                                     *advplrt.ObjectValue
	curForm, curField                       string      // campo em validação (Help())
	Events                                  []*mvcEvent // InstallEvent
	PE                                      bool        // MPFormModel: chama o ponto de entrada User Function <ID>
}

// mvcSub é um submodelo (AddFields ou AddGrid).
type mvcSub struct {
	ID, Owner, Desc                        string
	Grid                                   bool
	St                                     *mvcStruct
	Lines                                  []*mvcLine
	Cur                                    int // índice 0-based da linha corrente
	bPre, bPos, bLinePre, bLinePost, bLoad advplrt.Value
	Rel                                    [][2]string
	Order                                  string
	NoInsert, NoUpdate, NoDelete           bool
	OnlyView, Optional                     bool
	model                                  *mvcModel
	obj                                    *advplrt.ObjectValue
	Calc                                   []*mvcCalc // AddCalc: submodelo de totais (não grava)
	parent                                 *mvcLine   // dono grid: linha cujos filhos estão em Lines
	unloaded                               bool       // filhos de parent ainda não lidos do banco
	l8d                                    mvcSubL8d  // leva 8d: SetUniqueLine, SetMaxLine...
}

// mvcCalc é um total de AddCalc sobre um campo do grid.
type mvcCalc struct {
	Grid, Field, ID, Op    string
	bCond, bInit, bFormula advplrt.Value
}

// mvcLine é uma linha de dados (submodelo de campos tem exatamente uma).
type mvcLine struct {
	Vals              map[string]advplrt.Value
	Upd               map[string]bool
	Recno             int
	Inserted, Deleted bool
	Kids              map[string]*mvcKids // filhos desta linha, quando ela é de um grid dono
}

func (m *mvcModel) sub(id string) *mvcSub {
	for _, s := range m.Subs {
		if strings.EqualFold(s.ID, strings.TrimSpace(id)) {
			return s
		}
	}
	return nil
}

// master é o primeiro submodelo de campos sem dono.
func (m *mvcModel) master() *mvcSub {
	for _, s := range m.Subs {
		if !s.Grid && s.Owner == "" {
			return s
		}
	}
	return nil
}

func (s *mvcSub) line() *mvcLine {
	if s.Cur < 0 || s.Cur >= len(s.Lines) {
		return nil
	}
	return s.Lines[s.Cur]
}

// setErr grava a mensagem de erro do modelo no layout MODEL_MSGERR_* (9 posições).
func (m *mvcModel) setErr(idForm, idField, msg string) {
	for i := range m.Err {
		m.Err[i] = advplrt.NewString("")
	}
	m.Err[0] = advplrt.NewString(idForm)
	m.Err[1] = advplrt.NewString(idField)
	m.Err[2] = advplrt.NewString(idForm)
	m.Err[3] = advplrt.NewString(idField)
	m.Err[5] = advplrt.NewString(msg)
}

func (m *mvcModel) errArray() advplrt.Value {
	el := make([]advplrt.Value, 9)
	for i, e := range m.Err {
		if e == nil {
			e = advplrt.NewString("")
		}
		el[i] = e
	}
	return advplrt.NewArray(el)
}

// mvcBlank é o valor em branco de um campo pelo tipo.
func mvcBlank(f *mvcField) advplrt.Value {
	switch strings.ToUpper(f.Tipo) {
	case "N":
		return advplrt.NewNumber(0)
	case "D":
		return advplrt.NewDate(time.Time{})
	case "L":
		return advplrt.False
	case "C":
		return advplrt.NewString(strings.Repeat(" ", f.Tam))
	}
	return advplrt.NewString("")
}

// mvcConv adapta um valor vindo do banco ao tipo do campo: texto numérico
// vira número, AAAAMMDD vira data, "T"/"1" vira lógico, caractere ganha
// PadR ao tamanho da estrutura.
func mvcConv(f *mvcField, x advplrt.Value) advplrt.Value {
	if x == nil || advplrt.IsNil(x) {
		return mvcBlank(f)
	}
	raw := advplrt.ToString(x)
	switch strings.ToUpper(f.Tipo) {
	case "N":
		if _, ok := x.(*advplrt.NumberValue); ok {
			return x
		}
		n, _ := strconv.ParseFloat(strings.TrimSpace(raw), 64)
		return advplrt.NewNumber(n)
	case "D":
		if _, ok := x.(*advplrt.DateValue); ok {
			return x
		}
		t, err := time.Parse("20060102", strings.TrimSpace(raw))
		if err != nil {
			return advplrt.NewDate(time.Time{})
		}
		return advplrt.NewDate(t)
	case "L":
		if _, ok := x.(*advplrt.BoolValue); ok {
			return x
		}
		r := strings.ToUpper(strings.TrimSpace(raw))
		return advplrt.NewBool(r == "T" || r == "1" || r == ".T." || r == "TRUE")
	case "C":
		if f.Tam > 0 && len([]rune(raw)) < f.Tam {
			raw += strings.Repeat(" ", f.Tam-len([]rune(raw)))
		}
		return advplrt.NewString(raw)
	}
	return advplrt.NewString(raw)
}

func (s *mvcSub) blankLine() *mvcLine {
	l := &mvcLine{Vals: map[string]advplrt.Value{}, Upd: map[string]bool{}, Inserted: true}
	for _, f := range s.St.Fields {
		l.Vals[f.ID] = mvcBlank(f)
	}
	return l
}

// newMvcModelObject cria o objeto AdvPL de um MPFormModel ainda sem New().
func newMvcModelObject(className string) *advplrt.ObjectValue {
	m := &mvcModel{Op: mvcOpView}
	obj := advplrt.NewObject(className, nil)
	obj.Native = m
	m.obj = obj
	return obj
}

func (v *VM) newMvcSub(m *mvcModel, grid bool, args []advplrt.Value) (*mvcSub, error) {
	st, ok := structOf(getArg(args, 2))
	if !ok {
		return nil, fmt.Errorf("%s: estrutura inválida para o submodelo %s", map[bool]string{false: "AddFields", true: "AddGrid"}[grid], getArgString(args, 0, ""))
	}
	s := &mvcSub{ID: strings.TrimSpace(getArgString(args, 0, "")), Owner: strings.TrimSpace(getArgString(args, 1, "")),
		Grid: grid, St: st, model: m}
	if grid {
		s.bLinePre, s.bLinePost, s.bPre, s.bPos, s.bLoad = getArg(args, 3), getArg(args, 4), getArg(args, 5), getArg(args, 6), getArg(args, 7)
	} else {
		s.bPre, s.bPos, s.bLoad = getArg(args, 3), getArg(args, 4), getArg(args, 5)
	}
	obj := advplrt.NewObject(map[bool]string{false: "FWFormFieldsModel", true: "FWFormGridModel"}[grid], nil)
	obj.Native = s
	s.obj = obj
	m.Subs = append(m.Subs, s)
	return s, nil
}

func structOf(x advplrt.Value) (*mvcStruct, bool) {
	o, ok := x.(*advplrt.ObjectValue)
	if !ok {
		return nil, false
	}
	st, ok := o.Native.(*mvcStruct)
	return st, ok
}

func isBlock(x advplrt.Value) bool {
	_, ok := x.(*advplrt.CodeBlockValue)
	return ok
}

// runVld roda um bloco de validação; ausente = .T.
func (v *VM) runVld(b advplrt.Value, args ...advplrt.Value) (bool, error) {
	if !isBlock(b) {
		return true, nil
	}
	r, err := v.callBlockSync(b, args...)
	if err != nil {
		return false, err
	}
	return advplrt.ToBool(r), nil
}

// mvcActivate carrega os dados conforme a operação. Ver plano, Task 3.
func (v *VM) mvcActivate(m *mvcModel) (bool, error) {
	if m.Active {
		return true, nil
	}
	m.setErr("", "", "")
	ok, err := v.runVld(m.bVldActivate, m.obj)
	if err == nil && ok {
		ok, err = v.mvcFire(m, "VldActivate", m.obj, advplrt.NewString(m.ID))
	}
	if err == nil && ok {
		ok, err = v.mvcPE(m, m.obj, "MODELVLDACTIVE")
	}
	if err != nil || !ok {
		if m.Err[5] == nil || advplrt.ToString(m.Err[5]) == "" {
			m.setErr(m.ID, "", m.ID+": ativação recusada")
		}
		return false, err
	}
	for _, s := range m.Subs {
		s.Lines, s.Cur, s.parent, s.unloaded = nil, 0, nil, false
	}
	if m.Op == mvcOpInsert {
		for _, s := range m.Subs {
			if !s.Grid {
				s.Lines = []*mvcLine{s.blankLine()}
			}
		}
		for _, s := range m.Subs {
			if s.Grid {
				// Protheus: na inclusão o grid nasce com uma linha em branco.
				s.Lines = []*mvcLine{s.blankLine()}
			}
		}
	} else {
		if ok, err := v.mvcLoadFields(m); err != nil || !ok {
			return false, err
		}
		for _, s := range m.Subs {
			if s.Grid && s.ownerGrid() == nil {
				if err := v.mvcLoadGrid(s); err != nil {
					m.setErr(s.ID, "", err.Error())
					return false, nil
				}
			}
		}
	}
	for _, s := range m.Subs {
		if s.Grid && s.ownerGrid() == nil {
			if err := v.mvcFollow(s, true); err != nil {
				m.setErr(s.ID, "", err.Error())
				return false, nil
			}
		}
	}
	m.Active = true
	if v.mvcActive != m {
		m.prevActive = v.mvcActive // pilha: DeActivate devolve o anterior
	}
	v.mvcActive = m
	v.mvcSetIncAlt(m.Op)
	for _, s := range m.Subs {
		cur := s.Cur
		for i, l := range s.Lines {
			s.Cur = i
			if err := v.mvcRunInits(s, l, m.Op == mvcOpInsert || l.Inserted); err != nil {
				return false, err
			}
		}
		s.Cur = cur
	}
	if isBlock(m.bActivate) {
		if _, err := v.callBlockSync(m.bActivate, m.obj); err != nil {
			return false, err
		}
	}
	_, err = v.mvcFire(m, "Activate", m.obj, advplrt.False)
	return err == nil, err
}

// mvcLoadFields carrega os submodelos de campos do registro posicionado
// (mestre) ou via bLoad; os demais submodelos de campos nascem em branco.
func (v *VM) mvcLoadFields(m *mvcModel) (bool, error) {
	mst := m.master()
	for _, s := range m.Subs {
		if s.Grid {
			continue
		}
		if isBlock(s.bLoad) {
			r, err := v.callBlockSync(s.bLoad, s.obj, advplrt.False)
			if err != nil {
				return false, err
			}
			l := s.blankLine()
			l.Inserted = false
			vals, _ := r.(*advplrt.ArrayValue)
			if vals != nil && len(vals.Elements) > 0 {
				if inner, ok := vals.Elements[0].(*advplrt.ArrayValue); ok {
					if len(vals.Elements) > 1 {
						l.Recno = int(advplrt.ToFloat(vals.Elements[1]))
					}
					vals = inner
				}
				for i, f := range s.St.Fields {
					if i < len(vals.Elements) {
						l.Vals[f.ID] = mvcConv(f, vals.Elements[i])
					}
				}
			}
			s.Lines = []*mvcLine{l}
			continue
		}
		if s != mst {
			// complemento ligado ao dono (AddFields com SetRelation): o
			// registro relacionado; sem ele, nasce para inclusão
			if len(s.Rel) > 0 && s.ownerGrid() == nil {
				lines, err := v.mvcQueryLines(s, nil)
				if err != nil {
					m.setErr(s.ID, "", err.Error())
					return false, nil
				}
				if len(lines) == 0 {
					lines = []*mvcLine{s.blankLine()}
				}
				s.Lines = lines[:1]
				continue
			}
			if s.ownerGrid() != nil {
				continue // acompanha a linha do grid dono (mvcFollow)
			}
			l := s.blankLine()
			l.Inserted = false
			s.Lines = []*mvcLine{l}
			continue
		}
		l, err := v.mvcLineFromArea(s)
		if err != nil || l == nil {
			if err == nil {
				m.setErr(s.ID, "", s.ID+": registro não posicionado na área "+s.St.Alias)
			}
			return false, err
		}
		s.Lines = []*mvcLine{l}
	}
	return true, nil
}

// mvcLineFromArea lê o registro corrente da área do alias da estrutura;
// nil se a área não estiver posicionada (EOF/BOF ou sem engine).
func (v *VM) mvcLineFromArea(s *mvcSub) (*mvcLine, error) {
	if v.dbEngine == nil || s.St.Alias == "" {
		return nil, nil
	}
	anterior := v.currentAlias
	if !strings.EqualFold(anterior, s.St.Alias) {
		if err := v.dbEngine.SelectArea(v.physAlias(s.St.Alias)); err != nil {
			return nil, nil
		}
		defer func() {
			if anterior != "" {
				_ = v.dbEngine.SelectArea(v.physAlias(anterior))
			}
		}()
	}
	if v.dbEngine.EOF() {
		return nil, nil
	}
	l := &mvcLine{Vals: map[string]advplrt.Value{}, Upd: map[string]bool{}, Recno: v.dbEngine.RecNo()}
	for _, f := range s.St.Fields {
		x, err := v.dbEngine.FieldGet(f.ID)
		if err != nil {
			x = advplrt.Nil
		}
		l.Vals[f.ID] = mvcConv(f, x)
	}
	return l, nil
}

// mvcRelValues resolve os valores da relação do grid a partir da linha
// corrente do dono: campo do dono ou expressão AdvPL (macro). O valor
// ganha PadR ao tamanho do campo filho (o banco guarda char com padding).
func (v *VM) mvcRelValues(s *mvcSub) ([]string, []any, error) {
	return v.mvcRelValuesFor(s, nil)
}

// mvcSQLValue converte para o formato gravado no banco: data AAAAMMDD,
// lógico T/F, número como número, char como está.
func mvcSQLValue(f *mvcField, x advplrt.Value) any {
	switch t := x.(type) {
	case *advplrt.DateValue:
		if t.Val.IsZero() {
			return strings.Repeat(" ", 8)
		}
		return t.Val.Format("20060102")
	case *advplrt.BoolValue:
		if t.Val {
			return "T"
		}
		return "F"
	case *advplrt.NumberValue:
		return t.Val
	}
	// C completado com espaços até o tamanho (Oracle grava '' como NULL)
	c := advplrt.ToString(x)
	if f != nil && strings.EqualFold(advplrt.ToString(f.M[mfTipo]), "M") {
		return c
	}
	n := 1
	if f != nil && int(advplrt.ToFloat(f.M[mfTam])) > 0 {
		n = int(advplrt.ToFloat(f.M[mfTam]))
	}
	if len([]rune(c)) < n {
		c += strings.Repeat(" ", n-len([]rune(c)))
	}
	return c
}

// mvcPhys devolve o nome físico da tabela do alias (RetSqlName).
func (v *VM) mvcPhys(alias string) (string, error) {
	fis := alias
	if fn, ok := v.natives["RETSQLNAME"]; ok {
		r, err := fn.Fn([]advplrt.Value{advplrt.NewString(alias)})
		if err != nil {
			return "", err
		}
		fis = advplrt.ToString(r)
	}
	if !identRe.MatchString(fis) {
		return "", fmt.Errorf("nome de tabela inválido para o alias %s: %q", alias, fis)
	}
	return fis, nil
}

// mvcOrderBy traduz a chave de índice "A+DTOS(B)+C" em "A, B, C" com os
// campos da estrutura (função em volta do campo é descartada).
func mvcOrderBy(st *mvcStruct, order string) string {
	var out []string
	for _, part := range strings.Split(order, "+") {
		part = strings.TrimSpace(part)
		if i := strings.LastIndex(part, "("); i >= 0 {
			part = strings.TrimSpace(strings.Trim(part[i+1:], ") "))
			if j := strings.Index(part, ","); j >= 0 {
				part = strings.TrimSpace(part[:j])
			}
		}
		if f := st.field(part); f != nil {
			out = append(out, f.ID)
		}
	}
	return strings.Join(out, ", ")
}

// mvcLoadGrid carrega as linhas do grid pela relação (ou pelo bLoad).
func (v *VM) mvcLoadGrid(s *mvcSub) error {
	s.Lines, s.Cur = nil, 0
	if isBlock(s.bLoad) {
		r, err := v.callBlockSync(s.bLoad, s.obj, advplrt.False)
		if err != nil {
			return err
		}
		if a, ok := r.(*advplrt.ArrayValue); ok {
			for _, e := range a.Elements {
				// formato do bLoad de grid: {nRecno, {valores na ordem da estrutura}}
				par, ok := e.(*advplrt.ArrayValue)
				if !ok || len(par.Elements) < 2 {
					continue
				}
				vals, _ := par.Elements[1].(*advplrt.ArrayValue)
				l := s.blankLine()
				l.Inserted, l.Recno = false, int(advplrt.ToFloat(par.Elements[0]))
				for i, f := range s.St.Fields {
					if vals != nil && i < len(vals.Elements) {
						l.Vals[f.ID] = mvcConv(f, vals.Elements[i])
					}
				}
				s.Lines = append(s.Lines, l)
			}
		}
		return nil
	}
	lines, err := v.mvcQueryLines(s, nil)
	s.Lines = lines
	return err
}

func (s *mvcSub) lineAt(args []advplrt.Value) *mvcLine {
	n := s.Cur
	if x := getArg(args, 0); !advplrt.IsNil(x) {
		n = int(advplrt.ToFloat(x)) - 1
	}
	if n < 0 || n >= len(s.Lines) {
		return nil
	}
	return s.Lines[n]
}

func (s *mvcSub) length(noDeleted bool) int {
	if !noDeleted {
		return len(s.Lines)
	}
	n := 0
	for _, l := range s.Lines {
		if !l.Deleted {
			n++
		}
	}
	return n
}

// callMvcGridMethod trata os métodos exclusivos de grid; ok=false se não for um deles.
func (v *VM) callMvcGridMethod(s *mvcSub, method string, args []advplrt.Value) (bool, error) {
	num := func(n int) (bool, error) { return true, v.push(advplrt.NewNumber(float64(n))) }
	boolean := func(b bool) (bool, error) { return true, v.push(advplrt.NewBool(b)) }
	edit := s.model.Active && s.model.Op != mvcOpView && s.model.Op != mvcOpDelete && !s.OnlyView
	switch method {
	case "LENGTH":
		return num(s.length(advplrt.ToBool(getArg(args, 0))))
	case "GETQTDLINE":
		return num(len(s.Lines))
	case "GOLINE", "SETLINE":
		if n := int(advplrt.ToFloat(getArg(args, 0))) - 1; n >= 0 && n < len(s.Lines) {
			if err := v.mvcSetCur(s, n); err != nil {
				return true, err
			}
		}
		return num(s.Cur + 1)
	case "GETLINE":
		return num(s.Cur + 1)
	case "ADDLINE":
		if s.l8d.maxLine > 0 && s.length(true) >= s.l8d.maxLine {
			s.model.setErr(s.ID, "", fmt.Sprintf("%s: o grid aceita no máximo %d linhas", s.ID, s.l8d.maxLine))
			return num(0)
		}
		if !edit || s.NoInsert {
			s.model.setErr(s.ID, "", s.ID+": grid não permite incluir linhas")
			return num(0)
		}
		s.Lines = append(s.Lines, s.blankLine())
		s.Cur = len(s.Lines) - 1
		if err := v.mvcRunInits(s, s.Lines[s.Cur], true); err != nil {
			return true, err
		}
		if err := v.mvcFollow(s, true); err != nil {
			return true, err
		}
		return num(len(s.Lines))
	case "DELETELINE", "UNDELETELINE":
		l := s.line()
		if l == nil || !edit || s.NoDelete {
			s.model.setErr(s.ID, "", s.ID+": grid não permite apagar linhas")
			return boolean(false)
		}
		if l.Deleted == (method == "DELETELINE") {
			return boolean(true)
		}
		act := "UNDELETE"
		if method == "DELETELINE" {
			act = "DELETE"
		}
		if ok, err := v.mvcPre(s, act, "", nil, nil); err != nil || !ok {
			if err != nil {
				return true, err
			}
			return boolean(false)
		}
		l.Deleted = method == "DELETELINE"
		return boolean(true)
	case "ISDELETED":
		l := s.lineAt(args)
		return boolean(l != nil && l.Deleted)
	case "ISINSERTED":
		l := s.lineAt(args)
		return boolean(l != nil && l.Inserted)
	case "ISUPDATED":
		l := s.lineAt(args)
		return boolean(l != nil && len(l.Upd) > 0)
	case "SETNOINSERTLINE":
		s.NoInsert = len(args) == 0 || advplrt.ToBool(getArg(args, 0))
		return true, v.push(advplrt.Nil)
	case "SETNOUPDATELINE":
		s.NoUpdate = len(args) == 0 || advplrt.ToBool(getArg(args, 0))
		return true, v.push(advplrt.Nil)
	case "SETNODELETELINE":
		s.NoDelete = len(args) == 0 || advplrt.ToBool(getArg(args, 0))
		return true, v.push(advplrt.Nil)
	case "CANINSERTLINE":
		return boolean(edit && !s.NoInsert)
	case "CANDELETELINE":
		return boolean(edit && !s.NoDelete)
	case "CANUPDATELINE":
		l := s.line()
		return boolean(edit && l != nil && !l.Deleted && (!s.NoUpdate || l.Inserted))
	}
	return false, nil
}

func (v *VM) mvcDeActivate(m *mvcModel) {
	if isBlock(m.bDeActivate) {
		_, _ = v.callBlockSync(m.bDeActivate, m.obj)
	}
	_, _ = v.mvcFire(m, "DeActivate", m.obj)
	m.Active = false
	// as M-> do modelo valem só enquanto ele está ativo
	for k, x := range m.memPrev {
		if x == nil {
			delete(v.dynEnv, k)
		} else {
			v.dynEnv[k] = x
		}
	}
	m.memPrev = nil
	for _, s := range m.Subs {
		s.Lines, s.Cur, s.parent, s.unloaded = nil, 0, nil, false
	}
	if v.mvcActive == m {
		v.mvcActive = nil
		if p := m.prevActive; p != nil && p.Active {
			v.mvcActive = p
		}
	}
	m.prevActive = nil
}

// mvcCanSet diz se o campo do submodelo pode ser alterado agora.
func (s *mvcSub) canSet(id string) (*mvcField, *mvcLine, string) {
	m := s.model
	f := s.St.field(id)
	switch {
	case !m.Active:
		return nil, nil, m.ID + ": modelo não está ativo"
	case f == nil:
		return nil, nil, s.ID + ": campo " + strings.TrimSpace(id) + " não existe"
	case m.Op == mvcOpView || m.Op == mvcOpDelete || s.OnlyView:
		return nil, nil, s.ID + ": operação não permite alteração"
	}
	l := s.line()
	if l == nil {
		return nil, nil, s.ID + ": sem linha corrente"
	}
	if l.Deleted {
		return nil, nil, s.ID + ": linha apagada"
	}
	if s.Grid && s.NoUpdate && !l.Inserted {
		return nil, nil, s.ID + ": grid não permite alterar linhas"
	}
	return f, l, ""
}

// mvcSetValue: SetValue respeita as travas (canSet, NOUPD, WHEN), a lista
// de valores e o VALID (com as variáveis M-> atualizadas) e dispara os
// gatilhos; LoadValue só exige modelo ativo, campo existente e linha corrente.
func (v *VM) mvcSetValue(s *mvcSub, id string, x advplrt.Value, load bool) (bool, error) {
	var f *mvcField
	var l *mvcLine
	msg := ""
	if load {
		f, l = s.St.field(id), s.line()
		switch {
		case !s.model.Active:
			msg = s.model.ID + ": modelo não está ativo"
		case f == nil:
			msg = s.ID + ": campo " + strings.TrimSpace(id) + " não existe"
		case l == nil:
			msg = s.ID + ": sem linha corrente"
		}
	} else {
		var err error
		if f, l, msg, err = v.mvcCanSet(s, id); err != nil {
			return false, err
		}
	}
	if msg != "" {
		s.model.setErr(s.ID, strings.TrimSpace(id), msg)
		return false, nil
	}
	nv := mvcConv(f, x)
	if load {
		l.Vals[f.ID] = nv
		l.Upd[f.ID] = true
		v.mvcSyncMem(s.model)
		return true, nil
	}
	if vals := f.values(); len(vals) > 0 && !isEmptyValue(nv) {
		ok := false
		for _, k := range vals {
			if k == strings.TrimSpace(advplrt.ToString(nv)) {
				ok = true
			}
		}
		if !ok {
			s.model.setErr(s.ID, f.ID, fmt.Sprintf("%s: valor %s não está na lista do campo %s", s.ID, strings.TrimSpace(advplrt.ToString(nv)), f.ID))
			return false, nil
		}
	}
	old := l.Vals[f.ID]
	if ok, err := v.mvcPre(s, "SETVALUE", f.ID, nv, old); err != nil || !ok {
		return false, err
	}
	l.Vals[f.ID] = nv
	if ok, err := v.mvcFieldValid(s, f, nv, old); err != nil || !ok {
		l.Vals[f.ID] = old
		v.mvcSyncMem(s.model)
		return false, err
	}
	l.Upd[f.ID] = true
	return true, v.mvcRunTriggers(s, l, f.ID, 0)
}

// mvcFieldValid roda o VALID do campo com M-> e ReadVar() apontando para
// ele; a mensagem é a do Help() chamado na validação, ou uma padrão.
func (v *VM) mvcFieldValid(s *mvcSub, f *mvcField, nv, old advplrt.Value) (bool, error) {
	v.mvcSyncMem(s.model)
	if !isBlock(f.M[mfValid]) {
		return true, nil
	}
	m := s.model
	m.setErr("", "", "")
	prevRV, prevForm, prevField := v.readVar, m.curForm, m.curField
	v.readVar, m.curForm, m.curField = "M->"+f.ID, s.ID, f.ID
	defer func() { v.readVar, m.curForm, m.curField = prevRV, prevForm, prevField }()
	r, err := v.callBlockSync(f.M[mfValid], s.obj, advplrt.NewString(f.ID), nv, advplrt.NewNumber(float64(s.Cur+1)), old)
	if err != nil {
		return false, err
	}
	if advplrt.ToBool(r) {
		return true, nil
	}
	if m.Err[5] == nil || advplrt.ToString(m.Err[5]) == "" {
		m.setErr(s.ID, f.ID, fmt.Sprintf("%s: valor inválido para o campo %s (%s)", s.ID, f.ID, strings.TrimSpace(f.Titulo)))
	}
	return false, nil
}

// mvcCanSet: as travas de canSet mais NOUPD (alteração) e WHEN.
func (v *VM) mvcCanSet(s *mvcSub, id string) (*mvcField, *mvcLine, string, error) {
	f, l, msg := s.canSet(id)
	if msg != "" {
		return nil, nil, msg, nil
	}
	if f.noUpd() && s.model.Op == mvcOpUpdate && !l.Inserted {
		return nil, nil, s.ID + ": campo " + f.ID + " não pode ser alterado", nil
	}
	if isBlock(f.M[mfWhen]) {
		v.mvcSyncMem(s.model)
		r, err := v.callBlockSync(f.M[mfWhen], s.obj, advplrt.NewString(f.ID))
		if err != nil {
			return nil, nil, "", err
		}
		if !advplrt.ToBool(r) {
			return nil, nil, s.ID + ": campo " + f.ID + " não está habilitado para edição", nil
		}
	}
	return f, l, "", nil
}

// mvcRunTriggers dispara os gatilhos do campo (em cascata, até 16 níveis).
func (v *VM) mvcRunTriggers(s *mvcSub, l *mvcLine, id string, depth int) error {
	if depth > 16 {
		return fmt.Errorf("%s: gatilhos em ciclo a partir de %s", s.ID, id)
	}
	for _, t := range s.St.Triggers {
		if t.Src != id {
			continue
		}
		dst := s.St.field(t.Dst)
		if dst == nil {
			continue
		}
		v.mvcSyncMem(s.model)
		if isBlock(t.Pre) {
			ok, err := v.callBlockSync(t.Pre, s.obj, advplrt.NewString(id), l.Vals[id])
			if err != nil {
				return err
			}
			if !advplrt.ToBool(ok) {
				continue
			}
		}
		if !isBlock(t.SetV) {
			continue
		}
		r, err := v.callBlockSync(t.SetV, s.obj, advplrt.NewString(id), l.Vals[id])
		if err != nil {
			return err
		}
		l.Vals[dst.ID] = mvcConv(dst, r)
		l.Upd[dst.ID] = true
		if dst.ID != id {
			if err := v.mvcRunTriggers(s, l, dst.ID, depth+1); err != nil {
				return err
			}
		}
	}
	v.mvcSyncMem(s.model)
	return nil
}

// mvcRunInits avalia o INIT dos campos da linha: todos na inclusão; só os
// virtuais num registro carregado (os demais vêm do banco).
func (v *VM) mvcRunInits(s *mvcSub, l *mvcLine, all bool) error {
	for _, f := range s.St.Fields {
		if !isBlock(f.M[mfInit]) || (!all && !f.Virtual) {
			continue
		}
		v.mvcSyncMem(s.model)
		r, err := v.callBlockSync(f.M[mfInit], s.obj, advplrt.NewString(f.ID))
		if err != nil {
			return fmt.Errorf("%s: inicializador de %s: %w", s.ID, f.ID, err)
		}
		l.Vals[f.ID] = mvcConv(f, r)
	}
	v.mvcSyncMem(s.model)
	return nil
}

// mvcSyncMem publica os campos das linhas correntes como variáveis de
// memória (M->CAMPO), como o Protheus faz durante a edição do modelo.
func (v *VM) mvcSyncMem(m *mvcModel) {
	for _, s := range m.Subs {
		if l := s.line(); l != nil {
			for _, f := range s.St.Fields {
				if x, ok := l.Vals[f.ID]; ok {
					if _, seen := m.memPrev[f.ID]; !seen {
						if m.memPrev == nil {
							m.memPrev = map[string]advplrt.Value{}
						}
						m.memPrev[f.ID] = v.dynEnv[f.ID] // nil: não existia
					}
					v.dynEnv[f.ID] = x
				}
			}
		}
	}
}

// mvcSetIncAlt cria INCLUI/ALTERA conforme a operação quando a rotina não
// as declarou (as do usuário prevalecem).
func (v *VM) mvcSetIncAlt(op int) {
	_, hasI := v.dynEnv["INCLUI"]
	_, hasA := v.dynEnv["ALTERA"]
	if (hasI || hasA) && !v.mvcIncAlt {
		return
	}
	v.dynEnv["INCLUI"] = advplrt.NewBool(op == mvcOpInsert)
	v.dynEnv["ALTERA"] = advplrt.NewBool(op == mvcOpUpdate)
	v.mvcIncAlt = true
}

// mvcObrigat: campo obrigatório vazio na linha recusa o VldData.
func (v *VM) mvcObrigat(s *mvcSub) bool {
	m := s.model
	for i, l := range s.Lines {
		if l.Deleted || (s.Grid && l.Inserted && len(l.Upd) == 0) {
			continue
		}
		for _, f := range s.St.Fields {
			if f.obrigat() && isEmptyValue(l.Vals[f.ID]) {
				msg := fmt.Sprintf("%s: campo obrigatório %s (%s) não preenchido", s.ID, f.ID, strings.TrimSpace(f.Titulo))
				if s.Grid {
					msg += fmt.Sprintf(" na linha %d", i+1)
				}
				m.setErr(s.ID, f.ID, msg)
				return false
			}
		}
	}
	return true
}

func (s *mvcSub) getValue(id string) advplrt.Value {
	f := s.St.field(id)
	l := s.line()
	if f == nil || l == nil {
		return advplrt.Nil
	}
	return l.Vals[f.ID]
}

// --- dispatch AdvPL ---

func (v *VM) callMvcModelMethod(m *mvcModel, method string, args []advplrt.Value) error {
	ret := func(x advplrt.Value, err error) error {
		if err != nil {
			return err
		}
		return v.push(x)
	}
	switch method {
	case "NEW":
		m.ID = strings.TrimSpace(getArgString(args, 0, ""))
		m.PE = strings.EqualFold(m.obj.ClassName, "MPFormModel")
		m.bPre, m.bPos, m.bCommit, m.bCancel = getArg(args, 1), getArg(args, 2), getArg(args, 3), getArg(args, 4)
		return v.push(m.obj)
	case "ADDFIELDS", "ADDGRID":
		_, err := v.newMvcSub(m, method == "ADDGRID", args)
		return ret(advplrt.Nil, err)
	case "SETRELATION":
		s := m.sub(getArgString(args, 0, ""))
		if s == nil {
			return fmt.Errorf("SetRelation: submodelo %s não existe", getArgString(args, 0, ""))
		}
		s.Rel = nil
		if a, ok := getArg(args, 1).(*advplrt.ArrayValue); ok {
			for _, e := range a.Elements {
				if p, ok := e.(*advplrt.ArrayValue); ok && len(p.Elements) >= 2 {
					s.Rel = append(s.Rel, [2]string{strings.TrimSpace(advplrt.ToString(p.Elements[0])), strings.TrimSpace(advplrt.ToString(p.Elements[1]))})
				}
			}
		}
		s.Order = getArgString(args, 2, "")
		return v.push(advplrt.Nil)
	case "SETPRIMARYKEY":
		m.PK = nil
		if a, ok := getArg(args, 0).(*advplrt.ArrayValue); ok {
			for _, e := range a.Elements {
				m.PK = append(m.PK, strings.ToUpper(strings.TrimSpace(advplrt.ToString(e))))
			}
		}
		return v.push(advplrt.Nil)
	case "SETDESCRIPTION":
		m.Desc = getArgString(args, 0, "")
		return v.push(advplrt.Nil)
	case "GETDESCRIPTION":
		return v.push(advplrt.NewString(m.Desc))
	case "GETID":
		return v.push(advplrt.NewString(m.ID))
	case "GETMODEL":
		id := getArgString(args, 0, "")
		if strings.TrimSpace(id) == "" {
			return v.push(m.obj)
		}
		if s := m.sub(id); s != nil {
			return v.push(s.obj)
		}
		return v.push(advplrt.Nil)
	case "SETOPERATION":
		m.Op = int(advplrt.ToFloat(getArg(args, 0)))
		return v.push(advplrt.Nil)
	case "GETOPERATION":
		return v.push(advplrt.NewNumber(float64(m.Op)))
	case "SETACTIVATE":
		m.bActivate = getArg(args, 0)
		return v.push(advplrt.Nil)
	case "SETDEACTIVATE":
		m.bDeActivate = getArg(args, 0)
		return v.push(advplrt.Nil)
	case "SETVLDACTIVATE":
		m.bVldActivate = getArg(args, 0)
		return v.push(advplrt.Nil)
	case "ACTIVATE":
		ok, err := v.mvcActivate(m)
		return ret(advplrt.NewBool(ok), err)
	case "DEACTIVATE":
		v.mvcDeActivate(m)
		return v.push(advplrt.True)
	case "ISACTIVE":
		return v.push(advplrt.NewBool(m.Active))
	case "GETVALUE", "SETVALUE", "LOADVALUE":
		s := m.sub(getArgString(args, 0, ""))
		if s == nil {
			m.setErr(getArgString(args, 0, ""), getArgString(args, 1, ""), "submodelo "+getArgString(args, 0, "")+" não existe")
			if method == "GETVALUE" {
				return v.push(advplrt.Nil)
			}
			return v.push(advplrt.False)
		}
		return v.callMvcSubMethod(s, method, args[1:])
	case "INSTALLEVENT":
		return ret(advplrt.Nil, m.installEvent(args))
	case "ADDCALC":
		return ret(advplrt.Nil, v.mvcAddCalc(m, args))
	case "VLDDATA":
		ok, err := v.mvcVld(m)
		return ret(advplrt.NewBool(ok), err)
	case "COMMITDATA":
		ok, err := v.mvcCommit(m)
		return ret(advplrt.NewBool(ok), err)
	case "CANCELDATA":
		ok, err := v.mvcPE(m, m.obj, "MODELCANCEL")
		if err == nil && ok {
			ok, err = v.runVld(m.bCancel, m.obj)
		}
		return ret(advplrt.NewBool(ok), err)
	case "GETERRORMESSAGE":
		return v.push(m.errArray())
	case "SETERRORMESSAGE":
		for i := range m.Err {
			m.Err[i] = getArg(args, i)
			if advplrt.IsNil(m.Err[i]) {
				m.Err[i] = advplrt.NewString("")
			}
		}
		return v.push(advplrt.Nil)
	case "DESTROY":
		v.mvcDeActivate(m)
		return v.push(advplrt.Nil)
	}
	return errSemMetodo(m.obj, method)
}

func (v *VM) callMvcSubMethod(s *mvcSub, method string, args []advplrt.Value) error {
	if s.Grid {
		if ok, err := v.callMvcGridMethod(s, method, args); ok || err != nil {
			return err
		}
	}
	switch method {
	case "GETVALUE":
		if err := v.mvcRecalc(s); err != nil {
			return err
		}
		return v.push(s.getValue(getArgString(args, 0, "")))
	case "SETVALUE", "LOADVALUE":
		ok, err := v.mvcSetValue(s, getArgString(args, 0, ""), getArg(args, 1), method == "LOADVALUE")
		if err != nil {
			return err
		}
		return v.push(advplrt.NewBool(ok))
	case "ISFIELDUPDATED":
		l, f := s.line(), s.St.field(getArgString(args, 0, ""))
		return v.push(advplrt.NewBool(l != nil && f != nil && l.Upd[f.ID]))
	case "CANSETVALUE":
		f, l, msg, err := v.mvcCanSet(s, getArgString(args, 0, ""))
		if err != nil {
			return err
		}
		if msg == "" {
			ok, err := v.mvcPre(s, "CANSETVALUE", f.ID, advplrt.Nil, l.Vals[f.ID])
			if err != nil {
				return err
			}
			return v.push(advplrt.NewBool(ok))
		}
		return v.push(advplrt.False)
	case "GETSTRUCT":
		return v.push(newMvcStructObject(s.St))
	case "GETID":
		return v.push(advplrt.NewString(s.ID))
	case "SETDESCRIPTION":
		s.Desc = getArgString(args, 0, "")
		return v.push(advplrt.Nil)
	case "GETDESCRIPTION":
		return v.push(advplrt.NewString(s.Desc))
	case "SETONLYVIEW":
		s.OnlyView = len(args) == 0 || advplrt.IsNil(getArg(args, 0)) || advplrt.ToBool(getArg(args, 0))
		return v.push(advplrt.Nil)
	case "SETOPTIONAL":
		s.Optional = len(args) == 0 || advplrt.ToBool(getArg(args, 0))
		return v.push(advplrt.Nil)
	case "SETONDEMAND":
		// carga sob demanda: aqui a carga é sempre imediata, resultado idêntico
		return v.push(advplrt.Nil)
	case "GETMODEL":
		return v.push(s.model.obj)
	case "GETOPERATION":
		return v.push(advplrt.NewNumber(float64(s.model.Op)))
	case "GETERRORMESSAGE":
		return v.push(s.model.errArray())
	}
	if ok, err := v.l8dMvcSub(s, method, args); ok {
		return err
	}
	return errSemMetodo(s.obj, method)
}

// mvcModelOf extrai o modelo de um objeto MPFormModel/FWFormModel (ou de um submodelo).
func mvcModelOf(x advplrt.Value) (*mvcModel, bool) {
	o, ok := x.(*advplrt.ObjectValue)
	if !ok {
		return nil, false
	}
	switch n := o.Native.(type) {
	case *mvcModel:
		return n, true
	case *mvcSub:
		return n.model, true
	}
	return nil, false
}

// resolveDef acha a Static <def> (MODELDEF/VIEWDEF/MENUDEF) do fonte: em
// projeto pela chave STATIC:<FONTE>.<EXT>:<DEF>; em fonte único (só um
// fonte em memória) a Static compila com o nome puro.
func (v *VM) resolveDef(src, def string) string {
	base := strings.ToUpper(strings.TrimSpace(src))
	if base == "" {
		return ""
	}
	for _, ext := range []string{"", ".PRW", ".TLPP", ".PRX", ".PRG"} {
		k := "STATIC:" + base + ext + ":" + def
		if _, ok := v.bc.Functions[k]; ok {
			return k
		}
	}
	if v.bc.ProjectStatics {
		return ""
	}
	if fi, ok := v.bc.Functions[def]; ok && fi.IsStatic {
		return def
	}
	for k, fi := range v.bc.Functions {
		if fi.IsStatic && strings.EqualFold(k, def) {
			return k
		}
	}
	return ""
}

// mvcAddCalc: AddCalc(cId, cOwner, cIdForm, cIdField, cIdCalc, cOperation,
// bCond, bInitValue, cTitle, bFormula, nTamanho, nDecimal). Os totais
// ficam num submodelo cId (só leitura, não grava), lido por GetValue.
func (v *VM) mvcAddCalc(m *mvcModel, args []advplrt.Value) error {
	id := strings.TrimSpace(getArgString(args, 0, ""))
	grid := m.sub(getArgString(args, 2, ""))
	if grid == nil || !grid.Grid {
		return fmt.Errorf("AddCalc: grid %s não existe", getArgString(args, 2, ""))
	}
	op := strings.ToUpper(strings.TrimSpace(getArgString(args, 5, "")))
	switch op {
	case "COUNT", "SUM", "AVG", "MAX", "MIN", "FORMULA":
	default:
		return fmt.Errorf("AddCalc: operação %q inválida (COUNT, SUM, AVG, MAX, MIN ou FORMULA)", op)
	}
	idCalc := strings.ToUpper(strings.TrimSpace(getArgString(args, 4, "")))
	s := m.sub(id)
	if s == nil {
		s = &mvcSub{ID: id, Owner: strings.TrimSpace(getArgString(args, 1, "")), St: &mvcStruct{Kind: 1}, model: m}
		s.obj = advplrt.NewObject("FWFormCalcModel", nil)
		s.obj.Native = s
		s.OnlyView = true
		m.Subs = append(m.Subs, s)
	}
	f := newMvcField(idCalc, "N", getArgString(args, 8, idCalc), int(advplrt.ToFloat(getArg(args, 10))), int(advplrt.ToFloat(getArg(args, 11))))
	f.setM(mfVirtual, advplrt.True)
	s.St.Fields = append(s.St.Fields, f)
	s.Calc = append(s.Calc, &mvcCalc{Grid: grid.ID, Field: strings.ToUpper(strings.TrimSpace(getArgString(args, 3, ""))),
		ID: idCalc, Op: op, bCond: getArg(args, 6), bInit: getArg(args, 7), bFormula: getArg(args, 9)})
	return nil
}

// mvcRecalc recalcula os totais de um submodelo de AddCalc a partir das
// linhas vivas do grid (apagadas e linhas novas nunca preenchidas ficam fora).
// ponytail: recalcula a cada leitura (O(linhas) por GetValue); incremental
// por alteração de linha se grids enormes pesarem.
func (v *VM) mvcRecalc(s *mvcSub) error {
	if len(s.Calc) == 0 || !s.model.Active {
		return nil
	}
	l := s.line()
	if l == nil {
		return nil
	}
	for _, c := range s.Calc {
		g := s.model.sub(c.Grid)
		var tot, n float64
		first := true
		if isBlock(c.bInit) {
			r, err := v.callBlockSync(c.bInit, s.model.obj)
			if err != nil {
				return err
			}
			tot = advplrt.ToFloat(r)
		}
		cur := g.Cur
		for i, gl := range g.Lines {
			if gl.Deleted || (gl.Inserted && len(gl.Upd) == 0) {
				continue
			}
			g.Cur = i
			if isBlock(c.bCond) {
				ok, err := v.callBlockSync(c.bCond, s.model.obj)
				if err != nil {
					g.Cur = cur
					return err
				}
				if !advplrt.ToBool(ok) {
					continue
				}
			}
			x := gl.Vals[c.Field]
			val := advplrt.ToFloat(x)
			n++
			switch c.Op {
			case "SUM", "AVG":
				tot += val
			case "COUNT":
				tot++
			case "MAX":
				if first || val > tot {
					tot = val
				}
			case "MIN":
				if first || val < tot {
					tot = val
				}
			case "FORMULA":
				if isBlock(c.bFormula) {
					r, err := v.callBlockSync(c.bFormula, s.model.obj, advplrt.NewNumber(tot), x, advplrt.True)
					if err != nil {
						g.Cur = cur
						return err
					}
					tot = advplrt.ToFloat(r)
				}
			}
			first = false
		}
		g.Cur = cur
		if c.Op == "AVG" && n > 0 {
			tot /= n
		}
		l.Vals[c.ID] = advplrt.NewNumber(tot)
	}
	return nil
}
