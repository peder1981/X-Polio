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

	"github.com/advpl/compiler/pkg/compiler"
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// mvcEventState marca um objeto FWModelEvent (ou de classe que herda dele).
type mvcEventState struct{}

// mvcEvent é um evento instalado no modelo (InstallEvent).
type mvcEvent struct {
	ID, Owner string
	obj       *advplrt.ObjectValue
}

func init() {
	registerNativeBase("FWMODELEVENT", func() *advplrt.ObjectValue {
		obj := advplrt.NewObject("FWModelEvent", nil)
		obj.Native = &mvcEventState{}
		return obj
	})
}

// isMvcEvent: objeto FWModelEvent nativo ou de subclasse de usuário (a
// fábrica da base vai inteira para obj.Native da subclasse).
func isMvcEvent(obj *advplrt.ObjectValue) bool {
	switch n := obj.Native.(type) {
	case *mvcEventState:
		return true
	case *advplrt.ObjectValue:
		_, ok := n.Native.(*mvcEventState)
		return ok
	}
	return false
}

// métodos de FWModelEvent: os de validação devolvem .T., os demais Nil.
var mvcEventVld = map[string]bool{"VLDACTIVATE": true, "MODELPREVLD": true, "MODELPOSVLD": true,
	"GRIDLINEPREVLD": true, "GRIDLINEPOSVLD": true, "GRIDPREVLD": true, "GRIDPOSVLD": true,
	"FIELDPREVLD": true, "FIELDPOSVLD": true}
var mvcEventVoid = map[string]bool{"ACTIVATE": true, "DEACTIVATE": true, "BEFORETTS": true, "INTTS": true,
	"AFTERTTS": true, "DESTROY": true}

func (v *VM) callMvcEventMethod(obj *advplrt.ObjectValue, method string) error {
	switch {
	case method == "NEW":
		return v.push(obj)
	case mvcEventVld[method]:
		return v.push(advplrt.True)
	case mvcEventVoid[method]:
		return v.push(advplrt.Nil)
	}
	return fmt.Errorf("unknown method %s on object FWModelEvent", method)
}

// callMethodSync chama o método AdvPL do objeto (procurado na hierarquia
// de classes do bytecode) e devolve o retorno; ok=false se nenhuma classe
// do objeto define o método.
func (v *VM) callMethodSync(obj *advplrt.ObjectValue, method string, args ...advplrt.Value) (advplrt.Value, bool, error) {
	fname := v.findMethod(obj.ClassName, method)
	if fname == "" {
		return advplrt.Nil, false, nil
	}
	info, ok := v.bc.Functions[fname]
	if !ok {
		return advplrt.Nil, false, nil
	}
	locals := newLocals(info.NumLocals)
	locals[0] = obj
	for i := 0; i < len(args) && i+1 < info.NumParams; i++ {
		locals[i+1] = args[i]
	}
	r, err := v.runFrameSync(&CallFrame{FuncName: fname, Code: v.bc.Code, IP: info.Offset, Locals: locals,
		StackBase: len(v.stack), Self: obj, IsMethod: true, ArgCount: len(args)})
	return r, true, err
}

// runFrameSync executa o frame até ele retornar (chamada síncrona do Go).
func (v *VM) runFrameSync(frame *CallFrame) (advplrt.Value, error) {
	baseDepth := len(v.frames)
	savedCurrent := v.current
	v.frames = append(v.frames, frame)
	v.current = frame
	for len(v.frames) > baseDepth {
		if v.current == nil || v.current.IP >= len(v.current.Code) {
			break
		}
		instr := v.current.Code[v.current.IP]
		v.current.IP++
		if err := v.execute(instr); err != nil {
			if v.catchAbove(err, baseDepth) {
				continue
			}
			v.unwindFramesTo(baseDepth)
			v.current = savedCurrent
			return advplrt.Nil, err
		}
		if instr.Op == compiler.OP_HALT {
			break
		}
	}
	if len(v.frames) > baseDepth {
		v.unwindFramesTo(baseDepth)
	}
	v.current = savedCurrent
	if len(v.stack) > frame.StackBase {
		return v.pop(), nil
	}
	return advplrt.Nil, nil
}

// mvcInstallEvent: InstallEvent(oEvento) ou InstallEvent(cId, cOwner, oEvento).
func (m *mvcModel) installEvent(args []advplrt.Value) error {
	ev := &mvcEvent{}
	if o, ok := getArg(args, 0).(*advplrt.ObjectValue); ok {
		ev.obj = o
	} else {
		ev.ID, ev.Owner = strings.TrimSpace(getArgString(args, 0, "")), strings.TrimSpace(getArgString(args, 1, ""))
		ev.obj, _ = getArg(args, 2).(*advplrt.ObjectValue)
	}
	if ev.obj == nil {
		return fmt.Errorf("InstallEvent: objeto de evento inválido")
	}
	if !isMvcEvent(ev.obj) {
		return fmt.Errorf("InstallEvent: %s não herda de FWModelEvent", ev.obj.ClassName)
	}
	m.Events = append(m.Events, ev)
	return nil
}

