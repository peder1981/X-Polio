# Leva 6 — tudo o que falta, em paralelo

Medido em 22/12/2026 sobre todos os fontes AdvPL/TLPP dos projetos (24.839 arquivos).

## Inventário

| Frente | Tamanho | Como se resolve |
|---|---|---|
| Sintaxe | 411 fontes não compilam (98,3% compilam) | agente `sintaxe` (parser/compilador) |
| Funções de framework que existem no Protheus | 265 em 8 grupos, ~8.200 chamadas | 8 agentes, um arquivo cada |
| Outras funções do Protheus (livraria, CTB, SPED, ACD...) | 384, ~5.000 chamadas | onda 3, triagem por tema |
| Funções de módulo (RH, EEC/EIC, Loja, terminal VT*) | 79, ~3.500 chamadas | onda 3; VT* na tela, regras de negócio pela ponte |
| Rotinas do ERP (MATA*, FINA*, MaFis*, CalcEst...) | 119, ~3.700 chamadas | ponte para o Protheus (não reimplementar regra TOTVS) |
| Nomes que não existem no Protheus | 307 | classes (tratadas no grupo dono), variáveis, funções de projeto: fora |
| Motor | — | eu: nome de função com 10 caracteres significativos, ponte de chamada remota, numeração e LockByName pelo DBAccess, RPC entre servidores |

Existência medida com `FindFunction` no Protheus do Docker (`leva6/exist.txt`). Listas por grupo em `leva6/<grupo>.txt` (nome e chamadas).

## Grupos e donos

| Grupo | Modelo | Arquivo |
|---|---|---|
| area — área, tabela e SQL legado | Haiku | `pkg/vm/protheus_leva6_area.go` |
| texto — texto, número e data | Haiku | `pkg/vm/protheus_leva6_texto.go` |
| usuario — usuário, grupo, empresa, filial | Sonnet | `pkg/vm/protheus_leva6_usuario.go` |
| dic — dicionário, parâmetros, perguntas, gatilhos | Sonnet | `pkg/vm/protheus_leva6_dic.go` |
| email — e-mail, FTP, workflow | Sonnet | `pkg/vm/protheus_leva6_email.go` |
| tela — telas, browse, componentes | Sonnet | `pkg/vm/protheus_leva6_tela.go` |
| impr — impressão, planilha, etiquetas | Sonnet | `pkg/vm/protheus_leva6_impr.go` |
| sistema — jobs, XML, web, log, perfil | Sonnet | `pkg/vm/protheus_leva6_sistema.go` |
| sintaxe — parser e compilador | Sonnet | `pkg/lexer`, `pkg/parser`, `pkg/preprocessor`, `pkg/compiler` |

## Ondas

1. area, texto, usuario, dic, sintaxe (5 agentes) + motor (eu).
2. email, tela, impr, sistema.
3. resto_outros (por tema), resto_modulo; rotinas do ERP pela ponte.

## Regras de cada agente

- Worktree e branch próprios; só o arquivo do grupo e o teste dele.
- Comportamento: medido no Protheus do Docker com a sonda (serializada por trava), nunca chutado.
- TDD: teste falhando antes; `go test ./...` e builds Windows/macOS no fim.
- Portável: todos os bancos (SQLite, Postgres, MSSQL, Oracle, MySQL, DBAccess) e todos os SO.
- Gate: eu reviso cada branch, junto na `feature/compat-protheus-leva6` e rodo a suíte inteira.
