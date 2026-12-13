# Algoritmos de Segurança Pós-Quântica do Compilador X-Polio

> Referência técnica dos algoritmos criptográficos implementados na stack de segurança end-to-end do compilador X-Polio — assinaturas, KEMs, KDFs, AEADs, certificados, trust store, CRL e trailer de artefato — com parâmetros, tamanhos, construções e demonstrações reais de uso.

## 1. Introdução

Este documento apresenta e demonstra **todos os algoritmos criptográficos**
implementados na camada de segurança pós-quântica do compilador X-Polio
(pacotes `pkg/pqc`, `pkg/keystore`, `pkg/trust` e `pkg/artifact`, expostos
pelo CLI `advplc`, pelo runtime X-Polio (natives `PQC*`) e pelo
transporte TLS do `advplc serve`). Para cada algoritmo são dados: a base matemática, o
fluxo de funcionamento, os parâmetros exatos utilizados, os tamanhos dos
artefatos produzidos, o nível de segurança NIST e um exemplo real de uso.

A stack cobre quatro problemas:

1. **Autenticidade** — quem compilou/assinou este artefato? (assinaturas)
2. **Confidencialidade** — só o destino correto carrega o artefato. (KEM + AEAD)
3. **Confiança** — a chave do signatário é válida e não foi revogada?
   (certificados, trust store, CRL)
4. **Custódia** — a chave privada não vaza nem em repouso. (key file v2)

### 1.1 Por que pós-quântico

O algoritmo de **Shor** (1994), executado num computador quântico com qubits
lógicos suficientes, resolve em tempo polinomial os dois problemas que
sustentam toda a criptografia de chave pública clássica:

- **fatoração** de inteiros → quebra RSA;
- **logaritmo discreto** em curvas elípticas → quebra ECDH, ECDSA, EdDSA.

O algoritmo de **Grover** apenas reduz à metade a segurança de chaves
simétricas e hashes — se resolve dobrando o tamanho (AES-256 permanece
seguro). A ameaça prática já existe hoje via **harvest now, decrypt later**:
um adversário pode armazenar artefatos cifrados capturados agora e decifrá-los
quando o hardware quântico existir.

A resposta da indústria foram os padrões NIST PQC, finalizados em 2024:
**FIPS 203 (ML-KEM)**, **FIPS 204 (ML-DSA)** e **FIPS 205 (SLH-DSA)** —
todos baseados em problemas matemáticos sem solução quântica conhecida
eficiente (reticulados e funções hash).

### 1.2 Estratégia híbrida (composite PQ/T)

Nenhum algoritmo pós-quântico tem ainda décadas de criptanálise pública como
a curva 25519. Por isso o X-Polio implementa o padrão **composite** —
combinar um algoritmo pós-quântico com um tradicional de modo que a
segurança exija que **ambos** se mantenham íntegros:

- se o PQ cair (criptanálise futura), o tradicional ainda protege contra
  adversários clássicos;
- se o tradicional cair (Shor), o PQ protege contra adversários quânticos.

A composição segue a terminologia do RFC 9794, os pares recomendados pelo
RFC 9980 e as recomendações de engenharia do RFC 9958.

---

## 2. Assinaturas digitais

Interface comum em `pkg/pqc/sign.go`: todo algoritmo declara tamanho de seed
(privada), chave pública e assinatura; todo sign verifica **tamanhos
exatos** antes de operar — não há fallback silencioso. Todas as assinaturas
passam pelo **prehash com separação de domínio**:

```
msg' = lp64be("XPolio-PQC-Signature-v1") || lp64be(algorithm) || SHA3-512(msg)
```

(`lp64be` = length-prefix big-endian de 8 bytes.) Isso garante que uma
assinatura produzida num contexto jamais é válida em outro.

### 2.1 Ed25519 (RFC 8032)

**Base matemática.** Curva elíptica `edwards25519` — curva de Edwards
retorcida birracionalmente equivalente à Montgomery Curve25519:
`−x² + y² = 1 + d·x²y²` sobre o corpo primo `p = 2²⁵⁵ − 19`. A segurança
repousa no problema do **logaritmo discreto em curva elíptica** (ECDLP).

**Funcionamento (EdDSA).**

1. `keygen`: seed de 32 bytes → `h = SHA-512(seed)`; a metade esquerda com
   clamping é o escalar privado `a`; a pública é `A = a·B`.
2. `sign`: nonce determinístico `r = H(h_dir || msg)` (sem RNG — imune a
   falha de aleatoriedade como a que quebrou o ECDSA da PS3);
   `R = r·B`; `k = H(R || A || msg)`; `S = (r + k·a) mod L`;
   assinatura = `R || S`.
3. `verify`: checa `S·B == R + k·A` — equação de verificação de Schnorr
   sobre o grupo da curva.

**Parâmetros/tamanhos:** seed 32 B · pub 32 B · sig 64 B · ~128 bits de
segurança clássica · **0 bits contra Shor**.

