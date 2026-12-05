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

package trust

import (
	"errors"
	"testing"
	"time"

	"github.com/advpl/compiler/pkg/pqc"
)

var (
	chainTestBase = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	chainTestTTL  = 24 * time.Hour
)

func testKeyPair(t *testing.T) *pqc.KeyPair {
	t.Helper()
	kp, err := pqc.GenerateSignatureKeyPair("Ed25519")
	if err != nil {
		t.Fatal(err)
	}
	return kp
}

func testFingerprintOf(kp *pqc.KeyPair) string {
	return pqc.PublicKeyFingerprint(kp.Algorithm, kp.Public)
}

func testIssue(t *testing.T, issuer *pqc.KeyPair, subject string, subjectPK []byte, notBefore time.Time, ttl time.Duration) *pqc.Certificate {
	t.Helper()
	cert, err := pqc.IssueCertificate(issuer, subject, subjectPK, notBefore, ttl)
	if err != nil {
		t.Fatal(err)
	}
	return cert
}

// buildHappyChain devolve folha→intermediário→raiz válidos e as chaves
// para pinar a raiz e montar CRLs.
func buildHappyChain(t *testing.T) (chain []*pqc.Certificate, rootKP, interKP, leafKP *pqc.KeyPair) {
	t.Helper()
	rootKP = testKeyPair(t)
	interKP = testKeyPair(t)
	leafKP = testKeyPair(t)
	nb := chainTestBase.Add(-time.Hour)
	root := testIssue(t, rootKP, "CN=raiz-lab", rootKP.Public, nb, chainTestTTL)
	inter := testIssue(t, rootKP, "CN=intermediario", interKP.Public, nb, chainTestTTL)
	leaf := testIssue(t, interKP, "CN=folha", leafKP.Public, nb, chainTestTTL)
	return []*pqc.Certificate{leaf, inter, root}, rootKP, interKP, leafKP
}

func storePinning(kp *pqc.KeyPair) *Store {
	return &Store{
		Version: storeVersion,
		Roots:   []Root{{Fingerprint: testFingerprintOf(kp), Label: "raiz teste"}},
		Policy:  DefaultStore().Policy,
	}
}

func requireErrIs(t *testing.T, err, sentinel error) {
	t.Helper()
	if err == nil {
		t.Fatalf("esperado erro %v, veio nil", sentinel)
	}
	if !errors.Is(err, sentinel) {
		t.Fatalf("erro %v não casa com sentinela %v", err, sentinel)
	}
}

func TestChainVerifyHappyPath(t *testing.T) {
	chain, rootKP, _, _ := buildHappyChain(t)
	if err := ChainVerify(chain, storePinning(rootKP), nil, chainTestBase); err != nil {
		t.Fatalf("cadeia válida deveria verificar: %v", err)
	}
}

func TestChainVerifySingleLinkRoot(t *testing.T) {
	// Cadeia de 1 elo: folha==raiz, autoassinada e pinada.
	rootKP := testKeyPair(t)
	root := testIssue(t, rootKP, "CN=raiz-solo", rootKP.Public, chainTestBase.Add(-time.Hour), chainTestTTL)
	if err := ChainVerify([]*pqc.Certificate{root}, storePinning(rootKP), nil, chainTestBase); err != nil {
		t.Fatalf("raiz única pinada deveria verificar: %v", err)
	}
}

func TestChainVerifyRejectsBadLength(t *testing.T) {
	chain, rootKP, _, _ := buildHappyChain(t)
	store := storePinning(rootKP)
	cases := []struct {
		name  string
		chain []*pqc.Certificate
	}{
		{"vazia", nil},
		{"4 elos", append(append([]*pqc.Certificate(nil), chain...), chain[2])},
		{"elo nil", []*pqc.Certificate{chain[0], nil, chain[2]}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireErrIs(t, ChainVerify(tc.chain, store, nil, chainTestBase), ErrBadChain)
		})
	}
}

func TestChainVerifyRejectsTamperedLink(t *testing.T) {
	// Subject adulterado depois da emissão: a assinatura do elo quebra.
	chain, rootKP, _, _ := buildHappyChain(t)
	chain[0].Subject = "CN=adulterado"
	requireErrIs(t, ChainVerify(chain, storePinning(rootKP), nil, chainTestBase), ErrBadChain)
}

