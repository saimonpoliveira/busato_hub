package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port      string
	GinMode   string
	JWTSecret string
	JWTTTL    time.Duration
	Database  DatabaseConfig
	Estoque   EstoqueConsultaConfig
	ControlDB ControlDBConfig
	// EncryptionKey cifra valores protegidos das fontes de dados. Em branco, uma
	// chave é gerada e guardada ao lado do banco de controle.
	EncryptionKey string
}

type ControlDBConfig struct {
	Path string
}

// EstoqueConsultaConfig aponta a base BI do saldo unificado e credenciais de
// contingência quando o login do usuário não alcança a PSGA_BI.
type EstoqueConsultaConfig struct {
	DatabaseName     string
	FiltroDatabase   string
	FallbackUser     string
	FallbackPassword string
}

type DatabaseConfig struct {
	Driver          string
	Host            string
	Port            int
	User            string
	Password        string
	Name            string
	Encrypt         string
	TrustServerCert bool
	SSLMode         string
}

func Load() (*Config, error) {
	port, err := strconv.Atoi(getEnv("DB_PORT", "1433"))
	if err != nil {
		return nil, fmt.Errorf("DB_PORT inválido: %w", err)
	}

	jwtTTLHours, err := strconv.Atoi(getEnv("JWT_TTL_HOURS", "8"))
	if err != nil || jwtTTLHours < 1 {
		jwtTTLHours = 8
	}

	return &Config{
		Port:      getEnv("PORT", "8080"),
		GinMode:   getEnv("GIN_MODE", "debug"),
		JWTSecret: getEnv("JWT_SECRET", "busato-hub-dev-secret"),
		JWTTTL:    time.Duration(jwtTTLHours) * time.Hour,
		Database: DatabaseConfig{
			Driver:          getEnv("DB_DRIVER", "sqlserver"),
			Host:            getEnv("DB_HOST", "SRV-SQL"),
			Port:            port,
			User:            getEnv("DB_USER", ""),
			Password:        getEnv("DB_PASSWORD", ""),
			Name:            getEnv("DB_NAME", "master"),
			Encrypt:         getEnv("DB_ENCRYPT", "disable"),
			TrustServerCert: getEnvBool("DB_TRUST_SERVER_CERT", true),
			SSLMode:         getEnv("DB_SSLMODE", "disable"),
		},
		Estoque: EstoqueConsultaConfig{
			DatabaseName:     getEnv("ESTOQUE_BI_DATABASE", "PSGA_BI"),
			FiltroDatabase:   getEnv("ESTOQUE_FILTRO_DATABASE", "PSGA"),
			FallbackUser:     getEnv("ESTOQUE_FALLBACK_SQL_USER", "SA"),
			FallbackPassword: firstNonEmpty(getEnv("ESTOQUE_FALLBACK_SQL_PASSWORD", ""), getEnv("DB_PASSWORD", "")),
		},
		ControlDB: ControlDBConfig{
			Path: getEnv("CONTROL_DB_PATH", "./data/control.db"),
		},
		EncryptionKey: getEnv("DATASOURCE_ENCRYPTION_KEY", ""),
	}, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return unquoteEnv(value)
}

func unquoteEnv(value string) string {
	if len(value) >= 2 {
		if (value[0] == '"' && value[len(value)-1] == '"') ||
			(value[0] == '\'' && value[len(value)-1] == '\'') {
			return value[1 : len(value)-1]
		}
	}
	return value
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func getEnvBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}
