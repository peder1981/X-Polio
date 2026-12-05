// X-Polio — compilador AdvPL/TLPP e toolchain
// Copyright (C) 2026 Peder Munksgaard
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package artifact

import (
	"bytes"
	"crypto/sha3"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/advpl/compiler/pkg/keystore"
	"github.com/advpl/compiler/pkg/pqc"
	"github.com/advpl/compiler/pkg/trust"
)

// manifest.go — manifesto de release (MANIFEST.xpsig.json): a lista
// assinável dos arquivos de um diretório de distribuição. Diferente do
// trailer SIGBLOCK (bytes embutidos no artefato), o manifesto é um JSON
// standalone que cobre N arquivos por hash — a verificação re-hasheia o
// diretório e confere cada entrada, depois autentica as assinaturas com
// a mesma pipeline do trailer (cadeia → trust store → CRL → min_sigs).

const (
	// manifestVersion é a única versão de formato suportada.
	manifestVersion = 1
	// manifestSigDomain é o contexto de objeto embutido no payload
	// assinado — impede que a assinatura de um manifesto seja aceita
	// sobre outro objeto com bytes coincidentes. Mesmo padrão de
	// sigDomain (trailer) e crlDomain (pkg/trust).
	manifestSigDomain = "XPolio-Manifest-Sig-v1"
	// maxManifestSize limita a leitura: um manifesto JSON nunca passa
	// disso (uma entrada de file custa ~120 bytes; 16 MiB cobre >100 mil
	// arquivos — teto de sanidade, não limite prático).
	maxManifestSize = 16 << 20
)

// manifestBaseNames são os basenames que BuildManifest sempre exclui: o
// próprio manifesto não pode assinar a si mesmo, e uma cópia antiga no
// diretório não entra na lista de arquivos do release. VerifyManifest
// aplica o mesmo filtro na detecção de extras.
var manifestBaseNames = map[string]bool{
	"MANIFEST.json":       true,
	"MANIFEST.xpsig.json": true,
}

// Manifest é o manifesto de release versionado (formato v1): identidade
// do release, lista de arquivos com SHA3-256+tamanho e as assinaturas
// acumuladas (multi-sig natural — cada SignManifest adiciona uma
// ManifestSig). Signatures vazio é manifesto só-integridade: VerifyManifest
// aplica a política unsigned do trust store, como no trailer.
type Manifest struct {
	Version    int            `json:"version"`
	ReleaseID  string         `json:"release_id"`
	CreatedAt  time.Time      `json:"created_at"`
	Files      []ManifestFile `json:"files"`
	Signatures []ManifestSig  `json:"signatures"`
}

// ManifestFile é uma entrada de arquivo do release: path relativo ao
// diretório raiz (sempre com separador "/", mesmo no Windows), digest
// SHA3-256 em hex minúsculo canônico e tamanho em bytes.
type ManifestFile struct {
	Path    string `json:"path"`
	SHA3256 string `json:"sha3_256"`
	Size    int64  `json:"size"`
}

// ManifestSig é uma assinatura do manifesto: algoritmo, fingerprint
// canônico do signatário (pqc.PublicKeyFingerprint — o identificador
// estável para auditoria e para min_signatures), a assinatura em base64
// e a cadeia de certificados embutida como transporte (folha→raiz).
type ManifestSig struct {
	Algorithm   string             `json:"algorithm"`
	Fingerprint string             `json:"fingerprint"`
	Signature   string             `json:"signature"`
	Chain       []*pqc.Certificate `json:"chain"`
}

