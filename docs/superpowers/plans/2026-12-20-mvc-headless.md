# Motor MVC completo (leva 2 de compatibilidade Protheus) — Plano de implementação

> **Para agentes:** SUB-SKILL OBRIGATÓRIA: superpowers:subagent-driven-development ou superpowers:executing-plans, tarefa a tarefa. Passos com checkbox (`- [ ]`).

**Objetivo:** fontes MVC reais (ModelDef com `MPFormModel`/`FWFormStruct`, uso via `FWLoadModel` → `SetOperation` → `Activate` → `SetValue` → `VldData` → `CommitData`) rodarem no X-Polio sem tela, gravando no banco.

**Arquitetura:** o modelo vive em Go (`pkg/vm/mvc_*.go`) como estado nativo pendurado em `ObjectValue.Native` (mesmo padrão de `wsRestReq`/`oRestState`), despachado por `callNativeMethodOn`. Blocos AdvPL (bPre/bPos/bCommit/bLoad/bLinePost) rodam via `v.evalBlock`; `ModelDef` de outro fonte roda via `v.callFuncSync`. Persistência por SQL direto no engine (`v.tcSQLEngine()`), tabela física por `RETSQLNAME`. O `pkg/mvc` atual (structs nunca ligados ao VM) não é usado nem apagado.

**Stack:** Go (pacote `pkg/vm`), testes com `rodaComBanco` (SQLite temporário, `pkg/vm/xotvs_bugs_test.go:154`).

**Spec:** escopo aprovado pelo operador em 2026-12-20 (motor MVC headless agora); ranking de uso na nota Joplin "X-Polio — backlog de funções Protheus ausentes…". Métodos e frequência medidos em `my-advpl-project`: GetModel 6547, GetValue 6315, GetOperation 4673, SetValue 2074, GoLine 1409, GetDescription 1140, SetPrimaryKey 1084, AddFields 1081, SetDescription 1069, LoadValue 1029, SetActivate 782, GetQtdLine 750, AddGrid 692, SetRelation 680, Length 457, IsDeleted 328, GetErrorMessage 219, Activate 205, DeActivate 194, SetOperation 188, CommitData 132, VldData 129, AddLine 116.

## Restrições globais

- Constantes de operação (FWMVCDEF.CH): `MODEL_OPERATION_VIEW=1`, `MODEL_OPERATION_INSERT=3`, `MODEL_OPERATION_UPDATE=4`, `MODEL_OPERATION_DELETE=5`, `MODEL_OPERATION_ONLYUPDATE=6`. O header é escrito por nós, só com essas `#define` (nada copiado do header TOTVS).
- **Revisão 2026-12-20 (operador): escopo COMPLETO.** Entram View/ViewDef com tela real (web Angular + desktop Fyne), `FWExecView` interativo, `AddCalc`, `FWModelEvent`/`InstallEvent`, SX3 completo (`X3_VALID`, `X3_VLDUSER`, `X3_WHEN`, `X3_RELACAO`, `X3_OBRIGAT`, `X3_CONTEXT`, `X3_CBOX`, `X3_PICTURE`, `X3_F3`, `X3_VISUAL`), gatilhos SX7 (`AddTrigger`/`FwStruTrigger`) e `FWMVCMenu`/`FWMVCRotAuto`.
- **Todo banco e todo SO suportados pelo X-Polio, sem exceção:** SQLite, Postgres, MSSQL, Oracle e ponte DBAccess; Linux, Windows, macOS. SQL só com placeholders `?` (o `RemoteSQLEngine` traduz), sem `LIMIT`/`TOP`/`PRAGMA` fora do engine SQLite, transação pelo mesmo caminho de `TCCommit`; introspecção de colunas por método do engine. Verificação: suíte local + `GOOS=windows/darwin go build ./...` + testes de integração dos SGBDs onde houver servidor.
- `FWMVCDEF.CH` embutido com **todas** as `#DEFINE` (nomes e valores, conferidos contra cópia pública do header); comandos `NEW MODEL`/`PUBLISH MODEL REST`/`ADD FWTOOLBUTTON` têm 0 usos no corpus e ficam fora (ADD OPTION já é nativo do parser).
- Sem DialogUI (execução realmente headless, sem usuário), `FWExecView` devolve `VIEW_BUTTON_CANCEL` (1) sem gravar: não há quem confirme.
- Erro de uso (método em modelo não ativo, campo inexistente) vira retorno `.F.` + `GetErrorMessage()`, como no Protheus — nunca encerra o programa; erro de SQL no commit idem (mensagem em `GetErrorMessage`).
- Exclusão = soft delete (`D_E_L_E_T_ = '*'`, `R_E_C_D_E_L_ = R_E_C_N_O_` se a coluna existir); toda leitura filtra `D_E_L_E_T_ = ' '`.
- Commits `[FEAT] — …` em pt-BR, sem trailers/atribuição; branch `feature/compat-protheus-levas`.
- `GetFields()` da estrutura segue o layout real: modelo nas posições `MODEL_FIELD_*` (1..15), view nas posições `MVC_VIEW_*` (1..20).

