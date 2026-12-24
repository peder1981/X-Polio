---
name: x-polio-deploy
description: Publica a extensão x-polio no VS Marketplace + Azure DevOps e faz deploy do toolchain X-Polio (advplc/adveditor/advpp-ide/advpp-dbapi-bridge) nas máquinas do operador (laptop-peder, homelab Proxmox e LXCs via pct). Use quando pedirem "publicar no Marketplace", "deploy do X-Polio nas máquinas", "atualizar advplc nos LXCs".
---

# x-polio-deploy — publish + deploy do toolchain

Pré-condição: a release já existe no GitHub (ver skill `x-polio-release`).
Esta skill assume versão `X.Y.Z` — substitua nos comandos.

## Pré-requisitos

- `gh` autenticado (para baixar a release e abrir PRs). O repo
  `peder1981/X-Polio` é **público**: os assets da release baixam sem token.
- `VSCE_PAT` no ambiente (PAT do Azure DevOps — serve tanto para o
  Marketplace quanto para a org `advpp-dev`).
- `vsce` em `~/.holaboss/node/bin/vsce`.
- SSH: alias `homelab-lan` (192.168.1.14, root) é o host Proxmox e
  ProxyJump dos LXCs. `pct exec`/`pct push` dispensam SSH nos containers.
- **REGRA #1**: consultar Joplin (`Agentes > _Mem0`) antes e persistir ao final.

## 1. VS Marketplace

```bash
gh release download vX.Y.Z -R peder1981/X-Polio -p 'x-polio-X.Y.Z.vsix' -D /tmp/vsix --clobber
~/.holaboss/node/bin/vsce publish --packagePath /tmp/vsix/x-polio-X.Y.Z.vsix
# publisher: PederMunksgaard; listing: PederMunksgaard.x-polio
# upload ~80MB — rodar em background e confirmar com:
vsce show PederMunksgaard.x-polio
```

O `vsce show` pode levar ~10 min para listar a versão nova. Conferência
pública (sem token), que é o que o usuário final vê:

```bash
curl -s -X POST https://marketplace.visualstudio.com/_apis/public/gallery/extensionquery \
  -H 'Content-Type: application/json' -H 'Accept: application/json;api-version=3.0-preview.1' \
  -d '{"filters":[{"criteria":[{"filterType":7,"value":"PederMunksgaard.x-polio"}]}],"flags":914}'
# versions[0].version == X.Y.Z e flags "validated, public"
```

## 2. Azure DevOps (dev.azure.com/advpp-dev/X-Polio)

Projeto `X-Polio` contém feed de artifacts **`x-polio`** (criar se não
existir via API `feeds`). O `.vsix` é publicado como **universal package**
`x-polio@X.Y.Z` via ArtifactTool (sem `az` CLI):

```bash
# 1) metadado do ArtifactTool: host vsblob, Basic com PAT (o endpoint
#    dev.azure.com com Bearer responde 404). O JSON traz version e uri.
curl -fsS -u ":$VSCE_PAT" \
  "https://vsblob.dev.azure.com/advpp-dev/_apis/clienttools/ArtifactTool/release?osName=Linux&arch=AMD64&api-version=7.1-preview.1" \
  -o /tmp/at/meta.json
# 2) baixar o zip da "uri" do JSON e extrair (python3 -m zipfile -e at.zip tool)
# 3) publicar — CLI 0.2.592+: --package-name/--package-version e o PAT por
#    --patvar (nome da variável de ambiente, nunca o valor):
/tmp/at/tool/artifacttool universal publish \
  --service https://dev.azure.com/advpp-dev --patvar VSCE_PAT --project X-Polio \
  --feed x-polio --package-name x-polio --package-version X.Y.Z \
  --description "X-Polio extension vX.Y.Z" --path /tmp/vsix/x-polio-X.Y.Z.vsix
# ATENÇÃO: --project é flag separada; não embutir na URL de --service.
# --name/--version e VSS_NUGET_EXTERNAL_FEED_ENDPOINTS não existem mais
# ("Unrecognized option '--name'"). O "-?" desta CLI não lista as opções.
# A ferramenta envia telemetria própria (ApplicationInsights) à Microsoft.
# Conferir (curl -u ":$VSCE_PAT"):
#   https://feeds.dev.azure.com/advpp-dev/X-Polio/_apis/packaging/Feeds/x-polio/packages?packageNameQuery=x-polio&api-version=7.1
```

## 3. Deploy das máquinas

Baixar uma vez: `x-polio-X.Y.Z-linux-amd64.tar.gz` (pacote nativo, 4
binários) e extrair em `/tmp/vXYZ/`.