func TestChainVerifyRejectsTamperedMiddleLink(t *testing.T) {
	// Subject do intermediário adulterado após a emissão: a folha ainda
	// verifica (chave do emissor intacta), mas a assinatura do elo do meio
	// quebra contra a raiz.
	chain, rootKP, _, _ := buildHappyChain(t)
	chain[1].Subject = "CN=adulterado"
	requireErrIs(t, ChainVerify(chain, storePinning(rootKP), nil, chainTestBase), ErrBadChain)
}

func TestChainVerifyRejectsUnpinnedRoot(t *testing.T) {
	chain, _, _, _ := buildHappyChain(t)
	stranger := testKeyPair(t)
	// Store pinando outra raiz: a cadeia é íntegra mas não confiável.
	requireErrIs(t, ChainVerify(chain, storePinning(stranger), nil, chainTestBase), ErrUntrusted)
}

func TestChainVerifyRejectsExpiredMiddleLink(t *testing.T) {
	rootKP := testKeyPair(t)
	interKP := testKeyPair(t)
	leafKP := testKeyPair(t)
	nb := chainTestBase.Add(-time.Hour)
	root := testIssue(t, rootKP, "CN=raiz", rootKP.Public, nb, chainTestTTL)
	// Intermediário com 1h de vida: em chainTestBase já venceu.
	inter := testIssue(t, rootKP, "CN=inter-curto", interKP.Public, nb, time.Hour)
	leaf := testIssue(t, interKP, "CN=folha", leafKP.Public, nb, chainTestTTL)
	err := ChainVerify([]*pqc.Certificate{leaf, inter, root}, storePinning(rootKP), nil, chainTestBase)
	requireErrIs(t, err, ErrExpired)
}

func TestChainVerifyRejectsNotYetValidLeaf(t *testing.T) {
	// at anterior ao not_before da folha também é ErrExpired — fora da
	// janela vale nos dois sentidos.
	chain, rootKP, _, _ := buildHappyChain(t)
	err := ChainVerify(chain, storePinning(rootKP), nil, chainTestBase.Add(-2*time.Hour))
	requireErrIs(t, err, ErrExpired)
}

func TestChainVerifyRejectsRevokedLeaf(t *testing.T) {
	chain, rootKP, interKP, leafKP := buildHappyChain(t)
	crls := []*CRL{testIssueCRL(t, interKP, []CRLEntry{
		{Fingerprint: testFingerprintOf(leafKP), Reason: "comprometida"},
	})}
	requireErrIs(t, ChainVerify(chain, storePinning(rootKP), crls, chainTestBase), ErrRevoked)
}

func TestChainVerifyRejectsRevokedRoot(t *testing.T) {
	// Revogar a raiz equivale a distrust: aplica-se a todos os elos.
	chain, rootKP, _, _ := buildHappyChain(t)
	crls := []*CRL{testIssueCRL(t, rootKP, []CRLEntry{
		{Fingerprint: testFingerprintOf(rootKP), Reason: "distrust"},
	})}
	requireErrIs(t, ChainVerify(chain, storePinning(rootKP), crls, chainTestBase), ErrRevoked)
}

func TestChainVerifyIgnoresCRLFromForeignIssuer(t *testing.T) {
	// Escopo global de revogação vale apenas para CRLs VERIFICADAS: uma
	// CRL assinada por emissor fora da cadeia não é verificável (não
	// temos a chave) e é ignorada — honrar suas entradas abriria DoS por
	// revogação forjada. Aqui o estranho "revoga" a folha e a cadeia
	// continua válida.
	chain, rootKP, _, leafKP := buildHappyChain(t)
	stranger := testKeyPair(t)
	crls := []*CRL{testIssueCRL(t, stranger, []CRLEntry{
		{Fingerprint: testFingerprintOf(leafKP), Reason: "revogação forjada"},
	})}
	if err := ChainVerify(chain, storePinning(rootKP), crls, chainTestBase); err != nil {
		t.Fatalf("CRL de emissor estranho deveria ser ignorada: %v", err)
	}
}