**Uso no X-Polio:** componente tradicional do composite
`ML-DSA-65+Ed25519` (o padrão recomendado para assinatura de artefatos).

### 2.2 Ed448 (RFC 8032)

**Base matemática.** Curva `edwards448` ("Goldilocks"), primo
`p = 2⁴⁴⁸ − 2²²⁴ − 1`, desenhada para ~224 bits de segurança. Mesma
construção EdDSA, mas com hash **SHAKE256** (saída 114 bytes) em vez de
SHA-512 e domínio `SigEd448` com contexto (ctx vazio no X-Polio).

**Parâmetros/tamanhos:** seed 57 B · pub 57 B · sig 114 B · ~224 bits
clássicos · **0 bits contra Shor**.

**Uso no X-Polio:** componente tradicional do composite
`ML-DSA-87+Ed448` (nível NIST 5, para raízes de confiança de vida longa).

### 2.3 ML-DSA — Module-Lattice Digital Signature (FIPS 204)

**Base matemática.** O antigo CRYSTALS-Dilithium, padronizado pelo NIST.
Segurança baseada na dificuldade de **Module-LWE** (Learning With Errors
sobre módulos de reticulados): dado `(A, t = A·s₁ + s₂)` com `s₁,s₂` de
coeficientes pequenos, recuperar `s₁` é tão difícil quanto resolver os
piores casos de problemas de reticulados (SVP/CVP) — para os quais não se
conhece algoritmo quântico subexponencial. Opera no anel
`Rq = Zq[X]/(X²⁵⁶ + 1)` com `q = 8380417` e aritmética NTT.

**Funcionamento** (Fiat–Shamir com abortos — cada assinatura é uma prova de
conhecimento-zero de `s₁,s₂`):

1. `keygen`: seed 32 B → expande `A` (matriz k×l de polinômios via XOF),
   amostra `s₁,s₂` pequenos, `t = A·s₁ + s₂`; pub = `ρ || t₁` (parte alta
   de t), priv = `ρ || K || tr || s₁ || s₂ || t₀`.
2. `sign`: compromisso `w = A·y` (y aleatório de `γ1`), desafio
   `c = H(μ || w₁)`, resposta `z = y + c·s₁` — **rejeita e reamostra** se
   z sair do envelope (impede vazamento da chave); a assinatura leva
   `c`, `z` e hints de reconstrução `h`.
3. `verify`: reconstrói `w'` de `z` e `h` usando só a chave pública e
   confere `c == H(μ || w')`.

**Parâmetros implementados:**

| Variante | Nível NIST | (k, l) | η | β | γ1 | γ2 | ω | pk | sk | sig |
|---|---|---|---|---|---|---|---|---|---|---|
| ML-DSA-44 | 2 | (4, 4) | 2 | 78 | 2¹⁷ | (q−1)/88 | 80 | 1.312 B | 2.560 B | 2.420 B |
| ML-DSA-65 | 3 | (6, 5) | 4 | 196 | 2¹⁹ | (q−1)/32 | 55 | 1.952 B | 4.032 B | 3.309 B |
| ML-DSA-87 | 5 | (8, 7) | 2 | 120 | 2¹⁹ | (q−1)/32 | 75 | 2.592 B | 4.896 B | 4.627 B |

**Uso no X-Polio:** `ML-DSA-65` é o componente PQ do composite padrão de
assinatura; as três variantes puras também estão disponíveis.

### 2.4 SLH-DSA — Stateless Hash-Based Signature (FIPS 205)

**Base matemática.** O antigo SPHINCS+, padronizado como alternativa
"conservadora": a segurança depende **somente** da resistência da função
hash (SHA-256 ou SHAKE256) a pré-imagem e segunda pré-imagem — sem
estrutura algébrica. Sobrevive mesmo se toda a matemática de reticulados
for quebrada.

**Funcionamento** (hiper-árvore):

1. Um par **WOTS+** (Winternitz One-Time Signature) assina um único
   digest: a chave são cadeias de hash, a assinatura revela pontos
   intermediários das cadeias.
2. Folhas da árvore usam **FORS** (Forest of Random Subsets) para assinar
   a digest da mensagem.
3. Uma **árvore de Merkle em camadas** (d subárvores de altura h/d)
   autentica as chaves públicas WOTS+ de cada nível — a assinatura é o
   FORS + a cadeia WOTS+ + o caminho de autenticação de Merkle de cada
   nível.
4. "s" (small) usa mais camadas → assinatura menor e sign mais lento;
   "f" (fast) usa menos camadas → sig maior, sign mais rápido.

**Parâmetros implementados (12 variantes):**

