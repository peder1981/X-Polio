# Manual do Usuário - AdvPlc (Compilador X-Polio)

## Introdução

O AdvPlc é o compilador oficial do X-Polio para a linguagem X-Polio. Ele processa código fonte e gera bytecode executável pela máquina virtual do X-Polio, suportando tanto a sintaxe clássica quanto as extensões modernas da linguagem.

## Requisitos do Sistema

- **Sistema Operacional**: Linux, Windows 64-bit ou macOS (binário 100% estático, sem dependências externas)
- **Arquiteturas**: amd64 e arm64
- **Espaço em Disco**: ~15MB

## Instalação

### Via Release do GitHub (recomendado)

Baixe o pacote da sua plataforma em https://github.com/peder1981/X-Polio/releases:

- `x-polio-cli-<versão>-linux-amd64.tar.gz` / `linux-arm64`
- `x-polio-cli-<versão>-windows-amd64.zip`
- `x-polio-cli-<versão>-darwin-arm64.tar.gz` (macOS Apple Silicon)
- `x-polio_<versão>_amd64.deb` (Debian/Ubuntu, inclui as ferramentas gráficas)

```bash
# Linux/macOS
tar xzf x-polio-cli-*.tar.gz && sudo mv advplc /usr/local/bin/

# Debian/Ubuntu (suite completa)
sudo dpkg -i x-polio_*_amd64.deb
```

### Via Compilação

```bash
# Clonar repositório
git clone https://github.com/peder1981/X-Polio.git
cd X-Polio

# Compilar todas as ferramentas
make build

# Cross-compilar o CLI para todas as plataformas (dist/)
make cross
```

## Visão Geral

### O que é o AdvPlc?

O AdvPlc é um compilador que:

- **Processa código fonte** X-Polio
- **Gera bytecode** para a máquina virtual
- **Valida sintaxe** e semântica
- **Otimiza código** para melhor performance
- **Gera informações** de debug

### Fluxo de Compilação

```
Código Fonte (.prw/.tlpp)
    ↓
Análise Léxica (Tokenização)
    ↓
Análise Sintática (AST)
    ↓
Análise Semântica (Validação)
    ↓
Otimização
    ↓
Geração de Bytecode (.bytecode)
    ↓
Execução na VM
```

## Uso Básico

O advplc trabalha com subcomandos:

```bash
advplc <comando> <arquivo(s)> [opções]
```

### Executar um fonte diretamente

```bash
advplc run programa.prw
advplc run programa.prw --ui              # com diálogos gráficos (Fyne)
advplc run programa.prw --db-path meu.db  # conectado a um banco específico
advplc run programa.prw -- a b            # "a" e "b" viram parâmetros da User Function de entrada
```

### Compilar para bytecode

```bash
advplc compile programa.prw -o programa.bytecode
advplc exec programa.bytecode              # executa o bytecode
```

### Verificar sintaxe (um ou vários arquivos, em paralelo)

```bash
advplc check programa.prw

# Múltiplos arquivos: verificação paralela (1 worker por CPU).
# Os arquivos vêm ANTES das opções:
advplc check src/*.prw src/*.tlpp -I ./includes
```

Saída do modo múltiplo: `OK`/`FAIL` por arquivo e um resumo
(`checked N files: X ok, Y failed (W workers)`). Código de saída 1 se
qualquer arquivo falhar.

Para consumo por máquina (agentes, CI), `--format json` emite um objeto
JSON por linha (JSONL, ordem estável de entrada) com erros dentro do
próprio JSON via stdout:

```bash
advplc check a.prw b.prw --format json
# {"file":"a.prw","ok":true}
# {"file":"b.prw","ok":false,"error":"parser error: ... at b.prw:2:8","line":2,"col":8,"message":"parser error: ..."}
```

Quando o erro tem posição, `line`/`col` trazem linha e coluna e `message` traz o
texto sem o sufixo de arquivo (é o que o `AdvCodeEditor` usa para marcar o erro).

O `check` recusa o que o compilador do Protheus recusa na estrutura do fonte:
bloco sem fechamento (`If`, `While`, `For`, `Do Case`, `Begin Sequence`, `Try`)
dá `If aberto na linha N sem fechamento (EndIf)`, e lista de parâmetros sem `)`
dá `lista de parâmetros aberta na linha N sem ')'` (no Protheus, C2024 e C2002).
Aceita o que o Protheus aceita: fechamento abreviado a 4 letras (`EndI`,
`EndD`, `EndC`, `Retu`, `Othe`), `End Try` e `EndSequence`, `Begin Transaction`
fechado fora da estrutura em que abriu e código morto depois do `Return`.
Sem posição reconhecível, só `message`.

Avisos não reprovam o arquivo: o código compila (como no ERP de referência), mas merece
atenção. Hoje o caso é o terminador de bloco órfão (`EndIf`, `Next`, `End`,
`EndDo`... sem bloco aberto). No modo humano saem no stderr como
`Aviso: b.prw:4:2: EndIf sem bloco aberto (ignorado)`; no JSON, em
`"warnings":[{"line":4,"col":2,"message":"..."}]`, com `ok` continuando `true`.

`--format` desconhecido falha alto. Modo humano inalterado.

Terminadores de loop são estritamente pareados: `For` fecha com `Next`
(também aceitos `End`, `EndFor`, `End For`, herança do Clipper) e `While`
fecha com `EndDo` (também `End`, `End While`, `End Do`). Cruzar os
terminadores — `EndDo`/`End While`/`End Do` dentro de `For`, ou
`Next`/`EndFor`/`End For` dentro de `While` — é **erro de sintaxe** com
posição, não aviso: antes esse erro era engolido como statement e o loop
capturava o resto do corpo da função, gerando miscompile silencioso.

### Executável standalone

```bash
advplc build programa.prw -o programa
```

Embute bytecode e runtime num executável independente (requer Go instalado,
ou a variável `ADVPP_SRC` apontando para um checkout deste repositório).
Requer também um compilador C, porque a janela Fyne usa CGO: gcc no Linux,
MinGW-w64 no Windows, Xcode Command Line Tools no macOS (ou a variável `CC`
apontando para ele). Sem ele, o `build` para antes e diz o que falta.

O binário resultante detecta sozinho se deve rodar em console ou abrir uma
janela **Fyne** (GUI desktop nativa, não é X-Polio/web): varre o bytecode em
busca de UI natives (`FWGetText`, `FWMenuSelect`), instanciação de
componentes (`FWMBrowse`, `MSDIALOG` e afins) ou anotações REST
(`@Get`/`@Post`/etc). Se nada disso for encontrado, roda sempre em console
(mesmo sem terminal). Se algo for encontrado **e** stdin não for um
terminal real (TTY), abre a janela Fyne; com TTY, roda em console.

```bash
advplc build programa.prw -o programa --gui
```

`--gui` fixa o programa como app desktop **em tempo de build**: a
alternativa de console nunca é tentada, e no Windows o binário é linkado no
subsistema GUI (`-H=windowsgui`) — nenhuma janela de console aparece, nem
por um instante. **Obrigatório para qualquer programa que use `MSDIALOG`**
e recomendado para qualquer app pensado como desktop (ex.: e-Gov, GesCon).
Para forçar a GUI num binário já compilado sem essa flag, sem recompilar,
use a variável de ambiente `ADVPP_FORCE_GUI=1 ./programa` em tempo de
execução — mais fraca que `--gui` (não muda o subsistema Windows).

### Modo web (renderer no browser)