// BuildManifest varre dir recursivamente e produz o manifesto de release:
// paths relativos com separador "/", ordem lexicográfica, SHA3-256+size
// por arquivo regular. O próprio manifesto (basenames em
// manifestBaseNames) nunca entra na lista — não se pode assinar o que se
// está gerando. exclude lista padrões adicionais no formato path.Match,
// separados ou não por vírgula: pattern com "/" casa o path relativo
// inteiro ("docs/*.tmp"); pattern sem "/" casa o basename em qualquer
// nível ("*.sig" exclui sub/x.sig). Padrão inválido é erro na hora, não
// exclusão silenciosa errada.
//
// Arquivos não-regulares (diretórios, symlinks, sockets) são ignorados —
// o manifesto cobre conteúdo de arquivos regulares apenas; VerifyManifest
// usa a mesma classificação na detecção de extras.
func BuildManifest(dir string, releaseID string, exclude []string) (*Manifest, error) {
	patterns, err := manifestPatterns(exclude)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("artifact: stat do diretório %s: %w", dir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("artifact: %s não é um diretório", dir)
	}

	var files []ManifestFile
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		if manifestBaseNames[path.Base(relSlash)] || manifestExcluded(relSlash, patterns) {
			return nil
		}
		digest, size, err := hashFileSHA3(p)
		if err != nil {
			return fmt.Errorf("artifact: hash de %s: %w", relSlash, err)
		}
		files = append(files, ManifestFile{
			Path:    relSlash,
			SHA3256: hex.EncodeToString(digest[:]),
			Size:    size,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	if files == nil {
		files = []ManifestFile{} // serializa "[]" e não "null"
	}
	return &Manifest{
		Version:    manifestVersion,
		ReleaseID:  releaseID,
		CreatedAt:  time.Now().UTC(),
		Files:      files,
		Signatures: []ManifestSig{},
	}, nil
}

// SignManifest adiciona a assinatura de s ao manifesto (multi-sig natural:
// cada chamada empilha uma ManifestSig). O objeto assinado é
// lp64be("XPolio-Manifest-Sig-v1") || lp64be(alg) ||
// sha3-256(canonicalManifest) — o digest cobre o manifesto INTEIRO sem as
// assinaturas: mexer em release_id, created_at ou qualquer entrada de
// files depois de assinar invalida todas as assinaturas existentes
// (ErrBadSignature). chain é a cadeia do signatário (folha→raiz) embutida
// como transporte; pode ser nil — VerifyManifest decide se exige (cadeia
// vazia → ErrUntrusted, como no trailer).
func SignManifest(m *Manifest, s keystore.Signer, chain []*pqc.Certificate) error {
	if m == nil {
		return errors.New("artifact: manifesto ausente")
	}
	if s == nil {
		return errors.New("artifact: signer ausente")
	}
	if err := validateManifest(m); err != nil {
		return err
	}
	digest, err := manifestDigest(m)
	if err != nil {
		return err
	}
	alg := s.Algorithm()
	sig, err := s.Sign(manifestSignaturePayload(alg, digest))
	if err != nil {
		return fmt.Errorf("artifact: assinar manifesto: %w", err)
	}
	m.Signatures = append(m.Signatures, ManifestSig{
		Algorithm:   alg,
		Fingerprint: pqc.PublicKeyFingerprint(alg, s.Public()),
		Signature:   base64.StdEncoding.EncodeToString(sig),
		Chain:       chain,
	})
	return nil
}

// VerifyManifest autentica um release: confere cada arquivo do diretório
// contra o manifesto e depois verifica as assinaturas contra o trust
// store e as CRLs no instante at — a mesma política do trailer de
// artefato (cadeia obrigatória, algoritmo da folha, ChainVerify tipado e
// min_signatures por fingerprint distinto). Em QUALQUER erro o resultado
// é nil — nunca resultado parcial.
//
// Pipeline (curto-circuito no primeiro erro):
//
//  1. Conteúdo: para cada entry de files, re-hash do arquivo em dir.
//     Divergência de hash/tamanho ou arquivo ausente → ErrManifestMismatch
//     com o path (adulteração de conteúdo — papel do ErrTampered no
//     trailer). Arquivo EXTRA no diretório não é fatal: é coletado em
//     result.Extras para o caller decidir (o manifesto cobre presença,
//     não exclusividade).
//  2. Sem assinaturas: aplica a política unsigned do store — deny ou
//     valor desconhecido fecha a porta (ErrUnsigned); warn-allow/allow/
//     vazio aceitam com Unsigned=true.
//  3. min_signatures: signatários distintos (fingerprint da folha) <
//     max(1, policy.min_signatures) → ErrInsufficientSigs.
//  4. Cada ManifestSig: cadeia vazia → ErrUntrusted; algoritmo declarado
//     ≠ subject_algorithm da folha → ErrBadSignature; assinatura sobre
//     manifestSignaturePayload(alg, digest) inválida → ErrBadSignature;
//     fingerprint declarado ≠ fingerprint da chave da folha →
//     ErrBadSignature; cadeia → erros tipados de trust.ChainVerify
//     (ErrBadChain/ErrUntrusted/ErrExpired/ErrRevoked/ErrCRLMissing/
//     ErrInvalidCRL). Política conjuntiva: TODAS devem verificar.
func VerifyManifest(m *Manifest, dir string, store *trust.Store, crls []*trust.CRL, at time.Time) (*VerifyResult, error) {
	if m == nil {
		return nil, errors.New("artifact: manifesto ausente")
	}
	if err := validateManifest(m); err != nil {
		return nil, err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("artifact: stat do diretório %s: %w", dir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("artifact: %s não é um diretório", dir)
	}

	// (a) Conteúdo: hash+tamanho de cada arquivo ANTES das assinaturas —
	// distingue adulteração de conteúdo (ErrManifestMismatch) de autoria
	// inválida (ErrBadSignature), mesmo papel do digest do trailer.
	seen := make(map[string]struct{}, len(m.Files))
	for _, f := range m.Files {
		seen[f.Path] = struct{}{}
		full := filepath.Join(dir, filepath.FromSlash(f.Path))
		// Defense-in-depth: Lstat antes de Open — o manifesto cobre
		// arquivos regulares (BuildManifest só grava esses), então um
		// symlink plantado no lugar do entry é divergência, não conteúdo
		// a seguir. Sem o check, Open seguiria o link e hashearia um
		// alvo fora do diretório de release.
		fi, lerr := os.Lstat(full)
		if lerr != nil {
			return nil, fmt.Errorf("artifact: arquivo %q do manifesto não pôde ser lido: %v: %w",
				f.Path, lerr, ErrManifestMismatch)
		}
		if !fi.Mode().IsRegular() {
			return nil, fmt.Errorf("artifact: arquivo %q do manifesto não é arquivo regular (symlink/outro): %w",
				f.Path, ErrManifestMismatch)
		}
		digest, size, herr := hashFileSHA3(full)
		if herr != nil {
			return nil, fmt.Errorf("artifact: arquivo %q do manifesto não pôde ser lido: %v: %w",
				f.Path, herr, ErrManifestMismatch)
		}
		if size != f.Size || hex.EncodeToString(digest[:]) != f.SHA3256 {
			return nil, fmt.Errorf("artifact: arquivo %q diverge do manifesto (hash/tamanho): %w",
				f.Path, ErrManifestMismatch)
		}
	}
	res := &VerifyResult{}
	extras, err := manifestExtras(dir, seen)
	if err != nil {
		return nil, err
	}
	res.Extras = extras

	// (b) Assinaturas: sem signer o manifesto é só-integridade — a
	// política unsigned do store decide, como no trailer ausente.
	if len(m.Signatures) == 0 {
		if err := unsignedPolicyError(store, "manifesto"); err != nil {
			return nil, err
		}
		res.Unsigned = true
		return res, nil
	}

	minSigs := minSignaturesResolve(store)
	if len(m.Signatures) < minSigs {
		return nil, fmt.Errorf("artifact: %d assinatura(s) no manifesto, política exige >= %d signatário(s) distinto(s): %w",
			len(m.Signatures), minSigs, ErrInsufficientSigs)
	}

	digest, err := manifestDigest(m)
	if err != nil {
		return nil, err
	}
	res.Signers = make([]SignerInfo, 0, len(m.Signatures))
	distinct := make(map[string]struct{}, len(m.Signatures))
	for i, ms := range m.Signatures {
		sigBytes, err := base64.StdEncoding.DecodeString(ms.Signature)
		if err != nil {
			return nil, fmt.Errorf("artifact: assinatura %d do manifesto não é base64 válido: %v", i, err)
		}
		sinfo, err := verifySignedEntry(i, ms.Algorithm, sigBytes, ms.Chain,
			manifestSignaturePayload(ms.Algorithm, digest), store, crls, at)
		if err != nil {
			return nil, err
		}
		// O fingerprint declarado é o identificador auditável do
		// signatário — divergência da chave real da folha é adulteração
		// da entrada (a verificação usaria a chave da folha de qualquer
		// forma, mas a declaração mentirosa não pode passar em silêncio).
		if ms.Fingerprint != sinfo.Fingerprint {
			return nil, fmt.Errorf("artifact: assinatura %d: fingerprint declarado %q difere da chave da folha %q: %w",
				i, ms.Fingerprint, sinfo.Fingerprint, ErrBadSignature)
		}
		res.Signers = append(res.Signers, sinfo)
		distinct[sinfo.Fingerprint] = struct{}{}
	}
	// min_signatures conta signatários DISTINTOS — N entradas da mesma
	// chave verificam, mas não satisfazem quorum de N.
	if len(distinct) < minSigs {
		return nil, fmt.Errorf("artifact: %d signatário(s) distinto(s) no manifesto, política exige >= %d: %w",
			len(distinct), minSigs, ErrInsufficientSigs)
	}
	return res, nil
}

// LoadManifest lê e valida um manifesto: JSON estrito (campos
// desconhecidos e trailing data são erro — mesma postura do trust store),
// tamanho máximo, versão suportada e entries válidos (path canônico
// relativo, sha3_256 em hex minúsculo, sem duplicatas). A validação de
// path é segurança, não higiene: um "files[].path" com ".." faria
// VerifyManifest ler fora do diretório de release.
func LoadManifest(path string) (*Manifest, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("artifact: ler manifesto: %w", err)
	}
	body, err := io.ReadAll(io.LimitReader(f, maxManifestSize+1))
	f.Close()
	if err != nil {
		return nil, fmt.Errorf("artifact: ler manifesto: %w", err)
	}
	if len(body) > maxManifestSize {
		return nil, fmt.Errorf("artifact: manifesto excede o tamanho máximo de %d bytes", maxManifestSize)
	}
	var m Manifest
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("artifact: manifesto inválido: %w", err)
	}
	if dec.More() {
		return nil, errors.New("artifact: manifesto inválido: dados após o objeto JSON")
	}
	if err := validateManifest(&m); err != nil {
		return nil, err
	}
	return &m, nil
}

// SaveManifest grava o manifesto em path com escrita atômica (tmp no
// mesmo diretório + fsync + rename + fsync do dir — writeFileAtomic do
// pacote) e JSON indentado para revisão humana. O manifesto é validado
// antes de escrever — um manifesto inválido nunca chega ao disco por
// este caminho.
func SaveManifest(path string, m *Manifest) error {
	if m == nil {
		return errors.New("artifact: manifesto ausente")
	}
	if err := validateManifest(m); err != nil {
		return err
	}
	body, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("artifact: serializar manifesto: %w", err)
	}
	body = append(body, '\n')
	return writeFileAtomic(path, body, 0o644)
}

