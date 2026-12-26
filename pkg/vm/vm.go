// X-Polio — compilador AdvPL/TLPP e toolchain
// Copyright (C) 2026 Peder Munksgaard
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package vm

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/advpl/compiler/pkg/db"
	"io"
	"math"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/advpl/compiler/pkg/compiler"
	"github.com/advpl/compiler/pkg/mvc"
	"github.com/advpl/compiler/pkg/rest"
	advplrt "github.com/advpl/compiler/pkg/runtime"
	"golang.org/x/term"
)

// debugVM gates the "[VM] ..." tracing scattered through this package —
// development instrumentation, off by default so console/TUI apps don't
// spam stderr with internals on every run. Set ADVPP_VM_DEBUG=1 to see it.
var debugVM = os.Getenv("ADVPP_VM_DEBUG") != ""

// SignalKind represents a core AdvPP type.
type SignalKind int

const (
	SigNone SignalKind = iota
	SigReturn
	SigExit
	SigLoop
	SigBreak
)

const (
	// MaxStackSize prevents stack overflow from too many nested calls
	MaxStackSize = 10000
	// MaxCallFrames prevents runaway recursion
	MaxCallFrames = 5000
	// MaxConcurrentJobs prevents goroutine exhaustion via StartJob (CWE-400)
	MaxConcurrentJobs = 1000
)

// activeJobsCount tracks concurrent goroutines spawned via StartJob (CWE-400: DoS prevention)
var activeJobsCount int32

// Signal represents a core AdvPP type.
type Signal struct {
	Kind  SignalKind
	Value advplrt.Value
}

// CallFrame represents a core AdvPP type.
type CallFrame struct {
	FuncName   string
	Code       []compiler.Instruction
	IP         int
	Locals     []advplrt.Value
	StackBase  int
	Self       advplrt.Value
	IsMethod   bool // frame de método de classe (self é objeto); funções/codeblocks não
	ArgCount   int  // nº de argumentos passados na chamada (para PCount())
	TryDepth   int
	TryCatches []*TryCatch
	dynRestore []dynBinding // bindings dinâmicos a restaurar quando este frame retornar
}

type dynBinding struct {
	name string
	had  bool
	prev advplrt.Value
}

// TryCatch represents a core AdvPP type.
type TryCatch struct {
	CatchIP     int
	CatchVar    string
	CatchVarIdx int
	FinallyIP   int
	StackBase   int
}

// VM is the AdvPL/TLPP virtual machine executing bytecode.
// It maintains execution stack, call frames, native functions, and state for UI, database, and file I/O.
type VM struct {
	refArgs []*advplrt.RefValue // referências (@var) da chamada nativa em curso
	bc      *compiler.Bytecode
	stack   []advplrt.Value
	// fault guarda uma falha fatal e não-recuperável do próprio motor
	// (estouro de pilha de operandos). Como as ~490 chamadas de push()
	// descartam o retorno de erro, o estouro era silencioso: o runLoop
	// verifica este campo a cada instrução e aborta com erro visível, em
	// vez de deixar a VM girar sobre uma pilha corrompida. Não é
	// capturável por Try/Catch (não é um ErrorValue de aplicação).
	fault                 error
	frames                []*CallFrame
	current               *CallFrame
	natives               map[string]*advplrt.FunctionValue
	mvcActive             *mvcModel                               // modelo MVC ativo (FWModelActive)
	trans                 []tranEntry                             // Begin Transaction abertos (o [0] é o mais externo)
	fieldTypes            map[string]map[string]dbaccessFieldType // TCSetField por alias (desta VM)
	frameBase             int                                     // frames guardados fora da pilha isolada de uma macro
	tranDisarmed          bool                                    // DisarmTransaction() chamado na transação aberta
	sx8                   []sx8Res                                // números de GetSXENum ainda não confirmados
	autoLog               []string                                // log da rotina automática (AutoGrLog/MostraErro)
	autoDepth             int                                     // > 0 dentro de MsExecAuto
	funName               string                                  // SetFunName
	batchFecha            bool                                    // FechaBatch() chamado no FormBatch aberto
	legacyPrn             *legacyPrint                            // relatório do @ PSAY em montagem (SetPrint .. MS_FLUSH)
	workTables            []string                                // tabelas de trabalho criadas (FWTemporaryTable, CriaTrab): apagadas no fim
	navFilter             map[string]advplrt.Value                // filtro de navegação por tabela física (DbSetFilter, IndRegua)
	areaStack             []string                                // áreas a restaurar ao sair de ALIAS->(expr)
	macroFora             [][]*CallFrame                          // pilhas de frames do chamador guardadas pelas macros em curso (ProcName)
	dataFmt               string                                  // Set(_SET_DATEFORMAT); "" = padrão do X-Polio (l6acFmtPadrao)
	l10e2Pic              string                                  // __SetPicture
	dataSecDesl           bool                                    // __SetCentury() desligado (padrão ligado)
	opsProtheus           bool                                    // aritmética do Protheus (ambiente aberto por RpcSetEnv(cEmp, cFil))
	dataEpoca             int                                     // Set(_SET_EPOCH); 0 = 1950
	bcOwned               atomic.Bool                             // v.bc é cópia só desta VM (a macro acrescenta nela); atômico: requisições REST concorrentes criam filhas
	macroCache            map[string]string                       // fonte da macro -> função compilada
	macroSeq              int
	trgSeeks              []*mvcTrgSeek // gatilhos com X7_SEEK (__MvcTrgSeek(n))
	readVar               string        // ReadVar(): "M->CAMPO" em validação
	mvcIncAlt             bool          // INCLUI/ALTERA foram criadas pelo MVC
	classes               map[string]*advplrt.ClassDef
	methodBodies          map[string]interface{}
	uiEnabled             bool
	dbEngine              DBEngine
	localDBEngine         DBEngine // engine local (SQLite) guardado antes de trocar por DBSetDriver("TOPCONN")
	localDBEngineCaptured bool     // true depois da primeira captura de localDBEngine (evita confundir "não capturado" com "capturado como nil")
	ownConnID             int      // conexão remota aberta por ESTA VM (0 = nenhuma) — TOPCONN usa esta, não a ativa global
	ownedConns            []int    // conexões desta VM, fechadas em CloseOwnedConnections
	currentAlias          string   // último alias passado para DbSelectArea, para GetArea()/RestArea()
	uiProvider            UIProvider
	l10e3                 *l10e3Estado // estado das funções da leva 10, frente E3
	sourceDir             string       // diretório do fonte em execução (busca de apps PO-UI do FwCallApp)
	output                strings.Builder
	namedArgs             []namedArgInfo // tracks named parameter info for current call
	argCounter            int            // counts args pushed for current call
	mvcModels             map[int]*mvc.FWFormModel
	mvcViews              map[int]*mvc.FWFormView
	viewActive            *mvcView  // FWViewActive
	mvcUI                 MVCViewUI // tela do FWExecView (senão o uiProvider, se implementar)
	mvcBrowses            map[int]*mvc.FWFormBrowse
	mvcNextID             int
	dbFactory             func() DBEngine   // cria um engine próprio por job (StartJob)
	ownedLocalEngine      DBEngine          // engine local criado pela fábrica DESTA VM-filha — fechado no releaseChild
	jobs                  sync.WaitGroup    // jobs em background pendentes
	outWriter             io.Writer         // espelho opcional da saída de console (modo web)
	curDialog             *webDialog        // MSDIALOG em construção (fase 4 do renderer web)
	a3                    *a3Estado         // leva 8 A3: GETs do READ e saída de SET ALTERNATE/PRINTER
	l8                    *l8Estado         // comandos de tela da leva 8B (SetKey, menu, VT)
	poApp                 *poAppState       // PoApp corrente (componentes PO-UI, poui*.go)
	globals               []advplrt.Value   // locais do frame principal (Run): globais do arquivo
	debugger              *Debugger         // hook opcional (advplc debug); nil em execução normal
	fileHandles           map[int]*os.File  // handles abertos por FOpen/FCreate
	nextFH                int               // próximo handle a distribuir
	lastFError            int               // último erro de IO (FError())
	httpLastBody          string            // último corpo de resposta HTTP (FWHttpBody)
	httpLastStatus        int               // último status HTTP (FWHttpStatus)
	httpLastError         string            // último erro HTTP (FWHttpError)
	httpTimeoutSec        int               // timeout em segundos p/ próxima requisição HTTP (FWHTTPTIMEOUT), 0 = default (30s)
	httpLimits            *httpLimits       // FWHTTPLIMITS; nil = padrão
	httpHeaders           map[string]string // headers custom aplicados às próximas requisições HTTP (FWHTTPHEADER), até FWHTTPCLEARHEADERS
	legacyHTTPStatus      int               // último status HTTP da família HTTP*/HTTPS* (HTTPGetStatus)
	legacyHTTPHeader      string            // último header de resposta da família HTTP*/HTTPS* (cHeaderGet/cHeaderRet)
	legacyHTTPError       string            // último erro HTTP da família HTTP*/HTTPS* (HTTPGetStatus @cError)
	legacyHTTPUser        string            // usuário de autenticação HTTP (HTTPSetPass)
	legacyHTTPPass        string            // senha de autenticação HTTP (HTTPSetPass)
	legacyProxyServer     string            // servidor de proxy HTTP (SetProxy)
	legacyProxyPort       int               // porta do proxy HTTP (SetProxy)
	legacyProxyUser       string            // usuário do proxy HTTP (SetProxy)
	legacyProxyPass       string            // senha do proxy HTTP (SetProxy)
	legacyNoProxyFor      []string          // domínios que não usam proxy (SetNoProxyFor), com curingas *
	wsRestReq             *wsRestReq        // requisição WSRESTFUL clássica em curso nesta VM (nil fora de dispatch REST)
	restReq               *rest.Request     // requisição REST corrente (rotas anotadas e WSRESTFUL) — lida por FWAdapterBaseV2/FwApiManager
	leva4                 *leva4State       // estado das funções da leva 4 (PswSeek...)
	leva5Impr             *imprEstado       // impressão MSCB/OLE da leva 5
	nomes10               map[string]string // nativos pelos 10 primeiros caracteres (leva 6)
	lastQuery             *l10eLast         // última consulta de BeginSql (GetLastQuery, leva 10)
	errorBlock            advplrt.Value     // ErrorBlock() desta VM (cada sessão tem o seu)
	emErrorBlock          bool
	l6cache               *l6Cache                      // cache do dicionário (SX2/SM0/SX3) de xFilial e afins; ver protheus_leva6_cache.go
	filialAtiva           string                        // filial ativa da sessão (RpcSetEnv/FWxFilial), 6 chars GG+UU+FF; "" = nenhuma definida ainda
	stdinReader           *bufio.Reader                 // leitor de linha do stdin (ConIn), lazy
	inputHistory          []string                      // histórico de linhas do ConIn (setas up/down), últimas inputHistoryLimit
	conKeyOld             *term.State                   // estado do terminal antes do raw mode do ConKey (nil = cooked/não usado)
	conKeyPending         []byte                        // bytes de stdin já lidos aguardando formar uma tecla do ConKey
	conKeyCh              chan byte                     // (só Windows) canal do gobbler de stdin do ConKey
	dynEnv                map[string]advplrt.Value      // variáveis dinâmicas (Private/Public), escopo por pilha de chamadas
	lastBoxLines          int                           // altura (linhas) do último UiStreamBox renderizado, p/ apagar e redesenhar no próximo delta
	jobResults            sync.Map                      // map[string]*asyncJobResult — resultados de FWJOBSTART pendentes/prontos, indexados por job id (FWJOBPOLL)
	jobIDSeq              int64                         // contador atômico p/ gerar job ids únicos (FWJOBSTART)
	namedLocks            map[string]bool               // locks nomeados (GlbNmLock/GlbNmUnlock): nome -> bloqueado
	namedLocksMu          sync.Mutex                    // proteção das operações sobre namedLocks
	ipcSemaphores         map[string]*ipcSemaphoreState // semaphores for IPC (IPCGo/IPCWaitEx/IPCCount)
	ipcSemaphoresMu       sync.Mutex                    // proteção das operações sobre ipcSemaphores
	mailObjects           map[string]advplrt.Value      // objetos tMailManager armazenados (GetMailObj/SetMailObj)
	mailObjectsMu         sync.Mutex                    // proteção das operações sobre mailObjects
	remoteMemory          map[string][]advplrt.Value    // armazenamento remoto: identificador -> array de valores (__SaveRmt/__DeleteRmt/__LoadRmt)
	globalVarsSingle      map[string]string             // variáveis globais string (PutGlbValue/GetGlbValue)
	globalVarsSingleMu    *sync.Mutex                   // proteção das operações sobre globalVarsSingle
	globalVarsMulti       map[string][]advplrt.Value    // variáveis globais múltiplas (PutGlbVars/GetGlbVars)
	globalVarsMultiMu     *sync.Mutex                   // proteção das operações sobre globalVarsMulti
	varSessions           map[string]*varSession        // sessões nomeadas de Variáveis Globais HashMap (VarSetUID/VarIsUID/...)
	varSessionsMu         *sync.Mutex                   // proteção das operações sobre varSessions
	qryPendente           *qryPendente                  // último TCGenQry no banco local, à espera do DbUseArea (qryarea_native.go)
	qryTabelas            map[string]string             // alias -> tabela de trabalho XPQ_* aberta sobre query
	varGanchos            map[string]*varGancho         // VarSetGet: memvar com bloco getter/setter
	entryArgs             []advplrt.Value               // argumentos da função de entrada (`advplc run arq -- a b`), consumidos na 1ª chamada
	entryIP               int                           // IP do CALL_FUNC da função de entrada no main
}

type ipcSemaphoreState struct {
	waiters int                  // número de threads esperando
	ch      chan []advplrt.Value // canal para passar dados de IPCGo para threads esperando
}

// varSession é uma sessão nomeada de Variáveis Globais (TDN: "Manipulação de
// variáveis globais (HashMap)"). Mantém duas tabelas de "chave" -> "valor"
// (a Tabela X com dados primários e a Tabela A com listas de valores), mais
// o controle de transações por chave (VarBeginT/VarEndT).
type varSession struct {
	x      map[string]advplrt.Value // Tabela X: chave -> valor primário (N/C/D/L)
	a      map[string]advplrt.Value // Tabela A: chave -> array de valores
	locked map[string]bool          // chaves com transação em curso (VarBeginT sem VarEndT)
}

type namedArgInfo struct {
	name     string
	argIndex int // position in the args array (0-based)
}

// DBEngine interface abstracts database operations (workarea/alias navigation, field access, locking).
// Implementations can target SQLite, in-memory tables, or Protheus native engines.
type DBEngine interface {
	SelectArea(alias string) error
	Seek(key string) (bool, error)
	Skip(count int) error
	GoTop() error
	GoBottom() error
	EOF() bool
	BOF() bool
	FieldGet(field string) (advplrt.Value, error)
	FieldPut(field string, val advplrt.Value) error
	RecLock() error
	MsUnlock() error
	RecCount() int
	RecNo() int
	Append() error
	FieldPos(field string) int
}

// UIProvider interface abstracts user interface interactions (dialogs, menus, input).
type UIProvider interface {
	MsgInfo(msg, title string)
	MsgStop(msg, title string)
	MsgAlert(msg, title string)
	MsgYesNo(msg, title string) bool
	// Menu mostra uma lista de opções e bloqueia até o usuário escolher uma.
	// Retorna o índice 1-based do item escolhido, ou 0 se nenhum (fechou
	// sem escolher). Não existe em Protheus real — capacidade própria do
	// AdvPP pra navegação entre telas em `advplc serve` (FWMenuSelect).
	Menu(items []string, title string) int
	// InputText pede um texto ao usuário e bloqueia até a resposta.
	// Retorna def se o usuário cancelar. Capacidade própria do AdvPP
	// (FWGetText), não parte da API real do Protheus. Se bIsPassword
	// for true, o campo deve ocultar caracteres digitados (asteriscos/
	// bolinhas). O terceiro argumento é opcional: chamadas de AdvPL sem
	// ele recebem .F. (comportamento idêntico ao original).
	InputText(prompt, def string, bIsPassword bool) string
}

// newLocals aloca o slot de variáveis locais de um frame já preenchido com
// advplrt.Nil (não o nil de Go): parâmetros não passados numa chamada com
// menos argumentos que o declarado, ou qualquer "Local x" sem inicializador
// explícito, ficavam com o zero-value da interface Go (nil de verdade) até
// a primeira atribuição — comparar esse slot (`x == Nil`, padrão comuníssimo
// pra parâmetro opcional) chamava um método num ponteiro nil e derrubava a
// VM (SIGSEGV em opComparison). Achado com GcSqlLit do GesCon chamado sem
// argumentos (ponto de entrada implícito escolhendo a função errada).
func newLocals(n int) []advplrt.Value {
	locals := make([]advplrt.Value, n)
	for i := range locals {
		locals[i] = advplrt.Nil
	}
	return locals
}

