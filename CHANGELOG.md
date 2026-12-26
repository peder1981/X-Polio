# Changelog

Todas as mudanças relevantes no projeto X-Polio.

## [6.8.1] — 2026-12-26

### Correções
- **`Default x := v` sobrescrevia o argumento informado.** Agora só grava, e só
  avalia `v`, quando `x` é `Nil`, como no Protheus (medido no AppServer com
  parâmetro, `Local` e `Private`; `0`, `""` e `.F.` são valores informados).
  Todas as versões anteriores tinham o defeito: uma função com
  `Default nQtd := 1` recebia sempre 1. **Fonte que contava com isso muda de
  resultado.**
- **`Default` em `::Prop`, `oObj:Prop`, `aArr[i]`, `Private` e `alias->campo`**
  era aceito e ignorado. Agora vale como nas variáveis locais.

## [6.8.0] — 2026-12-26

### Novidades
- **`FWHTTPLIMITS([nRedirects], [nMaxBytes], [lOnlyPublic])`**: limites para as
  requisições `FWHTTP*` seguintes, para falar com endereço não confiável.
  `nRedirects` 0 não segue redirecionamento e devolve o próprio 3xx;
  `nMaxBytes` recusa resposta maior que o teto sem lê-la inteira; com
  `lOnlyPublic` `.T.` só conecta a IP público, conferido depois do DNS e em
  cada redirecionamento (rede interna, loopback, link-local, CGNAT e
  equivalentes em IPv6 são recusados). Sem argumentos, volta ao padrão (5
  redirecionamentos, sem teto, qualquer destino).

### Correções
- **`FWHTTP*`**: cada requisição deixava uma conexão aberta com o servidor
  até ele fechá-la. A conexão agora é encerrada ao fim da requisição.

## [6.7.0] — 2026-12-24

Leva 13 de compatibilidade. Tudo medido no AppServer 20.3.2.14 (Docker P12).

### Novidades
- **Etiquetas `MSCB*`**: motor novo para ZPL (Zebra), EPL (Eltron), PPLA
  (Argox) e IPL (Intermec), byte a byte com o Protheus em 9 configurações de
  modelo, densidade e velocidade (goldens em `pkg/vm/testdata/mscb`). A
  porta do `MSCBPrinter` aceita `LPTn`/`COMn` (dispositivo no Windows,
  arquivo `lptn`/`comn` nos demais sistemas, como o Protheus), caminho de
  arquivo e `host:porta` (TCP, impressora de rede na 9100). Texto do PPLA em
  CP-1252; `MSCBLoadGrf` com BMP/PCX; `MSCBSayMemo` em ZPL devolve `""`.
- **`DEFINE FONT`** cria o `TFont` (antes: `cannot find function FONT`);
  `TFont:New` preenche `NAME`, `NWIDTH`, `NHEIGHT`, `BOLD`, `UNDERLINE` e
  `ITALIC`. `GetClassName` devolve o nome em maiúsculas.
- **`TTimer`** dispara no `MSDIALOG` do `advplc serve`: os ticks vêm do
  navegador, os `GET` são relidos depois de cada tick e `oDlg:End()` dentro
  do timer fecha o diálogo.
- **`VarSetGet(cVar, bBloco[, lApenasUpdate])`**: o bloco vira leitura e
  gravação da variável Private/Public, com o número de chamadas medido
  (leitura: 2 sem argumento; gravação: 2 sem argumento e 1 com o valor).
  Com `lApenasUpdate` a variável zera, a leitura é direta e a gravação guarda
  o retorno do bloco. **`VarRef(cVar, cExpr)`** devolve `.T.` e a variável
  passa a ler `Nil`, como no Protheus fora da interface.
- **`OLE_SaveFile`** grava sobre o arquivo do `OLE_OpenFile` ou do último
  `OLE_SaveAsFile` (documento novo de modelo dá erro, em vez de gravar sobre
  o modelo); **`OLE_Initialize`** é aceito.
- **`Type("ALIAS->CAMPO")`** devolve o tipo do campo (antes sempre `"U"`).

### Mudanças de comportamento (iguais ao Protheus)
- **Campo inexistente** em `ALIAS->CAMPO` (leitura, gravação ou em EOF) dá
  erro `invalid field name in Alias ALIAS->CAMPO` (GenCode 14). Antes
  devolvia `Nil` em silêncio.
- **Campo lido em EOF** devolve o branco do tipo (espaços no tamanho, `0`,
  data vazia, `.F.`). Antes devolvia `Nil`.
- **Colunas de controle**: `FCount`, `FieldName`, `FieldPos` e `DbStruct`
  não enxergam `R_E_C_N_O_` nem `D_E_L_E_T_` numa tabela; num alias de query
  `R_E_C_N_O_` aparece e `D_E_L_E_T_` não.
- **`DbSeek(x, .T.)`** e **`SET SOFTSEEK ON`** param no registro seguinte
  também em `FWTemporaryTable` e `IndRegua`; `DbSeek(x, .F.)` explícito vence
  o `SET SOFTSEEK ON`.

### Correções
- `oR`, `aND` e `nOt` no início da linha eram lidos como o operador da
  linha anterior (`nOt := 2` e, abaixo, `oR:FromJson(...)` dava erro de
  parse). `OR`/`AND` por extenso só valem como operador na mesma linha ou
  depois de continuação com `;`.

### Limitações
- Nome solto sem variável nem campo continua `Nil`; no Protheus é erro
  `variable does not exist`. Traduções de comando do compilador ainda
  carregam nomes soltos (`SET DEVICE TO SCREEN`, `VTSay ... WEB`, colunas do
  `MsGetDados`).
- `DbSeek(x,, .T.)` (lLast) continua aceito; no Protheus é erro.
- `TTimer` não dispara no modo `--webapp-so` (protocolo do WebApp TOTVS).

## [6.6.2] — 2026-12-23

Correções a partir da validação da 6.6.1 (deploy no RPO de um ambiente de
compilação Protheus e bateria de testes de outro agente).

### Correções
- **`-D` / `--define`**: o símbolo definido na linha de comando era gravado
  numa cópia do mapa de definições e se perdia; `#ifdef DEBUG` com
  `-D DEBUG=1` caía no ramo errado. Vale para `run`, `check`, `compile`,
  `serve`, `build` e `deploy`.
- **`advplc check`**:
  - `Local nX :=` (ou `nX :=`) seguido de comando (`Return`, `EndIf`...) ou
    do fim do arquivo é erro `C2003 Syntax Error`, como no Protheus
    (medido). Valor na linha de baixo sem `;` no fim da anterior
    (`aX :=` e `{...}` na linha seguinte) o Protheus também recusa, mas há
    programa X-Polio rodando assim: fica aceito, com aviso C2003. A
    continuação com `;` segue aceita sem aviso.
  - `#include` de header que não existe e não é um dos headers padrão
    embutidos (TOTVS e Harbour) gera aviso com o código do Protheus
    (`Error C2090 File not found`). Até aqui sumia em silêncio. É aviso, não
    erro, pela mesma regra do include de fonte inexistente (4.8.1): o
    X-Polio não tem o pacote de includes do ambiente.
  - String sem fechar (`cX := "abc`) continua aceita: o Protheus também
    compila (medido).
- **`advplc deploy`**:
  - O compilador do Protheus sai com código 0 mesmo recusando o fonte
    (`Error C2090`). O deploy agora lê a saída e, com código 0 e linha de
    erro (`Error C9999`, `C9999 Syntax Error`, `compilation failed`,
    `Errors(n)`), sai com 1. A chave `erro` do perfil troca a expressão.
  - Nova marca `{includes}`: as pastas do `-I` e a de cada fonte
    (absolutas, separadas por `;`) chegam ao roteiro do compilador externo. Antes o `-I` valia só para
    o check, e o compilador externo recusava o include que o check aceitara.
    Com `-I` e sem `{includes}` no perfil, o deploy avisa.
- **`advplc debug`**: a saída do programa (`ConOut` e afins) ia direto ao
  stdout, que é o canal das mensagens DAP, e quebrava a sessão no primeiro
  `ConOut`. Agora chega ao editor só como evento `output`.
- **`RpcConnect` com servidor TLS** (`advplc rpc --tls-cert`): o cliente
  falava HTTP e devolvia `Nil`. Agora percebe o servidor HTTPS e passa a
  usá-lo; certificado próprio é aceito com `ADVPP_RPC_CA` (arquivo PEM).
- **`FWGridProcess`**: o `bProcess` e o bloco de `SetAfterExecute` rodavam
  numa VM à parte e não enxergavam as `Private` da rotina; no padrão do
  TDN (`Private oGrid` usado dentro do `bProcess`), o `oGrid` chegava `Nil`
  e a rotina abortava sem terminar. Agora rodam na thread da rotina, como no
  Protheus. As threads do grid (`CallExecute`) continuam isoladas.
- **Variáveis globais**:
  - `GetGlbVars(cNome, @xVar)` não gravava nada na variável (limitação
    antiga). Agora grava uma cópia do que o `PutGlbVars` guardou e devolve
    `.T.` (`.F.` se não existe), como no Protheus (medido). O `PutGlbVars`
    também guarda cópia.
  - Novas `MemGlbSize()` (bytes ocupados, aproximado) e
    `TimeGlbValue(cNome)` (-1 se não existe, medido; existindo, ver
    `docs/LIMITACOES.md`).
- **`advplc build`**: o executável usa Fyne, que exige CGO e um compilador
  C. Sem ele, o build falhava com erro genérico do Go; agora para antes e
  diz o que instalar (gcc, MinGW-w64 no Windows, Xcode Command Line Tools no
  macOS) ou que `CGO_ENABLED=0` está no ambiente.
- **Extensão do VS Code**: `F5` não roda mais o arquivo. Ele estava preso ao
  Run e, numa sessão de debug parada num breakpoint, rodava o arquivo de
  novo em vez de continuar. Agora `F9` roda e `F5` é o do VS Code (iniciar
  ou continuar o debug), como o README da extensão já descrevia.
- **Testes**: os testes que sobem servidor (REST, MCP, menu web) deixavam o
  processo órfão quando o `go test` era morto (timeout, Ctrl+C): um servidor
  REST ficou 23 horas no ar. No Linux o filho agora morre junto com o teste;
  em todo sistema ele é derrubado e esperado no fim do teste.

### Conferido e sem mudança
- `CallProc(...)` como função solta: o Protheus dá o mesmo erro do X-Polio
  (`cannot find function CALLPROC in AppMap`, medido). Só existe como
  método do objeto de `RpcConnect`.
- `tGrpc`: segue o TDN, que define um conjunto fixo de mensagens
  (`ClientSetup`, `TenantSetup`, `TenantUndo`, `SendMessage`,
  `WaitForMessages`, `AckMessage`). Não há método `Ping`, e o `MsgContent`
  só muda em `WaitForMessages`.

## [6.6.1] — 2026-12-23

### Avisos
- O `advplc check` avisa da potência sem parênteses onde a ordem do Protheus
  muda o valor em relação à conta da matemática e ao X-Polio até a 6.5.0:
  `*`, `/`, `%` ou outra potência antes do `^`/`**`, ou menos no início
  (`8/2^2` dá 16, `2^3^2` dá 64, `-2^2` dá -4). `2^3*2` e `16/(2^n)` não
  avisam. A precedência da 6.6.0 é mudança de comportamento e faltou na
  lista dessa versão: na rede XOTVS, `XO_RECOMPENSA / 2 ^ nEra` passou a
  dar 1 fatia de recompensa, e o fonte foi corrigido com parênteses.

### Correções
- Erros e avisos de um fonte com `#define`, `#undef`, `#ifdef`/`#else`/
  `#endif` ou `#xcommand`/`#command` mostram a linha certa. Cada linha de
  diretiva saía da contagem: no `advplc check`, um erro na linha 8 depois de
  três `#define` aparecia na linha 5. Um include (`.ch`) continua ocupando só
  a linha do `#include`.
- `FWxFilial` sem SX2 volta à regra do próprio X-Polio, como até a 6.2.0:
  a filial em 6 posições pelo `X2_FILIAL_COMPART`, ou 6 brancos sem filial
  ativa. Desde a 6.3.0, numa base sem dicionário e sem filial ativa, ela
  devolvia brancos do tamanho de `FWSizeFilial` (2). Uma aplicação nativa
  que grava a filial com 6 brancos deixava de achar as próprias linhas: no
  GEBAN, 27 testes passaram a falhar (apuração do Simples, contábil, fiscal,
  derivados). Com SX2 nada muda: vale o modo da tabela, como no Protheus.
  `xFilial` sem SX2 segue com o tamanho da filial.

### Observação para quem migra da 6.1.3 ou anterior
- Desde a 6.2.0, `DbAppend()` e `RecLock(cAlias, .T.)` incluem um registro
  cada, como no Protheus. Código que chamava `DbAppend()` antes do
  `RecLock(.T.)` (necessário até a 6.1.3, quando o `RecLock(.T.)` sozinho
  abortava em tabela vazia) passa a gravar dois registros, um vazio. Tire o
  `DbAppend()`.

## [6.6.0] — 2026-12-23

Levas 8 a 12 de compatibilidade com o Protheus, a partir de um levantamento
sobre 24.596 fontes reais. No corpus, as falhas do `advplc check` caíram de
185 para 94, sem nenhuma falha nova. As limitações que restam estão em
`docs/LIMITACOES.md`.

### Mudanças de comportamento (podem alterar a saída de programas existentes)
- **Método inexistente dá erro**, como no Protheus: `Cannot find method
  CLASSE:METODO`, GenCode 13, SubCode 0. Vale para classes do usuário,
  classes nativas, JsonObject e controles de tela. O erro pode ser capturado
  por ErrorBlock, `Begin Sequence` e `Try/Catch`. Antes, objeto nativo
  ignorava o método e devolvia Nil, e classe do usuário abortava o programa
  sem passar pelo ErrorBlock. Cada classe nativa tem a lista explícita dos
  métodos legítimos sem efeito fora da tela.
- **Atributo inexistente dá erro** em classe do usuário e em JsonObject via
  `:`, na leitura e na gravação: `invalid property NOME`, GenCode 14.
  `oJson["chave"]` não mudou. Gravar chave nova com `oJson:chave := x` passa
  a falhar; use `oJson["chave"] := x`.
- **Formatação numérica do Protheus**, medida em 942 casos: `Str`,
  `StrZero`, `Transform` (máscaras `@E @R @Z @( @) @! @S`), `PadL/R/C`,
  `cValToChar`, `Val`, `Int`, `Round`, `NoRound`, `Mod` e `Sqrt`.
  - `Str(n)` sem tamanho põe 14 espaços antes de número positivo e 13 antes
    de zero ou negativo (`Str(5)` = 14 espaços + `"5"`). `Str(1.33,12,2)` dá
    `"        1.33"`, e o estouro sai com `*`.
  - `cValToChar` de número não inteiro mostra até 8 casas.
  - `Val("1e3")` = 1000 e `Val("0x10")` = 16.
  - Contas com número não inteiro arredondam a 15 dígitos (`0.1+0.2` = 0.3),
    e a comparação tem tolerância de cerca de 5.5e-8.
  - `x/0` dá 0 sem erro, e `x%0` dá erro.
  - Para texto sem alinhamento, use `cValToChar` ou `AllTrim(Str(n))`.
- **Precedência de `^`/`**`**, medida: mesmo nível de `*`, `/` e `%`, da
  esquerda para a direita (`2*3^2` = 36, `2^3^2` = 64). O menos no início do
  termo nega a cadeia inteira (`-2^2` = -4, `-2*3^2` = -36).
- **`DbSeek` sem achar a chave** deixa a área em EOF (`Found()` .F.),
  como o comando `SEEK`, em todos os motores.
- **`a[][n]`** dá o erro medido `type mismatch in array subscriptor`
  (GenCode 33), em vez de ler `a[Nil][n]`.
- **`SubStr` com início negativo** conta a partir do fim
  (`SubStr("abcdef",-2,2)` = `"ef"`).
- **`Soma1`** com caractere não alfanumérico segue o Protheus
  (`Soma1("A-9")` = `"A0A"`).
- **Saída do `.aph`** termina cada linha em CRLF.

### Comandos xBase (leva 8A)
- **Comandos de banco que passavam no `check` e quebravam na execução**
  agora funcionam em SQLite, no motor remoto e no bridge DBAccess:
  - `REPLACE`, `COUNT/SUM/AVERAGE TO`, `DELETE`/`RECALL` e `LOCATE`/`CONTINUE`,
    com as cláusulas `FOR/WHILE/NEXT/RECORD/REST/ALL`;
  - `SET FILTER`, `SET DELETED`, `SET INDEX` e `SET ORDER`;
  - `USE ... ALIAS/NEW/SHARED/EXCLUSIVE/VIA/INDEX`, `INDEX ON ... TO/TAG`;
  - `APPEND FROM` e `COPY TO` (tabela, SDF e DELIMITED), `COPY TO MEMORY`;
  - `STORE`, `RELEASE`, `PARAMTYPE`, `COPY FILE`, `ERASE`, `RENAME`,
    `RESET ENVIRONMENT`, além dos `SET` de ambiente.
  - `REPLACE` grava pela trava do programa ou trava e grava sozinho.
- **Comandos do std.ch que eram ignorados em silêncio** passam a executar:
  - navegação e área: `GO TOP/BOTTOM/n`, `GOTO`, `SKIP`, `SEEK`/`FIND`,
    `SELECT`, `APPEND BLANK`, `PACK`, `ZAP`, `COMMIT`, `UNLOCK`, `CLOSE ...`,
    `REINDEX`, `TCQUERY`;
  - console e programa: `CLEAR`, `WAIT`, `INPUT`, `DO ... WITH`, `RUN`,
    `TYPE`, `SAVE TO`/`RESTORE FROM`, `?`/`??`;
  - as abreviações de 4 letras (`REPL`, `DELE`, `SELE`...).
  - Comando do std.ch em forma que não é reconhecida gera aviso no `check`.
- `SORT`, `TOTAL`, `UPDATE`, `JOIN`, `COPY STRUCTURE [EXTENDED]`,
  `CREATE [FROM]` e `LIST/DISPLAY` chamam as funções que o std.ch manda
  (`__dbSort`, `__dbTotal`...).
