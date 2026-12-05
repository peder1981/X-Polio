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

// Router performs greedy ring-based peer routing.
type Router struct {
	peer *Peer
}

// NewRouter creates a router for a given peer.
func NewRouter(peer *Peer) *Router {
	return &Router{peer: peer}
}

// FindNextHop returns the neighbor closest to the target location on the ring.
func (r *Router) FindNextHop(target float64) *Peer {
	if len(r.peer.Neighbors) == 0 {
		return nil
	}

	var closest *Peer
	var minDist float64

	for i, neighbor := range r.peer.Neighbors {
		dist := RingDistance(target, neighbor.Location)

		if i == 0 || dist < minDist {
			minDist = dist
			closest = neighbor
		}
	}

	// Only forward to neighbor if it's closer than us
	myDist := RingDistance(r.peer.Location, target)
	if minDist >= myDist && closest != nil {
		return nil // We're terminal; don't forward
	}

	return closest
}

func (r *Router) CanRoute(target float64) bool {
	myDist := RingDistance(r.peer.Location, target)

	for _, neighbor := range r.peer.Neighbors {
		neighborDist := RingDistance(neighbor.Location, target)
		if neighborDist < myDist {
			return true
		}
	}

	return false
}
