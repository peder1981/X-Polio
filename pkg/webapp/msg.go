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

//go:generate go run ../../tools/webappgen -so ${WEBAPP_SO} -o msgs_gen.go

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

// MsgType é o id numérico de uma mensagem do protocolo (enum `ot` do front-end).
type MsgType uint32

// Msg é uma mensagem tipada; os 1324 tipos estão em msgs_gen.go.
type Msg interface{ MsgType() MsgType }

// Value é o `tvalue` do protocolo: valor AdvPL com o tipo ("C", "N", "L", "D"…).
type Value struct {
	Type  string `json:"type"`
	Value any    `json:"value"`
}

func (t MsgType) String() string {
	if n, ok := msgNames[t]; ok {
		return n
	}
	return "MS_" + strconv.FormatUint(uint64(t), 10)
}

// NeedResponse diz se o cliente responde a esta mensagem (ot.needResponse).
func (t MsgType) NeedResponse() bool { return needResponse[t] }

// HasResponseParams diz se a resposta do cliente traz campos (ot.hasResponseParams).
func (t MsgType) HasResponseParams() bool { return hasResponseParams[t] }

// WaitMessage diz se o cliente espera o servidor após enviar (ot.waitMessage).
func (t MsgType) WaitMessage() bool { return waitMessage[t] }

// IsModal diz se a mensagem abre um laço modal no cliente (ot.isModalMessage).
func (t MsgType) IsModal() bool { return isModalMessage[t] }

// Packet é uma mensagem endereçada a um componente: no fio vira um único
// objeto JSON {comp, type, <campos da mensagem>}. comp 1 = sistema.
type Packet struct {
	Comp uint32
	Msg  Msg
}

// MarshalJSON achata comp/type e os campos da mensagem num só objeto.
func (p Packet) MarshalJSON() ([]byte, error) {
	if p.Msg == nil {
		return nil, fmt.Errorf("webapp: Packet sem mensagem")
	}
	body, err := json.Marshal(p.Msg)
	if err != nil {
		return nil, err
	}
	head := fmt.Sprintf(`{"comp":%d,"type":%d`, p.Comp, p.Msg.MsgType())
	if bytes.Equal(body, []byte("{}")) {
		return []byte(head + "}"), nil
	}
	return append([]byte(head+","), body[1:]...), nil
}

// UnmarshalJSON lê {comp, type, ...} e decodifica os campos no tipo gerado.
// Tipo desconhecido ou campo com tipo errado é erro — nada de parse silencioso.
func (p *Packet) UnmarshalJSON(raw []byte) error {
	var head struct {
		Comp *uint32  `json:"comp"`
		Type *MsgType `json:"type"`
	}
	if err := json.Unmarshal(raw, &head); err != nil {
		return err
	}
	if head.Comp == nil || head.Type == nil {
		return fmt.Errorf("webapp: mensagem sem comp/type: %s", raw)
	}
	m := NewMsg(*head.Type)
	if m == nil {
		return fmt.Errorf("webapp: tipo de mensagem desconhecido %d", *head.Type)
	}
	if err := json.Unmarshal(raw, m); err != nil {
		return fmt.Errorf("webapp: %v: %w", *head.Type, err)
	}
	p.Comp, p.Msg = *head.Comp, m
	return nil
}