| Variante | Nível NIST | n | h | d | k | pk | sk | sig |
|---|---|---|---|---|---|---|---|---|
| SLH-DSA-{SHA2,SHAKE}-128s | 1 | 16 | 63 | 7 | 14 | 32 B | 64 B | 7.856 B |
| SLH-DSA-{SHA2,SHAKE}-128f | 1 | 16 | 66 | 22 | 33 | 32 B | 64 B | 17.088 B |
| SLH-DSA-{SHA2,SHAKE}-192s | 3 | 24 | 63 | 7 | 17 | 48 B | 96 B | 16.224 B |
| SLH-DSA-{SHA2,SHAKE}-192f | 3 | 24 | 66 | 22 | 33 | 48 B | 96 B | 35.664 B |
| SLH-DSA-{SHA2,SHAKE}-256s | 5 | 32 | 64 | 8 | 22 | 64 B | 128 B | 29.792 B |
| SLH-DSA-{SHA2,SHAKE}-256f | 5 | 32 | 68 | 17 | 35 | 64 B | 128 B | 49.856 B |

**Uso no X-Polio:** alternativa de segurança máxima para artefatos de vida
muito longa (a assinatura é grande — 8 a 50 KB — por isso não é o padrão).

### 2.5 Assinaturas composite (PQ/T)

Os composites definidos em `compositeSignatureSchemes`:

| Composite | Tradicional | PQ | pk | sig | seed |
|---|---|---|---|---|---|
| `ML-DSA-65+Ed25519` | Ed25519 | ML-DSA-65 | 1.984 B | 3.373 B | 64 B |
| `ML-DSA-87+Ed448` | Ed448 | ML-DSA-87 | 2.649 B | 4.741 B | 89 B |

**Construção** (concatenação com verificação conjuntiva):

```
pk_comp  = pk_trad || pk_pq
sig_comp = sig_trad || sig_pq          (tamanhos fixos → split trivial)
verify   = Verify_trad(pk_t, m', s_t) AND Verify_pq(pk_p, m', s_p)
```

A verificação é **conjuntiva**: a composite falha se qualquer componente
falhar — a propriedade híbrida de "ambos devem cair" é garantida. O
`msg'` já carrega o nome do composite no prehash, então uma assinatura
Ed25519 isolada **não** pode ser apresentada como componente de um
composite (o `algorithm` no domínio difere).

Chaves composite são usadas **somente como composite completo** —
separar os componentes é erro de uso documentado.

---

## 3. KEMs — Key Encapsulation Mechanisms

Interface comum em `pkg/pqc/kem.go`: `Encapsulate(pk) → (ct, ss)` produz um
ciphertext e um segredo compartilhado de 32 B; `Decapsulate(sk, ct) → ss`
reproduz o segredo. O `ss` alimenta a AEAD do envelope (seção 5).

### 3.1 ECDH clássico: X25519, X448 e HPKE KEMs

**Base matemática.** Troca de chaves Diffie–Hellman sobre curvas
elípticas: `ss = x·(y·G) = y·(x·G)`. As curvas Montgomery X25519
(`y² = x³ + 486662x² + x` sobre `2²⁵⁵−19`, ~128 bits) e X448
(sobre `2⁴⁴⁸−2²²⁴−1`, ~224 bits) foram desenhadas para implementação
em tempo constante sem validação de ponto — mas pontos de **baixa ordem**
(subgrupos triviais do twist) produzem segredo zero: o X-Polio **rejeita
explicitamente chaves de baixa ordem** na decapsulação (testado para
X25519 e X448, inclusive no ENCBLOCK de artefato).

As variantes `HPKE_KEM_*` (P-256/384/521, X25519, X448) seguem o DHKEM do
RFC 9180: `ss = DH(sk, pkE)` passa por `ExtractAndExpand` HKDF com os
identificadores de suite — úteis para interop HPKE futura.

**Tamanhos:** X25519 pub/ct 32 B · X448 pub/ct 56 B · P-256 65 B ·
P-384 97 B · P-521 133 B · ss 32 B · **0 bits contra Shor**.

### 3.2 ML-KEM — Module-Lattice KEM (FIPS 203)

**Base matemática.** O antigo CRYSTALS-Kyber. Segurança de **Module-LWE**
como o ML-DSA, mesma aritmética em `Rq` com `q = 3329` e NTT — mas aqui o
problema é de **cifragem**, não assinatura.

**Funcionamento** (K-PKE + transformada Fujisaki–Okamoto):

1. `keygen`: `A` pública expandida de ρ; segredo `s` amostrado de
   distribuição binomial centrada (CBD η₁); `t = A·s + e` (e~η₁);
   ek = `ρ || t`; dk guarda `s` + ek + H(ek) + chave de rejeição `z`.
2. `encaps`: mensagem aleatória `m` → `(K, r) = G(m || H(ek))`;
   ciphertext `ct = (u, v)` com `u = Aᵀ·r' + e₁`, `v = tᵀ·r' + e₂ + m`
   (compressão com `du/dv` bits); ss = `K`.
