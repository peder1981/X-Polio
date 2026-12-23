# PQ Security End-to-End — Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use executing-plans to implement this plan task-by-task.

**Goal:** Assinar, cifrar e verificar artefatos X-Polio (`.bytecode`) end-to-end com criptografia pós-quântica, mantendo compatibilidade total com artefatos legados sem assinatura.

**Architecture:** Três pacotes novos sobre `pkg/pqc` (estável): `pkg/keystore` (provider Signer/Decrypter + key file v2 Argon2id/XChaCha20-Poly1305), `pkg/trust` (trust store raiz-pinned + cadeia + CRL), `pkg/artifact` (trailer `XPOLIOSIG\x01`, ENCBLOCK, manifest). Design: `docs/plans/2026-12-04-pq-security-design.md`.

**Tech Stack:** Go, `github.com/cloudflare/circl v1.6.5`, `golang.org/x/crypto v0.54.0` (argon2, chacha20poly1305 — já no go.mod).

**Fatos do codebase (verificados):**
- `.bytecode` é JSON (`compiler.SaveBytecode`/`LoadBytecode`, `pkg/compiler/bytecode.go:29,49`). Trailer binário no fim exige `ExtractPayload` antes de `json.Unmarshal`.
- `execBytecode` (`cmd/advplc/main.go:962`) é o ponto único de carga de artefato; `compileFile` (`main.go:953`) o ponto de gravação; `run` compila fonte e executa direto (não passa por arquivo — política de artefato não se aplica a `run`).
- `cmd_crypto.go` tem parser de flags próprio (`parseCryptoFlags`, `known` map em `cmd_crypto.go:38-41`) — novas flags/subcomandos se registram ali.
- Erros em `pkg/pqc` retornam `error` (não bool); convenção de mensagens em pt-BR.
- Branch de trabalho: `feat/pq-security` (worktree `.worktrees/feat-pq-security`), base `ed73b47`.

---

### Task 1: `pkg/keystore` — interfaces e dispatch por URI

**Files:**
- Create: `pkg/keystore/keystore.go`
- Test: `pkg/keystore/keystore_test.go`

**Step 1: Write the failing test**

```go
func TestOpenSignerRejectsUnknownScheme(t *testing.T) {
	if _, err := keystore.OpenSigner("pkcs11://token/label", nil); err == nil {
		t.Fatal("scheme desconhecido deveria falhar")
	}
}
```

**Step 2: Run test** — `go test ./pkg/keystore/ -run TestOpenSignerRejectsUnknownScheme -v` → FAIL (package não existe).

**Step 3: Implement**

```go
// Package keystore abstrai onde o material privado mora. A chave privada
// nunca sai do provider: operações acontecem dentro dele.
package keystore

type Signer interface {
	Algorithm() string
	Public() []byte
	Sign(msg []byte) ([]byte, error)
}

type Decrypter interface {
	Algorithm() string
	Public() []byte
	Decapsulate(ciphertext []byte) ([]byte, error)
}

// OpenSigner resolve URI de chave. v1: somente file://.
func OpenSigner(uri string, opts *OpenOptions) (Signer, error) {
	switch {
	case strings.HasPrefix(uri, "file://"):
		return openFileSigner(strings.TrimPrefix(uri, "file://"), opts)
	default:
		return nil, fmt.Errorf("scheme de chave não suportado: %s", uri)
	}
}
```

`OpenOptions` carrega `Passphrase []byte` e `PassEnv string` (resolve via `os.Getenv`). Decrypter idem com `openFileDecrypter`.

**Step 4:** `go test ./pkg/keystore/ -v` → PASS.

**Step 5: Commit** — `feat(keystore): interfaces Signer/Decrypter + dispatch file://`

---

### Task 2: `pkg/keystore` — key file v2 cifrado (Argon2id + XChaCha20-Poly1305)

**Files:**
- Create: `pkg/keystore/file.go`
- Test: `pkg/keystore/file_test.go`

**Formato:**