// mvcFire chama o método em todos os eventos instalados, na ordem de
// instalação; nos de validação, o primeiro .F. para e devolve .F.
func (v *VM) mvcFire(m *mvcModel, method string, args ...advplrt.Value) (bool, error) {
	for _, ev := range m.Events {
		r, defined, err := v.callMethodSync(ev.obj, method, args...)
		if err != nil {
			return false, err
		}
		if defined && mvcEventVld[strings.ToUpper(method)] && !advplrt.ToBool(r) {
			return false, nil
		}
	}
	return true, nil
}

// mvcPre: pré-validação de uma alteração (cAction SETVALUE, CANSETVALUE,
// DELETE, UNDELETE): bPre do modelo e ModelPreVld; no grid bLinePre, bPre do
// grid e GridLinePreVld (oGrid, nLinha, cAcao, cCampo, xValor, xAtual); no
// formulário bPre do submodelo e FieldPreVld (oSub, cAcao, cCampo, xValor).
func (v *VM) mvcPre(s *mvcSub, action, field string, x, cur advplrt.Value) (bool, error) {
	m := s.model
	if x == nil {
		x = advplrt.Nil
	}
	if cur == nil {
		cur = advplrt.Nil
	}
	fail := func(err error) (bool, error) {
		if err == nil && (m.Err[5] == nil || advplrt.ToString(m.Err[5]) == "") {
			m.setErr(s.ID, field, fmt.Sprintf("%s: %s recusado pela pré-validação", s.ID, strings.ToLower(action)))
		}
		return false, err
	}
	if ok, err := v.runVld(m.bPre, m.obj); err != nil || !ok {
		return fail(err)
	}
	if ok, err := v.mvcFire(m, "ModelPreVld", m.obj, advplrt.NewString(m.ID)); err != nil || !ok {
		return fail(err)
	}
	if ok, err := v.mvcPE(m, m.obj, "MODELPRE"); err != nil || !ok {
		return fail(err)
	}
	a, fld := advplrt.NewString(action), advplrt.NewString(field)
	if s.Grid {
		n := advplrt.NewNumber(float64(s.Cur + 1))
		for _, b := range []advplrt.Value{s.bLinePre, s.bPre} {
			if ok, err := v.runVld(b, s.obj, n, a, fld, x, cur); err != nil || !ok {
				return fail(err)
			}
		}
		if ok, err := v.mvcFire(m, "GridLinePreVld", s.obj, advplrt.NewString(s.ID), n, a, fld, x, cur); err != nil || !ok {
			return fail(err)
		}
		if ok, err := v.mvcPE(m, s.obj, "FORMLINEPRE", n, a, fld); err != nil || !ok {
			return fail(err)
		}
		return true, nil
	}
	if ok, err := v.runVld(s.bPre, s.obj, a, fld, x); err != nil || !ok {
		return fail(err)
	}
	if ok, err := v.mvcFire(m, "FieldPreVld", s.obj, advplrt.NewString(s.ID), a, fld, x); err != nil || !ok {
		return fail(err)
	}
	if ok, err := v.mvcPE(m, s.obj, "FORMPRE", a, fld, x); err != nil || !ok {
		return fail(err)
	}
	return true, nil
}

// execBlock chama U_<nome> com PARAMIXB (Private) valendo xParam durante a
// chamada; ok=false se a User Function não existe.
func (v *VM) execBlock(name string, param advplrt.Value) (advplrt.Value, bool, error) {
	fn := "U_" + strings.ToUpper(strings.TrimSpace(name))
	if _, ok := v.bc.ResolveFunc(fn); !ok {
		return advplrt.Nil, false, nil
	}
	prev, had := v.dynEnv["PARAMIXB"]
	v.dynEnv["PARAMIXB"] = param
	r, err := v.callFuncSync(fn)
	if had {
		v.dynEnv["PARAMIXB"] = prev
	} else {
		delete(v.dynEnv, "PARAMIXB")
	}
	return r, true, err
}

// mvcPE chama o ponto de entrada MVC (User Function com o ID do
// MPFormModel) com PARAMIXB {oObj, cIdPonto, cIdModel, extras...}. Só .F.
// recusa; Nil ou outro valor aceita.
func (v *VM) mvcPE(m *mvcModel, obj *advplrt.ObjectValue, point string, extra ...advplrt.Value) (bool, error) {
	if !m.PE || m.ID == "" {
		return true, nil
	}
	id := m.ID
	if s, ok := obj.Native.(*mvcSub); ok {
		id = s.ID
	}
	p := append([]advplrt.Value{obj, advplrt.NewString(point), advplrt.NewString(id)}, extra...)
	r, _, err := v.execBlock(m.ID, advplrt.NewArray(p))
	if err != nil {
		return false, err
	}
	if b, ok := r.(*advplrt.BoolValue); ok && !b.Val {
		return false, nil
	}
	return true, nil
}

func (v *VM) registerMvcEventNatives(n map[string]nativeFn) {
	n["EXISTBLOCK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		_, ok := v.bc.ResolveFunc("U_" + strings.TrimSpace(getArgString(args, 0, "")))
		return advplrt.NewBool(ok), nil
	}
	// ExecBlock(cNome, lReserv1, lReserv2, xParam)
	n["EXECBLOCK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, ok, err := v.execBlock(getArgString(args, 0, ""), getArg(args, 3))
		if err == nil && !ok {
			err = advplrt.NewError("ExecBlock: função U_" + strings.TrimSpace(getArgString(args, 0, "")) + " não encontrada")
		}
		return r, err
	}
}
