# Criptografia PQ/T do X-Polio (`advplc crypto`)

Este documento descreve a camada criptográfica versionada introduzida no
`advplc`. Ela cobre assinatura/autenticação, certificação operacional e
cifragem de dados com KEM + AEAD, incluindo construções híbridas
pós-quânticas/tradicionais (PQ/T) inspiradas na terminologia do RFC 9794,
nas combinações do RFC 9980 e nas recomendações de engenharia do RFC 9958.

> **Limite de interoperabilidade:** estes formatos são próprios do X-Polio.
> Não são `compileToken` Aquele-Que-Não-Deve-Ser-Nomeado, pacotes OpenPGP, certificados X.509 ou uma
> implementação literal dos formatos de pacote do RFC 9980. O RFC é usado
> como referência de construção criptográfica e seleção de pares; a
> serialização X-Polio é explícita e versionada.

## Escopo

| Necessidade | Mecanismo |
|---|---|
| autenticação/integridade de transações | assinatura digital pura ou composite |
| certificação operacional de chaves/identidades | certificado JSON assinado, versionado, com validade |
| confidencialidade | KEM + AES-256-GCM em envelope JSON |
| migração PQ/T | pares composite exigindo os dois componentes |

A camada não inventa primitive criptográfica: usa implementações do Go e da
biblioteca `github.com/cloudflare/circl` v1.6.5. A parte específica do
X-Polio é a composição, serialização, versionamento e interface operacional.

## Versionamento e identificadores

Todo artefato contém um campo `version` e um identificador textual de
algoritmo. Não há negociação implícita nem fallback silencioso: verificação
e decifragem exigem que o algoritmo esperado seja exatamente o do artefato.
Qualquer mudança incompatível de construção deve usar outro identificador ou
nova versão, nunca reinterpretar artefatos antigos.

## Assinaturas

Mesmo os algoritmos puros são usados aqui dentro de um envelope de mensagem
próprio, com prehash domain-separated. Uma assinatura `Ed25519` produzida pelo
`advplc crypto` não deve ser apresentada a um verificador Ed25519 genérico como
se fosse uma assinatura crua da mensagem original; o verificador precisa
reproduzir o prehash X-Polio ou usar este pacote.

### Algoritmos puros aceitos

- Ed25519
- Ed448
- ML-DSA-44, ML-DSA-65, ML-DSA-87
- SLH-DSA-SHA2-128s/128f/192s/192f/256s/256f
- SLH-DSA-SHAKE-128s/128f/192s/192f/256s/256f

### Assinaturas composite PQ/T

- `ML-DSA-65+Ed25519`
- `ML-DSA-87+Ed448`

Esses são os pares EdDSA escolhidos pelo RFC 9980. No formato X-Polio:

- chave pública: `tradicional || ML-DSA`
- chave privada: `seed tradicional || seed ML-DSA`
- assinatura: `tradicional || ML-DSA`
- mensagem assinada: SHA3-512 com length-prefix de domínio
  (`XPolio-PQC-Signature-v1`), identificador do algoritmo e mensagem. Isso
  vale tanto para algoritmos puros quanto para composites. O digest de 512
  bits é usado porque o artefato X-Polio não possui o salto aleatório do
  pacote v6 do OpenPGP; assim a resistência a colisão do prehash não fica
  abaixo do nível almejado pelos parâmetros maiores

A verificação é conjuntiva: **os dois componentes precisam verificar**. Um
componente válido não compensa outro inválido.

## KEMs e cifragem

### KEMs puros aceitos

- `ML-KEM-512`, `ML-KEM-768`, `ML-KEM-1024`
- `X-Wing` (híbrido ML-KEM-768/X25519 já combinado pela construção X-Wing)
- `HPKE_KEM_X25519_HKDF_SHA256`
- `HPKE_KEM_X448_HKDF_SHA512`
- `HPKE_KEM_P256_HKDF_SHA256`
- `HPKE_KEM_P384_HKDF_SHA384`
- `HPKE_KEM_P521_HKDF_SHA512`

### KEMs composite X-Polio

- `ML-KEM-768+X25519`
- `ML-KEM-1024+X448`

Esses são os pares de combinação escolhidos pelo RFC 9980. O formato X-Polio
concatena as partes públicas, privadas e ciphertexts:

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

Isso segue o mesmo princípio do combinador do RFC 9980: a quebra de um único
componente não deve revelar o segredo composto, e o KDF fica vinculado ao
contexto/ciphertext. Implementações externas não devem assumir
interoperabilidade byte-a-byte com OpenPGP.

### Envelope AEAD

`Seal` usa o shared secret do KEM para derivar uma chave SHA3-256 vinculada
ao algoritmo e ao domínio `XPolio-PQC-Envelope-v1`. A mensagem é cifrada com
AES-256-GCM, nonce aleatório de 12 bytes. Como cada envelope usa um
shared secret novo vindo do KEM, nonce e chave não formam um par persistente
reutilizado. O AAD é SHA3-256 do domínio, algoritmo e ciphertext KEM, impedindo transplante simples do corpo
para outro contexto.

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

## Chaves serializadas

Chaves são JSON explícito:

