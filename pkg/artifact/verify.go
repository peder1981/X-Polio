package artifact

import (
	"encoding/base64"
	"fmt"
	"time"

	"github.com/advpl/compiler/pkg/pqc"
	"github.com/advpl/compiler/pkg/trust"
)

// SignerInfo descreve uma assinatura que verificou: algoritmo declarado no
// SigEntry, fingerprint canônico da chave do signatário (mesmo formato de
// Certificate.Issuer e das roots do trust store) e o subject da folha da
// cadeia. Fingerprint é o identificador estável para logs e auditoria —
// Subject é display, não identidade.
type SignerInfo struct {
	Algorithm   string
	Fingerprint string // "sha3-256:"+hex, pqc.PublicKeyFingerprint
	Subject     string // subject da folha da cadeia; "" se sem cadeia
}

// VerifyResult é o resultado de uma verificação bem-sucedida. Signers tem
// uma entrada por assinatura verificada (ordem do trailer); Unsigned marca
// artefato legado v0 aceito pela política.
type VerifyResult struct {
	Signers []SignerInfo
	// Unsigned é true quando o artefato não tem trailer e a política o
	// aceitou (warn-allow/allow/vazio). É O sinal para o caller advertir o
	// operador (ex.: warning no stderr na CLI) — este pacote é biblioteca
	// e não faz I/O de console.
	Unsigned bool
}

// Verify é o gate fail-closed do pipeline de carregamento: autentica o
// artefato em path contra o trust store e as CRLs no instante at (testes
// usam instante fixo; a CLI usa time.Now()). Em QUALQUER erro retorna
// resultado e payload nil — nunca payload parcial.
//
// Pipeline (curto-circuito no primeiro erro):
//
//  1. ExtractPayload: formato e digest — ErrMalformed/ErrTampered propagam.
//  2. Sem trailer (legado v0): aplica store.Policy.Unsigned — "deny" e
//     qualquer valor desconhecido fecham a porta (ErrUnsigned);
//     "warn-allow"/"allow"/vazio aceitam com Unsigned=true. Store nil é
//     tratado como política desconhecida: fail-closed.
//  3. Com trailer: fail-closed total, independente da política unsigned —
//     a. Signatários distintos < max(1, policy.min_signatures) →
//     ErrInsufficientSigs. min_signatures conta FINGERPRINTS distintos
//     (pqc.PublicKeyFingerprint da folha): o mesmo signatário assinando
//     duas vezes continua sendo um só para a política — todas as
//     entradas verificam, mas a contagem é por identidade. A checagem
//     barata (len(Sigs) < min) vem antes do loop; a contagem distinta,
//     depois de verificar — falha de assinatura/cadeia é diagnóstico
//     melhor que falta de quorum.
//     b. Cada SigEntry: cadeia vazia → ErrUntrusted (assinatura sem cadeia
//     não é verificável por trust store — política explícita); a
//     assinatura é verificada sobre signaturePayload(alg, digest,
//     contextDigest) com a chave de subject da folha → ErrBadSignature; e a cadeia é
//     verificada por trust.ChainVerify → erros tipados de pkg/trust
//     (ErrBadChain/ErrUntrusted/ErrExpired/ErrRevoked/ErrCRLMissing/
//     ErrInvalidCRL). Política conjuntiva: TODAS as assinaturas devem
//     verificar; min_signatures só exige quantidade de signatários.
//  4. flags.encrypted (bit0): checado DEPOIS das assinaturas — autenticidade
//     antes de decifragem. Set → ErrEncrypted: o caller precisa de um
//     keystore.Decrypter (caminho de decifragem da Task 12).
//
// flagRequiresSig (bit7) não muda o Verify — ele já é fail-closed por
// definição; o bit existe para o loader distinguir "assinado" de
// "assinado+obrigatório".
func Verify(path string, store *trust.Store, crls []*trust.CRL, at time.Time) (*VerifyResult, []byte, error) {
	payload, trailer, err := ExtractPayload(path)
	if err != nil {
		return nil, nil, err // leitura, ErrMalformed, ErrTampered propagam
	}
	if trailer == nil {
		return verifyUnsigned(payload, store)
	}

	// min_signatures: o piso é 1 (o parser já garante sig_count >= 1);
	// valor de política inválido (< 1, possível em store montado sem
	// Validate) sobe para o piso — falhar fechado pedindo MAIS assinaturas
	// nunca abre porta.
	minSigs := 1
	if store != nil && store.Policy.MinSignatures > minSigs {
		minSigs = store.Policy.MinSignatures
	}
	if len(trailer.Sigs) < minSigs {
		return nil, nil, fmt.Errorf("artifact: %d assinatura(s) no trailer, política exige >= %d signatário(s) distinto(s): %w",
			len(trailer.Sigs), minSigs, ErrInsufficientSigs)
	}

	// contextDigest do trailer parseado: a assinatura vincula flags +
	// ENCBLOCK canônico — strip de ENCBLOCK ou virada de flag diverge o
	// digest e a sig morre em ErrBadSignature. Re-serialização de um
	// trailer já validado não falha; se falhar, propaga o ErrMalformed.
	ctxDigest, err := contextDigest(trailer)
	if err != nil {
		return nil, nil, err
	}

	res := &VerifyResult{Signers: make([]SignerInfo, 0, len(trailer.Sigs))}
	distinct := make(map[string]struct{}, len(trailer.Sigs))
	for i, entry := range trailer.Sigs {
		info, err := verifySigEntry(i, entry, trailer.PayloadDigest, ctxDigest, store, crls, at)
		if err != nil {
			return nil, nil, err
		}
		res.Signers = append(res.Signers, info)
		distinct[info.Fingerprint] = struct{}{}
	}
	// min_signatures conta signatários DISTINTOS: N entradas do mesmo
	// signatário verificam, mas não satisfazem quorum de N — a política
	// exige aprovações independentes, não repetição da mesma chave.
	if len(distinct) < minSigs {
		return nil, nil, fmt.Errorf("artifact: %d signatário(s) distinto(s) no trailer, política exige >= %d: %w",
			len(distinct), minSigs, ErrInsufficientSigs)
	}

	if trailer.Flags&flagEncrypted != 0 {
		return nil, nil, fmt.Errorf("artifact: %w", ErrEncrypted)
	}
	return res, payload, nil
}