## Foco de revisão

1. `Activate()` em UPDATE/DELETE/VIEW sem a área posicionada (EOF) → `.F.` + mensagem "registro não posicionado", não modelo vazio silencioso. Teste na Tarefa 3.
2. Tipos vindos do banco como texto: campo `N` volta número, `D` volta data (`AAAAMMDD`), `L` lógico, `C` com PadR ao tamanho da estrutura. Teste na Tarefa 3.
3. Grid com linha nova + linha alterada + linha apagada no mesmo commit: INSERT, UPDATE e soft delete corretos, e linha nova apagada antes do commit não grava nada. Teste na Tarefa 5.
4. `SetValue` em modelo VIEW/DELETE ou `SetOnlyView` → `.F.` sem alterar. Teste na Tarefa 3.
5. `FWLoadModel("NAOEXISTE")` → erro de execução claro ("ModelDef de NAOEXISTE não encontrado"), não Nil que estoura depois. Teste na Tarefa 6.

---

### Task 1: FWMVCDEF.CH embutido

**Arquivos:**
- Modificar: `pkg/preprocessor/preprocessor.go` (`loadInclude`, ~linha 766)
- Teste: `pkg/preprocessor/fwmvcdef_test.go`

**Interfaces:** produz as constantes `MODEL_OPERATION_*` para todos os fontes.

- [ ] Teste `TestFwMvcDefEmbutido`: fonte com `#include "FWMVCDEF.CH"` e `ConOut(cValToChar(MODEL_OPERATION_INSERT + MODEL_OPERATION_UPDATE))` → saída `7`; e um diretório com `fwmvcdef.ch` próprio continua tendo precedência.
- [ ] Rodar `go test ./pkg/preprocessor -run TestFwMvcDefEmbutido` → FAIL.
- [ ] Em `loadInclude`, se nada for achado e `strings.EqualFold(filepath.Base(fileName), "fwmvcdef.ch")`, devolver o texto embutido (const Go) com as 5 `#define` das Restrições globais e path sintético `"<embutido>/fwmvcdef.ch"`.
- [ ] Rodar o teste → PASS.
- [ ] Commit `[FEAT] — FWMVCDEF.CH embutido com as constantes MODEL_OPERATION_*`.

### Task 2: FWFormStruct

**Arquivos:**
- Criar: `pkg/vm/mvc_struct.go`
- Modificar: `pkg/vm/natives.go:1436` (substituir o `FWFORMSTRUCT` vazio)
- Teste: `pkg/vm/mvc_test.go`

**Interfaces:**
- Produz: `type mvcField struct{ ID, Tipo, Titulo string; Tam, Dec int }`; `type mvcStruct struct{ Alias string; Fields []*mvcField }`; `func (s *mvcStruct) field(id string) *mvcField` (case-insensitive); objeto AdvPL classe `"FWFormStruct"` com `Native = *mvcStruct`.
- `FWFormStruct(nTipo, cAlias, [bAvalCampo])`: campos do SX3 local (`SELECT X3_CAMPO, X3_TIPO, X3_TAMANHO, X3_DECIMAL, X3_TITULO FROM SX3 WHERE X3_ARQUIVO = ? ORDER BY X3_ORDEM`); sem SX3, das colunas físicas (`PRAGMA table_info(RetSqlName(alias))`, tipo por afinidade: INTEGER/REAL/NUMERIC→`N`, demais→`C`) excluindo `R_E_C_N_O_`, `D_E_L_E_T_`, `R_E_C_D_E_L_`. `bAvalCampo` (se bloco) recebe o nome do campo e filtra por `.T.`. nTipo 1 e 2 geram o mesmo objeto.
- Métodos: `GetFields()` → array de `{cId, cTipo, nTam, nDec, cTitulo}`; `AddField(cTitulo, cTooltip, cIdField, cTipo, nTamanho, nDecimal)` (assinatura de modelo); `RemoveField(cIdField)`; `HasField(cIdField)`; `SetProperty(...)` aceita e ignora; `GetFields`/`HasField` case-insensitive.