```bash
advplc serve programa.prw               # http://localhost:8080
advplc serve programa.prw --port 9000
advplc serve app.prw --tls-cert s.crt --tls-key s.key  # https:// TLS 1.3 híbrido
advplc serve programa.prw --watch       # hot reload ao salvar o fonte
advplc serve --apps ./apps --home inicio  # vários programas num servidor
advplc serve ./fontes --main U_MinhaTela  # projeto (repositório): tela + REST de todos os fontes
advplc serve --X-Polio UI-app ./meu-app ./fontes  # app X-Polio externo + REST dos fontes
```

Com `--apps <dir>`, cada `<dir>/<nome>.prw` (ou `.tlpp`) vira o app
`/app/<nome>`, e `--home <nome>` escolhe o app de `/`. Cada janela é uma
sessão com VM própria (multitarefa real); o app é compilado na primeira
abertura e recompilado quando o arquivo muda (sem `--watch`). Erro de
compilação aparece só na janela daquele app. O nome do app aceita apenas
letras, dígitos, `_` e `-` (nunca vira caminho de arquivo). Os programas
recebem `ADVPP_APPS_DIR` (caminho absoluto do diretório) para listar os
apps com `Directory()`, e um app abre outro com `PoApp:Open(cNome)`.

Executa o programa no servidor (mesma VM, mesmo banco `ADVPP.db`) e
renderiza a interface no browser com **X-Polio** (framework visual da
plataforma de referência), embutida no próprio binário — não precisa de Node, npm ou
cliente X-Polio. Cada aba/recarga do browser cria uma sessão com VM isolada
e conexão própria ao banco.

**Segurança do modo web.** Por padrão o servidor escuta só em `localhost`
(`ADVPL_SERVE_HOST=0.0.0.0` libera a rede). Toda requisição passa por uma
checagem de origem que bloqueia CSRF e DNS rebinding: o `Host` precisa ser
`localhost`/IP literal (ou um nome listado em `ADVPL_SERVE_HOST` /
`ADVPP_WEBUI_ALLOWED_HOSTS`, separados por vírgula) e o `Origin`, quando
presente, o mesmo host:porta. Acessando pela LAN por **nome** de máquina,
inclua-o: `ADVPP_WEBUI_ALLOWED_HOSTS=meu-servidor advplc serve x.prw`.
Limites: 64 sessões simultâneas e 8 novas por visitante
(`ADVPP_WEBUI_MAX_SESSIONS_PER_CLIENT`; atrás do túnel Cloudflare o visitante
é o `CF-Connecting-IP`), `/reply` só POST com até 8 MB, `/poui-asset` só
serve imagens. A porta
`--debug-port` (DAP) aceita só frames DAP puros — requisição HTTP vinda de
browser é recusada. Em produção exposta, `ADVPP_WEBUI_HIDE_LOG=1` tira do
browser o painel "Log técnico" (o `ConOut` vai só para o stdout do processo),
que mostraria detalhes internos — banco, migrações — a qualquer visitante.

**HTTPS com `--tls-cert`/`--tls-key`.** As duas flags (sempre juntas)
sobem o servidor em TLS 1.3 com handshake híbrido `X25519MLKEM768` —
o KEM pós-quântico negociado nativamente pelo Go, com fallback
`X25519`/`P256`. O certificado segue X.509 clássico (Ed25519 serve); a
resistência quântica está no acordo de chaves do handshake — alinhado ao
perfil CNSA-2. Para autenticidade PQ de ponta a ponta, assine tokens e
requests com os natives `PQC*` (ver `docs/pqcrypto.md`).

O que é renderizado:

| Recurso X-Polio | No browser |
|---------------|------------|
| `ConOut(...)` | Console em tempo real |
| `MsgInfo`/`MsgStop`/`MsgAlert`/`MsgYesNo`/`Alert` | Diálogos X-Polio que bloqueiam a execução até a resposta |
| `FWMBrowse():New()` + `SetAlias("SA1")` + `SetDescription(...)` + `Activate()` | **`po-table`** com colunas e títulos do dicionário SX3; Incluir/Editar abrem **`po-dynamic-form`** gerado do dicionário; Excluir faz soft-delete (`D_E_L_E_T_='*'`) |
| `DEFINE MSDIALOG` + `@ linha,coluna SAY/GET/BUTTON` + `ACTIVATE MSDIALOG` | Modal X-Polio montado por heurística de grade; o que o usuário digita nos `GET`s **volta para as variáveis** do programa |

Com `--watch` (ou `-w`), o fonte é recompilado a cada alteração e todas
as sessões do browser recarregam automaticamente; erro de compilação
aparece no console do browser sem recarregar.

A porta padrão pode ser fixada em `~/.advpp/advpp_config.json`
(`"webui_port": "9000"`) — configuração compartilhada entre todas as
ferramentas X-Polio.

Limitações atuais do MSDIALOG web: codeblocks não capturam variáveis
locais (`ACTION {|| oDlg:End()}` não fecha o diálogo — qualquer clique
de botão fecha após executar o `ACTION`); `VALID` por campo ainda não
dispara validação no servidor.

### Inspeção

```bash
advplc ast programa.prw       # imprime a AST
advplc bytecode programa.prw  # imprime o bytecode
advplc version                # versão do compilador
```

### Servidor RPC (`advplc rpc`)

Atende o `RpcConnect`/`CallProc` de outro X-Polio (ou da ponte `XPOLIOPONTE`), por HTTP, expondo funções de um fonte:

```bash
advplc rpc fonte.prw --allow U_MINHAFUNC,U_OUTRA
advplc rpc ./fontes --allow U_MINHAFUNC --addr 0.0.0.0 --port 1234 --tls-cert c.pem --tls-key k.pem
```

| Opção | Descrição |
|-------|-----------|
| `--allow F1,F2` | Funções chamáveis (obrigatório; alternativa: variável `ADVPP_RPC_ALLOW`) |
| `--addr <ip>` | Endereço de escuta (padrão `127.0.0.1`) |
| `--port <n>` | Porta (padrão `1234`) |
| `--tls-cert` / `--tls-key` | Certificado e chave para HTTPS; informar os dois |

Segurança: só as funções da lista são chamáveis, e sem lista o servidor não sobe. Por padrão ouve apenas em `127.0.0.1`; para expor a outra máquina use `--addr`, de preferência com TLS e com `ADVPP_RPC_USER`/`ADVPP_RPC_PASS` (Basic auth exigida de quem chama). No cliente, `ADVPP_RPC_MAP="host:porta=urlBase"` aponta o `RpcConnect` para a URL. O protocolo binário do AppServer não é falado. Ver o Guia do Desenvolvedor, seção 4.17.

### Entrega a um compilador externo (`advplc deploy`)

Valida os fontes com o `check` do X-Polio e, só se todos passarem, chama o
compilador externo descrito num perfil. Serve para compilar no servidor de
aplicação do ERP pela ferramenta de linha de comando oficial dele, em qualquer
sistema operacional onde essa ferramenta exista. O X-Polio não gera o
repositório do servidor: só valida, monta o roteiro e repassa.

```bash
advplc deploy fonte1.prw fonte2.prw --perfil xpolio-deploy.ini
```

Perfil (`xpolio-deploy.ini` na pasta atual, se `--perfil` não for informado):

```ini
programa   = /caminho/do/compilador-externo
argumentos = cli {roteiro}
modelo     = roteiro.ini   ; opcional, relativo ao perfil
```

| Marca | Vira |
|-------|------|
| `{fontes}` | caminhos absolutos dos fontes, separados por vírgula |
| `{includes}` | pastas do `-I` e a de cada fonte, absolutas, separadas por `;` (ex.: `includes={includes};C:\totvs\includes` no modelo) |
| `{env:NOME}` | valor da variável de ambiente `NOME`; ausente = erro, nada é chamado |
| `{roteiro}` | (só em `argumentos`) arquivo temporário gerado do `modelo` |