- `SET RELATION TO ... INTO ... [ADDITIVE]`, `DbSetRelation`,
  `DbClearRelation`, `DbRelation` e `DbRSelect`, com relações em cascata.
- `SET ALTERNATE/PRINTER/EXTRA TO arq`, `SET CONSOLE` e `CLOSE ALTERNATE`
  gravam a saída de `?`, `QOut`, `LIST` e `TYPE`. `READ` ativa os `@ GET`.
- **Campo com nome em macro** (`ALIAS->&(cCampo)`, `(cAlias)->&cVar.`,
  `M->&(x)`) e atribuição a macro (`&cVar := x`, `&(cAlias+"->"+cCampo) := x`)
  eram descartados em silêncio. Agora leem e gravam.
- DSL de XML e portal: `CREATE ... XMLSTRING/XMLFILE`, `SAVE ... XMLSTRING/
  XMLFILE`, `DELETENODE`, `XMLError()`, `WEB EXTENDED INIT ... END`,
  `DBADDTREE`/`DBADDITEM`/`DBENDTREE`.
- `__DbZap`/`__DbPack` recarregam a área, e `RecCount()` fica certo logo
  depois. `DbGoTo` posiciona no motor remoto e no bridge. `DbFilterCB()`
  devolve o bloco do `DbSetFilter`.

### Comandos de tela e relatório (leva 8B)
- `@ l,c LISTBOX/CHECKBOX/COMBOBOX/RADIO/GROUP/BMPBUTTON/BITMAP/FOLDER/
  MSPANEL/SCROLLBOX/BTNBMP/METER/MSGRAPHIC`, além de `DEFINE WIZARD/TIMER/
  BUTTONBAR/BUTTON/CURSOR/PAGES/MSGITEM/WINDOW/DIALOG`. Também `DEFINE
  REPORT/SECTION/CELL/BREAK/FUNCTION` sobre o `TReport`, `SET KEY` real e
  `MENUITEM`. Esses comandos davam "cannot find function AT_LISTBOX" e agora
  criam os objetos com os argumentos dos `#xcommand` oficiais.
- Classes novas: `TListBox`, `TCheckBox`, `TComboBox`, `TRadMenu`, `TGroup`,
  `TBitmap`, `TBmpRep`, `TFolder`, `TTabs`, `TPanel`, `TScrollBox`, `TTimer`,
  `TBar`, `TBtnBmp`, `SButton`, `TMsgBar`, `TMsgItem`, `TPages` e `APWizard`.
- `LISTBOX ... FIELDS HEADER "a","b" 50,40` é aceito; os números são as
  larguras das colunas.
- `PCount()` dentro de bloco chamado pela VM passa a contar os argumentos.
- **Assistentes:** `FWWizardControl`/`FWWizardStep` passam a existir (fonte
  de cliente dava "cannot find function"). `APWizard():New(...)` devolvia Nil
  e agora devolve o assistente. O `APWizard` ganhou `oMPanel`, `nPanel`,
  `oFinish`, `oCancel`, `oBack`, `oNext`, `oDlg`/`oWnd` e `SetFinish()`, que
  conclui pelo FINISH do próprio assistente. Sem tela, `Activate()` percorre
  os passos como se o usuário avançasse (não medido no Protheus).

### TLPP (leva 9)
- **Chamada qualificada por namespace** (`ns.U_Func()`, `ns.Func()`)
  funciona no mesmo fonte e entre arquivos do projeto (`advplc serve` de um
  diretório). Combina com `using
  namespace` e aceita a mesma função ou classe em namespaces diferentes.
- `bSETGET(x)` é intrínseco do compilador: Local, Private, campo, elemento
  de array e `::prop`. `::prop` dentro de bloco criado em método usa o Self
  do método.
- `tlpp.ffunc`, `tlpp.call`, a classe `tlpp.regex.Regex` e o catálogo
  inteiro de asserts do ProBat (`tlpp.probat.assert*`). Parâmetros `@`
  funcionam em método nativo.

### Métodos e funções de framework (leva 10)
- Métodos que faltavam: TReport/TRSection/TRCell/TRBreak (`SetTotalInLine`,
  `SetPageBreak`, `SetHeaderPage`, `OnPrintLine`...), grid MVC
  (`SetUniqueLine`, `SetMaxLine`, `SetOnlyQuery`, `ClearData`...), `FWBulk`,
  `TXMLManager`, `JsonObject:GetJsonValue/GetJsonObject`, `FWSX1Util`,
  `FWSM0Util`, impressora e browses.
- Cerca de 300 funções de framework, implementadas com o comportamento
  medido:
  - texto e data: `Replace`, `StripTags`, `RetSem`, `CapitalAce`...;
  - dicionário: `X31UpdTable`, `X3Combo`, `TableIndic`, `FWX2Nome`...;
  - usuário e sessão sobre `SYS_USR`/`SYS_GRP_GROUP`;
  - interface fora da tela, com o retorno do Protheus em job;
  - terminal VT no console, HTTP/FTP, workflow/EAI e impressão.
  - A classificação dos 875 nomes que faltavam separou framework (implementado)
    de regra de módulo do ERP (ponte).
- Impressão: codificador de QR Code próprio (versões 1–40, quatro níveis),
  `QRCode` na impressora, `FWQRCode`. `Code128C` com 4 argumentos usa a
  altura em pixels.
- `TWFProcess:Start`: o ID segue o formato medido.

### AdvPL ASP (leva 11)
- **`.aph` compila como `H_Nome()`** em `run`, `check`, `compile`, `deploy`
  e no `advplc serve` de um diretório. `<% código %>` executa e
  `<%= expr %>` usa a regra de `cValToChar`. `H_Nome` aceita parâmetros. A
  saída sai em CRLF, e linha só de código não gera saída. Os 86 `.aph` do
  corpus passam no `check`.

### Bancos de dados (leva 12)
- **Motor MySQL/MariaDB** (`DbConnection`/`DBSetDriver` com `MYSQL` ou
  `MARIADB`), com o mesmo contrato dos outros motores.
- **Integração real** com Postgres, SQL Server, Oracle e MySQL. `tests/db/up.sh`
  e `down.sh` sobem os bancos em Docker, e `tests/db/run.sh` roda a bateria
  (8 programas `.prw` com saída idêntica nos 5 motores, mais MVC). O job
  `db-integration` do CI roda a mesma bateria com os 4 bancos.
- Defeitos corrigidos:
  - **Postgres:** tabela ausente dentro de transação abortava a transação.
  - **Postgres, SQL Server e MySQL:** decimais vinham com zeros à direita
    (`"65.00"`).
  - **Motores remotos:**
    - `DbCreate` usava DDL de SQLite e falhava em silêncio;
    - BeginSql, TCQuery, MPSysOpenQuery e `FWExecStatement:OpenAlias`
      falhavam com conexão remota;
    - `TCGenQry` vinha em ordem alfabética.
  - **MySQL (injeção):** `\` no valor abria brecha em
    `FWPreparedStatement`/`%Exp%`. Agora a conexão usa `NO_BACKSLASH_ESCAPES`
    e a VM dobra a `\` quando o servidor a trata como escape.

## [6.5.0] — 2026-12-22

### Leva 7 — Motor
- **A ponte com o Protheus leva o contexto de quem chama:** as variáveis
  `Private`/`Public` visíveis que atravessam a ponte (número, texto, lógico,
  data, array, como `aCols` e `aHeader`) viram `Private` na função chamada,
  e o que ela alterar volta para as variáveis do X-Polio. A área corrente
  vai junto (alias e registro) e o registro final volta. Bloco, objeto,
  variáveis do ambiente (`cEmpAnt`, `cFilAnt`...) e nomes que colidem com a
  própria ponte ficam de fora. Exige o `XPOLIOPONTE.tlpp` desta versão
  compilado no Protheus. Verificado contra o AppServer do Docker.
- **O operador `&` enxerga as `Local` de quem o executa**, como no Protheus
  (medido): `&("nLoc")` lê, `&("nLoc := 5")` grava, `&("FreeObj(oLoc)")`
  limpa e o bloco criado pela macro também as vê. `Type("nLoc")` continua
  `U`. As variáveis de fora capturadas por um codeblock não entram.

### Leva 7 — Funções
- **`IsMoney`, `FWCutOff`, `GetFilRecnos` e `SQLToTrb`**, com o
  comportamento medido no Protheus: `IsMoney` compara com o símbolo das
  moedas (`MV_SIMB1` a `MV_SIMB5`; só `R$` foi medido); `FWCutOff` tira CR,
  LF e TAB sem cortar tamanho; `GetFilRecnos` devolve `{filial, recno do
  SM0}` da faixa; `SQLToTrb` acrescenta as linhas da consulta no alias já
  aberto, convertendo pelo tipo de `aStru`.
- Continuam pela ponte (regras do ERP): `NxtSX5Nota`, `MPUserAccount`,
  `FWTableAtt`, `WriteNewProf`, `X31UpdTable`, `ConPad1`, `FWCalcStruct`,
  `FWExecModalView`, `Condicao`, `GetUsrCode`, `GetUserFor`, `FWAuthAdmin`.

### Leva 7 — Sintaxe
- Passam a compilar construções que o Protheus aceita (medido no compilador
  dele): atribuição composta encadeada (`a += b += c`), `@` com coluna
  composta e com 4 coordenadas e `BOX`, `: =` com espaço, `MSGET` com
  atribuição, `PARAMTYPE` com vários tipos, `*` colado num fechamento de
  bloco (`EndIf*`), `SET COLOR TO W+/R` sem aspas, `a[][n]`, `o::Metodo()`,
  `@ x,y PSAY` depois de `Return` e opcionais dentro de grupo no
  `#command`.
- `%exp:x%` fora de `BeginSql` vale `x` (medido) e `--n += 2` faz o
  pré-decremento e descarta o `+=` (medido: 10 vira 9).
- No corpus de 24.381 fontes reais, as recusas de fontes que o Protheus
  compila caíram de 20 para 1 (falhas totais de 132 para 98, nenhuma nova).

### Leva 7 — Limitações conhecidas
- (resolvido na leva 8B) `LISTBOX ... FIELDS HEADER "a","b" 50,40 SIZE ...`
  (números soltos depois do `HEADER`) era recusado; agora vale como larguras.
- `a += b += c` associa pela direita e `o::Metodo()`/`a[][n]` executam como
  `o:Metodo()`/`a[Nil][n]`: aceitos porque o Protheus compila; o que ele
  faz em execução não foi medido.
- Unidades de `nLarg`/`nAlt` dos códigos de barras nas impressoras não
  medidas. `Bof` da área remota do DBAccess e `DescribeTable` testados só
  com motor falso.

### Leva 7 — Dados
- **`Soma1`** como no Protheus (medido no 7.00.210324P): só dígitos soma em
  decimal na mesma largura (espaço vale zero); com letra, ou só noves, soma
  em base 36 (0-9, A-Z) com vai-um; estouro dá `nTam` zeros (seis sem
  `nTam`); `Soma1(Nil)` dá erro. `z` minúsculo com vai-um não foi medido
  (tratado como `Z`).
- **`DataValida`** pula também os feriados da tabela 63 do SX5 (`DD/MM`
  anual ou `DD/MM/AA` num ano só), lidos uma vez por empresa/filial. Sem
  SX5, só fim de semana.
- **`Bof()`** fica `.T.` depois de `DbSkip(-1)` no primeiro registro (o
  `Recno()` não muda), em SQLite, motores remotos, bridge DBAccess (modo
  memória) e com filtro. Na área remota do DBAccess vale o `Bof` do servidor.
- **`ChangeQuery`** traduz concatenação de texto com `+`: `||` no Oracle,
  Postgres e SQLite, `CONCAT(...)` no MySQL; MSSQL fica como está. Só os
  casos inequívocos (um operando é literal, função de texto, `CAST` para
  caractere); soma numérica e literais não mudam. MySQL ganha também
  `ISNULL`, `LEN` e `GETDATE()`.
- **`DBSTRUCT`/`TCSTRUCT`** leem a estrutura pelo DBAccess (metadados da
  consulta da bridge: nome, tipo, tamanho, decimais). No `TCSTRUCT` via
  DBAccess a coluna "nulo" vem sempre `.T.` (a bridge não informa).

### Leva 7 — Impressão
- **`SayBitmap` desenha no PDF** (TMSPrinter/FWMsPrinter): PNG, JPEG e BMP
  embutidos como imagem, em pixels de 300 dpi como `Say`/`Box`; sem
  largura/altura usa o tamanho nativo. Arquivo inexistente ou ilegível não
  desenha e não gera erro.
- **Código de barras nas impressoras:** `Code128`, `Code128B`, `Code128C` (com
  dígito verificador) e `Int25` (para boleto) desenham as barras no PDF;
  `nLarg`/`nAlt` em cm (módulo 0,025 e altura 1,0 por padrão), `lLegenda` e
  fonte imprimem o texto abaixo. Unidades de `nLarg`/`nAlt` não medidas no
  Protheus.
- `QRCode` continua sem desenhar (não há codificador de QR no projeto).

## [6.4.0] — 2026-12-22

### Added
- **`advplc deploy <fonte...> [--perfil xpolio-deploy.ini] [-I pasta]`:**
  roda o `check` em todos os fontes e, só se todos passarem, chama o
  compilador externo do perfil (`programa`, `argumentos`, `modelo`). O
  modelo vira um roteiro temporário em CP1252 (permissão 0600, apagado no
  fim), com `{fontes}` e `{env:NOME}` substituídos; variável ausente é erro.
  O código de saída é o do compilador externo. Verificado ponta a ponta:
  dois fontes entregues assim à ferramenta de linha de comando oficial do
  ERP foram compilados no repositório do servidor de aplicação (Docker) e a
  função executou lá.

### Mudanças de comportamento
- **`check`, `run` e `build` recusam bloco sem fechamento e lista de
  parâmetros sem `)`**, como o compilador do Protheus (C2024 e C2002,
  medidos no AppServer 7.00.210324P). Antes o bloco era fechado em silêncio
  no fim da função e o fonte rodava diferente do Protheus. Mensagens: `If
  aberto na linha N sem fechamento (EndIf)` e `lista de parâmetros aberta na
  linha N sem ')'`. Num corpus de 24.710 fontes reais, 21 passaram a falhar:
  todos são recusados pelo Protheus ou têm o defeito no próprio fonte
  (`While` fechado por `EndIf`, `Else If` sem os `EndIf` aninhados, arquivo
  truncado).

### Fixed
- `Return` sem valor não leva mais o comando da linha seguinte como valor:
  um `ConOut(...)` depois do `Return` era executado. O código depois do
  `Return` é código morto, checado mas não executado.
- `COPY TO`, `APPEND FROM`, `INDEX ON`, `DELETE` e `LOCATE` não leem mais o
  `Next`/`For`/`While` da linha de baixo como cláusula.
