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
	"testing"
)

func TestGreedyForwarding(t *testing.T) {
	peer := &Peer{
		ID:       "p0",
		Location: 0.0,
	}

	neighbors := []*Peer{
		{ID: "p1", Location: 0.1},
		{ID: "p2", Location: 0.3},
		{ID: "p3", Location: 0.9},
	}
	peer.Neighbors = neighbors

	router := NewRouter(peer)

	nextHop := router.FindNextHop(0.25)

	if nextHop == nil {
		t.Fatal("FindNextHop returned nil")
	}
	if nextHop.ID != "p2" {
		t.Errorf("expected p2, got %s", nextHop.ID)
	}
}

func TestRouterPicksClosestNeighbor(t *testing.T) {
	peer := &Peer{
		ID:       "origin",
		Location: 0.5,
	}

	peer.Neighbors = []*Peer{
		{ID: "n1", Location: 0.6},
		{ID: "n2", Location: 0.4},
		{ID: "n3", Location: 0.7},
	}

	router := NewRouter(peer)
	nextHop := router.FindNextHop(0.35)

	if nextHop.ID != "n2" {
		t.Errorf("expected n2, got %s", nextHop.ID)
	}
}
