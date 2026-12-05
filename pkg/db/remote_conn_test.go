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

package db

import "testing"

func TestDialectPlaceholders(t *testing.T) {
	cases := []struct {
		driver string
		pos    int
		want   string
	}{
		{"POSTGRES", 1, "$1"},
		{"POSTGRES", 2, "$2"},
		{"ORACLE", 1, ":1"},
		{"MSSQL", 1, "@p1"},
	}
	for _, c := range cases {
		d, ok := dialectFor(c.driver)
		if !ok {
			t.Fatalf("dialectFor(%q): not found", c.driver)
		}
		if got := d.Placeholder(c.pos); got != c.want {
			t.Errorf("%s.Placeholder(%d) = %q, want %q", c.driver, c.pos, got, c.want)
		}
	}
}

func TestDialectForUnknown(t *testing.T) {
	if _, ok := dialectFor("DB2"); ok {
		t.Error("dialectFor(\"DB2\") should not be found")
	}
}

func TestOpenRemoteUnknownDriver(t *testing.T) {
	_, _, err := OpenRemote("DB2", ConnConfig{})
	if err == nil {
		t.Error("OpenRemote(\"DB2\", ...) should return an error")
	}
}
