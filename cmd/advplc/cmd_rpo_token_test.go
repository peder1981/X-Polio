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

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/advpl/compiler/pkg/rpo"
)

const cliFakeAut = "[AUTHORIZATION]\r\n" +
	"ID=0000-TEST\r\n" +
	"GENERATION=02/06/2008\r\n" +
	"VALIDATION=31/08/2107\r\n" +
	"PERMISSION=1\r\n" +
	"KEY=TESTKEY0000000000000000ZZ\r\n"

func writeCLIAut(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "x.aut")
	if err := os.WriteFile(p, []byte(cliFakeAut), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCmdRpoTokenMintWritesToken(t *testing.T) {
	aut := writeCLIAut(t)
	out := filepath.Join(t.TempDir(), "token.jwt")
	t.Setenv("ADVPP_TOKEN_SECRET", "cli-test-secret")

	if err := cmdRpoToken([]string{"mint", aut, "--ttl", "1h", "--out", out}); err != nil {
		t.Fatalf("cmdRpoToken mint: %v", err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("lê token emitido: %v", err)
	}
	token := strings.TrimSpace(string(b))
	claims, err := rpo.VerifyAuthToken(token, "cli-test-secret", time.Now())
	if err != nil {
		t.Fatalf("token emitido não verifica: %v", err)
	}
	if claims.Subject != "0000-TEST" || claims.Issuer != "xpolio-advpp" {
		t.Errorf("claims erradas: %+v", claims)
	}
	if runtime.GOOS != "windows" {
		// Windows não honra bits de permissão POSIX (stat retorna -rw-rw-rw-).
		info, err := os.Stat(out)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Errorf("token gravado com permissão %v, esperado 0600", info.Mode().Perm())
		}
	}
}

func TestCmdRpoTokenVerifyAcceptsAndRejects(t *testing.T) {
	aut := writeCLIAut(t)
	ak, err := rpo.ParseAuthFile(aut)
	if err != nil {
		t.Fatal(err)
	}
	token, err := rpo.MintAuthToken(ak, "cli-test-secret", time.Now(), time.Hour, "xpolio-advpp", "xpolio-tooling")
	if err != nil {
		t.Fatal(err)
	}
	if err := cmdRpoToken([]string{"verify", token, "--secret", "cli-test-secret"}); err != nil {
		t.Errorf("verify com segredo correto: %v", err)
	}
	if err := cmdRpoToken([]string{"verify", token, "--secret", "wrong"}); err == nil {
		t.Error("verify com segredo errado deveria falhar")
	}
}

func TestCmdRpoTokenRequiresSecret(t *testing.T) {
	aut := writeCLIAut(t)
	t.Setenv("ADVPP_TOKEN_SECRET", "")
	if err := cmdRpoToken([]string{"mint", aut}); err == nil {
		t.Error("mint sem segredo deveria falhar")
	}
}

func TestCmdRpoTokenVerifyChecksIssuerAndAudience(t *testing.T) {
	aut := writeCLIAut(t)
	ak, err := rpo.ParseAuthFile(aut)
	if err != nil {
		t.Fatal(err)
	}
	token, err := rpo.MintAuthToken(ak, "cli-test-secret", time.Now(), time.Hour, "custom-issuer", "custom-audience")
	if err != nil {
		t.Fatal(err)
	}
	if err := cmdRpoToken([]string{"verify", token, "--secret", "cli-test-secret", "--issuer", "custom-issuer", "--audience", "custom-audience"}); err != nil {
		t.Errorf("verify com issuer/audience esperados: %v", err)
	}
	if err := cmdRpoToken([]string{"verify", token, "--secret", "cli-test-secret"}); err == nil {
		t.Error("verify com issuer/audience default deveria rejeitar token customizado")
	}
}
