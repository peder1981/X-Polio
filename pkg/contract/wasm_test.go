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

func TestNewContractDeterministic(t *testing.T) {
	code := []byte{0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00}
	params := []byte("test-params")

	c1 := NewContract(code, params)
	c2 := NewContract(code, params)

	if c1.Location != c2.Location {
		t.Errorf("Location not deterministic: %f vs %f", c1.Location, c2.Location)
	}
	if c1.Key != c2.Key {
		t.Errorf("Key not deterministic: %s vs %s", c1.Key, c2.Key)
	}
	if c1.CodeHash != c2.CodeHash {
		t.Errorf("CodeHash not deterministic: %s vs %s", c1.CodeHash, c2.CodeHash)
	}
}

func TestLoadAndRetrieveContract(t *testing.T) {
	code := []byte{0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00}
	c := NewContract(code, []byte{})

	runtime := NewContractRuntime()
	err := runtime.LoadContract(c)
	if err != nil {
		t.Fatalf("LoadContract failed: %v", err)
	}

	retrieved := runtime.GetContract(c.Key)
	if retrieved == nil {
		t.Fatal("Contract not found after loading")
	}
	if retrieved.Key != c.Key {
		t.Errorf("Retrieved contract key mismatch: %s vs %s", retrieved.Key, c.Key)
	}
}
