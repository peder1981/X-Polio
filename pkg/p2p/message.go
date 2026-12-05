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

// pkg/p2p/message.go
package p2p

import (
	"encoding/json"
)

// Message represents a P2P network message (JOIN, UPDATE, STATE_SYNC).
type Message struct {
	Type string `json:"type"`
	Data []byte `json:"data"`
	ID   string `json:"id,omitempty"`

	// Key is the contract key an UPDATE/STATE_SYNC message applies to.
	// Empty for message types that don't carry contract state (e.g. JOIN).
	Key string `json:"key,omitempty"`
	// From is the sender's own "host:port" listen address, self-reported
	// (UDP delivery doesn't expose it to the receiver's read loop). Used by
	// the chat bridge (pkg/vm) to reply to JOIN with a direct STATE_SYNC and
	// to register the sender as a ring neighbor.
	From string `json:"from,omitempty"`
}

func (m *Message) Marshal() ([]byte, error) {
	return json.Marshal(m)
}

func (m *Message) Unmarshal(data []byte) error {
	return json.Unmarshal(data, m)
}
