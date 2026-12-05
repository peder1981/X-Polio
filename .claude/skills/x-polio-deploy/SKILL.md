---
name: x-polio-deploy
description: Publica a extensão x-polio no VS Marketplace + Azure DevOps e faz deploy do toolchain X-Polio (advplc/adveditor/advpp-ide/advpp-dbapi-bridge) nas máquinas do operador (laptop-peder, homelab Proxmox e LXCs via pct). Use quando pedirem "publicar no Marketplace", "deploy do X-Polio nas máquinas", "atualizar advplc nos LXCs".
---

# x-polio-deploy — publish + deploy do toolchain

Pré-condição: a release já existe no GitHub (ver skill `x-polio-release`).
Esta skill assume versão `X.Y.Z` — substitua nos comandos.

## Pré-requisitos

- `gh` autenticado (repo `peder1981/X-Polio` é **privado** — downloads de
  release exigem `gh` ou `GH_TOKEN`).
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

## 2. Azure DevOps (dev.azure.com/advpp-dev/X-Polio)

Projeto `X-Polio` contém feed de artifacts **`x-polio`** (criar se não
existir via API `feeds`). O `.vsix` é publicado como **universal package**
`x-polio@X.Y.Z` via ArtifactTool (sem `az` CLI):

```bash
# baixar artifacttool da própria org (endpoint clienttools):
curl -fsSL -H "Authorization: Bearer $VSCE_PAT" \
  "https://dev.azure.com/advpp-dev/_apis/clienttools/ArtifactTool/release?osName=Linux&arch=AMD64" \
  -o /tmp/artifacttool.zip && unzip -o /tmp/artifacttool.zip -d /tmp/artifacttool

VSS_NUGET_EXTERNAL_FEED_ENDPOINTS='{"endpointCredentials":[{"endpoint":"https://dev.azure.com/advpp-dev","username":"PAT","password":"'$VSCE_PAT'"}]}' \
/tmp/artifacttool/artifacttool universal publish \
  --service https://dev.azure.com/advpp-dev --project X-Polio \
  --feed x-polio --name x-polio --version X.Y.Z \
  --description "X-Polio extension vX.Y.Z" --path /tmp/vsix/x-polio-X.Y.Z.vsix
# ATENÇÃO: --project é flag separada; não embutir na URL de --service.
# Conferir: GET https://feeds.dev.azure.com/advpp-dev/X-Polio/_apis/packaging/Feeds/x-polio/packages
```

## 3. Deploy das máquinas

Baixar uma vez: `x-polio-X.Y.Z-linux-amd64.tar.gz` (pacote nativo, 4
binários) e extrair em `/tmp/vXYZ/`.

### laptop-peder (local)

```bash
for b in advplc adveditor advpp-ide; do cp -a ~/.local/bin/$b ~/.local/bin/$b.bak-$(date +%Y%m%d); done
cp /tmp/vXYZ/{advplc,adveditor,advpp-ide,advpp-dbapi-bridge} ~/.local/bin/
```

### homelab (Proxmox host)

Binários em **dois** lugares: `/usr/bin/{advplc,adveditor,advpp-ide}` e
`/usr/local/bin/{advplc,advpp-dbapi-bridge}` — atualizar ambos, com
`.bak-<data>` antes.

### LXCs (via pct, sem SSH)

Inventário de containers com advplc (probe: `pct list` + caminho absoluto
— `pct exec` tem PATH mínimo sem `/usr/local/bin`):

| CT | Nome | Caminhos |
|----|------|----------|
| 100 | pbs | `/usr/local/bin/advplc` |
| 101 | ernesto | `/usr/bin` + `/usr/local/bin` (4 binários) |
| 103 | jurstat | `/usr/local/bin/advplc` |
| 104 | blu | `/usr/local/bin/advplc` |
| 105 | gescon | `/opt/advpp/*` (4) + `/usr/local/bin/advplc` |
| 106 | geban | `/usr/local/bin/{advplc,advpp-dbapi-bridge}` |

107/108/109 não têm advplc. (CT102 não existe mais — ignorar
eventual alias `lxc102` no ssh config.)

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
| `gescon.service` | 105 | `curl localhost:8080/` → 200 |
| `geban.service` (GEBTUI :8082) | 106 | `curl localhost:8082/` → 200 |
| `gebweb.service` (GEBWEB :8090) | 106 | `curl :8090/api/health` → JSON ok; `/`→404 é normal |
| `geban-proxy.service` (:8081) | 106 | `curl :8081/` → 200 |

geban-periferico (:9100) responde 426 — protocolo, não erro.

Validar em **toda** máquina com execução real (nunca só `--version`):

```prw
User Function Smoke500()
    Local n := 5 * 2
    ConOut("X-Polio v5.0.0 OK: " + cValToChar(n))
Return n
```
`pct push` o arquivo p/ `/tmp/` do CT e `pct exec CT -- advplc run`.

## 5. Consumidores (repos derivativos)

Após cada release, auditar em `~/Projetos`:

- **GesCon**: `ADVPP_VERSION` (pin), `deploy/02-setup-advpp.sh` e
  `packaging/build-package.sh` (URLs `peder1981/X-Polio` +
  `x-polio-cli-*`; repo privado → `gh release download` ou
  `GH_TOKEN`+header), `.vscode/extensions.json` (`pedermunksgaard.x-polio`).
- **monitor**: `ADVPP_VERSION` + checkout `peder1981/X-Polio` no
  `release.yml` (compila advplc do fonte; `ADVPP_SRC` env mantido).
- **shortcoder**: `release.yml` checkout (2 jobs) — ref segue a tag do
  próprio release.
- **AdvOS**: `vendor/advplc` vendored + `vendor/advplc.rev` (versão +
  sha256). `ADVPP_APPS_DIR` ainda é a env reconhecida pelo compilador.
- **laya**: só docs; labels `"runtime"` ilustrativos.
- **geban-erp**: `--advplc <path>` — agnóstico de versão.

Gate final: `find <repo> -name '*.prw' | xargs -I{} advplc check {}` —
0 falhas.

## Invariantes que NÃO mudam

- Binários internos: `advplc`, `adveditor`, `advpp-ide`, `advpp-dbapi-bridge`.
- `~/.advpp/` (config/banco), `ADVPP_SRC`, `ADVPP_APPS_DIR`, `ADVPP_VERSION`
  (nome do arquivo de pin nos consumidores).
- Só os **nomes de artefato** de release mudaram (`x-polio-*`).

## Armadilhas conhecidas

- `adveditor --version`/`advpp-ide` sem DISPLAY penduram — validar GUI só
  com `ls -la`/`file`, nunca executar.
- `advpp-dbapi-bridge` não tem `--version` (tenta abrir o arg como arquivo).
- Repo privado → curl anônimo em URL de release retorna **404** (não 401).
- Runner Windows do CI flaka em `TestBuildStandaloneInteractive` (timeout
  TUI) — rerun resolve.