O roteiro é gravado em CP1252, com permissão só do dono, e apagado no fim; por
isso senhas devem vir de `{env:...}`, nunca escritas no modelo. O código de
saída do `advplc deploy` é o do compilador externo; com o `check` falhando,
sai com 1 sem chamar nada. O compilador do Protheus sai com 0 mesmo
recusando o fonte (`Error C2090 File not found`): por isso, se a saída tiver
linha de erro (`Error C9999`, `C9999 Syntax Error`, `compilation failed`,
`Errors(n)`), o deploy sai com 1. A chave `erro = <expressão regular>` do
perfil troca essa regra.

O `-I` vale para o `check` do X-Polio; o compilador externo só usa as mesmas
pastas se o perfil ou o modelo tiver `{includes}` (sem a marca, o deploy
avisa). Sem isso, um include que só existe na pasta do `-I` passa no check e
é recusado pelo compilador do ERP.

### Criptografia PQ/T (`advplc crypto`)

O `advplc crypto` é a camada criptográfica versionada do X-Polio para
assinatura/autenticação, certificação operacional e cifragem de artefatos ou
transações. Ele expõe algoritmos tradicionais, pós-quânticos e híbridos PQ/T
sem negociação implícita: todo artefato declara `version` e `algorithm`.

- assinaturas: Ed25519/Ed448, ML-DSA-44/65/87, variantes SLH-DSA SHA2/SHAKE
- assinaturas composite: `ML-DSA-65+Ed25519`, `ML-DSA-87+Ed448`
- KEMs: ML-KEM-512/768/1024, X-Wing, X25519/X448/P-256/P-384/P-521
- KEMs composite: `ML-KEM-768+X25519`, `ML-KEM-1024+X448`
- envelope: KEM + SHA3-256 + AES-256-GCM

```bash
advplc crypto list

advplc crypto keygen --sig ML-DSA-65+Ed25519 \
  --private-out sig.private.json --public-out sig.public.json
advplc crypto keygen --kem X-Wing \
  --private-out kem.private.json --public-out kem.public.json

# assinatura/envelope "solos" (camada crua): exigem key file v1 —
# gere-o com --legacy-plaintext (inseguro; ver nota abaixo)
advplc crypto keygen --sig Ed25519 --legacy-plaintext \
  --private-out sig.v1.json --public-out sig.public.json
advplc crypto sign --key sig.v1.json --in transacao.bin --out transacao.sig
advplc crypto verify --key sig.public.json --in transacao.bin --sig transacao.sig

advplc crypto keygen --kem X-Wing --legacy-plaintext \
  --private-out kem.v1.json --public-out kem.public.json
advplc crypto seal --key kem.public.json --in segredo.bin --out segredo.envelope.json
advplc crypto open --key kem.v1.json --in segredo.envelope.json --out segredo.bin
```

**Key file v2 (cifrado) e v1 (legado):** `crypto keygen` grava a chave
privada no formato **v2 cifrado** — Argon2id + XChaCha20-Poly1305 sob
passphrase. A passphrase é resolvida por `--pass-env <var>`,
`--pass-file <path>` ou prompt sem eco no TTY (nunca argumento
posicional). `--public-out` é sempre o v1 em claro — chaves públicas não
são secretas. Os subcomandos da camada crua (`crypto sign|verify|seal|
open|certify|cert-verify`) leem apenas key files **v1**: para eles, gere
com `--legacy-plaintext` (inseguro, com aviso no stderr — mantido para
scripts antigos) ou use arquivos v1 já existentes. Os comandos que
consomem chaves v2 — `advplc sign`, `crypto cert issue`, `crypto crl
issue` e `exec --decrypt-key` — abrem a chave por URI `file:` e aceitam
as duas versões.

```bash
# migração de uma chave v1 em claro para o formato v2 cifrado
advplc crypto key-migrate --in sig.v1.json --out sig.private.json \
  --pass-env XPLIC_KEY_PASS

# certificado v2 (identidade xplic): raiz self-signed e elo com claims
advplc crypto cert issue --key file:root.key.json \
  --subject 'xpolio-root-2026' --subject-key root.public.json \
  --ttl 87600h --out root.cert.json
advplc crypto cert issue --key file:issuer.key.json \
  --subject 'app:billing' --subject-key leaf.public.json \
  --issuer-cert issuer.cert.json \
  --app-id billing --cap execute,db.write \
  --build '{"compiler":"advplc 4.13.0","commit":"a1b2c3"}' \
  --ttl 8760h --out app.xplic.json

# CRL v1 assinada (revogação por chave, escopo global)
advplc crypto crl issue --key file:issuer.key.json \
  --issuer-cert issuer.cert.json \
  --revoke 'sha3-256:fp1,sha3-256:fp2' \
  --reason key-compromise --out crl.d/issuer.crl.json

# interface v1 legada de certificação (mesmo algoritmo, sem claims)
advplc crypto certify --key sig.v1.json \
  --subject 'CN=automacao-xpolio' --subject-key sig.public.json \
  --ttl 720h --out cert.json
advplc crypto cert-verify --key sig.public.json --cert cert.json
```

Chaves privadas são gravadas com permissão `0600` e escrita atômica. Os
formatos são próprios do X-Polio e **não** são OpenPGP ou X.509 — nunca
`compileToken`. A seleção de pares híbridos e o combinador seguem os
RFCs 9794/9958/9980 como referência, com serialização explícita e
versionada. Chaves composite devem ser usadas somente como composite
completo, nunca separadas em componentes individuais. Detalhes, ameaças
cobertas e limites em `docs/pqcrypto.md`.

### Assinatura, cifragem e release de artefatos (`advplc sign`/`verify`/`encrypt`/`release`)

Sobre a camada `crypto` há um pipeline completo para os artefatos
compilados (`.bytecode`): trailer de assinatura, cifragem para um
destino, política de confiança local e manifesto de release.

**Trust store** — a verificação ancora em `~/.config/xpolio/trust.json`
(ou `--trust-store`): JSON com `roots` pinned por fingerprint
`sha3-256:` de chaves públicas e `policy` (`unsigned`:
`warn-allow`|`deny`, `revocation`: `best-effort`|`required`,
`min_signatures`: signatários distintos exigidos). Arquivo ausente usa a
política padrão — `warn-allow`, `best-effort`, 1 assinatura e nenhuma
raiz confiável. CRLs assinadas ficam em `crl.d/*.json` (`--crl-dir`).

```bash
# geração da chave de build + raiz de confiança (ver seção crypto)
advplc crypto keygen --sig ML-DSA-65+Ed25519 \
  --private-out build.key.json --public-out build.public.json \
  --pass-env XPLIC_KEY_PASS
advplc crypto cert issue --key file:build.key.json \
  --subject 'xpolio-root' --subject-key build.public.json \
  --ttl 87600h --out root.cert.json
# pina o fingerprint sha3-256 da chave em trust.json -> roots[]

# assinar na compilação ou carimbar um .bytecode legado (sem rebuild)
advplc compile app.prw -o app.bytecode \
  --sign --key file:build.key.json --chain certs.json [--require-sig]
advplc sign --in app.bytecode --key file:build.key.json --chain certs.json
advplc sign --in app.bytecode --key file:outra.key.json --append  # multi-sig

# verificar (contrato de exit codes 0-9 para CI)
advplc verify app.bytecode --trust-store trust.json --crl-dir crl.d/

# cifrar para um destino — encrypt-then-sign (a sig cobre o ciphertext)
advplc compile app.prw -o app.bytecode \
  --encrypt-for deploy.kem.pub.json --sign --key file:build.key.json
advplc encrypt --in app.bytecode --key deploy.kem.pub.json

# executar com verificação/decifragem
advplc exec app.bytecode --trust-store trust.json --crl-dir crl.d/
advplc exec app.bytecode --decrypt-key file:deploy.kem.json --pass-env XPLIC_KEY_PASS
advplc exec app.bytecode --allow-unsigned   # escape hatch sob unsigned=deny

# manifesto de release de um diretório (multi-sig; extras são só aviso)
advplc release manifest --dir dist/ --release-id v1.2.3 --exclude "*.sig"
advplc release sign --in dist/MANIFEST.xpsig.json --key file:rel.key.json --chain certs.json
advplc release verify --manifest dist/MANIFEST.xpsig.json --dir dist/ --trust-store trust.json
```

