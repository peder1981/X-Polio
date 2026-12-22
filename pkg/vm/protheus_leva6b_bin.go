package vm

import (
	"errors"
	"path/filepath"
	"strings"
	"sync"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 6b — grupo bin: funções internas do AppServer.

// ErrQuit é o fim do programa pedido por __Quit(). Não é capturável por
// Try/Catch; quem roda a VM trata como saída normal.
var ErrQuit = errors.New("__Quit: programa encerrado")

type l6bSpfRec struct {
	k   [3]string
	m   string
	del bool
}

// l6bSpf guarda os arquivos SPF (profile/ajuda do sistema: três chaves e um
// memo por registro) em memória, por nome em maiúsculas. Só a medição do
// Protheus para arquivo existente/inexistente e ordem inválida é confirmada;
// o resto (recno devolvido, retorno de GetFields/Update/Delete) é inferido
// do uso nos fontes: valor < 0 é falha.
var l6bSpf = struct {
	mu sync.Mutex
	f  map[string][]l6bSpfRec
}{f: map[string][]l6bSpfRec{}}

var l6bSysErr sync.Map // *VM -> bloco de SysErrorBlock

func l6bSpfNome(args []advplrt.Value, i int) string {
	return strings.ToUpper(strings.TrimSpace(getArgString(args, i, "")))
}

func (v *VM) registerLeva6bBin(n map[string]nativeFn) {
	num := func(x int) (advplrt.Value, error) { return advplrt.NewNumber(float64(x)), nil }

	// SPF_CanOpen(cArq) -> 0 se o arquivo existe, -1 se não (medido).
	n["SPF_CANOPEN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		l6bSpf.mu.Lock()
		defer l6bSpf.mu.Unlock()
		if _, ok := l6bSpf.f[l6bSpfNome(args, 0)]; ok {
			return num(0)
		}
		return num(-1)
	}
	n["SPF_CLOSE"] = func(args []advplrt.Value) (advplrt.Value, error) { return num(0) }

	// SPF_Seek(cArq, cChave, nOrdem) -> recno (>0) ou -1 (medido: arquivo
	// inexistente, ordem fora de 1..3 e chave ausente dão -1).
	n["SPF_SEEK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ord := int(advplrt.ToFloat(getArg(args, 2)))
		chave := strings.TrimSpace(getArgString(args, 1, ""))
		l6bSpf.mu.Lock()
		defer l6bSpf.mu.Unlock()
		if ord < 1 || ord > 3 {
			return num(-1)
		}
		for i, r := range l6bSpf.f[l6bSpfNome(args, 0)] {
			if !r.del && strings.TrimSpace(r.k[ord-1]) == chave {
				return num(i + 1)
			}
		}
		return num(-1)
	}

	// SPF_GoTop(cArq, nOrdem) -> recno do primeiro registro, 0 sem registro
	// ou sem arquivo; ordem 0 -> -1 (medido sobre arquivo vazio).
	n["SPF_GOTOP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ord := int(advplrt.ToFloat(getArg(args, 1)))
		if ord < 1 {
			return num(-1)
		}
		l6bSpf.mu.Lock()
		defer l6bSpf.mu.Unlock()
		for i, r := range l6bSpf.f[l6bSpfNome(args, 0)] {
			if !r.del {
				return num(i + 1)
			}
		}
		return num(0)
	}

	// SPF_Insert(cArq, cChave1, cChave2, cChave3, cMemo) -> recno novo; -1
	// com nome vazio. Cria o arquivo se não existe.
	n["SPF_INSERT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		nome := l6bSpfNome(args, 0)
		if nome == "" {
			return num(-1)
		}
		l6bSpf.mu.Lock()
		defer l6bSpf.mu.Unlock()
		r := l6bSpfRec{m: getArgString(args, 4, "")}
		for i := 0; i < 3; i++ {
			r.k[i] = getArgString(args, i+1, "")
		}
		l6bSpf.f[nome] = append(l6bSpf.f[nome], r)
		return num(len(l6bSpf.f[nome]))
	}

	// SPF_Update(cArq, nRecno, cChave1, cChave2, cChave3, cMemo) -> recno, ou -1.
	n["SPF_UPDATE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		nome := l6bSpfNome(args, 0)
		rec := int(advplrt.ToFloat(getArg(args, 1)))
		l6bSpf.mu.Lock()
		defer l6bSpf.mu.Unlock()
		recs := l6bSpf.f[nome]
		if rec < 1 || rec > len(recs) || recs[rec-1].del {
			return num(-1)
		}
		for i := 0; i < 3; i++ {
			recs[rec-1].k[i] = getArgString(args, i+2, "")
		}
		recs[rec-1].m = getArgString(args, 5, "")
		return num(rec)
	}

	// SPF_Delete(cArq, nRecno) -> 0 ou -1.
	n["SPF_DELETE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		rec := int(advplrt.ToFloat(getArg(args, 1)))
		l6bSpf.mu.Lock()
		defer l6bSpf.mu.Unlock()
		recs := l6bSpf.f[l6bSpfNome(args, 0)]
		if rec < 1 || rec > len(recs) || recs[rec-1].del {
			return num(-1)
		}
		recs[rec-1].del = true
		return num(0)
	}

	// SPF_GetFields(cArq, nRecno, @cChave1, @cChave2, @cChave3, @cMemo) -> 0
	// e preenche os campos; -1 se o registro não existe (o Protheus derruba
	// a thread nesse caso, sem erro capturável).
	n["SPF_GETFIELDS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		rec := int(advplrt.ToFloat(getArg(args, 1)))
		l6bSpf.mu.Lock()
		recs := l6bSpf.f[l6bSpfNome(args, 0)]
		if rec < 1 || rec > len(recs) || recs[rec-1].del {
			l6bSpf.mu.Unlock()
			return num(-1)
		}
		r := recs[rec-1]
		l6bSpf.mu.Unlock()
		for i := 0; i < 3; i++ {
			v.gravaRefArg(i+2, advplrt.NewString(r.k[i]))
		}
		v.gravaRefArg(5, advplrt.NewString(r.m))
		return num(0)
	}

	// SysErrorBlock([bBloco]) -> bloco anterior (medido: devolve bloco, e
	// com argumento devolve o anterior).
	n["SYSERRORBLOCK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		prev, ok := l6bSysErr.Load(v)
		if !ok {
			b, err := v.evalMacroString("{|e| Break(e)}")
			if err != nil {
				return advplrt.Nil, err
			}
			prev = b
		}
		if len(args) > 0 {
			l6bSysErr.Store(v, args[0])
		} else {
			l6bSysErr.Store(v, prev)
		}
		return prev.(advplrt.Value), nil
	}

	// __Quit() encerra o programa sem passar por Recover (medido: a thread
	// termina e nada depois executa).
	n["__QUIT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v.fault = ErrQuit
		return advplrt.Nil, nil
	}

	// JobInfo() -> vetor de jobs; cada linha tem 7 posições {cNome, cAmbiente,
	// 5 contadores} (medido). Sem pool de jobs no X-Polio: uma linha só, a da
	// própria execução, com os contadores de uma thread ativa (inferido).
	n["JOBINFO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		env := "P12"
		if r, err := v.callNat("GETENVSERVER"); err == nil && advplrt.ToString(r) != "" {
			env = advplrt.ToString(r)
		}
		row := []advplrt.Value{advplrt.NewString("MAIN"), advplrt.NewString(env)}
		for _, c := range []float64{1, 0, 1, 1, 0} {
			row = append(row, advplrt.NewNumber(c))
		}
		return advplrt.NewArray([]advplrt.Value{advplrt.NewArray(row)}), nil
	}

	// __DbApp(cArq, ...): anexa à área corrente os registros do arquivo/alias
	// (colunas em comum, como DBTblCopy). Sem área em uso dá erro capturável
	// (no Protheus a thread cai). Filtros (aFields, bFor, bWhile, nNext,
	// nRec, lRest) ainda não são aplicados.
	n["__DBAPP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if v.currentAlias == "" {
			return advplrt.Nil, advplrt.NewError("__DbApp: não há área de trabalho em uso")
		}
		src := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
		if src == "" {
			return advplrt.Nil, advplrt.NewError("__DbApp: arquivo de origem não informado")
		}
		if b := filepath.Base(strings.ReplaceAll(src, "\\", "/")); b != "" {
			src = strings.TrimSuffix(b, filepath.Ext(b))
		}
		s := v.dbGenStateFor()
		s.mu.Lock()
		if p, ok := s.physTable[src]; ok {
			src = p
		}
		s.mu.Unlock()
		r, err := v.callNat("DBTBLCOPY", advplrt.NewString(src), advplrt.NewString(v.dbGenPhysTable()))
		if err != nil {
			return advplrt.Nil, catchable(err)
		}
		if b, ok := r.(*advplrt.BoolValue); ok && !b.Val {
			return advplrt.Nil, advplrt.NewError("__DbApp: não foi possível anexar de " + src)
		}
		return advplrt.Nil, nil
	}
}
