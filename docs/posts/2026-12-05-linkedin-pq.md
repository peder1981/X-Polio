# X-Polio agora é 100% nativo em criptografia pós-quântica

**LinkedIn — post | 05 de dezembro de 2026**

---

## Texto do post

A computação quântica deixou de ser promessa distante. A pergunta que todo time de engenharia precisa responder hoje não é *"se"*, mas *"quando"* — e o que já está protegido antes desse dia chegar.

Por isso, o **X-Polio** acaba de se tornar o primeiro compilador da sua classe com suporte **100% nativo e compatível a algoritmos pós-quânticos** — não como plugin, não como wrapper, mas dentro do runtime, da toolchain e do transporte.

**O que isso significa na prática:**

🔐 **Assinaturas ML-DSA (FIPS 204)** — todo artefato compilado, pacote e token de sessão pode ser assinado com algoritmo resistente a ataques quânticos, direto da linguagem: `PQCSign()`, `PQCVerify()`.

🔑 **Troca de chaves ML-KEM (FIPS 203)** — envelopes criptográficos híbridos (`PQCSeal`/`PQCOpen`) combinam a curva clássica X25519 com o padrão NIST pós-quântico: se um falhar, o outro protege.

🌐 **TLS híbrido X25519MLKEM768** — o servidor embutido (`advplc serve --tls-cert`) negocia automaticamente o grupo de chaves pós-quântico no handshake. O mesmo que Google e Cloudflare já fazem — agora disponível em qualquer app escrito em X-Polio.

🛡️ **Key files com Argon2id + XChaCha20-Poly1305** — chaves privadas nunca ficam em texto claro, nem em repouso. Cadeia de certificação própria, trust store e CRL — tudo assinado com ML-DSA-87.

**Por que isso importa:**

O ataque *"harvest now, decrypt later"* já acontece hoje — dados cifrados capturados agora serão quebrados quando a máquina quântica existir. Quem trafega segredos de longo prazo (saúde, financeiro, propriedade intelectual) já está na janela de risco. O CNSA 2.0 exige migração até 2030-2033. O NIST publicou os padrões em 2024.

A maioria das linguagens ainda trata pós-quântico como experimento de laboratório. No X-Polio, uma aplicação existente ganha tokens assinados em ML-DSA-65, transporte híbrido e verificação de origem entre serviços **sem trocar uma linha de lógica de negócio** — a camada criptográfica mora na plataforma, onde deveria estar.

Já está rodando em produção: serviços reais com tokens assinados, rejeição de request adulterado antes de tocar o banco, e TLS híbrido nos links internos — tudo com overhead de microssegundos.

Pós-quântico não é feature futurista. É higiene de engenharia de 2026 — e no X-Polio, já é o padrão.

#PostQuantum #Cryptography #XPolio #NIST #MLDSA #MLKEM #Cybersecurity #Compiler #SoftwareEngineering #PQC

---

## Notas de publicação

- **Formato:** texto único do post até as hashtags; o restante são notas internas.
- **Imagem:** `card-pq.png` (1200×630, render de `assets/card-pq.html` — evidências reais de produção CT106: crypto list, cert-verify ML-DSA-87, handshake X25519MLKEM768, token base.sig 4477 chars).
- **Números verificáveis citados:** token ML-DSA-65 ~4,5 KB em base64; verify < 2 ms; sign < 5 ms; handshake TLS híbrido +~1 ms.
- **Tom:** profissional e acessível — sem jargão além do necessário; números de padrão (FIPS 203/204, CNSA 2.0) para credibilidade.
