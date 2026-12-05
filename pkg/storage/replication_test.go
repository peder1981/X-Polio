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
	"testing"
)

type testPeer struct {
	id       string
	location float64
}

func (p *testPeer) GetID() string {
	return p.id
}

func (p *testPeer) GetLocation() float64 {
	return p.location
}

func TestSelectReplicaPeers(t *testing.T) {
	peers := []Peer{
		&testPeer{id: "p1", location: 0.1},
		&testPeer{id: "p2", location: 0.2},
		&testPeer{id: "p3", location: 0.3},
		&testPeer{id: "p4", location: 0.4},
	}

	r := NewReplicator()
	selected := r.SelectReplicaPeers(peers, "some-contract-key", 2)

	if len(selected) != 2 {
		t.Errorf("expected 2 replicas, got %d", len(selected))
	}

	peerMap := make(map[string]bool)
	for _, p := range peers {
		peerMap[p.GetID()] = true
	}

	for _, s := range selected {
		if !peerMap[s.GetID()] {
			t.Errorf("replica %s not in peer list", s.GetID())
		}
	}
}

func TestReplicationDeterministic(t *testing.T) {
	peers := []Peer{
		&testPeer{id: "p1", location: 0.1},
		&testPeer{id: "p2", location: 0.2},
		&testPeer{id: "p3", location: 0.3},
	}

	contractKey := "deterministic-key"

	r := NewReplicator()

	s1 := r.SelectReplicaPeers(peers, contractKey, 2)
	s2 := r.SelectReplicaPeers(peers, contractKey, 2)

	if len(s1) != len(s2) {
		t.Fatalf("different counts: %d vs %d", len(s1), len(s2))
	}

	for i := range s1 {
		if s1[i].GetID() != s2[i].GetID() {
			t.Errorf("determinism failed at index %d", i)
		}
	}
}
