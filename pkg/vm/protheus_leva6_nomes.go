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

// nomeNativo acha o nativo chamado por name: nome exato, abreviação medida
// ou, com 10 caracteres ou mais, pelos 10 primeiros (como o Protheus faz
// com as funções do RPO).
// ponytail: o truncamento vale para todos os nativos; no Protheus as
// internas mais longas que o nome real dão erro (DbSelectAreaZZ). Aqui
// passam — mais permissivo, nunca quebra fonte que roda lá.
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
