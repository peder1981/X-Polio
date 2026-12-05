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

package artifact

// policy_test.go — matriz de política end-to-end do loader (design §6/§7):
// os mesmos caminhos que `advplc exec`/`advplc verify` trilham via
// artifact.Verify. Na CLI, --allow-unsigned rebaixa store.Policy.Unsigned
// de "deny" para "warn-allow" (verificaArtefatoExec em cmd_sign.go) —
// aqui testamos a semântica da política na biblioteca, que é onde a
// decisão vive.
//
// Invariante central: a política `unsigned` NUNCA se aplica a artefato com
// trailer — trailer presente é sempre fail-closed. Não existe downgrade:
// um artefato assinado mas inválido não "relaxa" para o caminho legado.

import (
	"errors"
	"testing"
	"time"

	"github.com/advpl/compiler/pkg/pqc"
	"github.com/advpl/compiler/pkg/trust"
)

func TestPolicyUnsignedDenyRejeita(t *testing.T) {
	// Artefato legado v0 + policy unsigned=deny → ErrUnsigned. Na CLI é
	// o caso `advplc exec app.bytecode` com trust store endurecido e sem
	// --allow-unsigned.
	dir := t.TempDir()
	path := writeLegacy(t, dir, "app.bytecode", []byte(`{"version":"1.0","code":[]}`), 0o644)
	store := trust.DefaultStore()
	store.Policy.Unsigned = trust.UnsignedDeny
	res, payload, err := Verify(path, store, nil, verifyBase)
	requireVerifyErr(t, err, ErrUnsigned)
	if res != nil || payload != nil {
		t.Fatalf("erro não pode devolver payload/resultado")
	}
}

func TestPolicyWarnAllowCarregaComAviso(t *testing.T) {
	// Default e --allow-unsigned: unsigned=warn-allow carrega o legado e
	// sinaliza Unsigned=true para o caller emitir o warning auditável
	// (a CLI imprime "aviso: artefato sem assinatura" no stderr).
	dir := t.TempDir()
	payload := []byte(`{"version":"1.0","code":[]}`)
	path := writeLegacy(t, dir, "app.bytecode", payload, 0o644)

	for _, policy := range []string{trust.UnsignedWarnAllow, "allow", ""} {
		store := trust.DefaultStore()
		store.Policy.Unsigned = policy
		res, got, err := Verify(path, store, nil, verifyBase)
		if err != nil {
			t.Fatalf("policy %q: %v", policy, err)
		}
		if !res.Unsigned {
			t.Fatalf("policy %q: Unsigned=false — o caller não saberia advertir", policy)
		}
		if string(got) != string(payload) {
			t.Fatalf("policy %q: payload divergiu", policy)
		}
	}
}

func TestPolicySemDowngradeDeAssinadoInvalido(t *testing.T) {
	// NO-DOWNGRADE (spec §6): artefato COM trailer e assinatura inválida
	// continua rejeitado mesmo quando a política unsigned é permissiva
	// ("allow" — o equivalente a exec --allow-unsigned). Se houvesse
	// downgrade, um atacante bastaria corromper a sig para rebaixar o
	// artefato ao caminho legado.
	dir := t.TempDir()
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	payload := []byte("payload-123")

	sig := make([]byte, 64) // Ed25519: sig corrompida do tamanho certo
	sig[0] = 0xAA
	tr := &Trailer{
		PayloadDigest: Digest(payload),
		PayloadLen:    uint64(len(payload)),
		Sigs:          []SigEntry{{Algorithm: leafKP.Algorithm, Signature: sig, Chain: chain}},
	}
	path := marshalToFile(t, dir, "app.bytecode", payload, tr)

	store := verifyStore(rootKP)
	store.Policy.Unsigned = "allow" // mais permissivo que o default
	res, got, err := Verify(path, store, nil, verifyBase)
	requireVerifyErr(t, err, ErrBadSignature)
	if res != nil || got != nil {
		t.Fatalf("downgrade indevido: política unsigned relaxou artefato assinado")
	}

	// Variante estrutural: trailer malformado + política permissiva →
	// ErrMalformed, nunca classificação unsigned.
	raw, err := marshalTrailer(tr)
	if err != nil {
		t.Fatal(err)
	}
	broken := append(append([]byte{}, payload...), raw[:len(raw)-4]...) // corta o magic parcialmente → prefixo ≥4
	path2 := writeLegacy(t, dir, "broken.bytecode", broken, 0o644)
	_, _, err = Verify(path2, store, nil, verifyBase)
	requireVerifyErr(t, err, ErrMalformed)
}

