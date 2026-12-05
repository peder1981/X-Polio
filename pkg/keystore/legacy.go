package keystore

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/advpl/compiler/pkg/pqc"
)

// KeyFileV1Version marca o formato legado de key file: a chave privada
// viaja em base64 plaintext no campo private_key — o arquivo NÃO é
// cifrado. O provider v1 é read-only e não exige passphrase, para
// compatibilidade com arquivos antigos. Arquivos novos devem usar o
// formato v2 (WriteSigner/WriteDecrypter); os v1 existentes devem ser
// convertidos com Migrate.
const KeyFileV1Version = 1

// KeyFileV1 é o layout JSON do key file legado v1. ATENÇÃO: PrivateKey é
// material secreto em base64 sem cifragem — a proteção do arquivo depende
// apenas de permissões de filesystem.
type KeyFileV1 struct {
	Version    int    `json:"version"`
	Kind       string `json:"kind"`
	Algorithm  string `json:"algorithm"`
	PublicKey  string `json:"public_key"`
	PrivateKey string `json:"private_key,omitempty"`
}

// v1Key é o material decodificado de um KeyFileV1. private é plaintext e
// quem o detém deve zerá-lo com zeroBytes quando não for mais necessário.
type v1Key struct {
	kind      string
	algorithm string
	public    []byte
	private   []byte
}

// parseV1 decodifica body no formato v1. Exige version==1 e algorithm
// preenchido; private_key é opcional (arquivos de chave pública), quem
// precisa do material privado valida a presença depois.
func parseV1(body []byte) (*v1Key, error) {
	var kf KeyFileV1
	if err := json.Unmarshal(body, &kf); err != nil {
		return nil, fmt.Errorf("keystore: key file inválido: %w", err)
	}
	if kf.Version != KeyFileV1Version {
		return nil, fmt.Errorf("keystore: versão de key file %d não suportada pelo provider v1", kf.Version)
	}
	if kf.Algorithm == "" {
		return nil, errors.New("keystore: key file sem algorithm")
	}
	public, err := base64.StdEncoding.DecodeString(kf.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("keystore: public_key inválida: %w", err)
	}
	var private []byte
	if kf.PrivateKey != "" {
		private, err = base64.StdEncoding.DecodeString(kf.PrivateKey)
		if err != nil {
			return nil, fmt.Errorf("keystore: private_key inválida: %w", err)
		}
	}
	return &v1Key{kind: kf.Kind, algorithm: kf.Algorithm, public: public, private: private}, nil
}

// ReadV1 lê um key file legado v1 em path e devolve kind, algorithm e as
// chaves decodificadas. O formato v1 guarda private_key em base64
// plaintext (SEM cifragem): o caller deve zerar privateKey após o uso.
// Prefira Migrate + formato v2 para material novo.
func ReadV1(path string) (kind, algorithm string, publicKey, privateKey []byte, err error) {
	body, err := readKeyFilePath(path)
	if err != nil {
		return "", "", nil, nil, err
	}
	key, err := parseV1(body)
	if err != nil {
		return "", "", nil, nil, err
	}
	return key.kind, key.algorithm, key.public, key.private, nil
}

// v1Provider é o provider read-only do formato legado v1. A chave privada
// fica em claro na struct porque o próprio arquivo a guarda em plaintext
// — não há o que decifrar nem passphrase a exigir (qualquer
// OpenOptions.Passphrase é ignorada). ATENÇÃO: v1 não é cifrado; migre com
// Migrate para o formato v2.
type v1Provider struct {
	algorithm string
	public    []byte
	private   []byte
}

func (p *v1Provider) Algorithm() string { return p.algorithm }

func (p *v1Provider) Public() []byte { return append([]byte(nil), p.public...) }

type v1Signer struct{ *v1Provider }

// Sign assina com a chave privada em claro do arquivo v1.
func (s *v1Signer) Sign(msg []byte) ([]byte, error) {
	return pqc.Sign(s.algorithm, s.private, msg)
}

type v1Decrypter struct{ *v1Provider }

// Decapsulate decapsula com a chave privada em claro do arquivo v1.
func (d *v1Decrypter) Decapsulate(ciphertext []byte) ([]byte, error) {
	return pqc.Decapsulate(d.algorithm, d.private, ciphertext)
}

func openV1Signer(body []byte) (Signer, error) {
	key, err := parseV1(body)
	if err != nil {
		return nil, err
	}
	if key.kind != kindSigPrivate {
		zeroBytes(key.private)
		return nil, fmt.Errorf("keystore: kind %q inválido; esperado %q", key.kind, kindSigPrivate)
	}
	if len(key.private) == 0 {
		return nil, fmt.Errorf("keystore: key file %q não contém material privado", key.kind)
	}
	return &v1Signer{&v1Provider{algorithm: key.algorithm, public: key.public, private: key.private}}, nil
}

func openV1Decrypter(body []byte) (Decrypter, error) {
	key, err := parseV1(body)
	if err != nil {
		return nil, err
	}
	if key.kind != kindKEMPrivate {
		zeroBytes(key.private)
		return nil, fmt.Errorf("keystore: kind %q inválido; esperado %q", key.kind, kindKEMPrivate)
	}
	if len(key.private) == 0 {
		return nil, fmt.Errorf("keystore: key file %q não contém material privado", key.kind)
	}
	return &v1Decrypter{&v1Provider{algorithm: key.algorithm, public: key.public, private: key.private}}, nil
}

// Migrate converte um key file legado v1 (private_key em claro) para o
// formato v2 cifrado sob passphrase, gravando em outPath de forma atômica
// com permissão 0600. O arquivo de entrada é preservado — apagá-lo com
// segurança é decisão do caller. Recusa: entrada já em v2, kinds públicos
// (não carregam material privado) e arquivos privados sem private_key.
func Migrate(inPath, outPath string, passphrase []byte) error {
	body, err := readKeyFilePath(inPath)
	if err != nil {
		return err
	}
	version, err := keyFileVersionOf(body)
	if err != nil {
		return err
	}
	switch version {
	case KeyFileV1Version:
	case keyFileVersion:
		return errors.New("keystore: arquivo já está no formato v2; nada a migrar")
	default:
		return fmt.Errorf("keystore: versão de key file %d não suportada para migração", version)
	}
	key, err := parseV1(body)
	if err != nil {
		return err
	}
	defer zeroBytes(key.private)
	if key.kind != kindSigPrivate && key.kind != kindKEMPrivate {
		return fmt.Errorf("keystore: kind %q não contém chave privada; arquivo público não é migrável", key.kind)
	}
	if len(key.private) == 0 {
		return fmt.Errorf("keystore: key file %q não contém material privado", key.kind)
	}
	kp := &pqc.KeyPair{Algorithm: key.algorithm, Public: key.public, Private: key.private}
	if key.kind == kindSigPrivate {
		return WriteSigner(outPath, key.kind, kp, passphrase)
	}
	return WriteDecrypter(outPath, key.kind, kp, passphrase)
}