- [ ] Teste `TestFWFormStructFisicoESX3`: tabela `ZZ1` (`ZZ1_FILIAL TEXT, ZZ1_COD TEXT, ZZ1_QTD NUMERIC, D_E_L_E_T_ TEXT, R_E_C_N_O_ INTEGER`) sem SX3 → `Len(GetFields())=3`, `ZZ1_QTD` tipo `N`; depois criar `SX3` com 2 linhas para `ZZ1` → `Len=2` na ordem de `X3_ORDEM`; `AddField("V","V","ZZ1_VIRT","C",5,0)` + `RemoveField("ZZ1_FILIAL")` → `HasField("zz1_virt")` `.T.` e `HasField("ZZ1_FILIAL")` `.F.`.
- [ ] FAIL → implementar → PASS (`go test ./pkg/vm -run TestFWFormStruct`).
- [ ] Commit `[FEAT] — FWFormStruct pelo SX3 local ou pelas colunas físicas`.

### Task 3: Modelo e submodelo de campos (ciclo de vida, valores)

**Arquivos:**
- Criar: `pkg/vm/mvc_model.go`
- Modificar: `pkg/vm/vm.go` (`callNativeMethodOn`: despachar `Native.(*mvcModel)` e `Native.(*mvcSub)`; `newInstance` `MPFORMMODEL`/`FWFORMMODEL` → objeto com `*mvcModel`), `pkg/vm/natives.go:1395` (`FWFORMMODEL`) e registro de `MPFORMMODEL`
- Teste: `pkg/vm/mvc_test.go`

**Interfaces:**
- Produz: `type mvcModel struct{ ID, Desc string; Op int; Active bool; Subs []*mvcSub; bPre, bPos, bCommit, bCancel, bActivate advplrt.Value; Err string; obj *advplrt.ObjectValue }`; `type mvcSub struct{ ID, Owner string; Grid bool; St *mvcStruct; Lines []*mvcLine; Cur int; bPre, bPos, bLinePre, bLinePost, bLoad advplrt.Value; Rel [][2]string; Order string; NoInsert, NoUpdate, NoDelete, OnlyView bool; model *mvcModel; obj *advplrt.ObjectValue }`; `type mvcLine struct{ Vals map[string]advplrt.Value; Orig map[string]advplrt.Value; Recno int; Inserted, Deleted bool }`; `func (m *mvcModel) sub(id string) *mvcSub`; `func (v *VM) mvcActivate(m *mvcModel) bool`; `func mvcFromText(f *mvcField, raw string) advplrt.Value` (conversão do Foco 2); `func mvcBlank(f *mvcField) advplrt.Value`.
- `MPFormModel():New(cID, bPre, bPos, bCommit, bCancel)` e `FWFormModel():New(...)` idênticos.
- Métodos do modelo: `AddFields(cId, cOwner, oStruct, bPre, bPos, bLoad)`, `SetPrimaryKey(a)`, `SetDescription/GetDescription`, `GetModel([cId])` (sem id → o próprio modelo), `GetId`, `SetOperation/GetOperation`, `SetActivate(b)`, `Activate()` → lógico, `DeActivate()`, `IsActive()`, `GetValue(cSub, cCampo)`, `SetValue(cSub, cCampo, x)`, `LoadValue(cSub, cCampo, x)`, `GetErrorMessage()` → array de 9 posições com a mensagem na posição 6, `SetErrorMessage(..)`, `Destroy()`.
- Métodos do submodelo: `GetValue(cCampo)`, `SetValue(cCampo, x)` → lógico (respeita OnlyView/op VIEW/DELETE; marca campo alterado), `LoadValue` (sem validação), `IsFieldUpdated(cCampo)`, `CanSetValue(cCampo)`, `GetStruct()`, `GetId`, `SetDescription/GetDescription`, `SetOnlyView(l)`, `SetOptional/SetOnDemand` (aceita), `GetModel()` → modelo dono.
- `Activate()`: roda `bActivate` (se `.F.`, aborta); INSERT → uma linha em branco (`mvcBlank`) por submodelo de campos e grid vazio; UPDATE/DELETE/VIEW → submodelo-mestre (o primeiro `AddFields` sem owner) carregado do registro corrente da área cujo alias é o da estrutura (`v.dbEngine.FieldGet`, guarda `R_E_C_N_O_`); `bLoad` (se bloco) substitui a carga: recebe o submodelo e devolve array de valores na ordem dos campos. Ativo → `FWModelActive` aponta para ele (Tarefa 6 lê `v.mvcActive *mvcModel`).