// NewVM creates a new AdvPL/TLPP virtual machine ready to execute bytecode.
// It initializes the execution stack, call frames, native functions, and UI/DB state.
func NewVM(bc *compiler.Bytecode, uiEnabled bool) *VM {
	v := &VM{
		bc:               bc,
		stack:            make([]advplrt.Value, 0, 256),
		frames:           make([]*CallFrame, 0, 32),
		natives:          make(map[string]*advplrt.FunctionValue),
		classes:          make(map[string]*advplrt.ClassDef),
		methodBodies:     make(map[string]interface{}),
		uiEnabled:        uiEnabled,
		mvcModels:        make(map[int]*mvc.FWFormModel),
		mvcViews:         make(map[int]*mvc.FWFormView),
		mvcBrowses:       make(map[int]*mvc.FWFormBrowse),
		mvcNextID:        1,
		fileHandles:      make(map[int]*os.File),
		nextFH:           1,
		dynEnv:           make(map[string]advplrt.Value),
		namedLocks:       make(map[string]bool),
		ipcSemaphores:    make(map[string]*ipcSemaphoreState),
		mailObjects:      make(map[string]advplrt.Value),
		remoteMemory:     make(map[string][]advplrt.Value),
		globalVarsSingle: make(map[string]string),
		globalVarsMulti:  make(map[string][]advplrt.Value),
		varSessions:      make(map[string]*varSession),
		// Ponteiros: as VMs filhas (StartJob, requisições REST) apontam
		// para os MESMOS mutexes e mapas do pai — ver compartilhaGlobais.
		globalVarsSingleMu: &sync.Mutex{},
		globalVarsMultiMu:  &sync.Mutex{},
		varSessionsMu:      &sync.Mutex{},
	}
	v.registerClasses()
	v.registerNatives()
	return v
}

// SetDBEngine registers the database engine implementation to use for workarea/field operations.
func (v *VM) SetDBEngine(engine DBEngine) {
	v.dbEngine = engine
}

// applyRDDEngine troca v.dbEngine para o engine da conexão remota ativa
// (DbConnection:Connect) quando cRDD é "TOPCONN", e devolve o engine local
// quando a RDD volta a ser local. Ver nota de design da Task 9 do plano
// multidb: troca o campo único da VM inteira, não faz roteamento por
// alias.
func (v *VM) applyRDDEngine(cRDD string) {
	if !v.localDBEngineCaptured {
		v.localDBEngine = v.dbEngine
		v.localDBEngineCaptured = true
	}
	if cRDD == "TOPCONN" {
		// A conexão da própria VM vence a "ativa" global: com várias sessões
		// no mesmo processo (advplc serve, REST), a ativa global é a da última
		// sessão que conectou — usá-la misturava empresas entre sessões.
		// Sem conexão própria a VM fica no engine local (falha fechada) —
		// nunca herda a conexão (e a empresa) de outra sessão.
		dbstate.mu.Lock()
		c, ok := dbstate.conns[v.ownConnID]
		dbstate.mu.Unlock()
		if ok && c != nil && c.remote && c.engine != nil {
			v.dbEngine = c.engine
			return
		}
	}
	v.dbEngine = v.localDBEngine
}

// tcSQLEngine devolve o engine SQL usado por TCSQLEXEC/TCSQLQUERY. Diferente de
// v.dbEngine (que segue a RDD corrente e so' muda com DBSetDriver), TCSQL* sempre
// fala com a conexao remota aberta por ESTA VM (ownConnID) quando ela existe: o
// SQL direto do AdvPL e' por definicao SQL do banco conectado. Sem conexao propria
// viva cai no engine local. Nunca usa a conexao "ativa" global (de outra sessao).
func (v *VM) tcSQLEngine() (SQLEngine, bool) {
	dbstate.mu.Lock()
	c, ok := dbstate.conns[v.ownConnID]
	dbstate.mu.Unlock()
	if ok && c != nil && c.remote && !c.closed {
		if c.sqlEng != nil {
			return c.sqlEng, true
		}
		if s, isSQL := c.engine.(SQLEngine); isSQL && s != nil {
			return s, true
		}
	}
	s, isSQL := v.dbEngine.(SQLEngine)
	return s, isSQL && s != nil
}

// cloneRemote abre uma conexão nova com a mesma configuração do engine
// remoto e (nil, false, nil) para engine local. Variável para os testes
// trocarem por um engine falso (não há Postgres na suíte unitária).
var cloneRemote = func(e DBEngine) (DBEngine, bool, error) {
	re, ok := e.(*db.RemoteSQLEngine)
	if !ok {
		return nil, false, nil
	}
	c, err := re.Clone()
	if err != nil {
		return nil, true, err
	}
	return c, true, nil
}

// newChildVM cria a VM isolada de uma requisição/job (semântica de work
// process). Com banco remoto a filha recebe conexão PRÓPRIA (cloneRemote):
// nasce no search_path padrão e nunca compartilha a do pai nem a de outra
// requisição concorrente. O func() devolvido fecha as conexões da filha —
// chamar sempre ao terminar.
// SetEntryArgs passa argumentos (texto) para a função de entrada do
// programa — a que o compilador chama sem argumentos no fim do main
// (CALL_FUNC, POP, HALT). Erro se o fonte não tem função de entrada (corpo
// de script).
func (v *VM) SetEntryArgs(args []string) error {
	code := v.bc.Code
	h := v.bc.MainOffset
	for h < len(code) && code[h].Op != compiler.OP_HALT {
		h++
	}
	if h < 2 || h >= len(code) || code[h-2].Op != compiler.OP_CALL_FUNC || code[h-2].Arg2 != 0 || code[h-1].Op != compiler.OP_POP {
		return fmt.Errorf("argumentos exigem um fonte com função de entrada (User Function)")
	}
	v.entryIP = h - 2
	v.entryArgs = make([]advplrt.Value, len(args))
	for i, a := range args {
		v.entryArgs[i] = advplrt.NewString(a)
	}
	return nil
}

// compartilhaGlobais faz a filha usar as variáveis globais do pai
// (PutGlbValue/PutGlbVars/VarSetUID): no xBase elas existem justamente para
// trocar dados entre threads do mesmo servidor.
func (v *VM) compartilhaGlobais(job *VM) {
	job.globalVarsSingle, job.globalVarsSingleMu = v.globalVarsSingle, v.globalVarsSingleMu
	job.globalVarsMulti, job.globalVarsMultiMu = v.globalVarsMulti, v.globalVarsMultiMu
	job.varSessions, job.varSessionsMu = v.varSessions, v.varSessionsMu
}

func (v *VM) newChildVM() (*VM, func(), error) {
	v.bcOwned.Store(false) // a filha passa a compartilhar v.bc
	job := NewVM(v.bc, false)
	v.compartilhaGlobais(job)
	job.dbFactory = v.dbFactory
	job.dbGenStateFor().defaultRDD = v.dbGenStateFor().defaultRDD
	clone, remote, err := cloneRemote(v.dbEngine)
	if err != nil {
		return nil, func() {}, err
	}
	if remote {
		job.registerOwnedConn(clone, "", "", 0)
		job.dbEngine = clone
	} else if v.dbFactory != nil {
		job.dbEngine = v.dbFactory()
		// Engine local criado para esta filha: fecha no releaseChild — sem
		// isso cada requisição REST/job vazava um handle de arquivo (no
		// Windows isso trava o TempDir do teste). Se a fábrica devolveu o
		// MESMO engine do pai (padrão dos testes), é compartilhado — não
		// fecha.
		if job.dbEngine != nil && job.dbEngine != v.dbEngine {
			job.ownedLocalEngine = job.dbEngine
		}
	}
	return job, job.releaseChild, nil
}

// newChildVMShared cria a VM de uma avaliação SÍNCRONA (EVAL/AEVAL/ações de
// MSDIALOG): mesma goroutine do pai, sem concorrência, então reaproveita o
// engine e a conexão do pai em vez de abrir uma conexão por avaliação.
func (v *VM) newChildVMShared() (*VM, func()) {
	v.bcOwned.Store(false) // a filha passa a compartilhar v.bc
	job := NewVM(v.bc, false)
	v.compartilhaGlobais(job)
	job.dbFactory = v.dbFactory
	job.dbGenStateFor().defaultRDD = v.dbGenStateFor().defaultRDD
	job.dbEngine = v.dbEngine
	job.ownConnID = v.ownConnID // usa, mas não é dona: done não fecha
	return job, job.releaseChild
}

// CloseDBEngine fecha o engine desta VM quando ele implementa Close()
// (ex.: SQLiteEngine) e o zera. Uso: VM de registro REST descartada após
// RegisterRestRoutes — os filhos abrem conexão própria via dbFactory, e
// sem isto cada recompilação do --watch vazava um handle de arquivo.
// Não usar em VM cujo dbEngine é conexão remota compartilhável (essas são
// fechadas por CloseOwnedConnections).
func (v *VM) CloseDBEngine() {
	if eng := v.dbEngine; eng != nil {
		if c, ok := eng.(interface{ Close() error }); ok {
			_ = c.Close()
		}
	}
	v.dbEngine = nil
	v.localDBEngine = nil
	v.localDBEngineCaptured = false
}

// releaseChild fecha as conexões da filha e solta o estado DB* dela do
// mapa global dbGenStates (senão cada requisição/job ficava na memória).
func (v *VM) releaseChild() {
	v.CloseOwnedConnections()
	if eng := v.ownedLocalEngine; eng != nil {
		v.ownedLocalEngine = nil
		if c, ok := eng.(interface{ Close() error }); ok {
			_ = c.Close()
		}
	}
	dbGenStatesMu.Lock()
	delete(dbGenStates, v)
	dbGenStatesMu.Unlock()
}

// registerOwnedConn registra uma conexão remota aberta POR ESTA VM: ela
// passa a ser a conexão TOPCONN desta VM (ver applyRDDEngine) e é fechada
// em CloseOwnedConnections.
func (v *VM) registerOwnedConn(engine DBEngine, driver, host string, port int) int {
	sqlEng, _ := engine.(SQLEngine)
	dbstate.mu.Lock()
	id := dbstate.nextID
	dbstate.nextID++
	dbstate.conns[id] = &dbstateConn{id: id, driver: driver, server: host, port: port, engine: engine, sqlEng: sqlEng, remote: true}
	dbstate.active = id
	dbstate.mu.Unlock()
	v.ownConnID = id
	v.ownedConns = append(v.ownedConns, id)
	return id
}

// CloseOwnedConnections fecha as conexões abertas por esta VM — chamada ao
// fim de cada sessão do advplc serve e de cada VM-filha (REST/jobs).
func (v *VM) CloseOwnedConnections() {
	dbstate.mu.Lock()
	for _, id := range v.ownedConns {
		if c, ok := dbstate.conns[id]; ok {
			dbaccessCloseConnLocked(c)
			delete(dbstate.conns, id)
			if dbstate.active == id {
				dbstate.active = -1
			}
		}
	}
	dbstate.mu.Unlock()
	v.ownedConns = nil
	v.ownConnID = 0
	releaseNameLocksOf(v) // LockByName sem UnLockByName sai com a execução, como no Protheus
}

// SetDBFactory registra como abrir uma nova conexão de banco. Cada job
// disparado via StartJob() recebe seu próprio engine (o SQLite em WAL
// suporta leitores concorrentes), evitando corrida no engine principal.
func (v *VM) SetDBFactory(factory func() DBEngine) {
	v.dbFactory = factory
	if v.dbEngine == nil && factory != nil {
		v.dbEngine = factory()
	}
}

func (v *VM) SetUIProvider(provider UIProvider) {
	v.uiProvider = provider
}

// SetSourceDir informa o diretório do fonte que originou o bytecode —
// o FwCallApp procura o app PO-UI primeiro nele.
func (v *VM) SetSourceDir(dir string) {
	v.sourceDir = dir
}

// globais: os globais do arquivo (frame principal de Run). Sem Run ainda
// aloca o slice sob demanda — OP_LOAD/STORE_GLOBAL precisam de um lugar
// consistente para ler/escrever os Static de arquivo em VMs usadas só via
// RunFunction/invokeMethodFrame (filhas de requisição REST). O índice é
// sempre o slot global, nunca o de uma variável local de mesmo índice.
func (v *VM) globais() []advplrt.Value {
	if v.globals == nil && v.bc != nil {
		v.globals = make([]advplrt.Value, v.bc.NumGlobals)
		// Slots nascem Nil, não nil-interface: LOAD_GLOBAL empurra o valor
		// cru do slice e um nil aqui corromperia a pilha (RunFunction
		// devolvia nil em vez de advplrt.Nil).
		for i := range v.globals {
			v.globals[i] = advplrt.Nil
		}
	}
	return v.globals
}

// runProjectStatics executa o "main" de um projeto (CompileProject) uma
// única vez: inicializadores dos Static de arquivo + OP_HALT. Só é chamado
// por runLoop quando v.globals ainda é nil — Run() nunca chega aqui porque
// já preencheu v.globals com os locais do frame principal. O frame main é
// descartado ao final; v.current e a pilha de frames do chamador são
// restaurados.
func (v *VM) runProjectStatics() error {
	v.globals = v.globais()
	framesLen := len(v.frames)
	prev := v.current
	v.frames = append(v.frames, &CallFrame{
		FuncName:  "main",
		Code:      v.bc.Code,
		IP:        v.bc.MainOffset,
		Locals:    v.globals,
		StackBase: 0,
	})
	v.current = v.frames[len(v.frames)-1]
	_, err := v.runLoop()
	// handleCatch pode ter desenrolado frames do chamador num erro dentro
	// do init — trunca só se ainda houver frames demais (nunca panic).
	if len(v.frames) > framesLen {
		v.frames = v.frames[:framesLen]
	}
	v.current = prev
	v.stack = v.stack[:0]
	return err
}

// SetOutputWriter espelha a saída de console (ConOut etc.) para um writer
// adicional — usado pelo modo web (advplc serve) para transmitir ao browser.
func (v *VM) SetOutputWriter(w io.Writer) {
	v.outWriter = w
}

func (v *VM) writeOut(line string) {
	if v.outWriter != nil {
		fmt.Fprintln(v.outWriter, line)
	}
}

func (v *VM) GetOutput() string {
	return v.output.String()
}

func (v *VM) registerClasses() {
	for name, cls := range v.bc.Classes {
		cd := &advplrt.ClassDef{
			Name:       name,
			Parent:     cls.Parent,
			Properties: cls.Properties,
			Methods:    make(map[string]*advplrt.MethodDef),
		}
		for mname, minfo := range cls.Methods {
			cd.Methods[mname] = &advplrt.MethodDef{
				Name:      mname,
				ClassName: name,
				Params:    convertParams(minfo.ParamNames),
			}
		}
		v.classes[name] = cd
	}

	// Register built-in ErrorClass
	v.classes["ERRORCLASS"] = &advplrt.ClassDef{
		Name:       "ErrorClass",
		Properties: map[string]string{"description": "character", "genCode": "numeric"},
		Methods: map[string]*advplrt.MethodDef{
			"NEW": {Name: "NEW", ClassName: "ErrorClass"},
		},
	}

	// Register MVC classes as built-in classes
	v.classes["FWFORMMODEL"] = &advplrt.ClassDef{
		Name:       "FWFormModel",
		Properties: map[string]string{"name": "character", "_modelId": "numeric"},
		Methods: map[string]*advplrt.MethodDef{
			"NEW": {Name: "NEW", ClassName: "FWFormModel"},
		},
	}

	v.classes["FWFORMVIEW"] = &advplrt.ClassDef{
		Name:       "FWFormView",
		Properties: map[string]string{"name": "character", "_viewId": "numeric"},
		Methods: map[string]*advplrt.MethodDef{
			"NEW": {Name: "NEW", ClassName: "FWFormView"},
		},
	}

	v.classes["FWFORMBROWSE"] = &advplrt.ClassDef{
		Name:       "FWFormBrowse",
		Properties: map[string]string{"name": "character", "_browseId": "numeric"},
		Methods: map[string]*advplrt.MethodDef{
			"NEW": {Name: "NEW", ClassName: "FWFormBrowse"},
		},
	}
}

func convertParams(names []string) []*advplrt.ParamDef {
	params := make([]*advplrt.ParamDef, len(names))
	for i, n := range names {
		params[i] = &advplrt.ParamDef{Name: n}
	}
	return params
}

func (v *VM) push(val advplrt.Value) error {
	if len(v.stack) >= MaxStackSize {
		err := fmt.Errorf("stack overflow: maximum stack size (%d) exceeded", MaxStackSize)
		// Marca a falha para o runLoop abortar, já que quase todos os
		// chamadores de push ignoram este retorno.
		if v.fault == nil {
			v.fault = err
		}
		return err
	}
	v.stack = append(v.stack, val)
	return nil
}

func (v *VM) pushFrame(frame *CallFrame) error {
	if len(v.frames) >= MaxCallFrames {
		return fmt.Errorf("call stack overflow: maximum call frames (%d) exceeded", MaxCallFrames)
	}
	v.frames = append(v.frames, frame)
	v.current = frame
	return nil
}

func (v *VM) pop() advplrt.Value {
	if len(v.stack) == 0 {
		return advplrt.Nil
	}
	val := v.stack[len(v.stack)-1]
	v.stack = v.stack[:len(v.stack)-1]
	return val
}

func (v *VM) peek() advplrt.Value {
	if len(v.stack) == 0 {
		return advplrt.Nil
	}
	return v.stack[len(v.stack)-1]
}

