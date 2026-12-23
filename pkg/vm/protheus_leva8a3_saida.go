package vm

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Saída de console do Clipper (leva 8, frente A3): SET CONSOLE, SET
// ALTERNATE [TO arq], SET PRINTER [TO arq] e SET EXTRA (o TO FILE do LIST),
// como o std.ch do Protheus manda: Set(_SET_ALTFILE, arq, lAdd) abre o
// arquivo e Set(_SET_ALTERNATE, .T.) liga a cópia da saída para ele. Vale
// para ?/??, QOut/QQOut, LIST/DISPLAY e TYPE (o que passa por saidaTexto). A
// extensão padrão (.txt no ALTERNATE, .prn no PRINTER e no EXTRA) é a do
// Clipper/Harbour; a do Protheus não foi medida.

// a3Estado: estado de saída e dos GETs do READ de uma VM.
type a3Estado struct {
	mu           sync.Mutex
	readPendente *webDialog // @ ... GET fora de diálogo, à espera do READ
	xmlErro      int        // XMLError(): resultado do último XMLStr/XMLFile

	semConsole                         bool // SET CONSOLE OFF
	alternate, impressoraLigada, extra bool
	arqAlt, arqPrn, arqExtra           string
	wAlt, wPrn, wExtra                 *os.File
}

func (v *VM) saida() *a3Estado {
	if v.a3 == nil {
		v.a3 = &a3Estado{}
	}
	return v.a3
}

// liga põe o indicador em .T. e devolve a função que restaura o anterior.
func (s *a3Estado) liga(b *bool) func() {
	s.mu.Lock()
	ant := *b
	*b = true
	s.mu.Unlock()
	return func() {
		s.mu.Lock()
		*b = ant
		s.mu.Unlock()
	}
}

// abreExtra: o TO FILE do LIST/DISPLAY. Abre o arquivo extra e liga a cópia;
// a função devolvida fecha e restaura o estado anterior.
func (s *a3Estado) abreExtra(nome string) (func(), error) {
	s.mu.Lock()
	antLig, antArq, antW := s.extra, s.arqExtra, s.wExtra
	s.mu.Unlock()
	w, arq, err := a3AbreSaida(nome, ".txt", false)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.extra, s.arqExtra, s.wExtra = true, arq, w
	s.mu.Unlock()
	return func() {
		s.mu.Lock()
		_ = s.wExtra.Close()
		s.extra, s.arqExtra, s.wExtra = antLig, antArq, antW
		s.mu.Unlock()
	}, nil
}

// a3AbreSaida cria (ou, com lAdd, acrescenta a) o arquivo de saída.
func a3AbreSaida(nome, ext string, adiciona bool) (*os.File, string, error) {
	nome = strings.TrimSpace(nome)
	if filepath.Ext(nome) == "" {
		nome += ext
	}
	flag := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	if adiciona {
		flag = os.O_CREATE | os.O_WRONLY | os.O_APPEND
	}
	f, err := os.OpenFile(normPath(nome), flag, 0o644)
	if err != nil {
		return nil, "", advplrt.NewError("não abriu o arquivo de saída " + nome + ": " + err.Error())
	}
	return f, nome, nil
}

// escreve copia o texto para os arquivos ligados; devolve se o console
// também recebe.
func (s *a3Estado) escreve(txt string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, d := range []struct {
		lig bool
		w   *os.File
	}{{s.alternate, s.wAlt}, {s.impressoraLigada, s.wPrn}, {s.extra, s.wExtra}} {
		if d.lig && d.w != nil {
			_, _ = d.w.WriteString(strings.ReplaceAll(txt, "\n", "\r\n"))
		}
	}
	return !s.semConsole
}

// trocaArquivo: Set(_SET_ALTFILE / _SET_PRINTFILE / _SET_EXTRAFILE, cArq,
// lAdd) — fecha o arquivo atual e abre o novo ("" só fecha). Devolve o nome
// anterior.
func (s *a3Estado) trocaArquivo(w **os.File, arq *string, novo advplrt.Value, adiciona bool, ext string) (advplrt.Value, error) {
	s.mu.Lock()
	ant := *arq
	s.mu.Unlock()
	if novo == nil || advplrt.IsNil(novo) {
		return advplrt.NewString(ant), nil
	}
	nome := strings.TrimSpace(advplrt.ToString(novo))
	var f *os.File
	var err error
	if nome != "" {
		if f, nome, err = a3AbreSaida(nome, ext, adiciona); err != nil {
			return advplrt.NewString(ant), err
		}
	}
	s.mu.Lock()
	if *w != nil {
		_ = (*w).Close()
	}
	*w, *arq = f, nome
	s.mu.Unlock()
	return advplrt.NewString(ant), nil
}

