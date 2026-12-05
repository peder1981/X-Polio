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
	"encoding/json"
	"strconv"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Onda 3a.6 — hooks síncronos OnBeforeSave/OnBeforeRemove. O frontend
// envia {"reqId":N,"data":{...registro}}; o handler AdvPL devolve
// lOk e o VM responde com op "beforeResult" {reqId, ok} no próximo
// flush. Sem handler ou erro -> ok=false (recusa), nunca trava.

// poBeforeHook executa o handler do hook e agenda a resposta.
func (v *VM) poBeforeHook(a *poAppState, c *poComp, ev string, val []byte) {
	var body struct {
		ReqID int64           `json:"reqId"`
		Data  json.RawMessage `json:"data"`
	}
	reqID := int64(0)
	if err := json.Unmarshal(val, &body); err == nil {
		reqID = body.ReqID
	}
	h, ok := c.handlers[ev].(*advplrt.CodeBlockValue)
	if !ok {
		// Sem OnBefore*: o PO-UI prossegue (não há veto).
		a.addOp(map[string]any{"op": "beforeResult", "reqId": reqID, "ok": true})
		return
	}
	var registro advplrt.Value = advplrt.Nil
	if len(body.Data) > 0 {
		registro = poFromJSONPoEvent(body.Data)
	}
	pilha := len(v.stack)
	ret, err := v.callBlockSync(h, c.obj, registro)
	if err != nil {
		v.stack = v.stack[:pilha]
		v.writeOut("PoApp: erro no hook " + ev + " do componente " + strconv.Itoa(c.id) + ": " + err.Error())
		a.addOp(map[string]any{"op": "beforeResult", "reqId": reqID, "ok": false})
		return
	}
	a.addOp(map[string]any{"op": "beforeResult", "reqId": reqID, "ok": advplrt.ToBool(ret)})
}