func (v *VM) Run() (advplrt.Value, error) {
	// Se algum ConKey colocou o terminal em raw mode, restaura ao sair —
	// sem isto um CLI interativo ficaria preso em raw mode após o programa.
	defer v.restoreConKey()
	// Create main frame
	if debugVM {
		fmt.Fprintf(os.Stderr, "[VM] Run() starting: MainOffset=%d, CodeLen=%d\n", v.bc.MainOffset, len(v.bc.Code))
	}
	frame := &CallFrame{
		FuncName:  "main",
		Code:      v.bc.Code,
		IP:        v.bc.MainOffset,
		Locals:    newLocals(v.bc.NumGlobals),
		StackBase: 0,
	}
	v.frames = append(v.frames, frame)
	v.current = frame
	// Os globais do arquivo (Static de nível do arquivo, variáveis do corpo)
	// são os locais do frame principal; funções acessam pelo mesmo slice.
	v.globals = frame.Locals
	if debugVM {
		fmt.Fprintf(os.Stderr, "[VM] Run() frame created, about to runLoop()\n")
	}

	result, err := v.runLoop()
	if debugVM {
		fmt.Fprintf(os.Stderr, "[VM] Run() runLoop() returned: result=%v, err=%v\n", result, err)
	}
	v.dropWorkTables()
	for len(v.sx8) > 0 { // GetSXENum sem Confirm/Rollback: libera a reserva
		if serr := v.endSX8(false); serr != nil && err == nil {
			err = serr
		}
	}

	// Espera jobs em background (StartJob lWait=.F.) antes de encerrar —
	// num processo CLI, sair da main mataria os jobs silenciosamente. Se a
	// main FALHOU, não espera: um job infinito prenderia o processo vivo e
	// calado (ex.: WSRestServer:Serve com a porta ocupada); o erro sobe e o
	// processo sai com código ≠ 0, levando os jobs junto.
	if err == nil {
		v.jobs.Wait()
	}

	return result, err
}

// RunFunction executa uma função específica do bytecode (busca
// case-insensitive) num VM já inicializado. Usada por StartJob.
func (v *VM) RunFunction(name string, args []advplrt.Value) (advplrt.Value, error) {
	var info *compiler.FunctionInfo
	k, ok := v.bc.ResolveFunc(name)
	if ok {
		info = v.bc.Functions[k]
	}
	if !ok {
		return advplrt.Nil, fmt.Errorf("function %s not found", name)
	}

	locals := newLocals(info.NumLocals)
	for i := 0; i < len(args) && i < info.NumParams; i++ {
		locals[i] = args[i]
	}
	frame := &CallFrame{
		FuncName:  name,
		Code:      v.bc.Code,
		IP:        info.Offset,
		Locals:    locals,
		StackBase: len(v.stack),
		ArgCount:  len(args),
	}
	v.frames = append(v.frames, frame)
	v.current = frame

	// RunFunction também é usada para blocos internos (codeblocks etc.):
	// só restaura o raw mode do ConKey quando esta era a última frame —
	// restaurar no meio da execução reverteria o terminal para canonical
	// e quebraria o próximo ConKey.
	defer func() {
		if len(v.frames) == 0 {
			v.restoreConKey()
		}
	}()

	return v.runLoop()
}

// StartJob dispara a execução de uma função em um VM isolado (memória
// própria, como um work process do Protheus). Com wait=true o chamador
// bloqueia até o término; com wait=false roda em goroutine e o Run()
// principal espera a conclusão antes de encerrar o processo.
// Enforces MaxConcurrentJobs limit to prevent goroutine exhaustion (CWE-400).
// StartJob executes a function asynchronously or synchronously based on wait flag.
// Implements goroutine limit (MaxConcurrentJobs) to prevent resource exhaustion (CWE-362, CWE-400).
// For async jobs: increments counter before spawning, decrements in defer to ensure cleanup.
// Thread-safe via atomic operations to prevent goroutine leaks.
// functionExists verifica se uma função (nativa ou do bytecode) está
// disponível no VM atual. Usada por natives que disparam jobs assíncronos
// para validar o alvo antes de enfileirar (o erro de um job async não
// retornaria ao chamador).
func (v *VM) functionExists(name string) bool {
	if _, ok := v.bc.Functions[name]; ok {
		return true
	}
	_, ok := v.natives[strings.ToUpper(name)]
	return ok
}

func (v *VM) StartJob(funcName string, wait bool, args []advplrt.Value) error {
	if wait {
		// Synchronous execution: no goroutine spawning
		job, done, err := v.newChildVM()
		if err != nil {
			return err
		}
		defer done()
		_, err = job.RunFunction(funcName, args)
		return err
	}

	// Asynchronous execution: check limit BEFORE creating VM to prevent resource leaks
	// (CWE-400: Uncontrolled Resource Consumption)
	currentCount := atomic.LoadInt32(&activeJobsCount)
	if currentCount >= int32(MaxConcurrentJobs) {
		return fmt.Errorf("max concurrent jobs exceeded (%d)", MaxConcurrentJobs)
	}

	// Try to increment counter; if it would exceed limit after increment, fail immediately
	// (prevents race where multiple goroutines all see the same stale count)
	newCount := atomic.AddInt32(&activeJobsCount, 1)
	if newCount > int32(MaxConcurrentJobs) {
		atomic.AddInt32(&activeJobsCount, -1) // Undo the increment
		return fmt.Errorf("max concurrent jobs exceeded (%d)", MaxConcurrentJobs)
	}

	// Now safe to create VM and spawn goroutine
	job, done, err := v.newChildVM()
	if err != nil {
		atomic.AddInt32(&activeJobsCount, -1)
		return err
	}

	v.jobs.Add(1)
	go func() {
		defer v.jobs.Done()
		defer atomic.AddInt32(&activeJobsCount, -1) // Always decrement on exit
		defer done()
		if _, err := job.RunFunction(funcName, args); err != nil {
			fmt.Printf("StartJob(%s) error: %v\n", funcName, err)
		}
	}()
	return nil
}

func (v *VM) runLoop() (advplrt.Value, error) {
	// CompileProject: o "main" contém só os inicializadores dos Static de
	// arquivo + HALT. VMs que entram direto por RunFunction/runLoop (filhas
	// de requisição REST, jobs) nunca passam por Run(), então executam esse
	// trecho uma vez antes do primeiro frame — sem isto OP_LOAD/STORE_GLOBAL
	// leriam Nil e descartariam escritas (singletons `static __instance`).
	// Em Run() v.globals já foi preenchido com os locais do frame main,
	// então a condição não dispara e o main roda uma única vez como sempre.
	if v.globals == nil && v.bc != nil && v.bc.ProjectStatics && len(v.stack) == 0 {
		if err := v.runProjectStatics(); err != nil {
			return advplrt.Nil, err
		}
	}
	for {
		// v.current fica nil quando o último frame retorna (RunFunction)
		if v.current == nil || v.current.IP >= len(v.current.Code) {
			break
		}

		instr := v.current.Code[v.current.IP]
		v.current.IP++

		if v.debugger != nil {
			v.debugger.checkBreak(v, instr)
		}

		if err := v.execute(instr); err != nil {
			// Check try/catch
			if advErr, ok := err.(*advplrt.ErrorValue); ok {
				if v.handleCatch(advErr) {
					continue
				}
				// o próprio erro (mesmo texto): quem chamou — uma macro, por
				// exemplo — ainda pode capturá-lo
				return advplrt.Nil, advErr
			}
			return advplrt.Nil, err
		}

		// Falha fatal do motor (estouro de pilha) sinalizada por push:
		// aborta em vez de continuar sobre uma pilha corrompida. Não passa
		// por handleCatch de propósito — não é erro de aplicação.
		if v.fault != nil {
			return advplrt.Nil, v.fault
		}

		// Check for HALT
		if instr.Op == compiler.OP_HALT {
			break
		}
	}

	if len(v.stack) > 0 {
		return v.pop(), nil
	}
	return advplrt.Nil, nil
}

// handleCatch procura um Try/Catch ativo a partir do frame corrente,
// desenrolando (descartando) frames sem Try/Catch pendente até encontrar um
// que capture o erro, ou até esvaziar a pilha de frames. Cada frame
// descartado nesse desenrolamento tem seus bindings dinâmicos
// (Private/Public) restaurados via restoreDynFrame antes de ser removido,
// para que um Throw dentro de uma chamada aninhada capturado por um
// Try/Catch do chamador não deixe o dynEnv corrompido.
// catchAbove: num laço síncrono (bloco, PE, evento chamados de Go), o erro
// só é capturado por um Try/Catch de frame acima de baseDepth — o
// handleCatch, sem limite, desenrolaria frames do chamador Go.
func (v *VM) catchAbove(err error, baseDepth int) bool {
	advErr, ok := err.(*advplrt.ErrorValue)
	if !ok {
		return false
	}
	for i := len(v.frames) - 1; i >= baseDepth; i-- {
		if len(v.frames[i].TryCatches) > 0 {
			return v.handleCatch(advErr)
		}
	}
	return false
}

func (v *VM) handleCatch(errVal *advplrt.ErrorValue) bool {
	errVal = v.passaErrorBlock(errVal)
	var caught advplrt.Value = errVal
	if errVal.IsBreak {
		caught = errVal.Payload
		if caught == nil {
			caught = advplrt.Nil
		}
	}
	for len(v.frames) > 0 {
		frame := v.frames[len(v.frames)-1]
		if len(frame.TryCatches) > 0 {
			i := len(frame.TryCatches) - 1
			tc := frame.TryCatches[i]
			frame.TryCatches = frame.TryCatches[:i]
			if len(v.stack) > tc.StackBase {
				v.stack = v.stack[:tc.StackBase]
			}
			if tc.CatchVarIdx >= 0 && tc.CatchVarIdx < len(frame.Locals) {
				frame.Locals[tc.CatchVarIdx] = caught
			}
			frame.IP = tc.CatchIP
			v.current = frame
			if err := v.tranUnwind(len(v.frames), i); err != nil { // Begin Transaction abandonados pelo erro
				errVal.Description += " (rollback falhou: " + err.Error() + ")"
			}
			return true
		}
		// Este frame não tem Try/Catch ativo: descarta e sobe para o
		// chamador, restaurando os bindings dinâmicos declarados nele.
		v.restoreDynFrame(frame)
		v.frames = v.frames[:len(v.frames)-1]
		if len(v.stack) > frame.StackBase {
			v.stack = v.stack[:frame.StackBase]
		}
	}
	v.current = nil
	// só os blocos desta pilha: numa macro isolada, os de fora ficam para
	// o chamador, que recebe o erro
	if err := v.tranUnwind(0, 1<<30); err != nil {
		errVal.Description += " (rollback falhou: " + err.Error() + ")"
	}
	return false
}

func (v *VM) getLocalIndex(name string) int {
	// In bytecode VM, locals are indexed by position
	// We need to find the index from function info
	if fn, ok := v.bc.Functions[v.current.FuncName]; ok {
		for i, p := range fn.ParamNames {
			if strings.EqualFold(p, name) {
				return i
			}
		}
	}
	return -1
}

