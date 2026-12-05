# Segurança pós-quântica do X-Polio (referência)

Este documento é a referência da camada de segurança pós-quântica (PQ/T)
do `advplc`: primitivas criptográficas, armazenamento de chaves,
certificação, confiança, revogação e o trailer de assinatura/cifragem dos
artefatos compilados (`.bytecode` e congêneres).

> **Limite de interoperabilidade:** estes formatos são próprios do X-Polio.
> Não são pacotes OpenPGP, certificados X.509 ou uma implementação
> literal dos formatos de pacote do RFC 9980. O RFC é usado
> como referência de construção criptográfica e seleção de pares; a
> serialização X-Polio é explícita e versionada.

## Visão geral

### Modelo de ameaças

A camada cobre quatro classes de ataque sobre artefatos X-Polio:

| Ameaça | Defesa |
|---|---|
| Artefato adulterado em trânsito/armazenamento | digest SHA3-256 do payload no trailer + assinatura sobre o digest — `ErrTampered` |
| Autor falso (assinatura forjada ou chave desconhecida) | verificação criptográfica + cadeia de certificados ancorada em raiz pinned do trust store — `ErrBadSignature`/`ErrUntrusted` |
| Chave ou certificado revogado | CRL v1 assinada por emissor, consultada por `ChainVerify` — `ErrRevoked` |
| Downgrade (arrancar o trailer para parecer legado, strip de flags/ENCBLOCK) | fail-closed quando o magic está presente; assinatura vincula flags + ENCBLOCK via `contextDigest`; política `unsigned=deny` fecha a rota de escape |