// manifestDigest é o SHA3-256 da forma canônica do manifesto SEM as
// assinaturas — o conteúdo coberto por cada ManifestSig. Canônico =
// json.Marshal da struct com Signatures nil: o encoding/json de Go é
// determinístico por ordem de campo de struct (mesmo padrão de
// pqc.canonicalCertificate e trust.canonicalCRL).
func manifestDigest(m *Manifest) ([32]byte, error) {
	body, err := canonicalManifest(m)
	if err != nil {
		return [32]byte{}, fmt.Errorf("artifact: serializar manifesto: %w", err)
	}
	return sha3.Sum256(body), nil
}

func canonicalManifest(m *Manifest) ([]byte, error) {
	cm := *m
	cm.Signatures = nil
	return json.Marshal(cm)
}

// manifestSignaturePayload monta o objeto coberto por uma assinatura de
// manifesto: lp64be(domínio) || lp64be(alg) || manifestDigest. O digest
// tem tamanho fixo (32 bytes) e dispensa prefixo — mesmo formato de
// signaturePayload (trailer) e pqc. SignManifest e VerifyManifest
// constroem exatamente este buffer — manter em sincronia.
func manifestSignaturePayload(alg string, digest [32]byte) []byte {
	out := appendLengthPrefixed(nil, []byte(manifestSigDomain))
	out = appendLengthPrefixed(out, []byte(alg))
	return append(out, digest[:]...)
}