### laptop-peder (local)

```bash
cd ~/.local/bin && for b in advplc adveditor advpp-ide advpp-dbapi-bridge; do
  cp -a $b $b.bak-$(date +%Y%m%d) && cp /tmp/vXYZ/$b $b.new && chmod 755 $b.new && mv $b.new $b
done   # .new + mv: o xotvs do usuário roda o advplc (ETXTBSY num cp direto)
systemctl --user restart xotvs xotvs-carteira
```

O `/usr/bin/advplc` do laptop é do .deb `x-polio` 6.1.3 (conferido em
2026-12-23 com `dpkg -s x-polio`); trocar exige sudo do operador, então fica
de fora. O PATH usa `~/.local/bin` primeiro.

### homelab (Proxmox host)

Binários em **dois** lugares: `/usr/bin/{advplc,adveditor,advpp-ide}` e
`/usr/local/bin/{advplc,advpp-dbapi-bridge}` — atualizar ambos, com
`.bak-<data>` antes (mesmo padrão `.new` + `mv`). Serviço: `xotvs.service`
(roda `/usr/local/bin/advplc`) — reiniciar.

Copiar os binários para `homelab-lan:/tmp/<dir>/` junto com um
`sha256sum` gerado localmente e conferir lá com `sha256sum -c` antes de
instalar. Ao final, conferir de novo o sha256 de **cada caminho**
instalado (host e CTs) contra o da release.

### LXCs (via pct, sem SSH)

Inventário de containers com advplc (probe: `pct list` + caminho absoluto
— `pct exec` tem PATH mínimo sem `/usr/local/bin`):

| CT | Nome | Caminhos |
|----|------|----------|
| 100 | pbs | `/usr/local/bin/{advplc,advpp-dbapi-bridge}` |
| 101 | ernesto | `/usr/bin/{advplc,adveditor,advpp-ide,advpp-dbapi-bridge}` + `/usr/local/bin/{advplc,advpp-dbapi-bridge}` |
| 103 | jurstat | `/usr/local/bin/{advplc,advpp-dbapi-bridge}` |
| 104 | blu | `/usr/local/bin/{advplc,advpp-dbapi-bridge}` |
| 105 | gescon | `/opt/advpp/{advplc,adveditor,advpp-ide,advpp-dbapi-bridge}` + `/usr/local/bin/{advplc,advpp-dbapi-bridge}` |
| 106 | geban | `/usr/local/bin/{advplc,advpp-dbapi-bridge}` |

108/109 não têm advplc (107 não existe hoje). CT102 não existe mais —
ignorar eventual alias `lxc102` no ssh config. Inventário conferido em
2026-12-21; refazer o probe a cada deploy (os 10 caminhos possíveis com
`[ -e ]` dentro de cada CT), em vez de confiar nesta tabela.

`pct list`/`pct exec` imprimem `vm N - unable to parse config: name=eth0,…`
para 100/101/103/104/106 — pré-existente e inofensivo; filtrar com
`grep -v "unable to parse"`.

Para cada CT: `scp` dos binários p/ `homelab:/tmp/`, então:

```bash
# backup dentro do CT + push + permissão
pct exec CT -- cp -a DST DST.bak-$(date +%Y%m%d)
pct push CT /tmp/advplc DST
pct exec CT -- chmod 755 DST
```

**ETXTBSY**: `pct push` falha com "Text file busy" se um serviço estiver
rodando o binário. Solução: `pct push CT /tmp/advplc DST.new` e
`pct exec CT -- mv DST.new DST` (rename sobre binário em uso funciona).

## 4. Restart + validação de serviços

Serviços que rodam `advplc serve/run` mantêm o inode antigo — **reiniciar**:

| Serviço | CT | Healthcheck |
|---|---|---|
| `xotvs.service` | 100, 101, 104, 105, 106 (+ host e laptop) | `systemctl is-active`; altura no log |
| `sac-mock.service` (`/bin/advplc serve`, :18820) | 101 | `curl localhost:18820/` → 200 |
| `gescon.service` | 105 | `curl -k https://localhost:8080/` → 200 (TLS) |
| `geban.service` (GEBTUI :8082) | 106 | `curl -k https://localhost:8082/` → 200 (TLS) |
| `gebweb.service` (GEBWEB :8090) | 106 | `curl :8090/api/health` → JSON ok; `/`→404 é normal |

