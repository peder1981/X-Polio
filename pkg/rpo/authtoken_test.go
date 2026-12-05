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
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func testAuthKey() *AuthKey {
	return &AuthKey{
		ID:         "0000-TEST",
		Generation: "02/06/2008",
		Validation: "31/08/2107",
		Permission: 1,
		Key:        "TESTKEY0000000000000000ZZ",
	}
}

func TestMintAndVerifyAuthTokenRoundTrip(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	token, err := MintAuthToken(testAuthKey(), "test-secret", now, time.Hour, "advpp-test", "advpp-tooling")
	if err != nil {
		t.Fatalf("MintAuthToken: %v", err)
	}
	if len(strings.Split(token, ".")) != 3 {
		t.Fatalf("token não tem 3 segmentos JWT: %q", token)
	}

	claims, err := VerifyAuthToken(token, "test-secret", now.Add(30*time.Minute))
	if err != nil {
		t.Fatalf("VerifyAuthToken: %v", err)
	}
	if claims.Issuer != "advpp-test" || claims.Subject != "0000-TEST" || claims.Audience != "advpp-tooling" {
		t.Errorf("claims padrão erradas: %+v", claims)
	}
	if claims.ExpiresAt-claims.IssuedAt != int64(time.Hour/time.Second) {
		t.Errorf("ttl errado: iat=%d exp=%d", claims.IssuedAt, claims.ExpiresAt)
	}
	if claims.XPolio.Kind != "xpolio-compile-authorization" {
		t.Errorf("kind errado: %q", claims.XPolio.Kind)
	}
	if claims.XPolio.AuthID != "0000-TEST" || claims.XPolio.Permission != 1 || !claims.XPolio.OverwriteStandard {
		t.Errorf("claims xpolio erradas: %+v", claims.XPolio)
	}
	if claims.XPolio.Generation != "20080602" || claims.XPolio.Validation != "21070831" {
		t.Errorf("datas convertidas erradas: %+v", claims.XPolio)
	}
	wantFP := sha256.Sum256([]byte("TESTKEY0000000000000000ZZ"))
	if claims.XPolio.KeySHA256 != hex.EncodeToString(wantFP[:]) {
		t.Errorf("fingerprint da KEY errado: %q", claims.XPolio.KeySHA256)
	}

	// A KEY original é credencial e não pode aparecer no payload (JWT não é criptografia).
	payloadPart := strings.Split(token, ".")[1]
	payloadJSON, err := base64.RawURLEncoding.DecodeString(payloadPart)
	if err != nil {
		t.Fatalf("payload base64: %v", err)
	}
	if strings.Contains(string(payloadJSON), "TESTKEY0000000000000000ZZ") {
		t.Fatalf("payload vaza a KEY original: %s", payloadJSON)
	}
	var decoded map[string]interface{}
	if err := json.Unmarshal(payloadJSON, &decoded); err != nil {
		t.Fatalf("payload não é JSON: %v", err)
	}
}

func TestVerifyAuthTokenRejectsWrongSecretAndTampering(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	token, err := MintAuthToken(testAuthKey(), "right-secret", now, time.Hour, "advpp-test", "advpp-tooling")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyAuthToken(token, "wrong-secret", now); err == nil {
		t.Error("segredo errado deveria falhar")
	}

	parts := strings.Split(token, ".")
	parts[1] += "A" // altera payload sem recalcular assinatura
	if _, err := VerifyAuthToken(strings.Join(parts, "."), "right-secret", now); err == nil {
		t.Error("token adulterado deveria falhar")
	}
}

func TestVerifyAuthTokenRejectsExpiredAndNotYetValid(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	token, err := MintAuthToken(testAuthKey(), "test-secret", now, time.Minute, "advpp-test", "advpp-tooling")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyAuthToken(token, "test-secret", now.Add(2*time.Minute)); err == nil {
		t.Error("token expirado deveria falhar")
	}
	if _, err := VerifyAuthToken(token, "test-secret", now.Add(-time.Second)); err == nil {
		t.Error("token antes de nbf deveria falhar")
	}
}

func TestMintAuthTokenRejectsInvalidInputs(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	if _, err := MintAuthToken(testAuthKey(), "", now, time.Hour, "advpp-test", "advpp-tooling"); err == nil {
		t.Error("segredo vazio deveria falhar")
	}
	if _, err := MintAuthToken(testAuthKey(), "secret", now, 0, "advpp-test", "advpp-tooling"); err == nil {
		t.Error("ttl zero deveria falhar")
	}
	badDates := testAuthKey()
	badDates.Generation = "2008-06-02"
	if _, err := MintAuthToken(badDates, "secret", now, time.Hour, "advpp-test", "advpp-tooling"); err == nil {
		t.Error("data do .aut inválida deveria falhar")
	}
}
