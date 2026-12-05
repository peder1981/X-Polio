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

import (
	"crypto/sha3"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/advpl/compiler/pkg/pqc"
	"github.com/advpl/compiler/pkg/trust"
)

// manifestFixtureDir monta um diretório de release mínimo: dois arquivos
// na raiz e um em subdiretório — exercita hash, tamanho, paths relativos
// com "/" e ordem lexicográfica.
func manifestFixtureDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeLegacy(t, dir, "app.bytecode", []byte("payload-app"), 0o644)
	writeLegacy(t, dir, "lib.xpolio", []byte("lib-bytes-0123"), 0o644)
	sub := filepath.Join(dir, "docs")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	writeLegacy(t, sub, "LEIA.md", []byte("# doc"), 0o644)
	return dir
}

func manifestHash(content []byte) string {
	d := sha3.Sum256(content)
	return hex.EncodeToString(d[:])
}

// findManifestEntry devolve o entry do path ou falha o teste.
func findManifestEntry(t *testing.T, m *Manifest, p string) ManifestFile {
	t.Helper()
	for _, f := range m.Files {
		if f.Path == p {
			return f
		}
	}
	t.Fatalf("path %q ausente do manifesto", p)
	return ManifestFile{}
}

// signedManifest constrói o manifesto de dir e o assina com a folha da
// cadeia — o caminho feliz compartilhado pelos testes de VerifyManifest.
func signedManifest(t *testing.T, dir string, leafKP *pqc.KeyPair, chain []*pqc.Certificate) *Manifest {
	t.Helper()
	m, err := BuildManifest(dir, "v1.0.0", nil)
	if err != nil {
		t.Fatalf("BuildManifest: %v", err)
	}
	if err := SignManifest(m, &testSigner{leafKP}, chain); err != nil {
		t.Fatalf("SignManifest: %v", err)
	}
	return m
}

func TestBuildManifestHashesEOrdem(t *testing.T) {
	dir := manifestFixtureDir(t)
	m, err := BuildManifest(dir, "v1.2.3", nil)
	if err != nil {
		t.Fatalf("BuildManifest: %v", err)
	}
	if m.Version != 1 {
		t.Fatalf("version %d, esperado 1", m.Version)
	}
	if m.ReleaseID != "v1.2.3" {
		t.Fatalf("release_id %q", m.ReleaseID)
	}
	if len(m.Signatures) != 0 {
		t.Fatalf("manifesto recém-construído com %d assinaturas", len(m.Signatures))
	}
	if len(m.Files) != 3 {
		t.Fatalf("esperava 3 arquivos, veio %d", len(m.Files))
	}
	// Ordem lexicográfica pelo path com "/".
	want := []string{"app.bytecode", "docs/LEIA.md", "lib.xpolio"}
	for i, p := range want {
		if m.Files[i].Path != p {
			t.Fatalf("files[%d].path %q, esperado %q", i, m.Files[i].Path, p)
		}
	}
	e := findManifestEntry(t, m, "app.bytecode")
	if e.SHA3256 != manifestHash([]byte("payload-app")) {
		t.Fatalf("sha3_256 %q diverge do conteúdo", e.SHA3256)
	}
	if e.Size != int64(len("payload-app")) {
		t.Fatalf("size %d, esperado %d", e.Size, len("payload-app"))
	}
	e = findManifestEntry(t, m, "docs/LEIA.md")
	if e.SHA3256 != manifestHash([]byte("# doc")) || e.Size != 5 {
		t.Fatalf("entry docs/LEIA.md diverge: %+v", e)
	}
}

