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

package webapp

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// Mensagens capturadas do front-end WebApp 10.2.5 real (PoC em Chromium).
func TestDecodeTrafegoReal(t *testing.T) {
	cases := []struct {
		raw  string
		comp uint32
		want Msg
	}{
		{`{"comp":102,"type":520,"value":{"value":"XPOLIO SA","type":"C"}}`, 102,
			&MsgUPDATEGETSERVERVALUE{Value: Value{Type: "C", Value: "XPOLIO SA"}}},
		{`{"comp":100,"type":32864,"next_activecontrol":103,"current_activecontrol":102,"focusbykeydown":"2"}`, 100,
			&MsgFOCUSCHANGED{Current_activecontrol: 102, Next_activecontrol: 103, Focusbykeydown: "2"}},
		{`{"comp":103,"type":32801}`, 103, &MsgCLICK{}},
		{`{"comp":1,"type":41517,"dbgid":0,"rtype":167904600,"plugin":0,"prog":"U_XPDEMO","_2tier":false,"env":"XPOLIO","key":" ","connID":1,"sResH":657,"sResW":1280,"hasError":0,"params":[],"sClientVersion":"10.2.5.0 - 0"}`, 1,
			&MsgREMOTESTARTED2{Rtype: 167904600, Prog: "U_XPDEMO", Env: "XPOLIO", Key: " ", ConnID: 1, SResH: 657, SResW: 1280, Params: []string{}, SClientVersion: "10.2.5.0 - 0"}},
		{`{"comp":1,"type":33834,"methodID":41529,"params":[{"type":"N","value":2}]}`, 1,
			&MsgSRVMETHODCALL{MethodID: 41529, Params: []any{map[string]any{"type": "N", "value": float64(2)}}}},
	}
	for _, c := range cases {
		var p Packet
		if err := json.Unmarshal([]byte(c.raw), &p); err != nil {
			t.Fatalf("%s: %v", c.raw, err)
		}
		if p.Comp != c.comp || !reflect.DeepEqual(p.Msg, c.want) {
			t.Errorf("%s:\n got %d %#v\nwant %d %#v", c.raw, p.Comp, p.Msg, c.comp, c.want)
		}
	}
}

func TestDecodeRejeita(t *testing.T) {
	for _, raw := range []string{
		`{"comp":1,"type":999999}`,                 // tipo desconhecido
		`{"type":242,"cText":"x"}`,                 // sem comp
		`{"comp":5,"type":242,"cText":7}`,          // campo com tipo errado
		`{"comp":5,"type":198,"lRealCoord":"sim"}`, // bool como texto
	} {
		var p Packet
		if err := json.Unmarshal([]byte(raw), &p); err == nil {
			t.Errorf("%s: aceitou %#v", raw, p.Msg)
		}
	}
}

// Mensagens servidor→cliente na forma que o front-end real aceitou.
func TestEncode(t *testing.T) {
	cases := []struct {
		p    Packet
		want string
	}{
		{Packet{1, &MsgCREATEDIALOG{ID: 100}}, `{"comp":1,"type":519,"ID":100,"ownerID":0}`},
		{Packet{100, &MsgSETSTYLE{NStyle: 13107328}}, `{"comp":100,"type":241,"nStyle":13107328}`},
		{Packet{100, &MsgSETBOUNDS{LRealCoord: true, NLeft: 100, NTop: 80, NWidth: 500, NHeight: 260}},
			`{"comp":100,"type":198,"lRealCoord":true,"nLeft":100,"nTop":80,"nWidth":500,"nHeight":260}`},
		{Packet{102, &MsgUPDATECLIENTVALUE{Value: Value{"C", "ACME LTDA"}}},
			`{"comp":102,"type":309,"value":{"type":"C","value":"ACME LTDA"}}`},
		{Packet{103, &MsgHASSRVCLICK{Lclick: true}}, `{"comp":103,"type":133,"lclick":true}`},
		{Packet{100, &MsgFORMACTIVATE{}}, `{"comp":100,"type":32866}`},
	}
	for _, c := range cases {
		b, err := json.Marshal(c.p)
		if err != nil || string(b) != c.want {
			t.Errorf("got %s (%v)\nwant %s", b, err, c.want)
		}
	}
}

// O código gerado cobre o enum inteiro: todo nome tem tipo, id e NewMsg.
func TestCoberturaGerada(t *testing.T) {
	// 1324 mensagens; o id 1 é compartilhado por MS_ACTION e MS_LISTBOXEX_SETHEIGHT.
	if len(msgNames) != 1323 {
		t.Fatalf("msgNames = %d, esperado 1323 ids distintos", len(msgNames))
	}
	for id, name := range msgNames {
		m := NewMsg(id)
		if m == nil || m.MsgType() != id || id.String() != name {
			t.Fatalf("%s (%d): NewMsg/MsgType/String incoerentes", name, id)
		}
		if !strings.HasSuffix(reflect.TypeOf(m).Elem().Name(), strings.TrimPrefix(name, "MS_")) {
			t.Fatalf("%s: tipo %T", name, m)
		}
	}
	if (MsgLISTBOXEX_SETHEIGHT{}).MsgType() != MS_ACTION {
		t.Fatal("id repetido deveria coincidir")
	}
	if !MS_FORMACTIVATE.IsModal() || MS_SETTEXT.IsModal() {
		t.Fatal("isModalMessage incoerente")
	}
}
