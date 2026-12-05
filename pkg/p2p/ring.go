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
	"math"
	"sort"
)

// RingDistance calculates wrap-around distance: d(x,y) = min(|x-y|, 1-|x-y|)
func RingDistance(a, b float64) float64 {
	delta := math.Abs(a - b)
	return math.Min(delta, 1.0-delta)
}

// FindClosestPeers returns k peers closest to target location.
func FindClosestPeers(target float64, peers []*Peer, k int) []*Peer {
	if k > len(peers) {
		k = len(peers)
	}
	if k <= 0 {
		return []*Peer{}
	}

	sorted := make([]*Peer, len(peers))
	copy(sorted, peers)
	sort.Slice(sorted, func(i, j int) bool {
		di := RingDistance(target, sorted[i].Location)
		dj := RingDistance(target, sorted[j].Location)
		return di < dj
	})

	return sorted[:k]
}