- Aceitos: `End Try` em duas palavras e `TRY EXCEPTION ... END TRY`;
  `EndSequence` numa palavra; fechamento abreviado a 4 letras (`EndI`,
  `EndD`, `EndC`, `Retu`, `Othe`); fechamento com byte não-ASCII grudado
  (`endif` + caractere CP1252 solto); acento grave no meio de um nome
  (``o`bject``); resto de linha depois de `Do Case`.
- `Begin Transaction` fechado fora da estrutura em que abriu (`If ... Begin
  Transaction ... End If ... End Transaction`) vira `BeginTran()` e
  `EndTran()`, como no Protheus, em vez de deixar o `If` aberto.
- Menu legado: `MENU`, `ENDMENU` e `MENUITEM` são comandos de linha; o
  código entre eles (For/If, com `MENU` aninhado em ramos de um If) é lido
  normalmente. `MENUITEM` sem texto não leva mais o `ENDMENU` de baixo.

## [6.3.0] — 2026-12-22

Compatibilidade Protheus, leva 4. O comportamento foi medido rodando cada
função no Protheus real (build 7.00.210324P, em container Docker).

### Added
- **Dicionário:** `FWVetByDic` (ordena pelo `X3_ORDEM`; campo fora do SX3,
  inclusive em minúscula, vai para o fim), `ChkFile` (não muda a área atual;
  com novo alias, abre e seleciona), `AliasInDic`, `FWSX3Util`
  (`GetFieldType`, `GetFieldStruct`, `GetDescription`, `GetAllFields`,
  `GetListFieldsStruct`) e `GetAdvFVal` (sem achar, devolve o campo em branco
  e ignora o valor padrão, como o Protheus; alias, ordem e registro voltam).
- **Usuários:** `PswOrder`, `PswSeek` (ordem 1 pelo ID, 2 pelo login) e
  `PswRet` (`{aUser(26), aCfg(13), aMenus(99), aExtra(4)}`) lendo
  `SYS_USR`, `SYS_USR_GROUPS`, `SYS_USR_MODULE` e `SYS_USR_VINCFUNC`;
  `SetModulo` (`cModulo`/`nModulo` com a numeração do Protheus 12).
- **Moeda:** `xMoeda` (valor × taxa de origem ÷ taxa de destino, truncado nas
  casas decimais; taxa zero ou sem cotação dá 0) e `RecMoeda`, pelo `SM2`;
  `Rastro` (`MV_RASTRO` e `B1_RASTRO`).
- **Empresa:** `OpenSM0`/`OpenSM0Excl` (SM0 ou `SYS_COMPANY`),
  `FWGrpCompany` e `FWSM0Util():GetSM0Data`.
- **Browses:** controle de grade no `MSDIALOG` (web, terminal e Fyne), com
  marca, legenda e linha escolhida. Usam a grade: `MsSelect` (dentro do
  diálogo), `MBrowse` e `MarkBrow` (janela com os botões do `aRotina`, que
  recebem `cAlias, nReg, nOpc`, com `INCLUI`/`ALTERA`), `FWMarkBrowse` e
  `FWBrowse` (alias, query ou array; `FWBrwColumn`, `AddLegend`,
  `SetFilterDefault`, `SetMenuDef`, `SetOwner`, `Mark`, `IsMark`, `AllMark`)
  e `BrwLegenda`.
- **Outras:** `GetMark` (marca de 2 caracteres, sem repetir entre processos),
  `FWJsonDeserialize`, `FWFileReader` (linhas separadas por CRLF, como o
  Protheus), `GdDeleted`, `SimpleLock`, `FWLogMsg` (linha estruturada no log
  do X-Polio), `PutSX1` (cria o SX1 se faltar; não altera pergunta
  existente), `ApMsgYesNo`, `FWAlertYesNo`, `LjMsgRun`, `FWGetDialogSize`,
  `CursorWait`/`CursorArrow` e `GetWSCError`.

### Fixed
- `FWAliasInDic` devolvia sempre `.F.`; agora consulta o SX2.
- `UsrRetName`/`UsrFullName`/`UsrRetMail` devolviam `"USER"`/vazio; agora
  leem o cadastro de usuários.
- `MarkBrow` não fazia nada.

### Limitações conhecidas
- `RpcConnect` (RPC entre AppServers Protheus) não existe no X-Polio: devolve
  `Nil`, o retorno de conexão recusada.
- `PswRet`: `aUser[11]` (superiores) vem vazio, e `aCfg` traz os valores
  padrão medidos (horários livres, spool, driver), menos os acessos
  (`aCfg[5]`), que vêm do `SYS_USR_ACCESS`. `PswSeek(x, .F.)` busca no
  `SYS_GRP_GROUP`.
- `Rastro` com `MV_RASTRO = "S"` e `RecMoeda` da moeda 1 não foram medidos
  no Protheus (a base de teste não tinha esses dados).
- A grade carrega até 5000 linhas. Edição na célula (`FWBrwColumn:SetEdit`)
  e os ajustes de aparência do framework são ignorados.
- `FWLogMsg` grava no log do X-Polio (`ADVPP_LOG`; padrão
  `x-polio/advpp.log` na pasta de cache do usuário, só leitura do dono), não
  no console: o AppServer padrão também não escreve nada no console.
- `xMoeda` sem casas decimais usa as da moeda de destino (`MV_CENT`,
  `MV_CENT2`...), ou 2.
- `GetMark` disputando o mesmo número com outro processo dentro de
  `Begin Transaction` no Postgres invalida a transação (caso raro).

### Leva 5 — Added
Comportamento medido no Protheus real (build 7.00.210324P, Docker) onde
indicado.
- **Datas e texto:** `MesExtenso` (também com caractere, grafia "Marco"),
  `MesAno`, `FirstDay`, `LastDate`, `DaySum`/`DaySub`, `MonthSum`/`MonthSub`
  e `YearSum`/`YearSub` (ajustam ao último dia do mês), `DateDiffDay`,
  `DateDiffMonth` (meses de calendário), `DateDiffYear` (anos completos),
  `Extenso` (regras de "E" e vírgula, milhão/bilhão "DE REAIS", zero e
  negativo devolvem vazio, moeda 2 em dólares), `Modulo11` (pesos opcionais;
  letra devolve `.F.`), `MsDate`, `AlwaysTrue`/`AlwaysFalse`, `Transf`,
  `Replic`.
- **Dicionário e filial:** `AvSX3` (17 posições; campo inexistente com
  "#Erro"), `X3Titulo`, `X3Descric`, `X3Uso` (pelo `X3_USADO` de 120
  posições), `X5Descri`, `Tabela`, `MsDecimais`, `FWSizeFilial`, `FWCodEmp`,
  `FWFilial`, `FWFilialName`, `Contar`, `SqlOrder`, `SaveOrd`/`RestOrd`,
  `DbClearFil`, `MsGoto`.
- **Utilitários:** `FWJsonSerialize` (data como `Date(<ms>)` da meia-noite
  UTC), `FWMakeDir`, `MontaDir`, `FWFilExist`, `MsFCreate`, `GetRemoteType`,
  `GetVersao`, `ExistFunc`, `LastKey`, `ApMsgInfo`/`ApMsgAlert`/`ApMsgStop`,
  `MsgNoYes`, `GetUserInfo`, `FWWriteProfString`/`FWGetProfString`,
  `DescFun`, `ConvUm`.
- **Tela:** `MsGetDados` (sobre `aHeader`/`aCols`, `LinhaOk`/`TudoOk`),
  `FWDialogModal`, `FWLayer`, `TWBrowse`/`TCBrowse`, `GetWndDefault`,
  `SysRefresh`, `MsProcTxt`, `FilBrowse`/`EndFilBrw`, `GetDRefresh`.
- **Impressão:** `Impr`, `AvalImp`, `ReadDriver`, `__PrtThinLine`; etiquetas
  Zebra `MSCBPrinter`, `MSCBBegin`, `MSCBSay`, `MSCBSayBar`, `MSCBBox`,
  `MSCBLineH`/`V`, `MSCBEnd`, `MSCBClosePrinter` (gera ZPL em arquivo de
  spool); Word `OLE_CreateLink`, `OLE_NewFile`, `OLE_SetDocumentVar`,
  `OLE_UpdateFields`, `OLE_SaveAsFile`, `OLE_PrintFile`, `OLE_CloseFile`,
  `OLE_CloseLink` sobre modelos `.docx`/`.dotx`, sem precisar do Word.
- **Motor:** `LockByName`/`UnLockByName` (por processo, como o AppServer;
  soltas no fim da execução), `MultLock`, `MSMM` (memo no `SYP`) e
  `GetSX8Num`.
- **DBAccess:** consultas com parâmetros (bind no servidor, ou literais
  escapados quando o driver não aceita bind) e o protocolo `webapp`
  (`advplc serve`), vindos da sessão do bridge `dbapi.so`.

### Leva 5 — Limitações conhecidas
- `MSMM`: a quebra de linha é gravada como `\13\10` no `YP_TEXTO`
  (convenção não medida); uma sequência de espaços maior que o pedaço perde
  os espaços do fim do pedaço.
- `MSCB*` grava o ZPL em arquivo; o envio direto à impressora (porta ou
  rede) não existe. `OLE_*` não aceita `.dot` binário (Word 97-2003) nem
  macros.
- `X3Uso` não considera o uso por módulo (`nModulo`).
- `GetUserInfo` devolve só a execução atual.
- Não medidos: posições 8, 10 a 16 do `AvSX3`, `FWFilialName` com tipo
  diferente de 2, `GetRemoteType` com interface (5), `GetVersao` completo.

### Leva 6 — Added
Comportamento medido no Protheus real (build 7.00.210324P, Docker) onde
indicado.
- **Nomes de função:** User Function (só com `U_`) e funções do programa
  valem pelos 10 primeiros caracteres, como no RPO do Protheus, sem capturar
  a chamada a uma função interna de nome exato; aceita as abreviações de
  funções internas que o Protheus aceita (`SPAC`, `STRZ`, `UPPE`, `RECN`,
  `TRAN`, `REPLI`, `SUBS`, `DBSELECTAR`...).
- **Erros:** função inexistente gera o erro capturável do Protheus
  (`InterFunctionCall: cannot find function X in AppMap`), também dentro de
  macro. `Recover Using` recebe o valor do `Break(x)`; `ErrorBlock` é por
  processo e é chamado antes do `Recover`/`Catch`.
- **Ponte com o Protheus:** função que o X-Polio não tem é executada no
  Protheus quando `ADVPP_PROTHEUS_REST` aponta o REST do AppServer
  (`ADVPP_PROTHEUS_USER`/`ADVPP_PROTHEUS_PASS` para Basic auth). O serviço do
  lado Protheus está em `tools/protheus-ponte/XPOLIOPONTE.tlpp` e só executa
  as funções listadas na chave `XPOLIOPONTE` da seção do ambiente no
  `appserver.ini` (sem a chave, recusa tudo). Texto,
  número, lógico, data e array vão e voltam; bloco de código e objeto não.
- **RPC entre servidores:** `RpcConnect(cServer, nPort, cEnv, cEmp, cFil)`
  devolve o objeto `TRPC` (`CallProc`, `CallProcEx`, `StartJob`,
  `SetTimeout`, `Disconnect`) e `RpcDisconnect` fecha a conexão, com o
  comportamento medido no AppServer 20.3.2.14: erro na função remota
  devolve Nil e derruba a conexão; servidor, porta ou ambiente inválidos
  fazem `RpcConnect` devolver Nil. Contra um Protheus a chamada vai pela
  ponte `XPOLIOPONTE`, com a empresa/filial da conexão
  (`ADVPP_RPC_MAP="host:porta=urlDoREST"`); contra outro X-Polio, pelo novo
  comando `advplc rpc <fonte|pasta> [--port 1234] [--addr 127.0.0.1]
  --allow F1,F2`, que exige a lista de funções permitidas e aceita
  `ADVPP_RPC_USER`/`ADVPP_RPC_PASS` e `--tls-cert`/`--tls-key`.
- **Convivência com o Protheus:** com `ADVPP_LICENSE_SERVER=host:porta` (e
  `PROTHEUS_ENVIRONMENT`), `LockByName`/`UnLockByName` e
  `GetSXENum`/`GetSX8Num`/`ConfirmSX8`/`RollBackSX8` usam o License Server,
  como o Protheus na configuração padrão: as travas se bloqueiam e os números
  não se repetem entre X-Polio e Protheus em paralelo.
- **Sintaxe:** `ALIAS->(campo) := v` e `ALIAS->(&cCampo) := v`, `PREPARE
  ENVIRONMENT ... USER ... PASSWORD`, abreviação de comando a 4 letras,
  `. And.` com espaço, `User Web Function`, `class X from Object`, nome que
  começa com dígito, função TLPP com nome qualificado, `TRY EXCEPTION`,
  `DEFAULT ::a[n]:b := x`, macro com texto colado (`&cVar.TEXTO`), item
  vazio em codeblock e cláusulas vazias de `@`.
- **Banco e áreas:** `FieldGet`/`FieldPut`/`FieldName`/`Used` (eram stubs),
  `GetArea`/`RestArea` com ordem e registro, `Select`/`Alias(n)` com número
  de área, `DbCloseArea` fecha de fato, `xFilial`/`FWxFilial` pelo modo de
  compartilhamento do SX2 e o leiaute do SM0, `FWModeAccess`,
  `SaveArea1`/`RestArea1`, `RetOrder`, `TCInternal`, `ChkVazio`,
  `FieldBlock`/`FieldWBlock`, `__DbZap`, `__DbPack`, `InTransaction`,
  classes `FWExecStatement` e `FWPreparedStatement` (SQL final igual ao do
  Protheus).
- **Dicionário:** `RetSX3Box`, `CalcFieldSize`, `FWTamSX3`, `TamSXG`,
  `X3Obrigat`, `X3Usado`, `ExisteSX6`, `ExistTrigger`, `GdMontaHeader`,
  `GdMontaCols`, `RunTrigger`, `FWSX1Util`, `FWSX2Util`, `FWSX6Util`,
  `FWGetSX5`, `FWX3Titulo`, `FWX2Unico` e outras.
- **Pilha e ambiente:** `ProcName`/`ProcLine`, `Set(n[,x])` com estado,
  `MakeDir`, `FreeObj`/`FWFreeObj`/`FWFreeArray`/`FWFreeVar`, `MemVarBlock`,
  `_SetNamedPrvt`/`_SetOwnerPrvt`.
- **Texto, usuário e sistema:** funções dos grupos texto e usuário,
  `GlbLock`/`GlbUnlock`/`ClearGlbValue`, `WaitRunSrv` (sem shell),
  perfil (`OpenProfile`, `RetProfDef`...), `Formula`, `WsClassNew`,
  `ExistIni`, `__TimeSub`, `TCConType`.
- **XML:** `XmlParser`/`XmlParserFile` como o Protheus (atributos como
  `_NOME`, nós repetidos em array, mensagens de erro por referência),
  `XmlNode2Arr`, `XmlSaveStr`, `XmlChildCount`/`XmlGetChild`/`XmlChildEx`,
  classe `TXMLManager`.
- **E-mail e workflow:** `MailSmtpOn`/`MailAuth`/`MailSend`/`MailGetErr`/
  `MailSmtpOff` com SMTP real (TLS e STARTTLS), comandos `CONNECT SMTP
  SERVER`, `SEND MAIL`, `GET MAIL ERROR`, `DISCONNECT SMTP SERVER`, classe
  `TMailManager` e `TMailMessage:Send`, `FTPConnect` e afins, `WFLoadFile`,
  `WFSaveFile`, `WFNotifyAdmin`, classes `TWFProcess`, `TWFHtml` e
  `TNewProcess`.
- **Telas:** `MsGetDados`, `MsGetDB`, `MsMGet`, `Enchoice` e `@ MSGET`
  gravam o digitado em `M->CAMPO`, no `aCols` e no campo da tabela, com
  validação de campo e de linha e gatilhos; `AxInclui`/`AxAltera`/
  `AxVisual`/`AxDeleta`, `Modelo2`/`Modelo3`, `MsBar` (CODE128 e CODE39),
  `ApMsgNoYes`/`FWAlertYesNo` e afins, e classes visuais (`TBtnBmp2`,
  `TMeter`, `FWLegend`, `DbTree`...).
- **Impressão:** `TRPosition` (posiciona a tabela a cada linha do
  `TReport`), `TRepInUse`, `SetPgEject`, `_PROW`/`_PCOL`/`_DEVPOS`,
  `PrintOut`, `IsPrinter`, `FWPrinterXlsx`.

- **Datas e SET:** estado de data por processo. `SET CENTURY`, `SET DATE`,
  `SET DATE FORMAT`, `SET EPOCH`, `SET DELETED/EXACT/SOFTSEEK/FIXED/DECIMALS`,
  `__SetCentury` e `Set(4)`/`Set(5)` mudam `DToC`, `CToD`, `Transform`,
  `cValToChar` e `AllToChar`. Constantes `_SET_*` sem include (como no
  Protheus) e `#include "set.ch"` embutido. `SToD` inválido dá data vazia.
- **FreeObj sem `@`:** `FreeObj(x)` deixa a variável Nil; `FWFreeArray` e
  `FWFreeVar` também, quando é array.
- **Blocos de código:** `ProcName` e `GetCBSource` dentro de bloco devolvem
  o texto do bloco como o Protheus remonta; `AEval` roda o bloco no mesmo
  processo (erro do bloco chega a quem chamou).
- **ap5mail.ch:** variante `IN SERVER oRpcSrv` e comandos POP (`CONNECT POP
  SERVER`, `POP MESSAGE COUNT`, `RECEIVE MAIL MESSAGE`).
- **POP3:** `MailPopOn`, `MailPopOff`, `PopMsgCount`, `MailReceive` e as
  variantes `_PopMsgCount`/`_MailReceive` com POP3 real (porta 995 com TLS),
  anexos gravados em `cPath` com nome saneado.
- **Convivência:** queda da sessão com o License Server invalida as travas
  do X-Polio e avisa quem as segurava (erro capturável uma vez);
  `GetSXENum` e `LockByName` não são repetidos depois de reconectar.
  `LockByName` local segue os padrões medidos (lEmpresa `.T.`, lFilial
  `.F.`, nome com a caixa preservada).

### Leva 6b — Added
- **Operadores aritméticos do Protheus** (medidos em 294 combinações de
  tipo de `+ - * / % ^` no AppServer 20.3.2.14). Valem depois do
  `RpcSetEnv(cEmp, cFil)` (ambiente Protheus) ou com `#pragma OPERADORES
  PROTHEUS`: data + data soma os números de dia, data vazia vale 0
  (vazia + 5 = 04/01/1900), texto − texto leva os espaços do fim do 1º para
  o fim do resultado, valor − Nil = Nil e tipo misturado é erro "type
  mismatch on <op>". `#pragma OPERADORES XPOLIO` fixa a aritmética antiga.
- **`CallProc` de função embutida do compilador** como no Protheus: `Len`,
  `SubStr`, `Subs`, `Upper`, `Lower`, `AllTrim`, `Trim`, `LTrim`, `RTrim`,
  `Round`, `StrZero` e `Val` devolvem Nil sem executar e a conexão segue;
  `PCount` derruba a conexão; sem `ErrorBlock` próprio o programa aborta
  com `RPCERROR ... Invalid function call : <nome>`. `#pragma CALLPROC
  EXECUTA` executa essas funções no resto do fonte.
- **Sistema:** `SPF_*` (em memória), `SysErrorBlock`, `__Quit` (encerra o
  programa com código de saída 0), `JobInfo`, `__DbApp`.
- **Dicionário e segurança:** `PswEncript` (byte a byte como o Protheus),
  `PswAdmin`, `FWFilName`, `SIXDescricao`, `X1Pergunt`, `AConfig`,
  `ThisMark`, `ThisInv`, `__Ap5NoMV`, `EasyEntryPoint`, `FWLoadBrw`,
  `FWHasMVC`, `Zero`, `ValidAll`, `MsgDbg`, `SetAPilha`, `GetMarkBrow`,
  `MakeAdvplExpr`, `Ap5GetHelp`.
- **Impressão e portas:** `CRWNewFile`/`CRWNewFileE`/`CRWPreview`/
  `CRWCloseFile`, `MSCBWrite`, `MSCBGrafic`, `MSCBLoadGrf`, `MSCBInfoEti`,
  `CBOpenPort`/`CBWritePort`/`CBClosePort`, `MSOpenPort`/`MSRead`/
  `MSClosePort`, `FReadLn`, `MsDocPath`, `ImpTerm`, `OLE_OpenFile`,
  `RDListBox`.
- **Texto e datas:** `Str2Array` e `Array2Str` no formato binário do
  Protheus, `FmtLin`, `Last_Day`, `Ano`, `Hrs2Min`, `Min2Hrs`, `DecTime`,
  `DifPeriodo`, `DiaExtenso`, `GravaData`, `Tira1`, `PicPes`, `RetPessoa`,
  `SepExt`, `FWTimeUF`, `DateWorkDay` e `DateNoWorkDay` (feriados da tabela
  63 do SX5).
- **Workflow e portal:** `TWFProcess` com o número de processo e o ID de
  `Start` no formato do Protheus, `WFSendMail`, `WFPrepEnv`, `WFSalvaID`,
  `WFForceDir`, `WFTokenChar`, `WFReturn`, `WFMessenger`, `WFKillProcess`,
  `FWWFFluig`, `HTMLDefault`, `RedirPage`, `HTMLProcID`, `TCFRetDirImg`,
  `RetLogoEmp`, `WSAutoOpc`, `WSProcH`, `WSQueryAdd`, `WSCTimeOut`,
  `WSChangeModule`, `WSChgURL`, `UserFields`, `PutUserFields`,
  `ExecInPage`, `PWSHTMLAlert`, `W_PWSF130Cpy`, `GridHeader`,
  `GridLinesEx`, a classe `FwMarkTimer`, `EventInsert`, `GPProcRegua` e
  `GPIncProc`.

### Leva 6b — Fixed
- Métodos de `PoStepper`, `PoAccordion`, `PoCarousel` e dos componentes de
  ações, navegação, páginas, exibição e moldura do PoUI deixavam um valor a
  mais na pilha a cada chamada: `"G=" + cValToChar(o:GetStep())` somava
  número com texto.
- `TWebEngine():New()` sem URL deixava `cUrl`/`cLang` Nil em vez de `""`.
- `advplc run` com `__Quit()` saía com erro; agora sai com código 0.

### Leva 6 — Mudanças de comportamento
- **`Array2Str`** passa a gerar o formato binário do Protheus (cabeçalho e
  tamanhos de 4 bytes) e, para argumento que não é array, a string `"U"`.
- **`TWFProcess:Start`** devolve o ID de 20 posições do Protheus; antes
  devolvia `000001`, reiniciando a cada processo.
- **Datas com ambiente:** depois de `RpcSetEnv(cEmp, cFil)` ou `PREPARE
  ENVIRONMENT`, `DToC` sai com ano de 2 dígitos (`dd/mm/yy`), como no job
  do Protheus. Sem ambiente (e com `RpcSetEnv(cFilial)` de um argumento)
  continua `dd/mm/yyyy`.
- **`RpcSetEnv(cEmp, cFil)`** (forma do Protheus) devolve `.T.` e preenche
  `cEmpAnt`, `cFilAnt` e `cNumEmp`; antes devolvia `.F.` (só a forma
  `RpcSetEnv(cFilial)` de 6 posições era aceita, e continua igual).
  `FWCodFil` devolve `cFilAnt` quando o ambiente foi aberto assim.
- **`xFilial`/`FWxFilial`** devolvem a filial pelo tamanho do SM0 (2
  posições no padrão) e pelo modo do SX2; antes `xFilial` devolvia `""` e
  `FWxFilial` 6 espaços. Em base SQLite gravada com a versão anterior,
  comparações com `= xFilial(...)` podem deixar de achar linhas: regrave o
  campo de filial (`UPDATE <tabela> SET <X>_FILIAL = <novo valor>`).
- **Erro dentro de macro** passa a interromper o programa (antes virava Nil
  em silêncio), como no Protheus.
- **Comandos de e-mail** (`SEND MAIL` etc.) passam a enviar de verdade; antes
  eram ignorados. Ambiente de teste com fonte de produção manda e-mail real.
- **`__DbZap`/`__DbPack`** exigem a área aberta com `DbUseArea(..., .F.)`
  (exclusiva); com área compartilhada dão erro e não apagam nada.
- **`#xcommand`/`#xtranslate`** não aceitam mais abreviação de 4 letras.
- **E-mail e FTP** recusam CR/LF em endereços, assunto, nome de anexo e
  argumentos de comando.

### Leva 6 — Limitações conhecidas
- A ponte chama a função no Protheus sem o contexto de quem chama:
  variáveis `Private`, `aCols` e a área corrente do X-Polio não vão junto.
- Convivência pelo DBAccess (Protheus com `LEGACYLOCKBYNAME=0` e
  `LEGACYAUTONUM=0`) não é usada; o bridge tem os comandos, mas neste build
  do Protheus o `RpcSetEnv` em job falha nesse modo.
- `XmlSaveStr` escreve os atributos na ordem do documento; o Protheus usa a
  ordem de hash do nome.
- Não medidos no Protheus (seguem a documentação ou o uso): retornos das
  telas `Ax*`, medidas do `MsBar`, erro em job das classes visuais, o
  formato do ID de `TWFProcess:Start`, `FInfo` posições 12 e 15 a 29.
- POP3 (`MailPopOn`, `PopMsgCount`, `MailReceive`, `MailPopOff`): medido no
  Protheus só sem servidor (retornos e mensagens de `MailGetErr`); formato
  de remetente, corpo e `aFiles` (`{caminho, tamanho}`) com servidor não foi
  medido. O X-Polio aceita `host:porta`, que o Protheus recusa.
- Macro não enxerga variáveis `Local`: `&("FreeObj(oLocal)")` não zera a
  variável.
- `l6cache` do `xFilial`: gravação no SX2/SM0 por caminho que não seja
  `TCSqlExec`/`MsUnlock` só é percebida na troca de empresa/filial.
- Escape de texto em `FWPreparedStatement`/`%Exp%` dobra só as aspas
  simples, como o Protheus: no MySQL sem `NO_BACKSLASH_ESCAPES`, `\` no
  valor abre brecha de injeção.
- RPC: `CreateRPCConn` e os comandos `CREATE RPCCONN`/`CALLPROC IN` não
  existem no RPO medido; `TRPC():New()` exige argumentos que não foram
  medidos; `CallProc("TYPE")` derruba o processo no Protheus e não foi
  reproduzido. O protocolo binário do AppServer não é falado: um Protheus
  só é alcançado pela ponte.
- Fora do ambiente Protheus (sem `RpcSetEnv(cEmp, cFil)`), `1 + "a"`
  continua concatenando e `"1000" - "1000"` continua dando 0, como sempre
  no X-Polio; `#pragma OPERADORES PROTHEUS` aplica a regra do Protheus.
- Não implementadas: `ApOleClient` real, `MPUserAccount`, `FWTableAtt`,
  `SQLToTrb`, `NxtSX5Nota`, `GetFilRecnos`, `X31UpdTable`, `ConPad1`,
  `FWI18NLang`, `GetUsrCode`, `GetUserFor`, `FWCalcStruct`, `FWAuthAdmin`,
  `FWExecModalView`, `WriteNewProf`, `Condicao`, `FWCutOff`, `IsMoney`,
  `FWPrintSetup` e `TAvPrinter` (as duas últimas não existem no RPO
  medido).
- `#pragma OPERADORES` vale para o arquivo inteiro e só no nível do
  arquivo (fora das funções); macro `&` compilada em execução não herda o
  modo do fonte que a chama (segue o ambiente: Protheus depois do
  `RpcSetEnv(cEmp, cFil)`). `#pragma CALLPROC EXECUTA` reescreve o texto
  `:CallProc(` também dentro de strings, comentários e `::CallProc(` de
  classe própria, e um `#pragma CALLPROC PROTHEUS` posterior não o desfaz.
- `TRPC:StartJob(..., .F.)` não espera o envio: se o programa termina logo
  depois, o job pode não chegar ao servidor.
- Leva 6b, não medidos no Protheus: `MSOpenPort`/`MSClosePort`/`MSRead`
  (seguem o uso); `Array2Str` com encriptação (2º argumento `.T.` é
  ignorado); `GridHeader`/`GridLinesEx` e `EventInsert` dentro de requisição
  (só erros e saída vazia); prefixo de data do ID de `TWFProcess:Start`
  (o X-Polio usa ano, mês e dia em hexadecimal; o Protheus mediu outro
  valor no último campo); `Last_Day` de data em branco usa o mês corrente;
  `WFPrepEnv` não valida a empresa; os `#define FW_EV_*` exigem o
  `FWEVENTVIEWCONSTS.CH` no caminho de includes.

## [6.2.0] - 2026-12-21

Compatibilidade Protheus, pela ordem de uso nos fontes dos projetos.

### Added
- **Leva 1 — funções de framework mais usadas:** `RetSqlTab`, `RetSqlDel`,
  `RetSqlFil`, `MPSysOpenQuery` (alias automático, `aSetField`,
  `aBindParam`), `MPSysExecScalar`, `FWIsInCallStack`/`IsInCallStack`,
  `Lj7GetArea`/`Lj7RestArea`, `AllToChar`, `AvKey`, `FWAlertError`/
  `Warning`/`Info`/`Success`, `MsgBox`, `MsgRun`, `MsAguarde`, `ProcRegua`,
  `SetKey` e as abreviações `Subs`/`Subst`/`Repl`/`Trans`.
- **Leva 2 — motor MVC completo:**
  - Modelo: `MPFormModel`/`FWFormModel` com submodelos de campos e grid
    (`AddFields`, `AddGrid`, `SetRelation`, navegação e edição de linhas),
    validações (`bPre`/`bPos`/`bLinePre`/`bLinePost`, `VldData`),
    `CommitData`/`FWFormCommit` numa transação (insert, update só do que
    mudou, exclusão lógica com `R_E_C_D_E_L_`), `AddCalc` (totalizadores),
    `FWLoadModel`, `FWModelActive`, `FWFldGet`/`FWFldPut`,
    `FWSaveRows`/`FWRestRows`.
  - Estrutura e dicionário: `FWFormStruct` pelo SX3 (ou pelas colunas
    físicas), gatilhos do SX7, `X3_VALID`/`X3_VLDUSER`/`X3_WHEN`/
    `X3_RELACAO`/`X3_INIT`, `FWBuildFeature`, e as funções de validação
    `Vazio`, `NaoVazio`, `Positivo`, `Negativo`, `Pertence`, `Entre`,
    `ExistCpo`, `ExistChav`, `Posicione`, `ReadVar`.
  - Eventos e ponto de entrada: `FWModelEvent`/`InstallEvent` e o ponto de
    entrada MVC (`User Function <ID do modelo>`, com `PARAMIXB`),
    `ExistBlock`/`ExecBlock`.
  - `FWMVCMenu` e `FWMVCRotAuto` (rotina automática, com `LINPOS` e
    `AUTDELETA` no grid).
  - View: `FWFormView`, `FWLoadView`, `FWViewActive`, boxes, pastas,
    botões de usuário e ações; `FWExecView` interativo no `advplc serve`
    (web) e na janela (Fyne). Sem tela, `FWExecView` dá erro explícito.
  - `FWMVCDEF.CH` embutido, com as 210 constantes, quando o projeto não tem
    o arquivo.
  - Funciona em SQLite, Postgres, MSSQL, Oracle e via DBAccess: colunas
    lidas por `PRAGMA`, `information_schema` ou `ALL_TAB_COLUMNS`, e campo
    caractere gravado completado até o tamanho (no Oracle `''` é NULL).

- **Leva 3 — transação, rotina automática, perguntas e parâmetros:**
  - `Begin Transaction`/`End Transaction` abre e confirma a transação no
    banco (aninhada conta como uma só) e desfaz se um erro abandona o
    bloco; `DisarmTransaction`, `InTransact`.
  - `MsExecAuto` com `lMsErroAuto`, `AutoGrLog`, `GetAutoGrLog` e
    `MostraErro`; `GetSXENum`/`ConfirmSX8`/`RollbackSX8`; `Soma1` numérico
    (sequência com letra ou estouro dá erro explícito).
  - `ParamBox` (tipos 1, 2, 3, 4, 5, 6, 9 e 11), `Pergunte` (SX1) e `Aviso`
    na web, no Fyne e no terminal, com validação, obrigatório e respostas
    salvas no perfil do usuário; sem interface, perguntar é erro explícito.
    O diálogo genérico ganha combo, radio, check e memo, e o terminal passa
    a atender `MSDIALOG`.
  - `GetMV`/`SuperGetMV`/`GetNewPar` lendo o SX6 (filial da sessão antes da
    compartilhada, convertido pelo `X6_TIPO`) e `PutMV`.
  - `Processa`, `RptStatus` e `MsNewProcess` executando o bloco;
    `IncProc`/`IncRegua`/`SetRegua`.
  - `MsSeek`, `FunName`/`SetFunName`, `IsBlind`, `RetCodUsr`, `FWIsAdmin`,
    `RetTitle`, `GetSx3Cache`, `PesqPict`, `X3Picture`, `CriaVar`,
    `SetPrvt`, `FormatIn`, `Separa`, `__CopyFile`, `GdFieldPos`/`Get`/`Put`,
    `MsAdvSize`, `RpcSetType`, `RpcClearEnv`, `FWCodFil`, `UsrFullName`,
    `ThreadID`, `RGB`, `Capital`, `FWNoAccent`, `MemoLine`, `LastDay`,
    `FirstDate`, `DataValida`, `SplitPath`, `FT_FReadLn`/`FSkip`/`FGoTop`/
    `FLastRec` e `VarInfo`.
  - Tabela temporária e filtro: `FWTemporaryTable` (`SetFields`, `AddIndex`,
    `Create`, `Delete`, `Zap`, `GetRealName`), `CriaTrab`, `IndRegua`,
    `RetIndex`, `DbSetFilter`/`DbClearFilter` (vale em `DbSkip`, `DbGoTop`,
    `DbGoBottom` e `DbEval`); DDL portável entre SQLite, Postgres, MSSQL e
    Oracle, tabelas apagadas no fim da execução.
  - `FWRest` (`Get`/`Post`/`Put`/`Delete`, `GetResult`, `GetLastError`,
    `GetHTTPCode`, timeout padrão de 120 s).
  - Excel: `DlgToExcel`, `FWMsExcel`/`FWMsExcelEx`/`FWMsExcelXlsx` (XML
    Spreadsheet 2003, com linha de total), `ApOleClient`, `MsExcel`.
  - Objetos de tela: `TButton`, `TBrush`, `EnchoiceBar`, `MsObjSize`,
    `FormBatch`/`FechaBatch`, `LoadBitmap`, `GetResources`, `SrvDisplay`.
  - Relatórios: `TReport`, `TRSection`, `TRCell`, `TRFunction` (`SUM`,
    `COUNT`, `MAX`, `MIN`, `AVERAGE`, `ONPRINT`), `TRBreak`, `BEGIN REPORT
    QUERY`, saída em PDF, planilha, HTML ou texto; impressão antiga
    (`SetPrint`, `SetDefault`, `@ ... PSAY`, `Cabec`, `Roda`, `OurSpool`,
    `MS_FLUSH`, `PRow`/`PCol`/`SetPrc`); `TMSPrinter`, `FWMsPrinter` e
    `TFont` gerando PDF. Coordenadas das impressoras tratadas como 300 dpi
    (medido nos fontes dos projetos; não confirmado no TDN).
  - Arquivos gerados vão para `ADVPP_SPOOL_DIR` (ou o temporário do SO) e
    são entregues ao usuário: download no navegador (`advplc serve`),
    caminho no terminal, programa padrão do SO no desktop.
  - **SQL embutido executa:** `BeginSql ... EndSql` abre a consulta no
    alias (literal ou variável), com `%table%`, `%xFilial%`, `%notDel%`,
    `%Exp%` (texto entre aspas, data `AAAAMMDD`, `"%...%"` como trecho SQL),
    `%nolock%` (só MSSQL), `%Order%` (chave do SIX), `%noparser%` e
    `COLUMN x AS DATE/NUMERIC/LOGICAL`.
  - `TCSqlExec` pelo uso no fonte: devolve número (0 ok, negativo erro)
    quando o resultado é comparado com número ou guardado em variável `n*`,
    e lógico nos demais casos; `#pragma TCSQLEXEC NUMERIC|LOGICAL` força um
    modo no resto do fonte.

### Fixed
- **Erro dentro de `Begin Transaction` ou `Begin WSMethod` era engolido**
  em silêncio: o bloco compilava como `Begin Sequence` sem `Recover`.
- **`GetMV`/`SuperGetMV`/`GetNewPar` nunca liam o SX6:** `SuperGetMV`
  devolvia `""` ignorando o padrão, e `GetMV` devolvia o `lConsulta`.
- **`Processa` não executava o bloco de ação.**
- **`CToD("")` devolvia Nil** em vez da data vazia; `DToS` da data vazia
  devolve 8 espaços e `DToC` `"  /  /    "`; `CToD` aceita ano com 2
  dígitos.
- **`FWMsgRun` não executava o bloco** — só mostrava a mensagem, e o
  trabalho da rotina se perdia sem aviso.
- **`Public` criada numa função sumia no `Return`** e não nascia `.F.`.
- **`Private`/`Public` diferenciavam maiúsculas**; `M->` e `MEMVAR->` agora
  são a variável de memória.
- **Macro (`&`) não enxergava as funções do programa** e não devolvia
  codeblock chamável.
- **Áreas de trabalho:** posição guardada por alias, `DbSeek` pela chave do
  SIX, `ALIAS->CAMPO` e `ALIAS->(expr)` avaliados na área do alias.
- **Buffer por área de trabalho:** ler `OUTRA->CAMPO` entre o `RecLock` e o
  `MsUnlock` apagava a gravação pendente; agora cada área guarda o próprio
  buffer, e a troca implícita de área não relê a tabela.
- **`RecLock(cAlias, lInclui)`** ignorava os argumentos: travava a área
  corrente, não incluía com `.T.`, e `ALIAS->(MsUnlock())` derrubava o
  processo (`unlock of unlocked mutex`). Agora trava e inclui no alias
  informado, sem trocar a área corrente.
- **Try/Catch dentro de ponto de entrada, evento ou bloco** chamado pelo
  modelo não capturava o erro.
- **R_E_C_N_O_ repetido** entre duas gravações MVC paralelas no mesmo
  processo.
- **Postgres:** leitura que falhava dentro da transação a invalidava.
- **`ChangeQuery` devolvia Nil:** `cQuery := ChangeQuery(cQuery)` apagava a
  consulta. Agora traduz as funções T-SQL para o banco conectado (`ISNULL`,
  `SUBSTRING`, `LEN`, `GETDATE()` e `WITH (NOLOCK)`), fora dos literais.
- **Filtro de navegação travava:** `DbSkip(-1)` no primeiro registro, ou
  `DbGoBottom` sem registro visível, entrava em loop infinito.
- **`Loop`/`Exit` dentro de `Begin Transaction`** deixavam a transação
  aberta até o fim da função; agora confirmam como o fim do bloco.
- **`COMMIT` que falha no `Return` de dentro da transação** era descartado;
  agora vira erro capturável. Erro de rollback entra na descrição do erro.
- **Macro (`&`) dentro de `Begin Transaction`:** o `Return` da macro fechava
  a transação de fora.
- **`DisarmTransaction` e `InTransact` no commit MVC:** o commit não usava a
  pilha de transação; `DisarmTransaction` num ponto de entrada não desfazia
  a gravação.
- **`TCSetField`/`COLUMN`:** aceita data `AAAA-MM-DD`; valor que não converte
  é erro (antes virava data vazia, 0 ou `.F.`). Os tipos ficam por sessão,
  não mais globais ao processo (`advplc serve`).
- **Aspas duplas no `BeginSql`** viravam aspas simples (identificador entre
  aspas virava texto). Consulta inválida no `BeginSql` dá erro capturável
  com a causa do banco.
- **`PutMV` no Oracle** não gravava parâmetro compartilhado (`RTRIM(' ')` é
  NULL) e devolvia `.T.`.
- **Relatórios e planilhas no spool** usavam nome fixo; agora cada arquivo
  fica num diretório privado novo (duas sessões não se misturam).
- **`GetXMLFile("x.xlsx")`** gravava XML 2003 com extensão `.xlsx`; agora
  grava xlsx (Office Open XML).
- **`GetSXENum` entre processos:** a reserva fica na tabela de controle
  `XPOLIO_SXE` (criada no primeiro uso), e dois processos no mesmo banco não
  recebem o mesmo número; reservas não confirmadas são liberadas no fim.
- **`BeginSql` não executava nada:** só montava a string da consulta, e o
  alias nunca era aberto.
- **`TCSetField` era ignorado na leitura:** o tipo ficava registrado, mas
  `ALIAS->CAMPO` devolvia o texto cru; agora data, lógico e número com casas
  decimais são convertidos.
- **`DbEval` processava só o primeiro registro** em algumas áreas e engolia
  erro do bloco; agora respeita `bFor`/`bWhile`/`nNext`/`nRec`/`lRest` e o
  filtro.
- **Blocos de `MSDIALOG` (`ON INIT`, `ACTION`) rodavam numa VM filha**: não
  gravavam as variáveis locais e perdiam o erro.

### Limitações conhecidas
- `QRCode` e `FWMsBar` nas impressoras não desenham nada (`SayBitmap`, `Code128*` e `Int25` desenham).
- `TestMVCIntegracao` não rodou contra Postgres, MSSQL e Oracle reais.
- `%Exp:x%` com `x` entre `%...%` entra como trecho SQL, como no Protheus:
  valor digitado pelo usuário não deve chegar assim.

## [6.1.3] - 2026-12-13

### Security
- **`__REMOTE_ADDR` nas rotas anotadas (`@Get`/`@Post`...)** — o handler
  passa a receber em `oParam["__REMOTE_ADDR"]` o endereço da conexão
  (`IP:porta`), como o `WSRestServer` clássico já fazia. A chave entra por
  último no merge de parâmetros: antes, um corpo JSON com `"__REMOTE_ADDR"`
  aparecia ao handler como se fosse o endereço do cliente. Permite a um
  serviço exposto direto (sem proxy que injete header de IP) decidir pela
  origem real da requisição. Teste `TestORestRemoteAddrNaoForjavel`.

## [6.1.2] - 2026-12-13

### Fixed
- **Página do `advplc serve` sem nome de autor** — a 6.1.1 passou a servir,
  no HTML de toda página, o comentário de licença do `web/src/index.html`
  (com o nome do autor), que o `dist` da 6.1.0 não tinha. O `make web` agora
  remove esse comentário do `index.html` gerado; a fonte continua com o
  aviso. Teste `TestDistIndexSemCabecalhoDeLicenca` impede a volta.

## [6.1.1] - 2026-12-13

Correções de segurança do `advplc serve` (UI web), achadas na auditoria dos
serviços públicos.

### Security
- **`/poui-asset` lia qualquer arquivo do diretório do serviço sem login** —
  a rota só exigia uma sessão existente, e todo visitante ganha sessão (a
  tela de login já é o programa). Com isso dava para baixar banco SQLite,
  fontes e `.git` do diretório de trabalho. Agora só serve imagens (`.png`,
  `.jpg`, `.jpeg`, `.gif`, `.webp`, `.svg`, `.ico`, `.bmp`), que é o uso do
  `PoAvatar`/`PoImage`; o resto recebe 403.
- **Limite de sessões por visitante** — um único cliente abria as 64 vagas
  de sessão e o site respondia 503 para todos. Agora são 8 sessões novas por
  visitante (`ADVPP_WEBUI_MAX_SESSIONS_PER_CLIENT`), 429 acima disso. Atrás
  do túnel Cloudflare o visitante é o `CF-Connecting-IP`, aceito só de
  conexão loopback; loopback sem o header (dev local) fica sem limite.
- **ID de sessão da UI web com gerador criptográfico** — era
  `Math.random()`; agora 128 bits de `crypto.getRandomValues`.
- **Build com Go 1.27.5** (`toolchain` no `go.mod` e CI) — correções de
  segurança da biblioteca padrão em `net/http`, HTTP/2, `crypto/tls`,
  `mime/multipart` e `encoding/json` desde o Go 1.27.1.

## [6.1.0] - 2026-12-06

Correções e recursos vindos do primeiro projeto grande escrito em X-Polio
(XOTVS, blockchain de estudo: nó REST + job minerador + SQLite).

### Fixed
- **Erro na função principal não fica mais preso esperando jobs** — `Run`
  só aguarda os jobs do `StartJob(..., .F.)` quando a main termina bem. Antes,
  um `WSRestServer:Serve` com a porta ocupada deixava o processo vivo, calado
  e sem servir, enquanto o job seguia rodando.
- **`Local` sem inicializador nem tipo não vaza mais para a função chamada** —
  o compilador não reservava slot local e o nome caía no escopo dinâmico,
  visível e gravável pelas funções chamadas com `Local` homônimo. Agora é
  local de verdade e começa `Nil`. Código que dependia do vazamento (macro
  `&("x")` lendo um `Local`) deixa de ver a variável.
- **`AClone` copia em profundidade** — subarrays são copiados; objetos
  continuam compartilhados.
- **`JsonObject:ToJson()` reescrito** — arrays e objetos aninhados de verdade
  (antes `"{a, b}"` e `"Object:JsonObject"`), ordem de inserção das chaves
  (antes aleatória), texto escapado, inteiros grandes sem notação científica
  (antes `5e+09`), sem escapar `<`, `>` e `&`.
- **`TCSqlQuery` devolve coluna `REAL` em notação decimal** (`1048576`, não
  `1.048576e+06`, que o `Val()` lia como 1,048576); coluna `BLOB` vira texto.
- **Variáveis globais compartilhadas entre processo, jobs e requisições
  REST** — `PutGlbValue`/`GetGlbValue`, `PutGlbVars`/`GetGlbVars` e
  `VarSetUID` e família; antes cada VM filha nascia com as suas vazias.
- **`DbUseArea` de tabela inexistente é erro de execução** — antes seguia
  calado e `While !Eof()` não terminava.

### Added
- **Área de trabalho sobre query no banco local** — sem `DbConnection`,
  `DbUseArea(.T., "TOPCONN", TCGenQry(,, cQuery), cAlias, ...)` abre a área
  sobre o resultado (tabela de trabalho `XPQ_<pid>_<n>`, apagada no
  `DbCloseArea`). `TCGenQry`/`TCGenQry2` no banco local também devolvem as
  linhas como array (antes `{}` sem `DbConnection`).
- **`GetNextAlias()`** — alias único no processo (`XPA00001`, ...).
- **`advplc run arq.prw [opções] -- a b`** — o que vem depois de `--` vira
  parâmetro (texto) da `User Function` de entrada.

## [6.0.0] - 2026-12-05

### Removed
- **Toolchain de inspeção/manipulação de repositório Aquele-Que-Não-Deve-Ser-Nomeado removida por
  completo** — `advplc rpo *` (info, identify, decompose, build, extract,
  auth, token, apo, pull, regions, decrypt, analyze) e `advplc inject`
  deixam de existir, junto com `pkg/rpo` (parser, decriptação, injetor,
  codec wire, sessão DAP), `tools/rpo-live-inspect/`, `rpo-live-inspect/`,
  `tools/build-integration/`, `tools/deploy-rpo.sh` e os scripts
  `scripts/{extract_rpo_sources,rpo-extract,capture_on_patch}.sh`.
  Diretórios `rpo-live-inspect/` passam a ser ocultos via `.gitignore`.
- **Documentação interna da toolchain removida** — `docs/_archive/*RPO*`,
  `*PROTHEUS*`, `*811R4*`, `rpo-deployment/`, `rpo-seeds/`, `rpo-evidence/`,
  `rpo-keys/`, `rpo-engineering/`, `docs/chave-compilacao.md` e `CONTEXT.md`.

### Changed
- **Nomenclatura "RPO" → "repositório"** em todo texto visível (help do
  `advplc serve`, MANUAL_X-POLIO, README, docs) e em comentários de
  código/testes; `pkg/vm/rpo_native.go` renomeado para
  `repositorio_native.go` (natives AdvPL de compatibilidade preservadas).
- **"Protheus 12" → "X-Polio"** nos comentários de corpus/testes.

## [5.1.2] - 2026-12-05

### Changed
- **Rebranding completo das strings de UI** — todas as mensagens visíveis
  ao usuário (help de comandos, títulos de janela, diálogos, manifesto
  da extensão VS Code, categorias de comandos) passam a usar a marca
  X-Polio; identificadores técnicos e nomes de protocolo/formato
  preservados.

## [5.1.1] - 2026-12-05

### Added
- **Metadados de requisição no `WSRestServer`** — `Route.Handler` agora
  recebe, sob chaves reservadas `__` (mesma convenção de sentinela de
  `__RAW_HTTP__`): `__METHOD`, `__PATH`, `__REMOTE_ADDR` e `__HEADERS`
  (objeto `nome→valor`, nomes em maiúsculas, primeiro valor por header)
  e `__BODY_SHA256` (hex do sha256 do corpo cru — handlers não recebem o
  body original, só os campos JSON mesclados).
  Viabiliza autenticação por assinatura de requisição (`X-PQ-Sig`),
  correlação e auditoria direto no handler `.prw` — params de usuário
  não podem sobrescrevê-los.

## [5.1.0] - 2026-12-06

### Added
- **Natives X-Polio `PQC*`** — o runtime expõe as primitivas pós-quânticas
  diretamente ao código `.prw`, sem spawn de processo no hot path:
  `PQCKeyGen` (gera par em `~/.advpp/keys/<nome>.{private,public}.json`,
  privada sempre v2 cifrada — passphrase via `<NOME>_PQ_PASS` ou
  `ADVPP_PQ_PASS`), `PQCSign`, `PQCVerify` (aceita nome de chave,
  `file:` ou certificado v2 inline), `PQCSeal`/`PQCOpen` (envelope
  KEM+AES-256-GCM com chaves domain-separated e AAD) e `PQCPubFpr`
  (fingerprint `sha3-256:`). Falhas retornam `""`/`.F.` sem erro de
  runtime. Ver `docs/pqcrypto.md`.
- **`advplc serve --tls-cert`/`--tls-key`** — HTTPS com TLS 1.3 e
  handshake híbrido `X25519MLKEM768` (KEM PQ nativo do Go 1.24+,
  fallback `X25519`/`P256`) para `serve <arquivo|dir>` e `serve --apps`.
  Certificado continua X.509 clássico; a resistência quântica está no
  acordo de chaves (perfil CNSA-2). Flags obrigatórias juntas.
- **`keystore.ReadKeyPair`** — destrava o key file v2 uma única vez
  (Argon2id) e retém o KeyPair em memória para reutilização, base do
  custo-zero-por-chamada dos natives `PQC*` em daemons.

### Security
- **`writeCryptoKey` atômico** — chaves agora são escritas via tmp em
  0600 + fsync + rename, fechando a janela TOCTOU em que material
  privado podia existir com 0644 entre `open` e `chmod`.
- `issueCertificate` canonicaliza `issuer.Algorithm()` antes de gravar
  `cert.Issuer` (fingerprint) e `SignatureAlgorithm` — trust stores e
  CRLs ficam consistentes com qualquer nome reportado pelo Signer.

## [5.0.0] - 2026-12-05

### Added
- **DESTAQUE — segurança pós-quântica end-to-end de artefatos**: pipeline
  completo keystore → trust → artifact sobre a camada `advplc crypto`.
  Chaves privadas passam a ser gravadas no **key file v2 cifrado**
  (Argon2id → XChaCha20-Poly1305 sob passphrase via `--pass-env`,
  `--pass-file` ou prompt TTY); `crypto key-migrate` converte v1→v2 e
  `--legacy-plaintext` preserva o formato antigo (inseguro). Novo
  **trust store** (`~/.config/xpolio/trust.json`) com raízes pinned por
  fingerprint `sha3-256:`, política `unsigned`/`revocation`/
  `min_signatures` e CRLs v1 assinadas em `crl.d/*.json`. Certificado v2
  (**identidade xplic**) com claims assinadas `app_id`/`capabilities`/
  `build` e cadeias folha→raiz de até 3 elos emitidas por
  `crypto cert issue`; revogação por `crypto crl issue`. Novos comandos
  **`advplc sign`**, **`verify`**, **`encrypt`** e
  **`release manifest|sign|verify`**, e flags
  `compile --sign/--key/--chain/--require-sig/--encrypt-for` e
  `exec --trust-store/--crl-dir/--allow-unsigned/--decrypt-key`.
  Artefato com trailer é fail-closed; artefato legado sem trailer segue a
  política `unsigned` (warn-allow por padrão); a composição de cifragem é
  encrypt-then-sign. `advplc verify` e `release verify` têm contrato de
  exit codes 0–9 para CI. Referência completa em `docs/pqcrypto.md`.
- **DESTAQUE — camada criptográfica PQ/T `advplc crypto`**: nova superfície
  criptográfica versionada do compilador para autenticação/assinatura,
  certificação operacional e cifragem de transações/artefatos. Inclui
  Ed25519/Ed448, ML-DSA (FIPS 204), SLH-DSA (FIPS 205), assinaturas composite
  `ML-DSA-65+Ed25519`/`ML-DSA-87+Ed448`, ML-KEM (FIPS 203), KEMs ECDH,
  X-Wing e composites `ML-KEM-768+X25519`/`ML-KEM-1024+X448`. Envelopes usam
  KEM + SHA3-256 + AES-256-GCM com AAD vinculado ao algoritmo e ao
  ciphertext KEM; chaves e artefatos carregam `version`/`algorithm` sem
  negociação implícita. A construção segue a terminologia PQ/T do RFC 9794,
  as recomendações de engenharia do RFC 9958 e os pares/combinadores do RFC
  9980, mas serializa em formato próprio do X-Polio — não é um formato
  externo de autorização de compilação, OpenPGP ou X.509. Documentação
  completa em `docs/pqcrypto.md`.
- **`advplc repositório auth <arquivo.aut>`**: lê e valida um arquivo de autorização
  `.aut` legado — confere campos, datas (`GENERATION`/`VALIDATION`,
  dd/mm/aaaa), expiração e `PERMISSION` (1 = pode sobrescrever fontes
  padrão). `--settings` emite o bloco `X-Polio.*` para o `settings.json` da
  extensão de referência. A `KEY` sai mascarada por padrão (é credencial).
  É informativo: o `advplc` compila bytecode próprio e **não** verifica
  criptograficamente a `KEY` nem a aplica — isso exigiria o algoritmo do
  servidor de aplicação. Contexto e opções (viáveis e inviáveis) em
  `docs/chave-compilacao.md`.
- **`advplc repositório token mint|verify`**: emite e verifica um JWT HS256 próprio
  do X-Polio a partir dos metadados do `.aut` (`iss`, `sub`, `aud`,
  `iat`, `nbf`, `exp`, `jti` + bloco `xpolio`). A `KEY` original nunca entra
  no payload — só o fingerprint SHA-256. `--out` grava com permissão `0600`;
  segredo via `ADVPP_TOKEN_SECRET` ou `--secret`. Limite explícito: é token
  de tooling interno, **não** é interoperável com formatos externos de
  autorização de compilação e nenhum servidor de aplicação o aceita. A
  investigação da extensão de referência confirmou que ela apenas transporta
  o token pronto ao bridge de depuração; a emissão real não está no código
  público.
- **`PoHtml`**: renderiza HTML cru dentro de uma página X-Polio — base para
  game boards e telas ricas sem componente dedicado.
- **`OnKeyDown`**: evento de teclado entregue ao X-Polio (teclas
  normalizadas, ignorando campos de formulário) — input em tempo real
  para jogos e telas de ação.
- **`ConKey`/`INKEY`**: leitura de tecla única no terminal (fallback
  não-UI para o mesmo caso de uso).

### Changed
- **Licença do projeto migrada para GNU AGPL-3.0** (*breaking* de
  licenciamento): `LICENSE` agora carrega o texto canônico da Affero
  General Public License v3.0 (antes Apache License 2.0) e todos os
  fontes trazem o boilerplate AGPL no topo. Uso, modificação e
  redistribuição continuam livres, mas versões modificadas distribuídas
  ou oferecidas como serviço de rede devem publicar o código-fonte
  completo sob a mesma licença (seção 13).
- **Nova nomenclatura de artefatos `x-polio-*`**: pacotes CLI viram
  `x-polio-cli-<versão>-<so>-<arch>.tar.gz/.zip`, o pacote nativo vira
  `x-polio-<versão>-<plataforma>`, o `.deb` passa a se chamar
  `x-polio_<versão>_amd64.deb` (pacote `x-polio`), o instalador Windows
  sai como `X-Polio-Setup-<versão>.exe` (AppName/DefaultDirName/Start
  Menu `X-Polio`) e a extensão VS Code passa a ser `x-polio-<versão>.vsix`
  (`name`=`"x-polio"` no `package.json`). Binários internos (`advplc`,
  `adveditor`, `advpp-ide`, `advpp-dbapi-bridge`) e caminhos de runtime
  (`~/.advpp/`) não mudam. `install.sh` acompanha os nomes novos.
- **`advplc crypto keygen` grava key file v2 cifrado por padrão**
  (*breaking*): a chave privada sai protegida por passphrase
  (Argon2id + XChaCha20-Poly1305) em vez do v1 em claro. Os subcomandos
  da camada crua (`crypto sign`, `verify`, `seal`, `open`, `certify`,
  `cert-verify`) continuam lendo apenas v1 — ao abrir um arquivo v2, a
  mensagem de erro aponta `crypto key-migrate` (ou regrave com
  `--legacy-plaintext`, inseguro). Os comandos novos (`advplc sign`,
  `crypto cert issue`, `crypto crl issue`, `exec --decrypt-key`,
  `compile --sign`) aceitam v1 e v2 via URI `file:`.
- **`advplc exec` verifica o artefato antes de carregar** (*breaking*):
  `.bytecode` com trailer inválido/adulterado/não-confiável é rejeitado
  (fail-closed) e artefato cifrado exige `--decrypt-key`. Artefatos
  legados sem trailer continuam carregando com aviso (política
  `unsigned=warn-allow` padrão; `--allow-unsigned` é o escape hatch sob
  `deny`).

### Fixed
- **Portabilidade Windows da suíte e do keystore**: `fileURIPath`
  não removia o `/` inicial de volume (`file:///C:/...`), e os testes
  pq-security normalizam paths com drive letter.
- **Parser rejeita terminador de loop cruzado**: `For...EndDo` e
  `While...Next` compilavam silenciosamente errado — o terminador
  estranho era engolido como statement e o loop capturava o resto do
  corpo da função (miscompile real observado: watchdog de jogo nunca
  alcançava o fim do lance). Agora é erro de sintaxe com posição:
  `EndDo`/`End While`/`End Do` dentro de `For` exigem `Next`;
  `Next`/`EndFor`/`End For` dentro de `While` exigem `EndDo`/`End`.
  Pares corretos e a tolerância Clipper (`End`/`EndFor`/`End For`
  fechando `For`; `End While`/`End Do` fechando `While`) preservados.

## [4.12.0] - 2026-11-28

### Added
- **Idioma do cliente chega ao X-Polio**: o evento `p-language-change`
  do `po-page-login` agora é despachado como `languagechange` — guarda
  a escolha em `PoApp:Language()` (novo getter) e dispara
  `OnLanguageChange(oLogin, jIdioma)` (novo método registrável).
  `PoApp:SetLanguage()` também atualiza o valor lido por `Language()`.
  O idioma escolhido no seletor viaja no payload do login (`lang`),
  então a sessão inteira já nasce no idioma certo.
- **`po-page-login`: props `environment` e `languages` expostas** na
  ponte — `Set("environment", cTxt)` mostra o selo ao lado do produto e
  `Set("languages", aLangs)` controla o seletor do rodapé (array de
  `{language, description}`; vazio esconde o seletor).

### Fixed
- **`poToJSON` serializava `ObjectValue` como `"Object:JsonObject"`**:
  JsonObjects dentro de arrays (ex.: a prop `languages`) chegavam ao
  Angular como string — o `<select>` de idiomas renderizava opções
  vazias. Novo `case *advplrt.ObjectValue` devolve `map[string]any`
  preservando a ordem das chaves.
- **Seletor de idioma não mudava o idioma efetivo**: `(p-language-change)`
  postava o evento sem aplicar `PoLanguageService.setLanguage()` — o
  `credSubmit` enviava o idioma do navegador, não o escolhido. Novo
  `langTrocou()` aplica o service antes de postar.
- **`poLoginHook` engolia erro do handler X-Polio**: qualquer exceção no
  `OnLogin` virava `ok:false` silencioso — impossível diagnosticar
  "Falha na autenticação". Erros agora vão para stderr.

## [4.11.1] - 2026-11-28

### Fixed
- **`po-page-login` nunca autenticava**: o frontend posta as credenciais
  como `{reqId, data:{user, pass}}` (payload genérico do `dynAntes`/
  `credSubmit`), mas `poLoginHook` lia `user`/`pass` no topo do objeto —
  chegavam vazios e o `OnLogin` X-Polio sempre recebia strings nulas,
  retornando `.F.` ("Falha na autenticação"). O hook agora faz fallback
  para o objeto `data` aninhado. Qualquer app que use `PoPageLogin`
  passa a autenticar de verdade.
- **`RemoteSQLEngine` enviava `?` literal ao banco remoto**: `QueryRows`/
  `Exec` repassavam placeholders estilo SQLite sem traduzir para o
  dialeto (`$N` Postgres, `:N` Oracle, `@pN` MSSQL). Postgres respondia
  `syntax error at end of input` — achado no GEBAN/LXC106, onde
  `resolveFilial` logava `SELECT NIVEL FROM X2_FILIAL_COMPART WHERE
  TABELA = ?` a cada abertura de área (~1/min de ruído no pg log). Novo
  `rebind()` traduz `?`→`dialect.Placeholder(pos)`, ignorando `?` dentro
  de literais de string e passando intacta query sem args (operador JSON
  `?` do Postgres não é afetado). Fecha a classe inteira do bug:
  `FWAdapterBaseV2` e `FwApiManager` (`LIMIT ? OFFSET ?`) tinham o mesmo
  padrão latente.
- `resolveFilial` (`pkg/vm/filial.go`): passa a interpolar literal
  escapado em vez de arg — funciona em todos os engines, inclusive o
  `DbapiSQLEngine`, que rejeita args por design.

### Added
- Ponte `pagelogin` expõe `environment` e `languages` (props `p-environment`
  e `p-languages` do `po-page-login`). `languages` vazio filtra a lista
  ao idioma atual e esconde o seletor de idioma do rodapé; `undefined`
  preserva o default para apps existentes.

## [4.11.0] - 2026-11-28

### Added
- **`FWOPENTAB(cUrl)`** (builtin novo): abre `cUrl` — caminho same-origin
  (`/...`, exceto `//...`) — numa aba nova do navegador e retorna na hora,
  sem canal X-Polio e sem prender a sessão no laço `PouiNext` como o
  `FwCallApp`. Pensado para abrir páginas da mesma origem (ex.: PDV,
  relatórios) sem congelar a página principal. Fora do modo web
  (`advplc serve`) é no-op.

### Fixed
- **Sessão SSE não vira mais zumbi**: `/events` emite
  `{"type":"session","resumed":bool}` como primeiro evento —
  `resumed=true` na reconexão com sessão viva (blip de rede), `false`
  quando o sid virou sessão nova (ex.: restart do servidor). O cliente
  recarrega para o login quando `resumed=false` após já ter visto uma
  sessão, em vez de ficar com a página renderizada porém permanentemente
  morta.
- `open-tab` no cliente aceita qualquer caminho same-origin (antes só
  `/X-Polio UI/`), permitindo ao `FWOPENTAB` abrir rotas fora do app X-Polio.

## [4.10.3] - 2026-11-27

### Changed
- A extensão VS Code passa a ser gerada pelo próprio workflow de release, no
  mesmo run e na mesma tag do compilador, e vira asset da release
  (`x-polio-X.Y.Z.vsix`). O workflow falha se a versão do
  `package.json` não for a da tag ou se o `advplc` embutido não for byte a
  byte o dos pacotes CLI. O Marketplace recebe exatamente esse arquivo: não
  existe mais release do compilador sem extensão correspondente.

### Added
- `PoMenu:ClearItems()`: esvazia itens e handlers do menu. Antes,
  `Set("items", {})` seguido de `AddItem` derrubava a VM (pânico de tipo).

### Fixed
- `Return` nu no fim de função seguido de `Static`/`Local` de arquivo:
  a declaração era lida como valor de retorno, a primeira User Function do
  fonte raiz nunca era chamada e o programa encerrava em silêncio.
- Teste `pkg/dap` com timeout de 5 s falhava sob carga (`go test ./...`
  completo); agora 30 s.

## [4.10.2] - 2026-11-26

### Added
- Driver `advpp-dbapi-bridge` no **Windows**: `advpp-dbapi-bridge.exe` carrega o
  `dbapi.dll` (proprietário, não distribuído) como o Linux carrega
  o `dbapi.so`. Os métodos `tTOPClient` são achados pelo nome C++
  desmanglado, casando os exports MSVC da DLL com as mesmas assinaturas do
  Linux. Vai no zip e no instalador Windows; o auto-spawn procura
  `advpp-dbapi-bridge.exe` e `dbapi.dll`. **Não testado contra um
  `dbapi.dll` real**: o CI valida contra uma DLL de teste compilada com MSVC.
- `advpp-dbapi-bridge --symbols <dbapi>`: lista a resolução de cada símbolo e
  sai com 0 só se todos forem encontrados.

### Changed
- Extensão VS Code volta a ter a mesma versão do compilador (4.10.2).

## [4.10.1] - 2026-11-25

### Fixed
- `advpp-dbapi-bridge` do release Linux (tar.gz/.deb) exigia GLIBC 2.38 e
  não rodava em Debian 12 (glibc 2.36). Agora é compilado em
  `debian:bookworm`, e o workflow falha se o binário exigir glibc > 2.36.

## [4.10.0] - 2026-11-25

### Added
- **Driver `advpp-dbapi-bridge`** para `DbConnection`: acesso real
  (`dbaccess64`) via `advpp-dbapi-bridge` (`tools/dbapi-bridge/bridge.cpp`,
  ponte C++ sobre o `dbapi.so` proprietário — não distribuído). Só Linux.
- Auto-spawn do bridge em `127.0.0.1:17890` (`ADVPP_DBAPI_BRIDGE`,
  `ADVPP_DBAPI_BRIDGE_BIN`, `ADVPP_DBAPI_SO`); mutex por conexão e
  liberação automática ao fechar o socket.
- Work-area remota: leitura com decode de tipos (incl. `D` YYYYMMDD),
  escrita, `DbSeek` indexado (`Seek2`+`SetKey`) pela ordem real do SIX
  (`DBSetOrder` aceita 1-9/A-Z), `RetSqlName` via `SX2.X2_ARQUIVO`.
- `FLock`/`FUnLock` reais, `DBDelete`/`DBRecall` via `DeleteR`/`RecallR`.
- `TCCommit` transacional (1=begin, 2=commit, 3=rollback, 4=end) em
  engines que suportam; SQLite/memória mantêm o no-op.
- Release Linux (tar.gz e .deb) inclui o binário `advpp-dbapi-bridge`;
  `make dbapi-bridge`; CI compila o `bridge.cpp` nos runners Linux.

## [4.9.1] - 2026-11-23

### Fixed
- Variável com nome de palavra-chave (`oF`, `In`, `On`, `Is`, `Size`,
  `Title`, `Menu`...) indexada com `[ ]`: o lexer lia o `[` como string
  literal `[texto]` do Clipper (erro de parser dentro de argumentos;
  "unsupported assignment target: StringLit" em atribuição). Palavra-chave
  colada no `[` agora é indexação; com espaço (`SAY [texto]`) continua
  string. Corpus 811R4: resultado idêntico ao da 4.9.0 nos 10.452 fontes.

### Changed
- `AdvCodeEditor` (CodeMirror) e `AdvTerminal` (xterm.js) carregam sob
  demanda: pacote inicial do frontend de 4,29 MB para 3,52 MB.
- Os 67 fontes de teste e exemplo restantes convertidos para CP-1252;
  `tests/encoding` barra fonte em UTF-8 no repositório.

## [4.9.0] - 2026-11-23

### Added
- **Templates reais do X-Polio**: as 8 classes de template (dinâmicos, login,
  troca de senha, usuário bloqueado, agendador) renderizam os componentes
  oficiais de `@po-ui/ng-templates` 21.23.0 (antes eram imitações).
  `PoPageDynamicDetail/Edit:SetId(cId)` define o registro.
- **`PoDynamicForm`, `PoLogin` e `PoModalPasswordRecovery`**: completam o
  catálogo do llms.txt.
- **`advplc serve <diretório> --main <Função>`**: tela e fontes REST em
  arquivos separados, como num repositório.
- **Teste ao vivo do catálogo completo** (`tests/X-Polio UI/ao-vivo.sh catalogo`):
  80 classes no Chromium, com eventos e dados REST.

### Fixed
- JSON literal do X-Polio gravava as chaves em MAIÚSCULAS: a resposta REST saía
  `ITEMS`/`HASNEXT`/`MESSAGE`. **Mudança de comportamento**: a chave agora
  sai como escrita; `o:chave` continua achando a chave sem diferenciar
  maiúsculas.
- `oRest:getPathParamsRequest/getQueryRequest/getHeaderRequest`: chaves
  originais (`oP["codigo"]`).
- `TamSx3` devolve o array `{nTamanho, nDecimais, cTipo}`.
- Laço infinito do `po-datepicker`/`po-datetimepicker` (CPU do navegador em
  100%): `Date` novo a cada ciclo.
- `NG0201` com `po-navbar`, `po-slide` e `po-link` interno: faltava o Router.
- URL de serviço com `/rest` ganhava o prefixo de novo (`/rest/rest/...`).
- `po-disclaimer-group` vazio, `po-accordion`/`po-stepper` sem itens,
  `PoStep:OnCanActivate` não ligado, `OnCustomAction` sem `cAcao`/`oLinha`,
  `OnAdvancedSearch` do `PoPageDynamicSearch` sem filtros.
- `PoPageDynamicEdit/Detail` guardavam o `NgForm` como valor (estrutura
  circular; Salvar/Excluir não enviavam o digitado).
- Upload X-Polio não segue link simbólico nem sobrescreve arquivo; MFA
  simulado removido; corrida no `StorageGet`; `-race` na CI.
- Nove fontes X-Polio de teste/exemplo convertidos para CP-1252.

### Added (ondas 1 a 3 do X-Polio)
- **Onda 3c do catálogo X-Polio — serviços e diretivas**: `PoApp:SetTheme`
  (`light`/`dark` ou tokens JSON via `PoThemeService`), `SetLanguage`
  (`pt`/`en`/`es`/`ru`), `OnMediaChange` (breakpoints sm/md/lg/xl do grid
  X-Polio), `OnNetworkChange` (online/offline), `StorageSet`/`StorageGet`/
  `StorageRemove` (localStorage por sessão; `StorageGet` síncrono com
  timeout de 5 s), `StartGuide`/`OnGuideEnd` (`PoUserGuideService`),
  `SetTooltip` em todo componente (`p-tooltip`) e `SetDraggable`/`OnDrop`
  com reordenação dos filhos do contêiner no servidor. Avaliação 3c.4
  decidida: PoSync e PoSearchAi fora de escopo, po-code-editor não
  substitui o `AdvCodeEditor` —
  `docs/superpowers/specs/2026-11-23-X-Polio UI-3c-avaliacao.md`.
- **Onda 1 da compatibilidade X-Polio (REST)**: `advplc serve` agora
  monta as rotas REST do projeto na mesma origem do modo web, sob `/rest`
  (configurável via `rest_prefix`/`ADVPL_REST_PREFIX`), com a mesma
  checagem de host/origem — `webui.Server.MountREST`.
- DSL clássico `WSRESTFUL`/`WSMETHOD ... ENDWSRESTFUL` executa de verdade:
  verbo+`PATH`/`SERVICE` de cada método viram rotas REST com dispatch por
  classe, `aURLParms`, `SetRestFault` e `HTTPSetStatus`.
- Objeto `oRest` nas rotas anotadas (`@Get`/`@Post`/...): leitura de
  query/path/body/header e resposta via `setResponse`, `setStatusCode`,
  `setKeyHeaderResponse`, `updateKeyHeaderResponse` e `setFault`.
- `FWAdapterBaseV2` (herdável): `AddMapFields`, `SetQuery` com
  `#QueryFields#`/`#QueryWhere#`, `SetPage`/`SetPageSize`, `Execute`,
  `FillGetResponse`, `GetJsonResponse` (`items`+`hasNext`) — filtro
  OData (`eq/ne/gt/ge/lt/le`, `contains`/`startswith`/`endswith`,
  `null`, `orderBy`) traduzido para SQL parametrizado.
- `FwApiManager` (somente leitura): `SetApiAlias`, `SetApiMap`,
  `SetApiQString`, `SetQuery`, `Activate`, `GetJsonSerialize`,
  `ToObjectJson`, `ToArray`, `GetJsonObject`, `SetJsonError`/
  `GetJsonError`/`oJsonError`, `IsActive`, `Destroy`.
- `TamSx3(cCampo)`: metadados do campo (`nTamanho`, `nDecimais`, `cTipo`)
  lidos do SX3 local.
- `advplc serve <diretório>`: compila todos os fontes do diretório num
  único bytecode (projeto/repositório) e serve; `--watch` recompila e troca as
  rotas REST atomicamente.
- **Onda 2 da compatibilidade X-Polio (FwCallApp + apps externos)**:
  `FwCallApp` abre apps X-Polio da biblioteca de núcleo de referência em aba do
  navegador com a ponte `JsToAdvpl`/`AdvPLToJS` (`TWebChannel`), e
  `advplc serve --X-Polio UI-app <dir|arquivo.app> [fonte]` hospeda um app
  externo (pasta ou `.app` em memória) com redirect da raiz, contexto de
  sessão e endpoints de framework (companies, branches, current-user,
  systemModules, session defaults, genericList/genericQuery).
- App de teste Angular real (`tests/X-Polio UI/apps/fixture-app`,
  biblioteca de núcleo de referência 21.1.4 fixada) validado de ponta a ponta por
  `tests/X-Polio UI/ao-vivo.sh fixture-app`: tabela REST, ping/pong via
  JsToAdvpl e fechamento de aba.
- **Validação contra o corpus real de referência**
  (`ADVPP_CORPUS_2510`): parser, preprocessor e lexer estendidos até
  **0 falhas** em 110 fontes com `FwCallApp`/`JsToAdvpl`, 225 com
  `FWAdapterBaseV2` e 500 `WSRESTFUL` na amostra — macros `#define`
  função-like e multilinha, grupos opcionais `[...]` repetidos, flags
  de GUI sem vírgula (`20 MEMO`, `)HSCROLL`), cláusulas WS em ordem
  arbitrária (`WSRECEIVE`/`WSSEND`/`QUERYPARAM`/`PATHPARAM`/
  `HEADERPARAM`), nomes de método iniciando com dígito (`1customers`),
  `json` como identificador X-Polio, `#define` sem expansão dentro de
  strings e `\` solto tolerado.
- `FwApiManager` no formato real do corpus: `aApiMap` aninhado
  (structs em `aApiMap[5]`, fields `{apiName, campo}`), `SetApiRelation`
  com pares `{colFilho, colPai}` e aninhamento pai→filho no JSON de
  resposta; `SetApiQString` interpreta `page`/`pageSize`/`order`/`fields`;
  `ToExecAuto` reproduz o transformador real (`{campo, valor, Nil}` por
  linha para `nTipo==1`, `aItem` único para os demais tipos).
- `TWebChannel`/`TWebEngine` como classes nativas fiéis ao dump binário
  do corpus 12.1.2510 (`connect`/`disconnect`/`advpltojs`/`lconnected`/
  `nport`/`bjstoadvpl`; `navigate`/`runjavascript`/`sethtml`/etc.): no
  modo web o "navegador" é a aba X-Polio e a navegação mantém o estado
  observável sem superfície própria.
- `FwCallApp` com a assinatura completa do corpus: reutiliza o
  `TWebChannel`/`TWebEngine` passados pelo chamador (parâmetros 3 e 2) e
  dá precedência ao `bJsToAdvpl` do canal sobre a função `JsToAdvpl`.
- OAuth2 do framework: `POST/GET /api/oauth2/v1/token` emite JWT
  `header.payload.` (userid/exp) no formato que `getTokenPayload()` do
  lib-core decodifica. MFA não suportado: `mfa/hasSecret` responde
  `{hasSecret:false}` e a lib-core pula o fluxo; nada é gravado em disco.

### Known limitations
- `FwCallApp` fora do modo web (`advplc serve`) retorna erro — não há
  cliente X-Polio desktop; `oOwner`/`cHost`/`p7`-`p10` são aceitos e
  ignorados (o corpus não os usa). Argumentos nomeados em nativos não
  são reordenados (limitação geral dos nativos, sem `ParamNames`).

## [4.8.7] - 2026-11-22

### Fixed
- **Certificado A1 em `.pfx` (PKCS#12) não era lido**: `PFXInfo`,
  `PFXCert2PEM`, `PFXCA2PEM`, `PFXKey2PEM` e `PFX2PEM` só aceitavam PEM/DER
  com extensão `.pfx`, e `FWHTTPGet/Post/...` com certificado de cliente usava
  um decodificador que recusa PFX com mais de um certificado — justamente o
  caso do A1 da ICP-Brasil, que traz a cadeia. Agora os dois caminhos leem
  PKCS#12 de verdade (cifra legada 3DES/RC2, padrão do Windows), com a cadeia;
  o certificado de cliente vem primeiro e o TLS manda a cadeia inteira. PFX
  com cifra AES (padrão do OpenSSL 3) dá erro explicando como reexportar
  (`openssl pkcs12 -export -legacy`). Achado na NFS-e do GesCon.
- `PFXKey2PEM` e `PFX2PEM` gravam a chave privada com permissão 0600 (era
  0644).

## [4.8.6] - 2026-11-21

### Fixed
- **Erro de SQL em `TCSqlExec`/`TCSqlQuery` encerrava o programa**: restrição
  violada (NOT NULL, índice único), `RAISE(ABORT)` de gatilho ou tabela
  inexistente saíam da função nativa como erro fatal, que nem `Try/Catch` nem
  `ErrorBlock` + `Begin Sequence` capturavam. Agora o erro volta para o
  programa: `TCSqlExec` devolve `.F.`, `TCSqlQuery` devolve `{}`, e a mensagem
  fica em `TCSqlError()` (limpa a cada chamada bem-sucedida). O retorno segue
  lógico, não o número negativo do ERP de referência, porque o código X-Polio existente
  testa `If !TCSqlExec(...)`. Achado no GesCon (as travas por gatilho da
  tabela de cobranças derrubavam a operação).
- **`BEGIN; ...; COMMIT;` que falhava no meio deixava a transação aberta**:
  a conexão voltava ao pool com a transação pendente, e as escritas seguintes
  que pegavam essa conexão caíam dentro dela (nunca confirmadas: sumiam no fim
  do processo). `Exec` dos motores SQLite e remoto agora roda numa conexão
  dedicada e emite `ROLLBACK` nela quando o comando falha.

## [4.8.5] - 2026-11-21

### Fixed
- **`NULL` do Postgres (e de todo banco remoto) chegava como o texto `"Nil"`
  no `TCSqlQuery`**: a 4.8.4 corrigiu `cValToChar(Nil)`, mas o motor remoto
  (Postgres/Oracle/MSSQL) convertia o `NULL` com a representação de depuração
  do `Nil` antes de entregar a linha, e o campo chegava como `"Nil"` (tipo C).
  `Empty()` e `== ""` falhavam e a interface mostrava "Nil" em colunas vazias.
  Agora vira `""`, como sempre foi no motor SQLite. Achado rodando o ERP GEBAN
  sobre Postgres.

## [4.8.4] - 2026-11-21

### Added
- **Passagem por referência (`@var`)**: `Inc(@n)` agora altera a variável do
  chamador, como no ERP de referência. Antes o `@` era descartado pelo parser e o flag
  `ByRef` nunca usado — toda chamada era por valor, em silêncio. Vale para local,
  `Private`/`Public`, `Static` de arquivo, variável capturada por codeblock,
  repasse em cadeia (`A(@x)` → `B(@x)`), métodos e codeblocks (`Eval`). Nativas
  recebem o valor; as que devolvem algo em parâmetro `@` gravam nele
  (`PrivSignRSA(..., @cErrStr)` agora devolve a mensagem do erro). Opcodes novos
  `REF_LOCAL/REF_UPVAL/REF_GLOBAL/REF_DYN` no fim da tabela (bytecode antigo segue
  válido).

### Fixed
- **`#include` de fonte inexistente quebrava programa existente** (regressão da
  4.8.3, achada na suíte do GesCon): virou erro de compilação, e um include morto
  que sempre foi ignorado passou a impedir a execução. Agora é aviso com
  arquivo:linha no `advplc check` (texto e `--format json`), como os terminadores
  órfãos da 4.8.1, e o programa compila.