func TestPolicyMinSignaturesSignatariosDistintos(t *testing.T) {
	// min_signatures=2: dois signatários DISTINTOS (folhas diferentes do
	// mesmo intermediário) satisfazem o quorum; a mesma chave assinando
	// 2× não — quorum é por identidade (fingerprint), não por entrada.
	dir := t.TempDir()
	chain, rootKP, interKP, leaf1 := buildVerifyChain(t)
	leaf2 := verifyKeyPair(t)
	leaf2Cert := verifyIssue(t, interKP, "CN=folha-2", leaf2.Public, verifyBase.Add(-time.Hour), verifyTTL)
	chain2 := []*pqc.Certificate{leaf2Cert, chain[1], chain[2]}

	payload := []byte("payload-123")

	// Dois signatários distintos → passa.
	path := writeLegacy(t, dir, "multi.bytecode", payload, 0o644)
	if err := Sign(path, &testSigner{leaf1}, chain, SignOptions{}); err != nil {
		t.Fatalf("1ª Sign: %v", err)
	}
	if err := Sign(path, &testSigner{leaf2}, chain2, SignOptions{Append: true}); err != nil {
		t.Fatalf("Sign Append: %v", err)
	}
	store := verifyStore(rootKP)
	store.Policy.MinSignatures = 2
	res, _, err := Verify(path, store, nil, verifyBase)
	if err != nil {
		t.Fatalf("quorum de 2 signatários distintos deveria passar: %v", err)
	}
	if len(res.Signers) != 2 {
		t.Fatalf("esperava 2 SignerInfo, veio %d", len(res.Signers))
	}

	// Mesmo signatário 2× → ErrInsufficientSigs.
	path2 := writeLegacy(t, dir, "mesmo.bytecode", payload, 0o644)
	if err := Sign(path2, &testSigner{leaf1}, chain, SignOptions{}); err != nil {
		t.Fatalf("1ª Sign: %v", err)
	}
	if err := Sign(path2, &testSigner{leaf1}, chain, SignOptions{Append: true}); err != nil {
		t.Fatalf("Sign Append: %v", err)
	}
	if _, _, err := Verify(path2, store, nil, verifyBase); !errors.Is(err, ErrInsufficientSigs) {
		t.Fatalf("mesmo signatário 2× com min=2: esperava ErrInsufficientSigs, veio %v", err)
	}
}

func TestPolicyRequireSigFlagNaoMudaVerify(t *testing.T) {
	// flags bit7 (requires_sig) é informativo para o loader — Verify já é
	// fail-closed por definição, então um artefato assinado com o bit set
	// verifica exatamente como um sem o bit.
	dir := t.TempDir()
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	payload := []byte("payload-123")
	path := writeLegacy(t, dir, "req.bytecode", payload, 0o644)
	if err := Sign(path, &testSigner{leafKP}, chain, SignOptions{RequireSig: true}); err != nil {
		t.Fatalf("Sign: %v", err)
	}
	_, tr, err := ExtractPayload(path)
	if err != nil {
		t.Fatal(err)
	}
	if tr.Flags&flagRequiresSig == 0 {
		t.Fatalf("fixture sem bit7: flags=0x%02x", tr.Flags)
	}
	res, got, err := Verify(path, verifyStore(rootKP), nil, verifyBase)
	if err != nil {
		t.Fatalf("Verify com requires_sig: %v", err)
	}
	if res.Unsigned || len(res.Signers) != 1 {
		t.Fatalf("resultado inesperado: %+v", res)
	}
	if string(got) != string(payload) {
		t.Fatalf("payload divergiu")
	}
}

func TestPolicyRevocationNaoSeAplicaAUnsigned(t *testing.T) {
	// revocation=required sem CRL: exige CRL cobrindo elos da CADEIA —
	// um artefato sem trailer não tem cadeia, logo a política de
	// revogação não se aplica e o gate é só a política unsigned
	// (warn-allow → carrega). Documenta que "required" não endurece o
	// caminho legado — só o endurecimento de `unsigned` faz isso.
	dir := t.TempDir()
	payload := []byte(`{"version":"1.0","code":[]}`)
	path := writeLegacy(t, dir, "app.bytecode", payload, 0o644)
	store := trust.DefaultStore()
	store.Policy.Revocation = trust.RevocationRequired
	res, _, err := Verify(path, store, nil, verifyBase)
	if err != nil {
		t.Fatalf("unsigned + revocation=required sem CRL deveria carregar: %v", err)
	}
	if !res.Unsigned {
		t.Fatalf("esperava Unsigned=true")
	}
}
