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

import (
	"encoding/hex"
	"testing"
	"time"
)

func TestDbapiInlineArgs(t *testing.T) {
	cases := []struct {
		q    string
		args []any
		want string
	}{
		{"SELECT 1 FROM T WHERE A = ? AND B = ?", []any{"x'; DROP TABLE T --", 1.5},
			"SELECT 1 FROM T WHERE A = 'x''; DROP TABLE T --' AND B = 1.5"},
		{"SELECT '?' FROM T WHERE \"C?\" = ?", []any{nil}, "SELECT '?' FROM T WHERE \"C?\" = NULL"},
		{"SELECT 'it''s ?' WHERE X = ?", []any{true}, "SELECT 'it''s ?' WHERE X = 'T'"},
		{"WHERE D = ? AND N = ?", []any{time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC), 7},
			"WHERE D = '20261220' AND N = 7"},
		{"WHERE P = ?", []any{`a\'b`}, `WHERE P = 'a\''b'`},
	}
	for _, c := range cases {
		got, err := dbapiInlineArgs(c.q, c.args)
		if err != nil || got != c.want {
			t.Errorf("dbapiInlineArgs(%q) = %q, %v; want %q", c.q, got, err, c.want)
		}
	}
	for _, bad := range []struct {
		q    string
		args []any
	}{
		{"WHERE A = ?", []any{1, 2}},        // args sobrando
		{"WHERE A = ? AND B = ?", []any{1}}, // '?' sobrando
		{"WHERE A = ?", []any{"a\x00b"}},    // NUL
		{"WHERE A = ?", []any{[]byte("x")}},
	} {
		if got, err := dbapiInlineArgs(bad.q, bad.args); err == nil {
			t.Errorf("dbapiInlineArgs(%q, %v) = %q; esperado erro", bad.q, bad.args, got)
		}
	}
}

func TestDbapiBindParams(t *testing.T) {
	desc, data, ok := dbapiBindParams([]any{"SA1", 2.0, nil, true, time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)})
	if !ok {
		t.Fatal("ok=false")
	}
	if want := "A/003/0/F/008/0/X/002/0/L/001/0/A/008/0/*"; desc != want {
		t.Fatalf("desc = %q, want %q", desc, want)
	}
	// SA1 | 2.0 double LE | NULL 2 bytes | true | 20260102
	if want := "534131" + "0000000000000040" + "0000" + "01" + hex.EncodeToString([]byte("20260102")); hex.EncodeToString(data) != want {
		t.Fatalf("data = %x, want %s", data, want)
	}
	if _, _, ok := dbapiBindParams([]any{string(make([]byte, 1000))}); ok {
		t.Fatal("texto > 999 deveria cair para literal")
	}
	if _, _, ok := dbapiBindParams([]any{[]byte("x")}); ok {
		t.Fatal("tipo sem mapeamento deveria cair para literal")
	}
}