- **`Nil` convertido para texto virava a palavra `"Nil"`**: `cValToChar(Nil)`,
  `AllTrim(Nil)`, `Upper(Nil)`, `cValToChar(oJson["ausente"])`, JSON `null`, SQL
  `NULL` — um campo ausente passava por preenchido com "Nil". Nil é o nulo do
  X-Polio: em texto vira `""`. O depurador continua mostrando `Nil`.

## [4.8.3] - 2026-11-21

Correções de compatibilidade com o ERP de referência, encontradas rodando o ERP GEBAN.
Todas mudam comportamento — código que dependia do comportamento antigo
(errado) pode precisar de ajuste.

### Fixed
- **`.And.`/`.Or.` sem curto-circuito**: os dois lados eram sempre avaliados, então
  `x != Nil .And. x:Foo()` quebrava com x Nil e `lOk := lOk .And. Migra()` chamava
  `Migra()` mesmo com lOk falso. Agora o lado direito só roda quando decide o
  resultado; o resultado continua lógico.
- **Aritmética e comparação de datas**: `SToD("20280201") + 90` dava `90` (número),
  `data - data` dava 0 e toda comparação entre datas errava (`ToFloat(data)` era 0:
  `dVenc < Date()` era sempre .F.). Agora `data ± n` = data, `data - data` = dias e
  `<`, `>`, `<=`, `>=` comparam as datas (data vazia é menor que qualquer outra).
