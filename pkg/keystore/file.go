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

package keystore

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"

	"github.com/advpl/compiler/pkg/pqc"
)

// Formato do key file v2: material privado cifrado com
// XChaCha20-Poly1305 sob chave derivada da passphrase via Argon2id. Os
// parâmetros do KDF são gravados no arquivo para permitir endurecimento
// futuro sem mudar o formato. O AEAD usa kind+algorithm como AAD, então
// adulterar esses campos no JSON invalida o ciphertext.
const (
	keyFileVersion  = 2
	kindSigPrivate  = "signature-private"
	kindKEMPrivate  = "kem-private"
	kdfNameArgon2id = "argon2id"
	aeadXChaCha20   = "XCHACHA20-POLY1305"
	argonTime       = 3
	argonMemoryKiB  = 256 * 1024
	argonThreads    = 2
	argonKeyLen     = 32
	keyFileSaltLen  = 16
	maxKeyFileSize  = 4 << 20 // 4 MiB: arquivo JSON nunca passa disso
	kdfMinTime      = 1
	kdfMaxTime      = 10
	kdfMinMemoryMB  = 1
	kdfMaxMemoryMB  = 4096 // cap anti-DoS: memory_mb vem do arquivo
)

// ErrNoPassphrase é a sentinela de "key file v2 sem passphrase resolvida":
// a CLI a usa para distinguir essa falha de um arquivo corrompido e abrir
// o prompt TTY no retry (errors.Is).
var ErrNoPassphrase = errors.New("passphrase ausente")

// keyFileAAD vincula o ciphertext aos metadados do arquivo: kind e
// algorithm alterados no JSON mudam o AAD e falham na autenticação.
func keyFileAAD(kind, algorithm string) []byte {
	return []byte(kind + "\x00" + algorithm)
}

type keyFileV2 struct {
	Version   int          `json:"version"`
	Kind      string       `json:"kind"`
	Algorithm string       `json:"algorithm"`
	PublicKey string       `json:"public_key"`
	KDF       *keyFileKDF  `json:"kdf,omitempty"`
	Secret    *keyFileBlob `json:"secret,omitempty"`
}

type keyFileKDF struct {
	Name     string `json:"name"`
	Salt     string `json:"salt"`
	Time     uint32 `json:"time"`
	MemoryMB uint32 `json:"memory_mb"`
	Threads  uint8  `json:"threads"`
}

type keyFileBlob struct {
	AEAD       string `json:"aead"`
	Nonce      string `json:"nonce"`
	Ciphertext string `json:"ciphertext"`
}