func (v *VM) execute(instr compiler.Instruction) error {
	switch instr.Op {
	case compiler.OP_NIL:
		v.push(advplrt.Nil)
	case compiler.OP_TRUE:
		v.push(advplrt.True)
	case compiler.OP_FALSE:
		v.push(advplrt.False)
	case compiler.OP_NUMBER:
		if instr.Arg < len(v.bc.Constants) {
			c := v.bc.Constants[instr.Arg]
			v.push(advplrt.NewNumber(c.Num))
		}
	case compiler.OP_STRING:
		if instr.Arg < len(v.bc.Constants) {
			c := v.bc.Constants[instr.Arg]
			v.push(advplrt.NewString(c.Str))
		}
	case compiler.OP_DATE:
		if instr.Arg < len(v.bc.Constants) {
			c := v.bc.Constants[instr.Arg]
			v.push(advplrt.NewDate(time.Unix(int64(c.Num), 0)))
		} else {
			v.push(advplrt.NewDate(timeZero()))
		}
	case compiler.OP_LOAD_LOCAL:
		if instr.Arg < len(v.current.Locals) {
			v.push(advplrt.Deref(v.current.Locals[instr.Arg]))
		} else {
			v.push(advplrt.Nil)
		}
	case compiler.OP_STORE_LOCAL:
		val := v.pop()
		if instr.Arg < len(v.current.Locals) {
			if r, ok := v.current.Locals[instr.Arg].(*advplrt.RefValue); ok {
				r.Set(val) // parâmetro recebido por referência: grava no chamador
			} else {
				v.current.Locals[instr.Arg] = val
			}
		}
	case compiler.OP_REF_LOCAL:
		if instr.Arg < len(v.current.Locals) {
			v.push(advplrt.RefTo(&v.current.Locals[instr.Arg]))
		} else {
			v.push(advplrt.Nil)
		}
	case compiler.OP_REF_GLOBAL:
		idx := instr.Arg
		if idx < len(v.globais()) {
			if r, ok := v.globais()[idx].(*advplrt.RefValue); ok {
				v.push(r)
			} else {
				v.push(&advplrt.RefValue{
					Get: func() advplrt.Value { return v.globais()[idx] },
					Set: func(x advplrt.Value) { v.globais()[idx] = x },
				})
			}
		} else {
			v.push(advplrt.Nil)
		}
	case compiler.OP_REF_DYN:
		name := instr.Str
		if r, ok := v.dynEnv[name].(*advplrt.RefValue); ok {
			v.push(r)
		} else {
			v.push(&advplrt.RefValue{
				Get: func() advplrt.Value {
					if x, ok := v.dynEnv[name]; ok {
						return x
					}
					return advplrt.Nil
				},
				Set: func(x advplrt.Value) { v.dynEnv[name] = x },
			})
		}
	case compiler.OP_REF_UPVAL:
		if cb, ok := v.blockSelf().(*advplrt.CodeBlockValue); ok && instr.Arg < len(cb.Upvalues) && cb.Upvalues[instr.Arg] != nil {
			v.push(advplrt.RefTo(cb.Upvalues[instr.Arg]))
		} else {
			v.push(advplrt.Nil)
		}
	case compiler.OP_LOAD_GLOBAL:
		g := v.globais()
		if instr.Arg < len(g) {
			v.push(g[instr.Arg])
		} else {
			v.push(advplrt.Nil)
		}
	case compiler.OP_STORE_GLOBAL:
		val := v.pop()
		if g := v.globais(); instr.Arg < len(g) {
			g[instr.Arg] = val
		}
	case compiler.OP_LOAD_SELF:
		v.push(v.current.Self)
	case compiler.OP_STORE_SELF:
		v.current.Self = v.pop()
	case compiler.OP_POP:
		v.pop()
	case compiler.OP_DUP:
		v.push(v.peek())
	case compiler.OP_ADDP, compiler.OP_SUBP, compiler.OP_MULP, compiler.OP_DIVP, compiler.OP_MODP, compiler.OP_POWP:
		return v.opArit(instr.Op, instr.Arg == 1)
	case compiler.OP_ADD:
		return v.opAdd()
	case compiler.OP_SUB:
		// data - n = data; data - data = dias (pelo ToFloat da data)
		if n := len(v.stack); n >= 2 {
			if ld, ok := v.stack[n-2].(*advplrt.DateValue); ok {
				if _, ok := v.stack[n-1].(*advplrt.DateValue); !ok {
					dias := advplrt.ToFloat(v.pop())
					v.pop()
					v.push(advplrt.NewDate(advplrt.DateAddDays(ld.Val, -dias)))
					return nil
				}
			}
		}
		return v.opBinary(func(a, b float64) float64 { return a - b }, "OPERATOR_SUB")
	case compiler.OP_MUL:
		return v.opBinary(func(a, b float64) float64 { return a * b }, "OPERATOR_MULT")
	case compiler.OP_DIV:
		// Division with zero-divisor check (CWE-369: divide by zero)
		return v.opDivide()
	case compiler.OP_MOD:
		// Modulo with zero-divisor check (CWE-369: modulo by zero)
		return v.opModulo()
	case compiler.OP_POW:
		return v.opBinary(math.Pow, "")
	case compiler.OP_NEG:
		val := v.pop()
		v.push(advplrt.NewNumber(-advplrt.ToFloat(val)))
	case compiler.OP_EQ:
		return v.opComparison(func(a, b advplrt.Value) bool { return a.Equals(b) }, "OPERATOR_COMPARE")
	case compiler.OP_NEQ:
		return v.opComparison(func(a, b advplrt.Value) bool { return !a.Equals(b) }, "")
	case compiler.OP_LT:
		return v.opComparison(func(a, b advplrt.Value) bool { return relCmp(a, b) < 0 }, "")
	case compiler.OP_GT:
		return v.opComparison(func(a, b advplrt.Value) bool { return relCmp(a, b) > 0 }, "")
	case compiler.OP_LTE:
		return v.opComparison(func(a, b advplrt.Value) bool { return relCmp(a, b) <= 0 }, "")
	case compiler.OP_GTE:
		return v.opComparison(func(a, b advplrt.Value) bool { return relCmp(a, b) >= 0 }, "")
	case compiler.OP_FORLOOP_CMP:
		step := advplrt.ToFloat(v.pop())
		end := advplrt.ToFloat(v.pop())
		vv := advplrt.ToFloat(v.pop())
		var cont bool
		if step >= 0 {
			cont = vv <= end
		} else {
			cont = vv >= end
		}
		v.push(advplrt.NewBool(cont))
	case compiler.OP_AND:
		return v.opLogic(true)
	case compiler.OP_OR:
		return v.opLogic(false)
	case compiler.OP_NOT:
		val := v.pop()
		v.push(advplrt.NewBool(!val.IsTruthy()))
	case compiler.OP_DOLLAR:
		return v.opDollar()
	case compiler.OP_CONCAT:
		return v.opConcat()
	case compiler.OP_NEW_ARRAY:
		count := instr.Arg
		elems := make([]advplrt.Value, count)
		for i := count - 1; i >= 0; i-- {
			elems[i] = v.pop()
		}
		v.push(advplrt.NewArray(elems))
	case compiler.OP_ARRAY_GET:
		idx := v.pop()
		arr := v.pop()
		if a, ok := arr.(*advplrt.ArrayValue); ok {
			// Guard: nil array check (CWE-476: null pointer dereference)
			if a == nil {
				v.push(advplrt.Nil)
				break
			}
			if advplrt.IsNil(idx) {
				// Medido no Protheus: subscrito NIL (inclusive o vazio de a[][2]).
				return &advplrt.ErrorValue{Description: "type mismatch in array subscriptor - expected N->U", GenCode: 33, Severity: "ERROR", ClassName: "ErrorClass"}
			}
			i := int(advplrt.ToFloat(idx))
			// Bounds checking: arrays are 1-based in AdvPL
			// Negative index, zero, or out-of-bounds returns nil
			if i >= 1 && i <= len(a.Elements) {
				v.push(a.Elements[i-1])
			} else {
				// Out-of-bounds or negative index: return nil (graceful, no crash)
				v.push(advplrt.Nil)
			}
		} else if o, ok := arr.(*advplrt.ObjectValue); ok {
			// Chave de bracket em JsonObject/hash: case-sensitive (semantica JSON).
			if s, ok := idx.(*advplrt.StringValue); ok {
				if val, exists := o.Props[s.Val]; exists {
					v.push(val)
				} else {
					v.push(advplrt.Nil)
				}
			} else {
				v.push(advplrt.Nil)
			}
		} else {
			v.push(advplrt.Nil)
		}
	case compiler.OP_ARRAY_SET:
		idx := v.pop()
		arr := v.pop()
		val := v.pop()
		if a, ok := arr.(*advplrt.ArrayValue); ok {
			// Guard: nil array check (CWE-476: null pointer dereference)
			if a == nil {
				break
			}
			i := int(advplrt.ToFloat(idx))
			// Bounds checking: only set if index is valid (1-based, within bounds)
			// Negative index or out-of-bounds: silently ignore (graceful, no crash)
			if i >= 1 && i <= len(a.Elements) {
				a.Elements[i-1] = val
			}
			// Note: AdvPL arrays don't auto-extend via bracket assignment;
			// use aSize() or aAdd() to resize.
		} else if o, ok := arr.(*advplrt.ObjectValue); ok {
			// Chave de bracket em JsonObject/hash: case-sensitive (semantica JSON).
			if s, ok := idx.(*advplrt.StringValue); ok {
				o.SetProp(s.Val, val)
			}
		}
	case compiler.OP_ARRAY_LEN:
		val := v.pop()
		if a, ok := val.(*advplrt.ArrayValue); ok {
			v.push(advplrt.NewNumber(float64(len(a.Elements))))
		} else if s, ok := val.(*advplrt.StringValue); ok {
			v.push(advplrt.NewNumber(float64(len(s.Val))))
		} else {
			v.push(advplrt.NewNumber(0))
		}
	case compiler.OP_NEW_OBJECT:
		count := instr.Arg
		obj := advplrt.NewObject("json", nil)
		for i := 0; i < count; i++ {
			val := v.pop()
			key := v.pop()
			// Chave como escrita: o JSON (resposta REST, ToJson) precisa da
			// caixa original e os colchetes diferenciam maiúsculas.
			if s, ok := key.(*advplrt.StringValue); ok {
				obj.SetProp(s.Val, val)
			}
		}
		v.push(obj)
	case compiler.OP_GET_PROP:
		propName := instr.Str
		obj := v.pop()
		if o, ok := obj.(*advplrt.ObjectValue); ok {
			if val, exists := o.Props[chaveProp(o, propName)]; exists {
				v.push(val)
			} else if err := v.propInexistente(o, propName); err != nil {
				return err
			} else {
				v.push(advplrt.Nil)
			}
		} else if e, ok := obj.(*advplrt.ErrorValue); ok {
			switch strings.ToUpper(propName) {
			case "DESCRIPTION":
				v.push(advplrt.NewString(e.Description))
			case "GENCODE":
				v.push(advplrt.NewNumber(float64(e.GenCode)))
			case "SUBCODE":
				v.push(advplrt.NewNumber(float64(e.SubCode)))
			case "SEVERITY":
				v.push(advplrt.NewString(e.Severity))
			default:
				v.push(advplrt.Nil)
			}
		} else {
			v.push(advplrt.Nil)
		}
	case compiler.OP_SET_PROP:
		propName := instr.Str
		obj := v.pop()
		val := v.pop()
		if o, ok := obj.(*advplrt.ObjectValue); ok {
			k := chaveProp(o, propName)
			if _, exists := o.Props[k]; !exists {
				if err := v.propInexistente(o, propName); err != nil {
					return err
				}
			}
			o.SetProp(k, val)
		} else if e, ok := obj.(*advplrt.ErrorValue); ok {
			switch strings.ToUpper(propName) {
			case "DESCRIPTION":
				e.Description = advplrt.ToString(val)
			case "GENCODE":
				e.GenCode = int(advplrt.ToFloat(val))
			case "SUBCODE":
				e.SubCode = int(advplrt.ToFloat(val))
			case "SEVERITY":
				e.Severity = advplrt.ToString(val)
			}
		}
	case compiler.OP_NEW_INSTANCE:
		className := instr.Str
		argCount := instr.Arg2
		args := make([]advplrt.Value, argCount)
		for i := argCount - 1; i >= 0; i-- {
			args[i] = v.pop()
		}
		v.namedArgs = v.namedArgs[:0]
		v.argCounter = 0
		return v.newInstance(className, args)
	case compiler.OP_CALL_FUNC:
		if v.entryArgs != nil && len(v.frames) == 1 && v.current.IP-1 == v.entryIP {
			args := v.entryArgs
			v.entryArgs = nil
			for _, a := range args {
				v.push(a)
			}
			return v.callFunc(instr.Str, len(args))
		}
		return v.callFunc(instr.Str, instr.Arg2)
	case compiler.OP_CALL_NATIVE:
		return v.callNative(instr.Str, instr.Arg2)
	case compiler.OP_CALL_METHOD:
		return v.callMethod(instr.Str, instr.Arg2)
	case compiler.OP_CALL_SUPER:
		return v.callSuper(instr.Str, instr.Arg2)
	case compiler.OP_RETURN:
		return v.doReturn(advplrt.Nil)
	case compiler.OP_RETURN_VALUE:
		val := v.pop()
		return v.doReturn(val)
	case compiler.OP_JUMP:
		v.current.IP = instr.Arg
	case compiler.OP_JUMP_IF_FALSE:
		val := v.pop()
		if !val.IsTruthy() {
			v.current.IP = instr.Arg
		}
	case compiler.OP_JUMP_IF_TRUE:
		val := v.pop()
		if val.IsTruthy() {
			v.current.IP = instr.Arg
		}
	case compiler.OP_TRY_BEGIN:
		v.current.TryDepth++
		tc := &TryCatch{
			CatchIP:     instr.Arg,
			StackBase:   len(v.stack),
			CatchVarIdx: -1,
		}
		if instr.Arg2 >= 0 && instr.Str != "" {
			tc.CatchVar = instr.Str
			tc.CatchVarIdx = instr.Arg2
		}
		v.current.TryCatches = append(v.current.TryCatches, tc)
	case compiler.OP_TRY_END:
		if len(v.current.TryCatches) > 0 {
			v.current.TryCatches = v.current.TryCatches[:len(v.current.TryCatches)-1]
		}
		v.current.TryDepth--
	case compiler.OP_THROW:
		val := v.pop()
		if instr.Str == "break" {
			// Break(x) leva x ao Recover Using (medido no Protheus)
			e := advplrt.NewError(advplrt.ToString(val))
			if ev, ok := val.(*advplrt.ErrorValue); ok {
				e.Description = ev.Description
			}
			e.Payload, e.IsBreak = val, true
			return e
		}
		if errVal, ok := val.(*advplrt.ErrorValue); ok {
			return errVal
		}
		// Check if it's an ErrorClass object
		if obj, ok := val.(*advplrt.ObjectValue); ok && strings.EqualFold(obj.ClassName, "ErrorClass") {
			desc := ""
			if d, ok := obj.Props["DESCRIPTION"]; ok {
				desc = advplrt.ToString(d)
			}
			genCode := 0
			if g, ok := obj.Props["GENCODE"]; ok {
				genCode = int(advplrt.ToFloat(g))
			}
			return &advplrt.ErrorValue{Description: desc, GenCode: genCode, Severity: "ERROR", ClassName: "ErrorClass"}
		}
		return advplrt.NewError(advplrt.ToString(val))
	case compiler.OP_CATCH:
		// Error value is already stored in local by handleCatch
		// This opcode is a no-op marker
	case compiler.OP_DB_SELECT:
		v.currentAlias = instr.Str
		if v.dbEngine != nil {
			v.dbEngine.SelectArea(v.physAlias(instr.Str))
		}
	case compiler.OP_DB_SEEK:
		if v.dbEngine != nil {
			key := v.pop()
			if s, ok := key.(*advplrt.StringValue); ok {
				v.dbEngine.Seek(s.Val)
			}
		}
	case compiler.OP_DB_SKIP:
		if v.dbEngine != nil {
			count := int(advplrt.ToFloat(v.pop()))
			v.dbEngine.Skip(count)
			if len(v.navFilter) > 0 {
				dir := 1
				if count < 0 {
					dir = -1
				}
				if err := v.skipFiltered(dir); err != nil {
					return err
				}
			}
		}
	case compiler.OP_DB_GOTOP:
		if v.dbEngine != nil {
			v.dbEngine.GoTop()
			if len(v.navFilter) > 0 {
				if err := v.skipFiltered(1); err != nil {
					return err
				}
			}
		}
	case compiler.OP_DB_GOBOTTOM:
		if v.dbEngine != nil {
			v.dbEngine.GoBottom()
			if len(v.navFilter) > 0 {
				if err := v.skipFiltered(-1); err != nil {
					return err
				}
			}
		}
	case compiler.OP_EOF:
		if v.dbEngine != nil {
			v.push(advplrt.NewBool(v.dbEngine.EOF()))
		} else {
			v.push(advplrt.True)
		}
	case compiler.OP_BOF:
		if v.dbEngine != nil {
			v.push(advplrt.NewBool(v.dbEngine.BOF()))
		} else {
			v.push(advplrt.True)
		}
	case compiler.OP_FIELD_GET:
		dynAlias := ""
		if instr.Arg&1 != 0 {
			dynAlias = strings.TrimSpace(advplrt.ToString(v.pop()))
		}
		alias, field := splitFieldRef(instr.Str)
		if instr.Arg&2 != 0 { // ALIAS->&(expr): nome do campo calculado
			alias, field = campoDeMacro(instr.Str, v.pop())
		}
		if instr.Arg&1 != 0 {
			alias = dynAlias
		}
		if v.dbEngine != nil {
			var val advplrt.Value
			if err := v.withArea(alias, func() (err error) {
				if val, err = v.dbEngine.FieldGet(field); err == nil && advplrt.IsNil(val) {
					if err = v.campoInvalido(alias, field); err == nil {
						val = v.brancoNoEof(field, val)
					}
				}
				return err
			}); err != nil {
				return err
			}
			conv, err := v.tcField(alias, field, val)
			if err != nil {
				return advplrt.NewError(err.Error())
			}
			v.push(conv)
		} else {
			v.push(advplrt.Nil)
		}
	case compiler.OP_FIELD_PUT:
		dynAlias := ""
		if instr.Arg&1 != 0 {
			dynAlias = strings.TrimSpace(advplrt.ToString(v.pop()))
		}
		alias, field := splitFieldRef(instr.Str)
		if instr.Arg&2 != 0 { // ALIAS->&(expr) := v
			alias, field = campoDeMacro(instr.Str, v.pop())
		}
		if instr.Arg&1 != 0 {
			alias = dynAlias
		}
		val := v.pop()
		if v.dbEngine != nil {
			// em outra área, a gravação fica no buffer daquela área até o MsUnlock
			if err := v.withArea(alias, func() error {
				if err := v.campoInvalido(alias, field); err != nil {
					return err
				}
				return v.dbEngine.FieldPut(field, val)
			}); err != nil {
				return err
			}
		}
	case compiler.OP_AREA_ENTER:
		alias := instr.Str
		if instr.Arg == 1 {
			alias = strings.TrimSpace(advplrt.ToString(v.pop()))
		}
		v.areaStack = append(v.areaStack, v.currentAlias)
		if alias != "" && !strings.EqualFold(alias, v.currentAlias) && v.dbEngine != nil {
			if err := v.selectImplicit(alias); err != nil {
				return err
			}
			v.currentAlias = alias
		}
	case compiler.OP_AREA_LEAVE:
		if n := len(v.areaStack); n > 0 {
			prev := v.areaStack[n-1]
			v.areaStack = v.areaStack[:n-1]
			if !strings.EqualFold(prev, v.currentAlias) && v.dbEngine != nil {
				if prev != "" {
					if err := v.selectImplicit(prev); err != nil {
						return err
					}
				}
				v.currentAlias = prev
			}
		}
	case compiler.OP_REC_LOCK:
		if v.dbEngine != nil {
			v.dbEngine.RecLock()
		}
	case compiler.OP_MS_UNLOCK:
		if v.dbEngine != nil {
			v.dbEngine.MsUnlock()
		}
	case compiler.OP_MVC_NEW_MODEL:
		name := v.pop()
		if s, ok := name.(*advplrt.StringValue); ok {
			obj := advplrt.NewObject("FWFormModel", nil)
			obj.Props["name"] = s
			v.push(obj)
		}
	case compiler.OP_MVC_NEW_VIEW:
		name := v.pop()
		model := v.pop()
		if s, ok := name.(*advplrt.StringValue); ok {
			obj := advplrt.NewObject("FWFormView", nil)
			obj.Props["name"] = s
			obj.Props["model"] = model
			v.push(obj)
		}
	case compiler.OP_MVC_NEW_BROWSE:
		name := v.pop()
		model := v.pop()
		if s, ok := name.(*advplrt.StringValue); ok {
			obj := advplrt.NewObject("FWFormBrowse", nil)
			obj.Props["name"] = s
			obj.Props["model"] = model
			v.push(obj)
		}
	case compiler.OP_MVC_ADD_FIELD:
		v.pop()
	case compiler.OP_MVC_ADD_COMPONENT:
		v.pop()
	case compiler.OP_MVC_ADD_COLUMN:
		v.pop()
	case compiler.OP_MVC_SET_PROPERTY:
		value := v.pop()
		prop := v.pop()
		obj := v.pop()
		if o, ok := obj.(*advplrt.ObjectValue); ok {
			if p, ok := prop.(*advplrt.StringValue); ok {
				o.Props[p.Val] = value
			}
		}
	case compiler.OP_MVC_GET_PROPERTY:
		prop := v.pop()
		obj := v.pop()
		if o, ok := obj.(*advplrt.ObjectValue); ok {
			if p, ok := prop.(*advplrt.StringValue); ok {
				if val, exists := o.Props[p.Val]; exists {
					v.push(val)
				} else {
					v.push(advplrt.Nil)
				}
			}
		}
	case compiler.OP_MVC_VALIDATE:
		v.push(advplrt.True)
	case compiler.OP_MVC_SHOW:
		fmt.Println("[MVC] Show called")
	case compiler.OP_HALT:
		// Stop execution
	case compiler.OP_NAMED_ARG:
		if instr.Str != "" {
			v.namedArgs = append(v.namedArgs, namedArgInfo{name: instr.Str, argIndex: v.argCounter})
		}
		v.argCounter++
	case compiler.OP_NEW_CODEBLOCK:
		funcName := instr.Str
		paramCount := instr.Arg2
		params := make([]string, paramCount)
		cb := &advplrt.CodeBlockValue{
			Params:   params,
			FuncName: funcName,
		}
		// Closure: captura por referência os slots do frame atual (LOCAL) ou os
		// upvalues do bloco pai (UPVAL, encadeando níveis).
		if info, ok := v.bc.Functions[funcName]; ok && len(info.Upvals) > 0 && v.current != nil {
			cb.Upvalues = make([]*advplrt.Value, len(info.Upvals))
			parentCb, _ := v.current.Locals[0].(*advplrt.CodeBlockValue)
			for i, d := range info.Upvals {
				if d.Kind == compiler.UpvalParent {
					if parentCb != nil && d.Index >= 0 && d.Index < len(parentCb.Upvalues) {
						cb.Upvalues[i] = parentCb.Upvalues[d.Index]
						continue
					}
				} else {
					if d.Index >= 0 && d.Index < len(v.current.Locals) {
						cb.Upvalues[i] = &v.current.Locals[d.Index]
						continue
					}
				}
				var box advplrt.Value = advplrt.Nil
				cb.Upvalues[i] = &box
			}
		}
		v.push(cb)
	case compiler.OP_LOAD_UPVAL:
		if cb, ok := v.blockSelf().(*advplrt.CodeBlockValue); ok && instr.Arg < len(cb.Upvalues) && cb.Upvalues[instr.Arg] != nil {
			v.push(advplrt.Deref(*cb.Upvalues[instr.Arg]))
		} else {
			v.push(advplrt.Nil)
		}
	case compiler.OP_STORE_UPVAL:
		val := v.pop()
		if cb, ok := v.blockSelf().(*advplrt.CodeBlockValue); ok && instr.Arg < len(cb.Upvalues) && cb.Upvalues[instr.Arg] != nil {
			if r, ok := (*cb.Upvalues[instr.Arg]).(*advplrt.RefValue); ok {
				r.Set(val)
			} else {
				*cb.Upvalues[instr.Arg] = val
			}
		}
	case compiler.OP_LOAD_DYN:
		if instr.Arg == 2 { // M->&(expr): nome da variável calculado
			v.push(v.dynEnv[nomeMemvarDeMacro(v.pop())])
			break
		}
		if g := v.varGanchos[instr.Str]; g != nil && !g.soUpdate {
			x, err := g.le(v)
			if err != nil {
				return err
			}
			v.push(x)
		} else if val, ok := v.dynEnv[instr.Str]; ok {
			v.push(val)
		} else if v.dbEngine != nil && v.currentAlias != "" && v.dbEngine.FieldPos(instr.Str) > 0 {
			// nome sem declaração e sem variável: campo da área corrente
			val, err := v.dbEngine.FieldGet(instr.Str)
			if err != nil {
				return err
			}
			val = v.brancoNoEof(instr.Str, val)
			conv, err := v.tcField("", instr.Str, val)
			if err != nil {
				return advplrt.NewError(err.Error())
			}
			v.push(conv)
		} else {
			// ponytail: no Protheus é "variable does not exist X" (GenCode 14,
			// medido); aqui fica Nil porque traduções de comando do compilador
			// (SET DEVICE TO SCREEN, VTSay ... WEB, colunas do MsGetDados)
			// carregam nomes soltos — auditar cada uma antes de virar erro
			v.push(advplrt.Nil)
		}
	case compiler.OP_STORE_DYN:
		if instr.Arg == 2 { // M->&(expr) := v
			nome := nomeMemvarDeMacro(v.pop())
			v.dynEnv[nome] = v.pop()
			break
		}
		if g := v.varGanchos[instr.Str]; g != nil {
			x, err := g.grava(v, v.pop())
			if err != nil {
				return err
			}
			v.dynEnv[instr.Str] = x
			break
		}
		v.dynEnv[instr.Str] = v.pop()
	case compiler.OP_DECL_DYN:
		if instr.Arg == 1 { // Public: global, nasce .F., redeclarar mantém o valor
			if _, had := v.dynEnv[instr.Str]; !had {
				v.dynEnv[instr.Str] = advplrt.False
			}
			break
		}
		prev, had := v.dynEnv[instr.Str]
		if v.current != nil {
			v.current.dynRestore = append(v.current.dynRestore, dynBinding{name: instr.Str, had: had, prev: prev})
		}
		v.dynEnv[instr.Str] = advplrt.Nil
		delete(v.varGanchos, instr.Str) // Private novo não herda o VarSetGet
	case compiler.OP_MACRO:
		if instr.Arg == 1 { // &cAlvo := valor
			src := advplrt.ToString(v.pop())
			if err := v.macroGrava(src, v.pop()); err != nil {
				return err
			}
			break
		}
		src := advplrt.ToString(v.pop())
		result, err := v.evalMacroLocais(src, v.current)
		if ev, ok := err.(*advplrt.ErrorValue); ok {
			// erro de execução dentro da macro sobe e é capturável, como no
			// Protheus (&("Inexistente()") cai no Recover/Catch)
			return ev
		}
		if err != nil {
			// Macro malformada ou fonte não-expressão (ex.: fragmento de
			// comando, não de expressão) — mesma tolerância já usada em
			// outros pontos do MacroExp: não derruba o programa inteiro
			// por um `&macro` que não é uma expressão avaliável.
			result = advplrt.Nil
		}
		v.push(result)
	case compiler.OP_EVAL_CODEBLOCK:
		argCount := instr.Arg2
		args := make([]advplrt.Value, argCount)
		for i := argCount - 1; i >= 0; i-- {
			args[i] = v.pop()
		}
		cb := v.pop()
		v.namedArgs = v.namedArgs[:0]
		v.argCounter = 0
		if cbVal, ok := cb.(*advplrt.CodeBlockValue); ok {
			info, ok := v.bc.Functions[cbVal.FuncName]
			if !ok {
				return fmt.Errorf("codeblock function %s not found", cbVal.FuncName)
			}
			locals := newLocals(info.NumLocals)
			locals[0] = cbVal // self
			for i := 0; i < len(args) && i+1 < info.NumParams; i++ {
				locals[i+1] = args[i]
			}
			frame := &CallFrame{
				FuncName:  cbVal.FuncName,
				Code:      v.bc.Code,
				IP:        info.Offset,
				Locals:    locals,
				StackBase: len(v.stack),
				ArgCount:  argCount,
			}
			v.frames = append(v.frames, frame)
			v.current = frame
		}
	case compiler.OP_SWAP:
		if len(v.stack) >= 2 {
			n := len(v.stack)
			v.stack[n-1], v.stack[n-2] = v.stack[n-2], v.stack[n-1]
		}
	default:
		return fmt.Errorf("unknown opcode: %s", instr.Op)
	}
	return nil
}

