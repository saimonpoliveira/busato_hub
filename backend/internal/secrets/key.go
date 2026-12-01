package secrets

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// KeyFileName é o arquivo criado ao lado do banco de controle quando nenhuma chave
// é informada por variável de ambiente.
const KeyFileName = "datasource.key"

// LoadKey resolve a chave de 256 bits usada para cifrar valores protegidos.
//
// Com configured preenchido, aceita a chave em base64 (32 bytes) ou deriva de uma
// frase secreta com SHA-256. Sem configured, gera uma chave aleatória na primeira
// execução e a guarda em keyPath com permissão restrita.
func LoadKey(configured, keyPath string) ([]byte, error) {
	if strings.TrimSpace(configured) != "" {
		return keyFromConfigured(strings.TrimSpace(configured)), nil
	}
	return keyFromFile(keyPath)
}

func keyFromConfigured(configured string) []byte {
	if raw, err := base64.StdEncoding.DecodeString(configured); err == nil && len(raw) == KeySize {
		return raw
	}

	derived := sha256.Sum256([]byte(configured))
	return derived[:]
}

func keyFromFile(keyPath string) ([]byte, error) {
	if keyPath == "" {
		return nil, errors.New("caminho do arquivo de chave não informado")
	}

	content, err := os.ReadFile(keyPath)
	if err == nil {
		raw, decodeErr := base64.StdEncoding.DecodeString(strings.TrimSpace(string(content)))
		if decodeErr != nil || len(raw) != KeySize {
			return nil, fmt.Errorf("chave inválida em %s: esperado %d bytes em base64", keyPath, KeySize)
		}
		return raw, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("ler chave em %s: %w", keyPath, err)
	}

	key := make([]byte, KeySize)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("gerar chave: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(keyPath), 0o755); err != nil {
		return nil, fmt.Errorf("criar diretório da chave: %w", err)
	}
	if err := os.WriteFile(keyPath, []byte(base64.StdEncoding.EncodeToString(key)), 0o600); err != nil {
		return nil, fmt.Errorf("gravar chave em %s: %w", keyPath, err)
	}

	return key, nil
}