func TestChainVerifyRejectsUnsignedCRL(t *testing.T) {
	// CRL aplicável (Issuer = emissor da folha) mas sem assinatura: falha
	// fechada como ErrInvalidCRL em qualquer política — best-effort
	// tolera ausência de CRL, nunca CRL adulterada/não verificável.
	chain, rootKP, interKP, _ := buildHappyChain(t)
	unsigned := []*CRL{{Issuer: testFingerprintOf(interKP)}}

	for _, policy := range []string{RevocationBestEffort, RevocationRequired} {
		store := storePinning(rootKP)
		store.Policy.Revocation = policy
		requireErrIs(t, ChainVerify(chain, store, unsigned, chainTestBase), ErrInvalidCRL)
	}
}

func TestChainVerifyRejectsTamperedCRL(t *testing.T) {
	// CRL assinada válida adulterada depois da emissão (entrada injetada):
	// a assinatura quebra e ChainVerify recusa mesmo em best-effort.
	chain, rootKP, interKP, _ := buildHappyChain(t)
	crl := testIssueCRL(t, interKP, nil)
	crl.Revoked = []CRLEntry{{Fingerprint: testFingerprint, Reason: "injetada"}}

	for _, policy := range []string{RevocationBestEffort, RevocationRequired} {
		store := storePinning(rootKP)
		store.Policy.Revocation = policy
		requireErrIs(t, ChainVerify(chain, store, []*CRL{crl}, chainTestBase), ErrInvalidCRL)
	}
}

func TestChainVerifyRequiredMissingCRL(t *testing.T) {
	chain, rootKP, interKP, _ := buildHappyChain(t)
	store := storePinning(rootKP)
	store.Policy.Revocation = RevocationRequired

	// Sem nenhuma CRL: required falha fechado.
	requireErrIs(t, ChainVerify(chain, store, nil, chainTestBase), ErrCRLMissing)

	// CRL de emissor fora da cadeia não conta para cobertura.
	foreign := []*CRL{testIssueCRL(t, testKeyPair(t), nil)}
	requireErrIs(t, ChainVerify(chain, store, foreign, chainTestBase), ErrCRLMissing)

	// Cobertura parcial (só o emissor da folha): o intermediário e a raiz
	// continuam sem CRL aplicável.
	partial := []*CRL{testIssueCRL(t, interKP, nil)}
	requireErrIs(t, ChainVerify(chain, store, partial, chainTestBase), ErrCRLMissing)

	// Cobertura completa: CRL do intermediário cobre a folha; CRL da raiz
	// cobre intermediário e a própria raiz (self-issued).
	full := []*CRL{testIssueCRL(t, interKP, nil), testIssueCRL(t, rootKP, nil)}
	if err := ChainVerify(chain, store, full, chainTestBase); err != nil {
		t.Fatalf("required com cobertura completa deveria verificar: %v", err)
	}
}

func TestChainVerifyInvalidPolicyFailsClosed(t *testing.T) {
	// Q3 (review): store montado à mão sem Validate pode carregar
	// policy.revocation fora do enum. Tratado como required — falha
	// fechado, nunca silencia para best-effort.
	chain, rootKP, interKP, _ := buildHappyChain(t)
	store := storePinning(rootKP)
	store.Policy.Revocation = "never"
	requireErrIs(t, ChainVerify(chain, store, nil, chainTestBase), ErrCRLMissing)

	// Com cobertura completa de CRLs válidas, o store "inválido" passa:
	// a política efetiva foi required, não erro.
	full := []*CRL{testIssueCRL(t, interKP, nil), testIssueCRL(t, rootKP, nil)}
	if err := ChainVerify(chain, store, full, chainTestBase); err != nil {
		t.Fatalf("policy inválida tratada como required deveria verificar com CRLs: %v", err)
	}
}

func TestChainVerifyBestEffortToleratesMissingCRL(t *testing.T) {
	// best-effort (default): ausência de CRL nunca falha — já coberto pelo
	// happy path, aqui explicitado com policy afirmada.
	chain, rootKP, _, _ := buildHappyChain(t)
	store := storePinning(rootKP)
	store.Policy.Revocation = RevocationBestEffort
	if err := ChainVerify(chain, store, nil, chainTestBase); err != nil {
		t.Fatalf("best-effort sem CRL deveria verificar: %v", err)
	}
}