func (v *VM) opAdd() error {
	right := v.pop()
	left := v.pop()
	// Check operator overloading on objects
	if result, handled := v.tryOperatorOverload(left, right, "OPERATOR_ADD"); handled {
		v.push(result)
		return nil
	}
	// data + n e n + data = data (n dias depois)
	if ld, ok := left.(*advplrt.DateValue); ok {
		if _, ok := right.(*advplrt.DateValue); !ok {
			v.push(advplrt.NewDate(advplrt.DateAddDays(ld.Val, advplrt.ToFloat(right))))
			return nil
		}
	}
	if rd, ok := right.(*advplrt.DateValue); ok {
		if _, ok := left.(*advplrt.NumberValue); ok {
			v.push(advplrt.NewDate(advplrt.DateAddDays(rd.Val, advplrt.ToFloat(left))))
			return nil
		}
	}
	// String concatenation: if either side is a string, concatenate
	if ls, ok := left.(*advplrt.StringValue); ok {
		v.push(advplrt.NewString(ls.Val + advplrt.ToString(right)))
		return nil
	}
	if rs, ok := right.(*advplrt.StringValue); ok {
		v.push(advplrt.NewString(advplrt.ToString(left) + rs.Val))
		return nil
	}
	v.push(advplrt.NewNumber(l10e2Num15(advplrt.ToFloat(left) + advplrt.ToFloat(right))))
	return nil
}

func (v *VM) tryOperatorOverload(left, right advplrt.Value, operatorMethod string) (advplrt.Value, bool) {
	o, ok := left.(*advplrt.ObjectValue)
	if !ok {
		return nil, false
	}
	funcName := v.findMethod(o.ClassName, operatorMethod)
	if funcName == "" {
		return nil, false
	}
	// Use the existing callMethod mechanism
	v.push(left)
	v.push(right)
	if err := v.callMethod(operatorMethod, 1); err != nil {
		return advplrt.Nil, true
	}
	// After callMethod sets up the frame, we need to run it
	// But callMethod changes v.current to the method's frame
	// We need to execute the method and get the return value
	//
	// Termina por PROFUNDIDADE de pilha (savedDepth), não por identidade de
	// frame (v.current == savedFrame): o método do operador pode chamar
	// outros métodos (que empurram/removem frames livremente), e um
	// Try/Catch num frame ANCESTRAL a este (fora do operador) pode capturar
	// uma exceção lançada aqui dentro via handleCatch, desenrolando
	// v.frames abaixo de savedDepth e substituindo v.current por esse frame
	// ancestral. Nesse caso o frame do operador nunca mais reaparece por
	// identidade, e a antiga condição `v.current != savedFrame` rodaria
	// bytecode de frames alheios indefinidamente (lixo). Comparar por
	// profundidade detecta esse desenrolamento e aborta sem tocar a pilha
	// de operandos do frame ancestral já resolvido pelo handleCatch.
	savedDepth := len(v.frames)
	for len(v.frames) >= savedDepth && v.current != nil {
		instr := v.current.Code[v.current.IP]
		v.current.IP++
		if err := v.execute(instr); err != nil {
			// Try/catch might handle it
			if advErr, ok := err.(*advplrt.ErrorValue); ok {
				if v.handleCatch(advErr) {
					if len(v.frames) < savedDepth {
						// O catch resolvido está num frame ancestral ao do
						// operador: a pilha já desenrolou para além do
						// nosso ponto de entrada e v.current já foi
						// reposicionado corretamente pelo handleCatch.
						// Aborta sem empilhar valor de retorno.
						return advplrt.Nil, true
					}
					continue
				}
			}
			v.push(advplrt.Nil)
			return advplrt.Nil, true
		}
	}
	if len(v.stack) > 0 {
		return v.pop(), true
	}
	return advplrt.Nil, true
}

func (v *VM) opBinary(fn func(a, b float64) float64, operatorMethod string) error {
	right := v.pop()
	left := v.pop()
	if result, handled := v.tryOperatorOverload(left, right, operatorMethod); handled {
		v.push(result)
		return nil
	}
	v.push(advplrt.NewNumber(l10e2Num15(fn(advplrt.ToFloat(left), advplrt.ToFloat(right)))))
	return nil
}

// relCmp compara dois valores para os operadores relacionais (<, >, <=, >=).
// Quando AMBOS são strings, compara lexicograficamente por byte (semântica AdvPL
// para strings — o operador não é aritmético); caso contrário compara numericamente.
// Antes, strings eram jogadas em ToFloat (→ 0), fazendo " " >= "A" retornar .T.
func relCmp(a, b advplrt.Value) int {
	if sa, ok := a.(*advplrt.StringValue); ok {
		if sb, ok := b.(*advplrt.StringValue); ok {
			return strings.Compare(sa.Val, sb.Val)
		}
	}
	fa, fb := advplrt.ToFloat(a), advplrt.ToFloat(b)
	if l10e2Igual(fa, fb) {
		return 0
	}
	if fa < fb {
		return -1
	}
	if fa > fb {
		return 1
	}
	return 0
}

func (v *VM) opComparison(fn func(a, b advplrt.Value) bool, operatorMethod string) error {
	right := v.pop()
	left := v.pop()
	if result, handled := v.tryOperatorOverload(left, right, operatorMethod); handled {
		v.push(result)
		return nil
	}
	v.push(advplrt.NewBool(fn(left, right)))
	return nil
}

func (v *VM) opLogic(isAnd bool) error {
	right := v.pop()
	left := v.pop()
	if isAnd {
		v.push(advplrt.NewBool(left.IsTruthy() && right.IsTruthy()))
	} else {
		v.push(advplrt.NewBool(left.IsTruthy() || right.IsTruthy()))
	}
	return nil
}

// opDivide performs division with bounds checking for zero divisor (CWE-369: divide by zero).
func (v *VM) opDivide() error {
	right := v.pop()
	left := v.pop()

	// Try operator overload first
	if result, handled := v.tryOperatorOverload(left, right, "OPERATOR_DIV"); handled {
		v.push(result)
		return nil
	}

	divisor := advplrt.ToFloat(right)

	// Medido no Protheus: x / 0 vale 0, sem erro (10/0, 0/0, n/0).
	if divisor == 0 {
		v.push(advplrt.NewNumber(0))
		return nil
	}

	dividend := advplrt.ToFloat(left)
	v.push(advplrt.NewNumber(l10e2Num15(dividend / divisor)))
	return nil
}

// opModulo performs modulo operation with bounds checking for zero divisor (CWE-369: modulo by zero).
func (v *VM) opModulo() error {
	right := v.pop()
	left := v.pop()

	// Try operator overload first
	if result, handled := v.tryOperatorOverload(left, right, ""); handled {
		v.push(result)
		return nil
	}

	divisor := advplrt.ToFloat(right)

	// Medido: x % 0 é "Division By Zero"; o resto é o fmod (7.5 % 2 = 1.5) e
	// um resto que é o próprio divisor (0.3 % 0.1) vale 0.
	if divisor == 0 {
		errVal := advplrt.NewError("Division By Zero")
		return errVal
	}

	v.push(advplrt.NewNumber(l10e2Resto(advplrt.ToFloat(left), divisor)))
	return nil
}

func (v *VM) opDollar() error {
	right := v.pop()
	left := v.pop()
	if ls, ok := left.(*advplrt.StringValue); ok {
		if rs, ok := right.(*advplrt.StringValue); ok {
			v.push(advplrt.NewBool(strings.Contains(rs.Val, ls.Val)))
			return nil
		}
	}
	v.push(advplrt.False)
	return nil
}

func (v *VM) opConcat() error {
	right := v.pop()
	left := v.pop()
	v.push(advplrt.NewString(advplrt.ToString(left) + advplrt.ToString(right)))
	return nil
}

func (v *VM) callFunc(name string, argCount int) error {
	info, ok := v.bc.Functions[name]
	if !ok {
		v.namedArgs = v.namedArgs[:0]
		v.argCounter = 0
		return fmt.Errorf("function %s not found", name)
	}

	args := make([]advplrt.Value, argCount)
	for i := argCount - 1; i >= 0; i-- {
		args[i] = v.pop()
	}

	// Reorder named args
	if len(v.namedArgs) > 0 {
		args = v.reorderNamedArgs(args, info.ParamNames)
	}
	v.namedArgs = v.namedArgs[:0]
	v.argCounter = 0

	// Create new frame
	locals := newLocals(info.NumLocals)
	for i := 0; i < len(args) && i < info.NumParams; i++ {
		locals[i] = args[i]
	}

	frame := &CallFrame{
		FuncName:  name,
		Code:      v.bc.Code,
		IP:        info.Offset,
		Locals:    locals,
		StackBase: len(v.stack),
		ArgCount:  argCount,
	}
	v.frames = append(v.frames, frame)
	v.current = frame
	return nil
}

func (v *VM) callNative(name string, argCount int) error {
	upperName, ok := v.nomeNativo(name)
	if !ok {
		// User Function de outro nome com os mesmos 10 primeiros caracteres
		if k, achou := v.bc.ResolveFunc(name); achou {
			return v.callFunc(k, argCount)
		}
		upperName, ok = v.nomeNativo10(name)
	}
	if !ok {
		if ponteURL() != "" {
			return v.chamaProtheus(name, argCount)
		}
		v.namedArgs = v.namedArgs[:0]
		v.argCounter = 0
		return advplrt.NewError("InterFunctionCall: cannot find function " + strings.ToUpper(name) + " in AppMap")
	}
	fn := v.natives[upperName]

	args := make([]advplrt.Value, argCount)
	refs := make([]*advplrt.RefValue, argCount)
	for i := argCount - 1; i >= 0; i-- {
		val := v.pop()
		if r, ok := val.(*advplrt.RefValue); ok {
			// nativo recebe o valor; a referência fica disponível para os que
			// devolvem algo num parâmetro @ (ver gravaRefArg)
			refs[i] = r
			val = r.Get()
		}
		args[i] = val
	}
	v.namedArgs = v.namedArgs[:0]
	v.argCounter = 0

	prevRefs := v.refArgs
	v.refArgs = refs
	result, err := fn.Fn(args)
	v.refArgs = prevRefs
	if err != nil {
		return err
	}
	v.push(result)
	return nil
}

func (v *VM) callMethod(methodName string, argCount int) error {
	args := make([]advplrt.Value, argCount)
	for i := argCount - 1; i >= 0; i-- {
		args[i] = v.pop()
	}
	obj := v.pop()

	// Guard against nil (CWE-476: null pointer dereference)
	if obj == nil {
		v.namedArgs = v.namedArgs[:0]
		v.argCounter = 0
		return fmt.Errorf("cannot call method %s on nil value", methodName)
	}

	// Handle method calls on non-ObjectValue types (NilValue, NumberValue, etc.)
	// These types have Value interface methods (Type, String, IsTruthy, Equals)
	upperMethod := strings.ToUpper(methodName)
	switch upperMethod {
	case "TYPE":
		v.namedArgs = v.namedArgs[:0]
		v.argCounter = 0
		v.push(advplrt.NewString(obj.Type()))
		return nil
	case "STRING", "TOSTRING":
		v.namedArgs = v.namedArgs[:0]
		v.argCounter = 0
		v.push(advplrt.NewString(obj.String()))
		return nil
	case "ISTRUE", "ISTRUTHY":
		v.namedArgs = v.namedArgs[:0]
		v.argCounter = 0
		v.push(advplrt.NewBool(obj.IsTruthy()))
		return nil
	case "EQUALS":
		v.namedArgs = v.namedArgs[:0]
		v.argCounter = 0
		if argCount > 0 {
			other := args[0]
			v.push(advplrt.NewBool(obj.Equals(other)))
		} else {
			v.push(advplrt.False)
		}
		return nil
	}

	o, ok := obj.(*advplrt.ObjectValue)
	if !ok {
		v.namedArgs = v.namedArgs[:0]
		v.argCounter = 0
		fn := ""
		if v.current != nil {
			fn = v.current.FuncName
		}
		return fmt.Errorf("cannot call method %s on non-object (type %T) [em %s ip=%d]", methodName, obj, fn, v.current.IP)
	}
	// Find method in class hierarchy
	funcName := v.findMethod(o.ClassName, methodName)
	if funcName == "" {
		v.namedArgs = v.namedArgs[:0]
		v.argCounter = 0
		return v.callNativeMethod(o, methodName, args)
	}

	info, ok := v.bc.Functions[funcName]
	if !ok {
		v.namedArgs = v.namedArgs[:0]
		v.argCounter = 0
		return v.callNativeMethod(o, methodName, args)
	}
	return v.invokeMethodFrame(o, funcName, info, args, argCount)
}