Só esses rodam o advplc como serviço contínuo. `geban-schedule.service`
(CT106) também roda `/usr/local/bin/advplc`, mas é oneshot disparado por
`geban-schedule.timer`: não reiniciar; a próxima execução já pega o binário
novo. No CT106, `geban-proxy` (:8081, binário próprio),
`geban-periferico`, `geban-emu-*` (python) e `gebansocat` não precisam de
restart — `curl :8081/` → 200 serve só de conferência do conjunto.
geban-periferico (:9100) responde 426 — protocolo, não erro.

Descobrir os serviços pelo `ExecStart` (`systemctl show <u> -p ExecStart`),
não por esta tabela. Rodar os healthchecks **antes** do deploy também, para
não atribuir ao deploy uma falha que já existia.

**XOTVS:** o CT105 é o nó público (`xotvs.itmix.com.br`, `ocultar_privados:
true`): o `/peers` dele devolve vazio de propósito. Conferir convergência
pela altura em `/root/xotvs/ct1NN.log` ("rede comunidade-1, altura N")
igual entre os nós; os nós privados listam os peers em `:18801/peers`.
Os nós rodam regra de consenso (`nucleo.prw`): mudança de semântica do
X-Polio (operador, formatação, arredondamento) pode mudar a recompensa ou a
prova de esforço sem erro nenhum. **Antes** do deploy, rodar `sh
testes/rodar.sh` do repo `charcutaria-xotvs/xotvs` com o binário novo e com
o anterior (os dois devem passar). **Depois**, conferir em
`https://xotvs.itmix.com.br/status` que `recompensa` segue a da era (era 0:
5000000000) e que `/supply/maximo` é `52559949.94218400`. Em 2026-12-23 a
precedência de `^` da 6.6.0 passou a dar recompensa de 1 fatia; foi
preciso parar os 7 nós, corrigir o fonte com parênteses e voltar a cadeia
ao último bloco válido (`U_XoReconstroi` sobre a ponta, com backup do
banco de cada nó).

Validar em **toda** máquina com execução real (nunca só `--version`):

```prw
User Function SmokeXYZ()
    Local n := 5 * 2
    ConOut("X-Polio vX.Y.Z OK: " + cValToChar(n))
Return n
```
`pct push` o arquivo p/ `/tmp/` do CT e `pct exec CT -- advplc run`.

## 5. Consumidores (repos derivativos)

Após cada release, auditar em `~/Projetos`:

- **GesCon** (público, CI no PR): `ADVPP_VERSION` (pin),
  `deploy/02-setup-advpp.sh` e `packaging/build-package.sh` (URLs
  `peder1981/X-Polio` + `x-polio-cli-*`), `.vscode/extensions.json`
  (`pedermunksgaard.x-polio`). Testes: `sh scripts/test.sh` (exige o
  `advplc` do PATH na versão do `ADVPP_VERSION`). Merge no formato
  `gh pr merge N --merge --subject "Merge #N: <título>"`. Produção: CT105
  `/opt/gescon` é checkout git → `git fetch && git merge --ff-only
  origin/master`.
- **monitor**: `ADVPP_VERSION` (o `release.yml` lê dele e compila advplc do
  fonte; `ADVPP_SRC` env mantido). Testes: de **dentro** de `tests/`,
  `advplc run <nome>_test.prw --include ../src` (as fixtures são lidas por
  caminho relativo: rodado de outra pasta, o parse volta vazio em qualquer
  versão). Para comparar versões, rodar o teste do `master` na versão
  anterior e o do PR na nova e comparar a saída (cada um termina com `<NOME>_FIM`; a linha `testeJsonD3_motivo=falha de
  rede` é saída esperada). Sem CI em PR.
- **shortcoder**: `ref: vX.Y.Z` no checkout do `release.yml` (2 jobs).
  Testes: `advplc build shortcoder.prw -o <tmp>/shortcoder` e
  `SHORTCODER_BIN=<tmp>/shortcoder bash tests/{config,tools}-tests.sh`.
  Sem CI em PR.
- **AdvOS** (branch `main`): `vendor/advplc` = o `advplc` do pacote
  **nativo** `x-polio-X.Y.Z-linux-amd64.tar.gz` (não o `x-polio-cli-*`), e
  `vendor/advplc.rev` = `vX.Y.Z (release oficial X-Polio tag vX.Y.Z,
  linux-amd64)` + linha `sha256  vendor/advplc`. Testes: `make unidade`
  (UNIDADE-OK e SERVE-OK); `make teste` sobe ISO com Nix/QEMU. Sem CI em
  PR. `ADVPP_APPS_DIR` ainda é a env reconhecida pelo compilador.