Regras importantes:

- **Sem trailer** o artefato é legado v0: `warn-allow` carrega com aviso;
  `deny` rejeita. **Com trailer** é sempre fail-closed — adulteração
  nunca rebaixa para legado (exceto a limitação documentada: bytes após o
  magic do EOF rebaixam a classificação; mitigue com `unsigned=deny`).
- `advplc verify` sai 0 (ok / warn-allow) ou 2-9 por diagnóstico
  (adulterado, assinatura inválida, untrusted, revogado, expirado, sem
  assinatura sob deny, assinaturas insuficientes, cifrado); 1 é o erro
  genérico. `advplc run` compila em memória e não passa pela política.
- Cifre antes de assinar (encrypt-then-sign); `encrypt` rejeita artefato
  já assinado.

Formatos, schemas JSON, exit codes detalhados e o modelo de ameaças
completo estão em `docs/pqcrypto.md`.

## Opções de Linha de Comando

| Opção | Descrição | Exemplo |
|-------|-----------|---------|
| `-I, --include <dir>` | Adiciona diretório de include (repetível) | `-I ./includes` |
| `-D, --define <k=v>` | Define símbolo do preprocessador | `-D DEBUG=1` |
| `--ui` | Habilita interface gráfica (Fyne) | `--ui` |
| `--headless` | Desabilita UI (padrão) | `--headless` |
| `--db <backend>` | Backend de banco: sqlite (padrão) | `--db sqlite` |
| `--db-path <path>` | Caminho do banco SQLite | `--db-path dados.db` |
| `--port <n>` | Porta do modo web (`serve`) | `--port 9000` |
| `-w, --watch` | Hot reload no modo web (`serve`) | `--watch` |
| `-o <file>` | Arquivo de saída (compile/build) | `-o saida.bytecode` |
| `--allow <F1,F2>` | `rpc`: funções permitidas | `--allow U_MINHAFUNC` |
| `--addr <ip>` | `rpc`: endereço de escuta (padrão `127.0.0.1`) | `--addr 127.0.0.1` |
| `--tls-cert <path>` / `--tls-key <path>` | `serve`/`rpc`: certificado e chave HTTPS | `--tls-cert c.pem --tls-key k.pem` |
| `--gui` | `build`: fixa app desktop (janela Fyne sempre; no Windows sem subsistema console) — obrigatório para `MSDIALOG` | `--gui` |
| `--sign` | `compile`: assina o `.bytecode` gerado (exige `--key`; mesmo fluxo de `advplc sign`) | `--sign --key file:k.json` |
| `--key <uri>` | `sign`/`compile --sign`: URI da chave do signer (`file:path` ou `file:///abs/path`) | `--key file:build.key.json` |
| `--chain <path>` | `sign`/`compile --sign`: JSON array de certificados (folha→raiz) embutido no trailer | `--chain certs.json` |
| `--require-sig` | `sign`/`compile --sign`: marca o artefato como exigindo assinatura válida no loader | `--require-sig` |
| `--pass-env <var>` | passphrase da chave via variável de ambiente (key file v2) | `--pass-env XPLIC_KEY_PASS` |
| `--pass-file <path>` | passphrase da chave via arquivo (mutuamente exclusivo com `--pass-env`) | `--pass-file pass.txt` |
| `--trust-store <path>` | `exec`/`verify`/`release verify`: trust store JSON (default `~/.config/xpolio/trust.json`) | `--trust-store prod.json` |
| `--crl-dir <dir>` | `exec`/`verify`/`release verify`: diretório com CRLs `*.json` | `--crl-dir crl.d/` |
| `--allow-unsigned` | `exec`: aceita artefato sem assinatura mesmo sob `policy.unsigned=deny` | `--allow-unsigned` |
| `--encrypt-for <path>` | `compile`: cifra o `.bytecode` para esta chave pública KEM — cifre antes de `--sign` (encrypt-then-sign) | `--encrypt-for deploy.kem.pub.json` |
| `--decrypt-key <uri>` | `exec`: URI da chave KEM privada para artefatos cifrados (passphrase via `--pass-env`/`--pass-file`/TTY) | `--decrypt-key file:deploy.kem.json` |

### Banco de dados compartilhado

Sem `--db-path`, o runtime resolve o banco na mesma ordem de todas as
ferramentas X-Polio: variável `ADVPP_DB` → config `~/.advpp/advpp_config.json`
(só se esse arquivo já existir) → banco local `./advpp.db` no diretório de
trabalho atual, criado automaticamente. Assim `DBSelectArea`/`DBSeek`/
`RecCount`/`RetSqlName` etc. já funcionam sem nenhuma configuração prévia,
e enxergam exatamente o mesmo banco que o AdvEditor (rodado no mesmo
diretório) usa para criar/editar tabelas.

### Encoding CP-1252

Fontes em CP-1252 (padrão) são detectados e convertidos
automaticamente para UTF-8 por conversor interno 100% Go — não há
dependência do `iconv` e o comportamento é idêntico em Linux, Windows e macOS.

## Sintaxe X-Polio

### Estrutura Básica

```xbase
// Comentário de linha
/* Comentário de bloco */

#include "totvs.ch"

function NomeFuncao(param1, param2)
    local nVar1 := 0
    local cVar2 := ""
    
    // Código da função
    nVar1 := param1 + param2
    
return nVar1
```

### User Functions

```xbase
user function NomeUF(param1)
    local nResult := 0
    
    // Código da user function
    nResult := param1 * 2
    
return nResult
```

### Variáveis

```xbase
// Variáveis locais
local nNumero := 0
local cTexto := "Hello"
local dData := Date()
local lLogico := .T.
local aArray := {}

// Variáveis privadas
private nPrivado := 0

// Variáveis públicas
public nPublico := 0
```

### Estruturas de Controle

```xbase
// If/Else
if nValor > 10
    Alert("Maior que 10")
else
    Alert("Menor ou igual a 10")
endif

// Do While
do while nContador < 10
    nContador++
enddo

// For
for nI := 1 to 10
    Alert(Str(nI))
next nI

// Case
do case
case nOpcao == 1
    Alert("Opção 1")
case nOpcao == 2
    Alert("Opção 2")
otherwise
    Alert("Outra opção")
endcase
```

### Funções de Manipulação de Dados

```xbase
// Database
dbSelectArea("SA1")
dbSeek("001")
dbSkip()
dbGoTop()
dbGoBottom()

// Queries
TCQuery("SELECT * FROM SA1 WHERE A1_FILIAL = '01'")

// Área de trabalho sobre query (banco local --db-path, sem DbConnection)
cAlias := GetNextAlias()
DbUseArea(.T., "TOPCONN", TCGenQry(,, "SELECT A1_COD, A1_NOME FROM SA1"), cAlias, .F., .T.)
While !(cAlias)->(Eof())
    ConOut((cAlias)->A1_NOME)
    (cAlias)->(DbSkip())
EndDo
(cAlias)->(DbCloseArea())
```

No banco local, `TCGenQry` materializa o resultado numa tabela de trabalho
`XPQ_<pid>_<n>`, apagada pelo `DbCloseArea`. Usado sozinho, `TCGenQry`
continua devolvendo o array de linhas. `DbUseArea` de uma tabela que não
existe é erro de execução.