// invokeMethodFrame monta o frame de uma chamada de método em bytecode já
// resolvida (função `funcName`, metadados `info`) sobre o objeto `o`.
// Compartilhado por callMethod (dispatch normal) e callSuper (_Super:).
func (v *VM) invokeMethodFrame(o *advplrt.ObjectValue, funcName string, info *compiler.FunctionInfo, args []advplrt.Value, argCount int) error {
	// Reorder named args. ParamNames[0] é "self" (não recebe argumento),
	// então a reorder usa ParamNames[1:] — sem esse deslocamento o arg
	// nomeado caía um slot adiante (bug que afetava callMethod também).
	if len(v.namedArgs) > 0 {
		paramNames := info.ParamNames
		if len(paramNames) > 0 {
			paramNames = paramNames[1:]
		}
		args = v.reorderNamedArgs(args, paramNames)
	}
	v.namedArgs = v.namedArgs[:0]
	v.argCounter = 0

	locals := newLocals(info.NumLocals)
	locals[0] = o // self
	// Itera len(args) — depois do reorderNamedArgs o slice tem uma posição
	// por parâmetro (ParamNames[1:]), então um arg nomeado em parâmetro
	// POSTERIOR (índice >= argCount original) não pode ser descartado.
	// Parâmetros não preenchidos ficam Nil (newLocals), como antes.
	for i := 0; i < len(args) && i+1 < info.NumParams; i++ {
		locals[i+1] = args[i]
	}

	frame := &CallFrame{
		FuncName:  funcName,
		Code:      v.bc.Code,
		IP:        info.Offset,
		Locals:    locals,
		StackBase: len(v.stack),
		Self:      o,
		IsMethod:  true,
		ArgCount:  argCount,
	}
	v.frames = append(v.frames, frame)
	v.current = frame
	return nil
}

func (v *VM) reorderNamedArgs(args []advplrt.Value, paramNames []string) []advplrt.Value {
	if len(v.namedArgs) == 0 || len(paramNames) == 0 {
		return args
	}
	// Build result array sized to paramNames
	result := make([]advplrt.Value, len(paramNames))
	for i := range result {
		result[i] = advplrt.Nil
	}
	// Create a set of named arg indices for quick lookup
	namedMap := make(map[int]string) // argIndex -> name
	for _, na := range v.namedArgs {
		namedMap[na.argIndex] = na.name
	}
	// Place each arg
	positionalIdx := 0
	for i, arg := range args {
		if name, isNamed := namedMap[i]; isNamed {
			// Named arg - find its position in paramNames
			upperName := strings.ToUpper(name)
			for j, pname := range paramNames {
				if strings.ToUpper(pname) == upperName {
					result[j] = arg
					break
				}
			}
		} else {
			// Positional arg - place in order, skipping positions used by named args
			for positionalIdx < len(result) {
				result[positionalIdx] = arg
				positionalIdx++
				break
			}
		}
	}
	return result
}

func (v *VM) findMethod(className, methodName string) string {
	upperMethod := strings.ToUpper(methodName)
	// Check user-defined classes in bytecode
	for className != "" {
		// bcClassInfo é case-insensitive: o Parent gravado no ClassInfo e o
		// nome usado na chamada podem ter caixa diferente da declarada.
		cls, ok := v.bcClassInfo(className)
		if !ok {
			break
		}
		// Try original case first, then uppercase
		if m, ok := cls.Methods[methodName]; ok {
			return m.Name
		}
		if m, ok := cls.Methods[upperMethod]; ok {
			return m.Name
		}
		// Caixa divergente na declaração do método (`Method MeuMetodo`
		// chamado como `:meumetodo()`): fallback dobrado, em ordem
		// determinística para não depender da ordem do mapa.
		if names := methodKeysFold(cls.Methods, methodName); len(names) > 0 {
			return cls.Methods[names[0]].Name
		}
		className = cls.Parent
	}
	// Check native classes registered in v.classes
	if cls, ok := v.classes[strings.ToUpper(className)]; ok {
		if m, ok := cls.Methods[upperMethod]; ok {
			return m.Name
		}
	}
	return ""
}