func TestBuildManifestExcluiProprioManifestoEPatterns(t *testing.T) {
	dir := manifestFixtureDir(t)
	// Arquivos que NUNCA entram no manifesto: o próprio manifesto (dos
	// dois nomes canônicos), sidecars .sig e temporários — via patterns.
	writeLegacy(t, dir, "MANIFEST.json", []byte("{}"), 0o644)
	writeLegacy(t, dir, "MANIFEST.xpsig.json", []byte("{}"), 0o644)
	writeLegacy(t, dir, "app.bytecode.sig", []byte("sig-sidecar"), 0o644)
	writeLegacy(t, dir, "scratch.tmp", []byte("tmp"), 0o644)
	writeLegacy(t, filepath.Join(dir, "docs"), "nota.tmp", []byte("tmp"), 0o644)

	m, err := BuildManifest(dir, "v1", []string{"*.sig", "*.tmp"})
	if err != nil {
		t.Fatalf("BuildManifest: %v", err)
	}
	if len(m.Files) != 3 {
		t.Fatalf("esperava 3 arquivos após exclusões, veio %d: %+v", len(m.Files), m.Files)
	}
	for _, f := range m.Files {
		if strings.HasSuffix(f.Path, ".sig") || strings.HasSuffix(f.Path, ".tmp") ||
			strings.Contains(f.Path, "MANIFEST") {
			t.Fatalf("arquivo excluído entrou no manifesto: %q", f.Path)
		}
	}
}

func TestBuildManifestPatternComDiretorio(t *testing.T) {
	// Pattern com separador casa o path relativo inteiro — "*.tmp" já
	// cobre basename em qualquer nível (teste anterior); "docs/*.tmp"
	// restringe ao subdir.
	dir := manifestFixtureDir(t)
	writeLegacy(t, filepath.Join(dir, "docs"), "nota.tmp", []byte("tmp"), 0o644)
	writeLegacy(t, dir, "raiz.tmp", []byte("tmp"), 0o644)

	m, err := BuildManifest(dir, "v1", []string{"docs/*.tmp"})
	if err != nil {
		t.Fatalf("BuildManifest: %v", err)
	}
	findManifestEntry(t, m, "raiz.tmp")
	for _, f := range m.Files {
		if f.Path == "docs/nota.tmp" {
			t.Fatalf("docs/*.tmp não excluiu docs/nota.tmp")
		}
	}
}

func TestBuildManifestPadraoInvalido(t *testing.T) {
	dir := manifestFixtureDir(t)
	if _, err := BuildManifest(dir, "v1", []string{"[aberta"}); err == nil {
		t.Fatalf("esperava erro para padrão de exclusão inválido")
	}
}

func TestBuildManifestDiretorioInexistente(t *testing.T) {
	if _, err := BuildManifest(filepath.Join(t.TempDir(), "vazio"), "v1", nil); err == nil {
		t.Fatalf("esperava erro para diretório inexistente")
	}
}

func TestSignVerifyManifestRoundTrip(t *testing.T) {
	dir := manifestFixtureDir(t)
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	m := signedManifest(t, dir, leafKP, chain)

	if len(m.Signatures) != 1 {
		t.Fatalf("esperava 1 assinatura, veio %d", len(m.Signatures))
	}
	sig := m.Signatures[0]
	if sig.Algorithm != leafKP.Algorithm {
		t.Fatalf("algoritmo %q", sig.Algorithm)
	}
	wantFP := pqc.PublicKeyFingerprint(leafKP.Algorithm, leafKP.Public)
	if sig.Fingerprint != wantFP {
		t.Fatalf("fingerprint %q, esperado %q", sig.Fingerprint, wantFP)
	}
	// A assinatura cobre o payload canônico — verifica de verdade.
	sigBytes, err := base64.StdEncoding.DecodeString(sig.Signature)
	if err != nil {
		t.Fatalf("signature não é base64: %v", err)
	}
	digest, err := manifestDigest(m)
	if err != nil {
		t.Fatalf("manifestDigest: %v", err)
	}
	if err := pqc.Verify(sig.Algorithm, leafKP.Public, manifestSignaturePayload(sig.Algorithm, digest), sigBytes); err != nil {
		t.Fatalf("assinatura gravada não verifica: %v", err)
	}

	res, err := VerifyManifest(m, dir, verifyStore(rootKP), nil, verifyBase)
	if err != nil {
		t.Fatalf("VerifyManifest: %v", err)
	}
	if res.Unsigned {
		t.Fatalf("manifesto assinado marcado como unsigned")
	}
	if len(res.Extras) != 0 {
		t.Fatalf("extras inesperados: %v", res.Extras)
	}
	if len(res.Signers) != 1 || res.Signers[0].Fingerprint != wantFP {
		t.Fatalf("signers %+v", res.Signers)
	}
}

