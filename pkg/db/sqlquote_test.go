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

func TestSQLString(t *testing.T) {
	for _, c := range []struct {
		in        string
		backslash bool
		want      string
	}{
		{"O'Brien", false, "'O''Brien'"},
		{`a\'b`, false, `'a\''b'`},
		{`a\'b`, true, `'a\\''b'`},
		{`fim\`, true, `'fim\\'`},
		{"", true, "''"},
	} {
		if got := SQLString(c.in, c.backslash); got != c.want {
			t.Errorf("SQLString(%q, %v) = %s, quer %s", c.in, c.backslash, got, c.want)
		}
	}
}

func TestTrimDecimalZeros(t *testing.T) {
	for in, want := range map[string]string{
		"65.00": "65", "3.10": "3.1", "11.25": "11.25", "100": "100", "100.00": "100",
		"0.50": "0.5", "-3.10": "-3.1", "": "",
	} {
		if got := trimDecimalZeros(in); got != want {
			t.Errorf("trimDecimalZeros(%q) = %q, quer %q", in, got, want)
		}
	}
}