- **`U_Nome()` não achava a `User Function Nome`** ("unknown function"). Agora vale a
  convenção do ERP de referência em chamadas, `RunFunction` (rotas REST, `StartJob`) e
  `FindFunction`: `U_X` é a User Function X; uma `User Function U_X` só é alcançada
  por `U_U_X` (antes as duas colidiam e a rota REST caía na errada).
- **`#include` aninhado**: resolvia só pelos caminhos de include e pelo diretório
  corrente, e falhava em silêncio — rodando de outro diretório, `src/A.prw` com
  `#include "B.prw"` perdia B e as funções dele viravam "unknown function" só ao
  executar. Agora procura primeiro ao lado do arquivo que inclui; o mesmo arquivo
  incluído por grafias diferentes entra uma vez (deduplicação pelo caminho
  absoluto); fonte incluído (`.prw/.prx/.prg/.tlpp`) inexistente é erro com
  arquivo:linha. Headers `.ch/.th` ausentes seguem tolerados.
- **`Transform` ignorava a picture**: `Transform(1234.5, "@E 999,999.99")` dava
  `1234.50`. Agora `@E`, `@R` (template de texto, ex. CNPJ), `@!`, separadores de
  milhar, alinhamento no tamanho do template e `*` quando o número não cabe.
- **`JsonObject:FromJson`** devolvia `.T./.F.`; como no ERP de referência, agora devolve `Nil`
  quando leu e o texto do erro quando não (código que testa `ValType(xErr) == "C"`
  não via o erro).