3. `decaps`: decifra `m'` do ct, re-encapsula e **compara** — divergência
   devolve o segredo de **rejeição implícita** `J(z || ct)` em vez de erro:
   o FO transform garante que oráculos de decifragem (ataques CCA) não
   distinguem segredo real de aleatório.

**Parâmetros implementados:**

| Variante | Nível NIST | k | η1 | η2 | du | dv | ek | dk | ct |
|---|---|---|---|---|---|---|---|---|---|
| ML-KEM-512 | 1 | 2 | 3 | 2 | 10 | 4 | 800 B | 1.632 B | 768 B |
| ML-KEM-768 | 3 | 3 | 2 | 2 | 10 | 4 | 1.184 B | 2.400 B | 1.088 B |
| ML-KEM-1024 | 5 | 4 | 2 | 2 | 11 | 5 | 1.568 B | 3.168 B | 1.568 B |

**Uso no X-Polio:** `ML-KEM-768` é o KEM puro mais usado (`--encrypt-for`);
os composites abaixo são os recomendados para produção.

### 3.3 X-Wing (kem-combiners / RFC X-Wing)

**Base matemática.** O "composite de fábrica" da comunidade: ML-KEM-768 +
X25519 pré-combinado e testado pelo próprio circl — o combiner mais
auditado existente para uso geral.

**Construção:**

```
ss = SHA3-256( ss_MLKEM || ss_X25519 || ct_X25519 || pk_X25519 || "X-Wing" )
```

O segredo final mistura os dois segredos **e** os artefatos públicos
(curva), vinculando o resultado ao par de chaves — propriedade
MAL-BIND-K-PK do RFC X-Wing (o segredo identifica unicamente a chave
pública). Tamanhos: pk 1.216 B · ct 1.120 B · ss 32 B.

**Uso no X-Polio:** KEM composite recomendado quando não se quer montar o
par manualmente.

### 3.4 KEMs composite X-Polio

Definidos em `compositeKEMSchemes`:

| Composite | ML-KEM interno | Curva | pk | ct | sk |
|---|---|---|---|---|---|
| `ML-KEM-768+X25519` | ML-KEM-768 | X25519 | 1.216 B | 1.120 B | 2.432 B |
| `ML-KEM-1024+X448` | ML-KEM-1024 | X448 | 1.624 B | 1.624 B | 3.224 B |

**Construção** (concatenação + KDF próprio com separação de domínio):

```
pk_comp = pk_x || pk_ml        ct_comp = ct_x || ct_ml
ss_comp = SHA3-256( "XPolio-Composite-KEM-KDF-v1" ||
                    lp(ss_ml) || lp(ss_x) || lp(ct_x) || lp(pk_x) )
```

A KDF vincula o segredo aos ciphertexts e à chave pública da curva —
injetar ct/pk de outra curva diverge o `ss`. A rejeição de baixa ordem do
ECDH interno e o implicit-rejection do ML-KEM compõem: ct inválido
produz `ss` pseudoaleatório, nunca erro explícito. Verificação conjuntiva
na entrada: tamanhos exatos de pk/ct exigidos antes de operar.

---

## 4. AEAD, KDF e hash — as primitivas de fechamento

### 4.1 AES-256-GCM (envelope de dados)

O envelope `pkg/pqc/envelope.go` (`pqc.Seal`/`Open`/`OpenDecapsulator`)
cifra o payload inteiro do artefato:

```
(kem_ct, ss) = Encapsulate(recipientKemPK)
key          = ss                                    (32 B → AES-256)
nonce        = random(12 B)
aad          = "XPolio-Envelope-v1" || lp(algorithm) || lp(kem_ct)
ct           = AES-256-GCM.Seal(key, nonce, payload, aad)
```

O **AAD** vincula o kem_ct autenticamente — trocá-lo no ENCBLOCK quebra a
abertura **e** a autenticação, mesmo que a assinatura do artefato (que
cobre o ct) permaneça válida. O nonce é vinculado pela construção GCM.
Chave e segredo intermediários são zerados (`zeroBytes`) após o uso.

### 4.2 XChaCha20-Poly1305 (key wrap do key file v2)

A chave privada em repouso (`pkg/keystore` key file v2) é cifrada com
**XChaCha20-Poly1305** — ChaCha20 de nonce estendido a 192 bits +
Poly1305. Escolha deliberada sobre AES-GCM para custódia de chaves:

- nonce de 24 B elimina a preocupação de reutilização aleatória (o limite
  prático do GCM de 96 bits);
- ChaCha é imune a timing sem AES-NI;
- o AAD do wrap é `kind || \x00 || algorithm` — um key file de assinatura
  não decifra como KEM e vice-versa (canalização de formato).

### 4.3 Argon2id (RFC 9106) — derivação de passphrase

O segredo do key file v2 deriva de passphrase por **Argon2id**, a escolha
do RFC para senhas: memory-hard (resiste a GPU/ASIC), híbrido data-
dependent + data-independent (resiste a side-channel e TMTO).