```json
{
  "version": 1,
  "kind": "signature-private",
  "algorithm": "ML-DSA-65+Ed25519",
  "public_key": "base64",
  "private_key": "base64"
}
```

`kind` pode ser `signature-private`, `signature-public`, `kem-private` ou
`kem-public`. Para assinaturas, `private_key` guarda apenas a seed do esquema
(o formato compacto também usado pelo RFC 9980 para ML-DSA); a chave operacional
é derivada deterministicamente ao assinar. Arquivos privados são gravados com
permissão `0600`. Chaves privadas não devem ser copiadas para repositório,
logs ou tickets.

## Certificação operacional

`certify` emite um certificado JSON compacto, não-X.509, com:

- emissor identificado por fingerprint SHA3-256 vinculado ao algoritmo e à chave pública
- subject textual
- algoritmo/chave pública do subject
- `not_before`/`not_after`
- assinatura sobre a serialização canônica dos campos sem assinatura

Na versão 1, subject e issuer usam o mesmo algoritmo de assinatura. A
verificação valida versão, janela temporal, presença dos campos, fingerprint
do emissor e assinatura; o algoritmo declarado no certificado precisa ser exatamente
o algoritmo da chave de emissor informada pelo verificador. Isso é adequado para certificação operacional do próprio tooling;
não substitui PKI X.509 corporativa.

## CLI

```bash
# inventário completo
advplc crypto list

# assinatura híbrida
advplc crypto keygen --sig ML-DSA-65+Ed25519 \
  --private-out sig.private.json --public-out sig.public.json
advplc crypto sign --key sig.private.json --in transacao.bin --out transacao.sig
advplc crypto verify --key sig.public.json --in transacao.bin --sig transacao.sig

# envelope híbrido/pronto para migração PQ
advplc crypto keygen --kem X-Wing \
  --private-out kem.private.json --public-out kem.public.json
advplc crypto seal --key kem.public.json --in segredo.bin --out segredo.envelope.json
advplc crypto open --key kem.private.json --in segredo.envelope.json --out segredo.bin

# certificação operacional
advplc crypto certify --key sig.private.json \
  --subject 'CN=automacao-xpolio' --subject-key sig.public.json \
  --ttl 720h --out cert.json
advplc crypto cert-verify --key sig.public.json --cert cert.json
```

## Algoritmos deliberadamente excluídos

O registro CIRCL também contém Kyber pré-padronização, híbridos Kyber
antigos, Dilithium pré-ML-DSA, Ed25519-Dilithium, Ed448-Dilithium e
FrodoKEM. Eles não são expostos pelo `advplc crypto` porque esta camada
privilegia algoritmos padronizados ou construções explicitamente
versionadas. Algoritmos experimentais podem ser adicionados no futuro sob
nomes diferentes, sem reutilizar os identificadores atuais.

## Modelo de ameaça e limites

- Protege integridade/autenticidade de artefatos assinados e confidencialidade
  de artefatos cifrados quando as chaves privadas permanecem secretas.
- Composite PQ/T reduz o risco de migração e o risco "harvest now, decrypt
  later": o artefato continua protegido enquanto pelo menos um dos
  componentes, tradicional ou PQ, permanecer seguro.
- Conforme a recomendação do RFC 9958, uma chave composite deve ser usada
  somente como chave composite completa. Não separe os componentes Ed25519,
  Ed448, X25519, X448 ou ML-DSA/ML-KEM para uso individual em outro protocolo;
  isso abre espaço para ataques cross-protocol e stripping de componente.
- Não protege contra comprometimento da máquina que opera a chave privada nem
  contra side-channels físicos/temporais fora do modelo de software em memória.
- Não implementa forward secrecy de protocolo interativo: envelopes são
  cifrados para uma chave KEM estática do destinatário.
- Não implementa revogação, cadeia de certificação, política de confiança ou
  descoberta de chaves; certificados são objetos operacionais mínimos.
- Não substitui TLS/HPKE em canais interativos; é um formato de artefatos.
- Não emula nem contorna autenticação/autorização proprietária da Aquele-Que-Não-Deve-Ser-Nomeado.

Os níveis NIST aproximados seguem a tabela do RFC 9958: ML-KEM-512/ML-DSA-44
na categoria 1, ML-KEM-768/ML-DSA-65 na categoria 3 e ML-KEM-1024/ML-DSA-87
na categoria 5. SLH-DSA é oferecido principalmente como assinatura hash-based
de pressupostos diferentes, com assinaturas muito maiores e custo maior.

## Operação recomendada

1. Para novos artefatos de assinatura, preferir `ML-DSA-65+Ed25519`.
2. Para cifragem, preferir `X-Wing` quando o destino aceitar a construção já
   combinada; usar `ML-KEM-768+X25519` quando for importante expor os dois
   componentes explicitamente.
3. Preferir parâmetros de segurança maiores (`ML-DSA-87+Ed448`,
   `ML-KEM-1024+X448`) quando o custo de tamanho/tempo for aceitável.
4. Guardar chaves privadas com permissão `0600`, idealmente fora do
   repositório e com backup controlado.
5. Registrar fingerprints SHA3-256 de chaves públicas ao distribuí-las por
   canais separados.
