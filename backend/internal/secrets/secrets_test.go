package secrets

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newTestCipher(t *testing.T) *Cipher {
	t.Helper()

	key := make([]byte, KeySize)
	for i := range key {
		key[i] = byte(i)
	}

	c, err := NewCipher(key)
	if err != nil {
		t.Fatalf("criar cifra: %v", err)
	}
	return c
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	c := newTestCipher(t)

	original := "Prodix$2222"
	stored, err := c.Encrypt(original)
	if err != nil {
		t.Fatalf("cifrar: %v", err)
	}
	if stored == original {
		t.Fatal("valor gravado não deveria ser igual ao texto puro")
	}
	if !IsEncrypted(stored) {
		t.Fatalf("valor gravado deveria ter o prefixo de cifra: %q", stored)
	}
	if strings.Contains(stored, original) {
		t.Fatal("valor gravado não deveria conter o texto puro")
	}

	plain, err := c.Decrypt(stored)
	if err != nil {
		t.Fatalf("decifrar: %v", err)
	}
	if plain != original {
		t.Fatalf("esperado %q, obtido %q", original, plain)
	}
}

func TestEncryptGeraResultadoDiferenteParaMesmoValor(t *testing.T) {
	c := newTestCipher(t)

	primeiro, err := c.Encrypt("segredo")
	if err != nil {
		t.Fatalf("cifrar: %v", err)
	}
	segundo, err := c.Encrypt("segredo")
	if err != nil {
		t.Fatalf("cifrar novamente: %v", err)
	}
	if primeiro == segundo {
		t.Fatal("nonce aleatório deveria produzir valores gravados diferentes")
	}
}

func TestEncryptValorVazio(t *testing.T) {
	c := newTestCipher(t)

	stored, err := c.Encrypt("")
	if err != nil {
		t.Fatalf("cifrar vazio: %v", err)
	}
	if stored != "" {
		t.Fatalf("valor vazio deveria permanecer vazio, obtido %q", stored)
	}
}

func TestDecryptDetectaAdulteracao(t *testing.T) {
	c := newTestCipher(t)

	stored, err := c.Encrypt("segredo")
	if err != nil {
		t.Fatalf("cifrar: %v", err)
	}

	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(stored, prefix))
	if err != nil {
		t.Fatalf("decodificar: %v", err)
	}
	raw[len(raw)-1] ^= 0xFF
	adulterado := prefix + base64.StdEncoding.EncodeToString(raw)

	if _, err := c.Decrypt(adulterado); err == nil {
		t.Fatal("valor adulterado deveria falhar na leitura")
	}
}

func TestDecryptValorLegadoEmTextoPuro(t *testing.T) {
	c := newTestCipher(t)

	plain, err := c.Decrypt("texto puro")
	if err != nil {
		t.Fatalf("decifrar valor legado: %v", err)
	}
	if plain != "texto puro" {
		t.Fatalf("valor legado deveria ser devolvido como está, obtido %q", plain)
	}
}

func TestDecryptComChaveDiferenteFalha(t *testing.T) {
	stored, err := newTestCipher(t).Encrypt("segredo")
	if err != nil {
		t.Fatalf("cifrar: %v", err)
	}

	outraChave := make([]byte, KeySize)
	for i := range outraChave {
		outraChave[i] = byte(255 - i)
	}
	outra, err := NewCipher(outraChave)
	if err != nil {
		t.Fatalf("criar cifra: %v", err)
	}

	if _, err := outra.Decrypt(stored); err == nil {
		t.Fatal("chave diferente não deveria conseguir decifrar")
	}
}

func TestNewCipherRejeitaChaveDeTamanhoInvalido(t *testing.T) {
	if _, err := NewCipher([]byte("curta")); err == nil {
		t.Fatal("chave de tamanho inválido deveria ser rejeitada")
	}
}

func TestLoadKeyDaVariavelEmBase64(t *testing.T) {
	expected := make([]byte, KeySize)
	for i := range expected {
		expected[i] = byte(i * 3)
	}

	key, err := LoadKey(base64.StdEncoding.EncodeToString(expected), "")
	if err != nil {
		t.Fatalf("carregar chave: %v", err)
	}
	if string(key) != string(expected) {
		t.Fatal("chave em base64 deveria ser usada como está")
	}
}

func TestLoadKeyDerivaDeFraseSecreta(t *testing.T) {
	key, err := LoadKey("uma frase secreta qualquer", "")
	if err != nil {
		t.Fatalf("carregar chave: %v", err)
	}
	if len(key) != KeySize {
		t.Fatalf("chave derivada deveria ter %d bytes, obtido %d", KeySize, len(key))
	}

	mesma, err := LoadKey("uma frase secreta qualquer", "")
	if err != nil {
		t.Fatalf("carregar chave novamente: %v", err)
	}
	if string(key) != string(mesma) {
		t.Fatal("derivação deveria ser determinística")
	}
}

func TestLoadKeyGeraEReutilizaArquivo(t *testing.T) {
	keyPath := filepath.Join(t.TempDir(), "sub", KeyFileName)

	key, err := LoadKey("", keyPath)
	if err != nil {
		t.Fatalf("gerar chave: %v", err)
	}
	if len(key) != KeySize {
		t.Fatalf("chave gerada deveria ter %d bytes, obtido %d", KeySize, len(key))
	}

	reused, err := LoadKey("", keyPath)
	if err != nil {
		t.Fatalf("reaproveitar chave: %v", err)
	}
	if string(key) != string(reused) {
		t.Fatal("chave do arquivo deveria ser reaproveitada entre execuções")
	}
}

func TestLoadKeyRejeitaArquivoInvalido(t *testing.T) {
	keyPath := filepath.Join(t.TempDir(), KeyFileName)
	if err := os.WriteFile(keyPath, []byte("nao-e-base64-de-32-bytes"), 0o600); err != nil {
		t.Fatalf("gravar arquivo: %v", err)
	}

	if _, err := LoadKey("", keyPath); err == nil {
		t.Fatal("arquivo de chave inválido deveria ser rejeitado")
	}
}