// verifyUnsigned aplica a política de artefatos sem trailer. Só os valores
// explicitamente permissivos aceitam — qualquer outro (incluindo "deny" e
// lixo de configuração) fecha a porta. O resultado Unsigned=true é o sinal
// para o caller advertir; a biblioteca não imprime nada.
func verifyUnsigned(payload []byte, store *trust.Store) (*VerifyResult, []byte, error) {
	if store == nil {
		// Sem store não há política avaliável — fail-closed.
		return nil, nil, fmt.Errorf("artifact: trust store ausente, artefato sem assinatura rejeitado: %w", ErrUnsigned)
	}
	switch store.Policy.Unsigned {
	case trust.UnsignedWarnAllow, "allow", "":
		return &VerifyResult{Unsigned: true}, payload, nil
	default:
		return nil, nil, fmt.Errorf("artifact: política unsigned=%q rejeita artefato sem assinatura: %w",
			store.Policy.Unsigned, ErrUnsigned)
	}
}

// verifySigEntry autentica uma assinatura do trailer: exige cadeia (a
// confiança vem do trust store, não da assinatura solta), verifica a
// assinatura sobre o objeto assinado e só então a cadeia folha→raiz.
// Ordem: criptografia da assinatura ANTES de ChainVerify — um diagnóstico
// de "assinatura inválida" é mais específico que "cadeia quebrada" quando
// os dois falham, e não se gasta verificação de cadeia em sig já morta.
func verifySigEntry(i int, entry SigEntry, digest, ctxDigest [32]byte, store *trust.Store, crls []*trust.CRL, at time.Time) (SignerInfo, error) {
	if len(entry.Chain) == 0 {
		return SignerInfo{}, fmt.Errorf("artifact: assinatura %d sem cadeia de certificados: %w", i, trust.ErrUntrusted)
	}
	leaf := entry.Chain[0]
	if leaf == nil {
		return SignerInfo{}, fmt.Errorf("artifact: assinatura %d com folha ausente na cadeia: %w", i, trust.ErrBadChain)
	}
	pub, err := base64.StdEncoding.DecodeString(leaf.SubjectPublicKey)
	if err != nil {
		return SignerInfo{}, fmt.Errorf("artifact: assinatura %d: subject_public_key da folha ilegível: %v: %w", i, err, trust.ErrBadChain)
	}
	// Defense-in-depth + diagnóstico: o algoritmo declarado na SigEntry
	// deve casar com o subject_algorithm da folha — o objeto assinado
	// (signaturePayload) embute o algoritmo, então divergência já quebraria
	// a verificação; o check explícito devolve um erro mais preciso.
	// ErrBadSignature (não ErrBadChain): quem falhou é a entrada de
	// assinatura — a folha pode estar íntegra e servir outra SigEntry.
	if entry.Algorithm != leaf.SubjectAlgorithm {
		return SignerInfo{}, fmt.Errorf("artifact: assinatura %d: algoritmo %q difere do subject_algorithm %q da folha: %w",
			i, entry.Algorithm, leaf.SubjectAlgorithm, ErrBadSignature)
	}
	if err := pqc.Verify(entry.Algorithm, pub, signaturePayload(entry.Algorithm, digest, ctxDigest), entry.Signature); err != nil {
		return SignerInfo{}, fmt.Errorf("artifact: assinatura %d (%s) não verifica: %v: %w", i, entry.Algorithm, err, ErrBadSignature)
	}
	if err := trust.ChainVerify(entry.Chain, store, crls, at); err != nil {
		return SignerInfo{}, fmt.Errorf("artifact: assinatura %d: %w", i, err)
	}
	return SignerInfo{
		Algorithm:   entry.Algorithm,
		Fingerprint: pqc.PublicKeyFingerprint(leaf.SubjectAlgorithm, pub),
		Subject:     leaf.Subject,
	}, nil
}
