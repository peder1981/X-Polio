package trust

// CRLEntry identifica um certificado revogado pelo fingerprint canônico
// da chave pública do subject (formato pqc.PublicKeyFingerprint) e o
// motivo textual da revogação.
type CRLEntry struct {
	Fingerprint string `json:"fingerprint"`
	Reason      string `json:"reason"`
}

// CRL é a forma mínima de lista de revogação aceita por ChainVerify.
// Issuer é o fingerprint canônico da chave do emissor da CRL — define se a
// lista é "aplicável" a um elo da cadeia (CRL emitida pelo emissor do elo).
//
// NOTA: esta é a versão v1 deliberadamente mínima — sem assinatura,
// emissão ou janela de validade própria. A task seguinte substitui por CRL
// assinada verificável (Issue/Verify); o contrato de IsRevoked e o campo
// Issuer permanecem.
type CRL struct {
	Issuer  string     `json:"issuer"`
	Revoked []CRLEntry `json:"revoked"`
}

// IsRevoked reporta se fingerprint consta como revogado em qualquer CRL da
// lista. A busca é linear por match exato do fingerprint — volumes de CRL
// são pequenos no escopo v1; CRLs nil na lista são ignoradas.
func IsRevoked(fingerprint string, crls []*CRL) bool {
	for _, crl := range crls {
		if crl == nil {
			continue
		}
		for _, e := range crl.Revoked {
			if e.Fingerprint == fingerprint {
				return true
			}
		}
	}
	return false
}

// crlCoversIssuer reporta se existe ao menos uma CRL emitida por
// issuerFingerprint — o critério de "aplicável" usado pela política
// revocation=required.
func crlCoversIssuer(issuerFingerprint string, crls []*CRL) bool {
	for _, crl := range crls {
		if crl != nil && crl.Issuer == issuerFingerprint {
			return true
		}
	}
	return false
}