```json
{"version":2,"kind":"signature-private","algorithm":"ML-DSA-65+Ed25519",
 "public_key":"b64",
 "kdf":{"name":"argon2id","salt":"b64","time":3,"memory_mb":256,"threads":2},
 "secret":{"aead":"XCHACHA20-POLY1305","nonce":"b64","ciphertext":"b64"}}
```

**Step 1 — failing tests:**

```go
func TestV2RoundTripAndWrongPassphrase(t *testing.T) {
	kp, _ := pqc.GenerateSignatureKeyPair("Ed25519")
	path := filepath.Join(t.TempDir(), "k.json")
	if err := keystore.WriteSigner(path, "signature-private", kp, []byte("senha")); err != nil {
		t.Fatal(err)
	}
	s, err := keystore.OpenSigner("file://"+path, &keystore.OpenOptions{Passphrase: []byte("senha")})
	if err != nil { t.Fatal(err) }
	sig, err := s.Sign([]byte("msg"))
	if err != nil || pqc.Verify("Ed25519", kp.Public, []byte("msg"), sig) != nil {
		t.Fatal("round-trip falhou")
	}
	if _, err := keystore.OpenSigner("file://"+path, &keystore.OpenOptions{Passphrase: []byte("errada")}); err == nil {
		t.Fatal("senha errada deveria falhar")
	}
}
```

**Step 2:** run → FAIL. **Step 3:** implementar `writeKeyFileV2` (argon2.IDKey → chacha20poly1305.NewX → Seal sobre o material privado; escrita tmp+rename+Chmod(0600)+fsync) e `openFileSigner`/`openFileDecrypter` (decifra sob demanda; segredo zerado após uso). Rejeitar `kdf.name != "argon2id"` e `aead` desconhecido.

**Step 4:** `go test ./pkg/keystore/ -v` → PASS. **Step 5: Commit** — `feat(keystore): key file v2 Argon2id+XChaCha20-Poly1305`

---

### Task 3: `pkg/keystore` — leitura de v1 legado + migração

**Files:**
- Modify: `pkg/keystore/file.go` (detectar `version:1` → read-only legacy path retornando Signer/Decrypter sobre o plaintext)
- Test: `pkg/keystore/file_test.go` — `TestV1LegacyRead` + `TestMigrateV1ToV2`

Implementar `Migrate(inPath, outPath string, passphrase []byte) error`: lê v1 (`cryptoKeyFile` do `cmd_crypto.go` — extrair o parsing para `pkg/keystore/legacy.go` e fazer `cmd_crypto.go` delegar, sem duplicar formato) e grava v2.

**Commit** — `feat(keystore): leitura key file v1 + migração v1→v2`

---

### Task 4: `pkg/pqc` — certificado v2 (cadeia: subject/issuer em algoritmos diferentes)

**Files:**
- Modify: `pkg/pqc/cert.go` — `IssueCertificateChain(issuer *KeyPair, subjectAlg string, ...)` (subject_alg pode diferir do signature_alg) + `VerifyCertificate` relaxando a regra "mesmo algoritmo" apenas quando `Version >= 2`.
- Test: `TestChainIssueVerifyCrossAlgorithm` — issuer ML-DSA-65+Ed25519 certifica folha Ed25519.

`certificateVersion` vira 2; `VerifyCertificate` aceita v1 (com regra antiga) e v2 (sem regra de mesmo-algoritmo). Documentar no doc comment.

**Commit** — `feat(pqc): certificado v2 com subject/issuer cross-algorithm`

---

### Task 5: `pkg/trust` — trust store

**Files:** Create `pkg/trust/store.go` + `store_test.go`

```go
type Policy struct {
	Unsigned       string `json:"unsigned"`        // "deny" | "warn-allow"
	Revocation     string `json:"revocation"`      // "required" | "best-effort"
	MinSignatures  int    `json:"min_signatures"`
}
type Store struct {
	Version int    `json:"version"`
	Roots   []Root `json:"roots"` // Root{Fingerprint, Label, NotAfter}
	Policy  Policy `json:"policy"`
}
```