- [ ] Teste `TestMVCCamposCicloDeVida`: ModelDef inline (Static) com `ZZ1MASTER`; INSERT: `GetValue("ZZ1MASTER","ZZ1_COD")` = `Space(6)` (tam do SX3), `SetValue` `.T.`, `IsFieldUpdated` `.T.`; UPDATE com área posicionada: `ZZ1_QTD` volta número `5` (não `"5"`); UPDATE com área em EOF → `Activate()` `.F.` e `GetErrorMessage()[6]` contém `"não posicionado"`; VIEW → `SetValue` `.F.` e valor inalterado; `GetModel():GetId()` = id do modelo; `GetOperation()` = 4.
- [ ] FAIL → implementar → PASS.
- [ ] Commit `[FEAT] — MPFormModel headless: AddFields, Activate, Get/Set/LoadValue`.

### Task 4: Grid e relação

**Arquivos:**
- Modificar: `pkg/vm/mvc_model.go`
- Teste: `pkg/vm/mvc_test.go`

**Interfaces:**
- Consome: `mvcSub`, `mvcLine`, `mvcFromText` (Tarefa 3).
- Produz: `AddGrid(cId, cOwner, oStruct, bLinePre, bLinePost, bPre, bPost, bLoad)`; `SetRelation(cIdSub, aRel, cOrdem)` onde `aRel` = `{{cCampoFilho, cExprPai}}` e `cExprPai` é nome de campo do owner **ou** expressão AdvPL avaliada por macro (`'xFilial("ZZ2")'`); `func (v *VM) mvcLoadGrid(s *mvcSub) error` (SELECT na tabela física do alias da estrutura com `WHERE` dos campos da relação via binds + `D_E_L_E_T_ = ' '`, `ORDER BY` pelos campos de `cOrdem` separados por `+`, guardando `R_E_C_N_O_`).
- Métodos de grid: `Length([lSemApagadas])`, `GetQtdLine()`, `GoLine(n)` → n válido muda `Cur` e devolve n, fora da faixa mantém e devolve linha atual, `GetLine()`, `SetLine(n)`, `AddLine()` → nova linha em branco ao fim, vira corrente, devolve nº (respeita NoInsert → 0), `DeleteLine()`/`UnDeleteLine()` (respeita NoDelete), `IsDeleted([n])`, `IsInserted([n])`, `IsUpdated([n])`, `SetNoInsertLine/SetNoUpdateLine/SetNoDeleteLine(l)`, `CanUpdateLine()`. `GetValue`/`SetValue` de grid operam na linha corrente; `SetValue` em linha apagada → `.F.`.
- `Activate()` em UPDATE/DELETE/VIEW chama `mvcLoadGrid` para cada grid depois do mestre (ordem de `AddGrid`, owner já carregado).

- [ ] Teste `TestMVCGridRelacao`: `ZZ2` com 3 itens do pedido `000001` (1 apagado no banco) e 1 de outro pedido; UPDATE → `Length()` = 2 na ordem de `ZZ2_ITEM`; `GoLine(2)`/`GetValue("ZZ2_ITEM")` = `"02"`; `GoLine(9)` devolve `2`; `AddLine()` = 3; `DeleteLine()` em 1 → `IsDeleted(1)` `.T.`, `Length(.T.)` = 2; `SetNoInsertLine(.T.)` → `AddLine()` = 0.
- [ ] FAIL → implementar → PASS.
- [ ] Commit `[FEAT] — MVC headless: AddGrid, SetRelation e navegação de linhas`.

### Task 5: VldData, CommitData e FWFormCommit

**Arquivos:**
- Criar: `pkg/vm/mvc_commit.go`
- Teste: `pkg/vm/mvc_test.go`

