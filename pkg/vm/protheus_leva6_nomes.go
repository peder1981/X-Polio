package vm

import "strings"

// Abreviações medidas no Protheus (22/12/2026): cada uma chama a função
// interna à direita. Não é regra geral de prefixo: AllT, Empt, StrT, ValT,
// Alia, DbSe não existem lá.
var l6Abrev = map[string]string{
	"SPAC": "SPACE", "STRZ": "STRZERO", "UPPE": "UPPER", "RECN": "RECNO",
	"TRAN": "TRANSFORM", "TRANSFOR": "TRANSFORM", "REPLI": "REPLICATE",
	"DBSELECTAR": "DBSELECTAREA", "DBCLEARIND": "DBCLEARINDEX",
	"FT_FLASTRE": "FT_FLASTREC", "MAKESQLEXP": "MAKESQLEXPR",
}

// nomeNativo acha a função interna chamada por name: nome exato ou
// abreviação medida.
func (v *VM) nomeNativo(name string) (string, bool) {
	up := strings.ToUpper(name)
	if _, ok := v.natives[up]; ok {
		return up, true
	}
	if full, ok := l6Abrev[up]; ok {
		if _, ok := v.natives[full]; ok {
			return full, true
		}
	}
	return "", false
}

// nomeNativo10 acha a interna pelos 10 primeiros caracteres (medido:
// GetSx3CachXYZ chama GetSx3Cache). A VM só tenta isto depois do nome
// exato e das funções do fonte.
// ponytail: vale para todas as internas; no Protheus as do binário mais
// longas que o nome real dão erro (DbSelectAreaZZ). Aqui passam.
func (v *VM) nomeNativo10(name string) (string, bool) {
	up := strings.ToUpper(name)
	if len(up) < 10 {
		return "", false
	}
	if v.nomes10 == nil {
		v.nomes10 = map[string]string{}
		for k := range v.natives {
			if len(k) < 10 {
				continue
			}
			if cur, ok := v.nomes10[k[:10]]; !ok || k < cur {
				v.nomes10[k[:10]] = k
			}
		}
	}
	full, ok := v.nomes10[up[:10]]
	return full, ok
}