`LoadStore(path)`, `IsTrustedRoot(fingerprint string, at time.Time) bool`, `DefaultPolicy()` (unsigned=warn-allow, revocation=best-effort, min=1). Testes: store ausente → default; raiz fora da janela não é trusted.

**Commit** — `feat(trust): trust store com raízes pinned e política`

---

### Task 6: `pkg/trust` — validação de cadeia

**Files:** Create `pkg/trust/chain.go` + `chain_test.go`

`ChainVerify(chain []*pqc.Certificate, store *Store, crls []CRL, at time.Time) error`:
1. máx. 3 elos; folha = `chain[0]`; cada elo `i` verificado pela chave pública do subject do elo `i+1` (via `pqc.VerifyCertificate` com issuer sintetizado do subject_alg/pk do pai);
2. último elo = raiz → fingerprint precisa estar no store;
3. janela por elo; CRL por emissor (`revocation:"required"` → ausência = `ErrCRLMissing`).

Erros tipados em `pkg/trust/errors.go`: `ErrUntrusted, ErrRevoked, ErrExpired, ErrBadChain, ErrCRLMissing`. Testes: cadeia feliz 3 elos; elo quebrado; raiz não-pinned; cert vencido no meio.

**Commit** — `feat(trust): ChainVerify com erros tipados`

---

### Task 7: `pkg/trust` — CRL assinada

**Files:** Create `pkg/trust/crl.go` + `crl_test.go`

```go
type CRL struct {
	Version   int      `json:"version"`
	Issuer    string   `json:"issuer_fingerprint"`
	IssuedAt  string   `json:"issued_at"`
	Revoked   []Entry  `json:"revoked"` // Entry{Fingerprint, Reason}
	Signature string   `json:"signature"`
}
```

`IssueCRL(issuer *pqc.KeyPair, revoked []Entry)`, `VerifyCRL` (assinatura sobre serialização canônica sem `signature`, domínio `XPolio-CRL-v1`), `IsRevoked(fp string, crls []CRL)`. Testes: round-trip; CRL adulterada; fingerprint revogado bloqueia ChainVerify.

**Commit** — `feat(trust): CRL assinada com domínio próprio`

---

### Task 8: `pkg/artifact` — formato trailer + ExtractPayload

**Files:** Create `pkg/artifact/trailer.go` + `trailer_test.go`

Layout (little-endian, ler magic nos 8 bytes finais):

```
payload ... | SIGBLOCK | "XPOLIOSIG\x01" (8B magic no EOF)
SIGBLOCK v1:
  uint32 sigblock_len        # tamanho total do bloco após payload
  uint8  flags               # bit0 encrypted, bit7 requires_sig (marcado quando --sign usado)
  uint8[32] payload_digest   # SHA3-256(payload)
  uint64 payload_len
  uint8  sig_count
  por sig: uint8 alg_id_len | alg_id | uint32 sig_len | sig |
           uint32 chain_len | chain_json
[ENCBLOCK — se flags.encrypted, vem imediatamente antes do SIGBLOCK:]
  uint32 encblock_len | uint8 kem_alg_len | kem_alg | uint32 kem_ct_len | kem_ct | nonce|ciphertext? 
```

> Nota de implementação: para cifragem o payload inteiro é substituído por `pqc.Seal` output; o ENCBLOCK só precisa carregar o envelope JSON (kem_ct, nonce, ct). Ver Task 12.

`ParseTrailer(path) (*Trailer, error)` — magic ausente → `ErrUnsigned` (não é erro fatal, é classificação); bounds check antes de todo slice; `sigblock_len` inconsistente → `ErrMalformed`. `ExtractPayload(path) ([]byte, *Trailer, error)` retorna só a região do payload (necessário porque `.bytecode` é JSON — o trailer corromperia `json.Unmarshal`).

