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
	"testing"
)

func TestMaxMonoidMerge(t *testing.T) {
	m := &MaxMonoid{}

	s1 := []byte("5")
	s2 := []byte("3")
	s3 := []byte("7")

	result := m.Merge(s1, s2)
	if string(result) != "5" {
		t.Errorf("expected 5, got %s", string(result))
	}

	result = m.Merge(result, s3)
	if string(result) != "7" {
		t.Errorf("expected 7, got %s", string(result))
	}

	result = m.Merge(s1, s1)
	if string(result) != "5" {
		t.Errorf("idempotence failed: %s", string(result))
	}
}

func TestMergeCommutativity(t *testing.T) {
	m := &MaxMonoid{}

	s1 := []byte("10")
	s2 := []byte("20")

	ab := m.Merge(s1, s2)
	ba := m.Merge(s2, s1)

	if string(ab) != string(ba) {
		t.Errorf("commutativity failed: %s vs %s", string(ab), string(ba))
	}
}