func TestChainVerifyRejectsNonSelfSignedRoot(t *testing.T) {
	// Decisão implementada: pinning do fingerprint não basta — o último
	// elo deve ser criptograficamente autoassinado. Um cert emitido PELA
	// raiz pinada para outro subject não pode posar de raiz.
	rootKP := testKeyPair(t)
	otherKP := testKeyPair(t)
	fake := testIssue(t, rootKP, "CN=falsa-raiz", otherKP.Public, chainTestBase.Add(-time.Hour), chainTestTTL)
	requireErrIs(t, ChainVerify([]*pqc.Certificate{fake}, storePinning(rootKP), nil, chainTestBase), ErrBadChain)
}

func TestChainVerifyNilStoreIsUntrusted(t *testing.T) {
	chain, _, _, _ := buildHappyChain(t)
	requireErrIs(t, ChainVerify(chain, nil, nil, chainTestBase), ErrUntrusted)
}

// --- Fixes Q4 do review da Task 6 -------------------------------------

func TestChainVerifyTwoLinkChain(t *testing.T) {
	// Cadeia de 2 elos: folha emitida diretamente pela raiz pinada.
	rootKP := testKeyPair(t)
	leafKP := testKeyPair(t)
	nb := chainTestBase.Add(-time.Hour)
	root := testIssue(t, rootKP, "CN=raiz-2elos", rootKP.Public, nb, chainTestTTL)
	leaf := testIssue(t, rootKP, "CN=folha-2elos", leafKP.Public, nb, chainTestTTL)
	if err := ChainVerify([]*pqc.Certificate{leaf, root}, storePinning(rootKP), nil, chainTestBase); err != nil {
		t.Fatalf("cadeia de 2 elos válida deveria verificar: %v", err)
	}
}

func TestChainVerifyRejectsMalformedSubjectKey(t *testing.T) {
	// subject_public_key não-base64 é malformação, não falha de
	// assinatura: a decodificação do passo 1 falha antes de qualquer
	// verificação criptográfica.
	chain, rootKP, _, _ := buildHappyChain(t)
	chain[0].SubjectPublicKey = "!!!não-é-base64!!!"
	requireErrIs(t, ChainVerify(chain, storePinning(rootKP), nil, chainTestBase), ErrBadChain)
}

func TestChainVerifyAtExactNotAfter(t *testing.T) {
	// Boundary: a janela é [not_before, not_after) — at == not_after já
	// está vencido para o elo que expira naquele instante.
	chain, rootKP, _, _ := buildHappyChain(t)
	na, err := time.Parse(time.RFC3339, chain[0].NotAfter)
	if err != nil {
		t.Fatal(err)
	}
	requireErrIs(t, ChainVerify(chain, storePinning(rootKP), nil, na), ErrExpired)
	if err := ChainVerify(chain, storePinning(rootKP), nil, na.Add(-time.Second)); err != nil {
		t.Fatalf("um segundo antes de not_after deveria verificar: %v", err)
	}
}

func TestChainVerifyRejectsIssuerBindingMismatch(t *testing.T) {
	// Falha isolada de issuer-binding: a folha é íntegra e bem assinada,
	// mas foi emitida por OUTRA chave — seu Issuer não casa com o
	// fingerprint do subject do elo seguinte. VerifyCertificate rejeita
	// no binding antes mesmo de checar a assinatura.
	chain, rootKP, _, _ := buildHappyChain(t)
	stranger := testKeyPair(t)
	leafKP := testKeyPair(t)
	chain[0] = testIssue(t, stranger, "CN=folha-emissor-errado", leafKP.Public,
		chainTestBase.Add(-time.Hour), chainTestTTL)
	requireErrIs(t, ChainVerify(chain, storePinning(rootKP), nil, chainTestBase), ErrBadChain)
}

func TestIsRevoked(t *testing.T) {
	fp := testFingerprint
	if IsRevoked(fp, nil) {
		t.Fatal("sem CRLs nada está revogado")
	}
	if IsRevoked(fp, []*CRL{nil, {Issuer: "x"}}) {
		t.Fatal("CRLs nil/vazias não revogam")
	}
	crls := []*CRL{{Issuer: "x", Revoked: []CRLEntry{{Fingerprint: fp}}}}
	if !IsRevoked(fp, crls) {
		t.Fatal("fingerprint listado deveria estar revogado")
	}
	if IsRevoked("sha3-256:ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff", crls) {
		t.Fatal("fingerprint ausente não deveria estar revogado")
	}
}