Testes: arquivo sem magic → `ErrUnsigned`; magic truncado/len corrompido → `ErrMalformed`; round-trip encode/decode preserva payload byte-a-byte.

**Commit** — `feat(artifact): trailer SIGBLOCK v1 + ExtractPayload`

---

### Task 9: `pkg/artifact` — Sign sobre payload existente

**Files:** Create `pkg/artifact/sign.go` + `sign_test.go`

`Sign(path string, s keystore.Signer, chain []*pqc.Certificate) error`:
1. lê payload, digest SHA3-256;
2. `pqc.Sign(s.Algorithm(), privOp, digest || "XPolio-Artifact-Sig-v1" || alg)` — **o objeto assinado é `digest`, não o payload inteiro** (evita assinar MBs duas vezes; digest já é commitment). Domain separation embutida no prehash do pqc.
3. append SIGBLOCK + magic de forma atômica (tmp+rename, preserva permissões).
4. Rejeitar re-assinar arquivo já assinado (`sig_count>0` → `ErrAlreadySigned`, a menos que flag `append-sig` para multi-sig).

Testes: assinar `.bytecode` real de fixture; `ExtractPayload` devolve payload idêntico ao original (propriedade chave — migração sem rebuild).

**Commit** — `feat(artifact): Sign carimba trailer em artefato existente`

---

### Task 10: `pkg/artifact` — Verify (pipeline fail-closed)

**Files:** Create `pkg/artifact/verify.go` + `verify_test.go`

`Verify(path string, store *trust.Store, crls []trust.CRL, opts Policy) (*VerifyResult, error)`:
1. `ParseTrailer` → `ErrUnsigned` → política: `deny` → erro tipado; `warn-allow` → `Result{Legacy:true, Warning:"…"}`.
2. `sha3-256(payload)` vs `payload_digest` → `ErrTampered`.
3. cada assinatura: `trust.ChainVerify` → `pqc.Verify(alg, leafPK, digestDom, sig)`; **todas** devem passar (conjuntivo); `min_signatures` da política como piso.
4. `VerifyResult{Signers, Chain, Legacy}`.

Testes: feliz; digest flipado → ErrTampered; sig corrompida → erro; cadeia com raiz errada → ErrUntrusted; unsigned com policy deny vs warn-allow; **downgrade**: artefato assinado → magic cortado vira legado (documentar que só passa em warn-allow).

**Commit** — `feat(artifact): Verify fail-closed com política unsigned`

---

### Task 11: `advplc sign`/`advplc verify` + hook em `compile`/`exec`

**Files:**
- Create: `cmd/advplc/cmd_sign.go`, `cmd_sign_test.go`
- Modify: `cmd/advplc/main.go` (dispatch `sign`, `verify`; flags em `compile` e `exec`)

Flags novas no `Options` (`opts.sign`, `opts.signKey`, `opts.identity`, `opts.encryptFor`, `opts.trustStore`, `opts.crlDir`, `opts.allowUnsigned`) — seguir padrão de `parseOptions`.

- `advplc sign --in app.bytecode --key file://k.json [--pass-env VAR] [--chain cert.json]`
- `advplc verify app.bytecode [--trust-store …] [--crl-dir …]` → exit 0/1 + linha de auditoria stderr.
- `compile --sign --key … --identity app.xplic.json` → `compileFile` chama `artifact.Sign` após `SaveBytecode`.
- `execBytecode` → `artifact.ExtractPayload` + `artifact.Verify` antes de `vm.NewVM`; bytecode vira `LoadBytecodeBytes(payload)` (novo helper em `pkg/compiler/bytecode.go` — `LoadBytecode` delega após `os.ReadFile`). `--allow-unsigned` só é necessário quando policy=deny.

Testes CLI no padrão `cmd_crypto_test.go` (flags parsing + fluxo compile→sign→exec com fixture .prw mínimo).

**Commit** — `feat(advplc): sign/verify + compile --sign + exec fail-closed`

---

### Task 12: `pkg/artifact` — ENCBLOCK (cifragem `--encrypt-for`)