**Interfaces:**
- Consome: Tarefas 3–4.
- Produz: `func (v *VM) mvcVld(m *mvcModel) bool` — ordem: `bPre` de cada sub, `bLinePost` de cada linha não apagada de grid (com `GoLine` nela), `bPos` de cada sub, `bPos` do modelo; o primeiro `.F.` para e grava `Err` (se o bloco não chamou `SetErrorMessage`, mensagem `"<id>: validação recusada"`). `func (v *VM) mvcCommit(m *mvcModel) bool` — `bCommit` do modelo, se bloco, substitui tudo (devolve o lógico do bloco); senão `FWFormCommit`. `FWFormCommit(oModel)`: numa transação (`BEGIN`/`COMMIT`/`ROLLBACK` via `Exec`), INSERT → mestre + linhas de grid não apagadas (campos da relação preenchidos a partir do pai); UPDATE → `UPDATE ... WHERE R_E_C_N_O_ = ?` só dos campos alterados, linhas de grid inseridas/alteradas/apagadas; DELETE → soft delete do mestre e de todas as linhas de grid. Linha inserida e depois apagada não gera SQL.
- Métodos: `VldData()`, `CommitData()`, `CancelData()` (roda `bCancel`), nativa `FWFORMCOMMIT(oModel)`.

- [ ] Teste `TestMVCCommit`: INSERT com 2 linhas de grid → 1 linha em ZZ1 e 2 em ZZ2 com `ZZ2_NUM` herdado; UPDATE alterando 1 campo do mestre, 1 linha alterada, 1 nova, 1 apagada, 1 nova apagada → contagens e `D_E_L_E_T_` conferidos por `TCSqlQuery`; DELETE → mestre e itens com `D_E_L_E_T_ = '*'`; `bPos` que devolve `.F.` → `VldData()` `.F.`, nada gravado, `GetErrorMessage()[6]` preenchido; `bCommit` próprio é chamado em vez do commit padrão.
- [ ] FAIL → implementar → PASS.
- [ ] Commit `[FEAT] — MVC headless: VldData, CommitData e FWFormCommit transacional`.

### Task 6: FWLoadModel, FWModelActive, FWFldGet/Put, FWSaveRows/RestRows, FWExecView, FWViewActive

**Arquivos:**
- Modificar: `pkg/vm/protheus_compat_native.go` (novas nativas) e `pkg/vm/vm.go` (campo `mvcActive *mvcModel` na VM)
- Teste: `pkg/vm/mvc_test.go`

**Interfaces:**
- Consome: Tarefas 3–5.
- `FWLoadModel(cFonte)`: chave `STATIC:<CFONTE>.<EXT>:MODELDEF` para EXT em `PRW`, `TLPP`, `PRX`, `PRG` (`pkg/compiler/codegen.go:228`); senão `MODELDEF` global; senão erro `"FWLoadModel: ModelDef de <cFonte> não encontrado"`. Chama via `v.callFuncSync`, devolve o objeto.
- `FWModelActive([oModel])` → modelo ativo (ou define); `FWViewActive()` → Nil.
- `FWFldGet(cCampo)` / `FWFldPut(cCampo, x)`: procura o campo nos subs do modelo ativo (fields; grid na linha corrente); sem modelo ativo → Nil / `.F.`.
- `FWSaveRows([oModel])` → array `{{cIdGrid, nLinha}}` do modelo (padrão: ativo); `FWRestRows(aRows)` faz `GoLine` de volta.
- `FWExecView(cTitulo, cFonte, nOp, ...)` headless → devolve `1` sem gravar (Restrições globais).

- [ ] Teste `TestMVCLoadModelEAtivo`: projeto de 2 arquivos (`ZZ1MVC.prw` com `Static Function ModelDef` e `main.prw` chamando `FWLoadModel("ZZ1MVC")`, compilados com o caminho de projeto usado em `pkg/vm` — conferir helper de `CompileProject` nos testes existentes); após `Activate()`, `FWModelActive():GetId()` = id; `FWFldPut("ZZ1_COD","X")` `.T.` e `FWFldGet("ZZ1_COD")` = `"X"`; `FWSaveRows()` + `GoLine(1)` + `FWRestRows(a)` volta à linha 2; `FWLoadModel("NAOEXISTE")` → erro com a mensagem acima (Foco 5); `FWExecView("t","ZZ1MVC",3)` = 1.
- [ ] FAIL → implementar → PASS.
- [ ] Commit `[FEAT] — FWLoadModel, FWModelActive, FWFldGet/Put e FWSave/RestRows`.


## Tarefas adicionadas na revisão de escopo (executadas após a Task 6)