### Added
- **`ADVPP_WEBUI_HIDE_LOG=1`** no `advplc serve`: o `ConOut` não vai ao browser (só
  ao stdout do processo) e o painel "Log técnico" não aparece — ele mostrava detalhes
  internos (banco, migrações) a qualquer visitante de um sistema exposto. Sem linhas,
  o painel também deixa de aparecer.

## [4.8.2] - 2026-11-21

### Added
- **`PoButton` com ícone e destaque**: `oBtn:Set("icon", "an an-code")` mostra um ícone
  Animalia do X-Polio no botão e `oBtn:Set("kind", "primary"|"secondary"|"tertiary")` muda o
  destaque (padrão `secondary`, como antes). Exemplo em `examples/X-Polio UI/fase1.prw`; teste de
  navegador em `tests/X-Polio UI/ao-vivo.sh`.

## [4.8.1] - 2026-11-21

### Added
- **`advplc check` avisa terminador de bloco órfão**: `EndIf`/`Next`/`End`/`EndDo` (e
  afins) sem bloco aberto continuam compilando, como no ERP de referência, mas agora saem como
  `Aviso: arquivo:linha:coluna: EndIf sem bloco aberto (ignorado)` no stderr e em
  `"warnings"` no `--format json` (`ok` segue `true`). Antes eram ignorados em silêncio,
  inclusive depois do `Return` de uma função. API Go: `parser.Aviso`, `(*Parser).Avisos()`.