// validateManifest confere versão e cada entrada de files: path
// relativo canônico com "/", sha3_256 canônico (64 hex minúsculos),
// tamanho não-negativo e sem paths duplicados. É chamada por
// LoadManifest (arquivo), SignManifest/SaveManifest (saída) e
// VerifyManifest (manifesto construído em memória pode trazer as mesmas
// patologias de um arquivo adulterado).
func validateManifest(m *Manifest) error {
	if m.Version != manifestVersion {
		return fmt.Errorf("artifact: versão de manifesto %d não suportada", m.Version)
	}
	seen := make(map[string]struct{}, len(m.Files))
	for i, f := range m.Files {
		if err := validManifestPath(f.Path); err != nil {
			return fmt.Errorf("artifact: files[%d].path %q inválido: %w", i, f.Path, err)
		}
		if _, dup := seen[f.Path]; dup {
			return fmt.Errorf("artifact: files[%d].path %q duplicado", i, f.Path)
		}
		seen[f.Path] = struct{}{}
		if err := validManifestDigest(f.SHA3256); err != nil {
			return fmt.Errorf("artifact: files[%d].sha3_256 inválido: %w", i, err)
		}
		if f.Size < 0 {
			return fmt.Errorf("artifact: files[%d].size %d inválido", i, f.Size)
		}
	}
	return nil
}