### Task 8: SX3 completo, gatilhos e FWBuildFeature
Estrutura lê `X3_VALID/X3_VLDUSER/X3_WHEN/X3_RELACAO/X3_OBRIGAT/X3_CONTEXT/X3_CBOX/X3_PICTURE/X3_F3/X3_VISUAL/X3_TRIGGER/X3_DESCRIC/X3_FOLDER`; expressões viram blocos (macro); `SetProperty/GetProperty` com `MODEL_FIELD_*`/`MVC_VIEW_*`; `AddField` com as duas assinaturas (modelo e view); `FWBuildFeature(STRUCT_FEATURE_*, cExpr)`; `FwStruTrigger(...)` + `AddTrigger`; SX7 carregado para campos com `X3_TRIGGER='S'`. No modelo: `INIT` no INSERT, `WHEN` em `CanSetValue/SetValue`, `VALID` em `SetValue` com variáveis `M->` atualizadas, gatilhos após `SetValue`, `OBRIGAT` no `VldData`, campo virtual não persiste, `NOUPD` bloqueia alteração em UPDATE. Teste `TestMVCDicionarioCompleto`.

### Task 9: AddCalc
`AddCalc(cId, cOwner, cIdForm, cIdField, cIdCalc, cOperation, bCond, bInitValue, cTitle, bFormula, nTamanho, nDecimal)` com `COUNT/SUM/AVG/MAX/MIN/FORMULA`, recalculado a cada alteração do grid, lido por `GetValue(cId, cIdCalc)`. Teste `TestMVCAddCalc`.

### Task 10: FWModelEvent e InstallEvent
Classe nativa `FWModelEvent` (métodos padrão devolvem `.T.`) herdável por classes AdvPL/TLPP; `InstallEvent(cId, cOwner, oEvent)`; o modelo chama `VldActivate, Activate, DeActivate, ModelPreVld, ModelPosVld, GridLinePreVld, GridLinePosVld, FieldPreVld, FieldPosVld, BeforeTTS, InTTS, AfterTTS` nos pontos correspondentes. Teste `TestMVCEventos`.

### Task 11: FWMVCMenu e FWMVCRotAuto
`FWMVCMenu(cFonte)` → aRotina padrão (`VIEWDEF.<fonte>`, operações 1..9); `FWMVCRotAuto(oModel, cAlias, nOp, aDados, lSeek, lPos)` grava via modelo. Teste `TestMVCMenuRotAuto`.

### Task 12: FWFormView (objeto) e FWLoadView
Árvore de layout: `SetModel, AddField, AddGrid, AddOtherObject, AddIncrementField, CreateHorizontalBox, CreateVerticalBox, CreateFolder, AddSheet, SetOwnerView, EnableTitleView, SetViewProperty, AddUserButton, SetCloseOnOk, ButtonOkAction, ButtonCancelAction, SetAfterViewActivate, SetFieldAction, SetDescription, GetModel, GetOperation, Refresh, SelectFolder, GetFolderActive`; `FWLoadView(cFonte)` (ViewDef do fonte), `FWViewActive`. Teste `TestMVCViewLayout`.

### Task 13: FWExecView interativo (DialogUI web + Fyne)
Spec de diálogo ganha controles `mvcfield` (tipo, picture, readonly, combo), `mvcgrid` (colunas, linhas, incluir/excluir linha), `folder/sheet/box` e botões de usuário; cada alteração volta à VM (`SetValue` → valid/gatilhos → re-render); OK = `VldData`+`CommitData` (erro exibido, diálogo continua); devolve `VIEW_BUTTON_OK`/`VIEW_BUTTON_CANCEL`. Renderizadores: `web/src/app/app.ts` (+ rebuild de `pkg/webui/dist`) e `pkg/ui/msdialog.go`. Testes Go com DialogUI falso + testes dos renderizadores.

### Task 14: Portabilidade
Testes de integração Postgres/MSSQL/Oracle do commit MVC (mesmo padrão de `pkg/db/*_integration_test.go`), `GOOS=windows`, `GOOS=darwin` build.

### Task 7: Fechamento (por último)

- [ ] `go test ./...` inteiro verde.
- [ ] Remedir o ranking (método da nota Joplin) e registrar quantas chamadas MVC saíram da lista.
- [ ] CHANGELOG (seção não lançada) com as levas 1 e 2; atualizar a nota Joplin do backlog.
- [ ] Commit `[DOC] — CHANGELOG e backlog das levas 1 e 2`.