| Parâmetro | Default | Caps de leitura (anti-DoS) |
|---|---|---|
| time | 3 | 1–10 |
| memory | 256 MiB | 1–4096 MiB |
| threads | 2 | ≥1 |
| salt | 16 B | ≥8 B |
| saída | 32 B | — |

Os **caps são aplicados antes do KDF** — um key file hostil com
`memory_mb = 999999` é rejeitado antes de alocar (verificado pelo fuzz
`FuzzKeyFile`). Arquivo máximo 4 MiB.

### 4.4 SHA3-256 / SHA3-512 (FIPS 202)

Keccak (`c = 2×rate`) é o hash canônico do projeto — escolha sobre SHA-2
para independência de construção (sponge vs. Merkle–Damgård) e sobre
BLAKE por padronização FIPS. Usos:

| Função | Onde |
|---|---|
| `Digest(payload)` SHA3-256 | integrity check do artefato antes da sig |
| `publicKeyFingerprint` SHA3-256 | identidade de chave em cert/CRL/roots |
| `signatureMessage` SHA3-512 | prehash com domínio de toda assinatura |
| `compositeKEMKDF` SHA3-256 | combiner dos KEMs composite |
| `contextDigest` SHA3-256 | vínculo de flags+ENCBLOCK à assinatura |
| `manifestFileSHA3` SHA3-256 | hash de arquivos no release manifest |

---

## 5. Artefatos compostos — como os algoritmos se combinam

### 5.1 Certificado v2 (identidade xplic)

JSON assinado (`XPolio` certificate): claims `app_id`, `capabilities`,
`build` entram no **JSON canônico assinado** (adulterá-las quebra a
verificação); `signature_algorithm` é unsigned-by-design e pinado ao
algoritmo do emissor no verify. Cadeia folha→raiz de até 3 elos ancorada
em raiz pinned por fingerprint `sha3-256:` no trust store; revogação por
CRL v1 assinada (`XPolio-CRL-v1`), escopo por-chave global.

### 5.2 Trailer do artefato (wire)

```
[payload original] [ENCBLOCK?] [SIGBLOCK] "XPOLIOSIG\x01"

SIGBLOCK v1 (little-endian):
  u32 sigblock_len | u8 flags | 32B payload_digest | u64 payload_len
  u8 sig_count
  por sig: u8 alg_len|alg | u32 sig_len|sig | u32 chain_len|chain_json

ENCBLOCK: u32 encblock_len | u8 kem_alg_len|alg | u32 env_len|envelope_json
          (envelope leva kem_ct+nonce+meta; o ct AEAD é a região payload)
```

Assinado por sig: `lp(domínio) || lp(alg) || payloadDigest || contextDigest`,
com `contextDigest = SHA3-256(flags || encblock_canônico)` — flags e
ENCBLOCK são **cobertos pela assinatura** (strip de qualquer um invalida
todas as sigs).

### 5.3 Separação de domínio (todos os contextos)

| Domínio | Uso |
|---|---|
| `XPolio-PQC-Signature-v1` | prehash de toda assinatura |
| `XPolio-Artifact-Sig-v1` | objeto assinado do trailer |
| `XPolio-Manifest-Sig-v1` | objeto assinado do release manifest |
| `XPolio-CRL-v1` | canonical JSON da CRL |
| `XPolio-Composite-KEM-KDF-v1` | combiner de KEM composite |
| `XPolio-Envelope-v1` | AAD do envelope AEAD |
| `XPolio-KeyWrap-v2` implícito | AAD do key file v2 (kind+alg) |

---

## 6. Exposição no runtime X-Polio e no transporte

Desde a v5.1.0 as primitivas das seções 2–5 estão disponíveis **dentro**
do código `.prw` (sem spawn de processo) e no transporte HTTPS do
`advplc serve`.

### 6.1 Natives `PQC*` (X-Polio)

Registrados em `pkg/vm/pqc_native.go`; implementam a mesma semântica da
CLI `advplc crypto` (mesmos formatos de chave v2 e certificado v2):

| Native | Assinatura | Retorno |
|---|---|---|
| `PQCKeyGen` | `(cAlg, cNome [, cKind="sig"])` | `.T.` — grava `~/.advpp/keys/<nome>.{private,public}.json` |
| `PQCSign` | `(cKeyRef, cPayload)` | sig **base64** `""` em falha |
| `PQCVerify` | `(cPubOuCertRef, cPayload, cSigB64)` | `.T.`/`.F.` |
| `PQCSeal` | `(cKemPubRef, cPlainB64)` | envelope JSON (KEM+AES-256-GCM) |
| `PQCOpen` | `(cKemKeyRef, cEnvelopeJson)` | plaintext b64 |
| `PQCPubFpr` | `(cPubOuCertRef)` | fingerprint `sha3-256:...` |

