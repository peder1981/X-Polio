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

package contract

import (
	"bytes"
	"strconv"
)

// MergeOp defines the merge semantics for a contract (idempotent, commutative, associative).
type MergeOp interface {
	Merge(a, b []byte) []byte
	Identity() []byte
}

// MaxMonoid is a merge operation that keeps the maximum value (for numeric counters).
type MaxMonoid struct{}

func (m *MaxMonoid) Merge(a, b []byte) []byte {
	aVal, _ := strconv.Atoi(string(bytes.TrimSpace(a)))
	bVal, _ := strconv.Atoi(string(bytes.TrimSpace(b)))

	if aVal >= bVal {
		return a
	}
	return b
}

func (m *MaxMonoid) Identity() []byte {
	return []byte("0")
}

// LastWriterWinsMonoid is a merge operation that keeps the lexicographically larger value (last write wins).
type LastWriterWinsMonoid struct{}

func (m *LastWriterWinsMonoid) Merge(a, b []byte) []byte {
	if bytes.Compare(a, b) >= 0 {
		return a
	}
	return b
}

func (m *LastWriterWinsMonoid) Identity() []byte {
	return []byte{}
}

// ObservedRemoveSetMonoid removed: requires tag-based union, not in MVP scope
