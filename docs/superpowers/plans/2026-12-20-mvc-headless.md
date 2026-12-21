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

## Registro da execução

### Decisões tomadas na execução

- Pre-flight: T3 produz mvcModel/mvcSub/mvcLine/mvcFromText consumidos por T4-T6; T6 consome v.mvcActive definido em T3 (plano diz T6 cria o campo; T3 já precisa) — Ruling: campo mvcActive criado em T3 — Activate precisa setá-lo — custo nulo
- Task 2: Ruling: GetFields devolvia {id,tipo,tam,dec,titulo}; layout real é MODEL_FIELD_* (1..15) — corrigido na Task 8 junto com o SX3 completo — custo se errado: fontes que leem aFields[n][MODEL_FIELD_*] leem posição errada
- Task 3: Ruling: grid em INSERT nasce com 1 linha em branco (plano dizia vazio) — é o comportamento do Protheus; linha nunca alterada não grava — custo: fonte que testa Length()==0 no insert
- Task 4: Ruling: bind da relação usa o valor do pai com PadR ao tamanho do campo filho (char gravado com padding, como no Protheus) — custo: tabela gravada sem padding não casa
- Task 5: Ruling: transação real adicionada aos engines SQLite e Remote (BeginTx/CommitTx/RollbackTx/InTx/EndTx + NextRecno); todo acesso do engine passa pela tx aberta (remotos têm 1 conexão) — necessário p/ commit atômico em todos os bancos — custo: código externo que segure tx e esqueça de fechar (Close desfaz)
- Task 5: Ruling: blocos do MVC e da leva 1 rodam na MESMA VM (callBlockSync), não na VM filha do evalBlock — filha perde FWModelActive, área, M-> e saída — custo nulo conhecido
- Task 5: Ruling: CommitData não chama VldData (como no Protheus: o chamador valida antes); FWFormCommit só com oModel (blocos extras da assinatura ficam para a Task 10, eventos)
- Task 6: Ruling: FWLoadModel em fonte único aceita a Static ModelDef presente (o bytecode não guarda o nome do arquivo); em projeto resolve estritamente STATIC:<FONTE>.<EXT>:MODELDEF — custo: em fonte único FWLoadModel("OUTRO") devolve o ModelDef local
- Task 6: Ruling: FWExecView/FWViewActive movidos para as Tasks 12/13 (dependem da View) — custo nulo
- Task 8: Ruling: pré-requisito fora do plano — Private/Public passam a não diferenciar maiúsculas (dynEnv com chaves em maiúsculas, normalizado no compilador) e M->X/MEMVAR->X viram variável de memória (antes liam campo da área) — necessário para X3_VALID/gatilhos/INIT com M-> — custo: código Go que escreva no dynEnv com chave minúscula deixa de ser visto (só testes faziam isso; ajustados)
- Task 8: Ruling: pré-requisito fora do plano — áreas de trabalho reais nos engines SQLite/Remote: posição por alias preservada na troca de área (relê dados, volta ao mesmo R_E_C_N_O_), DbSetOrder+DbSeek pela chave do SIX (prefixo, menor chave; sem SIX = busca antiga); VM: ALIAS->CAMPO e (cAlias)->CAMPO leem a área do alias, ALIAS->(expr) avalia na área do alias (OP_AREA_ENTER/LEAVE), nome sem declaração cai no campo da área corrente — sem isso gatilho com seek, Posicione, ExistCpo e X3_RELACAO com SA2->X não funcionam — custo: cada troca relê a tabela inteira no engine local (lento em tabela grande)
- Task 8: Ruling: ALIAS->CAMPO := x em área que não é a corrente gera erro explícito — o engine guarda a gravação no buffer da área corrente até o MsUnlock e a perderia; antes gravava no buffer da área errada em silêncio — custo: código que fazia isso (já errado) agora falha alto
- Task 8: Ruling: pré-requisito fora do plano — macro (&) compila acrescentada a uma cópia do bytecode da própria VM (CompileInto): chama funções do programa e codeblocks criados nela continuam chamáveis — necessário para X3_VALID/VLDUSER com U_X() e FWBuildFeature — custo: 1ª macro de cada VM copia o bytecode inteiro (memória ~ tamanho do programa)
- Task 8: Ruling: ranking da leva 1 tinha furo — PayTheGuy/APLib no acervo define Posicione/Vazio/ExistCpo/Pertence..., então foram excluídas da contagem como "definidas no projeto"; Posicione aparece em 1448 arquivos — implementadas aqui (usadas pelo X3_VALID); reportar ao operador e corrigir o ranking na Task 7 (não excluir definições de bibliotecas de terceiros)
- Task 8: Ruling: X3_OBRIGAT tratado como obrigatório se não vazio (o dicionário real grava marca codificada) — custo: dicionário que grave "N" explícito vira obrigatório
- Task 8: Ruling: X3_USADO ignorado (todos os campos do SX3 entram na estrutura) — codificação proprietária sem fonte verificável — custo: campos "não usados" aparecem no modelo/view
- Task 8: Ruling: blocos de dicionário recebem (oSubModelo, cCampo, xValor, nLinha, xAnterior); WHEN (oSub, cCampo); INIT (oSub, cCampo); gatilho (oSub, cCampo, xValor) — convenção confirmada no uso real para gatilho, inferida p/ VALID/WHEN/INIT — custo: bloco que dependa de outra ordem de parâmetros
- Task 8: Ruling: gatilho grava o destino direto (sem WHEN/VALID do destino), marca alterado e cascateia (até 16 níveis); INIT roda na inclusão (todos) e na carga (só virtuais); INCLUI/ALTERA criadas pelo MVC só se a rotina não as declarou; M->CAMPO publicadas no dynEnv durante a edição (ficam após) — custo: código que espere Private INCLUI inexistente
- Task 8: Ruling: Help() com modelo ativo grava a mensagem (arg 5, senão arg 3) no GetErrorMessage em vez de imprimir — custo: Help fora de validação com modelo ativo não aparece no console
- Task 8: Ruling: ExistCpo/ExistChav sem RegistroOk (bloqueio MSBLQL) — custo: registro bloqueado passa na validação
- Task 9: Ruling: totais recalculados a cada leitura (GetValue/FWFldGet) em vez de incrementalmente por alteração — resultado observável igual — custo: O(linhas) por leitura; linha nova nunca preenchida não entra no total (como a gravação)
- Task 10: Ruling: incluído o ponto de entrada MVC (User Function <ID do MPFormModel>, PARAMIXB {oObj, cIdPonto, cIdModel, ...}: MODELVLDACTIVE, MODELPRE, MODELPOS, FORMPRE, FORMPOS, FORMLINEPRE, FORMLINEPOS, FORMCOMMITTTSPRE/POS, MODELCOMMITTTS/NTTS, MODELCANCEL) e ExistBlock/ExecBlock/PARAMIXB, ausentes na VM — TDN + uso real (MODELCOMMITNTTS em 53 arquivos) — só MPFormModel chama PE, FWFormModel não; BUTTONBAR fica para a Task 13 (é botão de tela)
- Task 10: Ruling: bPre de modelo/submodelo e bLinePre passam a rodar na alteração (SETVALUE, CANSETVALUE no CanSetValue, DELETE/UNDELETE), não mais no VldData — semântica do TDN ("executado quando há tentativa de atualização") — custo: rotina que dependia do bPre no VldData do X-Polio antigo
- Task 10: Ruling: ordem em cada ponto = bloco, evento(s) na ordem de instalação, PE; eventos BeforeTTS/InTTS/AfterTTS e PE de commit disparam dentro do FWFormCommit (um bCommit próprio que não chama FWFormCommit não os dispara) — ordem relativa evento x PE não documentada — custo: rotina que dependa da ordem inversa
- Task 10: Ruling: FORMPRE de grid não é chamado (só FORMLINEPRE); FORMCOMMITTTSPRE/POS recebem lIsInsert = operação de inclusão; Activate do evento recebe lCopy .F. (cópia não suportada) — layout de grid não confirmado no uso real
- Task 11: Ruling: FWMVCMenu devolve as 7 opções do modelo de MenuDef do TDN (Pesquisar/PesqBrw 1, Visualizar 2, Incluir 3, Alterar 4, Excluir 5, Imprimir 8, Copiar 9, acesso 0) no formato do ADD OPTION — o fonte da lib não está disponível — custo: diferença de títulos/ordem com a lib real
- Task 11: Ruling: FWMVCRotAuto: lSeek padrão .T. posiciona pela chave do SIX ordem 1 (senão SetPrimaryKey; chave incompleta no cabeçalho = posição atual); grid com LINPOS (campos "A+B") e AUTDELETA "S"; sem LINPOS em alteração inclui linha; em falha marca lMsErroAuto (se declarada) e desativa o modelo; lPos ignorado — custo: lPos e AutoGrLog/MostraErro (leva MsExecAuto) não cobertos
- Task 12: Ruling: FWFormView nativo novo (mvc_view.go) substitui o objeto vazio antigo (só Props NAME/_VIEWID, sem métodos — New dava erro); pkg/mvc segue intocado; layout sai em JSON (layoutJSON: box/folder/view com campos da estrutura de view, botões, ações) como contrato dos renderizadores da Task 13
- Task 12: Ruling: ButtonOkAction/ButtonCancelAction são AÇÕES (uso real: oView:ButtonCancelAction() sem parâmetros, 447 vezes) — Ok = VldData+CommitData+SetCloseOnOk, Cancel = MODELCANCEL+bCancel e fecha; SetFieldAction dispara só em alteração pela view (oView:SetValue / tela), não em oModel:SetValue — comportamento de tela do Protheus — custo: rotina que espere a ação em SetValue do modelo
- Task 12: Ruling: métodos só de apresentação (SetProgressBar, EnableControlBar, SetUseCursor, SetProperty, SetUpdateMessage, ShowUpdateMsg, ShowInsertMsg, SetContinuousForm, SetTimer, SetCloseOnCancel) gravados em Props da view sem efeito no modelo; método desconhecido dá erro (sem aceitar em silêncio); GetFolderActive devolve {nAba, cTitulo}; GetCurrentSelect devolve o 1º componente (sem foco sem tela); Refresh/ApplyModifyToViewByModel não fazem nada sem tela
- Task 12: Ruling: achado fora do plano — Public declarada numa função era liberada no Return (mesmo OP_DECL_DYN do Private); corrigido em commit [FIX] próprio com TestPublicSobreviveAoReturn
- Task 13: Ruling: FWExecView usa interface nova MVCViewUI (MVCView(spec) []byte) em vez de estender o spec do DialogUI/MSDIALOG — o formato do MSDIALOG é outro e pkg/webui/server.go tem mudanças não commitadas da outra sessão; provedor web em arquivo novo (pkg/webui/mvcview.go, evento "mvcview"), Fyne em pkg/ui/mvcview.go; pkg/webapp (outra sessão) não implementa — lá FWExecView dá o erro explícito
- Task 13: Ruling: sem interface (advplc run de console) FWExecView levanta erro explícito apontando FWMVCRotAuto, em vez de devolver 1 em silêncio (operador rejeitou o "sem tela devolve 1")
- Task 13: Ruling: protocolo ganha "sets" (alterações pendentes aplicadas antes da ação; uma recusada impede a ação) — no Fyne fechar/reabrir o diálogo a cada tecla inviabiliza digitar; o web manda cada alteração na hora (change)
- Task 13: Ruling: bOk roda antes do VldData/Commit e .F. aborta o OK; bCancel(oModel) .F. mantém a tela; aEnableButtons usa [7] Confirmar e [8] Cancelar ({lHabilita, cRotulo}); demais posições (Salvar e Criar Novo etc.) ignoradas — uso real
- Task 13: Ruling: AddIncrementField preenche com o maior valor numérico do grid + 1 com zeros à esquerda (Soma1 não confirmado para alfanumérico); no Fyne os percentuais dos boxes verticais viram colunas iguais e as abas não fazem round-trip (o web manda "folder"); BUTTONBAR do PE MVC não implementado
- Task 13: Ruling: testes do front com node --test nativo (Node 24, sem dependência nova) sobre mvc-view-util.ts (regras puras); o componente Angular é validado pelo ng build (make web)
- Task 14: Ruling: colunas físicas por physColumns (PRAGMA → information_schema → ALL_TAB_COLUMNS → chaves de uma linha via R_E_C_N_O_ mínimo) — o DbapiSQLEngine (arquivo da outra sessão, não tocado) não entende PRAGMA e o MVC ficava sem SX3 sob DBAccess — se errado: tabela vazia sem catálogo fica sem colunas; sem catálogo tudo vira C e ordem alfabética
- Task 14: Ruling: campo C gravado completado com espaços até X3_TAMANHO (memo não) — Oracle grava '' como NULL e quebraria "= ' '" — custo: nenhum nos outros bancos (Protheus grava assim)
- Task 14: Ruling: testes contra Postgres/MSSQL/Oracle reais escritos (mvc_integration_test.go, -tags=integration + ADVPP_TEST_MVC=1, recusa base com ZZ1/ZZ2/SX3/SIX existentes) mas NÃO executados — sem credenciais no ambiente e o único Postgres rodando é da stack Protheus do operador; mesmo cenário roda no SQLite e num motor sem PRAGMA (semPragma, comportamento do DbapiSQLEngine)
- Task 14: Ruling: cross-build GOOS windows/amd64, darwin/arm64, darwin/amd64, linux/arm64 com CGO_ENABLED=0 (mesmo alvo do make cross) → exit 0; binários no scratchpad, não no repo
- Task 7: Ruling: ranking remedido com método corrigido (defs locais só Static Function/Method/Class/WsMethod) além do antigo — o antigo escondia Posicione/MsSeek/Aviso etc. definidos por libs de terceiros — custo: números não comparáveis com a nota da leva 1 (ambos registrados no Joplin 55f0916a)
- Final: Ruling: buffer por área — troca implícita (ALIAS->, RecLock(cAlias), inArea) reaproveita o buffer; DbSelectArea explícito relê (mantém a leitura fresca de antes), exceto com gravação pendente; SQL direto (Exec) e rollback descartam os buffers limpos — custo se errado: leitura implícita não vê gravação de OUTRA conexão até um DbSelectArea explícito
- Final: Ruling: RecLock(cAlias, .T.) passa a incluir (Append) no alias — antes os argumentos eram ignorados e o .T. não incluía nada — custo: programa que fazia DbAppend() e depois RecLock(.T.) incluiria duas vezes (não é o idioma Protheus)
- Final: Ruling: I7 só dentro do processo — vários processos no mesmo banco seguem dependendo do índice único do R_E_C_N_O_ (a tx desfaz); duas tx com inclusão em tabelas em ordem inversa podem se travar — custo: deadlock raro entre rotinas de modelos diferentes em paralelo

