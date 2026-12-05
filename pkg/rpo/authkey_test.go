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

package rpo

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Chave FICTÍCIA — nunca usar um .aut real em teste (KEY é credencial).
const fakeAut = "[AUTHORIZATION]\r\n" +
	"ID=0000-TEST\r\n" +
	"GENERATION=02/06/2008\r\n" +
	"VALIDATION=31/08/2107\r\n" +
	"PERMISSION=1\r\n" +
	"KEY=TESTKEY0000000000000000ZZ\r\n"

func writeAut(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "x.aut")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestParseAuthFile(t *testing.T) {
	ak, err := ParseAuthFile(writeAut(t, fakeAut))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if ak.ID != "0000-TEST" || ak.Permission != 1 || ak.Key != "TESTKEY0000000000000000ZZ" {
		t.Fatalf("campos errados: %+v", ak)
	}
	if !ak.CanOverwriteStandard() {
		t.Error("PERMISSION=1 deveria permitir sobrescrever")
	}
	// KEY mascarada não vaza o miolo da credencial.
	if m := ak.MaskedKey(); m != "TEST…ZZ" {
		t.Errorf("MaskedKey=%q", m)
	}
}

func TestValidateExpiry(t *testing.T) {
	ak, err := ParseAuthFile(writeAut(t, fakeAut))
	if err != nil {
		t.Fatal(err)
	}
	// Dentro da validade.
	if err := ak.Validate(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Errorf("deveria valer em 2020: %v", err)
	}
	// Antes da geração.
	if err := ak.Validate(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)); err == nil {
		t.Error("2000 é antes de GENERATION, deveria falhar")
	}
	// Depois da expiração.
	if err := ak.Validate(time.Date(2200, 1, 1, 0, 0, 0, 0, time.UTC)); err == nil {
		t.Error("2200 é depois de VALIDATION, deveria falhar")
	}
}

func TestValidateBadDate(t *testing.T) {
	ak, err := ParseAuthFile(writeAut(t, "[AUTHORIZATION]\nID=X\nGENERATION=2008-06-02\nVALIDATION=31/08/2107\nPERMISSION=0\nKEY=K123456\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := ak.Validate(time.Now()); err == nil {
		t.Error("GENERATION em formato errado deveria falhar na validação")
	}
}

func TestParseMissingField(t *testing.T) {
	// Sem KEY.
	if _, err := ParseAuthFile(writeAut(t, "[AUTHORIZATION]\nID=X\nGENERATION=02/06/2008\nVALIDATION=31/08/2107\nPERMISSION=1\n")); err == nil {
		t.Error("faltando KEY deveria erro")
	}
	// PERMISSION não-inteiro.
	if _, err := ParseAuthFile(writeAut(t, "[AUTHORIZATION]\nID=X\nGENERATION=02/06/2008\nVALIDATION=31/08/2107\nPERMISSION=sim\nKEY=K123456\n")); err == nil {
		t.Error("PERMISSION não-inteiro deveria erro")
	}
}

func TestVSCodeSettings(t *testing.T) {
	ak, err := ParseAuthFile(writeAut(t, fakeAut))
	if err != nil {
		t.Fatal(err)
	}
	s := ak.VSCodeSettings()
	if s["advpl.authorization_generation"] != "20080602" || s["advpl.authorization_validation"] != "21070831" {
		t.Errorf("conversão yyyyMMdd errada: %v", s)
	}
	if s["advpl.authorization_code"] != "TESTKEY0000000000000000ZZ" || s["advpl.authorization_permission"] != "1" {
		t.Errorf("settings erradas: %v", s)
	}
}