### Fixed
- **Texto digitado se perdia ao clicar logo em seguida** (componentes X-Polio): o valor de
  `PoInput`/`PoPassword`/`PoTextarea`/`PoNumber`/`AdvCodeEditor` só ia ao programa 300 ms
  (500 ms no editor) depois da última tecla, e um clique nesse intervalo chegava antes —
  o handler lia o valor antigo. Agora qualquer evento descarrega a digitação pendente
  antes, e os `POST /ui` saem em fila, na ordem dos eventos. Teste de navegador em
  `tests/X-Polio UI/ao-vivo.sh`.

## [4.8.0] - 2026-11-21

### Added
- **`AdvCodeEditor` e `AdvTerminal`** (fase 4 dos componentes): editor CodeMirror 6 com
  realce X-Polio, marcações de erro, Ctrl+S (`OnSave`) e `OnChange`; terminal xterm.js
  sobre pseudo-terminal real (`creack/pty`, sem shell implícito), entrada, redimensionamento
  e `OnExit` — no Windows, erro claro nesta versão. Exemplo `examples/X-Polio UI/fase4.prw`
  (mini IDE). Dependências novas: `github.com/creack/pty`; npm `codemirror`,
  `@codemirror/*`, `@xterm/xterm`, `@xterm/addon-fit`.
- **`advplc check --format json`** traz `line`, `col` e `message` quando o erro tem posição.
- **`advplc serve --apps <dir> [--home <nome>]` — vários programas num servidor** (fase 3
  dos componentes X-Polio): cada `<dir>/<nome>.prw|.tlpp` em `/app/<nome>`, uma VM por
  janela, compilação sob demanda com recompilação quando o fonte muda, erro de
  compilação isolado na janela do app, nome validado (sem path traversal).
  `PoApp:Open(cNome)` abre outro app numa janela nova; `ADVPP_APPS_DIR` disponível aos
  programas. API Go: `webui.NewApps`, `webui.AppResolver`. Exemplos em
  `examples/X-Polio UI/apps/`.
- **Componentes X-Polio — fase 2**: `PoMenu` (menu lateral) e várias páginas por
  aplicação (`PoApp:Navigate`); `PoContainer`, `PoWidget`, `PoDivider`, `PoTabs`/`PoTab`;
  `PoTree`, `PoList`, `PoInfo`, `PoProgress`, `PoGauge`, `PoChart` (com `AddPoint` em
  janela deslizante); campos tipados `PoPassword`, `PoTextarea`, `PoNumber`, `PoSelect`,
  `PoCheckbox`, `PoSwitch`; grade de 12 colunas (`SetCols`). Retorno ao usuário:
  `PoApp:Notify`, `Confirm` (não bloqueante) e `Loading`. **`PoApp:Spawn`**: processo
  filho sem shell, com stdout/stderr linha a linha sem perda (contrapressão) e
  encerrado se a janela fechar. Exemplo: `examples/X-Polio UI/fase2.prw`.
- `tests/X-Polio UI/ao-vivo.sh`: teste de navegador (Chromium + DevTools) que confere que
  uma atualização vinda do servidor aparece na tela sem interação.
- **Componentes X-Polio orientados a eventos (fase 1)** no `advplc serve`: classes nativas
  `PoApp`, `PoPage`, `PoButton`, `PoInput`, `PoTable` e `PoTag`. O programa monta a tela
  como objetos, `PoApp:Activate()` entra num laço de eventos não bloqueante (handlers em
  codeblocks, patches de propriedade enviados em lote) e `PoApp:SetTimer` atualiza a
  tela sozinho. Protocolo: evento SSE `ui` (mount/batch/close) e rota `POST /ui`, com a
  mesma checagem de origem e limite de corpo de `/reply`. Os diálogos bloqueantes, o
  MSDIALOG e o FWMBrowse seguem iguais. Nomes `Po*` cedem a funções do próprio programa
  com o mesmo nome. Exemplo em `examples/X-Polio UI/fase1.prw`; design em
  `docs/superpowers/specs/2026-11-20-X-Polio UI-componentes-design.md`.

### Fixed
- **Parser aceitava argumentos sem vírgula e parêntese sem fechar**: `ConOut("oi" + x`
  seguido de outras linhas virava uma única chamada, com as linhas seguintes como
  argumentos, e o programa rodava imprimindo lixo. Agora é erro de compilação com
  posição, como no ERP de referência. Fixture `tests/stability_error_paths_test.prw` corrigido
  (usava `1_000_000`, que não é número em X-Polio).
- **GitHub Pages**: o build do site falhava porque o Liquid do Jekyll lia o código X-Polio
  dos documentos internos em `docs/superpowers/` como tags `{{ }}`. `docs/_config.yml`
  exclui essa pasta; o restante do site sai idêntico.
- **`Static` de arquivo**: qualquer `Static` declarado no nível do arquivo (comum no
  ERP de referência) fazia o compilador tratar o programa como "corpo" e a função de entrada nunca
  era chamada — o programa não fazia nada. E, mesmo chamada, uma função não enxergava o
  `Static` (lia uma variável dinâmica vazia). Agora o corpo inicializa os `Static` e a
  entrada é chamada; dentro das funções o `Static` é lido e gravado (inclusive em `For`).
  Em VM sem programa principal (ex.: função rodada isoladamente) ele vale NIL.
- **Componentes X-Polio — pendências das fases 1 e 2**: `PoList` sem detalhe não mostra
  mais linha vazia; `PoMenu:AddItem` com ícone inexistente no X-Polio embutido é erro claro
  (antes o item ficava sem ícone, em silêncio) e aceita `"an an-x"`, `"an-x"` ou `"x"`;
  `PoApp:Activate()` aninhado (de dentro de um evento) é recusado em vez de remontar a
  tela; `Get()` de propriedades estruturadas devolve arrays/`JsonObject` (antes NIL);
  `POST /ui` com a fila de eventos cheia responde 503 na hora (antes segurava a conexão
  até o cliente desistir); o alvo `make web`, citado no README, agora existe.
- **Componentes X-Polio (fase 1): atualizações do servidor não apareciam na tela** até a
  próxima interação do usuário — os patches mudavam objetos que o Angular não observa.
  Cada lote agora incrementa um signal lido no template.
- **`Val` lia o texto inteiro em vez do prefixo numérico**: `Val("2.88 3.11")` dava 0 e
  `Val("12abc")` dava 0; no ERP de referência são 2.88 e 12. Também deixou de aceitar expoente,
  `NaN`, `Inf` e hexadecimal (`Val("1e5")` é 1).
- **`#include` de fonte em CP-1252 chegava cru ao lexer.** Só o arquivo raiz era convertido
  para UTF-8; o conteúdo incluído não, então um `"ã"` vindo de um include nunca era igual ao
  `"ã"` do arquivo principal. A conversão saiu de `cmd/advplc` para
  `preprocessor.SourceToUTF8` e passou a valer para todo `#include` e também para o
  `advplc ast`, que tinha o mesmo problema.
- **`WaitRun` voltou a capturar saída com `> arquivo`.** Desde a correção de injeção de
  comando (CWE-78) ele executava sem shell, mas o `>` virava argumento e o padrão documentado
  `WaitRun("cmd > saida.txt")` parou de gravar o arquivo, sem nenhum erro. Agora os
  redirecionamentos `>`, `>>`, `<`, `2>`, `2>>` e `2>&1` são feitos em Go, e as aspas agrupam
  argumentos (antes `strings.Fields` quebrava `"meu arquivo.txt"`). Continua sem shell:
  `;`, `&&`, `|`, `$VAR` etc. viram texto dos argumentos. O `WinExec` usa a mesma divisão
  com aspas. A documentação, que ainda falava em `sh -c`, foi corrigida.
- **`GetEnv` de variável inexistente devolvia `"Nil"`** em vez de `""`: o default ausente
  passava por `ToString(NIL)`. Com isso `!Empty(GetEnv("X"))` era verdadeiro para `X` não
  definida.