### Correções da revisão final

- C1 (gravação pendente perdida ao ler outra área) — TestAreaLeituraNaoPerdeGravacaoPendente RED→GREEN, pkg/vm+pkg/db verdes
- C2 (fatal unlock of unlocked mutex com RecLock em outro alias) — TestAreaRecLockEmOutroAlias RED→GREEN
- I5 (ALIAS->CAMPO := x fora da área corrente dava erro) — TestAreaRecLockEmOutroAlias/TestAreaRecLockInclusao RED→GREEN; TestAreasAliasCampoESeek atualizado (verificava o erro)
- I6 (troca implícita relia a tabela inteira) — TestAreaBufferPorAlias (mutação confirmou que detecta)
- C3 (submodelo de campos secundário não carregado, update com R_E_C_N_O_ 0) — TestMVCFieldsSecundario RED→GREEN; update sem R_E_C_N_O_ agora é erro
- I1 (grid dentro de grid) — TestMVCGridDentroDeGrid RED→GREEN; filhos guardados por linha do dono (Kids), relação procura o campo nos ancestrais; filhos de linha apagada são lidos e apagados
- I2 (Try/Catch em PE/bloco/evento não capturava) — TestMVCTryCatchEmPEEBloco RED→GREEN; catchAbove limita a captura a frames acima da base do laço síncrono (callBlockSync, runFrameSync, fwcallapp)
- I3 (FWModelActive não restaurado) — TestMVCModeloAtivoEmPilha RED→GREEN
- I4 (M-> do modelo sobreviviam e escondiam o campo) — TestMVCMemvarsRestauradasNoDeActivate RED→GREEN; DeActivate devolve o valor anterior (ou remove)
- I7 (R_E_C_N_O_ repetido entre tx concorrentes) — TestNextRecnoConcorrente RED→GREEN; lock por tabela no processo até o fim da tx
- I9 (Postgres: leitura que falha dentro da tx envenena a tx) — TestTxGuardedLeituraQueFalha (SAVEPOINT/ROLLBACK TO, testado no SQLite; RED não reproduzível sem Postgres — achado era inferido)
- I8 (web: OK logo após editar se perdia; valor recusado continuava na tela) — teste node "MvcReplyQueue segura a ação até o próximo spec" RED→GREEN; componente recriado a cada spec (custo: o foco sai do campo após cada alteração)

### Pendências menores (adiadas)

- ativação com erro deixa Active/mvcActive ligados
- cancel/close aplicam os sets pendentes (VALID/gatilhos) antes de cancelar
- commit dentro de transação do chamador não desfaz gravações parciais nem avisa
- macro com dado no texto cresce o bytecode sem limite
- busca linear do PE a cada SetValue
- Help() com FWExecView aberta vira mensagem do modelo e não aparece
- PARAMIXB não restaurado em pânico do Go (sem defer)
