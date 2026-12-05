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

package pqc

// kat_test.go — known-answer tests (design §7).
//
// Vetores oficiais:
//   - Ed25519: RFC 8032 §7.1 TEST 1 (seed → pk, assinatura de msg vazia).
//   - ML-KEM-768: ACVP FIPS 203 keyGen tcId=26 (seed d||z → ek, dk),
//     extraído de cloudflare/circl@v1.6.5 kem/mlkem/testdata/ML-KEM-keyGen-FIPS203.
//   - ML-DSA-65: ACVP FIPS 204 keyGen tcId=26 (seed ξ → pk, sk),
//     extraído de cloudflare/circl@v1.6.5 sign/mldsa/testdata/ML-DSA-keyGen-FIPS204.
//
// Como pqc serializa a chave privada de assinatura como a SEED (não a sk
// expandida do circl), Sign(alg, seed) passa pelo mesmo DeriveKey testado
// contra o vetor — a cobertura KAT chega ao caminho real do pacote.
// Para a sk expandida, assert compacto: tamanho + SHA3-256(sk), suficiente
// para detectar qualquer drift do keygen sem embutir 4 KB de hex.

import (
	"bytes"
	"crypto/sha3"
	"encoding/hex"
	"testing"

	kemschemes "github.com/cloudflare/circl/kem/schemes"
	signschemes "github.com/cloudflare/circl/sign/schemes"
)

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("vetor KAT com hex inválido: %v", err)
	}
	return b
}

// RFC 8032 §7.1 TEST 1: seed → chave pública e assinatura sobre a
// mensagem vazia. O vetor é do próprio esquema Ed25519 subjacente —
// pqc.Sign adiciona prehash de domínio, então a asserção da sig vai via
// circl (caminho interno que pqc.Sign usa para o componente tradicional).
func TestKATEd25519RFC8032(t *testing.T) {
	seed := mustHex(t, "9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60")
	wantPK := mustHex(t, "d75a980182b10ab7d54bfed3c964073a0ee172f3daa62325af021a68f707511a")
	wantSig := mustHex(t, "e5564300c360ac729086e2cc806e828a84877f1eb8e5d974d873e065224901555fb8821590a33bacc61e39701cf9b46bd25bf5f0595bbe24655141438e7a100b")

	scheme := signschemes.ByName("Ed25519")
	if scheme == nil {
		t.Fatal("esquema Ed25519 indisponível")
	}
	pk, sk := scheme.DeriveKey(seed)
	pkb, err := pk.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(pkb, wantPK) {
		t.Fatalf("Ed25519 pk diverge do vetor RFC 8032")
	}
	sig := scheme.Sign(sk, nil, nil) // mensagem vazia, Ed25519 puro
	if !bytes.Equal(sig, wantSig) {
		t.Fatalf("Ed25519 sig diverge do vetor RFC 8032")
	}
	if !scheme.Verify(pk, nil, wantSig, nil) {
		t.Fatalf("assinatura do vetor não verifica")
	}

	// E pela API pública do pacote: a seed do vetor é a "chave privada"
	// serializada do pqc — Sign/Verify com ela deve fechar o round-trip.
	ourSig, err := Sign("Ed25519", seed, []byte("mensagem"))
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if err := Verify("Ed25519", wantPK, []byte("mensagem"), ourSig); err != nil {
		t.Fatalf("Verify com pk do vetor falhou: %v", err)
	}
}