### Comandos xBase

Os comandos do std.ch executam em SQLite, no motor remoto (`DbConnection`) e
no bridge DBAccess, com as cláusulas de escopo `FOR`, `WHILE`, `NEXT n`,
`RECORD n`, `REST` e `ALL`:

```xbase
USE SA1 ALIAS CLI NEW SHARED VIA "TOPCONN"
SET FILTER TO A1_EST == "SP"
REPLACE A1_NOME WITH Upper(A1_NOME) FOR !Empty(A1_NOME)
COUNT TO nQtd
SUM A1_SALDO TO nTotal WHILE A1_COD < "100"
LOCATE FOR A1_COD == "050"
SET RELATION TO A1_COD INTO SE1
GO TOP
SKIP 2
SEEK "001"
APPEND BLANK
COPY TO cli.txt SDF
SORT TO CLIORD ON A1_NOME
CLOSE CLI
```

Também `INDEX ON`, `SET INDEX/ORDER`, `DELETE`/`RECALL`, `PACK`, `ZAP`,
`APPEND FROM`, `COPY STRUCTURE`, `TOTAL`, `UPDATE`, `JOIN`, `LIST`/`DISPLAY`,
`STORE`, `RELEASE`, `SET ALTERNATE/PRINTER TO` e as abreviações de 4 letras
(`REPL`, `DELE`, `SELE`...). Sem `RecLock`, o `REPLACE` trava e grava
sozinho. Campo com nome em macro (`(cAlias)->&(cCampo)`, `M->&(cVar)`) lê e
grava normalmente. Um comando do std.ch numa forma que o compilador não
reconhece gera aviso no `advplc check`.

Bancos suportados pelo `DbConnection`/`DBSetDriver`: `POSTGRES`, `ORACLE`,
`MSSQL` e `MYSQL` (ou `MARIADB`), além do SQLite local e do DBAccess pelo
bridge.

### Comportamento igual ao Protheus

Medido no Protheus (build 7.00.210324P):

- **Método ou atributo inexistente** dá erro capturável: `Cannot find method
  CLASSE:METODO` (GenCode 13) e `invalid property NOME` (GenCode 14). Em
  JsonObject, chave nova se grava com colchetes (`oJson["chave"] := x`);
  `oJson:chave := x` com chave inexistente é erro.
- **`Str(n)` sem tamanho** põe 14 espaços antes de número positivo (13 antes
  de zero ou negativo). Para texto sem alinhamento, use `cValToChar(n)` ou
  `AllTrim(Str(n))`. `cValToChar` mostra até 8 casas decimais.
- **`^` e `**`** têm a precedência de `*`, `/` e `%`, da esquerda para a
  direita: `2*3^2` = 36, `8/2^2` = 16, `2^3^2` = 64, `-2^2` = -4. Use
  parênteses para a ordem matemática (`8/(2^2)`). O `advplc check` avisa onde
  a falta deles muda o valor (desde a 6.6.1).
- **`DbSeek`** sem achar a chave deixa a área em EOF; com `.T.` ou `SET
  SOFTSEEK ON` para no registro seguinte. Campo lido em EOF vale o branco do
  tipo (espaços, `0`, data vazia, `.F.`).
- **Campo inexistente** (`SA1->A1_XYZ`, na leitura ou na gravação) dá erro
  `invalid field name in Alias SA1->A1_XYZ` (GenCode 14). `FCount`,
  `FieldName`, `FieldPos` e `DbStruct` não enxergam `R_E_C_N_O_` nem
  `D_E_L_E_T_` numa tabela (num alias de query, `R_E_C_N_O_` aparece).
- **`oR`, `aND`, `nOt`** são nomes de variável comuns; `OR`/`AND` por extenso
  só são operador na mesma linha (ou depois de `;`).
- **`SubStr`** com início negativo conta do fim; **`Val`** entende `1e3` e
  `0x10`.

A lista completa das diferenças que restam está em
[`docs/LIMITACOES.md`](LIMITACOES.md).

## Diretivas `#pragma` de compatibilidade

Três diretivas valem do ponto em que aparecem até o fim do arquivo:

```advpl
#pragma TCSQLEXEC NUMERIC          // ou LOGICAL: retorno fixo de TCSqlExec
#pragma OPERADORES PROTHEUS        // ou XPOLIO: aritmética dos operadores
#pragma CALLPROC EXECUTA           // ou PROTHEUS: CallProc de Len, SubStr, Upper...
```

- `TCSQLEXEC`: sem a diretiva, o compilador decide o retorno (número ou lógico) pelo uso.
- `OPERADORES`: depois de `RpcSetEnv(cEmp, cFil)` vale a aritmética do Protheus (data + data soma os dias, data vazia vale 0, tipo misturado é erro `type mismatch`); fora dele, a do X-Polio. A diretiva força uma ou outra.
- `CALLPROC`: `PROTHEUS` (padrão) devolve Nil para funções embutidas do compilador, como o Protheus; `EXECUTA` as executa.

Valor inválido é erro de compilação. Mais detalhes no Guia do Desenvolvedor, seção 4.16.

## Comandos customizados (`#xcommand`/`#command`/`#xtranslate`/`#translate`)

O pré-processador expande de verdade comandos customizados definidos em
headers `.ch`, no estilo do pré-processador do Clipper — não é só
sintaxe reconhecida e descartada.

```xbase
#command STORE HEADER <cA> TO <aH> [FOR <for>] ;
      => SX3->(dbSetOrder(1)) ;
       ; SX3->(DBEval({|| AaDd(<aH>,{SX3->X3_CAMPO})}, {|| PLSCHKNIV(<for>) }))

STORE HEADER "SA1" TO aHead FOR MeuFiltro()
// expande para: SX3->(dbSetOrder(1)) ; SX3->(DBEval({|| AaDd(aHead,{SX3->X3_CAMPO})}, {|| PLSCHKNIV(MeuFiltro())}))
```

### Sintaxe do padrão (lado esquerdo do `=>`)

| Elemento | Significado |
|----------|-------------|
| `PALAVRA` | Literal, casado sem diferenciar maiúsculas/minúsculas |
| `<nome>` | Captura o que aparecer até o próximo literal esperado |
| `<nome,...>` | Captura uma lista (texto cru, vírgulas inclusas) |
| `[...]` | Grupo opcional — só é tentado se o primeiro literal dentro dele aparecer na posição atual |
| `[<nome:LITERAL>]` | Marcador de flag booleana (vira `<.nome.>` no resultado) |

### Sintaxe do resultado (lado direito do `=>`)

| Elemento | Significado |
|----------|-------------|
| `<nome>` | Substitui pelo texto capturado (vazio se a cláusula estava ausente) |
| `<{nome}>` | Vira `{\|\| texto}` se capturado, `NIL` se ausente — para condições `FOR`/`WHILE` |
| `<.nome.>` | `.T.` se capturado/flag presente, `.F.` caso contrário |
| `\[` / `\]` | Colchete literal no texto de saída |

Definições podem se espalhar por várias linhas físicas via continuação
com `;` no final — mesma convenção do código comum.

### Limitações conhecidas

- Casamento só no início da linha/statement (não no meio de uma
  expressão maior).
- Tokenização própria (não usa o lexer completo) — cobre bem os casos
  reais mais comuns, mas construções muito incomuns dentro dos
  argumentos capturados podem não ser preservadas perfeitamente.

## Sintaxe X-Polio

### Classes

```xbase
class MinhaClasse
    private:
        nValor := 0
        cNome := ""
    
    public:
        method New(nValor, cNome) constructor
        method GetValor()
        method SetValor(nValor)
        method GetNome()
        method SetNome(cNome)
endclass

method New(nValor, cNome) class MinhaClasse
    ::nValor := nValor
    ::cNome := cNome
return self

method GetValor() class MinhaClasse
return ::nValor

method SetValor(nValor) class MinhaClasse
    ::nValor := nValor
return
```

