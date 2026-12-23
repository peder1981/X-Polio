---
name: x-polio-release
description: Passo a passo completo pra publicar uma nova release do compilador X-Polio (CLI advplc + GUIs + extensão VS Code + deploy). Use quando o usuário pedir "nova release", "publicar release", "lançar versão", "release do X-Polio/compilador" ou equivalente, neste repositório.
metadata:
  author: peder1981
  version: "1.0.0"
---

# x-polio-release

Processo de release do compilador X-Polio (`~/Projetos/X-Polio`). Seguir
NA ORDEM — cada passo é um gate pro próximo, nenhum é opcional sem o
usuário dizer explicitamente pra pular.

## 0. Congelar escopo e decidir a versão

- `git log <última-tag>..HEAD --oneline` e `git diff --stat` — o que
  realmente mudou desde a última release.
- SemVer: gap de compatibilidade novo/feature nova → `MINOR`; só fix/doc → `PATCH`;
  breaking change (raro, projeto valoriza compatibilidade) → `MAJOR`.
- **Regra permanente do operador: nunca versão ≤ à última já
  publicada.** Conferir com `git tag --sort=-v:refname | head -1`
  antes de decidir o número. Sem pre-release abaixo da latest.

## 1. Validação técnica (gate antes de qualquer doc)

```bash
go build ./...
go vet -unsafeptr=false ./...      # flag já existe por causa do DynCall (unsafe.Pointer legítimo)
go test ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o /tmp/adv-win.exe ./cmd/advplc
GOOS=darwin  GOARCH=arm64 CGO_ENABLED=0 go build -o /tmp/adv-mac    ./cmd/advplc
```

Zero falha em qualquer um. Premissa absoluta do projeto: nunca quebrar
a capacidade de compilar X-Polio e gerar binário nos 3 SOs. Se a mudança
tocou natives/VM, rodar também `make test` (fixtures reais em
`tests/`) e, se fizer sentido, um teste manual ponta-a-ponta da
feature nova (subir um server de teste, rodar contra um `.prw` real —
não confiar só em `go test`).

## 2. CHANGELOG.md

Fechar a seção `[Não lançado]` (se houver) como
`## [X.Y.Z] — AAAA-MM-DD`, bullets técnicos do que mudou de verdade —
sem prosa de marketing, sem inflar.

## 3. Documentação afetada (TODA — o operador cobra isso)

Não basta CHANGELOG e Guia. Para CADA recurso, função, comando ou
limitação que a release tocou:

1. `git grep -n -i '<nome>' -- '*.md' '.claude/skills' 'pkg' 'cmd'` e
   corrigir toda afirmação que ficou velha — "não implementado" do que
   agora existe, exemplo que mudou de comportamento, comentário de código
   que contradiz o código (ex.: "DBSETFILTER é no-op").
2. Documentos ativos a revisar sempre: `README.md`,
   `docs/GUIA_DO_DESENVOLVEDOR_PARA_X-POLIO.md`, `docs/MANUAL_X-POLIO.md`,
   **`docs/LIMITACOES.md`** (fonte única das limitações ATUAIS: tirar o
   que foi resolvido, pôr o que ficou), `docs/FRAMEWORK_CLASSES.md`,
   `docs/TLPP_OOP_REST_FEATURES.md`, `docs/LIMITS.md`, `ROADMAP.md`,
   `docs/GUIA_INSTALACAO.md` e as skills `.claude/skills/x-polio-*`.
   O CHANGELOG guarda as limitações de cada versão como história: a
   situação atual vive em `docs/LIMITACOES.md`.
3. Links: nenhum `docs/*.md` citado fora de `docs/_archive/` pode
   apontar para arquivo inexistente:
   `git grep -n -oE 'docs/[A-Za-z0-9_./-]+\.md' -- ':!docs/_archive' ':!CHANGELOG.md'`
   e conferir cada um com `[ -e ]`.
4. Tudo em pt_BR. Ao reportar, listar arquivo por arquivo o que foi
   revisado e o que mudou.

## 4. PDFs

Usar a skill `docs-pdf-regen` — ela decide sozinha quais `.md`/`.pdf`
do repo mudaram desde a última geração e regenera só esses, com o
template já em uso no projeto (`jmpm`, desde 2026-09-05). Não chamar
`md2pdf` manualmente fora dela pra esse passo.

## 5. Commit + push

Commit(s) coeso(s), mensagem descrevendo o conteúdo — **sem
`Co-Authored-By:`/`Claude-Session:`/qualquer trailer de atribuição do
assistente**, por instrução permanente do operador. Se estiver na
`master` (padrão de trabalho deste repo), seguir direto; `git push`.

## 6. Tag + release automática

```bash
git tag -a vX.Y.Z -m "AdvPP X.Y.Z: <resumo>" <commit-do-master>
git push origin vX.Y.Z
```

(Não existe alvo `make release`.) Desde a v4.7.0 o `master` é protegido:
tudo entra por PR com a matriz `Test` verde (4 SOs + `determinism`) —
inclusive o bump da extensão (passo 9), que precisa estar no PR antes da tag. Dispara
`.github/workflows/release.yml`: cross-compile CLI (3 plataformas) +
build nativo das GUIs Fyne (runners Linux/Windows/macOS) +
`gh release create --generate-notes`.

