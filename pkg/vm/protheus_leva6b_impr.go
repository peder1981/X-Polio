package vm

import (
	"fmt"
	"os"
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 6b — grupo impr: Crystal Reports, etiquetas (MSCB*), portas e
// arquivos de texto. Valores medidos no Protheus real em job (sondas
// XP6IM*); o que não deu para medir está marcado "ponytail".

var l6bMeses = []string{"JANEIRO", "FEVEREIRO", "MARCO", "ABRIL", "MAIO", "JUNHO",
	"JULHO", "AGOSTO", "SETEMBRO", "OUTUBRO", "NOVEMBRO", "DEZEMBRO"}

// l6bDataBase: dDataBase da sessão; sem ela, a data do sistema.
func (v *VM) l6bDataBase() time.Time {
	if d, ok := v.dynEnv["DDATABASE"].(*advplrt.DateValue); ok && !d.Val.IsZero() {
		return d.Val
	}
	return time.Now()
}

func (v *VM) registerLeva6bImpr(n map[string]nativeFn) {
	// --- Crystal Reports (sem o Crystal) ---
	// CRWNewFile/CRWNewFileE devolvem array vazio; CRWCloseFile devolve Nil
	// (medido). CRWPreview depende do cliente: em job derruba a thread.
	novo := func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.NewArray(nil), nil }
	n["CRWNEWFILE"] = novo
	n["CRWNEWFILEE"] = novo
	n["CRWCLOSEFILE"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	n["CRWPREVIEW"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := v.uiProvider.(DialogUI); ok {
			return advplrt.Nil, nil // ponytail: sem Crystal Reports, nada a exibir
		}
		return advplrt.Nil, advplrt.NewError("Function GetClientDir() isn't available in JOB.")
	}

	// --- portas: arquivo/dispositivo pelo caminho dado ---
	// CBOpenPort(cPorta): handle ou -1 (inexistente, diretório, vazio);
	// argumento que não é caractere: erro de Len() (medido).
	n["CBOPENPORT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if len(args) == 0 {
			return advplrt.Nil, advplrt.NewError("argument error in function Len()")
		}
		if _, ok := getArg(args, 0).(*advplrt.StringValue); !ok {
			return advplrt.Nil, advplrt.NewError("argument error in function Len()")
		}
		return v.l6bAbrePorta(getArgString(args, 0, "")), nil
	}
	// CBWritePort(nHandle, cTexto): bytes gravados; handle inválido -1.
	n["CBWRITEPORT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if len(args) == 0 {
			return advplrt.Nil, advplrt.NewError("variable is not an object")
		}
		if _, ok := getArg(args, 0).(*advplrt.NumberValue); !ok {
			return advplrt.Nil, advplrt.NewError("argument #0 error, expected N->C,  function fwrite")
		}
		if _, ok := getArg(args, 1).(*advplrt.StringValue); !ok {
			return advplrt.Nil, advplrt.NewError("argument #1 error, expected C->N,  function fwrite")
		}
		if _, ok := v.fileHandles[int(advplrt.ToFloat(getArg(args, 0)))]; !ok {
			return advplrt.NewNumber(-1), nil
		}
		return v.callNat("FWRITE", getArg(args, 0), getArg(args, 1))
	}
	// CBClosePort(nHandle): .T./.F.; sem argumento, Nil.
	n["CBCLOSEPORT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if len(args) == 0 {
			return advplrt.Nil, nil
		}
		return v.callNat("FCLOSE", getArg(args, 0))
	}
	// MSOpenPort(@nHandle, cPorta): .T. e grava o handle; cPorta pode trazer
	// ":configuração" de serial (ignorada). ponytail: assinatura inferida dos
	// erros medidos e do uso nos fontes; o caminho feliz não deu para medir
	// (job sem tabela de portas).
	n["MSOPENPORT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := getArg(args, 1).(*advplrt.StringValue); !ok {
			return advplrt.Nil, advplrt.NewError("argument #0 error, expected C->U,  function rtrim")
		}
		porta := strings.TrimSpace(getArgString(args, 1, ""))
		// "porta:9600,n,8,1": a configuração começa no último ":" seguido de
		// dígito (a velocidade); o ":" de "C:\x" no Windows fica.
		if i := strings.LastIndex(porta, ":"); i > 1 && i+1 < len(porta) && porta[i+1] >= '0' && porta[i+1] <= '9' {
			porta = porta[:i]
		}
		h := v.l6bAbrePorta(porta)
		if advplrt.ToFloat(h) < 0 {
			return advplrt.NewBool(false), nil
		}
		v.gravaRefArg(0, h)
		return advplrt.NewBool(true), nil
	}
	n["MSCLOSEPORT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.callNat("FCLOSE", getArg(args, 0))
	}
	// MSRead(nHandle, @cBuffer): lê o que houver (até 1 KiB) na porta; .T. se
	// leu algo. ponytail: leitura bloqueante em dispositivo sem dados.
	n["MSREAD"] = func(args []advplrt.Value) (advplrt.Value, error) {
		f, ok := v.fileHandles[int(advplrt.ToFloat(getArg(args, 0)))]
		if !ok {
			return advplrt.NewBool(false), nil
		}
		buf := make([]byte, 1024)
		r, _ := f.Read(buf)
		v.gravaRefArg(1, advplrt.NewString(string(buf[:r])))
		return advplrt.NewBool(r > 0), nil
	}

	// FReadLn(nHandle, @cBuffer, nMax): lê uma linha de até nMax bytes (para
	// no LF); tira o CRLF, mas LF sozinho fica no buffer (medido). Fim de
	// arquivo: .F. e buffer "". Handle inválido: .T. e buffer de nMax
	// espaços (medido). Sem nMax: erro de Space().
	n["FREADLN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := getArg(args, 2).(*advplrt.NumberValue); !ok {
			return advplrt.Nil, advplrt.NewError("argument #0 error, expected N->U,  function space")
		}
		// Space() negativo dá ""; acima de 1 MiB (limite de string do
		// Protheus) corta no limite em vez de esgotar a memória.
		max := int(min(max(advplrt.ToFloat(getArg(args, 2)), 0), 1<<20))
		f, ok := v.fileHandles[int(advplrt.ToFloat(getArg(args, 0)))]
		if !ok {
			v.gravaRefArg(1, advplrt.NewString(strings.Repeat(" ", max)))
			return advplrt.NewBool(true), nil
		}
		var linha []byte
		b := make([]byte, 1)
		for len(linha) < max {
			if r, _ := f.Read(b); r == 0 {
				break
			}
			linha = append(linha, b[0])
			if b[0] == '\n' {
				break
			}
		}
		if len(linha) == 0 {
			v.gravaRefArg(1, advplrt.NewString(""))
			return advplrt.NewBool(false), nil
		}
		if l := len(linha); l >= 2 && linha[l-2] == '\r' && linha[l-1] == '\n' {
			linha = linha[:l-2]
		}
		v.gravaRefArg(1, advplrt.NewString(string(linha)))
		return advplrt.NewBool(true), nil
	}

	// RDListBox: browse de tela do Protheus; em job é erro de componente visual.
	n["RDLISTBOX"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := v.uiProvider.(DialogUI); ok {
			return advplrt.Nil, advplrt.NewError("RDListBox: não suportado nesta interface")
		}
		return advplrt.Nil, advplrt.NewError("JOB threads doesn't support remote/visual components.")
	}

	// MsDocPath([lPorData]): pasta de documentos. Sem data: MV_DIRDOC\COemp\
	// SHARED; com data (.T. ou número > 0): \ano\MES\Ldia\COemp\SHARED pelo
	// dDataBase (medido; mês sem acento). Texto: erro.
	n["MSDOCPATH"] = func(args []advplrt.Value) (advplrt.Value, error) {
		porData := false
		switch x := getArg(args, 0).(type) {
		case *advplrt.BoolValue:
			porData = x.Val
		case *advplrt.NumberValue:
			porData = x.Val > 0
		case *advplrt.StringValue:
			return advplrt.Nil, advplrt.NewError("MsDocPath: argumento inválido")
		}
		emp := `\CO` + v.dynStr("CEMPANT") + `\SHARED`
		if porData {
			d := v.l6bDataBase()
			return advplrt.NewString(fmt.Sprintf(`\%d\%s\L%02d%s`, d.Year(), l6bMeses[d.Month()-1], d.Day(), emp)), nil
		}
		base := `\DIRDOC`
		if x, ok, err := v.sx6Get("MV_DIRDOC"); err == nil && ok && strings.TrimSpace(advplrt.ToString(x)) != "" {
			base = strings.TrimRight(strings.TrimSpace(advplrt.ToString(x)), `\/`)
		}
		return advplrt.NewString(base + emp), nil
	}

	// ImpTerm(cArquivo, aVariaveis, cControle): imprime o termo (texto) no
	// relatório antigo; .F. se o arquivo não existe (medido), .T. se imprimiu.
	// ponytail: o formato das variáveis do termo não foi medido — as linhas
	// vão como estão, sem substituição.
	n["IMPTERM"] = func(args []advplrt.Value) (advplrt.Value, error) {
		b, err := os.ReadFile(normPath(strings.TrimSpace(getArgString(args, 0, ""))))
		if err != nil {
			return advplrt.NewBool(false), nil
		}
		txt := strings.ReplaceAll(string(b), "\r\n", "\n")
		for _, l := range strings.Split(strings.TrimRight(txt, "\n"), "\n") {
			if _, err := v.callNat("IMPR", advplrt.NewString(l)); err != nil {
				return advplrt.Nil, err
			}
		}
		return advplrt.NewBool(true), nil
	}

	// OLE_OpenFile(hLink, cArquivo[, lSomenteLeitura...]): abre documento
	// existente. Handle inexistente: Nil sem erro (medido).
	n["OLE_OPENFILE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, _, err := v.oleDocDe(args); err != nil {
			return advplrt.Nil, nil
		}
		r, err := v.callNat("OLE_NEWFILE", getArg(args, 0), getArg(args, 1))
		if d, _, e := v.oleDocDe(args); err == nil && e == nil {
			d.arquivo = d.modelo
		}
		return r, err
	}
}

// l6bAbrePorta abre o dispositivo/arquivo para escrita; -1 se não abrir.
func (v *VM) l6bAbrePorta(porta string) advplrt.Value {
	porta = strings.TrimSpace(porta)
	if porta == "" {
		return advplrt.NewNumber(-1)
	}
	r, _ := v.callNat("FOPEN", advplrt.NewString(normPath(porta)), advplrt.NewNumber(1))
	return r
}