### Interfaces

```xbase
interface IMinhaInterface
    method Metodo1()
    method Metodo2()
endinterface

class MinhaClasse implements IMinhaInterface
    public:
        method Metodo1()
        method Metodo2()
endclass
```

**Limitação conhecida:** `interface...endinterface` é parseado como declaração
real (`InterfaceDecl`, com seus métodos). Já a cláusula `implements` na
`class` é aceita apenas sintaticamente — o X-Polio **não** valida que a classe
de fato implementa os métodos da interface, nem falha a compilação se algum
método faltar.

### Operadores

```xbase
class Numero
    private:
        nValor := 0
    
    public:
        method New(nValor) constructor
        method operator+(obj) // Sobrecarga de +
        method operator-(obj) // Sobrecarga de -
endclass

method operator+(obj) class Numero
    local nResult := Numero()
    nResult:SetValor(::nValor + obj:GetValor())
return nResult
```

### Try/Catch

```xbase
try
    // Código que pode gerar erro
    nResult := 10 / 0
catch e
    // Tratamento de erro
    Alert("Erro: " + e:Message())
finally
    // Sempre executado
    Alert("Fim")
endtry
```

### JSON Inline

```xbase
local jData := {
    "nome": "João",
    "idade": 30,
    "ativo": true
}

local cNome := jData["nome"]
local nIdade := jData["idade"]
```

### Namespaces

```xbase
namespace MeuNamespace

class MinhaClasse
    // ...
endclass

endnamespace

// Uso
local obj := MeuNamespace.MinhaClasse()
```

Funções de um namespace são chamadas pelo nome qualificado, no mesmo fonte
ou em outro arquivo do projeto quando o `advplc serve` recebe um diretório
(os comandos `run`, `build` e `rpc` compilam um fonte só):

```xbase
namespace minha.lib
User Function Soma(a, b)
Return a + b

// em outro fonte
nRet := minha.lib.U_Soma(2, 3)     // User Function
using namespace minha.lib
nRet := U_Soma(2, 3)                // sem qualificar, pelo using
```

`bSETGET(x)` gera o bloco `{|u| If(PCount() == 0, x, x := u)}` sobre Local,
Private, campo, elemento de array ou `::prop`. O núcleo `tlpp.*` traz
`tlpp.ffunc`, `tlpp.call`, a classe `tlpp.regex.Regex` e os asserts do ProBat
(`tlpp.probat.assertEquals` e demais).

### AdvPL ASP (`.aph`)

Um arquivo `Nome.aph` compila como a função `H_Nome()`, que devolve o HTML.
`<% código %>` executa AdvPL, `<%= expr %>` insere o valor (regra de
`cValToChar`), e as variáveis `Private` de quem chama são visíveis. Cada linha
de saída termina em CRLF. `advplc run/check/compile/deploy` aceitam `.aph`, e
o `advplc serve` de um diretório o inclui no projeto.

```html
<html><body>
<% For nI := 1 To Len(aItens) %>
  <p><%= aItens[nI] %></p>
<% Next %>
</body></html>
```

### Tipagem

```xbase
// Tipos explícitos
function Soma(n1: numeric, n2: numeric): numeric
return n1 + n2

// Inferência de tipos
local nValor := 10 // numeric
local cTexto := "Hello" // character
```

### Parâmetros Nomeados

```xbase
function MinhaFuncao(p1, p2, p3)
    // ...
return

// Chamada com parâmetros nomeados
MinhaFuncao(p3=10, p1=20, p2=30)
```

## Erros Comuns de Compilação

### Erros de Sintaxe

**Erro: Esperado ';'**
```xbase
// Errado
local nVar := 0

// Correto
local nVar := 0;
```

**Erro: Parênteses não fechados**
```xbase
// Errado
if nValor > 10
    Alert("Maior"

// Correto
if nValor > 10
    Alert("Maior")
endif
```

### Erros de Tipo

**Erro: Tipo incompatível**
```xbase
// Errado
local nNumero := "texto" // string em vez de número

// Correto
local nNumero := 10
local cTexto := "texto"
```

### Erros de Escopo

**Erro: Variável não declarada**
```xbase
// Errado
nValor := 10 // variável não declarada

// Correto
local nValor := 10
```

### Erros de Include

**Erro: Arquivo não encontrado**
```xbase
// Errado
#include "arquivo_inexistente.ch"

// Correto
#include "totvs.ch"
```

## Performance

O compilador é otimizado para fontes reais: um arquivo de
~574KB compila em ~0,1s e um lote de 300 fontes reais é verificado em
~1,2s com `advplc check` paralelo (1 worker por CPU).

Não há níveis de otimização configuráveis — o bytecode gerado é único.

## Multi-thread no runtime

### StartJob

```xbase
// StartJob(cFunc, cEnv, lWait, params...)
StartJob("U_Worker", "ENV", .F., "parametro")   // assíncrono
StartJob("U_Worker", "ENV", .T., "parametro")   // síncrono (bloqueia)
```

Cada job roda em uma VM isolada (memória própria, como um work process
do servidor de aplicação) com sua própria conexão ao banco SQLite compartilhado.
As variáveis globais (`PutGlbValue`/`GetGlbValue`, `PutGlbVars`/`GetGlbVars`,
`VarSetUID` e família) são compartilhadas entre o processo, os jobs e as
requisições REST — é por elas que threads trocam dados. `GetGlbVars(cNome,
@xVar)` grava na variável uma cópia do que o `PutGlbVars` guardou (alterar a
cópia não muda a global) e devolve `.F.` se o nome não existe.
`ClearGlbValue` aceita curinga (`"T_*"`) e devolve quantas apagou;
`MemGlbSize()` dá os bytes ocupados; `TimeGlbValue(cNome)` dá -1 se o nome
não existe.
Jobs assíncronos pendentes são aguardados antes de o processo encerrar,
exceto quando a função principal termina com erro: aí o processo sai na hora
com código ≠ 0 (um job infinito não o prende vivo).

### FWGridProcess

Processamento em grid com pool de threads (ver documentação técnica de referência):

```xbase
oGrid := FWGridProcess():New("ROTINA", "Titulo", "Descricao", Nil, "", "U_GridWk", .T.)
oGrid:SetThreadGrid(4)              // pool de 4 threads
For nX := 1 To 100
    If !oGrid:CallExecute(nX)       // despacha p/ o pool (backpressure)
        Exit                        // .F. = StopExecute() foi chamado
    EndIf
Next nX
oGrid:Activate()                    // espera as threads terminarem
If oGrid:IsFinished()
    ConOut("ok")
EndIf
```

O `bProcess` (rotina principal) e o bloco do `SetAfterExecute` rodam na
thread da rotina e enxergam as `Private` dela (o `oGrid` do padrão do TDN);
só as execuções de `CallExecute` vão para threads isoladas.

Métodos suportados: `New`, `Activate`, `Execute`, `DeActivate`,
`SetThreadGrid`, `SetMaxThreadGrid`, `CallExecute`, `StopExecute`,
`IsFinished`, `SetAbort`, `SetAfterExecute`, `SetMeters`, `SetMaxMeter`,
`SetIncMeter`, `SetNoParam`, `SaveLog`, `GetLastLog`.
A interface gráfica de configuração não é reproduzida
(runtime headless); a semântica de processamento é completa.

## Motor de inferência LLM (classe `LLM`)