func TestVerifyManifestArquivoAdulterado(t *testing.T) {
	dir := manifestFixtureDir(t)
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	m := signedManifest(t, dir, leafKP, chain)

	if err := os.WriteFile(filepath.Join(dir, "app.bytecode"), []byte("conteúdo adulterado"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := VerifyManifest(m, dir, verifyStore(rootKP), nil, verifyBase)
	requireVerifyErr(t, err, ErrManifestMismatch)
	if res != nil {
		t.Fatalf("erro não pode devolver resultado")
	}
	if !strings.Contains(err.Error(), "app.bytecode") {
		t.Fatalf("erro %v não identifica o arquivo divergente", err)
	}
}

func TestVerifyManifestArquivoFaltante(t *testing.T) {
	dir := manifestFixtureDir(t)
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	m := signedManifest(t, dir, leafKP, chain)

	if err := os.Remove(filepath.Join(dir, "docs", "LEIA.md")); err != nil {
		t.Fatal(err)
	}
	_, err := VerifyManifest(m, dir, verifyStore(rootKP), nil, verifyBase)
	requireVerifyErr(t, err, ErrManifestMismatch)
	if !strings.Contains(err.Error(), "docs/LEIA.md") {
		t.Fatalf("erro %v não identifica o arquivo ausente", err)
	}
}

func TestVerifyManifestArquivoExtraNaoFatal(t *testing.T) {
	dir := manifestFixtureDir(t)
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	m := signedManifest(t, dir, leafKP, chain)

	// Arquivo extra não derruba a verificação — é reportado no resultado
	// para o caller decidir (o manifesto cobre presença, não exclusividade).
	writeLegacy(t, dir, "sobra.txt", []byte("extra"), 0o644)
	res, err := VerifyManifest(m, dir, verifyStore(rootKP), nil, verifyBase)
	if err != nil {
		t.Fatalf("arquivo extra deveria ser não-fatal: %v", err)
	}
	if !reflect.DeepEqual(res.Extras, []string{"sobra.txt"}) {
		t.Fatalf("extras %v, esperado [sobra.txt]", res.Extras)
	}
}

func TestVerifyManifestAssinaturaInvalida(t *testing.T) {
	dir := manifestFixtureDir(t)
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	m := signedManifest(t, dir, leafKP, chain)

	// Assinatura íntegra em formato, lixo em conteúdo (Ed25519: 64 bytes).
	m.Signatures[0].Signature = base64.StdEncoding.EncodeToString(make([]byte, 64))
	_, err := VerifyManifest(m, dir, verifyStore(rootKP), nil, verifyBase)
	requireVerifyErr(t, err, ErrBadSignature)
}

func TestVerifyManifestRaizNaoPinada(t *testing.T) {
	dir := manifestFixtureDir(t)
	chain, _, _, leafKP := buildVerifyChain(t)
	m := signedManifest(t, dir, leafKP, chain)

	stranger := verifyKeyPair(t)
	_, err := VerifyManifest(m, dir, verifyStore(stranger), nil, verifyBase)
	requireVerifyErr(t, err, trust.ErrUntrusted)
}

func TestVerifyManifestSemCadeia(t *testing.T) {
	dir := manifestFixtureDir(t)
	_, rootKP, _, _ := buildVerifyChain(t)
	kp := verifyKeyPair(t)
	m, err := BuildManifest(dir, "v1", nil)
	if err != nil {
		t.Fatalf("BuildManifest: %v", err)
	}
	if err := SignManifest(m, &testSigner{kp}, nil); err != nil {
		t.Fatalf("SignManifest: %v", err)
	}
	_, err = VerifyManifest(m, dir, verifyStore(rootKP), nil, verifyBase)
	requireVerifyErr(t, err, trust.ErrUntrusted)
}

func TestVerifyManifestMinSignatures(t *testing.T) {
	dir := manifestFixtureDir(t)
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	m := signedManifest(t, dir, leafKP, chain)

	store := verifyStore(rootKP)
	store.Policy.MinSignatures = 2
	_, err := VerifyManifest(m, dir, store, nil, verifyBase)
	requireVerifyErr(t, err, ErrInsufficientSigs)
}

func TestVerifyManifestMesmoSignatarioNaoContaDuasVezes(t *testing.T) {
	dir := manifestFixtureDir(t)
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	m := signedManifest(t, dir, leafKP, chain)
	// Segunda assinatura da MESMA chave: verifica, mas não conta quorum.
	if err := SignManifest(m, &testSigner{leafKP}, chain); err != nil {
		t.Fatalf("2ª SignManifest: %v", err)
	}

	store := verifyStore(rootKP)
	store.Policy.MinSignatures = 2
	_, err := VerifyManifest(m, dir, store, nil, verifyBase)
	requireVerifyErr(t, err, ErrInsufficientSigs)

	store.Policy.MinSignatures = 1
	res, err := VerifyManifest(m, dir, store, nil, verifyBase)
	if err != nil {
		t.Fatalf("min=1 deveria verificar: %v", err)
	}
	if len(res.Signers) != 2 {
		t.Fatalf("esperava 2 signers, veio %d", len(res.Signers))
	}
}

func TestVerifyManifestAdulteradoPosAssinatura(t *testing.T) {
	// Mudar qualquer campo do corpo canônico (release_id) depois da
	// assinatura diverge o digest assinado: ErrBadSignature — distinto do
	// ErrManifestMismatch de arquivo adulterado.
	dir := manifestFixtureDir(t)
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	m := signedManifest(t, dir, leafKP, chain)

	m.ReleaseID = "v9.9.9-falso"
	_, err := VerifyManifest(m, dir, verifyStore(rootKP), nil, verifyBase)
	requireVerifyErr(t, err, ErrBadSignature)
}

func TestVerifyManifestFingerprintDeclaradoDivergente(t *testing.T) {
	// O fingerprint declarado na ManifestSig deve casar com a chave da
	// folha — declarar outro fingerprint é adulteração da entrada.
	dir := manifestFixtureDir(t)
	chain, rootKP, _, leafKP := buildVerifyChain(t)
	m := signedManifest(t, dir, leafKP, chain)

	stranger := verifyKeyPair(t)
	m.Signatures[0].Fingerprint = pqc.PublicKeyFingerprint(stranger.Algorithm, stranger.Public)
	_, err := VerifyManifest(m, dir, verifyStore(rootKP), nil, verifyBase)
	requireVerifyErr(t, err, ErrBadSignature)
}

func TestVerifyManifestMultiSig(t *testing.T) {
	dir := manifestFixtureDir(t)
	chain, rootKP, interKP, leaf1 := buildVerifyChain(t)
	leaf2 := verifyKeyPair(t)
	leaf2Cert := verifyIssue(t, interKP, "CN=folha-2", leaf2.Public, verifyBase.Add(-time.Hour), verifyTTL)
	chain2 := []*pqc.Certificate{leaf2Cert, chain[1], chain[2]}

	m, err := BuildManifest(dir, "v1", nil)
	if err != nil {
		t.Fatalf("BuildManifest: %v", err)
	}
	if err := SignManifest(m, &testSigner{leaf1}, chain); err != nil {
		t.Fatalf("1ª SignManifest: %v", err)
	}
	if err := SignManifest(m, &testSigner{leaf2}, chain2); err != nil {
		t.Fatalf("2ª SignManifest: %v", err)
	}

	store := verifyStore(rootKP)
	store.Policy.MinSignatures = 2
	res, err := VerifyManifest(m, dir, store, nil, verifyBase)
	if err != nil {
		t.Fatalf("VerifyManifest: %v", err)
	}
	if len(res.Signers) != 2 {
		t.Fatalf("esperava 2 signers, veio %d", len(res.Signers))
	}
	want1 := pqc.PublicKeyFingerprint(leaf1.Algorithm, leaf1.Public)
	want2 := pqc.PublicKeyFingerprint(leaf2.Algorithm, leaf2.Public)
	if res.Signers[0].Fingerprint != want1 || res.Signers[1].Fingerprint != want2 {
		t.Fatalf("fingerprints %q, %q", res.Signers[0].Fingerprint, res.Signers[1].Fingerprint)
	}
}

func TestVerifyManifestSemAssinaturaPolitica(t *testing.T) {
	dir := manifestFixtureDir(t)
	m, err := BuildManifest(dir, "v1", nil)
	if err != nil {
		t.Fatalf("BuildManifest: %v", err)
	}

	// deny → ErrUnsigned; warn-allow (default) → aceito com Unsigned=true.
	deny := trust.DefaultStore()
	deny.Policy.Unsigned = trust.UnsignedDeny
	_, err = VerifyManifest(m, dir, deny, nil, verifyBase)
	requireVerifyErr(t, err, ErrUnsigned)

	res, err := VerifyManifest(m, dir, trust.DefaultStore(), nil, verifyBase)
	if err != nil {
		t.Fatalf("warn-allow deveria aceitar: %v", err)
	}
	if !res.Unsigned {
		t.Fatalf("esperava Unsigned=true")
	}
}

func TestVerifyManifestPathTraversal(t *testing.T) {
	// Manifesto montado em memória com path fugindo do dir: validação
	// rejeita antes de abrir qualquer arquivo fora do diretório.
	dir := manifestFixtureDir(t)
	_, rootKP, _, _ := buildVerifyChain(t)
	m := &Manifest{
		Version:   1,
		ReleaseID: "v1",
		Files: []ManifestFile{
			{Path: "../fora.txt", SHA3256: manifestHash([]byte("x")), Size: 1},
		},
	}
	_, err := VerifyManifest(m, dir, verifyStore(rootKP), nil, verifyBase)
	if err == nil {
		t.Fatalf("esperava erro para path traversal")
	}
}

func TestLoadSaveManifestRoundTrip(t *testing.T) {
	dir := manifestFixtureDir(t)
	chain, _, _, leafKP := buildVerifyChain(t)
	m := signedManifest(t, dir, leafKP, chain)

	path := filepath.Join(t.TempDir(), "MANIFEST.xpsig.json")
	if err := SaveManifest(path, m); err != nil {
		t.Fatalf("SaveManifest: %v", err)
	}
	got, err := LoadManifest(path)
	if err != nil {
		t.Fatalf("LoadManifest: %v", err)
	}
	if !reflect.DeepEqual(got, m) {
		t.Fatalf("manifesto não sobreviveu ao round-trip:\n%+v\n%+v", got, m)
	}
}

func TestLoadManifestCampoDesconhecido(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m.json")
	body := `{"version":1,"release_id":"v1","created_at":"2026-12-04T00:00:00Z","files":[],"signatures":[],"campo_x":1}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadManifest(path); err == nil {
		t.Fatalf("esperava erro para campo desconhecido")
	}
}

func TestLoadManifestTrailingData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m.json")
	body := `{"version":1,"release_id":"v1","created_at":"2026-12-04T00:00:00Z","files":[],"signatures":[]}{}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadManifest(path); err == nil {
		t.Fatalf("esperava erro para trailing data")
	}
}

func TestLoadManifestVersaoDesconhecida(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m.json")
	body := `{"version":99,"release_id":"v1","created_at":"2026-12-04T00:00:00Z","files":[],"signatures":[]}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadManifest(path); err == nil {
		t.Fatalf("esperava erro para versão desconhecida")
	}
}

func TestSaveLoadManifestJsonDeterministico(t *testing.T) {
	// O JSON do manifesto usa os nomes de campo do contrato (version,
	// release_id, created_at, files[{path,sha3_256,size}], signatures).
	dir := manifestFixtureDir(t)
	m, err := BuildManifest(dir, "v1", nil)
	if err != nil {
		t.Fatalf("BuildManifest: %v", err)
	}
	path := filepath.Join(t.TempDir(), "m.json")
	if err := SaveManifest(path, m); err != nil {
		t.Fatalf("SaveManifest: %v", err)
	}
	var wire map[string]any
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"version", "release_id", "created_at", "files", "signatures"} {
		if _, ok := wire[k]; !ok {
			t.Fatalf("campo %q ausente no manifesto serializado", k)
		}
	}
	f0 := wire["files"].([]any)[0].(map[string]any)
	for _, k := range []string{"path", "sha3_256", "size"} {
		if _, ok := f0[k]; !ok {
			t.Fatalf("campo %q ausente em files[0]", k)
		}
	}
}

func TestSignManifestSignerAusente(t *testing.T) {
	m, err := BuildManifest(manifestFixtureDir(t), "v1", nil)
	if err != nil {
		t.Fatalf("BuildManifest: %v", err)
	}
	if err := SignManifest(m, nil, nil); err == nil {
		t.Fatalf("esperava erro para signer nil")
	}
}
