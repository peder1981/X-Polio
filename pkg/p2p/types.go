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

package p2p

import (
	"crypto/sha256"
	"net"
)

// Peer represents a node on the P2P ring.
type Peer struct {
	ID        string
	Location  float64
	Addr      *net.UDPAddr
	Neighbors []*Peer
	LastSeen  int64
}

// NewPeer creates a peer with deterministic location from its address.
func NewPeer(id string, addr *net.UDPAddr) *Peer {
	location := addressToLocation(addr.String())
	return &Peer{
		ID:        id,
		Location:  location,
		Addr:      addr,
		Neighbors: make([]*Peer, 0),
	}
}

func addressToLocation(addr string) float64 {
	h := sha256.Sum256([]byte(addr))
	sum := uint64(0)
	for i := 0; i < 8; i++ {
		sum = sum*256 + uint64(h[i])
	}
	return float64(sum) / float64(^uint64(0))
}
