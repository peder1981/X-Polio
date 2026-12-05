package artifact

import "errors"

// Erros sentinela de ParseTrailer/ExtractPayload. Todos os erros retornados
// pelo parser embrulham um destes via %w — use errors.Is para classificar a
// falha sem depender do texto da mensagem.
var (
	// ErrUnsigned é classificação, não falha: o arquivo não termina com o
	// magic "XPOLIOSIG\x01", logo é um artefato legado v0 sem trailer.
	ErrUnsigned = errors.New("artefato sem trailer de assinatura")
	// ErrMalformed indica trailer corrompido ou hostilmente construído:
	// magic truncado, sigblock_len inconsistente com o tamanho real,
	// offsets fora dos limites, sig_count/alg_id_len/sig_len/chain_len
	// absurdos ou JSON de cadeia/envelope inválido.
	ErrMalformed = errors.New("trailer de assinatura malformado")
	// ErrTampered indica artefato adulterado: o SHA3-256 do payload extraído
	// não confere com o digest gravado no trailer. Distingue adulteração de
	// autoria inválida (esta última é detectada na verificação de assinatura).
	ErrTampered = errors.New("artefato adulterado: digest do payload não confere")
	// ErrAlreadySigned é usado por Sign (Task 9) para rejeitar re-assinatura
	// de artefato que já possui trailer com sig_count > 0.
	ErrAlreadySigned = errors.New("artefato já possui trailer de assinatura")
	// ErrEncrypted é usado por ExtractPayload com política de decifragem
	// (Task 12): payload cifrado exige Decrypter; sem ele a extração falha.
	ErrEncrypted = errors.New("artefato cifrado: decrypter ausente")
)