// ACVP FIPS 203 keyGen tcId=26 (ML-KEM-768): seed = d||z (64 bytes) →
// ek (1184 B) e dk (2400 B). DeriveKeyPair é o mesmo caminho determinístico
// que kem.go usa.
func TestKATMLKEM768FIPS203(t *testing.T) {
	seed := mustHex(t, "e34a701c4c87582f42264ee422d3c684d97611f2523efe0c998af05056d693dca85768f3486bd32a01bf9a8f21ea938e648eae4e5448c34c3eb88820b159eedd")
	wantPK := mustHex(t, "6d14a071f7cc452558d5e71a7b087062ecb1386844588246126402b1fa1637733cd5f60cc84bcb646a7892614d7c51b1c7f1a2799132f13427dc482158da254470a59e00a4e49686fdc077559367270c2153f11007592c9c4310cf8a12c6a8713bd6bb51f3124f989ba0d54073cc242e0968780b875a869efb851586b9a868a384b9e6821b201b932c455369a739ec22569c977c212b381871813656af5b567ef893b584624c863a259000f17b254b98b185097c50ebb68b244342e05d4de520125b8e1033b1436093ace7ce8e71b458d525673363045a3b3eea9455428a398705a42327adb3774b7057f42b017ec0739a983f19e8214d09195fa24d2d571db73c19a6f8460e50830d415f627b88e94a7b153791a0c0c7e9484c74d53c714889f0e321b6660a532a5bc0e557fbca35e29bc611200ed3c633077a4d873c5cc67006b753bf6d6b7af6ca402ab618236c0affbc801f8222fbc36ce0984e2b18c944bbcbef03b1e1361c1f44b0d734afb1566cff8744da8b9943d6b45a3c09030702ca201ffe20cb7ec5b0d4149ee2c28e8b23374f471b57150d0ec9336261a2d5cb84a3acacc4289473a4c0abc617c9abc178734434c82e1685588a5c2ea2678f6b3c2228733130c466e5b86ef491153e48662247b875d201020b566b81b64d839ab4633baa8ace202baab4496297f9807adbbb1e332c6f8022b2a18cfdd4a82530b6d3f007c3353898d966cc2c21cb4244bd00443f209870acc42bc33068c724ec17223619c1093cca6aeb29500664d1225036b4b81091906969481f1c723c140b9d6c168f5b64bea69c5fd6385df7364b8723bcc85e038c7e464a900d68a2127818994217aec8bdb39a970a9963de93688e2ac82abcc22fb9277ba22009e878381a38163901c7d4c85019538d35caae9c41af8c929ee20bb08ca619e72c2f2262c1c9938572551ac02dc9268fbcc35d79011c3c090ad40a4f111c9be55c427eb796c1932d8673579af1b4c638b0944489012a2559a3b02481b01ac30ba8960f80c0c2b3947d36a12c080498bee448716c973416c8242804a3da099ee137b0ba90fe4a5c6a89200276a0cfb643ec2c56a2d708d7b4373e44c1502a763a600586e6cda6273897d44448287dc2e602dc39200bf6166236559fd12a60892aeb153dd651bb469910b4b34669f91da8654d1eb72eb6e02800b3b0a7d0a48c836854d3a83e65569cb7230bb44f3f143a6dec5f2c39ab90f274f2088bd3d6a6fca0070273bedc84777fb52e3c558b0ae06183d5a48d452f68e15207f861627aca14279630f82ec3a0ca078633b600afa79743a600215be5637458ce2ce8aff5a08eb5017b2c766577479f8dc6bf9f5cc75089932161b96cea406620aedb630407f7687ebbb4814c7981637a48a90de68031e062a7af7612b4f5c7a6da86bd136529e64295a5613ea73bd3d4448cb81f243135c0a660beb9c17e651def469a7d90a15d3481090bcbf227012328941fa46f39c5006ad93d458aa6add655862b418c3094f551460df2153a5810a7da74f0614c2588be49dc6f5e88154642bd1d3762563326433507156a57c57694bdd26e7a246feb723aed67b04887c8e476b48cab59e5362f26a9ef50c2bc80ba146226216fe62968a60d04e8c170d741c7a2b0e1abdac968")
	wantSKSHA3 := mustHex(t, "a4e8ba80bb7a745e936d47784c07ffa6a314caf5a8deb4648c5c2d6ae930ebcd")

	scheme := kemschemes.ByName("ML-KEM-768")
	if scheme == nil {
		t.Fatal("esquema ML-KEM-768 indisponível")
	}
	pk, sk := scheme.DeriveKeyPair(seed)
	pkb, err := pk.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	skb, err := sk.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(pkb, wantPK) {
		t.Fatalf("ML-KEM-768 ek diverge do vetor ACVP FIPS 203 tcId=26")
	}
	if len(skb) != 2400 {
		t.Fatalf("ML-KEM-768 dk com %d bytes, esperado 2400", len(skb))
	}
	if got := sha3.Sum256(skb); !bytes.Equal(got[:], wantSKSHA3) {
		t.Fatalf("ML-KEM-768 dk diverge do vetor ACVP FIPS 203 tcId=26 (sha3 %x)", got)
	}

	// Round-trip pela API pública: encapsula na ek do vetor, decapsula
	// com a dk correspondente — os dois lados do KEM têm de concordar.
	ct, ss1, err := Encapsulate("ML-KEM-768", pkb)
	if err != nil {
		t.Fatalf("Encapsulate: %v", err)
	}
	ss2, err := Decapsulate("ML-KEM-768", skb, ct)
	if err != nil {
		t.Fatalf("Decapsulate: %v", err)
	}
	if !bytes.Equal(ss1, ss2) {
		t.Fatalf("shared secrets divergem para o par do vetor")
	}
}