func zeroBytes(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// WriteSigner grava um key file v2 de assinatura em path, com a chave
// privada de kp cifrada sob passphrase. A escrita é atômica (tmp + fsync +
// rename) e o arquivo resultante tem permissão 0600.
func WriteSigner(path, kind string, kp *pqc.KeyPair, passphrase []byte) error {
	if kind != kindSigPrivate {
		return fmt.Errorf("keystore: kind %q inválido para chave de assinatura; esperado %q", kind, kindSigPrivate)
	}
	return writeKeyFile(path, kind, kp, passphrase)
}

// WriteDecrypter grava um key file v2 KEM em path, com a chave privada de
// kp cifrada sob passphrase. A escrita é atômica (tmp + fsync + rename) e o
// arquivo resultante tem permissão 0600.
func WriteDecrypter(path, kind string, kp *pqc.KeyPair, passphrase []byte) error {
	if kind != kindKEMPrivate {
		return fmt.Errorf("keystore: kind %q inválido para chave KEM; esperado %q", kind, kindKEMPrivate)
	}
	return writeKeyFile(path, kind, kp, passphrase)
}

func writeKeyFile(path, kind string, kp *pqc.KeyPair, passphrase []byte) error {
	if kp == nil || len(kp.Private) == 0 {
		return errors.New("keystore: kind privado exige material privado no KeyPair")
	}
	if len(kp.Public) == 0 {
		return errors.New("keystore: KeyPair sem chave pública")
	}
	if len(passphrase) == 0 {
		return errors.New("keystore: passphrase obrigatória para gravar chave privada")
	}

	salt := make([]byte, keyFileSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return fmt.Errorf("keystore: gerar salt: %w", err)
	}
	key := argon2.IDKey(passphrase, salt, argonTime, argonMemoryKiB, argonThreads, argonKeyLen)
	defer zeroBytes(key)
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return fmt.Errorf("keystore: criar AEAD: %w", err)
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return fmt.Errorf("keystore: gerar nonce: %w", err)
	}

	kf := keyFileV2{
		Version:   keyFileVersion,
		Kind:      kind,
		Algorithm: kp.Algorithm,
		PublicKey: base64.StdEncoding.EncodeToString(kp.Public),
		KDF: &keyFileKDF{
			Name:     kdfNameArgon2id,
			Salt:     base64.StdEncoding.EncodeToString(salt),
			Time:     argonTime,
			MemoryMB: argonMemoryKiB / 1024,
			Threads:  argonThreads,
		},
		Secret: &keyFileBlob{
			AEAD:       aeadXChaCha20,
			Nonce:      base64.StdEncoding.EncodeToString(nonce),
			Ciphertext: base64.StdEncoding.EncodeToString(aead.Seal(nil, nonce, kp.Private, keyFileAAD(kind, kp.Algorithm))),
		},
	}
	body, err := json.MarshalIndent(kf, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	return writeFileAtomic(path, body, 0o600)
}

func writeFileAtomic(path string, body []byte, perm os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")
	if err != nil {
		return fmt.Errorf("keystore: criar arquivo temporário: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(perm); err != nil {
		tmp.Close()
		return fmt.Errorf("keystore: ajustar permissão: %w", err)
	}
	if _, err := tmp.Write(body); err != nil {
		tmp.Close()
		return fmt.Errorf("keystore: escrever key file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("keystore: fsync: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("keystore: fechar key file: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("keystore: renomear key file: %w", err)
	}
	// fsync do diretório garante a durabilidade do rename (best-effort: nem
	// todo FS suporta sync em dir, ex. Windows).
	if d, err := os.Open(filepath.Dir(path)); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// fileProvider mantém o material cifrado e a passphrase em memória; a chave
// privada só existe em claro durante uma operação de Sign/Decapsulate.
type fileProvider struct {
	algorithm  string
	public     []byte
	pass       []byte
	kdf        keyFileKDF
	salt       []byte
	nonce      []byte
	ciphertext []byte
	aad        []byte
}

func (p *fileProvider) privateKey() ([]byte, error) {
	key := argon2.IDKey(p.pass, p.salt, p.kdf.Time, p.kdf.MemoryMB*1024, p.kdf.Threads, argonKeyLen)
	defer zeroBytes(key)
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, fmt.Errorf("keystore: criar AEAD: %w", err)
	}
	plain, err := aead.Open(nil, p.nonce, p.ciphertext, p.aad)
	if err != nil {
		return nil, errors.New("keystore: passphrase incorreta ou key file corrompido")
	}
	return plain, nil
}

func (p *fileProvider) Algorithm() string { return p.algorithm }

func (p *fileProvider) Public() []byte { return append([]byte(nil), p.public...) }

type fileSigner struct{ *fileProvider }

// Sign decifra a chave privada sob demanda e assina msg. Cada chamada paga
// uma derivação Argon2id (~1s com os parâmetros padrão): callers não devem
// usar este provider para assinatura em lote.
func (s *fileSigner) Sign(msg []byte) ([]byte, error) {
	priv, err := s.privateKey()
	if err != nil {
		return nil, err
	}
	defer zeroBytes(priv)
	return pqc.Sign(s.algorithm, priv, msg)
}

type fileDecrypter struct{ *fileProvider }

// Decapsulate decifra a chave privada sob demanda e decapsula ciphertext.
// Cada chamada paga uma derivação Argon2id (~1s com os parâmetros padrão):
// callers não devem usar este provider para decapsulamento em lote.
func (d *fileDecrypter) Decapsulate(ciphertext []byte) ([]byte, error) {
	priv, err := d.privateKey()
	if err != nil {
		return nil, err
	}
	defer zeroBytes(priv)
	return pqc.Decapsulate(d.algorithm, priv, ciphertext)
}

// openFileSigner despacha pelo campo version do arquivo: v1 abre o
// provider legado read-only (legacy.go), v2 o provider cifrado.
func openFileSigner(uri string, opts *OpenOptions) (Signer, error) {
	body, version, err := probeKeyFile(uri)
	if err != nil {
		return nil, err
	}
	switch version {
	case KeyFileV1Version:
		if err := rejectPassphraseForV1(opts); err != nil {
			return nil, err
		}
		return openV1Signer(body)
	case keyFileVersion:
		p, err := openKeyFileV2(body, kindSigPrivate, opts)
		if err != nil {
			return nil, err
		}
		return &fileSigner{p}, nil
	default:
		return nil, fmt.Errorf("keystore: versão de key file %d não suportada", version)
	}
}

// openFileDecrypter despacha pelo campo version do arquivo: v1 abre o
// provider legado read-only (legacy.go), v2 o provider cifrado.
func openFileDecrypter(uri string, opts *OpenOptions) (Decrypter, error) {
	body, version, err := probeKeyFile(uri)
	if err != nil {
		return nil, err
	}
	switch version {
	case KeyFileV1Version:
		if err := rejectPassphraseForV1(opts); err != nil {
			return nil, err
		}
		return openV1Decrypter(body)
	case keyFileVersion:
		p, err := openKeyFileV2(body, kindKEMPrivate, opts)
		if err != nil {
			return nil, err
		}
		return &fileDecrypter{p}, nil
	default:
		return nil, fmt.Errorf("keystore: versão de key file %d não suportada", version)
	}
}

// probeKeyFile lê o arquivo da URI (com cap de tamanho) e devolve o body e
// a versão do formato para o dispatch v1/v2.
func probeKeyFile(uri string) ([]byte, int, error) {
	path, err := fileURIPath(uri)
	if err != nil {
		return nil, 0, err
	}
	body, err := readKeyFilePath(path)
	if err != nil {
		return nil, 0, err
	}
	version, err := keyFileVersionOf(body)
	if err != nil {
		return nil, 0, err
	}
	return body, version, nil
}

// readKeyFilePath lê um key file por caminho com o cap de tamanho do
// formato — usado pelo provider file:// e por Migrate/ReadV1.
func readKeyFilePath(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("keystore: ler key file: %w", err)
	}
	body, err := io.ReadAll(io.LimitReader(f, maxKeyFileSize+1))
	f.Close()
	if err != nil {
		return nil, fmt.Errorf("keystore: ler key file: %w", err)
	}
	if len(body) > maxKeyFileSize {
		return nil, fmt.Errorf("keystore: key file excede o tamanho máximo de %d bytes", maxKeyFileSize)
	}
	return body, nil
}

// keyFileVersionOf lê só o campo version para o dispatch entre formatos;
// o body completo é re-parseado pelo provider da versão correspondente.
func keyFileVersionOf(body []byte) (int, error) {
	var head struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(body, &head); err != nil {
		return 0, fmt.Errorf("keystore: key file inválido: %w", err)
	}
	return head.Version, nil
}

// openKeyFileV2 valida e decifra os metadados de um body já identificado
// como v2 (version conferido por probeKeyFile).
func openKeyFileV2(body []byte, wantKind string, opts *OpenOptions) (*fileProvider, error) {
	var kf keyFileV2
	if err := json.Unmarshal(body, &kf); err != nil {
		return nil, fmt.Errorf("keystore: key file inválido: %w", err)
	}
	if kf.Kind != wantKind {
		return nil, fmt.Errorf("keystore: kind %q inválido; esperado %q", kf.Kind, wantKind)
	}
	if kf.Algorithm == "" {
		return nil, errors.New("keystore: key file sem algorithm")
	}
	public, err := base64.StdEncoding.DecodeString(kf.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("keystore: public_key inválida: %w", err)
	}
	if kf.Secret == nil || kf.KDF == nil {
		return nil, fmt.Errorf("keystore: key file %q não contém material privado", wantKind)
	}
	if kf.KDF.Name != kdfNameArgon2id {
		return nil, fmt.Errorf("keystore: kdf %q não suportado; esperado %q", kf.KDF.Name, kdfNameArgon2id)
	}
	// Cap anti-DoS: time/memory vêm do arquivo e controlam alocação e tempo
	// de CPU do Argon2id; validar antes de qualquer derivação.
	if kf.KDF.Time < kdfMinTime || kf.KDF.Time > kdfMaxTime {
		return nil, fmt.Errorf("keystore: kdf.time %d fora do intervalo permitido [%d,%d]", kf.KDF.Time, kdfMinTime, kdfMaxTime)
	}
	if kf.KDF.MemoryMB < kdfMinMemoryMB || kf.KDF.MemoryMB > kdfMaxMemoryMB {
		return nil, fmt.Errorf("keystore: kdf.memory_mb %d fora do intervalo permitido [%d,%d]", kf.KDF.MemoryMB, kdfMinMemoryMB, kdfMaxMemoryMB)
	}
	if kf.KDF.Threads < 1 {
		return nil, errors.New("keystore: kdf.threads deve ser >= 1")
	}
	if kf.Secret.AEAD != aeadXChaCha20 {
		return nil, fmt.Errorf("keystore: aead %q não suportado; esperado %q", kf.Secret.AEAD, aeadXChaCha20)
	}
	salt, err := base64.StdEncoding.DecodeString(kf.KDF.Salt)
	if err != nil {
		return nil, fmt.Errorf("keystore: salt inválido: %w", err)
	}
	if len(salt) < 8 {
		return nil, fmt.Errorf("keystore: salt com tamanho %d, mínimo 8", len(salt))
	}
	nonce, err := base64.StdEncoding.DecodeString(kf.Secret.Nonce)
	if err != nil {
		return nil, fmt.Errorf("keystore: nonce inválido: %w", err)
	}
	if len(nonce) != chacha20poly1305.NonceSizeX {
		return nil, fmt.Errorf("keystore: nonce com tamanho %d, esperado %d", len(nonce), chacha20poly1305.NonceSizeX)
	}
	ciphertext, err := base64.StdEncoding.DecodeString(kf.Secret.Ciphertext)
	if err != nil {
		return nil, fmt.Errorf("keystore: ciphertext inválido: %w", err)
	}
	pass, err := opts.resolvePassphrase()
	if err != nil {
		return nil, err
	}
	if len(pass) == 0 {
		return nil, fmt.Errorf("keystore: %w; informe via OpenOptions.Passphrase ou OpenOptions.PassEnv (--pass-env/prompt)", ErrNoPassphrase)
	}
	// Quando a passphrase veio de PassEnv, resolvePassphrase alocou um slice
	// novo que é nosso: zera ao sair (sucesso ou erro). Quando veio de
	// opts.Passphrase o slice pertence ao caller e não deve ser tocado.
	if len(opts.Passphrase) == 0 {
		defer zeroBytes(pass)
	}

	p := &fileProvider{
		algorithm:  kf.Algorithm,
		public:     public,
		pass:       append([]byte(nil), pass...),
		kdf:        *kf.KDF,
		salt:       salt,
		nonce:      nonce,
		ciphertext: ciphertext,
		aad:        keyFileAAD(kf.Kind, kf.Algorithm),
	}
	// Valida a passphrase agora para falhar cedo; o material decifrado é
	// descartado e recriado sob demanda em Sign/Decapsulate.
	plain, err := p.privateKey()
	if err != nil {
		return nil, err
	}
	zeroBytes(plain)
	return p, nil
}

// fileURIPath extrai o caminho de uma URI file://. O provider recebe a URI
// original (scheme pode vir em qualquer caixa), então o corte é feito no
// primeiro ':' e não por prefixo fixo. Authority deve ser vazia ou
// "localhost" — file://host/path é rejeitado (não há transporte remoto).
func fileURIPath(uri string) (string, error) {
	_, rest, found := strings.Cut(uri, ":")
	if !found {
		return "", fmt.Errorf("keystore: URI sem scheme: %q", uri)
	}
	if strings.HasPrefix(rest, "//") {
		host, p, _ := strings.Cut(rest[2:], "/")
		if host != "" && !strings.EqualFold(host, "localhost") {
			return "", fmt.Errorf("keystore: authority %q não suportada em file:// (esperado vazio ou localhost)", host)
		}
		rest = "/" + p
	}
	if rest == "" {
		return "", fmt.Errorf("keystore: URI sem caminho de arquivo: %q", uri)
	}
	// file:///C:/x (Windows) extrai /C:/x — a '/' inicial é artefato da
	// sintaxe de URI hierárquica, não parte do caminho: sem removê-la o
	// open no Windows falha com "volume label syntax is incorrect". Vale
	// em qualquer SO: ninguém nomeia arquivo Unix real como /C:/...
	if len(rest) >= 3 && rest[0] == '/' && rest[2] == ':' &&
		(rest[1] >= 'A' && rest[1] <= 'Z' || rest[1] >= 'a' && rest[1] <= 'z') {
		rest = rest[1:]
	}
	return rest, nil
}

// ReadKeyPair abre um key file (v1 ou v2) e devolve o pqc.KeyPair
// completo — material privado EM CLARO retido na memória do processo.
// Uso exclusivo de daemons e natives que assinam/decapsulam
// continuamente (custo de Argon2id pago uma única vez); o caller deve
// tratar o KeyPair como sensível — não serializar, não logar, zerar com
// zeroBytes no descarte se aplicável. Para uso pontual, prefira
// OpenSigner/OpenDecrypter, que não expõem o material privado.
//
// A detecção de kind (signature-private/kem-private) vem do próprio
// arquivo — v1 pelo campo kind, v2 pelo campo kind do envelope.
func ReadKeyPair(uri string, opts *OpenOptions) (*pqc.KeyPair, error) {
	body, version, err := probeKeyFile(uri)
	if err != nil {
		return nil, err
	}
	switch version {
	case KeyFileV1Version:
		key, err := parseV1(body)
		if err != nil {
			return nil, err
		}
		if len(key.private) == 0 {
			return nil, fmt.Errorf("keystore: key file %q não contém material privado", key.kind)
		}
		return &pqc.KeyPair{Algorithm: key.algorithm, Public: key.public, Private: key.private}, nil
	case keyFileVersion:
		var kf keyFileV2
		if err := json.Unmarshal(body, &kf); err != nil {
			return nil, fmt.Errorf("keystore: key file inválido: %w", err)
		}
		if kf.Kind != kindSigPrivate && kf.Kind != kindKEMPrivate {
			return nil, fmt.Errorf("keystore: kind %q não suportado", kf.Kind)
		}
		p, err := openKeyFileV2(body, kf.Kind, opts)
		if err != nil {
			return nil, err
		}
		priv, err := p.privateKey()
		if err != nil {
			return nil, err
		}
		return &pqc.KeyPair{Algorithm: p.algorithm, Public: p.public, Private: priv}, nil
	default:
		return nil, fmt.Errorf("keystore: versão de key file %d não suportada", version)
	}
}
