# Limitações atuais do X-Polio

Fonte única do que o X-Polio **ainda não faz**, faz **diferente do Protheus**
ou faz **sem ter sido medido** no Protheus. O CHANGELOG guarda as limitações
de cada versão como história; este arquivo é a situação de hoje e é revisto a
cada release (skill `x-polio-release`, passo 3).

Medições: Protheus 12 build 7.00.210324P em Docker. "Não medido" quer dizer
que o comportamento segue a documentação TOTVS, o std.ch/Clipper ou o uso nos
fontes, mas não foi conferido no Protheus.

## 1. Diferenças deliberadas em relação ao Protheus

| Assunto | X-Polio | Protheus | Como ter o do Protheus |
|---|---|---|---|
| `1 + "a"`, `"1000" - "1000"`, `"a" + 1.5` | concatena / 0 / concatena | erro de tipo | `#pragma OPERADORES PROTHEUS` ou ambiente Protheus (`RpcSetEnv(cEmp, cFil)`) |
| `ConOut(a, b, ...)` | imprime todos os argumentos, de qualquer tipo | imprime só o 1º, e só se for texto | — |
| `o::Metodo()` fora de método | executa como `o:Metodo()` | erro `variable does not exist OXSELF` | — |
| `1- -2^2` | aceito | erro de sintaxe C2003 | — |
| `TCSqlExec` | lógico ou número, conforme o uso no fonte | número | `#pragma TCSQLEXEC NUMERIC` |
| `CallProc` de `Len`, `SubStr`, `Upper`... | executa | `Nil` (o compilador do Protheus resolve antes) | — |
| `#include` de header ausente (fora dos padrões TOTVS/Harbour embutidos) | aviso no `check`; o resto do fonte segue | erro `C2090 File not found` | — (o X-Polio não tem o pacote de includes do ambiente) |
| `x :=` com o valor só na linha de baixo, sem `;` | aceito, com aviso no `check` | erro `C2003 Syntax Error` | — |
| `TimeGlbValue` de global existente | 0 | número negativo cujo significado não foi medido | — |
| Nome solto sem variável nem campo (`x := NAOEXISTE`) | `Nil` | erro `variable does not exist NAOEXISTE` (GenCode 14) | — (traduções de comando do compilador ainda carregam nomes soltos) |
| `DbSeek(x,, .T.)` (lLast) | posiciona no último registro da chave | erro `DBSeek - <lLast> Parameter not supported` | — |
| Nome de `.aph` com `.` ou espaço | trocado por `_` (`H_PG_Y`) | mantido (`H_PG.Y`) | — |
| `.aph` com fim de linha só LF | saída correta | perde o último caractere de cada linha | — |
| `PlayWave` | erro capturável | derruba a thread (FATAL) | — |
| `MsWrite` | aceita qualquer handle aberto | recusa handle de `FCreate` | — |
| `SAVE TO` / `RESTORE FROM` | arquivo JSON próprio (número, texto, lógico, data) | `.MEM` binário | — |
| Códigos de erro de método/atributo em objeto nativo | método inexistente dá o erro medido; **atributo** inexistente em objeto nativo não é checado | erro `invalid property` | — |

## 2. Não implementado

- **Funções** (1 uso cada no corpus): `PConvSoma1` (fórmula para 3+
  caracteres não decifrada), `MPDMNU2XNU` (menus `MPMENU_*` não modelados),
  `IPCStart` (semântica não descoberta), `PackRepository` (compacta o RPO,
  que o X-Polio não tem). Regras de módulo do ERP (566 nomes: `MATA*`,
  `FINA*`, `MaFis*`, `GetUserFor`, `WriteNewProf`, `SomaInc`...) não são
  reimplementadas: vão pela ponte `XPOLIOPONTE`.
- **Senhas da base de usuários**: o hash de `SYS_USR` é desconhecido;
  `PswName`, `PswChg`, `FWAuthAdmin`, `FWAuthUser` e
  `MPUserAccount:Authentication` nunca autenticam. `MPUserAccount`: métodos
  sem medição dão `Cannot find method`.
- **Comandos**: `LABEL FORM` e `REPORT FORM` (não existem no std.ch do
  Protheus; erro explícito); `ADDNODE`/`ADDITEM` da DSL de XML (semântica
  não documentada; erro explícito); `STORE HEADER/COLS` sem o `PLSMGER.CH`
  (erro explícito); `::&(cProp)` e `obj:&(cProp)` (erro do parser).
- **`INDEX ON ... UNIQUE/DESCENDING`**: erro explícito (índice temporário não
  suporta). `REINDEX` não faz nada (índices são recalculados a cada leitura).
- **`SEEK ... LAST` / `SOFTSEEK`**: precisam da expressão de chave, que vem
  do `INDEX ON`, do `IndRegua` ou do índice da `FWTemporaryTable`; sem
  nenhuma delas, erro.
- **RPC com AppServer Protheus**: `RpcConnect` devolve `Nil` (conexão
  recusada); o protocolo binário do AppServer não é falado — um Protheus só
  é alcançado pela ponte. `CreateRPCConn` e `CREATE RPCCONN` não existem no
  RPO medido.
- **Convivência pelo DBAccess** (`LEGACYLOCKBYNAME=0`, `LEGACYAUTONUM=0`): o
  bridge tem os comandos, mas neste build o `RpcSetEnv` em job falha nesse
  modo.
- **Tela**: `TTimer` só dispara no `MSDIALOG` do `advplc serve` (não no
  `--webapp-so`); `DEFINE BRUSH/PEN/MENU/TOOLBAR/COLUMN/QUERY` e `REDEFINE` (exceto `LISTBOX`/`PAGES`) não implementados; no modo
  web só botões e `LISTBOX FIELDS` aparecem, os demais controles guardam
  estado. A grade carrega até 5000 linhas; edição na célula
  (`FWBrwColumn:SetEdit`) é ignorada. `@ SAY` com `SET DEVICE TO PRINTER`
  fora de diálogo não vai ao arquivo de impressão.