// methodKeysFold devolve, em ordem alfabética, as chaves de methods que
// casam com methodName ignorando caixa. Ordenado para que o fallback de
// findMethod seja determinístico mesmo se duas chaves diferirem só por
// caixa (situação que a deduplicação de projeto já impede).
func methodKeysFold(methods map[string]*compiler.FunctionInfo, methodName string) []string {
	var out []string
	for k := range methods {
		if strings.EqualFold(k, methodName) {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// ---------------------------------------------------------------------------
// _Super: e herança de classe nativa (plano PO-UI onda 1, Task 1)
// ---------------------------------------------------------------------------

// nativeBaseDef: classe nativa herdável declarada via registerNativeBase.
type nativeBaseDef struct {
	name    string // nome canônico, como registrado
	factory func() *advplrt.ObjectValue
}

// nativeBaseFactories: mapa global das classes nativas que classes de
// usuário podem herdar (`Class X FROM FWAdapterBaseV2`). Chave = nome em
// maiúsculas. As Tasks 7 e 8 do plano registram FWAdapterBaseV2 e
// FwApiManager aqui. O RWMutex é obrigatório: o mapa é escrito por
// registerNativeBase e lido por TODAS as VMs — inclusive filhas
// concorrentes do `advplc serve` — e mapa Go não é seguro para
// leitura/escrita simultânea.
var nativeBaseFactories = struct {
	sync.RWMutex
	m map[string]*nativeBaseDef
}{m: map[string]*nativeBaseDef{}}

// lookupNativeBase: leitura sob RLock (todas as VMs leem este mapa).
func lookupNativeBase(upper string) (*nativeBaseDef, bool) {
	nativeBaseFactories.RLock()
	def, ok := nativeBaseFactories.m[upper]
	nativeBaseFactories.RUnlock()
	return def, ok
}

// registerNativeBase declara uma classe nativa herdável. A fábrica cria o
// objeto de estado nativo que vai para obj.Native das instâncias (da própria
// base e das sub classes de usuário).
//
// Contrato:
//   - name não pode ser vazio; factory pode ser nil (base sem estado
//     pré-inicializado — o :New nativo pode criá-lo depois).
//   - Thread-safe (RWMutex interno): pode ser chamada durante o registro de
//     rotas/VMs; leituras concorrentes de qualquer VM são seguras.
//   - Precedência: registrar o mesmo nome duas vezes SOBRESCREVE a entrada
//     anterior (último registro vence). registerNativeBase tem precedência
//     sobre as classes nativas built-in de mesmo nome na herança.
//   - Chamada típica: init()/registro de rotas, antes das requisições —
//     evita corrida de inicialização por garantia, não por exigência.
func registerNativeBase(name string, factory func() *advplrt.ObjectValue) {
	upper := strings.ToUpper(strings.TrimSpace(name))
	if upper == "" {
		panic("registerNativeBase: nome de classe vazio")
	}
	nativeBaseFactories.Lock()
	nativeBaseFactories.m[upper] = &nativeBaseDef{name: name, factory: factory}
	nativeBaseFactories.Unlock()
}

// nativeHeritageNames: classes nativas que podem ser raiz de herança E têm
// dispatch real em callNativeMethodOn — mais as registradas via
// registerNativeBase. Os valores são os nomes canônicos EXATOS dos cases do
// switch de callNativeMethodOn (case-sensitive); mantidos em sincronia com
// builtinNativeObject/newInstance. Classes de UI sem handler de método
// (FWForm*, FWPanel, FWTabs...) e as que não têm estado instanciável por
// subclasse (MSDIALOG — ver comentário no mapa) ficam DE FORA de propósito:
// tratá-las como raiz desviado o dispatch para um case inexistente ou
// entregaria obj.Native nil. Cobertura:
// TestNativeHeritageNamesBatemComDispatch.
var nativeHeritageNames = map[string]string{
	"JSONOBJECT":    "JsonObject",
	"FWGRIDPROCESS": "FWGridProcess",
	"FWMBROWSE":     "FWMBrowse",
	// MSDIALOG fora de propósito: o estado webDialog nasce na função nativa
	// MSDIALOG() (e prende v.curDialog), não existe fábrica para subclasse —
	// `Class X FROM MSDIALOG` não teria como receber obj.Native viável.
	"LLM":                 "LLM",
	"MCPSERVER":           "MCPServer",
	"WSRESTSERVER":        "WSRestServer",
	"TMAILMESSAGE":        "TMailMessage",
	"DBCONNECTION":        "DbConnection",
	"FWEXECSTATEMENT":     "FWExecStatement",
	"FWPREPAREDSTATEMENT": "FWPreparedStatement",
	"TENSOR":              "Tensor",
	"VARIABLE":            "Variable",
	"SGD":                 "SGD",
	"ADAM":                "Adam",
	"LINEAR":              "Linear",
	"EMBEDDING":           "Embedding",
	"TRUNDLL":             "TRunDll",
	"TPBKDF2":             "TPBKDF2",
	"TJWT":                "TJWT",
	"TAMQP":               "TAMQP",
	"THASHMAP":            "THASHMAP",
	"TJSONPARSER":         "TJSONPARSER",
	"TUNICODE":            "TUNICODE",
	"TFTPCLIENT":          "TFTPCLIENT",
	"TGRPC":               "TGRPC",
	"FWTOTVSLINKCLIENT":   "FWTOTVSLINKCLIENT",
	"GRPCSERVER":          "GRPCSERVER",
	"ERRORCLASS":          "ErrorClass",
}

// bcClassInfo localiza uma classe de bytecode pelo nome, sem diferenciar
// maiúsculas (o Parent gravado no ClassInfo pode ter caixa diferente da
// declarada, e o mesmo nome existe sob a chave simples e a qualificada).
func (v *VM) bcClassInfo(name string) (*compiler.ClassInfo, bool) {
	if cls, ok := v.bc.Classes[name]; ok {
		return cls, true
	}
	upper := strings.ToUpper(name)
	for k, cls := range v.bc.Classes {
		if strings.ToUpper(k) == upper {
			return cls, true
		}
	}
	return nil, false
}

// isNativeClassName: `upper` (já em maiúsculas) é uma classe nativa que pode
// ser raiz de herança — registrada via registerNativeBase ou com dispatch
// real (nativeHeritageNames/isPoClass). NÃO consulta v.classes: ela também
// guarda classes de usuário e built-ins sem handler de método, o que
// desviado o dispatch para um case inexistente.
func (v *VM) isNativeClassName(upper string) bool {
	if _, ok := lookupNativeBase(upper); ok {
		return true
	}
	if _, ok := nativeHeritageNames[upper]; ok {
		return true
	}
	// Classes PoUI (PoApp, PoPage...) NÃO são raiz nativa: a VM as trata por
	// ClassName exato + estado poComp/poAppState em obj.Native, e uma sub
	// classe de usuário teria ClassName próprio — despachar por ela criaria
	// estado errado. `Class X FROM PoApp` fica como limitação conhecida:
	// resolve como classe sem raiz nativa (erro "unknown method" limpo,
	// igual a antes do suporte a herança nativa).
	return false
}

// canonicalNativeName: nome canônico (o usado nos cases de callNativeMethodOn)
// de uma classe nativa conhecida, a partir do nome em maiúsculas.
func (v *VM) canonicalNativeName(upper string) string {
	if def, ok := lookupNativeBase(upper); ok {
		return def.name
	}
	if cls, ok := v.classes[upper]; ok {
		return cls.Name
	}
	if canon, ok := nativeHeritageNames[upper]; ok {
		return canon
	}
	return upper
}

// rootNativeClass sobe a cadeia Parent de `className` (classe de usuário em
// bytecode) até achar a classe nativa conhecida na raiz, devolvendo o nome
// canônico dela; "" quando a hierarquia não tem raiz nativa.
func (v *VM) rootNativeClass(className string) string {
	seen := make(map[string]bool)
	cur := className
	for cur != "" {
		upper := strings.ToUpper(cur)
		if seen[upper] {
			return ""
		}
		seen[upper] = true
		if cls, ok := v.bcClassInfo(cur); ok {
			cur = cls.Parent
			continue
		}
		// fora do bytecode: só é raiz se for nativa conhecida
		if v.isNativeClassName(upper) {
			return v.canonicalNativeName(upper)
		}
		return ""
	}
	return ""
}

// nativeBaseHandler: estado nativo de uma classe-base registrada que atende
// métodos por conta própria (sem caso no switch de callNativeMethodOn).
// A fábrica devolve um *ObjectValue; o handler pode estar nele mesmo ou no
// .Native dele.
//
// Contrato para as Tasks 7/8 do plano PO-UI:
//   - `v` é a VM da requisição atual — use-a para dbEngine, estado REST etc.
//   - `obj.ClassName` é a classe CONCRETA do objeto (ex.: "Repo"), NÃO a
//     raiz; para comportamento da base, faça type-assert em obj.Native.
//   - `method` chega em maiúsculas; args já vêm dereferenciados.
//   - LIMITAÇÃO: args nomeados (`Metodo(c := 1)`) NÃO chegam ao handler —
//     métodos nativos não têm ParamNames para reordenar, então o dispatch
//     limpa v.namedArgs antes de chamar. Tasks 7/8 devem documentar a
//     assinatura posicional dos métodos da base ou tratar named args na
//     camada AdvPL (método de bytecode que repassa posicionalmente).
//   - O retorno é empurrado como valor do método (mesma convenção das
//     natives); para devolver nada, retorne advplrt.Nil.
type nativeBaseMethodHandler interface {
	NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error)
}

func nativeBaseHandler(obj *advplrt.ObjectValue) (nativeBaseMethodHandler, bool) {
	if h, ok := obj.Native.(nativeBaseMethodHandler); ok {
		return h, true
	}
	if o, ok := obj.Native.(*advplrt.ObjectValue); ok {
		if h, ok := o.Native.(nativeBaseMethodHandler); ok {
			return h, true
		}
	}
	return nil, false
}

// methodInClassInfo: método `methodName` (caixa original ou maiúscula) numa
// classe de bytecode; devolve o nome da função "Classe::Metodo".
func methodInClassInfo(cls *compiler.ClassInfo, methodName string) string {
	if m, ok := cls.Methods[methodName]; ok {
		return m.Name
	}
	if m, ok := cls.Methods[strings.ToUpper(methodName)]; ok {
		return m.Name
	}
	return ""
}

// classInHierarchy: `upperName` (maiúsculas) é a própria `className` ou uma
// ancestral dela na cadeia Parent de bytecode. Comparação tolera nome
// qualificado por namespace ("NS.Filho" casa "FILHO"). Para quando a cadeia
// sai do bytecode (raiz nativa/desconhecida) — só conta o que já foi visto.
func (v *VM) classInHierarchy(className, upperName string) bool {
	seen := make(map[string]bool)
	for cur := className; cur != ""; {
		upper := strings.ToUpper(cur)
		if seen[upper] {
			return false
		}
		seen[upper] = true
		if upper == upperName || strings.HasSuffix(upper, "."+upperName) {
			return true
		}
		cls, ok := v.bcClassInfo(cur)
		if !ok {
			break
		}
		cur = cls.Parent
	}
	return false
}

// parentClassName: nome do pai de `className` na hierarquia de bytecode;
// "" na raiz ou quando a classe não é de bytecode.
func (v *VM) parentClassName(className string) string {
	if cls, ok := v.bcClassInfo(className); ok {
		return cls.Parent
	}
	return ""
}

// selfObjectOf: o objeto `self` de um frame de MÉTODO de classe. Frames de
// função comum, main e codeblock têm IsMethod falso — neles Locals[0] pode
// ser um objeto (primeiro parâmetro) sem ser `self`, e aceitá-lo faria um
// _Super espúrio resolver contra a classe errada.
func selfObjectOf(f *CallFrame) *advplrt.ObjectValue {
	if f == nil || !f.IsMethod {
		return nil
	}
	if s, ok := f.Self.(*advplrt.ObjectValue); ok && s != nil {
		return s
	}
	return nil
}

// callSuper implementa OP_CALL_SUPER (`_Super:Metodo(args)`). O Str é
// "Classe:Metodo" da classe que define o método; a busca começa no PAI dela
// (não na classe concreta do objeto), como no Protheus. Método de bytecode
// encontrado vira frame normal sobre o mesmo self; chegando numa classe
// nativa, cai em callNativeMethodOn com o nome canônico da raiz.
func (v *VM) callSuper(str string, argCount int) error {
	defClass, methodName, _ := strings.Cut(str, ":")
	// Mesma convenção de callMethod: args vêm crus (RefValue de @var é
	// preservado para o frame; o deref acontece só no dispatch nativo, em
	// callNativeMethodOn) e namedArgs/argCounter NÃO são zerados aqui —
	// invokeMethodFrame os consome no reorderNamedArgs, como no caminho
	// normal. Nos retornos que não passam por invokeMethodFrame (nativo ou
	// erro) eles são limpos explicitamente.
	args := make([]advplrt.Value, argCount)
	for i := argCount - 1; i >= 0; i-- {
		args[i] = v.pop()
	}

	// defClass vazio significa _Super emitido fora de método de classe —
	// o codegen rejeita isso, mas bytecode de outra origem pode chegar aqui.
	// Erro limpo: NUNCA cair num fallback que despacharia contra o self
	// dinâmico de um frame pai (executaria o método do "pai" da classe do
	// objeto errado, silenciosamente).
	if defClass == "" {
		v.namedArgs = v.namedArgs[:0]
		v.argCounter = 0
		return fmt.Errorf("_Super:%s fora de metodo de classe (defClass vazio)", methodName)
	}

	// self do frame atual; dentro de codeblock/closure o frame não tem Self
	// (Locals[0] é o próprio CodeBlockValue), então sobe a pilha de frames
	// até o método que contém o bloco — escopo dinâmico, como o resto da VM.
	o := selfObjectOf(v.current)
	if o == nil {
		for i := len(v.frames) - 2; i >= 0; i-- {
			if o = selfObjectOf(v.frames[i]); o != nil {
				break
			}
		}
	}
	if o == nil {
		v.namedArgs = v.namedArgs[:0]
		v.argCounter = 0
		return fmt.Errorf("_Super:Metodo fora de metodo de classe (self ausente)")
	}

	// defClass deve pertencer à hierarquia da classe concreta do objeto: o
	// método que contém _Super é sempre definido na própria classe ou numa
	// ancestral dela. Fora disso é uso indevido — erro limpo em vez de
	// despachar contra a classe errada. A validação só roda quando defClass
	// existe no bytecode (caso contrário já é erro adiante).
	if _, ok := v.bcClassInfo(defClass); ok && !v.classInHierarchy(o.ClassName, strings.ToUpper(defClass)) {
		v.namedArgs = v.namedArgs[:0]
		v.argCounter = 0
		return fmt.Errorf("_Super:%s: classe %s nao pertence a hierarquia de %s", methodName, defClass, o.ClassName)
	}

	// Ponto de partida: pai da classe que define o método. Distingue os
	// dois casos — (a) classe existe no bytecode: usa o Parent dela mesmo
	// quando "" (classe raiz); NUNCA cai no fallback, senão um _Super sem
	// superclasse real reentraria no mesmo método via subclasse do objeto
	// (recursão infinita -> stack overflow). (b) defClass que não resolve
	// no bytecode: parentClassName devolve "" e o loop é pulado — erro
	// limpo abaixo.
	start := v.parentClassName(defClass)

	seen := make(map[string]bool)
	for cur := start; cur != ""; {
		upper := strings.ToUpper(cur)
		if seen[upper] {
			break
		}
		seen[upper] = true
		if cls, ok := v.bcClassInfo(cur); ok {
			if fname := methodInClassInfo(cls, methodName); fname != "" {
				info, ok := v.bc.Functions[fname]
				if !ok {
					v.namedArgs = v.namedArgs[:0]
					v.argCounter = 0
					return v.callNativeMethodOn(o, v.canonicalNativeName(upper), methodName, args)
				}
				return v.invokeMethodFrame(o, fname, info, args, argCount)
			}
			cur = cls.Parent
			continue
		}
		if v.isNativeClassName(upper) {
			v.namedArgs = v.namedArgs[:0]
			v.argCounter = 0
			return v.callNativeMethodOn(o, v.canonicalNativeName(upper), methodName, args)
		}
		break
	}
	v.namedArgs = v.namedArgs[:0]
	v.argCounter = 0
	return fmt.Errorf("_Super:%s nao encontrado na cadeia de %s", methodName, defClass)
}

// gravaRefArg grava val no argumento i da chamada nativa em curso, se ele foi
// passado por referência (@var); sem referência, não faz nada.
func (v *VM) gravaRefArg(i int, val advplrt.Value) {
	if i >= 0 && i < len(v.refArgs) && v.refArgs[i] != nil {
		v.refArgs[i].Set(val)
	}
}

func (v *VM) callNativeMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	// Classe de usuário com raiz nativa (ex.: `Class X FROM FWAdapterBaseV2`):
	// método que não existe no bytecode de nenhum ancestral é atendido pela
	// classe nativa da raiz, não pelo nome da subclasse.
	className := obj.ClassName
	if _, isUser := v.bcClassInfo(className); isUser {
		if root := v.rootNativeClass(className); root != "" {
			className = root
		}
	}
	return v.l8dClassName(obj, method, v.callNativeMethodOn(obj, className, method, args))
}

// callNativeMethodOn despacha o método nativo usando `className` (a raiz
// nativa quando o objeto é de classe de usuário que herda de nativa).
func (v *VM) callNativeMethodOn(obj *advplrt.ObjectValue, className, method string, args []advplrt.Value) error {
	// Parâmetros @ ficam em v.refArgs, para o método nativo gravar a saída
	// (gravaRefArg), como nas funções nativas — ex.: Regex:replace(@cText).
	refs := make([]*advplrt.RefValue, len(args))
	for i, a := range args {
		refs[i], _ = a.(*advplrt.RefValue)
		args[i] = advplrt.Deref(a)
	}
	prevRefs := v.refArgs
	v.refArgs = refs
	defer func() { v.refArgs = prevRefs }()
	upperMethod := strings.ToUpper(method)
	// Objeto de serviço WSRESTFUL clássico (obj.Native = *wsRestReq): os
	// métodos SetResponse/SetHeader/GetContent/... são nativos do dispatch
	// REST, não do bytecode — ver pkg/vm/wsrestful.go.
	if req, ok := obj.Native.(*wsRestReq); ok {
		return v.callWSRestReqMethod(obj, req, upperMethod, args)
	}
	// Objeto oRest das rotas anotadas (@Get/@Post...): métodos
	// getQueryRequest/setResponse/... despachados pelo estado da requisição
	// — ver pkg/vm/orest.go.
	if st, ok := obj.Native.(*oRestState); ok {
		return v.callORestMethod(obj, st, upperMethod, args)
	}
	if m, ok := obj.Native.(*mvcModel); ok {
		return v.callMvcModelMethod(m, upperMethod, args)
	}
	if sub, ok := obj.Native.(*mvcSub); ok {
		return v.callMvcSubMethod(sub, upperMethod, args)
	}
	if st, ok := obj.Native.(*mvcStruct); ok {
		return v.callMvcStructMethod(st, obj, upperMethod, args)
	}
	if vw, ok := obj.Native.(*mvcView); ok {
		return v.callMvcViewMethod(vw, upperMethod, args)
	}
	if isMvcEvent(obj) {
		return v.callMvcEventMethod(obj, upperMethod)
	}
	if isPoClass(className) {
		return v.callPoMethod(obj, upperMethod, args)
	}
	switch className {
	case "ErrorClass":
		return v.callErrorClassMethod(obj, upperMethod, args)
	case "JsonObject":
		return v.callJsonObjectMethod(obj, upperMethod, args)
	case "FWGridProcess":
		return v.callGridProcessMethod(obj, upperMethod, args)
	case "FWTemporaryTable":
		return v.callTmpTableMethod(obj, upperMethod, args)
	case "FWRest":
		return v.callFWRestMethod(obj, upperMethod, args)
	case "TButton", "TBrush":
		return v.callTButtonMethod(obj, upperMethod, args)
	case "TReport", "TRSection", "TRCell", "TRFunction", "TRBreak", "TRPage":
		return v.callTRMethod(obj, upperMethod, args)
	case "TFont":
		return v.callFontMethod(obj, upperMethod, args)
	case "TMSPrinter", "FWMsPrinter":
		return v.callPrinterMethod(obj, upperMethod, args)
	case "FWMsExcel":
		return v.callFWExcelMethod(obj, upperMethod, args)
	case "MsExcel", "MsExcelWorkBooks":
		return v.callMsExcelMethod(obj, upperMethod, args)
	case "MsNewProcess":
		return v.callMsNewProcessMethod(obj, upperMethod, args)
	case "FWMBrowse":
		return v.callFormBrowseMethod(obj, upperMethod, args)
	case "FWSX3Util":
		return v.callSX3UtilMethod(obj, upperMethod, args)
	case "FWSM0Util":
		return v.callSM0UtilMethod(obj, upperMethod, args)
	case "MsSelect":
		return v.callMsSelectMethod(obj, upperMethod, args)
	case "MsSelectBrowse": // Refresh, SetFocus...: a grade recarrega a cada tela
		return v.semEfeito(obj, upperMethod, msSelectBrowseSemEfeito)
	case "FWMarkBrowse", "FWBrowse":
		return v.callFWBrowseMethod(obj, upperMethod, args)
	case "FWBrwColumn":
		return v.callBrwColumnMethod(obj, upperMethod, args)
	case "FWFileReader":
		return v.callFileReaderMethod(obj, upperMethod, args)
	case "MsDialog":
		return v.callMsDialogMethod(obj, upperMethod, args)
	case "LLM":
		return v.callLLMMethod(obj, upperMethod, args)
	case "MCPServer":
		return v.callMCPServerMethod(obj, upperMethod, args)
	case "WSRestServer":
		return v.callWSRestServerMethod(obj, upperMethod, args)
	case "TMailMessage":
		return v.callTMailMessageMethod(obj, upperMethod, args)
	case "DbConnection":
		return v.callDbConnectionMethod(obj, upperMethod, args)
	case "FWExecStatement", "FWPreparedStatement":
		return v.callL6StmtMethod(obj, upperMethod, args)
	case "TRPC":
		return v.callTRPCMethod(obj, upperMethod, args)
	case "Tensor":
		return v.callTensorMethod(obj, upperMethod, args)
	case "Variable":
		return v.callVariableMethod(obj, upperMethod, args)
	case "SGD":
		return v.callSGDMethod(obj, upperMethod, args)
	case "Adam":
		return v.callAdamMethod(obj, upperMethod, args)
	case "Linear":
		return v.callLinearMethod(obj, upperMethod, args)
	case "Embedding":
		return v.callEmbeddingMethod(obj, upperMethod, args)
	case "TRunDll":
		return v.callTRunDllMethod(obj, upperMethod, args)
	case "TPBKDF2":
		return v.callTPBKDF2Method(obj, upperMethod, args)
	case "TJWT":
		return v.callTJWTMethod(obj, upperMethod, args)
	case "TAMQP":
		return v.callTAMQPMethod(obj, upperMethod, args)
	case "THASHMAP":
		return v.callTHashMapMethod(obj, upperMethod, args)
	case "TJSONPARSER":
		return v.callTJsonParserMethod(obj, upperMethod, args)
	case "TUNICODE":
		return v.callTUnicodeMethod(obj, upperMethod, args)
	case "TFTPCLIENT":
		return v.callTFtpClientMethod(obj, upperMethod, args)
	case "TGRPC":
		return v.callTGrpcMethod(obj, upperMethod, args)
	case "FWTOTVSLINKCLIENT":
		return v.callFwTotvsLinkClientMethod(obj, upperMethod, args)
	case "GRPCSERVER":
		return v.callGRPCServerMethod(obj, upperMethod, args)
	default:
		// Classe nativa registrada via registerNativeBase (Tasks 7/8 do plano
		// PO-UI): o estado nativo pode atender o método por conta própria,
		// sem caso próprio neste switch.
		if h, ok := nativeBaseHandler(obj); ok {
			res, err := h.NativeCallMethod(v, obj, upperMethod, args)
			if err != nil {
				return err
			}
			v.push(res)
			return nil
		}
		return errSemMetodo(obj, method)
	}
}

// args não é usado (ErrorClass:New() não recebe parâmetro; as propriedades
// Description/GenCode/Severity são setadas via property access, não pelo
// construtor) — mantido por uniformidade com os demais dispatchers.
func (v *VM) callErrorClassMethod(obj *advplrt.ObjectValue, method string, _ []advplrt.Value) error {
	switch method {
	case "NEW":
		v.push(obj)
		return nil
	default:
		return errSemMetodo(obj, method)
	}
}

// jsonToAdvplValue converte o resultado de json.Unmarshal (interface{}: nil,
// bool, float64, string, []interface{}, map[string]interface{}) para a árvore
// de advplrt.Value equivalente — objetos aninhados viram *ObjectValue classe
// "JsonObject" (suporta oJ["chave"]["sub"]), arrays viram *ArrayValue 1-based.
func jsonToAdvplValue(val interface{}) advplrt.Value {
	switch t := val.(type) {
	case nil:
		return advplrt.Nil
	case bool:
		return advplrt.NewBool(t)
	case float64:
		return advplrt.NewNumber(t)
	case string:
		return advplrt.NewString(t)
	case []interface{}:
		elems := make([]advplrt.Value, len(t))
		for i, e := range t {
			elems[i] = jsonToAdvplValue(e)
		}
		return advplrt.NewArray(elems)
	case map[string]interface{}:
		obj := advplrt.NewObject("JsonObject", nil)
		for k, v := range t {
			obj.SetProp(k, jsonToAdvplValue(v))
		}
		return obj
	default:
		return advplrt.Nil
	}
}

func (v *VM) callJsonObjectMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	switch method {
	case "TOSTRING", "TOJSON":
		var sb strings.Builder
		jsonTexto(&sb, obj)
		v.push(advplrt.NewString(sb.String()))
		return nil
	case "HASPROPERTY":
		if len(args) > 0 {
			if s, ok := args[0].(*advplrt.StringValue); ok {
				// Case-sensitive, consistente com o bracket (oJ[k]), SetProp,
				// DelName e GetNames — todo o namespace de chaves JSON.
				_, exists := obj.Props[s.Val]
				v.push(advplrt.NewBool(exists))
				return nil
			}
		}
		v.push(advplrt.False)
		return nil
	case "FROMJSON":
		// Como no Protheus: Nil quando leu o JSON, texto do erro quando não
		// (antes .T./.F.; código escrito para o Protheus, que testa
		// ValType(xErr) == "C", nunca via o erro).
		if len(args) > 0 {
			// Objeto Json já materializado (ex.: retorno de outro serviço
			// TLPP): copia as chaves em vez de exigir texto JSON — o corpus
			// encadeia `jResposta:fromJson(oService:getAll())` assim.
			if src, ok := advplrt.Deref(args[0]).(*advplrt.ObjectValue); ok {
				obj.Props = make(map[string]advplrt.Value, len(src.Props))
				obj.Keys = obj.Keys[:0]
				for _, k := range src.Keys {
					obj.SetProp(k, src.Props[k])
				}
				v.push(advplrt.Nil)
				return nil
			}
			if s, ok := args[0].(*advplrt.StringValue); ok {
				var parsed interface{}
				if err := json.Unmarshal([]byte(s.Val), &parsed); err != nil {
					v.push(advplrt.NewString("JSON invalido: " + err.Error()))
					return nil
				}
				root, ok := parsed.(map[string]interface{})
				if !ok {
					// Top-level JSON não é objeto (ex.: array ou escalar) — não há
					// como popular Props/Keys de obj; devolve o erro sem mutar.
					v.push(advplrt.NewString("JSON invalido: o texto nao e' um objeto"))
					return nil
				}
				obj.Props = make(map[string]advplrt.Value, len(root))
				obj.Keys = obj.Keys[:0]
				for k, val := range root {
					obj.SetProp(k, jsonToAdvplValue(val))
				}
				v.push(advplrt.Nil)
				return nil
			}
		}
		v.push(advplrt.NewString("JSON invalido: parametro nao e' texto"))
		return nil
	case "GETNAMES":
		// Ordem de inserção das chaves (mesma semântica do native GetNames).
		elems := make([]advplrt.Value, len(obj.Keys))
		for i, k := range obj.Keys {
			elems[i] = advplrt.NewString(k)
		}
		v.push(advplrt.NewArray(elems))
		return nil
	case "DELNAME":
		if len(args) > 0 {
			if s, ok := args[0].(*advplrt.StringValue); ok {
				// Chave case-sensitive, consistente com SetProp/bracket (semântica JSON).
				if obj.DelProp(s.Val) {
					v.push(advplrt.True)
					return nil
				}
			}
		}
		v.push(advplrt.False)
		return nil
	case "GETJSONTEXT":
		if len(args) > 0 {
			if s, ok := args[0].(*advplrt.StringValue); ok {
				key := strings.ToUpper(s.Val)
				if val, exists := obj.Props[key]; exists {
					v.push(advplrt.NewString(advplrt.ToString(val)))
					return nil
				}
			}
		}
		v.push(advplrt.NewString("NULL"))
		return nil
	case "NEW":
		v.push(obj)
		return nil
	default:
		return v.l8dJsonObject(obj, method, args)
	}
}

// jsonTexto serializa um valor X-Polio como JSON compacto: objetos na ordem
// de inserção das chaves, arrays e objetos aninhados de verdade, texto
// escapado e números sem notação científica até 1e21.
func jsonTexto(sb *strings.Builder, val advplrt.Value) {
	switch x := val.(type) {
	case nil, *advplrt.NilValue:
		sb.WriteString("null")
	case *advplrt.ObjectValue:
		sb.WriteByte('{')
		for i, k := range x.Keys {
			if i > 0 {
				sb.WriteByte(',')
			}
			jsonEscalar(sb, k)
			sb.WriteByte(':')
			jsonTexto(sb, x.Props[k])
		}
		sb.WriteByte('}')
	case *advplrt.ArrayValue:
		sb.WriteByte('[')
		for i, e := range x.Elements {
			if i > 0 {
				sb.WriteByte(',')
			}
			jsonTexto(sb, e)
		}
		sb.WriteByte(']')
	default:
		jsonEscalar(sb, advplValueToJSON(val))
	}
}

