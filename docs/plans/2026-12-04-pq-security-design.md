# Design: Segurança Pós-Quântica end-to-end para aplicações X-Polio

**Data:** 2026-12-04
**Status:** design validado em sessão de brainstorming
**Base:** camada `pkg/pqc` + `advplc crypto` (commit `ce9b2f5`)

## Objetivo

Implementação mais robusta, segura e tecnológica possível de criptografia
pós-quântica para as aplicações **desenvolvidas, compiladas e executadas pelo
próprio X-Polio**. Escopo deliberadamente interno: sem interoperabilidade com
Aquele-Que-Não-Deve-Ser-Nomeado, `.aut` ou formato RPO legado. O objeto protegido é o artefato
compilado X-Polio (`.bytecode` e congêneres), sua distribuição e sua
execução.

Referências normativas das construções: RFC 9980 (pares composite
ML-DSA+EdDSA, ML-KEM+X25519/X448, SLH-DSA standalone), RFC 9794
(terminologia PQ/T), RFC 9958 (recomendações de engenharia). Formatos de
artefato continuam próprios e versionados — não são OpenPGP nem X.509.

## Decisões de escopo (validadas)

- Endurecer `pkg/pqc`/`advplc crypto` **e** integrar crypto ao pipeline
  completo do compilador (opção C do brainstorming).
- Superfícies: assinar artefato compilado, identidade/chave de compilação
  própria, assinar releases/distribuição, cifrar artefato para destino.
- Confiança: **híbrido** — raiz pinned em trust store local + cadeia de
  certificação + CRL assinada.