Não cobre: comprometimento da máquina que opera a chave privada,
side-channels fora do modelo de software, nem forward secrecy de canal
interativo (é formato de artefatos, não protocolo — ver "Modelo de ameaça
e limites").

### Arquitetura em camadas

Dependência unidirecional, de cima para baixo:

```
cmd/advplc (crypto | sign | verify | encrypt | release | compile | exec)
        │
  pkg/artifact      pkg/trust         pkg/keystore
  (trailer,          (trust store,     (providers Signer/
   manifesto,        cadeia, CRL)       Decrypter, key file v2)
   política)
        └────────────────┴──────────────────┘
                         │
                    pkg/pqc   ← primitivas (API estável)
                         │
              cloudflare/circl v1.6.5 + stdlib crypto
```

- `pkg/pqc`: primitivas — assinaturas, KEMs, envelope AEAD, certificado.
- `pkg/keystore`: onde o material privado mora. A chave privada **nunca
  sai do provider**: `Signer.Sign` e `Decrypter.Decapsulate` executam a
  operação dentro dele.
- `pkg/trust`: política de confiança do verificador — raízes pinned por
  fingerprint, validação de cadeia e CRLs.
- `pkg/artifact`: container do artefato — trailer SIGBLOCK/ENCBLOCK,
  verificação fail-closed e manifesto de release.
- Invariante global: todo formato carrega `version` + identificador
  explícito de algoritmo; sem negociação implícita nem fallback
  silencioso.

### Algoritmos suportados

`advplc crypto list` imprime o inventário real:

- **Assinaturas puras:** Ed25519, Ed448, ML-DSA-44, ML-DSA-65, ML-DSA-87,
  SLH-DSA-SHA2-128s/128f/192s/192f/256s/256f e
  SLH-DSA-SHAKE-128s/128f/192s/192f/256s/256f.
- **Assinaturas composite PQ/T:** `ML-DSA-65+Ed25519`, `ML-DSA-87+Ed448`
  (pares EdDSA escolhidos pelo RFC 9980).
- **KEMs puros:** ML-KEM-512, ML-KEM-768, ML-KEM-1024, X-Wing (híbrido
  ML-KEM-768/X25519 já combinado pela construção),
  `HPKE_KEM_X25519_HKDF_SHA256`, `HPKE_KEM_X448_HKDF_SHA512`,
  `HPKE_KEM_P256_HKDF_SHA256`, `HPKE_KEM_P384_HKDF_SHA384`,
  `HPKE_KEM_P521_HKDF_SHA512`.
- **KEMs composite:** `ML-KEM-768+X25519`, `ML-KEM-1024+X448` (pares do
  RFC 9980).

Os níveis NIST aproximados seguem a tabela do RFC 9958: ML-KEM-512 e
ML-DSA-44 na categoria 1, ML-KEM-768 e ML-DSA-65 na categoria 3 e
ML-KEM-1024 e ML-DSA-87 na categoria 5. SLH-DSA é oferecido como
assinatura hash-based de pressupostos diferentes, com assinaturas muito
maiores e custo maior.

## Primitivas (`pkg/pqc`)

A camada não inventa primitive criptográfica: usa implementações do Go e
da biblioteca `github.com/cloudflare/circl` v1.6.5. A parte específica do
X-Polio é a composição, serialização, versionamento e interface
operacional. Não há negociação implícita: verificação e decifragem exigem
que o algoritmo esperado seja exatamente o do artefato.

### Assinaturas

Mesmo os algoritmos puros são usados dentro de um envelope de mensagem
próprio, com prehash domain-separated. Uma assinatura `Ed25519` produzida
pelo `advplc crypto` não deve ser apresentada a um verificador Ed25519
genérico como se fosse uma assinatura crua da mensagem original; o
verificador precisa reproduzir o prehash X-Polio ou usar este pacote.

No formato X-Polio:

- chave pública composite: `tradicional || ML-DSA`
- chave privada composite: `seed tradicional || seed ML-DSA`
- assinatura composite: `tradicional || ML-DSA`
- mensagem assinada: SHA3-512 com length-prefix de domínio
  (`XPolio-PQC-Signature-v1`), identificador do algoritmo e mensagem. Isso
  vale tanto para algoritmos puros quanto para composites. O digest de 512
  bits é usado porque o artefato X-Polio não possui o salto aleatório do
  pacote v6 do OpenPGP; assim a resistência a colisão do prehash não fica
  abaixo do nível almejado pelos parâmetros maiores

A verificação é conjuntiva: **os dois componentes precisam verificar**. Um
componente válido não compensa outro inválido.

### KEMs e cifragem (envelope)

Os KEMs composite X-Polio concatenam as partes públicas, privadas e
ciphertexts:

- chave pública: `ECDH público || ML-KEM público`
- chave privada: `ECDH privado || ML-KEM privado serializado CIRCL`
- ciphertext: `ECDH efêmero público || ML-KEM ciphertext`

O segredo final é SHA3-256 com length-prefix de:

1. domínio `XPolio-Composite-KEM-KDF-v1`
2. identificador do algoritmo
3. segredo ML-KEM
4. segredo ECDH
5. ciphertext ECDH (chave efêmera pública)
6. chave pública ECDH do destinatário

Isso segue o mesmo princípio do combinador do RFC 9980: a quebra de um
único componente não deve revelar o segredo composto, e o KDF fica
vinculado ao contexto/ciphertext. Implementações externas não devem
assumir interoperabilidade byte-a-byte com OpenPGP. Chaves ECDH de baixa
ordem (X25519/X448) são rejeitadas no decapsulamento.

`Seal` usa o shared secret do KEM para derivar uma chave SHA3-256
vinculada ao algoritmo e ao domínio `XPolio-PQC-Envelope-v1`. A mensagem é
cifrada com AES-256-GCM, nonce aleatório de 12 bytes. Como cada envelope
usa um shared secret novo vindo do KEM, nonce e chave não formam um par
persistente reutilizado. O AAD é SHA3-256 do domínio, algoritmo e
ciphertext KEM, impedindo transplante simples do corpo para outro
contexto.

Envelope JSON:

```json
{
  "version": 1,
  "algorithm": "X-Wing",
  "kem_ciphertext": "base64",
  "nonce": "base64",
  "ciphertext": "base64",
  "created_at": "RFC3339"
}
```

### Algoritmos deliberadamente excluídos

O registro CIRCL também contém Kyber pré-padronização, híbridos Kyber
antigos, Dilithium pré-ML-DSA, Ed25519-Dilithium, Ed448-Dilithium e
FrodoKEM. Eles não são expostos pelo `advplc crypto` porque esta camada
privilegia algoritmos padronizados ou construções explicitamente
versionadas. Algoritmos experimentais podem ser adicionados no futuro sob
nomes diferentes, sem reutilizar os identificadores atuais.

## Key file (v1 legado e v2 cifrado)

Um *key file* é o JSON que serializa uma chave do `advplc`. O `kind`
identifica o papel: `signature-private`, `signature-public`,
`kem-private` ou `kem-public`. Para assinaturas, `private_key` guarda
apenas a seed do esquema (o formato compacto também usado pelo RFC 9980
para ML-DSA); a chave operacional é derivada deterministicamente ao
assinar. Arquivos privados são gravados com permissão `0600` e escrita
atômica (tmp + fsync + rename + fsync do diretório). Chaves privadas não
devem ser copiadas para repositório, logs ou tickets.

### Key file v1 (legado)

```json
{
  "version": 1,
  "kind": "signature-private",
  "algorithm": "ML-DSA-65+Ed25519",
  "public_key": "base64",
  "private_key": "base64"
}
```

A `private_key` viaja em base64 **em claro** — a proteção depende apenas
de permissões de filesystem. O v1 continua legível (read-only) por todos
os comandos que abrem chaves via provider `file:`; para chaves novas use
o v2. É também o formato dos arquivos `--public-out` do `keygen` (chaves
públicas não são secretas).

### Key file v2

```json
{
  "version": 2,
  "kind": "signature-private",
  "algorithm": "ML-DSA-65+Ed25519",
  "public_key": "base64",
  "kdf": {
    "name": "argon2id",
    "salt": "base64",
    "time": 3,
    "memory_mb": 256,
    "threads": 2
  },
  "secret": {
    "aead": "XCHACHA20-POLY1305",
    "nonce": "base64",
    "ciphertext": "base64"
  }
}
```

- O material privado é cifrado com **XChaCha20-Poly1305** sob chave de 32
  bytes derivada da passphrase via **Argon2id** (RFC 9106).
- Os parâmetros do KDF são gravados no arquivo para permitir endurecimento
  futuro sem mudar o formato. Padrões de gravação: `time=3`,
  `memory_mb=256`, `threads=2`, salt de 16 bytes.
- **Caps anti-DoS na leitura** (os parâmetros vêm do arquivo e controlam
  alocação/CPU): `time` ∈ [1,10], `memory_mb` ∈ [1,4096], `threads` ≥ 1,
  salt ≥ 8 bytes, nonce de 24 bytes, arquivo inteiro ≤ 4 MiB.
- O AEAD usa `kind` + `algorithm` como AAD — adulterar esses campos no
  JSON invalida o ciphertext.
- O segredo é decifrado sob demanda dentro do provider (cada `Sign`/
  `Decapsulate` paga uma derivação Argon2id, ~1s nos parâmetros padrão —
  não é provider para operações em lote) e zerado após o uso; a
  passphrase é validada na abertura para falhar cedo.

### URIs de chave e passphrase

Os comandos que abrem chaves privadas recebem uma **URI** na flag `--key`
/`--decrypt-key`. O provider registrado hoje é `file:`:

- aceito: `file:path`, `file:///abs/path`, `file://localhost/path`
- rejeitado: `file://host/path` (authority que não `localhost` — não há
  transporte remoto) e URI sem scheme ou sem caminho
- o scheme é case-insensitive; um caminho simples sem `:` vira
  `file:<path>` automaticamente na CLI

Schemes futuros (`pkcs11://`, `kms-aws:`) entram pelo mesmo registro.

A passphrase **nunca** vem de argumento posicional:

- `--pass-env <var>`: nome de variável de ambiente com a passphrase
- `--pass-file <path>`: arquivo com a passphrase (recomendado `0600`)
- sem as duas e com stdin TTY: prompt sem eco
- sem TTY e sem flags: erro (`keystore.ErrNoPassphrase`)

`--pass-env` e `--pass-file` são mutuamente exclusivos. Configurar
passphrase para um key file v1 é erro — o arquivo não é cifrado e a
passphrase seria ignorada silenciosamente.

### Geração e migração

```bash
# geração — chave privada sai em v2 cifrado (passphrase pedida no TTY
# ou via --pass-env/--pass-file); --public-out é sempre v1
advplc crypto keygen --sig ML-DSA-65+Ed25519 \
  --private-out sig.private.json --public-out sig.public.json

advplc crypto keygen --kem X-Wing \
  --private-out kem.private.json --public-out kem.public.json \
  --pass-env XPLIC_KEY_PASS

# migração v1 → v2 (o v1 não é alterado; destino não pode existir
# e in != out — apague o v1 com segurança depois)
advplc crypto key-migrate --in sig.v1.json --out sig.private.json \
  --pass-env XPLIC_KEY_PASS
```

`--legacy-plaintext` no `keygen` grava a chave privada no formato v1 em
claro — **inseguro**, mantido só para scripts antigos; emite aviso no
stderr e é incompatível com `--pass-env`/`--pass-file`.

## Certificado v2 e identidade xplic

O certificado operacional é um JSON compacto assinado — deliberadamente
não-X.509 — que atesta a binding entre uma chave pública e um subject.

```json
{
  "version": 2,
  "id": "hex de 16 bytes aleatórios",
  "issuer": "sha3-256:…",
  "subject": "app:billing-service",
  "subject_algorithm": "ML-DSA-65+Ed25519",
  "subject_public_key": "base64",
  "app_id": "billing-service",
  "capabilities": ["execute", "db.write", "net.http"],
  "build": {"compiler": "advplc 4.13.0", "host": "build-01", "commit": "a1b2c3"},
  "not_before": "RFC3339",
  "not_after": "RFC3339",
  "signature_algorithm": "ML-DSA-65+Ed25519",
  "signature": "base64"
}
```

- `issuer` é o fingerprint canônico da chave do emissor
  (`sha3-256:` + 64 hex minúsculos sobre `alg‖pk` com length-prefix) — o
  mesmo formato das raízes do trust store e das entradas de CRL.
- `app_id`, `capabilities` e `build` são as **claims xplic** opcionais:
  quando presentes, entram no corpo canônico assinado. `capabilities` é
  metadata assinada — o enforcement de permissões em runtime é iteração
  posterior, fora do escopo atual.
- A assinatura cobre a serialização canônica dos campos sem `signature`
  nem `signature_algorithm` (este último é unsigned-by-design: a
  verificação o pina à chave do emissor antes de qualquer uso).
- Em v1, subject e emissor usavam o mesmo algoritmo; em **v2** o subject
  pode usar algoritmo diferente do emissor (elos cross-algorithm, para
  migração algoritmo-a-algoritmo). A janela de validade é `[not_before,
  not_after)` em RFC3339.

Emissão:

```bash
# raiz/self-signed: sem --issuer-cert, o subject usa o algoritmo do emissor
advplc crypto cert issue --key file:root.key.json \
  --subject 'xpolio-root-2026' --subject-key root.public.json \
  --ttl 87600h --out root.cert.json

# elo abaixo da raiz (subject pode usar outro algoritmo); o certificado
# do emissor é conferido contra a chave de --key
advplc crypto cert issue --key file:issuer.key.json \
  --subject 'app:billing-service' --subject-key leaf.public.json \
  --issuer-cert issuer.cert.json \
  --app-id billing-service --cap execute,db.write \
  --build '{"compiler":"advplc 4.13.0","host":"build-01","commit":"a1b2c3"}' \
  --ttl 8760h --out app.xplic.json --pass-env XPLIC_KEY_PASS
```

A **cadeia** embutida nos artefatos é um JSON array de certificados,
folha → raiz, com **no máximo 3 elos**. A raiz deve ser autoassinada e ter
o fingerprint de `issuer` ancorado no trust store do verificador — o
certificado da raiz viaja na cadeia só como transporte; a confiança vem
sempre do store local, nunca do artefato.

Os subcomandos históricos `crypto certify`/`crypto cert-verify` são a
interface v1: emitem certificado sem claims, exigem subject e emissor no
mesmo algoritmo e leem chave v1 em claro.

## Trust store

O trust store é a política de confiança do verificador — um JSON escrito
pelo operador (não há comando para gerá-lo) em
`~/.config/xpolio/trust.json` (resolução: `os.UserConfigDir` +
`xpolio/trust.json`, com fallback para `~/.config`), ou no caminho dado
por `--trust-store`.

```json
{
  "version": 1,
  "roots": [
    {
      "fingerprint": "sha3-256:<64 hex minúsculos>",
      "label": "xpolio-root-2026",
      "not_after": "2030-01-01T00:00:00Z"
    }
  ],
  "policy": {
    "unsigned": "warn-allow",
    "revocation": "best-effort",
    "min_signatures": 1
  }
}
```

- `roots[].fingerprint`: formato canônico `sha3-256:` + 64 hex
  **minúsculos** (maiúsculas são rejeitadas, não normalizadas — o match é
  exato). `not_after` em RFC3339 limita a vigência da raiz; vazio
  significa raiz sem expiração (aceito para laboratório; produção deve
  carregar prazo).
- `policy.unsigned`: `warn-allow` (artefato sem trailer é aceito com
  aviso) ou `deny` (rejeitado).
- `policy.revocation`: `best-effort` (tolera ausência de CRL) ou
  `required` (cada elo da cadeia precisa de CRL verificada do seu emissor
  — elo sem CRL aplicável falha com `ErrCRLMissing`).
- `policy.min_signatures`: número mínimo de **signatários distintos**
  (por fingerprint) exigido no artefato/manifesto; ≥ 1.
- O objeto `policy` ausente ou `null` herda os defaults inteiros;
  presente, é explícito e todos os campos devem ser válidos — não há
  mescla parcial. Campos JSON desconhecidos são erro (um typo como
  `"polici"` não pode derrubar a política para o default permissivo).
- **Arquivo ausente** carrega a política padrão: `unsigned=warn-allow`,
  `revocation=best-effort`, `min_signatures=1` e **nenhuma raiz
  confiável** — artefatos assinados falham com `ErrUntrusted` até que ao
  menos uma raiz seja pinned.
- Tamanho máximo: 1 MiB. O arquivo é validado inteiro na carga.

## CRL v1

A CRL é a lista de revogação assinada, emitida pela mesma chave que emite
os certificados da cadeia:

```json
{
  "version": 1,
  "issuer_fingerprint": "sha3-256:…",
  "issued_at": "RFC3339",
  "revoked": [
    {"fingerprint": "sha3-256:…", "reason": "revoked"}
  ],
  "signature": "base64"
}
```

```bash
advplc crypto crl issue --key file:issuer.key.json \
  --issuer-cert issuer.cert.json \
  --revoke 'sha3-256:fp1,sha3-256:fp2' \
  --reason 'key-compromise' --out crl.d/issuer.crl.json \
  --pass-env XPLIC_KEY_PASS
```

- O `--issuer-cert` (o certificado do emissor como subject) é conferido
  contra a chave de `--key` — uma CRL assinada pela chave errada não
  cobriria nenhuma cadeia.
- A assinatura cobre a serialização canônica do corpo sob o domínio
  `XPolio-CRL-v1`.
- **Revogação é por chave, com escopo global**: o fingerprint de subject
  de cada elo (raiz incluída — revogar a raiz equivale a *distrust*) é
  consultado em todas as CRLs verificadas, independente de qual emissor a
  emitiu.
- Só CRLs **verificadas** falam: a assinatura é conferida com a chave do
  emissor do elo correspondente; CRL de emissor fora da cadeia é ignorada
  (não há chave para verificá-la), e CRL aplicável adulterada falha com
  `ErrInvalidCRL` **em qualquer política** — `best-effort` tolera
  ausência de CRL, nunca CRL adulterada.
- Layout esperado em disco: um diretório `crl.d/` com `*.json`, passado
  por `--crl-dir`. Diretório ausente é lista vazia (a política decide se
  isso falha); arquivo `*.json` malformado aborta a verificação; nomes
  não-`.json` e subdiretórios são ignorados. Tamanho máximo por CRL:
  1 MiB.

## Artefato assinado e cifrado

O artefato compilado é um container: o payload compilado seguido de um
trailer binário versionado. O payload não muda de posição — artefatos
legados sem trailer continuam legíveis.

### Layout do trailer

Todos os inteiros são little-endian. O parser ancora no magic do EOF e
caminha de trás para frente:

```
[ payload ] [ ENCBLOCK? ] [ SIGBLOCK ] [ "XPOLIOSIG\x01" — 10 bytes ]

SIGBLOCK v1:
  uint32    sigblock_len        # tamanho total do SIGBLOCK, incl. este campo
  uint8     flags               # bit0: encrypted; bit7: requires_sig
  uint8[32] payload_digest      # SHA3-256(payload)
  uint64    payload_len
  uint8     sig_count           # >= 1; 0 só com flags.encrypted
                               # (artefato cifrado aguardando assinatura)
  por assinatura:
    uint8   alg_id_len | alg_id bytes     # ex. "ML-DSA-65+Ed25519"
    uint32  sig_len    | sig bytes
    uint32  chain_len  | chain_json       # []Certificate, folha→raiz

ENCBLOCK (só se flags.encrypted, imediatamente antes do SIGBLOCK):
  uint32    encblock_len
  uint8     kem_alg_len | kem_alg bytes
  uint32    envelope_len | envelope_json  # EncryptionEnvelope com o
               # ciphertext detacado ("") — o corpo AEAD é o próprio payload
```

Cada assinatura cobre
`lp(domínio "XPolio-Artifact-Sig-v1") ‖ lp(algoritmo) ‖ payload_digest ‖
contextDigest`, onde `contextDigest` é o SHA3-256 dos flags efetivos
concatenados aos bytes canônicos do ENCBLOCK. Consequência: strip do
ENCBLOCK ou virada de flag num artefato assinado diverge o contexto e
invalida a assinatura (`ErrBadSignature`).

### Assinar: `advplc sign` e `compile --sign`

```bash
advplc sign --in app.bytecode --key file:build.key.json \
  --chain certs.json [--append] [--require-sig] \
  [--pass-env VAR | --pass-file F]

advplc compile app.prw -o app.bytecode \
  --sign --key file:build.key.json --chain certs.json [--require-sig]
```

- `sign` carimba o trailer sobre o payload existente **byte-a-byte** —
  migração de artefato legado sem rebuild. Re-assinar artefato já
  assinado exige `--append` (multi-sig); sem ela, `ErrAlreadySigned`.
- `--chain` embute a cadeia do signatário (JSON array, folha→raiz); a
  folha é conferida contra a chave de `--key`. Assinar sem cadeia é
  permitido, mas o verify exige cadeia — assinatura sem cadeia falha com
  `ErrUntrusted`.
- `--require-sig` liga o bit `requires_sig`: marca o artefato como
  exigindo assinatura válida na política do loader.
- `compile --sign` resolve signer e cadeia **antes** de compilar —
  chave/URI/cadeia/passphrase erradas falham cedo, sem deixar um
  `.bytecode` não-assinado no disco.

### Cifrar: `advplc encrypt` e `compile --encrypt-for`

```bash
advplc encrypt --in app.bytecode --key deploy.kem.pub.json

advplc compile app.prw -o app.bytecode \
  --encrypt-for deploy.kem.pub.json \
  --sign --key file:build.key.json --chain certs.json
```

- `--key` do `encrypt` é o arquivo de **chave pública KEM** (o
  `--public-out` de `crypto keygen --kem`); um `kem-private` também é
  aceito — só a parte pública é usada. É caminho de arquivo, não URI.
- A composição é **encrypt-then-sign**: cifrar troca o payload por
  ciphertext e grava o ENCBLOCK; a assinatura posterior cobre o digest do
  ciphertext — verificável sem decifrar. `Encrypt` rejeita artefato já
  cifrado (`ErrEncrypted`) e já assinado (`ErrAlreadySigned` — cifrar
  mudaria o digest e mataria a assinatura).
- O corpo AEAD detacado é a região de payload; `kem_ciphertext`, nonce e
  metadados ficam no ENCBLOCK e são vinculados à assinatura pelo
  `contextDigest`.

### Verificar: `advplc verify` e `advplc exec`

```bash
advplc verify app.bytecode \
  [--trust-store trust.json] [--crl-dir crl.d/] [--quiet]

advplc exec app.bytecode \
  [--trust-store trust.json] [--crl-dir crl.d/] \
  [--allow-unsigned] [--decrypt-key file:deploy.kem.json \
   --pass-env XPLIC_KEY_PASS]
```

Pipeline da verificação (curto-circuito no primeiro erro; em qualquer
falha, nenhum payload parcial é devolvido):

1. Lê os bytes finais: sem magic → artefato legado v0 → política
   `unsigned` do trust store. Magic truncado (sufixo de 4+ bytes do
   prefixo do magic) → `ErrMalformed`.
2. Digest SHA3-256 do payload conferido antes das assinaturas —
   divergência é `ErrTampered` (adulteração, não autoria inválida).
3. Cada `SigEntry`: cadeia obrigatória (vazia → `ErrUntrusted`);
   algoritmo da entrada deve casar o `subject_algorithm` da folha;
   assinatura verificada com a chave da folha → `ErrBadSignature`; cadeia
   → `trust.ChainVerify` (raiz pinned + autoassinada, janela de
   validade, revogação). Política conjuntiva: **todas** as assinaturas
   devem verificar.
4. `min_signatures` conta signatários **distintos** por fingerprint —
   N entradas da mesma chave não satisfazem quorum N.
5. `flags.encrypted` é checado **depois** das assinaturas (autenticidade
   antes de decifragem): set → `ErrEncrypted`; o `exec` segue então para
   a decifragem via `--decrypt-key` e o algoritmo do decrypter deve casar
   exatamente o `kem_alg` do ENCBLOCK (`ErrAlgorithmMismatch`).

`exec` aplica a mesma política no carregamento: `--allow-unsigned` é o
escape hatch explícito que aceita artefato sem assinatura mesmo sob
`unsigned=deny` (sem a flag, vale a política do store — `warn-allow` por
padrão). `advplc run` compila o fonte em memória e não passa por arquivo —
a política de artefato não se aplica a ele.

## Manifesto de release

O manifesto cobre um diretório de distribuição inteiro: `MANIFEST.xpsig.json`
é um JSON standalone (diferente do trailer, não vai embutido nos
arquivos) com hash SHA3-256 + tamanho por arquivo e assinaturas
acumuláveis.

```json
{
  "version": 1,
  "release_id": "v1.2.3",
  "created_at": "RFC3339",
  "files": [
    {"path": "app.bytecode", "sha3_256": "<64 hex>", "size": 12345}
  ],
  "signatures": [
    {"algorithm": "…", "fingerprint": "sha3-256:…",
     "signature": "base64", "chain": [ … ]}
  ]
}
```

```bash
advplc release manifest --dir dist/ --release-id v1.2.3 \
  [--out MANIFEST.xpsig.json] [--exclude "*.sig,*.tmp"]

advplc release sign --in dist/MANIFEST.xpsig.json \
  --key file:release.key.json --chain certs.json [--pass-env VAR]

advplc release verify --manifest dist/MANIFEST.xpsig.json [--dir dist/] \
  [--trust-store trust.json] [--crl-dir crl.d/] [--quiet]
```

- `manifest` varre o diretório recursivamente: paths relativos com `/`,
  ordem lexicográfica, arquivos regulares apenas (symlinks, diretórios e
  o próprio manifesto são ignorados). `--exclude` aceita padrões
  `path.Match`: com `/` casam o path relativo inteiro, sem `/` casam o
  basename em qualquer nível. `--out` default: `<dir>/MANIFEST.xpsig.json`.
- `sign` adiciona uma assinatura (multi-sig natural) sobre o digest do
  manifesto inteiro sem as assinaturas — mexer em `release_id`,
  `created_at` ou qualquer entrada de `files` depois de assinar invalida
  todas as assinaturas existentes.
- `verify` re-hasheia cada arquivo do diretório contra o manifesto
  (arquivo divergente ou ausente → `ErrManifestMismatch`, exit 2) e
  verifica as assinaturas com a mesma política do trailer (cadeia → raiz
  pinned → CRL → `min_signatures` por fingerprint distinto). Arquivo
  **extra** no diretório é não-fatal: avisado no stderr, exit 0 — o
  manifesto cobre presença, não exclusividade.
- Manifesto sem assinaturas é só-integridade: aplica a política
  `unsigned` do trust store, como o artefato sem trailer.

## Compatibilidade com artefatos legados

- **Sem trailer (todo legado)**: o artefato é v0 e segue a política
  `unsigned` do trust store — `warn-allow` (default) carrega com aviso
  auditável no stderr; `deny` rejeita. O operador endurece para `deny`
  quando a frota estiver migrada.
- **Trailer presente**: sempre fail-closed — adulteração nunca "rebaixa"
  para o caminho legado, e a política `unsigned` não se aplica.
- **Migração sem rebuild**: `advplc sign --in app.bytecode` carimba a
  assinatura sobre o payload existente byte-a-byte.
- **Limitação documentada**: bytes acrescentados **após** o magic do EOF
  fazem o arquivo deixar de terminar com o magic — ele volta a ser
  classificado como v0 (sem trailer) e cai na política `unsigned`. O
  trailer em si não pode ser adulterado ou arrancado parcialmente (magic
  truncado vira `ErrMalformed`), mas "embrulhar" o artefato assinado num
  payload maior apaga a classificação. Mitigação: use `unsigned=deny` ao
  migrar a frota, fechando a rota de escape.
- **Key files v1** continuam legíveis; `crypto key-migrate` converte para
  v2. Os subcomandos históricos de `crypto` (`sign`, `verify`, `seal`,
  `open`, `certify`, `cert-verify`) leem apenas v1 — para chaves v2 use
  `advplc sign`, `crypto cert issue`, `crypto crl issue` ou
  `exec --decrypt-key`, que abrem a chave pela URI do provider.

## Erros tipados e exit codes

Erros sentinela (use `errors.Is` sobre o erro propagado):

| Sentinela | Significado |
|---|---|
| `artifact.ErrUnsigned` | artefato/manifesto sem trailer/assinaturas — classificação ou rejeição da política |
| `artifact.ErrMalformed` | trailer malformado: magic truncado, offsets fora dos limites, JSON de cadeia/envelope inválido |
| `artifact.ErrTampered` | digest SHA3-256 do payload não confere com o trailer |
| `artifact.ErrBadSignature` | assinatura criptograficamente inválida (inclui strip de ENCBLOCK/flags e fingerprint declarado divergente) |
| `artifact.ErrInsufficientSigs` | signatários distintos abaixo de `policy.min_signatures` |
| `artifact.ErrAlreadySigned` | re-assinatura sem `--append`; cifragem de artefato assinado |
| `artifact.ErrEncrypted` | artefato cifrado sem decrypter configurado |
| `artifact.ErrAlgorithmMismatch` | algoritmo do decrypter difere do `kem_alg` do ENCBLOCK |
| `artifact.ErrManifestMismatch` | arquivo do release diverge do manifesto ou está ausente |
| `trust.ErrUntrusted` | raiz fora do trust store / assinatura sem cadeia |
| `trust.ErrBadChain` | cadeia malformada: elo fora de [1,3], chave ilegível, elo não verifica, raiz não autoassinada |
| `trust.ErrExpired` | elo fora da janela `[not_before, not_after)` |
| `trust.ErrRevoked` | fingerprint de subject presente em CRL verificada |
| `trust.ErrCRLMissing` | `revocation=required` sem CRL verificada do emissor de algum elo |
| `trust.ErrInvalidCRL` | CRL aplicável com estrutura/assinatura inválida |
| `keystore.ErrNoPassphrase` | key file v2 sem passphrase resolvida (prompt TTY/--pass-env/--pass-file) |

`advplc verify` e `advplc release verify` mapeiam os erros para um
contrato de exit codes estável para CI (**não renumerar**):

| Exit | Condição |
|---|---|
| 0 | verificação OK — assinado válido, ou sem assinatura aceito por `warn-allow` (aviso no stderr) |
| 1 | erro genérico: uso inválido, I/O, trust store/CRL ilegível, `ErrMalformed`, `ErrBadChain`, `ErrInvalidCRL`, `ErrCRLMissing` |
| 2 | adulterado — `ErrTampered` ou `ErrManifestMismatch` |
| 3 | assinatura inválida — `ErrBadSignature` |
| 4 | não confiável — `ErrUntrusted` |
| 5 | revogado — `ErrRevoked` |
| 6 | fora da janela de validade — `ErrExpired` |
| 7 | sem assinatura rejeitado pela política — `ErrUnsigned` |
| 8 | assinaturas insuficientes — `ErrInsufficientSigs` |
| 9 | cifrado sem decrypter — `ErrEncrypted` (só `verify`; `exec` decifra via `--decrypt-key`) |

`advplc sign`, `encrypt`, `compile --sign`, `release manifest` e
`release sign` saem sempre 0/1 — falha de assinatura não tem semântica
de diagnóstico tão rica quanto verify.

## Modelo de ameaça e limites

- Protege integridade/autenticidade de artefatos assinados e
  confidencialidade de artefatos cifrados quando as chaves privadas
  permanecem secretas.
- Composite PQ/T reduz o risco de migração e o risco "harvest now,
  decrypt later": o artefato continua protegido enquanto pelo menos um
  dos componentes, tradicional ou PQ, permanecer seguro.
- Conforme a recomendação do RFC 9958, uma chave composite deve ser usada
  somente como chave composite completa. Não separe os componentes
  Ed25519, Ed448, X25519, X448 ou ML-DSA/ML-KEM para uso individual em
  outro protocolo; isso abre espaço para ataques cross-protocol e
  stripping de componente.
- Não protege contra comprometimento da máquina que opera a chave privada
  nem contra side-channels físicos/temporais fora do modelo de software
  em memória.
- Não implementa forward secrecy de protocolo interativo: envelopes são
  cifrados para uma chave KEM estática do destinatário.
- `capabilities` do certificado v2 é metadata assinada; enforcement de
  permissões em runtime é iteração posterior.
- O parser do trailer verifica formato e digest; a autenticidade vem
  exclusivamente da verificação de assinaturas — um SIGBLOCK forjado pode
  sequestrar o parse, mas nunca passa no verify criptográfico.
- Não substitui TLS/HPKE em canais interativos; é um formato de artefatos.
- Não emula nem contorna autenticação/autorização proprietária de terceiros.
- A passagem segura da passphrase (`--pass-env`, `--pass-file` 0600,
  prompt TTY) é responsabilidade do operador — nunca use argumento
  posicional, que vaza em `ps` e histórico de shell.

## Operação recomendada

1. Para novos artefatos de assinatura, preferir `ML-DSA-65+Ed25519`.
2. Para cifragem, preferir `X-Wing` quando o destino aceitar a construção
   já combinada; usar `ML-KEM-768+X25519` quando for importante expor os
   dois componentes explicitamente.
3. Preferir parâmetros de segurança maiores (`ML-DSA-87+Ed448`,
   `ML-KEM-1024+X448`) quando o custo de tamanho/tempo for aceitável.
4. Guardar chaves privadas no formato v2 (permissão `0600`), idealmente
   fora do repositório e com backup controlado; migrar os v1 existentes
   com `crypto key-migrate`.
5. Registrar fingerprints `sha3-256:` de chaves públicas ao distribuí-las
   por canais separados, e piná-los como `roots` do trust store.
6. Emitir certificados e CRLs pela própria cadeia da organização
   (raiz → emissor → folha de build, máx. 3 elos) e distribuir as CRLs em
   `crl.d/` junto ao artefato.
7. Endurecer `policy.unsigned` para `deny` quando a frota estiver
   migrada — fecha a rota de downgrade para v0.
8. Ordem de produção do artefato: `compile` → `encrypt` → `sign`
   (encrypt-then-sign); para releases de diretório, `release manifest` →
   `release sign` → `release verify` no destino.

## Natives X-Polio (`PQC*`)

O runtime expõe as primitivas de `pkg/pqc` diretamente ao código `.prw` —
mesmo formato de chave v2 e certificado v2 do `advplc crypto`, sem spawn
de processo no hot path:

```c
// ~/.advpp/keys/<nome>.{private,public}.json  — privada sempre v2 cifrada.
// A passphrase vem de <NOME>_PQ_PASS ou ADVPP_PQ_PASS (ambiente); sem ela
// o keygen falha com .F.. A chave privada é destravada UMA vez e retida
// em memória do processo (keystore.ReadKeyPair) — custo de Argon2id só
// no primeiro uso, zero por chamada seguinte.
PQCKeyGen("ML-DSA-65", "geban-svc")          // kind "sig" (default)
PQCKeyGen("X25519+ML-KEM-768", "gescon-kem", "kem")

cSig  := PQCSign("geban-svc", cPayload)      // -> base64 | "" em falha
lOk   := PQCVerify("geban-svc", cPayload, cSig)   // nome de chave pública
lOk   := PQCVerify(cCertJson, cPayload, cSig)     // ou certificado v2 inline

cEnv   := PQCSeal("gescon-kem", cB64Plain)   // envelope KEM+AES-256-GCM
cPlain := PQCOpen("gescon-kem", cEnv)

cFpr := PQCPubFpr("geban-svc")               // sha3-256 da chave pública
```

`cPubOuCertRef` aceita nome de chave em `~/.advpp/keys/`, caminho
`file:` ou o JSON do certificado v2 inline. Falhas retornam `""`/`.F.`
(nunca disparam erro de runtime) — o código X-Polio decide o que fazer.

## TLS híbrido no `advplc serve`

```bash
advplc serve app.prw --tls-cert server.crt --tls-key server.key
```

Servidor HTTPS com TLS 1.3; o handshake negocia `X25519MLKEM768` (KEM
híbrido pós-quântico do Go 1.24+) com fallback `X25519`/`P256`. O
certificado continua X.509 clássico — a resistência quântica está no KEM
do handshake; assinatura PQ de verdade fica na camada de aplicação
(tokens/requests assinados com `PQCSign`), alinhado ao CNSA-2. As duas
flags são obrigatórias juntas; sem elas, HTTP puro em localhost como
antes.

## Referências

- FIPS 203 — *Module-Lattice-Based Key-Encapsulation Mechanism Standard*
  (ML-KEM)
- FIPS 204 — *Module-Lattice-Based Digital Signature Standard* (ML-DSA)
- FIPS 205 — *Stateless Hash-Based Digital Signature Standard* (SLH-DSA)
- RFC 8032 — *Edwards-Curve Digital Signature Algorithm (EdDSA)*
  (Ed25519/Ed448)
- RFC 9106 — *Argon2 Memory-Hard Function for Password Hashing*
- RFC 9794 — *Terminology for Post-Quantum/Traditional Hybrid Schemes*
- RFC 9958 — recomendações de engenharia para uso de esquemas PQ/T
  (níveis de segurança e uso de chaves composite)
- RFC 9980 — *PQ/T Hybrid Composite Signatures and KEMs for OpenPGP*
  (seleção de pares composite e combinadores — inspiração de construção,
  sem interoperabilidade de formato)
- RFC 9180 — HPKE (esquemas KEM `HPKE_KEM_*` expostos pela camada)
- `github.com/cloudflare/circl` v1.6.5 — implementações das primitivas