**Files:** Modify `pkg/artifact/trailer.go`, `sign.go`; create `encrypt.go`

`Encrypt(path, kemPub alg+pk)`: payload vira `pqc.Seal(alg, pk, payload)` serializado; ENCBLOCK `{kem_alg, envelope_json}` antes do SIGBLOCK; `flags.encrypted=1`. `ExtractPayload` com `Decrypter` → `pqc.Open`; sem decrypter → `ErrEncrypted`. Cifragem e assinatura se compõem: Seal → Sign do ciphertext já cifrado (sign-then-encrypt não — encrypt-then-sign: assina o digest do ciphertext, verificável sem decifrar).

Testes: artefato cifrado só abre com a chave certa; verify funciona sem chave de decifragem (assinatura sobre ciphertext); exec com decrypter configurado carrega.

**Commit** — `feat(artifact): ENCBLOCK encrypt-then-sign`

---

### Task 13: `pkg/trust`/`pkg/artifact` — identidade `xplic` v2 + `cert issue --chain`/`crl issue` no CLI

**Files:**
- Modify: `cmd/advplc/cmd_crypto.go` (subcomandos `cert issue` com `--chain`, `crl issue`, `key-migrate`; registrar flags novas no `known` map)
- O formato `.xplic.json` é `pqc.Certificate` v2 + campos `app_id`, `build`, `capabilities` — estender struct `Certificate` com campos opcionais `omitempty` (v2).

**Commit** — `feat(advplc): cert issue --chain, crl issue, key-migrate`

---

### Task 14: release manifest

**Files:** Create `pkg/artifact/manifest.go` + `cmd/advplc/cmd_release.go`

`Manifest{Version, ReleaseID, Files[]{Path,SHA3-256,Size}, Signatures[]}`: `manifest` (hash dos arquivos), `sign` (assinaturas sobre digest do manifest canônico), `verify` (checa hashes + assinaturas + cadeia). Subcomandos `advplc release manifest|sign|verify`.

**Commit** — `feat(advplc): release manifest sign/verify`

---

### Task 15: hardening de testes (matriz do design §7)

**Files:** `pkg/artifact/*_test.go`, `pkg/keystore/*_test.go`, `pkg/pqc/pqc_test.go`

- Tamper matrix: flip byte em cada campo do trailer (digest, sig, chain_len, flags, magic) → erro esperado específico.
- `FuzzParseTrailer`, `FuzzVerify` (certificate JSON), `FuzzCRL`, `FuzzKeyFile` — seeds do corpus comitados em `testdata/fuzz/`.
- X448 low-order no composite `ML-KEM-1024+X448` (espelha teste X25519 existente).
- Policy: `warn-allow`/`deny`/`min_signatures`/`--allow-unsigned` end-to-end.
- KAT: vetores de referência ML-KEM-768/ML-DSA-65 contra `circl` direto (garante que serialização pqc não diverge do esquema).

**Commit** — `test(pq): tamper matrix, fuzz seeds, KAT, policy e2e`

---

### Task 16: documentação

**Files:** `docs/pqcrypto.md` (novas seções: artefato, keystore v2, trust/CRL, xplic, compat legado), `docs/MANUAL_X-POLIO.md`, `CHANGELOG.md`. Regenerar PDFs conforme skill `docs-pdf-regen` se solicitado.

**Commit** — `docs: PQ security end-to-end no pqcrypto/manual/changelog`

---

**Ordem de execução:** 1→2→3 (keystore) → 4 (pqc v2) → 5→6→7 (trust) → 8→9→10 (artifact) → 11 (CLI loader) → 12 (encrypt) → 13 (cert/crl CLI) → 14 (manifest) → 15 (hardening) → 16 (docs).

**Verificação por fase:** `go build ./... && go test ./pkg/keystore ./pkg/trust ./pkg/artifact ./pkg/pqc ./cmd/advplc` — `./cmd/advplc` leva ~4min; rodar por fase, não por task.
