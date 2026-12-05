# Migração Pós-Quântica — homelab + LXCs

Data: 2026-12-05
Status: design aprovado
Escopo: apps X-Polio (.prw) + serviços Python + transporte interno

## Decisões do operador

| Eixo | Decisão |
|---|---|
| Escopo | Apps .prw + serviços Python + transporte |
| Integração | Natives PQ no runtime advplc (release 5.1.0) |
| Tokens | Assinatura ML-DSA + registro em tabela (híbrido) |
| Confiança | CA única no homelab, cert por serviço, CRL central |
| Restrição | Zero impacto perceptível na performance de uso |

## Arquitetura

### Pilar 1 — natives no advplc (v5.1.0)

Novo registry de natives no `pkg/vm` sobre `pkg/pqc`/`pkg/trust`:

```c
PqcSign(cKeyName, cPayload)                        -> cSigB64 | ""
PqcVerify(cPubOuCert, cPayload, cSigB64)           -> .T./.F.
PqcCertIssue(cIssuerKey, cSubj, cSubjPub, cTtl)    -> cCertJson
PqcCertVerify(cCertJson, cTrustDir)                -> .T./.F.
PqcSeal(cKemPub, cPlainB64)                        -> cEnvelopeJson
PqcOpen(cKemKey, cEnvJson)                         -> cPlainB64 | ""
```

- Chaves como arquivos v2 (Argon2id + XChaCha20) em `~/.advpp/keys/`,
  referenciadas por nome — material privado nunca em variável X-Polio.
- Defaults: ML-DSA-65 (assinatura), X25519+ML-KEM-768 (envelope),
  ML-DSA-87 (raiz da CA).
- **Cache de chave em memória do processo**: natives destravam a chave
  uma vez (boot do `advplc serve`) — Argon2id fora do hot path.

### Pilar 2 — CA "homelab-pq-root"

- Root ML-DSA-87, chave v2 cifrada, só no host Proxmox.
- Por serviço: keygen no CT → public.json sobe → `cert issue` no homelab
  → cert volta ao CT (`pct push`).
- Trust store + CRL em `~/.advpp/trust/` por máquina; CRL emitida no
  homelab e distribuída via `pct push`.

### Pilar 3 — modelos por camada

- **Senhas**: Argon2id permanece (KDF correto; PQ não se aplica).
- **Tokens**: payload `sub|emp|fil|ip|iat|exp` + `b64(mldsa65-sig)`;
  verify antes do DB; tabela mantém revogação/auditoria.
  Janela `SEC_PQ_MODE`: `hybrid` (aceita legado) → `enforce`.
- **Transporte**: `advplc serve --tls-cert/--tls-key` → Go TLS
  `X25519MLKEM768` (cert X.509 Ed25519 — PQ vem do KEM, como manda
  CNSA-2; cloudflared valida o cert clássico).
- **Inter-serviços**: ML-KEM handshake 1×/sessão → HMAC derivado por
  request (`X-PQ-Sig`/`X-PQ-Mac`). Hot path simétrico.
- **Python**: wrapper subprocess só em emissão (raro); verify acontece
  dentro do `advplc serve`.

## Orçamento de performance (gate)

| Operação | p99 alvo |
|---|---|
| PqcVerify por request | < 2 ms |
| PqcSign (emissão) | < 5 ms |
| Emissão de token | < 10 ms |
| Handshake TLS híbrido | +< 2 ms vs clássico |

Nenhuma primitiva entra em hot path sem benchmark antes/depois no
fixture do próprio projeto. `SEC_PQ_MODE='off'` = kill-switch sem
redeploy.

## Rollout

1. X-Polio 5.1.0: natives + serve TLS + fixtures + benchmark.
2. Cerimônia CA + trust stores.
3. geban-erp (piloto, CT106): GEBSECTOKEN/CHK + proxy assinado.
4. GesCon (CT105): seguranca.prw / GcValidarToken.
5. e-Gov, monitor, AdvOS, laya.
6. Python: periferico (CT106), ernesto auth.py (CT101).
7. Repos locais = fontes dos CTs — mesmo commit + push.

## Rollback

- `SEC_PQ_MODE='off'` desativa verify sem redeploy.
- Binários anteriores em `.bak-20261205` por máquina.

## Riscos conhecidos

- cloudflared→origem HTTPS precisa `noX-PolioSVerify` ou trust store no CF.
- Edge Cloudflare→cliente segue clássico (fora do nosso controle).
- Certificado TLS clássico (Ed25519) — PQ real na camada de aplicação.