func (s *a3Estado) trocaLogico(b *bool, novo advplrt.Value, inverso bool) advplrt.Value {
	s.mu.Lock()
	defer s.mu.Unlock()
	ant := *b != inverso
	if novo != nil && !advplrt.IsNil(novo) {
		lig := advplrt.ToBool(novo)
		if c, ok := novo.(*advplrt.StringValue); ok {
			lig = strings.EqualFold(strings.TrimSpace(c.Val), "ON")
		}
		*b = lig != inverso
	}
	return advplrt.NewBool(ant)
}

// set: Set() para as opções de saída (_SET_CONSOLE 17 a _SET_PRINTFILE 24,
// sem a 20, _SET_DEVICE). ok=false: não é opção de saída.
func (s *a3Estado) set(args []advplrt.Value) (advplrt.Value, bool, error) {
	num := int(advplrt.ToFloat(getArg(args, 0)))
	var novo advplrt.Value
	if len(args) > 1 {
		novo = args[1]
	}
	adiciona := advplrt.ToBool(getArg(args, 2))
	switch num {
	case 17:
		return s.trocaLogico(&s.semConsole, novo, true), true, nil
	case 18:
		return s.trocaLogico(&s.alternate, novo, false), true, nil
	case 19:
		r, err := s.trocaArquivo(&s.wAlt, &s.arqAlt, novo, adiciona, ".txt")
		return r, true, err
	case 21:
		return s.trocaLogico(&s.extra, novo, false), true, nil
	case 22:
		r, err := s.trocaArquivo(&s.wExtra, &s.arqExtra, novo, adiciona, ".prn")
		return r, true, err
	case 23:
		return s.trocaLogico(&s.impressoraLigada, novo, false), true, nil
	case 24:
		r, err := s.trocaArquivo(&s.wPrn, &s.arqPrn, novo, adiciona, ".prn")
		return r, true, err
	}
	return nil, false, nil
}

// setOpcao: SET <opção> TO [arq] [ADDITIVE] / SET <opção> ON|OFF como o
// parser os entrega (TO sem arquivo: sem argumentos; ON/OFF: lógico; TO arq:
// texto, e .T. a seguir com ADDITIVE).
func (v *VM) setOpcao(nLig, nArq int, args []advplrt.Value) (advplrt.Value, error) {
	s := v.saida()
	if len(args) == 0 {
		_, _, err := s.set([]advplrt.Value{advplrt.NewNumber(float64(nArq)), advplrt.NewString("")})
		return advplrt.Nil, err
	}
	if _, logico := args[0].(*advplrt.BoolValue); logico {
		_, _, err := s.set([]advplrt.Value{advplrt.NewNumber(float64(nLig)), args[0]})
		return advplrt.Nil, err
	}
	_, _, err := s.set([]advplrt.Value{advplrt.NewNumber(float64(nArq)), args[0], getArg(args, 1)})
	return advplrt.Nil, err
}

func (v *VM) registerLeva8a3Saida(n map[string]nativeFn) {
	base := n["SET"]
	n["SET"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if r, ok, err := v.saida().set(args); ok {
			return r, err
		}
		return base(args)
	}
	n["SET_ALTERNATE"] = func(args []advplrt.Value) (advplrt.Value, error) { return v.setOpcao(18, 19, args) }
	n["SET_PRINTER"] = func(args []advplrt.Value) (advplrt.Value, error) { return v.setOpcao(23, 24, args) }
	n["SET_PRINT"] = n["SET_PRINTER"]
	n["SET_EXTRA"] = func(args []advplrt.Value) (advplrt.Value, error) { return v.setOpcao(21, 22, args) }
	// @ ... SAY/GET fora de um diálogo: entram na tela implícita que o
	// READ ativa (a GetList do Clipper).
	for _, nome := range []string{"AT_GET", "AT_SAY", "AT_MSGET", "AT_MSSAY"} {
		base := n[nome]
		if base == nil {
			continue
		}
		n[nome] = func(args []advplrt.Value) (advplrt.Value, error) {
			if v.curDialog != nil {
				return base(args)
			}
			s := v.saida()
			if s.readPendente == nil {
				s.readPendente = &webDialog{}
			}
			v.curDialog = s.readPendente
			defer func() { v.curDialog = nil }()
			return base(args)
		}
	}
	n["SET_CONSOLE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		_, _, err := v.saida().set([]advplrt.Value{advplrt.NewNumber(17), getArg(args, 0)})
		return advplrt.Nil, err
	}
}
