# Classes Complexas do Framework

## Visão Geral

Classes do framework com execução real no X-Polio, sem tela (headless). Para
controles de tela (`TListBox`, `TFolder`, `TPanel`...) e relatórios
(`TReport`), ver o CHANGELOG (levas 8–12) e o
[Guia do Desenvolvedor](GUIA_DO_DESENVOLVEDOR_PARA_X-POLIO.md), seção 4.19.

## Classes Implementadas

### FWWizardControl

Assistente por passos (`pkg/vm/protheus_fwwizard.go`). Métodos tirados do uso
real em fontes de cliente:

- `New(oOwner, aSize)`, `ActiveUISteps()`, `Activate()`, `Destroy()`
- `AddStep(cId, [bConstruction])` devolve o passo (`FWWizardStep`), que aceita
  `SetStepDescription`, `SetConstruction`, `SetNextAction`, `SetPrevAction`,
  `SetCancelAction`, `SetNextWhen`, `SetPrevWhen` e `SetCancelWhen`.

Sem tela, `Activate()` percorre os passos como se o usuário avançasse em cada
um: chama o bloco de construção com um `TPanel` e depois `SetNextWhen` e
`SetNextAction`; um deles devolvendo `.F.` segura o assistente naquele passo.
Esse percurso não foi medido no Protheus (é a mesma regra do `APWizard`).
Método inexistente dá o erro medido (GenCode 13).

### APWizard

Assistente clássico (`DEFINE WIZARD`/`CREATE PANEL`/`ACTIVATE WIZARD` ou
`APWizard():New(...)`, em `pkg/vm/protheus_leva8b_define.go`). Expõe
`oMPanel` (um `TPanel` por painel), `nPanel` (painel corrente), `oFinish`,
`oCancel`, `oBack`, `oNext`, `oDlg`/`oWnd`, e aceita `NewPanel`, `GetPanel`,
`SetPanel`, `SetFinish` e `Activate`. Sem tela, `Activate()` roda o EXEC e o
NEXT de cada painel e, no fim, o FINISH (o do último painel, ou o do próprio
assistente depois de `SetFinish()`); devolve `.T.` se concluiu.

### FWGridProcess

Classe de processamento em grid multi-thread (referência técnica: interface padrão de
processamento). Implementada nativamente em Go (`pkg/vm/grid.go`) com
estado no campo `Native` do `ObjectValue`.

**Semântica:**
- `New(cFunName, cTitle, cDesc, bProcess, cPerg, cGrid, lSaveLog)` — construtor
- `SetThreadGrid(n)` / `SetMaxThreadGrid(n)` — tamanho do pool de threads
- `CallExecute(p0..p9)` — despacha a função `cGrid` para o pool; cada
  execução roda em VM isolada com conexão SQLite própria; retorna `.F.`
  se `StopExecute()` foi chamado; aplica backpressure quando o pool enche
- `Activate()` / `Execute()` — avalia `bProcess` na thread da rotina (vê as
  `Private` dela, como o `oGrid`) e espera as threads
- `StopExecute()`, `IsFinished()`, `SetAbort(l)`, `SetAfterExecute(b)`
- `SetMeters(n)`, `SetMaxMeter(nMax,nMeter,cMsg)`, `SetIncMeter(nMeter,cMsg)` — contadores de progresso (sem UI)
- `SaveLog(cMsg)` / `GetLastLog()` — log em memória (eco no console com `lSaveLog=.T.`)

**Limitação:** a interface gráfica de configuração não é
reproduzida (runtime headless). Teste: `tests/grid_process_test.prw`.

## Classes sem implementação

`FWDynDialog`, `FWPanel`, `FWGroupBox`, `FWTabs`, `FWSplitter`, `FWTreeView` e
`FWListView` não são instanciáveis (`FWTreeView()` dá "cannot find function").
Não aparecem em nenhum fonte dos corpora medidos, e a decisão de 2026-07-11 foi
não implementá-las sem uso real. O teste `tests/framework_classes_test.prw`
cobre só `FWFormModel` e `FWFormView`.