// ACVP FIPS 204 keyGen tcId=26 (ML-DSA-65): seed ξ (32 B) → pk (1952 B),
// sk expandida (4032 B). pqc guarda a seed como chave privada, então o
// vetor também valida Sign via o DeriveKey interno.
func TestKATMLDSA65FIPS204(t *testing.T) {
	seed := mustHex(t, "70cefb9aed5b68e018b079da8284b9d5cad5499ed9c265ff73588005d85c225c")
	wantPK := mustHex(t, "d2fd03f3a1b7f635af9f34d580a98f524c735bd5ba2355dc6e035bd21765580cbb111923f194a7cc8a7bb2ebc5c0e71aa637cc800e6103b850a539b2a39e1b6d713e5db8314c9ae1f8bf8a38f06afb9d73b161b0ffe3a4891706ae26d54ffb496df8dc0f1983509500c9abbd28e59b3fcdabbdadabd45ec31499378bde849e7c1f19b7044d67e05106d7136d95380d5605d4465d877557065df0a75d3c28542f40feed42ec7e280637b083d988bca5f6394e02396c4676184fb63318dafaf5bbdde00e308fe84019c2340a3f3e1c0865624970711283356ae14bd6b94d1c9ae188de1a8a2ca824a8eae2fe6afb38d83a2d99996ab21fe3e84c0be6b6da08879b677374fa7c691b13d40fa9d4cc26b2288d5a8c9a43724381004d61b0d57ff400314c8e30ee796af10f7ee21bf13d08180465abc72eddb080c6a07184e3eedc47c19aa7f09d1f3309e183a2bd9b0573dde474a81ba4f78d0c523d0c04f90060fd571a35c037e079c5e210d7390df568f2e2f03ce44420c82f3fe69eb9b48ee90962d6b0f24440648f71edb241ee6566fc1a64cabf66be6fecbcb1387c82a7bc202d9e367998e2a291af0cd1570677fe8d63a3285a2ea6eb29af9dc1aec1c36c4706b12baa20839692f286a6e0321468f7479345c4d52fbdb2f06725b554b89e2492612681acebc6c7bada9225818dbc35d64c22c48bff80a730d0716dfac99dfd5b8992611d0c93ee90bdb260022afe25d913e06effb59cb1f8a60cbfa5ab2f459a16f467e989525e0a37ebe56e833fde55db9d1530adcf45846df281e47caa1e0a27efde2107d354cea0f6a454692f04cd838ebdd46e191e5d9c11839a2c3f488a4fc7cd265a7b5d32b08cbdbfab9d2ccd76222c8ee37ddcbd2aa063ed861473a6454caea377850b1a2b9ddbbcb374fab5b12f351c8e5888872e5cd1f60a4fae1ff837d192c22beb41ee6fa392fcdf4550ff46b5ce906d017ef3077df132300d8bbfa9bb03c75e79e2f04c284ad06a44399649c3e2a2a8d1efe9b7a4e0c271047ab75908bff7df9e30eca547745bae23a86ff9a8b58c2538b88b866401076902dc5f0bd761687b49eafe36d350cbedfdd36c121cf23786bfcf7e47076496eab6bbda774049c2ebabe2de99c4c24f2db73684015b373977496760cf9ac23d8b623133db2de10d73fa6ad1c6dac8434f28c6e251ce7293cff3f3b61efcb5a435123670f29846a13df3ee712604461f1bab8f4ebc836de058978ae734396a98081b35cc98188a86949c99270d4709854c5b35b17f48a373134c814cc8a0f3e2fa807f2a918530907864778282d75e03a41b2504eed816a417a3ac6ba16080c39b7310192002a728f7f20395009a9e16767ce1971f5de7d229a50613369e4382045a8e81901f4dba8102f3d413fe35b326a874f233b719a7137600d35d33aeb6b7259624083aa968730c8f78292ad28f14eeabe660835984fe69ef23dec8c327c0eb0b882d587e1ec433da85c9fd1e0a34994dea240c854452d18c30f496e49ec904b602e0f5062edcda03280a53b4313574cc2c0d5471bc9613bdfd6641f5bd127bab5b5eb3d499a33114048220e819f8ee12ca922c8f17d9c9f51ad5bd6883b10e6aa2483ba49dc547da7686151344f4e9099b38e430b5226b059832cf03db48fb02dba4e61593dc4576360491890e53ec0e6ac73cf32b25d823b38456e286505a541e5aeee96b1914f5f76687ce2b0160227abed77993594bcd831366206d75714082f1c46f1f4439ac81a57af31c81c555307a070ffa94e0479b784bbd88a60cd4c7cfd94e6afe02f6b21f72af0dcd6609d40c965c14e5f2389183e53de930f7de1d44215cf49144844e8b87f78a7f132aefe22be80b4e3a05ee3a68ccf609ef44047402e4493046e6f9c767ff8a75e28b3ce077fde7e7eed313b5bf7e460127ca8182e9bc794c0dfa730fb920080575a751b5caec85a109b4422ba266743f0d032bda8f1ca6248cdb917530df1302a5f8c18dc642d52478c98c12a3f16ef2b62b4f59ea1bb58de7b65b3c7153ce6da5e4950746f80e087a0e3586d097791bf36def865d68591d39d0903773eea962147f34704138b54df7924cdd8c333db5e1a409ccb2b34e2c3c8c7fdd3fd8d012cbf382aaa85e83a12f235a2d147d035b7b28b34b6f57949f322482a7d4d3b15045c420d5addc7f0e69b4dc1cba58b01d872480b06a260d827d891b13c4c5ca50c748de3c771be61e9aa170165cb01f4bf5da27a7791d3ad3f6267b4cb4e61b28fa1708418d932dfc4161880c5d3b17a9663a9061fa8f1804315850fe4e7306c882b38227e867f80872cdc1944d472615ea4900ef7d270b881d4130f56c5cc980d92a47ada6657eb6f37a385d2d8cc993e1442eb05281853636991e34aadc68954d04e7adef76bf880f059b0cbb55d915a4b123e2f1339a073cbfbc409beff6400ae096d5ae18ec42cffad5b4980fa35bf03413adb5d7e6876ac355d1c9ed70ca2b973954d12b3cdd76ac6835db96003ed8c4e288b71fd77dbaa7635720e12ae0a317de808c664e317f55275791f3245ca4fe5d4d41077fc150a6e403d5a208e46eadbe8f2cfb8af472f4a0ceac015219478e6b86c958cf86525b7485c1734c7ef00e90683fff5dbd0a7d413a855021026a1b32013a4616cbcd3700acbc705be3efba625c69a025267bce9d135e3f5b5cc8c43956407e84b6663103e29c242035551ae797f56c6374be0c798c0cf398f1ed")
	wantSKSHA3 := mustHex(t, "dd8a5f0f0ff2f9d883d73a10ef50c1b020658379bbc92ee76ed414226e5ee709")

	scheme := signschemes.ByName("ML-DSA-65")
	if scheme == nil {
		t.Fatal("esquema ML-DSA-65 indisponível")
	}
	pk, sk := scheme.DeriveKey(seed)
	pkb, err := pk.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	skb, err := sk.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(pkb, wantPK) {
		t.Fatalf("ML-DSA-65 pk diverge do vetor ACVP FIPS 204 tcId=26")
	}
	if len(skb) != 4032 {
		t.Fatalf("ML-DSA-65 sk com %d bytes, esperado 4032", len(skb))
	}
	if got := sha3.Sum256(skb); !bytes.Equal(got[:], wantSKSHA3) {
		t.Fatalf("ML-DSA-65 sk diverge do vetor ACVP FIPS 204 tcId=26 (sha3 %x)", got)
	}

	// A seed do vetor é a Private serializada do pqc: assinar com ela e
	// verificar contra a pk oficial prova que o pipeline completo
	// (seed → DeriveKey → prehash de domínio → sign) está correto.
	sig, err := Sign("ML-DSA-65", seed, []byte("mensagem"))
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if err := Verify("ML-DSA-65", pkb, []byte("mensagem"), sig); err != nil {
		t.Fatalf("Verify com pk do vetor falhou: %v", err)
	}
}

