package keystore

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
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
// futuro sem mudar o formato.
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
)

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
			Ciphertext: base64.StdEncoding.EncodeToString(aead.Seal(nil, nonce, kp.Private, nil)),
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
}

func (p *fileProvider) privateKey() ([]byte, error) {
	key := argon2.IDKey(p.pass, p.salt, p.kdf.Time, p.kdf.MemoryMB*1024, p.kdf.Threads, argonKeyLen)
	defer zeroBytes(key)
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, fmt.Errorf("keystore: criar AEAD: %w", err)
	}
	plain, err := aead.Open(nil, p.nonce, p.ciphertext, nil)
	if err != nil {
		return nil, errors.New("keystore: passphrase incorreta ou key file corrompido")
	}
	return plain, nil
}

func (p *fileProvider) Algorithm() string { return p.algorithm }

func (p *fileProvider) Public() []byte { return append([]byte(nil), p.public...) }

type fileSigner struct{ *fileProvider }

func (s *fileSigner) Sign(msg []byte) ([]byte, error) {
	priv, err := s.privateKey()
	if err != nil {
		return nil, err
	}
	defer zeroBytes(priv)
	return pqc.Sign(s.algorithm, priv, msg)
}

type fileDecrypter struct{ *fileProvider }

func (d *fileDecrypter) Decapsulate(ciphertext []byte) ([]byte, error) {
	priv, err := d.privateKey()
	if err != nil {
		return nil, err
	}
	defer zeroBytes(priv)
	return pqc.Decapsulate(d.algorithm, priv, ciphertext)
}

func openFileSigner(uri string, opts *OpenOptions) (Signer, error) {
	p, err := openKeyFile(uri, kindSigPrivate, opts)
	if err != nil {
		return nil, err
	}
	return &fileSigner{p}, nil
}

func openFileDecrypter(uri string, opts *OpenOptions) (Decrypter, error) {
	p, err := openKeyFile(uri, kindKEMPrivate, opts)
	if err != nil {
		return nil, err
	}
	return &fileDecrypter{p}, nil
}

func openKeyFile(uri, wantKind string, opts *OpenOptions) (*fileProvider, error) {
	path := fileURIPath(uri)
	if path == "" {
		return nil, fmt.Errorf("keystore: URI sem caminho de arquivo: %q", uri)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("keystore: ler key file: %w", err)
	}
	var kf keyFileV2
	if err := json.Unmarshal(body, &kf); err != nil {
		return nil, fmt.Errorf("keystore: key file inválido: %w", err)
	}
	switch kf.Version {
	case 1:
		return nil, errors.New("keystore: formato v1 não suportado por este provider; use migração")
	case keyFileVersion:
	default:
		return nil, fmt.Errorf("keystore: versão de key file %d não suportada", kf.Version)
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
	if kf.Secret.AEAD != aeadXChaCha20 {
		return nil, fmt.Errorf("keystore: aead %q não suportado; esperado %q", kf.Secret.AEAD, aeadXChaCha20)
	}
	salt, err := base64.StdEncoding.DecodeString(kf.KDF.Salt)
	if err != nil {
		return nil, fmt.Errorf("keystore: salt inválido: %w", err)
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
		return nil, errors.New("keystore: passphrase ausente; informe via OpenOptions.Passphrase ou OpenOptions.PassEnv (--pass-env/prompt)")
	}

	p := &fileProvider{
		algorithm:  kf.Algorithm,
		public:     public,
		pass:       append([]byte(nil), pass...),
		kdf:        *kf.KDF,
		salt:       salt,
		nonce:      nonce,
		ciphertext: ciphertext,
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
// primeiro ':' e não por prefixo fixo.
func fileURIPath(uri string) string {
	_, rest, found := strings.Cut(uri, ":")
	if !found {
		return ""
	}
	return strings.TrimPrefix(rest, "//")
}
