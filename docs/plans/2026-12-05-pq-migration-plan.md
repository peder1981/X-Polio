# PQ Natives + TLS Híbrido — Implementation Plan (X-Polio 5.1.0)

> **For the executor:** implement task-by-task, TDD, commit per task.

**Goal:** expor as primitivas `pkg/pqc` como natives X-Polio e TLS híbrido
(X25519MLKEM768) no `advplc serve`, destravando a migração PQ dos projetos.

**Architecture:** `pkg/vm/pqc_native.go` novo (registrado no bloco de
`natives.go`), cache de chaves destravadas por processo (o daemon é o
`advplc serve`), `webui.Server.ServeTLS` para o transporte.

**Design de referência:** `docs/plans/2026-12-05-pq-migration-design.md`.

**Decisões congeladas:**
- Key ref: `file:<uri>` ou nome simples → `~/.advpp/keys/<name>.private.json`
- Passphrase: env `<NOME>_PQ_PASS` (uppercase do nome) → fallback
  `ADVPP_PQ_PASS`; ausente + chave v2 = erro `keystore: passphrase ausente`
- Retornos: assinatura/envelope em **base64** (wire-safe para tokens/headers)
- Falha de verify = `.F.` (nunca erro de runtime — verify é hot path)
- Falha de sign/open/keygen = string vazia + mensagem via ConOut (mesma
  convenção fail-closed do runtime)

---

### Task 1: keystore — leitura única de material privado

`fileSigner.Sign` paga Argon2id **por chamada** (~1s). Para natives em hot
path precisamos destravar uma vez e reter em memória.

**Files:**
- Modify: `pkg/keystore/file.go` (após `openFileDecrypter`)
- Test: `pkg/keystore/file_test.go` (novo teste)

**Step 1 — teste falhando**

```go
func TestReadPrivateKeyMaterialV2(t *testing.T) {
    kp, _ := pqc.GenerateSignatureKeyPair("ML-DSA-65")
    path := filepath.Join(t.TempDir(), "k.private.json")
    WriteSigner(path, "sig", kp, []byte("pw"))
    got, err := ReadKeyPair("file:"+path, &OpenOptions{Passphrase: []byte("pw")})
    if err != nil || got.Algorithm != kp.Algorithm || !bytes.Equal(got.Private, kp.Private) {
        t.Fatalf("ReadKeyPair: %v", err)
    }
}
```

**Step 2 — implementar**

```go
// ReadKeyPair abre o key file (v1 ou v2) e devolve o KeyPair completo —
// material privado EM CLARO na memória do processo. Uso exclusivo de
// daemons/natives que assinam continuamente; o caller deve tratar o
// KeyPair como sensível (não serializar, não logar).
func ReadKeyPair(uri string, opts *OpenOptions) (*pqc.KeyPair, error)
```
Implementação: reusa `openFileSigner`, faz `s.privateKey()` uma vez,
monta `pqc.KeyPair{Algorithm, Public, Private}`.

**Step 3 — `go test ./pkg/keystore` → verde. Commit.**

---

### Task 2: natives `PQC*` (assinatura + envelope)

**Files:**
- Create: `pkg/vm/pqc_native.go`
- Create: `pkg/vm/pqc_native_test.go`
- Modify: `pkg/vm/natives.go` (registrar `v.registerPqcNatives(natives)`)

**API:**
```c
PQCKeyGen(cAlg, cNome)             -> .T./.F.   // grava ~/.advpp/keys/<nome>.{private,public}.json
PQCSign(cKeyRef, cPayload)         -> cSigB64 | ""
PQCVerify(cRef, cPayload, cSigB64) -> .T./.F.   // ref: public.json|private.json|cert JSON|file:uri
PQCSeal(cKemPubRef, cPlainB64)     -> cEnvJson | ""
PQCOpen(cKemKeyRef, cEnvJson)      -> cPlainB64 | ""
PQCPubFpr(cPubRef)                 -> cFingerprint | ""
```

**Cache:** `var pqKeys sync.Map` — `uri+passHash -> *pqc.KeyPair`; primeira
chamada destrava via `keystore.ReadKeyPair`, demais vão direto a
`pqc.Sign`/`pqc.Decapsulate` (~µs–ms). Verificações usam só material
público (sem cache necessário).

**Resolve refs:** nome simples → `~/.advpp/keys/`; `file:` URI → keystore;
JSON com `subject_key` (cert) → extrai alg+pub. Helpers privados
`pqResolveSigner/pqResolvePublic/pqResolveDecrypter`.

**Testes Go:** keygen→sign→verify roundtrip; verify rejeita payload
adulterado e sig truncada; seal/open roundtrip ML-KEM-768+X25519;
cert-ref verify extrai subject_key.

**Fixture `.prw`:** `tests/pqc_natives_test.prw` — keygen em tmp,
sign/verify, adulteração → .F., envelope roundtrip.

---

### Task 3: `advplc serve --tls-cert/--tls-key` (TLS híbrido)

**Files:**
- Modify: `pkg/webui/server.go` — `ServeTLS(addr, certFile, keyFile)`
- Modify: `cmd/advplc/main.go` — Options{tlsCert,tlsKey} + parse + call site em `serveFile`
- Modify: `pkg/rest/*.go` se existir listener próprio (verificar — REST monta em `srv.MountREST`, mesma porta → coberto)

**Implementação:**
```go
hs.X-PolioSConfig = &tls.Config{
    MinVersion:       tls.VersionX-PolioS13,
    CurvePreferences: []tls.CurveID{tls.X25519MLKEM768, tls.X25519, tls.P256},
}
return hs.ListenAndServeTLS(certFile, keyFile)
```
X25519MLKEM768 existe no stdlib Go ≥1.24 (go.mod está em 1.27).

**Teste:** `httptest`-level em `pkg/webui` (`NewUnstartedServer` + TLS) ou
teste de integração cmd-level: subir serve com cert Ed25519 gerado em teste
e `tls.Dial` conferindo `ConnectionState().X-PolioSUsedGroup == X25519MLKEM768`.

---

### Task 4: fix pendentes do review (TOCTOU + canonicalização)

**Files:**
- `cmd/advplc/cmd_crypto.go` `writeCryptoKey` — atomic write (tmp 0600 +
  rename) no lugar de open+chmod.
- `pkg/pqc/cert.go` — canonicalizar `issuer.Algorithm()` em
  IssueCertificate/IssueCertificateChain/IssueCertificateWithClaims.
- `pkg/pqc/sign.go` — renomear `containsExact` → `containsCanonical` (nome
  enganoso; EqualFold).

Testes existentes devem seguir verdes + teste novo para canon do issuer.

---

### Task 5: docs + fixture integração + gate

- `tests/pqc_natives_test.prw` roda no CI (padrão dos demais fixtures).
- `docs/pqcrypto.md` + `MANUAL_X-POLIO.md`: seção natives + flags TLS.
- Benchmark fixture: medir ms/op de sign/verify no smoke (orçamento:
  verify p99 < 2ms, sign < 5ms).
- `go build ./... && go test ./...` verde → merge + tag v5.1.0 (release
  skill) + deploy (skill x-polio-deploy).

---

## Verificação por task

| Task | Gate |
|---|---|
| 1 | `go test ./pkg/keystore` |
| 2 | `go test ./pkg/vm -run PQC` + `advplc run tests/pqc_natives_test.prw` |
| 3 | `go test ./pkg/webui` + dial com X25519MLKEM768 confirmado |
| 4 | `go test ./pkg/pqc ./cmd/advplc` |
| 5 | suite completa + CI |