O X-Polio embute um motor de inferência para modelos de linguagem
quantizados em **I2_S** (pesos ternários -1/0/+1, formato BitNet) ou,
desde v4.0.0, em **Q4_K/Q6_K** (ex.: conversões `Q4_K_M` como MiniCPM),
escrito inteiramente em Go — sem CGO, sem `llama.cpp`, sem
dependências de terceiros. Compila e roda de forma idêntica em Linux,
Windows e macOS (amd64/arm64).

### Exemplo

```xbase
User Function LlmDemo()
    Local oLLM
    Local cModelo := "/caminho/Falcon3-3B-Instruct-1.58bit/ggml-model-i2_s.gguf"

    oLLM := LLM():New(cModelo)
    ConOut(oLLM:Generate("The capital of France is", 6, 0))
    oLLM:Close()
Return
```

### Métodos

| Método | Parâmetros | Retorno | Descrição |
|--------|-----------|---------|-----------|
| `New` | `cCaminhoGGUF` | `Object` (self) | Carrega o modelo e o tokenizer. Pode levar alguns segundos (o arquivo GGUF tem tipicamente 1-2GB). |
| `Generate` | `cPrompt, nMaxTokens, nTemperatura` | `Character` | Roda o prompt pela rede e amostra até `nMaxTokens` novos tokens. `nTemperatura<=0` faz amostragem gulosa (greedy, determinística); a chamada **bloqueia** até terminar ou encontrar o token de fim de sequência. |
| `Tokenize` | `cTexto` | `Array` | Retorna os token ids (números) do texto, via BPE byte-level. |
| `Decode` | `aTokens` | `Character` | Converte um array de token ids de volta em texto. |
| `Close` | — | `Nil` | Libera o arquivo do modelo. |

### Arquitetura suportada

Arquitetura GGUF `general.architecture = "llama"` (é o caso do BitNet
original convertido para essa arquitetura, de conversões como o
`Falcon3-3B-Instruct-1.58bit`, e de conversões `Q4_K_M`/`Q6_K` como o
MiniCPM5-2B) ou `"minicpm"` (com as escalas muP próprias, quando
presentes no GGUF). Pesos de camada em **I2_S**, **F16**, **Q4_K** ou
**Q6_K** — decidido pelo tipo real de cada tensor, não precisa ser
uniforme no arquivo (ex.: camadas em Q4_K com `token_embd`/`output` em
Q6_K, como o MiniCPM5-2B-Q4_K_M). Não suporta (ainda) a arquitetura
customizada `bitnet-b1.58` (que tem normas extras "SubLN" no grafo),
outras arquiteturas (Qwen, Mistral, modelos com sliding-window
attention, etc.), F32, nem os demais k-quants (Q2_K/Q3_K/Q5_K/Q8_K
etc.) — ver `pkg/llm/model.go`.

### Desempenho e SIMD

O kernel do produto escalar ternário usa **AVX2** em CPUs amd64 que o
suportam (detecção via CPUID em tempo de execução — sem AVX2, ou fora
de amd64, cai automaticamente para um caminho escalar puro em Go,
idêntico em resultado, só mais lento). Matmuls e atenção são
paralelizados por faixa de linhas/cabeças via goroutines
(`runtime.GOMAXPROCS`). Referência: ~5s/token no Falcon3-3B-1.58bit em
8 núcleos com AVX2.

### Validação

O motor foi validado **token a token** contra o `llama.cpp` de
referência (mesmo algoritmo do BitNet oficial) — ver
`pkg/llm/validate_test.go`. Rode `go test ./pkg/llm/...` (sem
`-short`) para reproduzir, desde que tenha o modelo e um binário
`llama-cli` de referência disponíveis localmente.

### Limitações conhecidas

- Sem streaming: `Generate` só devolve o texto completo ao final.
- Pré-tokenizador simplificado: não replica o split dígito-a-dígito
  específico do pré-tokenizador "falcon3" do llama.cpp (só afeta
  números com mais de um dígito).
- Uma sessão (`Context`) por objeto `LLM`; sem suporte a múltiplas
  sequências simultâneas na mesma chamada.

## Servidor MCP (classe `MCPServer`)

O X-Polio fala **MCP (Model Context Protocol)** nativamente — um servidor
que expõe funções X-Polio como "tools" que qualquer cliente MCP
(Claude, outros agentes de IA) pode listar e chamar via JSON-RPC 2.0
sobre stdio. Diferente do suporte a REST (`WSRESTFUL`/`WSSERVICE`/
`@Get`/`@Post`), que hoje só **reconhece a sintaxe** e a descarta (sem
subir servidor HTTP nem despachar nada — ver seção de Sintaxe X-Polio), o
`MCPServer` **executa de verdade**.

### Exemplo

```xbase
User Function McpDemo()
    Local oMCP := MCPServer():New("meu-servidor", "1.0.0")

    oMCP:AddTool("soma", "Soma dois números", ;
        '{"type":"object","properties":{"a":{"type":"number"},"b":{"type":"number"}},"required":["a","b"]}', ;
        "ToolSoma")

    oMCP:Serve() // bloqueia lendo stdin / escrevendo stdout
Return

User Function ToolSoma(oArgs)
Return cValToChar(oArgs:A + oArgs:B)
```

Rode com `advplc run mcp_demo.prw` — não precisa de nenhum comando
novo de CLI. O processo vira um servidor MCP: qualquer cliente que
fale o protocolo (ex.: via `stdio_client` do SDK oficial) pode se
conectar via stdin/stdout do processo.

### Métodos

| Método | Parâmetros | Descrição |
|--------|-----------|-----------|
| `New` | `cNome, cVersao` | Cria o servidor (nome/versão aparecem no handshake `initialize`) |
| `AddTool` | `cNome, cDescricao, cSchemaJSON, cNomeFuncao` | Registra uma tool. `cSchemaJSON` é o JSON Schema dos parâmetros (pode ser `""` para aceitar qualquer objeto). `cNomeFuncao` é o nome de uma User Function que recebe **um objeto** com os argumentos da chamada (`oArgs:CAMPO`, em maiúsculas) e devolve o texto do resultado. |
| `Serve` | — | Sobe o loop de mensagens JSON-RPC sobre stdio. **Bloqueia** até o cliente fechar a conexão (EOF no stdin). Redireciona `ConOut`/console para stderr automaticamente, para não misturar saída de depuração com as mensagens do protocolo no stdout. |

### Isolamento de execução

Cada `tools/call` roda a função registrada em uma **VM isolada**
(mesmo mecanismo do `StartJob`) — necessário porque `Serve()` já está
em execução no meio da VM principal quando uma chamada chega; invocar
a função direto na mesma VM corromperia a pilha de chamadas em
andamento.

### Protocolo suportado

`initialize`, `notifications/initialized`, `tools/list`, `tools/call`,
`ping` — o essencial para expor tools. Não implementa `resources/*`,
`prompts/*` nem `sampling/*` (extensões do protocolo fora do escopo de
"tools", que é o caso de uso mais comum).

### Validação

Testado com o **SDK oficial em Python do MCP** (`stdio_client` +
`ClientSession`), não só com mensagens JSON-RPC feitas à mão — ver
`cmd/advplc/mcp_integration_test.go`.

## gRPC embarcado (classes `GRPCServer` e `tGrpc`)