- **laya**: só docs; labels `"runtime"` ilustrativos.
- **geban-erp** (produção no CT106, `/opt/geban`, checkout git de
  `origin/main`) e **GEBAN** (`peder1981/geban`, branch `master`): sem pin
  de versão. Antes do deploy, rodar a suíte no CT106 contra o banco
  `geban_test` (nunca o de produção) com a versão nova **e** com a anterior:
  `set -a; . /etc/geban/pg.env; set +a; GEBAN_PG_DB=geban_test`, `PATH` com o
  binário na frente, `./tests/run-all.sh` numa cópia de `/opt/geban`. Num
  banco limpo a suíte passa inteira (só `T_GEBAN_DEMO` pula, sem a carga de
  demonstração); `geban_test` acumula estado, então compare as duas versões
  e investigue cada diferença, e também falha que se repete nas duas: em
  2026-12-23 as 29 "antigas" eram regressões do X-Polio (`FWxFilial` sem
  SX2 na 6.3.0; `DbAppend` + `RecLock(.T.)` gravando dois registros desde a
  6.2.0). Banco limpo se faz num cluster descartável **fora do CT106**: o
  disco dele tem 3,9 GB e um cluster de teste em `/tmp` já o encheu (no
  laptop: `/usr/lib/postgresql/16/bin/initdb` no scratchpad, porta própria,
  `GEBAN_PG_HOST/PORT/DB/USER/PASSWORD`). Código corrigido entra por PR nos
  dois repos e chega a `/opt/geban` por `git merge --ff-only`; reiniciar
  `geban`/`gebweb` depois.
  Do laptop, `bash tests/run-all.sh [T_NOME ...]` no checkout do GEBAN já
  envia o código ao CT106, roda contra o `geban_test` e confere que a
  produção ficou intacta: rodar a suíte inteira **sempre que possível**
  (release, deploy, mudança em teste), e duas vezes seguidas quando a
  mudança mexe em estado, para pegar dependência da execução anterior.
  Os emuladores do CT106 (`geban-emu-sefaz`/`-cielo`/`-banco`) são os da
  demo (`/opt/geban`), não os do repositório; o da SEFAZ ocupa a 18766,
  com `SEFAZ_SEED_NOTAS=9` e estado em memória. Desde peder1981/geban#8 os
  testes fiscais (`T_GEBDFE`, `_DIST`, `_NFE`, `_NFSE`) sobem cada um o
  próprio emulador numa porta exclusiva (18776–18779, `tests/EMUSEFAZ.prw`)
  e não dependem mais do da demo: não é preciso reiniciá-lo. Antes desse
  PR, o `T_GEBDFE_DIST` falhava sempre e os outros três falhavam na segunda
  execução seguida. Sobra de execução anterior no banco também derruba
  teste (`public.geh` no `geban_test` falha o `T_GEBSECLOGIN_CATALOG`).

Gate final, rodando cada fonte no próprio diretório:

```bash
git -C <repo> ls-files '*.prw' '*.PRW' '*.tlpp' '*.prg' | while read -r f; do
  (cd "<repo>/$(dirname "$f")" && advplc check "$(basename "$f")") || echo "FALHA $f"
done
```

Repos públicos (GesCon, monitor, shortcoder, AdvOS): commitar com
`GIT_AUTHOR_EMAIL`/`GIT_COMMITTER_EMAIL` = e-mail noreply do GitHub (a
conta bloqueia push que exponha o e-mail pessoal — GH007), sem alterar o
`git config`. Arquivos não versionados nesses repos são do operador —
nunca incluir no commit.

## Invariantes que NÃO mudam

- Binários internos: `advplc`, `adveditor`, `advpp-ide`, `advpp-dbapi-bridge`.
- `~/.advpp/` (config/banco), `ADVPP_SRC`, `ADVPP_APPS_DIR`, `ADVPP_VERSION`
  (nome do arquivo de pin nos consumidores).
- Só os **nomes de artefato** de release mudaram (`x-polio-*`).

## Armadilhas conhecidas

- `adveditor --version`/`advpp-ide` sem DISPLAY penduram — validar GUI só
  com `ls -la`/`file`, nunca executar.
- `advpp-dbapi-bridge` não tem `--version` (tenta abrir o arg como arquivo).
- Se um repo for privado, curl anônimo em URL de release retorna **404**
  (não 401). O X-Polio é público hoje: o download anônimo responde 200.
- Tag anotada criada com o e-mail pessoal como tagger também é recusada
  (GH007): criar com `GIT_COMMITTER_EMAIL=<noreply>`.
- Runner Windows do CI flaka em `TestBuildStandaloneInteractive` (timeout
  TUI) — rerun resolve.
