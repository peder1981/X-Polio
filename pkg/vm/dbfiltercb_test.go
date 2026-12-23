package vm

import "testing"

// DbFilterCB devolve o bloco gravado por DbSetFilter (e Nil depois do
// DbClearFilter), como DbFilter devolve a expressão.
func TestDbFilterCBDepoisDeDbSetFilter(t *testing.T) {
	rodaMotores(t, `
User Function T()
    Prep()
    DbSetFilter({|| ZA_QTD > 2}, "ZA_QTD > 2")
    ConOut(DbFilter() + "|" + ValType(DbFilterCB()))
    DbClearFilter()
    ConOut("[" + DbFilter() + "]|" + ValType(DbFilterCB()))
Return
`+l8aPrep, "ZA_QTD > 2|B\n[]|U")
}