O X-Polio embarca o framework [gRPC](https://grpc.io/) real
(`google.golang.org/grpc`) — tanto para **expor** quanto para
**consumir** serviços gRPC, com HTTP/2 e protobuf reais na wire.

### Servidor — `GRPCServer`

```xbase
User Function Ping(oParams)
    Local oResp := JsonObject():New()
    oResp["pong"] := "hello " + oParams["name"]
Return oResp

User Function GrpcDemo()
    Local oServer := GRPCServer():New()
    oServer:AddMethod("Echo", "Ping", "Ping") // serviço, método, função
    oServer:Serve(50051) // bloqueia
Return
```

X-Polio não tem como declarar tipos `.proto` estaticamente — por
isso `GRPCServer` define em runtime um único tipo de mensagem genérico
(`message JsonEnvelope { string json = 1; }`) reaproveitado por toda
RPC, com **Server Reflection habilitada**: qualquer cliente gRPC real
(`grpcurl`, um cliente `protoc`, ou o `tGrpc` deste mesmo compilador)
descobre e chama o serviço sem precisar de nenhum `.proto` gerado em
tempo de compilação. Os parâmetros chegam como `JsonObject`
(`oParams["campo"]`, acesso por colchete — case-sensitive, semântica
JSON) e o retorno da função vira o corpo JSON da resposta.

| Método | Descrição |
|--------|-----------|
| `New()` | Cria o servidor |
| `AddMethod(cServico, cMetodo, cFuncao)` | Registra a RPC (antes de `Serve()`) |
| `Serve([nPorta])` | Sobe o servidor (default `:50051`), bloqueia |
| `Shutdown()` | Encerra graciosamente |

### Cliente — `tGrpc`

```xbase
User Function GrpcClientDemo()
    Local oClient := tGrpc():New("smartlink.proto", "localhost", 50051)
    If oClient:isRunning()
        oClient:MsgContent := '{"name":"AdvPP"}'
        oClient:sendMessage()
    EndIf
Return
```

Abre uma conexão HTTP/2 real e descobre em runtime, via gRPC Server
Reflection, quais serviços/métodos o servidor alvo expõe — sem
precisar de `.proto` local. Testado ponta a ponta contra servidores
gRPC reais (inclusive `tGrpc` ↔ `GRPCServer` entre si). Detalhe
completo em `docs/_archive/tdn-known-limitations.md`.

## Integração com IDE

### VS Code (extensão X-Polio Compiler)

Com um `.prw`, `.prg` ou `.tlpp` aberto:

| Atalho | Faz |
|--------|-----|
| `F9` | roda o arquivo (`advplc run`) |
| `F5` | inicia o debug (breakpoints, passo a passo, variáveis); com o programa parado, continua |
| `Ctrl+Shift+F9` | compila para bytecode (`advplc compile`) |
| `Ctrl+F9` | gera o executável standalone (`advplc build --gui`) |
| `Ctrl+Alt+F9` | serve no navegador (`advplc serve`) |

`X-Polio: Check current file` (`advplc check`) fica na paleta de comandos.
O arquivo é salvo antes de cada comando. Detalhes no README da extensão
(`tools/vscode-advpl/README.md`).

### X-Polio IDE (`advpp-ide`)

Menu **Build**: Compile, Run, Compile and Run e Build standalone executable.
O resultado aparece no painel de saída da IDE.

## Projetos

Não há arquivo de projeto. Um projeto é uma pasta de fontes:

```bash
advplc serve ./fontes                 # todos os .prw/.prx/.tlpp/.aph da pasta, como um repositório
advplc check ./fontes/*.prw -I ./include -D DEBUG=1
advplc rpc ./fontes --allow U_MINHAFUNC
```

`-I` acrescenta pastas de include (a pasta do fonte sempre entra) e `-D`
define símbolos do pré-processador.

## Boas Práticas

### Nomenclatura

- **Funções**: Use `PascalCase` para funções
- **Variáveis**: Use `camelCase` para variáveis
- **Constantes**: Use `UPPER_CASE` para constantes
- **Classes**: Use `PascalCase` para classes

### Organização

```
projeto/
├── src/              # Arquivos fonte
│   ├── main.prw
│   └── functions.prw
├── include/          # Arquivos de cabeçalho (passe com -I include)
│   └── myheader.ch
└── build/            # Bytecode e executáveis gerados
```

### Comentários

```xbase
// Comentário de linha - use para explicações curtas

/*
 * Comentário de bloco
 * Use para explicações detalhadas
 */

/**
 * Documentação de função
 * @param nParam1 Descrição do parâmetro
 * @return Descrição do retorno
 */
function MinhaFuncao(nParam1)
    // ...
return
```

### Validação

```xbase
// Valide entradas
if Empty(cNome)
    Alert("Nome obrigatório")
    return .F.
endif

// Valide tipos
if ValType(nValor) != "N"
    Alert("Valor deve ser numérico")
    return .F.
endif
```

## Solução de Problemas

### Erro: Arquivo não encontrado

**Causa**: Caminho do arquivo incorreto

**Solução**:
```bash
# Verifique se o arquivo existe
ls -la arquivo.prw

# Use caminho absoluto
advplc /caminho/completo/arquivo.prw
```

### Erro: Include não encontrado

**Causa**: Diretório de include não configurado

**Solução**:
```bash
# Adicione diretório de include
advplc -I ./include arquivo.prw
```

### Erro: Memória insuficiente

**Causa**: Arquivo muito grande

**Solução**:
```bash
# Compile arquivos individualmente
advplc arquivo1.prw
advplc arquivo2.prw
```

### Erro: Sintaxe inválida

**Causa**: Erro de sintaxe no código

**Solução**:
```bash
# Use modo verboso para detalhes
advplc -v arquivo.prw

# Verifique linha indicada no erro
```

## Performance

### Tempo de Compilação

- **Arquivo pequeno** (< 100 linhas): < 50ms
- **Arquivo médio** (100-1000 linhas): < 200ms
- **Arquivo grande** (> 1000 linhas): < 1s

### Tamanho do Bytecode

- **Arquivo pequeno**: ~1KB
- **Arquivo médio**: ~10KB
- **Arquivo grande**: ~100KB

### Otimizações de Performance

- Compile apenas arquivos modificados
- Use include paths corretos
- Evite includes desnecessários

## Exemplos Completos

### Exemplo 1: Hello World

```xbase
#include "totvs.ch"

function Hello()
    Alert("Hello, World!")
return
```

### Exemplo 2: Função Matemática

```xbase
function Soma(n1, n2)
    local nResult := 0
    
    nResult := n1 + n2
    
return nResult
```

### Exemplo 3: Manipulação de Banco

```xbase
function ConsultaCliente(cCod)
    local cNome := ""
    
    dbSelectArea("SA1")
    dbSeek(cCod)
    
    if Found()
        cNome := SA1->A1_NOME
    endif
    
return cNome
```

### Exemplo 4: Classe X-Polio

```xbase
class Pessoa
    private:
        cNome := ""
        nIdade := 0
    
    public:
        method New(cNome, nIdade) constructor
        method GetNome()
        method SetNome(cNome)
        method GetIdade()
        method SetIdade(nIdade)
endclass

method New(cNome, nIdade) class Pessoa
    ::cNome := cNome
    ::nIdade := nIdade
return self

method GetNome() class Pessoa
return ::cNome

method SetNome(cNome) class Pessoa
    ::cNome := cNome
return
```

## Referência de Comandos

### Comandos Rápidos

```bash
# Verificar a sintaxe (vários arquivos)
advplc check a.prw b.prw

# Compilar e executar
advplc run arquivo.prw

# Compilar para bytecode e executar o bytecode
advplc compile arquivo.prw -o arquivo.bytecode
advplc exec arquivo.bytecode

# Pasta inteira como um projeto, no navegador
advplc serve ./src

# Executável standalone
advplc build arquivo.prw -o arquivo

# Include e define
advplc run arquivo.prw -I ./include -D DEBUG=1

# Mostrar versão
advplc --version

# Mostrar ajuda
advplc --help
```

## Conclusão

O AdvPlc é um compilador poderoso e flexível para X-Polio, suportando tanto a sintaxe clássica quanto as extensões modernas. Com este manual, você deve ser capaz de compilar código fonte, otimizar performance e resolver problemas comuns de compilação.

Para mais informações, visite a documentação oficial em https://github.com/peder1981/X-Polio.