- `cKind`: `"sig"` (ML-DSA/SLH-DSA/composite) ou `"kem"` (ML-KEM/composite).
- `cRef`/`cPubOuCertRef`: nome em `~/.advpp/keys/`, URI `file:` ou JSON
  de certificado v2 **inline**.
- A privada é sempre **key file v2** — o native exige a passphrase em
  `<NOME>_PQ_PASS` (nome da ref normalizado: maiúsculas, não-alfanum→`_`)
  ou `ADVPP_PQ_PASS`. O unlock (Argon2id) acontece **uma vez por processo**
  via `keystore.ReadKeyPair`, que retém o `KeyPair` em memória — custo
  por chamada seguinte é só a primitiva (~0,1–1 ms verify ML-DSA-65).
- Falhas retornam `""`/`.F.` — nunca erro de runtime: o hot path decide.

### 6.2 TLS híbrido no `advplc serve`

```bash
advplc serve app.prw --tls-cert server.crt --tls-key server.key
```

TLS 1.3 com `CurvePreferences = [X25519MLKEM768, X25519, P256]` — o
grupo **X25519MLKEM768** (KEM híbrido do `crypto/tls` do Go 1.24+)
protege o acordo de chaves do handshake contra harvest-now-decrypt-later.
O certificado continua **X.509 clássico** (Ed25519 serve): a assinatura
PQ real fica na camada de aplicação (tokens/requests com `PQCSign`) —
alinhado ao perfil CNSA-2, que recomenda KEM híbrido já e migração de
assinaturas por camada. Flags obrigatórias juntas; ausentes, o servidor
segue em HTTP localhost como antes.

### 6.3 Padrão de token assinado (homelab) e bridge Python

Modelo em produção nos serviços X-Polio (geban, GesCon):

```
token_emitido = token_base(64 hex, 2×UUID v4) || "." || b64(ML-DSA-65(token_base))
```

Verificação **antes** de qualquer consulta ao banco — token adulterado
morre no `PQCVerify` sem I/O; a tabela de sessões continua sendo a fonte
de revogação/expiração. Modo por processo via `<PROJ>_PQ_MODE`:
`off` (default, não chama natives — seguro em advplc < 5.1.0),
`hybrid` (emite assinado, aceita legado), `enforce` (exige sig válida).

Processos não-X-Polio (Python/shell) usam o bridge `scripts/pqc/` do
geban-erp: `pqc_cli.prw` (driver `advplc run` dirigido por envs
`PQC_OP/PQC_REF/PQC_PAYLOAD/PQC_SIG`) + `pqc_wrap.py` (subprocess com
cache de verifies positivos — primeiro ~300 ms, seguintes ~0).

---

## 7. Demonstração real (executada)

Todas as saídas abaixo são reais, produzidas pelo binário `advplc`
compilado do branch mergeado em `master`:

### 7.1 Geração de chave v2 (composite de assinatura)

```bash
$ advplc crypto keygen --sig ML-DSA-65+Ed25519 \
    --private-out build.key.json --public-out build.pub.json \
    --pass-env XPLIC_KEY_PASS
Chaves gravadas: build.key.json, build.pub.json
```

Key file v2 gravado (privado — observe que nada é legível):

```json
{
  "version": 2,
  "kind": "signature-private",
  "algorithm": "ML-DSA-65+Ed25519",
  "kdf": {
    "name": "argon2id",
    "salt": "sBmFcJXHJ0qbLXl+4JeoIA==",
    "time": 3, "memory_mb": 256, "threads": 2
  },
  "secret": {
    "aead": "XCHACHA20-POLY1305",
    "nonce": "NeqOAvhwfKMG6rWqZnsXHwbYzci7Og6F",
    "ciphertext": "/aCFG5snpRYHdEd6wmw0buwSghdalsgzY+rXVFwS…"
  }
}
```

### 7.2 Certificado raiz (xplic)

```bash
$ advplc crypto cert issue --key file:build.key.json \
    --subject 'xpolio-root-2026' --subject-key build.pub.json \
    --ttl 87600h --out root.cert.json --pass-env XPLIC_KEY_PASS
Certificado v2 gravado em root.cert.json
```

```json
{
  "version": 2,
  "id": "8fc976451b6ecdb38ee6a930a8046023",
  "issuer": "sha3-256:a409e321458cc70788c9452232550624dabb05f73b11a6457ca49917f89ae085",
  "subject": "xpolio-root-2026",
  "subject_algorithm": "ML-DSA-65+Ed25519",
  "not_after": "2036-12-02T12:33:06Z",
  "signature_algorithm": "ML-DSA-65+Ed25519",
  "signature": "OYd+2dOGfL3LfpOiV21+5IvaPZ2FpUBNwVXKz1ji…"
}
```

O `issuer` é exatamente o fingerprint `SHA3-256(lp(alg)||lp(pub))` da
chave — é ele que vai para `roots[]` do trust store:

