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

package storage

import (
	"crypto/sha256"
	"encoding/binary"
	"math/rand"
)

// Peer represents a core AdvPP type.
type Peer interface {
	GetID() string
	GetLocation() float64
}

// Replicator represents a core AdvPP type.
type Replicator struct{}

// NewReplicator performs a core operation.
func NewReplicator() *Replicator {
	return &Replicator{}
}

// SelectReplicaPeers deterministically picks k replica peers for a contract key.
// The shuffle is seeded from the key itself, so every peer independently derives
// the same replica set without shared mutable state.
func (r *Replicator) SelectReplicaPeers(peers []Peer, contractKey string, k int) []Peer {
	if k > len(peers) {
		k = len(peers)
	}

	h := sha256.Sum256([]byte(contractKey))
	seed := int64(binary.BigEndian.Uint64(h[:8]))

	rng := rand.New(rand.NewSource(seed))

	shuffled := make([]Peer, len(peers))
	copy(shuffled, peers)

	for i := len(shuffled) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	}

	return shuffled[:k]
}