// Tabela de tamanhos de TODOS os algoritmos suportados (FIPS 203/204/205,
// RFC 8032, RFC 9180, X-Wing draft e RFC 9980 para os composites). Para
// assinaturas, "sk" é o que pqc serializa em KeyPair.Private = a seed;
// para KEM puro é a chave privada marshaled completa.
func TestSupportedAlgorithmSizeTable(t *testing.T) {
	sigs := []struct {
		alg           string
		pk, seed, sig int
	}{
		{"Ed25519", 32, 32, 64},
		{"Ed448", 57, 57, 114},
		{"ML-DSA-44", 1312, 32, 2420},
		{"ML-DSA-65", 1952, 32, 3309},
		{"ML-DSA-87", 2592, 32, 4627},
		{"ML-DSA-65+Ed25519", 32 + 1952, 32 + 32, 64 + 3309},
		{"ML-DSA-87+Ed448", 57 + 2592, 57 + 32, 114 + 4627},
		{"SLH-DSA-SHA2-128s", 32, 64, 7856},
		{"SLH-DSA-SHAKE-128s", 32, 64, 7856},
		{"SLH-DSA-SHA2-128f", 32, 64, 17088},
		{"SLH-DSA-SHAKE-128f", 32, 64, 17088},
		{"SLH-DSA-SHA2-192s", 48, 96, 16224},
		{"SLH-DSA-SHAKE-192s", 48, 96, 16224},
		{"SLH-DSA-SHA2-192f", 48, 96, 35664},
		{"SLH-DSA-SHAKE-192f", 48, 96, 35664},
		{"SLH-DSA-SHA2-256s", 64, 128, 29792},
		{"SLH-DSA-SHAKE-256s", 64, 128, 29792},
		{"SLH-DSA-SHA2-256f", 64, 128, 49856},
		{"SLH-DSA-SHAKE-256f", 64, 128, 49856},
	}
	// A tabela deve listar TODOS os algoritmos suportados — um algoritmo
	// novo registrado sem linha aqui quebra o teste.
	supported := SupportedSignatureAlgorithms()
	if len(supported) != len(sigs) {
		t.Fatalf("tabela com %d entradas, SupportedSignatureAlgorithms tem %d", len(sigs), len(supported))
	}
	for _, tc := range sigs {
		if !containsString(supported, tc.alg) {
			t.Fatalf("algoritmo da tabela %q não está em SupportedSignatureAlgorithms", tc.alg)
		}
		if got, err := signaturePublicKeySize(tc.alg); err != nil || got != tc.pk {
			t.Fatalf("%s: pk size = %d (err %v), esperado %d", tc.alg, got, err, tc.pk)
		}
		if got, err := SignatureSeedSize(tc.alg); err != nil || got != tc.seed {
			t.Fatalf("%s: seed size = %d (err %v), esperado %d", tc.alg, got, err, tc.seed)
		}
	}

	kems := []struct {
		alg            string
		pk, sk, ct, ss int
	}{
		{"HPKE_KEM_P256_HKDF_SHA256", 65, 32, 65, 32},
		{"HPKE_KEM_P384_HKDF_SHA384", 97, 48, 97, 48},
		{"HPKE_KEM_P521_HKDF_SHA512", 133, 66, 133, 64},
		{"HPKE_KEM_X25519_HKDF_SHA256", 32, 32, 32, 32},
		{"HPKE_KEM_X448_HKDF_SHA512", 56, 56, 56, 64},
		{"ML-KEM-512", 800, 1632, 768, 32},
		{"ML-KEM-768", 1184, 2400, 1088, 32},
		{"ML-KEM-1024", 1568, 3168, 1568, 32},
		{"X-Wing", 1216, 32, 1120, 32},
		{"ML-KEM-768+X25519", 32 + 1184, 32 + 2400, 32 + 1088, 32},
		{"ML-KEM-1024+X448", 56 + 1568, 56 + 3168, 56 + 1568, 32},
	}
	supportedKEM := SupportedKEMAlgorithms()
	if len(supportedKEM) != len(kems) {
		t.Fatalf("tabela KEM com %d entradas, SupportedKEMAlgorithms tem %d", len(kems), len(supportedKEM))
	}
	for _, tc := range kems {
		if !containsString(supportedKEM, tc.alg) {
			t.Fatalf("KEM da tabela %q não está em SupportedKEMAlgorithms", tc.alg)
		}
		if got, err := KEMPrivateKeySize(tc.alg); err != nil || got != tc.sk {
			t.Fatalf("%s: sk size = %d (err %v), esperado %d", tc.alg, got, err, tc.sk)
		}
		// pk/ct/ss vêm da metadata do circl subjacente para os puros e da
		// soma dos componentes para os composites — conferidos aqui para
		// travar a tabela do formato (RFC 9980).
		var pk, ct, ss int
		if spec, ok := compositeKEMSchemes[tc.alg]; ok {
			ml := kemschemes.ByName(spec.mlkem)
			pk, ct, ss = spec.xSize+ml.PublicKeySize(), spec.xSize+ml.CiphertextSize(), 32
		} else {
			s := kemschemes.ByName(tc.alg)
			pk, ct, ss = s.PublicKeySize(), s.CiphertextSize(), s.SharedKeySize()
		}
		if pk != tc.pk || ct != tc.ct || ss != tc.ss {
			t.Fatalf("%s: pk/ct/ss = %d/%d/%d, esperado %d/%d/%d", tc.alg, pk, ct, ss, tc.pk, tc.ct, tc.ss)
		}
	}
}
