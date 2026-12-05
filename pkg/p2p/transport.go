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

// pkg/p2p/transport.go
package p2p

import (
	"fmt"
	"net"
)

// Transport handles UDP network communication for P2P messages.
type Transport struct {
	conn     *net.UDPConn
	Received chan *Message
}

// NewTransport performs a core operation.
func NewTransport(addr *net.UDPAddr) (*Transport, error) {
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return nil, fmt.Errorf("listen failed: %w", err)
	}

	return &Transport{
		conn:     conn,
		Received: make(chan *Message, 100),
	}, nil
}

func (t *Transport) LocalAddr() *net.UDPAddr {
	return t.conn.LocalAddr().(*net.UDPAddr)
}

func (t *Transport) Listen() {
	buf := make([]byte, 4096)
	for {
		n, _, err := t.conn.ReadFromUDP(buf)
		if err != nil {
			break
		}

		var msg Message
		if err := msg.Unmarshal(buf[:n]); err != nil {
			continue
		}

		select {
		case t.Received <- &msg:
		default:
		}
	}
}

func (t *Transport) Send(remote *net.UDPAddr, msg *Message) error {
	data, err := msg.Marshal()
	if err != nil {
		return fmt.Errorf("marshal failed: %w", err)
	}

	_, err = t.conn.WriteToUDP(data, remote)
	return err
}

func (t *Transport) Close() error {
	return t.conn.Close()
}