// validManifestPath exige path relativo canônico com separador "/":
// sem vazio, absoluto, "\" (separador Windows — não-normalizado seria
// ambiguidade entre plataformas), "." ou qualquer referência a ".."
// (path traversal fora do diretório de release). Canônico = path.Clean
// identidade: "//", "/./" e "a/../b" são rejeitados de uma vez.
func validManifestPath(p string) error {
	if p == "" {
		return errors.New("vazio")
	}
	if strings.Contains(p, "\\") {
		return errors.New("separador '\\' não permitido (use '/')")
	}
	if strings.HasPrefix(p, "/") || filepath.IsAbs(p) {
		return errors.New("caminho absoluto não permitido")
	}
	if p == "." || p == ".." || strings.HasPrefix(p, "../") {
		return errors.New("não pode referenciar fora do diretório de release")
	}
	if p != path.Clean(p) {
		return errors.New("caminho não canônico")
	}
	return nil
}

// validManifestDigest exige o formato canônico do sha3_256: exatamente
// 64 hex minúsculos — a mesma postura do fingerprint do trust store:
// uma única grafia por valor, sem normalização silenciosa.
func validManifestDigest(h string) error {
	if len(h) != 64 {
		return fmt.Errorf("hash com %d caracteres, esperado 64 hex", len(h))
	}
	for _, c := range h {
		switch {
		case c >= '0' && c <= '9', c >= 'a' && c <= 'f':
		case c >= 'A' && c <= 'F':
			return errors.New("hash deve ser hex minúsculo (formato canônico)")
		default:
			return fmt.Errorf("caractere %q não é hex", c)
		}
	}
	return nil
}

// manifestPatterns normaliza e valida os padrões de exclusão: aceita
// lista ou entradas com vírgula ("*.sig,*.tmp"), converte separadores
// para "/" e rejeita padrão malformado — errar o glob e excluir de
// menos colocaria lixo no release; errar de mais roubaria arquivo.
func manifestPatterns(exclude []string) ([]string, error) {
	var out []string
	for _, raw := range exclude {
		for _, pat := range strings.Split(raw, ",") {
			pat = strings.TrimSpace(filepath.ToSlash(pat))
			if pat == "" {
				continue
			}
			if _, err := path.Match(pat, ""); err != nil {
				return nil, fmt.Errorf("artifact: padrão de exclusão inválido %q: %w", pat, err)
			}
			out = append(out, pat)
		}
	}
	return out, nil
}

// manifestExcluded decide se o path relativo (separador "/") cai em
// algum padrão: pattern com "/" casa o path inteiro; pattern sem "/"
// casa também o basename — "*.sig" exclui "sub/x.sig", a leitura
// intuitiva do operador.
func manifestExcluded(rel string, patterns []string) bool {
	base := path.Base(rel)
	for _, pat := range patterns {
		if ok, _ := path.Match(pat, rel); ok {
			return true
		}
		if !strings.Contains(pat, "/") {
			if ok, _ := path.Match(pat, base); ok {
				return true
			}
		}
	}
	return false
}

// manifestExtras devolve, ordenados, os arquivos regulares de dir que
// não constam em seen — usando o mesmo filtro de BuildManifest (arquivos
// regulares, basenames de manifesto fora): um symlink ou o próprio
// MANIFEST.xpsig.json não vira "extra" espúrio.
func manifestExtras(dir string, seen map[string]struct{}) ([]string, error) {
	var extras []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		if manifestBaseNames[path.Base(relSlash)] {
			return nil
		}
		if _, ok := seen[relSlash]; !ok {
			extras = append(extras, relSlash)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("artifact: varrer diretório %s: %w", dir, err)
	}
	sort.Strings(extras)
	return extras, nil
}

// hashFileSHA3 devolve SHA3-256 e tamanho do arquivo em streaming —
// releases podem ter artefatos grandes e o hash não precisa carregar o
// arquivo inteiro em memória.
func hashFileSHA3(path string) ([32]byte, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return [32]byte{}, 0, err
	}
	h := sha3.New256()
	n, err := io.Copy(h, f)
	cerr := f.Close()
	if err != nil {
		return [32]byte{}, 0, err
	}
	if cerr != nil {
		return [32]byte{}, 0, cerr
	}
	var d [32]byte
	copy(d[:], h.Sum(nil))
	return d, n, nil
}
