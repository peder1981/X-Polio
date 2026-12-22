package vm

import (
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

func l6opsSerial(t time.Time) float64 {
	if t.IsZero() {
		return 0
	}
	y, m, d := t.Date()
	return float64(time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Sub(l6opsEpoca).Hours() / 24)
}

func l6opsData(n float64) advplrt.Value {
	dias := int(n + 0.5)
	if n < 0 {
		dias = int(n - 0.5)
	}
	if dias == 0 {
		return advplrt.NewDate(time.Time{})
	}
	return advplrt.NewDate(l6opsEpoca.AddDate(0, 0, dias))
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
		return v.execute(compiler.Instruction{Op: map[compiler.Opcode]compiler.Opcode{
			compiler.OP_ADDP: compiler.OP_ADD, compiler.OP_SUBP: compiler.OP_SUB,
			compiler.OP_MULP: compiler.OP_MUL, compiler.OP_DIVP: compiler.OP_DIV,
			compiler.OP_MODP: compiler.OP_MOD, compiler.OP_POWP: compiler.OP_POW,
		}[op]})
	}
	return v.opAritProtheus(op)
}

func (v *VM) opAritProtheus(op compiler.Opcode) error {
	n := len(v.stack)
	if n < 2 {
		return advplrt.NewError("stack underflow")
	}
	a, b := v.stack[n-2], v.stack[n-1]
	base := map[compiler.Opcode]compiler.Opcode{
		compiler.OP_ADDP: compiler.OP_ADD, compiler.OP_SUBP: compiler.OP_SUB,
		compiler.OP_MULP: compiler.OP_MUL, compiler.OP_DIVP: compiler.OP_DIV,
		compiler.OP_MODP: compiler.OP_MOD, compiler.OP_POWP: compiler.OP_POW,
	}[op]
	sinal := map[compiler.Opcode]string{
		compiler.OP_ADDP: "+", compiler.OP_SUBP: "-", compiler.OP_MULP: "*",
		compiler.OP_DIVP: "/", compiler.OP_MODP: "%", compiler.OP_POWP: "^",
	}[op]
	frouxo := func() error { return v.execute(compiler.Instruction{Op: base}) }
	if _, obj := a.(*advplrt.ObjectValue); obj {
		return frouxo()
	}
	ta, tb := l6opsTipo(a), l6opsTipo(b)
	troca := func(r advplrt.Value) error {
		v.stack = v.stack[:n-2]
		v.push(r)
		return nil
	}
	if ta == 'N' && tb == 'N' {
		return frouxo()
	}
	switch op {
	case compiler.OP_ADDP:
		switch {
		case ta == 'C' && tb == 'C':
			return frouxo()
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
			return troca(advplrt.NewString(corpo + b.(*advplrt.StringValue).Val + s[len(corpo):]))
		case ta == 'D' && tb == 'N':
			return troca(l6opsData(l6opsSerial(a.(*advplrt.DateValue).Val) - advplrt.ToFloat(b)))
		case ta == 'D' && tb == 'D':
			return troca(advplrt.NewNumber(l6opsSerial(a.(*advplrt.DateValue).Val) - l6opsSerial(b.(*advplrt.DateValue).Val)))
		case (ta == 'U') != (tb == 'U'):
			return troca(advplrt.Nil)
		}
	}
	return advplrt.NewError("type mismatch on " + sinal)
}