```json
{"version":1,
 "roots":[{"fingerprint":"sha3-256:a409e321458cc707…","label":"xpolio-root-2026"}],
 "policy":{"unsigned":"warn-allow","revocation":"best-effort","min_signatures":1}}
```

### 7.3 Compilar + assinar + verificar

```bash
$ advplc compile hello.prw -o hello.bytecode \
    --sign --key file:build.key.json --chain chain.json \
    --pass-env XPLIC_KEY_PASS
assinado: hello.bytecode (alg=ML-DSA-65+Ed25519, digest=sha3-256:b95e4eb0df09cb7f…)
Bytecode saved to: hello.bytecode

$ advplc verify hello.bytecode --trust-store trust.json
signer[0]: alg=ML-DSA-65+Ed25519 fp=sha3-256:a409e321458cc707… subject=xpolio-root-2026
verificação OK (1 assinatura)          # exit 0
```

Cauda do arquivo mostra o magic do trailer:

```
... A=="}]XPOLIOSIG\x01
```

### 7.4 Adulteração detectada (fail-closed)

```bash
$ # flip de 1 byte no payload, sem tocar o trailer
$ advplc verify hello-adulterado.bytecode --trust-store trust.json
verify: artefato adulterado: digest do payload não confere   # exit 2
```

### 7.5 Cifragem encrypt-then-sign + exec

```bash
$ advplc crypto keygen --kem ML-KEM-768 \
    --private-out deploy.kem.json --public-out deploy.kem.pub.json \
    --pass-env XPLIC_KEY_PASS
$ advplc compile hello.prw -o hello-enc.bytecode \
    --encrypt-for deploy.kem.pub.json \
    --sign --key file:build.key.json --chain chain.json
cifrado: hello-enc.bytecode (kem=ML-KEM-768) — assine para selar
assinado: hello-enc.bytecode (alg=ML-DSA-65+Ed25519, digest=…)

$ advplc verify hello-enc.bytecode --trust-store trust.json
verify: artifact: artefato cifrado: decrypter ausente        # exit 9
# (as assinaturas verificaram — falta só a chave para decifrar)

$ advplc exec hello-enc.bytecode --trust-store trust.json
Error: artefato cifrado hello-enc.bytecode:
       informe --decrypt-key <uri> (ex.: file:deploy.kem.json)

$ advplc exec hello-enc.bytecode --decrypt-key file:deploy.kem.json \
    --pass-env XPLIC_KEY_PASS --trust-store trust.json
# verifica sigs + decifra + executa
```

---

### 7.6 Natives PQC* em produção (homelab, 05/12/2026)

Execução real nos LXCs após a cerimônia da CA homelab-pq-root
(ML-DSA-87, cert v2 id 992ef141, válido até 2036-12-02; 6 certificados
de serviço ML-DSA-65 emitidos — geban-svc, gescon-svc, ernesto-svc,
jurstat-svc, blu-svc, pbs-svc):

    MODE=HYBRID
    TOKLEN=4477            # 64 hex + "." + ~4412 chars de sig ML-DSA-65 b64
    HASDOT=65
    PQV=.T.                # PQCVerify ok no token emitido
    PQV_ADULTERADO=.F.     # token alterado rejeitado ANTES do SQL

Mesmo resultado no GesCon (CT105, GESCON_PQ_MODE=hybrid). A camada PQ
rodou dentro do advplc serve — sem processo extra por chamada.

### 7.7 v5.1.1 — metadados de request, X-PQ-Sig, TLS híbrido e enforce (05/12/2026)

**Metadados de request nos params do `WSRestServer`.** Handlers X-Polio
recebiam só query/body/path params — era impossível verificar headers no
`.prw`. O `dispatch()` agora injeta com precedência máxima (mesmo padrão
de `__RAW_HTTP__`):

| Chave | Conteúdo |
|---|---|
| `__METHOD` | verbo HTTP |
| `__PATH` | path sem query string |
| `__REMOTE_ADDR` | `IP:porta` da conexão; desde a v6.1.3 também nas rotas anotadas (`oParam["__REMOTE_ADDR"]`), sem poder ser sobrescrito pelo corpo |
| `__HEADERS` | JsonObject aninhado — `oReq["__HEADERS"]["X-PQ-SIG"]` |
| `__BODY_SHA256` | hex do corpo cru (vazio -> sha256("") determinístico) |

**X-PQ-Sig — assinatura de origem inter-serviços.** O `geban-proxy` (Go)
assina cada request proxy->backend com ML-DSA-65 (`geban-proxy-svc`,
key file v2 destravado 1x via Argon2id):

    payload = METHOD + "\n" + PATH + "\n" + bodySHA256hex + "\n" + TS_UNIX
    headers: X-PQ-Sig=<sig b64>  X-PQ-TS=<unix>  X-PQ-Alg=ML-DSA-65

