package datasource

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"
	_ "github.com/microsoft/go-mssqldb"
	_ "modernc.org/sqlite"
)

const (
	defaultTestTimeout = 15 * time.Second
	maxTestTimeout     = 60 * time.Second
)

// propertyMap são as propriedades da fonte de dados prontas para uso, com os valores
// protegidos já decifrados.
type propertyMap map[string]PropertyValue

func (p propertyMap) value(name string) string {
	return strings.TrimSpace(p[name].Value)
}

func (p propertyMap) valueOr(name, fallback string) string {
	if value := p.value(name); value != "" {
		return value
	}
	return fallback
}

func (p propertyMap) require(name string) (string, error) {
	value := p.value(name)
	if value == "" {
		return "", fmt.Errorf("%w: %s", ErrPropriedadeSemValor, name)
	}
	return value, nil
}

// testDatasource usa a fonte de dados de verdade: conecta e faz ping nos bancos,
// confere a leitura nos arquivos.
func testDatasource(ctx context.Context, dsType string, props propertyMap) error {
	ctx, cancel := context.WithTimeout(ctx, resolveTestTimeout(props))
	defer cancel()

	if IsSQLType(dsType) {
		driver, dsn, err := resolveSQLDSN(dsType, props)
		if err != nil {
			return err
		}
		return pingDatabase(ctx, driver, dsn)
	}

	switch dsType {
	case TypeCSVFile, TypeExcelFile, TypeJSONFile:
		return checkReadableFile(props)
	default:
		return fmt.Errorf("%w: %s", ErrTesteNaoSuportado, dsType)
	}
}

// resolveSQLDSN devolve o driver database/sql e a string de conexão do tipo informado.
func resolveSQLDSN(dsType string, props propertyMap) (string, string, error) {
	switch dsType {
	case TypeSQLServer:
		dsn, err := sqlServerDSN(props)
		return "sqlserver", dsn, err
	case TypePostgres:
		dsn, err := postgresDSN(props)
		return "postgres", dsn, err
	case TypeSQLite:
		dsn, err := sqliteDSN(props)
		return "sqlite", dsn, err
	default:
		// Oracle e Firebird são tipos válidos no cadastro, mas sem driver compilado.
		return "", "", fmt.Errorf("%w: %s", ErrDriverIndisponivel, dsType)
	}
}

func testSuccessMessage(dsType string) string {
	switch dsType {
	case TypeCSVFile, TypeExcelFile, TypeJSONFile:
		return "Arquivo encontrado e disponível para leitura."
	default:
		return "Conexão estabelecida com sucesso."
	}
}

func resolveTestTimeout(props propertyMap) time.Duration {
	seconds, err := strconv.Atoi(props.value("timeout_seconds"))
	if err != nil || seconds <= 0 {
		return defaultTestTimeout
	}

	timeout := time.Duration(seconds) * time.Second
	if timeout > maxTestTimeout {
		return maxTestTimeout
	}
	return timeout
}

func pingDatabase(ctx context.Context, driver, dsn string) error {
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return fmt.Errorf("abrir conexão: %w", err)
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return errors.New("tempo limite excedido ao conectar")
		}
		return err
	}
	return nil
}

func sqlServerDSN(props propertyMap) (string, error) {
	if custom := props.value("connection_string"); custom != "" {
		return custom, nil
	}

	host, err := props.require("host")
	if err != nil {
		return "", err
	}

	// Instância nomeada (HOST\INSTANCIA) e lista de hosts trazem a porta embutida.
	server := host
	if port := props.value("port"); port != "" && !strings.ContainsAny(host, `\,`) {
		server = host + ":" + port
	}

	query := url.Values{}
	if database := props.value("database_name"); database != "" {
		query.Set("database", database)
	}
	query.Set("encrypt", props.valueOr("encrypt", "disable"))
	if props.valueOr("trust_server_certificate", "true") == "true" {
		query.Set("TrustServerCertificate", "true")
	}

	dsn := &url.URL{
		Scheme:   "sqlserver",
		Host:     server,
		RawQuery: query.Encode(),
	}
	// Sem usuário, o driver tenta autenticação integrada do Windows.
	if user := props.value("username"); user != "" {
		dsn.User = url.UserPassword(user, props.value("password"))
	}
	return dsn.String(), nil
}

func postgresDSN(props propertyMap) (string, error) {
	if custom := props.value("connection_string"); custom != "" {
		return custom, nil
	}

	host, err := props.require("host")
	if err != nil {
		return "", err
	}
	database, err := props.require("database_name")
	if err != nil {
		return "", err
	}

	parts := []string{
		"host=" + quotePostgresValue(host),
		"port=" + quotePostgresValue(props.valueOr("port", "5432")),
		"dbname=" + quotePostgresValue(database),
		"sslmode=" + quotePostgresValue(props.valueOr("sslmode", "disable")),
	}
	if user := props.value("username"); user != "" {
		parts = append(parts, "user="+quotePostgresValue(user))
	}
	if password := props.value("password"); password != "" {
		parts = append(parts, "password="+quotePostgresValue(password))
	}
	return strings.Join(parts, " "), nil
}

// quotePostgresValue protege espaços e aspas no DSN chave=valor aceito pelo lib/pq.
func quotePostgresValue(value string) string {
	if !strings.ContainsAny(value, ` '\`) {
		return value
	}

	escaped := strings.ReplaceAll(value, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `'`, `\'`)
	return "'" + escaped + "'"
}

// sqliteDSN confere o arquivo antes de abrir, porque o driver criaria um banco
// vazio se o caminho estivesse errado.
func sqliteDSN(props propertyMap) (string, error) {
	path, err := props.require("path")
	if err != nil {
		return "", err
	}
	if path == ":memory:" {
		return path, nil
	}
	if err := checkFileExists(path); err != nil {
		return "", err
	}
	return path, nil
}

func checkReadableFile(props propertyMap) error {
	path, err := props.require("path")
	if err != nil {
		return err
	}
	if err := checkFileExists(path); err != nil {
		return err
	}

	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("abrir arquivo para leitura: %w", err)
	}
	return file.Close()
}

func checkFileExists(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("arquivo não encontrado: %s", path)
		}
		return fmt.Errorf("acessar arquivo: %w", err)
	}
	if info.IsDir() {
		return fmt.Errorf("o caminho aponta para um diretório: %s", path)
	}
	return nil
}

// redactSecrets impede que valores protegidos apareçam nas mensagens dos drivers.
func redactSecrets(message string, props propertyMap) string {
	for _, prop := range props {
		if !prop.Encrypted {
			continue
		}
		if value := strings.TrimSpace(prop.Value); value != "" {
			message = strings.ReplaceAll(message, value, "***")
		}
	}
	return message
}
