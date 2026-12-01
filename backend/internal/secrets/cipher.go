// Package secrets cifra valores sensíveis guardados no banco de controle.
package secrets

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// KeySize é o tamanho da chave AES-256 em bytes.
const KeySize = 32

// prefix identifica valores cifrados e versiona o formato, permitindo conviver com
// valores legados gravados em texto puro.
const prefix = "enc:v1:"

// Cipher aplica AES-256-GCM, que além de cifrar autentica o conteúdo: qualquer
// alteração no valor gravado é detectada na leitura.
type Cipher struct {
	aead cipher.AEAD
}

func NewCipher(key []byte) (*Cipher, error) {
	if len(key) != KeySize {
		return nil, fmt.Errorf("chave deve ter %d bytes, recebido %d", KeySize, len(key))
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("criar cifra AES: %w", err)
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("criar modo GCM: %w", err)
	}

	return &Cipher{aead: aead}, nil
}

// IsEncrypted informa se o valor gravado já está no formato cifrado.
func IsEncrypted(value string) bool {
	return strings.HasPrefix(value, prefix)
}

// Encrypt devolve o valor pronto para gravação. Valor vazio permanece vazio, para
// continuar representando "sem valor".
func (c *Cipher) Encrypt(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}

	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("gerar nonce: %w", err)
	}

	sealed := c.aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return prefix + base64.StdEncoding.EncodeToString(sealed), nil
}

// Decrypt aceita tanto valores cifrados quanto valores legados em texto puro.
func (c *Cipher) Decrypt(stored string) (string, error) {
	if !IsEncrypted(stored) {
		return stored, nil
	}

	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(stored, prefix))
	if err != nil {
		return "", fmt.Errorf("decodificar valor cifrado: %w", err)
	}

	nonceSize := c.aead.NonceSize()
	if len(raw) < nonceSize {
		return "", errors.New("valor cifrado incompleto")
	}

	plaintext, err := c.aead.Open(nil, raw[:nonceSize], raw[nonceSize:], nil)
	if err != nil {
		return "", fmt.Errorf("decifrar valor: %w", err)
	}

	return string(plaintext), nil
}