## 7. Acompanhar o CI até o fim

Monitorar `Release`, `CI` e `Test` (uma notificação só ao final via
poll em background — nunca ficar checando a cada 15s). Se algo
quebrar: investigar log, corrigir, re-tag se precisar. Nunca anunciar
release pronta com CI vermelho.

**Preferir `gh run watch`** — já bloqueia até o run terminar e imprime
progresso, sem loop escrito à mão:

```bash
run_id=$(gh run list --branch vX.Y.Z --limit 1 --json databaseId -q '.[0].databaseId')
gh run watch "$run_id" --exit-status
```

Se precisar de um loop manual (ex.: esperar vários workflows
disparados pelo mesmo push), usar o **nome do arquivo em minúsculo**
em `--workflow` (`release.yml`/`test.yml` — o nome de
exibição capitalizado, tipo `Release.yml`, dá `HTTP 404` silencioso se
tiver `2>/dev/null` no comando, e o loop nunca sai). **Nunca** silenciar
stderr num loop de polling — é assim que um 404 vira loop infinito sem
ninguém perceber. Sempre com timeout/nº máximo de iterações:

```bash
i=0
while [ "$(gh run list --branch vX.Y.Z --workflow release.yml --limit 1 --json status -q '.[0].status')" != "completed" ]; do
    i=$((i + 1))
    [ "$i" -gt 60 ] && { echo "timeout esperando o workflow"; exit 1; }  # ~30min a 30s/iteração
    sleep 30
done
```

Ao terminar (por `gh run watch` ou pelo loop), **conferir o `ps aux`**
por processo de polling esquecido antes de seguir pro próximo passo —
já aconteceu de o loop nunca sair e ficar rodando em segundo plano
sem ninguém notar.

## 8. Conferir os artefatos publicados

```bash
gh release view vX.Y.Z
```

Confirmar que os binários das 3 plataformas + instaladores foram
anexados de verdade, não só que o workflow terminou verde. **Baixar e
abrir** pelo menos um pacote (`gh release download vX.Y.Z -p
'x-polio-cli-*linux-amd64*'` + `tar xzf` + `./advplc --version`) e rodar o
`install.sh` com `ADVPP_INSTALL_DIR` apontando pra um diretório temporário
— até a v4.7.0 a release saiu verde com tar.gz corrompido. O `install.sh`
fica na raiz do repositório, não dentro dos pacotes: ele baixa a release
mais recente, então testa também se a tag nova virou a "latest".

## 9. Extensão VS Code (sempre — mesma versão, mesmo run)

Desde a v4.10.3 o `.vsix` é gerado pelo job `vsix` do `release.yml`, na
mesma tag, e anexado à release. O job falha se o `package.json` não tiver a
versão da tag ou se o `advplc` embutido não for byte a byte o dos pacotes
CLI. Por isso o bump de `tools/vscode-advpl/package.json` para `X.Y.Z` vai
**no PR da release, antes da tag** — nunca existe release sem extensão.

Publicar exatamente o asset da release (nunca um `.vsix` gerado local):

```bash
gh release download vX.Y.Z -p 'x-polio-*.vsix' -D /tmp/vsix
vsce publish --packagePath /tmp/vsix/x-polio-X.Y.Z.vsix
```

Não existe mais tag `vscode-X.Y.Z` separada: a tag `vX.Y.Z` cobre os dois.
O Marketplace leva alguns minutos para mostrar a versão nova (`vsce show`).

## 10. Deploy nas máquinas reais (só se o usuário pedir)

Seguir a skill `x-polio-deploy`: laptop, host Proxmox e os CTs do
inventário, com backup `.bak-<data>`, troca `.new` + `mv`, sha256 de cada
caminho contra a release, reinício dos serviços e execução real
(`advplc run <algo>.prw`, nunca só `--version`) em cada máquina. Antes do
merge da release, rodar a suíte do GEBAN no CT106 e os testes dos
derivados com o binário candidato (seção 5 daquela skill): mudança de
comportamento medida no Protheus costuma quebrar código dos derivados.

## 11. Persistir na memória cross-agent (Joplin)

Desde 2026-10-03 a memória cross-agent é o Joplin (`Agentes > _Mem0 >
[categoria]`), não mais o mem0. Buscar antes (anti-duplicação) e criar a
nota com o resultado final: versão, data, o que mudou de essencial, bug real
achado no processo (se houve) — pra nenhum outro agente do ecossistema
refazer essa investigação.

## 12. Reportar ao operador

Resumo com evidência real: link da release, versão confirmada em cada
máquina onde fez deploy, status final do CI. Nunca "pronto" sem ter
visto a saída do comando que prova isso.

## Non-goals

- Não pula o passo 1 (validação) mesmo pra release "só de doc" — o
  gate existe pra pegar regressão que ninguém pediu.
- Não versiona abaixo da última tag existente, nunca, mesmo em
  reescrita de histórico (ver regra do passo 0).
- Não commita nem dá push sem o pedido do usuário pra fazer a release
  (este skill assume que o pedido já veio).