Verificação no backend `.prw` (`GEBSECPQSIG`): remonta a string a partir
dos metadados, exige `|now-ts|<=300s` (anti-replay) e roda `PQCVerify`.
Modos via `GEBAN_PQSIG_MODE`: `off` / `hybrid` (header presente precisa
verificar; ausente passa — requests diretos cloudflared->:8090 não
trazem o header) / `enforce`. O periferico Python (:9100) aplica a mesma
regra no gate do handshake WS (`process_request` -> 403 pré-upgrade).

**TLS híbrido interno.** `geban.service` serve GEBTUI em
`https://:8082` (`--tls-cert/--tls-key`, cert Ed25519 CN=localhost); o
hop proxy->erp usa `-ca` (pin do cert). GesCon idem em `:8080` e o
cloudflared passou a `service: https://localhost:8080` +
`noX-PolioSVerify: true` (self-signed; a borda Cloudflare continua TLS
clássico — o PQ real fica no KEM híbrido e na assinatura de aplicação).

**Enforce ativado.** Censo: geban GE2_TOK tinha 1 token legado ativo
(1 re-login); GesCon GCT_TOKEN zero -> `GEBAN_PQ_MODE=enforce` e
`GESCON_PQ_MODE=enforce` sem custo.

Evidência E2E em produção (CT106/CT105, 05/12/2026):

    https://geban.itmix.com.br    -> 200 (edge -> proxy :8081 -> https :8082)
    https://gescon.itmix.com.br   -> 200 (edge -> cloudflared -> https :8080)
    WS  /pdv/ws via proxy :8081   -> 426 (sig ML-DSA verificada -> gate passa)
    WS  /pdv/ws unsigned direto   -> 426 (hybrid: ausente passa)
    WS  /pdv/ws X-PQ-Sig: AAAA    -> 403 pq_sig_invalid
    WS  /pdv/ws X-PQ-TS stale     -> 403 (janela 300s)
    API /api/health via proxy     -> 200 ; direto :8090 -> 200 (hybrid)
    gebweb journal                -> 0 erros

---
## 8. Tabela-resumo

| Categoria | Algoritmo | Base | Nível | pk/sk | sig/ct |
|---|---|---|---|---|---|
| Assinatura | Ed25519 | ECDLP edwards25519 | ~128b cl. | 32/32 B | 64 B |
| Assinatura | Ed448 | ECDLP edwards448 | ~224b cl. | 57/57 B | 114 B |
| Assinatura | ML-DSA-44/65/87 | Module-LWE | 2/3/5 | 1,3–2,6 KB | 2,4–4,6 KB |
| Assinatura | SLH-DSA (12 var) | Hash only | 1/3/5 | 32–64 B | 7,8–49,9 KB |
| Composite | ML-DSA-65+Ed25519 | ambos | híbrido | 1.984 B | 3.373 B |
| Composite | ML-DSA-87+Ed448 | ambos | híbrido | 2.649 B | 4.741 B |
| KEM | X25519/X448 | ECDH Montgomery | cl. | 32/56 B | 32/56 B |
| KEM | HPKE P-256/384/521 | ECDH NIST | cl. | 65–133 B | idem |
| KEM | ML-KEM-512/768/1024 | Module-LWE | 1/3/5 | 0,8–1,6 KB | 0,8–1,6 KB |
| KEM | X-Wing | MLKEM768+X25519 | híbrido | 1.216 B | 1.120 B |
| Composite | ML-KEM-768+X25519 | ambos | híbrido | 1.216 B | 1.120 B |
| Composite | ML-KEM-1024+X448 | ambos | híbrido | 1.624 B | 1.624 B |
| TLS group | X25519MLKEM768 | ambos | híbrido | Go crypto/tls | serve --tls-* |
| AEAD | AES-256-GCM | — | 128b | nonce 12 B | tag 16 B |
| AEAD | XChaCha20-Poly1305 | — | 256b | nonce 24 B | tag 16 B |
| KDF | Argon2id | memory-hard | — | 256 MiB | t=3 p=2 |
| Hash | SHA3-256/512 | Keccak | — | — | 32/64 B |

## 9. Referências

- **FIPS 203** — ML-KEM (CRYSTALS-Kyber), agosto/2024.
- **FIPS 204** — ML-DSA (CRYSTALS-Dilithium), agosto/2024.
- **FIPS 205** — SLH-DSA (SPHINCS+), agosto/2024.
- **RFC 8032** — EdDSA (Ed25519/Ed448). · **RFC 9180** — HPKE.
- **RFC 9106** — Argon2. · **RFC 9794/9958/9980** — terminologia,
  recomendações e pares composite PQ/T.
- **draft-connolly-cfrg-xwing-kem** — combiner X-Wing.
- Implementação: `cloudflare/circl` v1.6.5 + `crypto/` stdlib Go.