- **Impressão**: `MSCB*` gera ZPL, EPL, PPLA e IPL e envia à porta
  (`LPTn`/`COMn`, arquivo ou `host:porta`). `OLE_*` não aceita `.dot` binário nem macros; `DataMatrix`, `EAN13` e
  `FWMsBar` da impressora são aceitos sem desenhar (sem codificador).
- **Classes de framework sem uso nos corpora**: `FWDynDialog`, `FWPanel`,
  `FWGroupBox`, `FWTabs`, `FWSplitter`, `FWTreeView` e `FWListView` não são
  instanciáveis (decisão de 2026-07-11; ver `docs/FRAMEWORK_CLASSES.md`).
- **Regex TLPP** (`tlpp.regex.Regex`): motor do Go, sem retrovisores nem
  lookaround; troca literal, sem `$1`. `Regex:Tokenizer` e
  `decimalPattern` não implementados. Qualificação parcial de namespace
  (`using namespace a` + `b.f()`) não implementada.

## 3. Comportamento não medido no Protheus

- **Comandos xBase**: formato da linha de `LIST`/`DISPLAY`, de `COPY TO ...
  SDF/DELIMITED`; `TOTAL` agrupa só consecutivos; `UPDATE` avalia a mesma
  chave nas duas áreas; `JOIN` sem `FIELDS`; `SET RELATION` posiciona o filho
  já na criação; `RELEASE ALL` solta só as Private da função; `SET DELETED`
  padrão ON nos comandos de varredura; `REPLACE` sem `RecLock` trava e grava
  sozinho; texto do erro de `PARAMTYPE`.
- **Tela e relatório (leva 8B)**: números soltos depois do `HEADER` do
  `LISTBOX` são larguras de coluna; seleção inicial por variável de texto;
  `ACTIVATE WIZARD` e `FWWizardControl:Activate` percorrem todos os passos
  como se o usuário avançasse; `APWizard:SetFinish` conclui pelo FINISH do
  assistente; `oDlg`/`oWnd` do `APWizard` são um `TPanel`; controles visuais sem tela não
  dão o erro "JOB threads doesn't support...".
- **Métodos de framework (leva 10D)**: `SetColSpace` em caracteres;
  `OnPrintLine`/`SetLineCondition` com `.F.` pulam a linha; `ClearData` não
  apaga no banco; `SetDelAllLine` não aplicado; `ClassName()` usa a grafia
  canônica; listas de métodos sem efeito são fechadas (método legítimo que
  faltar dá erro — acrescentar em `pkg/vm/protheus_leva8d_listas.go`).
- **AdvPL ASP**: escapes `<%%` e `%>` dentro de string de código.
- **Funções**: `CapitalAce` (regra deduzida das medições), `StripTags` com
  `.F.`, `X31UpdTable` (só o retorno foi medido), `FormataData` com data
  vazia fora do formato 1, `ThreadCount` (só o tipo), `PswBlock` com usuário
  existente (grava `USR_MSBLQL`), `CreateSession` com argumentos válidos,
  `MessageBox` com tela (códigos do Windows), `VTReadVar`/`VTInkey`/
  `VTAChoice` (derrubam o AppServer), unidades `nLarg`/`nAlt` de
  `Code128`/`Int25` com 5+ argumentos, QR Code (nível M, sem margem, 300 dpi),
  `MSMM` (quebra gravada como `\13\10`), `Rastro` com `MV_RASTRO = "S"`,
  `RecMoeda` da moeda 1, posições 8 e 10–16 do `AvSX3`, `FInfo` 12 e 15–29,
  POP3 com servidor, `MSOpenPort`/`MSRead`, `Array2Str` com encriptação.
- **TLPP**: nome curto sem `using` vale quando um só namespace do projeto o
  declara (o Protheus recusaria); `ns.Soma3` não acha `User Function Soma3`;
  `Regex` diferencia maiúsculas por padrão (a documentação se contradiz);
  retorno dos asserts do ProBat além de `assertOK`/`assertError`.
- **Bancos**: bridge DBAccess com MySQL dobra a `\` (não medido contra
  DBAccess real com MySQL); `Bof` e `DescribeTable` da área remota do
  DBAccess testados só com motor falso; `sql_mode` fixo na conexão MySQL
  (inclui `ONLY_FULL_GROUP_BY`).

## 4. Outras limitações conhecidas

- `#pragma OPERADORES` vale para o arquivo inteiro e só no nível do arquivo;
  macro `&` compilada em execução não herda o modo do fonte.
  `#pragma CALLPROC EXECUTA` reescreve `:CallProc(` também em strings e
  comentários.
- `TRPC:StartJob(..., .F.)` não espera o envio.
- Cache do `xFilial`: gravação no SX2/SM0 por caminho que não seja
  `TCSqlExec`/`MsUnlock` só é percebida na troca de empresa/filial.
- `XmlSaveStr` escreve os atributos na ordem do documento (o Protheus usa a
  ordem de hash do nome).
- `X3Uso` não considera o uso por módulo; `GetUserInfo` devolve só a
  execução atual.
- `FWLogMsg` grava no log do X-Polio (`ADVPP_LOG`), não no console.
- `%Exp:x%` com `x` entre `%...%` entra como trecho SQL, como no Protheus:
  valor digitado pelo usuário não deve chegar assim.
- Contas com número não inteiro: arredondamento a 15 dígitos e comparação
  com tolerância de ~5.5e-8, como medido; o custo é cerca de 16% a mais nas
  contas de ponto flutuante.
