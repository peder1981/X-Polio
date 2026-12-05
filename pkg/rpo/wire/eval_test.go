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

package wire

import "testing"

func TestDecodeEvalValueAspasBase64(t *testing.T) {
	// "poke" em base64 = cG9rZQ== — DAP devolve entre aspas duplas.
	data, st, err := DecodeEvalValue("\"cG9rZQ==\"")
	if err != nil || st != EvalOK {
		t.Fatalf("err=%v st=%v", err, st)
	}
	if string(data) != "poke" {
		t.Fatalf("data=%q", data)
	}
}

func TestDecodeEvalValueSemAspas(t *testing.T) {
	data, st, err := DecodeEvalValue("cG9rZQ==")
	if err != nil || st != EvalOK || string(data) != "poke" {
		t.Fatalf("err=%v st=%v data=%q", err, st, data)
	}
}

func TestDecodeEvalValueNIL(t *testing.T) {
	_, st, err := DecodeEvalValue("NIL")
	if err != nil || st != EvalNil {
		t.Fatalf("err=%v st=%v", err, st)
	}
	// NIL com aspas (caso DAP) também deve virar EvalNil após UnquoteDAP.
	_, st, err = DecodeEvalValue("\"NIL\"")
	if err != nil || st != EvalNil {
		t.Fatalf("aspas: err=%v st=%v", err, st)
	}
}

func TestDecodeEvalValueVazio(t *testing.T) {
	_, st, err := DecodeEvalValue("")
	if err != nil || st != EvalEmpty {
		t.Fatalf("err=%v st=%v", err, st)
	}
}

func TestDecodeEvalValueBase64Invalido(t *testing.T) {
	if _, _, err := DecodeEvalValue("!!!nao-base64!!!"); err == nil {
		t.Fatal("esperava erro")
	}
}

func TestUnquoteDAP(t *testing.T) {
	cases := map[string]string{
		"\"abc\"":      "abc",
		"abc":          "abc",
		"\"a\\nb\"":    "a\\nb",
		"":             "",
		"\"":           "\"", // aspas solta: não toca
	}
	for in, want := range cases {
		if got := UnquoteDAP(in); got != want {
			t.Errorf("UnquoteDAP(%q)=%q, esperado %q", in, got, want)
		}
	}
}
