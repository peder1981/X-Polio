package artifact

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/advpl/compiler/pkg/keystore"
	"github.com/advpl/compiler/pkg/pqc"
)

// sigDomain é o contexto de objeto embutido no payload assinado — impede
// que a assinatura de um artefato seja aceita sobre outro objeto com bytes
// coincidentes (cert/CRL assinam canonicalJSON cru; envelope usa domínio
// próprio). Mesmo padrão de domínio de pkg/trust (crlDomain).
const sigDomain = "XPolio-Artifact-Sig-v1"

// SignOptions controla o carimbo do trailer de assinatura.
type SignOptions struct {
	// Append adiciona a assinatura a um artefato já assinado (multi-sig).
	// Sem Append, Sign rejeita artefato com trailer que já tem sig_count
	// > 0 (ErrAlreadySigned). Um trailer com sig_count == 0 — gravado por
	// Encrypt sobre artefato ainda não assinado — NÃO conta como
	// assinado: Sign o completa com a primeira assinatura sem exigir
	// Append (fluxo encrypt→sign, Task 12).
	Append bool
	// RequireSig seta flags bit7 (requires_sig): o artefato exige
	// verificação de assinatura na política do loader (não-legacy).
	RequireSig bool
}

// Sign carimba o trailer SIGBLOCK sobre o payload existente (migração sem
// rebuild): o arquivo é reescrito como payload + ENCBLOCK? + SIGBLOCK +
// magic, sem tocar nos bytes do payload.
//
// O objeto assinado é signaturePayload(alg, digest) — domínio próprio +
// algoritmo + SHA3-256 do payload, não o payload inteiro. s.Sign aplica
// ainda o prehash de domínio de pkg/pqc em cima: os dois domínios compõem
// sem colisão com outros artefatos JSON.
//
// chain é a cadeia de certificados do signatário (folha→raiz), embutida
// como transporte; pode ser nil/vazia — Verify decide se exige.
//
// A escrita é atômica (tmp no mesmo diretório + fsync + rename + fsync do
// dir) e preserva as permissões do arquivo original. Com Append, o
// ENCBLOCK existente e os flags já setados são preservados — flagRequiresSig
// é OR-adicionado e flagEncrypted nunca é limpo (marshalTrailer o deriva
// de Enc != nil).
func Sign(path string, s keystore.Signer, chain []*pqc.Certificate, opts SignOptions) error {
	if s == nil {
		return errors.New("artifact: signer ausente")
	}
	payload, trailer, err := ExtractPayload(path)
	if err != nil {
		return err // leitura, ErrMalformed ou ErrTampered propagam como estão
	}
	if trailer != nil && len(trailer.Sigs) > 0 && !opts.Append {
		return ErrAlreadySigned
	}

	digest := Digest(payload)
	alg := s.Algorithm()
	sig, err := s.Sign(signaturePayload(alg, digest))
	if err != nil {
		return fmt.Errorf("artifact: assinar payload: %w", err)
	}
	entry := SigEntry{Algorithm: alg, Signature: sig, Chain: chain}

	var nt *Trailer
	if trailer == nil {
		nt = &Trailer{
			PayloadDigest: digest,
			PayloadLen:    uint64(len(payload)),
			Sigs:          []SigEntry{entry},
		}
	} else {
		// Append: digest/len já conferidos por ExtractPayload; reafirmar
		// os valores canônicos custa nada e blinda contra reuso indevido.
		nt = trailer
		nt.PayloadDigest = digest
		nt.PayloadLen = uint64(len(payload))
		nt.Sigs = append(nt.Sigs, entry)
	}
	if opts.RequireSig {
		nt.Flags |= flagRequiresSig
	}

	blob, err := marshalTrailer(nt)
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("artifact: stat do artefato: %w", err)
	}
	out := make([]byte, 0, len(payload)+len(blob))
	out = append(out, payload...)
	out = append(out, blob...)
	return writeFileAtomic(path, out, info.Mode().Perm())
}

// signaturePayload monta o objeto coberto pela assinatura do trailer:
// lengthPrefix("XPolio-Artifact-Sig-v1") || lengthPrefix(alg) || digest.
// Length-prefix big-endian de 8 bytes, mesmo formato de pqc e pkg/trust.
// O digest tem tamanho fixo (32 bytes) e dispensa prefixo. Verify (Task 10)
// reconstrói exatamente este buffer — manter em sincronia.
func signaturePayload(alg string, digest [32]byte) []byte {
	out := appendLengthPrefixed(nil, []byte(sigDomain))
	out = appendLengthPrefixed(out, []byte(alg))
	return append(out, digest[:]...)
}

func appendLengthPrefixed(b, p []byte) []byte {
	var n [8]byte
	binary.BigEndian.PutUint64(n[:], uint64(len(p)))
	return append(append(b, n[:]...), p...)
}

// writeFileAtomic grava body em path via tmp no mesmo diretório + fsync +
// rename, com chmod em perm e fsync do dir ao final — o mesmo padrão de
// keystore.writeFileAtomic, duplicado aqui para não exportar helper de
// outro pacote por uma rotina tão pequena.
func writeFileAtomic(path string, body []byte, perm os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")
	if err != nil {
		return fmt.Errorf("artifact: criar arquivo temporário: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(perm); err != nil {
		tmp.Close()
		return fmt.Errorf("artifact: ajustar permissão: %w", err)
	}
	if _, err := tmp.Write(body); err != nil {
		tmp.Close()
		return fmt.Errorf("artifact: escrever artefato: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("artifact: fsync: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("artifact: fechar arquivo: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("artifact: renomear artefato: %w", err)
	}
	// fsync do diretório garante a durabilidade do rename (best-effort:
	// nem todo FS suporta sync em dir, ex. Windows).
	if d, err := os.Open(filepath.Dir(path)); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}