## [4.7.1] - 2026-11-20

### Fixed
- **Pacotes da release corrompidos.** Os jobs `cli-cross` e `native` do
  `.github/workflows/release.yml` publicavam arquivos com o mesmo nome
  (`advpp-<versão>-linux-amd64.tar.gz`, `-windows-amd64.zip`, `-darwin-arm64.tar.gz`) e o
  `download-artifact` com `merge-multiple` gravava os dois no mesmo caminho, misturando os
  bytes: a v4.6.1 saiu com "trailing garbage", a v4.7.0 com tar.gz ilegível — com o
  workflow verde. Os pacotes só-CLI agora se chamam `advpp-cli-<versão>-<so>-<arch>`
  (linux-amd64, linux-arm64, darwin-arm64, windows-amd64), como já documentado em
  `docs/MANUAL_X-POLIO.md`; os pacotes `advpp-<versão>-<plataforma>` são a suíte completa.
- **`install.sh` não funcionava:** baixava `advpp-cli-<versão>-…tar.gz`, nome que nenhuma
  release publicava; no macOS o binário dentro do pacote ainda se chamava `advplc-darwin`.
- **`make package` apagava o `./advplc` da raiz do repositório** (build e `rm -f` no
  diretório raiz). Agora compila em `dist/cli-<so>-<arch>/`.
- **Release:** novo passo "Integridade dos pacotes" (`gzip -t`/`tar`/`unzip -t`/`dpkg-deb`)
  falha o workflow em pacote corrompido; criação da release não engole mais erro (antes,
  `2>/dev/null` + loop terminando em `sleep` deixava o passo verde mesmo falhando); a tag
  não é mais apagada e recriada a partir do HEAD do `master` (`--verify-tag`).

## [4.7.0] - 2026-11-20

### Added
- **Garantia de compatibilidade Linux/Windows/macOS na CI** (`.github/workflows/test.yml`):
  matriz ganha `ubuntu-24.04-arm` (linux-arm64 já era embutido na extensão VS Code sem
  ser testado); cross-compile (`vet` + `build`) dos 6 alvos do CLI; job `determinism`
  exige sha256 idêntico do bytecode de todo fonte de `examples/` e `tests/` nos 4 runners
  (`TestBytecodeDeterminism`, `cmd/advplc/bytecode_determinism_test.go`).
- **`ADVPL_SERVE_HOST`**: host do `advplc serve` configurável (padrão `localhost`).
- **`ADVPP_WEBUI_ALLOWED_HOSTS`**: nomes extras aceitos no `Host` do `advplc serve`.
- Fuzz tests: `FuzzPipeline` (`pkg/parser`) e `FuzzParse` (`pkg/repositório`).
- Relatório `docs/security/SECURITY_AUDIT_2026_11_20.md`.

### Changed
- `.gitattributes`: fontes X-Polio (`*.prw`, `*.tlpp`, `*.ch`, `*.th`, `*.prx`,
  `*.prg`) como `-text` — checkout no Windows não converte mais LF→CRLF (o fim de linha
  entra no bytecode via string `[colchetes]` multi-linha).
- `ci.yml` removido: duplicava o `test.yml` e o lint tinha `continue-on-error` (nunca
  falhava). `test.yml` é o workflow único de validação.
- **Comportamento:** `advplc serve` acessado pela rede por **nome** de máquina precisa
  desse nome em `ADVPP_WEBUI_ALLOWED_HOSTS` (IP literal e `localhost` seguem aceitos).

### Security
- **`advplc serve`: bloqueio de CSRF e DNS rebinding.** Qualquer página aberta no
  browser podia disparar `GET /events` (o programa executa a cada requisição) e, via
  DNS rebinding, ler eventos e responder diálogos. Agora o `Host` precisa ser
  loopback/IP literal (ou `ADVPL_SERVE_HOST` / `ADVPP_WEBUI_ALLOWED_HOSTS`, separados
  por vírgula) e o `Origin`, quando presente, o mesmo host:porta. Também: `/reply` só
  aceita POST com corpo ≤ 8 MB, teto de 64 sessões simultâneas, `ReadHeaderTimeout`.
  Teste: `pkg/webui/origin_test.go`.
- **DAP (`--debug-port`): requisição HTTP cross-protocol rejeitada.** O leitor de
  frames ignorava linhas desconhecidas, então um `fetch()` de página web para a porta
  TCP virava comando DAP (inclusive `launch`). Agora só `Content-Length`/`Content-Type`
  são aceitos e o corpo tem teto de 16 MB (antes, `make()` sem limite → OOM).
- **GGUF malformado não derruba mais o processo.** Contagens/tamanhos do header
  limitados ao tamanho do arquivo, `nDims ≤ 4`, arrays aninhados ≤ 8,
  `general.alignment = 0` vira erro, tensores fora do arquivo checados antes de alocar.
- **`advplc exec` valida o `.bc`.** `numGlobals`/`NumLocals`/offsets negativos ou
  gigantes causavam pânico ou OOM fatal; agora viram erro de carga.

### Fixed
- **`advplc compile` falhava com `json: unsupported value: +Inf`** quando um literal
  estoura `float64` (ex.: `1.8e308` em `tests/stability_edge_case_matrix_test.prw`).
  `Constant` serializa ±Inf/NaN como string; `.bc` antigos continuam carregando.
  Achado pelo job de determinismo. Teste: `TestBytecodeNonFiniteConstants`.
- **Preprocessor: `#command` com `[` sem `]` causava pânico** (slice out of range em
  `compilePattern`). Achado por fuzzing; fuzz tests novos em `pkg/parser/fuzz_test.go`
  (preprocessor→lexer→parser) e `pkg/repositório/fuzz_test.go` (repositório/APO).

## [4.6.1] - 2026-11-07

### Fixed
- **`TCSQLEXEC` e `TCSQLQUERY` falavam com o engine local (SQLite) mesmo com
  `DbConnection:Connect()` bem-sucedido.** Os dois natives liam `v.dbEngine`, que
  só muda com `DBSetDriver`. Agora usam o helper `tcSQLEngine()`, que prefere a
  conexão remota aberta pela própria VM (`ownConnID`) e só então o engine local.
  Nunca usa a conexão ativa global de outra sessão. Conexão própria fechada cai no
  engine local. Testes em `pkg/vm/tcsql_routing_test.go`.

## [4.6.0] - 2026-10-11

### Added
- **Injeção de bytecode repositório (`advplc repositório inject`).** Parser de framing APO, injetor (`pkg/repositório/injector`: `injector.go`, `reencrypt.go`, `admin_index.go`), handshake e codec do advplc (`pkg/repositório/wire`) e sessão DAP (`pkg/repositório/dap`). Testes em `pkg/repositório/...`.
- **Scripts de apoio ao repositório:** `tools/deploy-repositório.sh`, `tools/build-integration/auto-inject.sh`, `tools/build-integration/inject-bytecode.sh`, `tools/repositório-live-inspect/capture_and_inject.sh`.
- **Suítes TIR de SA1 e SC5** e setup do TIR (`tests/tir/`).
- **Documentação da injeção repositório** em `docs/repositório-*.md` e `docs/repositório-seeds/`.

### Changed
- `tools/vscode-advpl/package.json` acompanha a versão 4.6.0.

## [4.4.6] - 2026-10-07

### Added
- **`advplc check --format json` (M1).** Um objeto JSON por linha (`{"file":…,"ok":true|false,"error"?…}`), ordem estável de entrada, erros no próprio JSON via stdout, exit 0/1 igual ao humano, formato desconhecido falha alto. Pensado para agentes (PiG/pig-advpp) e CI parseável; modo humano inalterado. Testes: `TestRunCheckJSONMixed`, `TestRunCheckJSONAllOK`, `TestParseOptionsFormat` (`cmd/advplc/check_format_test.go`).
- **Botão "Perguntar ao PiG" no advpp-ide (Passo 3).** Menu Tools → diálogo → `pig -p --mode json --no-session` em goroutine com o arquivo em contexto (teto 12k chars), resposta final extraída do JSONL (`message_end` autoritativo, `turn_end` fallback) no console. Config por `ADVPP_PIG_BIN/MODEL/TIMEOUT_SECS`; sem `-a` automático (trust é do usuário). `OutputConsole.Append` com mutex (fyne 2.4.4 não tem `fyne.Do`). Testes: parser (incl. contra saída real do pig), prompt-truncate (`cmd/advpp-ide/agent_test.go`).
- **Teto de geração do LLM configurável.** Não havia watchdog nenhum (a tabela 2.0.3 citava 5 min inexistentes): deadline no prefill e por token, default moderno de 30 min, `ADVPP_LLM_TIMEOUT_SECS` sobrescreve (`0` = sem teto), erro capturável via `Try/Catch`. Teste: `TestLlmTimeoutSeconds`.
- **Supressão de pensamento (técnicas do PiG em inferência crua).** `pkg/llm/thinking.go`: fechar `<think>` no prefill + remover blocos da saída; método `LLM:SuprimePensamento([lAtivo])`, default desligado. Testes: `TestCloseThinkingPrefill`, `TestStripThinking`.
- **Leitura de linha Q6_K, clamp de RoPE, HeadDim do tensor, atenção larga, fallback tied-embeddings, default `eps=1e-6`, `TensorNames()`, tokens especiais no Encode, flag `ComBOS`, infra QK-norm (qwen2/qwen3).** Robustez do motor para arquivos reais fora do par validado (ex.: MiniCPM5-1B, Llama-3.2-3B). Suite `pkg/llm` verde.

### Fixed
- **Tabela de limites de recursos modernizada** (era 2.0.3): timeout do LLM agora real e configurável (ver acima).
- **`GetEnv` sem default retornava a string `"Nil"`** (de `ToString(nil)`), que `Empty()` não pega — fallback de PATH nunca acionava. Forma suportada: `GetEnv("VAR", "")`.

### Em investigação
- **Qwen3 gera degenerado no motor nativo** (distribuição flat; referência dá Paris no mesmo prompt). Carrega sem crash; isolado com harness de logits, ablação de QK-norm, sweep de escala e leitura do graph no fonte do llama.cpp — dossiê em notas Joplin (`Qwen3 divergencia comprovada`). Llama-3.2-3B e MiniCPM íntegros e sem regressão.

## [4.4.5] - 2026-10-04

### Added
- **`advplc repositório apo`** — desmontagem de blobs APO extraídos do repositório: identificadores, literais, snippets de código e call-graph candidato, com relatório JSON/Markdown (`--catalog`, `--out`, `--format`). Parser do framing APO (magic `75 00 00 46 46` + kind `F`/`T`) validado contra 4 fixtures reais — 3.465/3.465 blobs do catálogo de teste (977.618 identificadores, 124.944 candidatos). Testes: `pkg/repositório/apo_blob_test.go`, `cmd/advplc/cmd_rpo_apo_test.go`.
- **`advplc repositório pull`** — extração ao vivo de recursos do repositório via sessão DAP (`GetApoRes`): lista por manifesto (`--manifest`) ou listing `--res`, saída em `--out`, senha via prompt ou `ADVPP_RPO_PASS` (nunca hardcoded). Smoke comprovado: recurso real baixado byte-a-byte idêntico (md5 conferido, evidência em `docs/repositório-evidence/repositório-pull-smoke.log`). Testes: `pkg/repositório/wire/*_test.go`, `pkg/repositório/dap/*_test.go`, `cmd/advplc/cmd_rpo_pull_test.go`.
- **Pacotes `pkg/repositório/wire` e `pkg/repositório/dap`** — codec de frames do protocolo do advplc (`<IHIIHH>`, magic `0xab21`, zlib opcional), handshake autenticado de 5 mensagens (validado ao vivo contra build `7.00.210324P`), banner de identificação, decode de resultado DAP (aspas/base64/`NIL`); RPC stdio LSP/DAP com framing `Content-Length`, obtenção de token via Language Server e sessão de depuração (launch → breakpoints → stop → evaluate).
- **`docs/repositório-EXTRACTION-METHODOLOGY.md`** — documentação canônica das técnicas de extração repositório (T1–T14 com status de evidência, protocolo wire/DAP, métricas, gotchas e análise de gaps) + evidências curadas em `docs/repositório-evidence/`.

### Fixed
- `advplc repositório inject` executava o bloco duas vezes (bloco órfão pós-switch removido). (2a3996a)
- Handshake do advplc com deadline por passo (um deadline único de 1s estourava o RTT via proxy de captura). (a407683)

### Security
- Credenciais do operador redigidas em documentos e comentários do repositório (`[REDACTED]`); senha do advplc nunca presente em log ou artefato. (d7cc702)
## [4.4.0] - 2026-10-03

### Fixed
- **Isolamento entre sessões em banco remoto (multiempresa por `search_path`).** Cada conexão aberta por `DbConnection:Connect()` fica presa a uma conexão física (`SetMaxOpenConns(1)`): `SET search_path` passa a valer para todo comando seguinte daquela sessão — antes o pool do `database/sql` espalhava os comandos entre conexões. Conexão reposta pelo driver nasce em `public` (falha fechada: "tabela não existe"). Teste: `TestPinPool`. (073024c)
- **Cada VM usa a conexão que ela mesma abriu.** `DBSetDriver("TOPCONN")` pegava a conexão "ativa" global do processo — a da última sessão que conectou —, misturando sessões do `advplc serve`. Teste: `TestApplyRDDUsesOwnConnection`. Ao fim de cada sessão do `serve` as conexões dela são fechadas (`TestCloseOwnedConnections`). (247cb7b)
- **Requisição REST, `StartJob`, `FWJobStart`, `FWGridProcess`, gRPC e MCP ganham conexão própria.** A requisição REST compartilhava o engine do pai (requisições concorrentes trocavam a empresa umas das outras) e os jobs caíam no SQLite local vazio quando o banco era remoto. Agora cada VM-filha recebe um clone da configuração do pai, devolvido ao terminar. Testes: `TestChildVMClonesRemote`, `TestChildVMLocalEngineKeepsFactory`, `TestChildVMInheritsRDD`; prova ponta a ponta no GEBAN (`T_GEBISO`, 6 workers concorrentes em 2 empresas, Postgres real). (bfbda8c)

- **Sessão do `advplc serve` abandonada não segura mais a conexão.** Browser que recarrega ou fecha com menu/diálogo/browse aberto deixava a goroutine da sessão presa para sempre, com a conexão de banco dela. Agora, sem nenhum browser conectado por `ADVPP_WEBUI_ABANDON_SECONDS` (padrão 300), a sessão é encerrada e as conexões fechadas. Testes: `TestAbandonReleasesBlockedDialog`, `TestAbandonDropsOutput`.
- VM sem conexão própria fica no engine local (falha fechada) em vez de herdar a "ativa" global de outra sessão (`TestApplyRDDNoOwnConnDoesNotTakeOthers`); `EVAL`/`AEVAL`/ações de `MSDIALOG` reaproveitam a conexão do pai em vez de abrir uma por avaliação (`TestSharedChildVMDoesNotClone`); o estado `DB*` de cada VM-filha é liberado ao terminar (`TestChildVMDoneReleasesState`).

### Added
- `ADVPP_MAX_REMOTE_CONNS` (padrão 50): limite de conexões remotas abertas por processo; acima dele, erro `limite de conexoes remotas atingido (N)`. Teste: `TestRemoteSlots`. (073024c)
- `FWMBrowse:SetMenuDef("")` deixa o browse somente leitura: a tela esconde Incluir/Editar/Excluir e o servidor recusa `save`/`delete` mesmo se o cliente enviar. Teste: `TestBrowseReadOnlyRejects`. (dc1152c)

## [4.3.2] - 2026-10-01

### Fixed
- `FWMBrowse` funcionava no SQLite e morria no Postgres remoto: `browseItems`/`browseSave`/`browseDelete` (`pkg/vm/browse.go`) endereçavam a linha pelo pseudo-campo `rowid`, que não existe no Postgres (nem no Oracle/MSSQL) — qualquer `Activate()` contra banco remoto abortava a sessão com erro. A coluna-chave agora é resolvida por `browseKeyColumn`: `R_E_C_N_O_` (coluna real nos dois motores — no SQLite ela É o rowid) quando a tabela tem, `rowid` como fallback para tabelas sem `R_E_C_N_O_`. Validado com `go test ./pkg/vm/ -run Browse` (7 PASS, 2 testes novos).

## [4.3.1] - 2026-09-30

### Added
- ReplaceAPO dinâmico com suporte a mudanças de tamanho
- Recriptografia automática após modificação
- Heurística aprimorada de identificação de ciphers
- Testes unitários para injector (7 testes)
- Makefile com targets repositório
- Scripts de automação (capture_and_inject.sh)

### Changed
- Parser APO com validação melhorada
- Documentation atualizada
- Error handling aprimorado

### Fixed
- Bug de compilação `-compile` (falta RPODB no INI)
- Problemas de slice bounds no parser
- Tratamento de edge cases na reconstrução do body

### Performance
- Parse repositório 22KB: 40µs
- Parse repositório 9.5MB: 9.6ms
- Memória otimizada

## [4.3.0] - 2026-09-30

### Added
- Parser completo de estrutura repositório
- Parser de registros APO
- CLI `advplc repositório inject`
- Support para 24+ ciphers OpenSSL
- Sistema de captura LD_PRELOAD

### Changed
- Refatoração do código para modularidade
- Melhorias na documentação

## [4.2.0] - 2026-09-29

### Added
- Heurística de identificação de cipher
- Mapeamento key/IV size → cipher
- Testes de heurística

## [4.1.0] - 2026-09-28

### Added
- Serializer JSON→binário
- Geração de bytecodes
- Comandos CLI básicos

## [4.0.0] - 2026-09-26

### Added
- Infraestrutura inicial
- Parser repositório básico
- Hook LD_PRELOAD
- Testes unitários

---

## Notas de Versão

### 4.3.1
- **Destaque:** ReplaceAPO dinâmico
- **Testes:** 17/17 passing
- **Performance:** <10ms para RPOs até 10MB

### 4.3.0
- **Destaque:** Parser completo
- **Novo:** Suporte a múltiplos ciphers
- **Testes:** Infraestrutura de testes

---

*Changelog do projeto X-Polio*