- Chave em repouso: **provider abstraction** (arquivo cifrado agora,
  PKCS#11/KMS depois).
- Loader: **fail-closed com escape hatch**, reconciliado com
  compatibilidade total do legado (ver política abaixo).

## 1. Arquitetura

Dependência unidirecional, de cima para baixo:

```
cmd/advplc (crypto|sign|verify|run|release|license)
        │
  pkg/artifact      pkg/trust         pkg/keystore
  (trailer,          (trust store,     (provider
   manifest,          cadeia, CRL)      Signer/Decrypter,
   política)                                  key file v2)
        └────────────────┴──────────────────┘
                         │
                    pkg/pqc   ← primitivas (API estável)
                         │
              cloudflare/circl + stdlib crypto
```

- `pkg/pqc` permanece camada de primitivas; só ganha funções novas
  (validação de cadeia, CRL), nunca muda semântica de artefato v1.
- `pkg/keystore`: interfaces `Signer`/`Decrypter`; backend v1 = key file
  JSON v2 cifrado (Argon2id → XChaCha20-Poly1305). A chave privada nunca
  sai do provider.
- `pkg/trust`: trust store JSON (fingerprints SHA3-256 de raízes +
  política), path validation de cadeia, parse de CRL assinada.
- `pkg/artifact`: trailer SIGBLOCK no artefato, ENCBLOCK de cifragem,
  manifest de release, checagem de política.
- Invariante global: todo formato novo carrega `version` + identificador
  explícito de algoritmo; sem fallback silencioso.

## 2. Formato do artefato

Container com trailer versionado; o payload compilado não muda de
posição:

```
[ payload compilado original ]
[ SIGBLOCK v1 ]
  uint8   sig_count           # N assinaturas (multi-sig K-de-N futuro)
  por sig: uint8 alg_id | uint16 sig_len | sig | cert_chain_len | cadeia
  uint64  payload_len
  uint8[32] payload_digest    # SHA3-256(payload) — checagem barata
  uint8   flags               # bit0: encrypted
[ "XPOLIOSIG\x01" magic, 8B ] # lido de trás pra frente; ausência = v0
```

- Digest verificado antes das assinaturas: distingue adulteração de
  autoria inválida.
- Cadeia viaja embutida como transporte; a raiz confiável sai apenas do
  trust store local.
- `flags.encrypted`: payload cifrado via `pqc.Seal`; o KEM ciphertext vai
  em `ENCBLOCK` imediatamente antes do SIGBLOCK.
- Manifest de release: `MANIFEST.xpsig.json` com `{version, release_id,
  files:[{path, sha3-256, size}], signatures:[…]}`.
- Sem sidecar `.sig`: arquivo único não se separa.

## 3. Keystore (provider abstraction)

```go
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
```

Key file JSON v2:

```json
{
  "version": 2, "kind": "signature-private",
  "algorithm": "ML-DSA-65+Ed25519",
  "public_key": "b64",
  "kdf": {"name":"argon2id","salt":"b64","time":3,"memory_mb":256,"threads":2},
  "secret": {"aead":"XCHACHA20-POLY1305","nonce":"b64","ciphertext":"b64"}
}
```

- Argon2id parametrizável por arquivo; wrap com XChaCha20-Poly1305.
- Passphrase via `--pass-env`, prompt sem echo ou `--pass-file` (0600);
  nunca argumento posicional.
- Segredo decifrado sob demanda e zerado após uso.
- Escrita atômica: tmp + rename + chmod 0600 + fsync.
- `advplc crypto key-migrate` converte v1 (plaintext) → v2.
- Providers futuros por scheme de URI: `file://`, `pkcs11://`, `kms-aws:`.

## 4. Trust (raiz pinned + cadeia + CRL)

Trust store (`--trust-store` ou `~/.config/xpolio/trust.json`):

```json
{"version":1,
 "roots":[{"fingerprint":"sha3-256:…","label":"xpolio-root-2026","not_after":"…"}],
 "policy":{"unsigned":"deny|warn-allow","revocation":"required|best-effort","min_signatures":1}}
```

- `ChainVerify`: folha → emissores até raiz pinned; cada elo verificado
  pelo pai; `subject_algorithm` ≠ `signature_algorithm` permitido entre
  elos (v2); comprimento máximo 3.
- CRL assinada: `{version, issuer_fingerprint, issued_at,
  revoked:[{fingerprint,reason}], signature}`; diretório `crl.d/`;
  `required` recusa emissor sem CRL válida.
- Erros tipados: `ErrUntrusted`, `ErrRevoked`, `ErrExpired`,
  `ErrBadChain`, `ErrUnsigned` — cada um com exit code e linha de
  auditoria.

## 5. Identidade de compilação e execução confiável

Certificado operacional v2 com claims de aplicação (substitui a ideia de
"licença de compilação"; nada de `.aut`):

```json
{"version":2,"issuer":"sha3-256:…","subject":"app:billing-service",
 "app_id":"billing-service",
 "build":{"compiler":"advplc 4.13.0","host":"build-01","commit":"a1b2c3"},
 "capabilities":["execute","db.write","net.http"],
 "not_before":"…","not_after":"…",
 "signature_algorithm":"ML-DSA-65+Ed25519","signature":"…"}
```

- A organização emite pela própria cadeia (raiz → emissor → folha de
  build); sem entidade externa.
- `advplc compile --sign --key file://build.key.json --identity
  app.xplic.json` embute o trailer; sem `--sign`, artefato sai v0.
- Runtime (VM/IDE) verifica antes de carregar: digest → assinatura →
  cadeia → CRL → janela.
- `capabilities` é metadata assinada em v1; enforcement de permissões em
  runtime fica para iteração seguinte.
- `advplc compile --encrypt-for deploy.kem.pub.json` produz artefato que
  só o ambiente de destino carrega.
- Dev: `--allow-unsigned` executa com banner auditável.

## 6. CLI e política do loader (com compatibilidade legada)

Novos subcomandos na gramática existente de `cmd_crypto.go`:

```bash
advplc crypto key-migrate --in v1.json --out v2.json --pass-env VAR
advplc crypto cert issue --key issuer.json --subject app:x --cap … \
  --subject-key leaf.pub.json --ttl 8760h --chain parent.cert.json --out app.xplic.json
advplc crypto crl issue --key root.json --revoke sha3-256:… --out crl.json

advplc compile app.prw --sign --key file://build.key.json --identity app.xplic.json --out app.bytecode
advplc compile app.prw --encrypt-for deploy.kem.pub.json --sign --key … --out app.bytecode
advplc verify app.bytecode --trust-store trust.json --crl-dir crl.d/
advplc run app.bytecode [--allow-unsigned]
advplc sign --in app.bytecode --key build.key.json        # carimba artefato legado

advplc release manifest --dir dist/ --out MANIFEST.json
advplc release sign MANIFEST.json --key release.key.json
advplc release verify MANIFEST.json --trust-store trust.json
```

Pipeline do loader (mesma lib para `verify` offline e `run`):

1. Lê 8 bytes finais: sem magic → artefato legado v0 → política
   `unsigned` do trust store.
2. Com magic: digest SHA3-256 → `ErrTampered` se divergir.
3. Cada assinatura: cadeia embutida → raiz pinned → `ChainVerify` → CRL →
   `Verify` conjuntiva.
4. `flags.encrypted` → exige `Decrypter` no runtime, senão `ErrEncrypted`.
5. Falha = erro tipado + exit code dedicado; nenhum código parcial
   executa.

### Regra de compatibilidade (sem downgrade)

- **Trailer ausente (todo legado)**: carrega com warning auditável
  (`unsigned: warn-allow`, default). O operador endurece para `deny`
  quando a frota estiver migrada.
- **Trailer presente**: sempre fail-closed; adulteração nunca "rebaixa"
  para o caminho legado.
- **Migração sem rebuild**: `advplc sign --in` carimba assinatura sobre o
  payload existente byte-a-byte.
- Keystore v1 continua legível; `key-migrate` converte.

## 7. Hardening e testes

Hardening:

- `defer zeroBytes` em todo segredo intermediário (seeds, shared secrets,
  chaves AEAD, material privado decifrado).
- Domain separation por contexto: `XPolio-Artifact-Sig-v1`,
  `XPolio-KeyWrap-v2`, `XPolio-CRL-v1`, `XPolio-CertChain-v2`.
- Parsers com bounds check antes de slice; tamanhos conferidos contra a
  tabela do esquema antes de `Unmarshal`.
- Erros tipados com `errors.Is`; CLI mapeia para mensagem + exit code.
- Primitivas só stdlib + `cloudflare/circl` (pinned em `go.mod`).

Matriz de testes (mantém a cobertura atual e expande):

| Já coberto (`pqc_test.go`) | Novos testes |
|---|---|
| Round-trips sig/KEM/envelope | Round-trip trailer + `sign --in` em artefato legado real |
| Adulteração (mensagem/envelope) | Tamper matrix por campo (digest, sig, cert, flags, magic) |
| Composite exige 2 componentes | Flip em componente trad e PQ do trailer separadamente |
| Rejeição X25519 baixa ordem | Idem X448 + chave baixa ordem no ENCBLOCK |
| Validade/expiração/adulteração de cert | Cadeia: elo quebrado, raiz não-pinned, CRL revoga folha/emissor |
| Tamanhos composite RFC 9980 | Tamanhos trailer/key v2/manifest + parser adversarial (fuzz) |

Adicionais: KAT contra vetores de referência do `circl` (ML-KEM/ML-DSA),
Go fuzz sobre parsers de trailer/cert/CRL/key file, teste de política
(unsigned warn-allow vs deny), teste de migração key v1→v2.

## Não-objetivos

- Interop com Aquele-Que-Não-Deve-Ser-Nomeado/`.aut`/formato RPO legado, OpenPGP, X.509.
- Forward secrecy de canal interativo (formato de artefatos, não
  protocolo).
- Enforcement de `capabilities` em runtime (v2 posterior).
- HSM/KMS concretos (interface preparada, implementação futura).
- Proteção contra comprometimento da máquina que opera a chave.