// jsonEscalar escreve um escalar em JSON sem escapar <, > e & (o ToJson do
// xBase não escapa). NaN/Inf não existem em JSON e saem null.
func jsonEscalar(sb *strings.Builder, x any) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if enc.Encode(x) != nil {
		sb.WriteString("null")
		return
	}
	sb.Write(bytes.TrimSuffix(b.Bytes(), []byte("\n")))
}

// args não é usado por design: a convenção deste VM é sempre construir com
// ClassName() vazio e inicializar via :New(args) chamado à parte (ver
// comentário "Don't auto-call constructor" mais abaixo) — os args de
// OP_NEW_INSTANCE são descartados aqui de propósito.
func (v *VM) newInstance(className string, _ []advplrt.Value) error {
	cls, ok := v.classes[className]
	if !ok {
		// Check if it's a known framework class
		upperName := strings.ToUpper(className)
		if _, ok := poClasses[upperName]; ok {
			v.push(newPoObject(upperName))
			return nil
		}
		// Classe nativa registrada via registerNativeBase (ex_library do
		// plano PO-UI): instância direta da base recebe o estado nativo.
		if def, ok := lookupNativeBase(upperName); ok {
			obj := advplrt.NewObject(def.name, nil)
			if def.factory != nil {
				obj.Native = def.factory()
			}
			v.push(obj)
			return nil
		}
		if obj, ok := v.builtinNativeObject(upperName); ok {
			v.push(obj)
			return nil
		}
		return fmt.Errorf("unknown class: %s", className)
	}

	obj := advplrt.NewObject(className, cls)

	// Initialize properties with defaults
	for propName, propType := range cls.Properties {
		obj.Props[strings.ToUpper(propName)] = defaultValueForType(propType)
	}

	// Classe de usuário com raiz nativa (`Class X FROM FWAdapterBaseV2`):
	// a instância carrega o estado nativo da raiz em obj.Native, e os métodos
	// que o bytecode não define caem nela via callNativeMethod. A fábrica
	// registrada via registerNativeBase tem precedência; sem ela, raízes
	// built-in stateful (FWMBrowse, WSRestServer...) recebem o mesmo
	// obj.Native que a instanciação direta criaria — esses estados nascem
	// no construtor, não no :New.
	if root := v.rootNativeClass(className); root != "" {
		if def, ok := lookupNativeBase(strings.ToUpper(root)); ok && def.factory != nil {
			obj.Native = def.factory()
		} else if builtin, ok := v.builtinNativeObject(strings.ToUpper(root)); ok {
			obj.Native = builtin.Native
			// Props pré-semeadas da base (ex.: ErrorClass DESCRIPTION/GENCODE)
			// valem como default da subclasse — SetProp só preenche chave
			// ausente, então um Data/Property declarado na subclasse vence.
			// Os valores são frescos por chamada de builtinNativeObject.
			for k, val := range builtin.Props {
				if _, exists := obj.Props[k]; !exists {
					obj.SetProp(k, val)
				}
			}
		}
	}

	// Don't auto-call constructor here - :New() will be called explicitly
	// via CALL_METHOD if the code does Calculator():New()
	v.push(obj)
	return nil
}

// builtinNativeObject instancia uma classe nativa embutida da VM (as mesmas
// que newInstance reconhece pelo nome em maiúsculas). Devolve (nil, false)
// para nomes desconhecidos. Compartilhada por newInstance (instanciação
// direta) e pela herança de raiz nativa — que aproveita apenas o .Native.
func (v *VM) builtinNativeObject(upperName string) (*advplrt.ObjectValue, bool) {
	switch upperName {
	case "JSONOBJECT":
		return advplrt.NewObject("JsonObject", nil), true
	case "FWGRIDPROCESS":
		return newGridObject(), true
	case "FWMBROWSE":
		return newBrowseObject(), true
	case "LLM":
		return newLLMObject(), true
	case "MCPSERVER":
		return newMCPServerObject(), true
	case "WSRESTSERVER":
		return newWSRestServerObject(), true
	case "TMAILMESSAGE":
		return newTMailMessageObject(), true
	case "DBCONNECTION":
		return newDbConnectionObject(), true
	case "FWEXECSTATEMENT":
		return newFWExecStatementObject(), true
	case "FWPREPAREDSTATEMENT":
		return newFWPreparedStatementObject(), true
	case "TENSOR":
		return newTensorObject(), true
	case "VARIABLE":
		return newVariableObject(), true
	case "SGD":
		return newSGDObject(), true
	case "ADAM":
		return newAdamObject(), true
	case "LINEAR":
		return newLinearObject(), true
	case "EMBEDDING":
		return newEmbeddingObject(), true
	case "TRUNDLL":
		return newDllObject(), true
	case "TPBKDF2":
		return newPBKDF2Object(), true
	case "TJWT":
		return newJWTObject(), true
	case "TAMQP":
		return newAMQPObject(), true
	case "THASHMAP":
		return newTHashMapObject(), true
	case "TJSONPARSER":
		return newTJsonParserObject(), true
	case "TUNICODE":
		return newTUnicodeObject(), true
	case "TFTPCLIENT":
		return newFTPClientObject(), true
	case "TGRPC":
		return newTGrpcObject(), true
	case "FWTOTVSLINKCLIENT":
		return newSmartlinkObject(), true
	case "GRPCSERVER":
		return newGRPCServerObject(), true
	case "ERRORCLASS":
		obj := advplrt.NewObject("ErrorClass", nil)
		obj.Props["DESCRIPTION"] = advplrt.NewString("")
		obj.Props["GENCODE"] = advplrt.NewNumber(0)
		return obj, true
	case "FWFORMMODEL":
		return newMvcModelObject("FWFormModel"), true
	case "MPFORMMODEL":
		return newMvcModelObject("MPFormModel"), true
	case "FWFORMVIEW":
		return newMvcViewObject(), true
	case "FWFORMBROWSE":
		obj := advplrt.NewObject("FWFormBrowse", nil)
		obj.Props["NAME"] = advplrt.NewString("")
		obj.Props["_BROWSEID"] = advplrt.NewNumber(0)
		return obj, true
	case "FWWIZARDCONTROL":
		obj := advplrt.NewObject("FWWizardControl", nil)
		obj.Props["NAME"] = advplrt.NewString("")
		obj.Props["TITLE"] = advplrt.NewString("")
		obj.Props["CURRENTSTEP"] = advplrt.NewNumber(0)
		return obj, true
	case "FWDYNDIALOG":
		obj := advplrt.NewObject("FWDynDialog", nil)
		obj.Props["NAME"] = advplrt.NewString("")
		obj.Props["TITLE"] = advplrt.NewString("")
		return obj, true
	case "FWPANEL":
		obj := advplrt.NewObject("FWPanel", nil)
		obj.Props["NAME"] = advplrt.NewString("")
		return obj, true
	case "FWGROUPBOX":
		obj := advplrt.NewObject("FWGroupBox", nil)
		obj.Props["NAME"] = advplrt.NewString("")
		obj.Props["TITLE"] = advplrt.NewString("")
		return obj, true
	case "FWTABS":
		obj := advplrt.NewObject("FWTabs", nil)
		obj.Props["NAME"] = advplrt.NewString("")
		obj.Props["ACTIVETAB"] = advplrt.NewNumber(0)
		return obj, true
	case "FWSPLITTER":
		obj := advplrt.NewObject("FWSplitter", nil)
		obj.Props["NAME"] = advplrt.NewString("")
		obj.Props["ORIENTATION"] = advplrt.NewString("")
		return obj, true
	case "FWTREEVIEW":
		obj := advplrt.NewObject("FWTreeView", nil)
		obj.Props["NAME"] = advplrt.NewString("")
		return obj, true
	case "FWLISTVIEW":
		obj := advplrt.NewObject("FWListView", nil)
		obj.Props["NAME"] = advplrt.NewString("")
		obj.Props["VIEWSTYLE"] = advplrt.NewString("REPORT")
		return obj, true
	}
	return nil, false
}

func (v *VM) callConstructor(className string, obj *advplrt.ObjectValue, args []advplrt.Value) error {
	funcName := v.findMethod(className, "NEW")
	if funcName == "" {
		return nil
	}
	info := v.bc.Functions[funcName]
	locals := newLocals(info.NumLocals)
	locals[0] = obj
	for i := 0; i < len(args) && i+1 < info.NumParams; i++ {
		locals[i+1] = args[i]
	}
	frame := &CallFrame{
		FuncName:  funcName,
		Code:      v.bc.Code,
		IP:        info.Offset,
		Locals:    locals,
		StackBase: len(v.stack),
		Self:      obj,
		IsMethod:  true,
	}
	v.frames = append(v.frames, frame)
	v.current = frame
	return nil
}

func defaultValueForType(typeName string) advplrt.Value {
	switch strings.ToUpper(typeName) {
	case "NUMERIC", "INTEGER", "DOUBLE", "DECIMAL", "FLOAT":
		return advplrt.NewNumber(0)
	case "CHARACTER", "CHAR", "STRING":
		return advplrt.NewString("")
	case "LOGICAL", "BOOLEAN":
		return advplrt.False
	case "DATE":
		return advplrt.NewDate(timeZero())
	case "ARRAY":
		return advplrt.NewArray([]advplrt.Value{})
	default:
		return advplrt.Nil
	}
}

func timeZero() time.Time {
	return time.Time{}
}

// MVC registration methods
func (v *VM) registerMVCModel(model *mvc.FWFormModel) int {
	id := v.mvcNextID
	v.mvcNextID++
	v.mvcModels[id] = model
	return id
}

func (v *VM) getMVCModel(id int) *mvc.FWFormModel {
	return v.mvcModels[id]
}

func (v *VM) registerMVCView(view *mvc.FWFormView) int {
	id := v.mvcNextID
	v.mvcNextID++
	v.mvcViews[id] = view
	return id
}

func (v *VM) getMVCView(id int) *mvc.FWFormView {
	return v.mvcViews[id]
}

func (v *VM) registerMVCBrowse(browse *mvc.FWFormBrowse) int {
	id := v.mvcNextID
	v.mvcNextID++
	v.mvcBrowses[id] = browse
	return id
}

func (v *VM) getMVCBrowse(id int) *mvc.FWFormBrowse {
	return v.mvcBrowses[id]
}

// callBlockSync avalia um CodeBlockValue no VM atual (sem spawnar worker) e
// retorna o valor de retorno do bloco. Usado por natives de ordem superior
// (ASort/AEval/AScan com bloco). Roda um loop aninhado que executa instruções
// até o frame do bloco retornar (profundidade de frames volta ao base).
// O bloco pode capturar Locais do escopo envolvente (closures via Upvalues).
func (v *VM) callBlockSync(cb advplrt.Value, args ...advplrt.Value) (advplrt.Value, error) {
	block, ok := cb.(*advplrt.CodeBlockValue)
	if !ok {
		return advplrt.Nil, fmt.Errorf("valor não é um bloco de código")
	}
	info, ok := v.bc.Functions[block.FuncName]
	if !ok {
		return advplrt.Nil, fmt.Errorf("codeblock function %s not found", block.FuncName)
	}
	locals := newLocals(info.NumLocals)
	locals[0] = cb // convenção: locals[0] = o próprio bloco (self)
	for i := 0; i < len(args) && i+1 < info.NumParams; i++ {
		locals[i+1] = args[i]
	}
	baseDepth := len(v.frames)
	savedCurrent := v.current
	frame := &CallFrame{
		FuncName:  block.FuncName,
		Code:      v.bc.Code,
		IP:        info.Offset,
		Locals:    locals,
		StackBase: len(v.stack),
		ArgCount:  len(args), // PCount() dentro do bloco ({|u| If(PCount() > 0, x := u, x)})
	}
	v.frames = append(v.frames, frame)
	v.current = frame

	for len(v.frames) > baseDepth {
		if v.current == nil || v.current.IP >= len(v.current.Code) {
			break
		}
		instr := v.current.Code[v.current.IP]
		v.current.IP++
		if err := v.execute(instr); err != nil {
			if v.catchAbove(err, baseDepth) {
				continue
			}
			v.unwindFramesTo(baseDepth)
			v.current = savedCurrent
			return advplrt.Nil, err
		}
		if instr.Op == compiler.OP_HALT {
			break
		}
	}
	if len(v.frames) > baseDepth {
		v.unwindFramesTo(baseDepth)
	}
	v.current = savedCurrent
	if len(v.stack) > 0 {
		return v.pop(), nil
	}
	return advplrt.Nil, nil
}

// blockSelf devolve o CodeBlockValue em execução (self = Locals[0] do frame do
// bloco), usado pelos opcodes de upvalue para achar os slots capturados.
func (v *VM) blockSelf() advplrt.Value {
	if v.current != nil && len(v.current.Locals) > 0 {
		return v.current.Locals[0]
	}
	return advplrt.Nil
}

// restoreDynFrame desfaz (LIFO) todos os bindings dinâmicos (Private/Public)
// declarados no frame f, restaurando o valor anterior sombreado (ou
// removendo a chave, se não havia binding anterior). Deve ser chamado para
// TODO frame descartado da pilha, seja por retorno normal (doReturn) seja
// por qualquer caminho de desenrolamento por erro (callBlockSync,
// handleCatch), para que o dynEnv nunca fique com bindings órfãos de um
// frame que já não existe.
func (v *VM) restoreDynFrame(f *CallFrame) {
	for i := len(f.dynRestore) - 1; i >= 0; i-- {
		b := f.dynRestore[i]
		if b.had {
			v.dynEnv[b.name] = b.prev
		} else {
			delete(v.dynEnv, b.name)
		}
	}
	f.dynRestore = nil
}

// unwindFramesTo descarta v.frames[baseDepth:] em ordem LIFO (do topo até
// baseDepth+1), restaurando os bindings dinâmicos de cada frame descartado
// via restoreDynFrame, e então trunca v.frames para baseDepth. Usado pelos
// caminhos de desistência de frame que não passam por doReturn (ex.: erro
// dentro de callBlockSync).
func (v *VM) unwindFramesTo(baseDepth int) {
	for i := len(v.frames) - 1; i >= baseDepth; i-- {
		v.restoreDynFrame(v.frames[i])
	}
	if len(v.frames) > baseDepth {
		v.frames = v.frames[:baseDepth]
	}
}

func (v *VM) doReturn(val advplrt.Value) error {
	// Pop frame
	oldFrame := v.current
	if err := v.tranOnReturn(); err != nil {
		return err
	}
	// restaura os bindings dinâmicos (Private/Public) criados neste frame
	v.restoreDynFrame(oldFrame)
	v.frames = v.frames[:len(v.frames)-1]
	if len(v.frames) > 0 {
		v.current = v.frames[len(v.frames)-1]
	} else {
		v.current = nil
	}
	// Trim stack to frame base
	if len(v.stack) > oldFrame.StackBase {
		v.stack = v.stack[:oldFrame.StackBase]
	}
	v.push(val)
	return nil
}

// chaveProp: chave de Props para o acesso por propriedade (o:nome). Classes
// guardam em maiúsculas; objetos JSON (literal {"k": v} e JsonObject) guardam
// a chave como escrita, então o:nome acha a chave existente sem diferenciar
// maiúsculas (e a atualiza, sem criar duplicata).
func chaveProp(o *advplrt.ObjectValue, nome string) string {
	up := strings.ToUpper(nome)
	if _, ok := o.Props[up]; ok || (o.ClassName != "json" && o.ClassName != "JsonObject") {
		return up
	}
	for _, k := range o.Keys {
		if strings.EqualFold(k, nome) {
			return k
		}
	}
	return up
}

func splitFieldRef(ref string) (alias, field string) {
	if i := strings.Index(ref, "->"); i > 0 {
		return ref[:i], ref[i+2:]
	}
	return "", ref
}

// withArea roda fn com a área do alias selecionada e volta para a área
// corrente (os engines guardam a posição de cada área).
// ponytail: cada troca relê a tabela inteira no engine local; cache por
// área com invalidação em escrita quando o custo aparecer.
// selectImplicit troca de área sem reler a tabela quando o engine sabe
// (SelectAreaCached): ALIAS->CAMPO, ALIAS->(expr), RecLock(cAlias).
// selectImplicit seleciona a área de ALIAS->campo / ALIAS->(expr) sem
// DbSelectArea. Como no Protheus, a área assim aberta ganha número no
// Select (medido: SA2->A2_COD dá Select("SA2") > 0).
func (v *VM) selectImplicit(alias string) error {
	fis := v.physAlias(alias)
	var err error
	if e, ok := v.dbEngine.(interface{ SelectAreaCached(string) error }); ok {
		err = e.SelectAreaCached(fis)
	} else {
		err = v.dbEngine.SelectArea(fis)
	}
	if err == nil {
		v.l6stAbre(alias)
	}
	return err
}

// areaFechada: a área do alias foi fechada dentro de ALIAS->(expr) — ao sair
// da expressão não se volta para ela (medido: (cA)->(DbCloseArea()) com cA
// corrente deixa Alias() vazio, não reabre a área).
func (v *VM) areaFechada(alias string) {
	if alias == "" {
		return
	}
	for i, p := range v.areaStack {
		if strings.EqualFold(p, alias) {
			v.areaStack[i] = ""
		}
	}
}

func (v *VM) withArea(alias string, fn func() error) error {
	if alias == "" || strings.EqualFold(alias, v.currentAlias) {
		return fn()
	}
	prev := v.currentAlias
	if err := v.selectImplicit(alias); err != nil {
		return err
	}
	err := fn()
	if prev != "" {
		if e2 := v.selectImplicit(prev); err == nil {
			err = e2
		}
	}
	return err
}
