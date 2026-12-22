package vm

import (
	"math"
	"strings"
	"time"

	"github.com/advpl/compiler/pkg/compiler"
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Aritmética com a regra do Protheus (OP_ADDP..OP_POWP), medida em 294
// combinações de tipo no AppServer 20.3.2.14. Tipos aceitos:
//   +  N+N, C+C, D+N, N+D, D+D (data é o número de dias desde 30/12/1899,
//      data vazia = 0: D+D soma os dois números; vazia+5 = 04/01/1900);
//   -  N-N, C-C (os espaços do fim do 1º vão para o fim do resultado),
//      D-N, D-D (número de dias), e qualquer valor - Nil / Nil - valor = Nil
//      (Nil - Nil é erro);
//   * / % ^  só N com N.
// O resto é "type mismatch on <op>". Objeto à esquerda segue a sobrecarga
// de operador, como antes.

var l6opsEpoca = time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)

// l6opsSerial: número de dias desde 30/12/1899 pelo calendário (Unix/86400
// não estoura como time.Duration, que só cobre ~292 anos).
func l6opsSerial(t time.Time) float64 {
	if t.IsZero() {
		return 0
	}
	y, m, d := t.Date()
	return float64((time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() - l6opsEpoca.Unix()) / 86400)
}

// l6opsMaxDias limita a data a 1..9999 d.C. (número fora da faixa do int
// é indefinido no Go).
const l6opsMaxDias = 2958465

func l6opsData(n float64) (advplrt.Value, error) {
	if math.IsNaN(n) || n > l6opsMaxDias || n < -693593 {
		return nil, advplrt.NewError("data fora da faixa")
	}
	dias := int(math.Round(n))
	if dias == 0 {
		return advplrt.NewDate(time.Time{}), nil
	}
	return advplrt.NewDate(l6opsEpoca.AddDate(0, 0, dias)), nil
}

func l6opsTipo(x advplrt.Value) byte {
	switch x.(type) {
	case *advplrt.NumberValue:
		return 'N'
	case *advplrt.StringValue:
		return 'C'
	case *advplrt.DateValue:
		return 'D'
	case nil, *advplrt.NilValue:
		return 'U'
	}
	return '?'
}

// opArit: OP_ADDP..OP_POWP. Regra do Protheus com #pragma OPERADORES
// PROTHEUS (estrito) ou depois do RpcSetEnv(cEmp, cFil) que abre o ambiente
// Protheus; fora disso, a aritmética do X-Polio de sempre (os projetos
// nativos dependem dela: TCSqlQuery devolve número como texto e
// "1000" - "1000" tem de dar 0, não "10001000").
func (v *VM) opArit(op compiler.Opcode, estrito bool) error {
	if !estrito && !v.opsProtheus {
		return v.opAritXPolio(op)
	}
	return v.opAritProtheus(op)
}

// opAritXPolio: a aritmética antiga (OP_ADD..OP_POW), sem passar pelo
// despacho geral.
func (v *VM) opAritXPolio(op compiler.Opcode) error {
	switch op {
	case compiler.OP_ADDP:
		return v.opAdd()
	case compiler.OP_SUBP:
		return v.execute(compiler.Instruction{Op: compiler.OP_SUB})
	case compiler.OP_MULP:
		return v.execute(compiler.Instruction{Op: compiler.OP_MUL})
	case compiler.OP_DIVP:
		return v.execute(compiler.Instruction{Op: compiler.OP_DIV})
	case compiler.OP_MODP:
		return v.execute(compiler.Instruction{Op: compiler.OP_MOD})
	}
	return v.execute(compiler.Instruction{Op: compiler.OP_POW})
}

func l6opsSinal(op compiler.Opcode) string {
	return [...]string{"+", "-", "*", "/", "%", "^"}[op-compiler.OP_ADDP]
}

func (v *VM) opAritProtheus(op compiler.Opcode) error {
	n := len(v.stack)
	if n < 2 {
		return advplrt.NewError("stack underflow")
	}
	a, b := v.stack[n-2], v.stack[n-1]
	if _, obj := a.(*advplrt.ObjectValue); obj {
		return v.opAritXPolio(op)
	}
	ta, tb := l6opsTipo(a), l6opsTipo(b)
	if ta == 'N' && tb == 'N' {
		return v.opAritXPolio(op)
	}
	troca := func(r advplrt.Value, err error) error {
		if err != nil {
			return err
		}
		v.stack = v.stack[:n-2]
		v.push(r)
		return nil
	}
	switch op {
	case compiler.OP_ADDP:
		switch {
		case ta == 'C' && tb == 'C':
			return v.opAdd()
		case ta == 'D' && tb == 'N':
			return troca(l6opsData(l6opsSerial(a.(*advplrt.DateValue).Val) + advplrt.ToFloat(b)))
		case ta == 'N' && tb == 'D':
			return troca(l6opsData(advplrt.ToFloat(a) + l6opsSerial(b.(*advplrt.DateValue).Val)))
		case ta == 'D' && tb == 'D':
			return troca(l6opsData(l6opsSerial(a.(*advplrt.DateValue).Val) + l6opsSerial(b.(*advplrt.DateValue).Val)))
		}
	case compiler.OP_SUBP:
		switch {
		case ta == 'C' && tb == 'C':
			s := a.(*advplrt.StringValue).Val
			corpo := strings.TrimRight(s, " ")
			return troca(advplrt.NewString(corpo+b.(*advplrt.StringValue).Val+s[len(corpo):]), nil)
		case ta == 'D' && tb == 'N':
			return troca(l6opsData(l6opsSerial(a.(*advplrt.DateValue).Val) - advplrt.ToFloat(b)))
		case ta == 'D' && tb == 'D':
			return troca(advplrt.NewNumber(l6opsSerial(a.(*advplrt.DateValue).Val)-l6opsSerial(b.(*advplrt.DateValue).Val)), nil)
		case (ta == 'U') != (tb == 'U'):
			return troca(advplrt.Nil, nil)
		}
	}
	return advplrt.NewError("type mismatch on " + l6opsSinal(op))
}
