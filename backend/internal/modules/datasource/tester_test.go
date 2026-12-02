package datasource

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
)

func setProperty(t *testing.T, svc *Service, datasourceID int, property, value string) {
	t.Helper()

	if _, err := svc.CreateProperty(context.Background(), dto.DatasourcePropertyCreateRequest{
		DatasourceID: datasourceID,
		Property:     property,
		Value:        strPtr(value),
	}); err != nil {
		t.Fatalf("criar propriedade %q: %v", property, err)
	}
}

func testFile(t *testing.T, name, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("criar arquivo de teste: %v", err)
	}
	return path
}

func TestTestSQLiteExistenteConecta(t *testing.T) {
	svc := newTestService(t)

	path := filepath.Join(t.TempDir(), "origem.db")
	target, err := sqlx.Connect("sqlite", path)
	if err != nil {
		t.Fatalf("criar banco SQLite alvo: %v", err)
	}
	if _, err := target.Exec(`CREATE TABLE t (id INTEGER)`); err != nil {
		t.Fatalf("criar tabela no banco alvo: %v", err)
	}
	_ = target.Close()

	created := createDatasource(t, svc, "Base local", TypeSQLite)
	setProperty(t, svc, created.ID, "path", path)

	result, err := svc.Test(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("testar fonte de dados: %v", err)
	}
	if !result.OK {
		t.Fatalf("esperado teste bem-sucedido, obtido %q", result.Message)
	}
}

func TestTestSQLiteArquivoInexistenteFalha(t *testing.T) {
	svc := newTestService(t)

	created := createDatasource(t, svc, "Base ausente", TypeSQLite)
	setProperty(t, svc, created.ID, "path", filepath.Join(t.TempDir(), "nao-existe.db"))

	result, err := svc.Test(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("testar fonte de dados: %v", err)
	}
	if result.OK {
		t.Fatal("esperado falha para arquivo inexistente")
	}
	if !strings.Contains(result.Message, "arquivo não encontrado") {
		t.Fatalf("mensagem inesperada: %q", result.Message)
	}
}

func TestTestArquivoCSVLegivel(t *testing.T) {
	svc := newTestService(t)

	created := createDatasource(t, svc, "Planilha", TypeCSVFile)
	setProperty(t, svc, created.ID, "path", testFile(t, "dados.csv", "id;nome\n1;A\n"))

	result, err := svc.Test(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("testar fonte de dados: %v", err)
	}
	if !result.OK {
		t.Fatalf("esperado teste bem-sucedido, obtido %q", result.Message)
	}
}

func TestTestArquivoQueEhDiretorioFalha(t *testing.T) {
	svc := newTestService(t)

	created := createDatasource(t, svc, "Pasta", TypeJSONFile)
	setProperty(t, svc, created.ID, "path", t.TempDir())

	result, err := svc.Test(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("testar fonte de dados: %v", err)
	}
	if result.OK || !strings.Contains(result.Message, "diretório") {
		t.Fatalf("esperado falha por diretório, obtido ok=%v msg=%q", result.OK, result.Message)
	}
}

func TestTestPropriedadeObrigatoriaAusente(t *testing.T) {
	svc := newTestService(t)

	created := createDatasource(t, svc, "Sem caminho", TypeSQLite)

	result, err := svc.Test(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("testar fonte de dados: %v", err)
	}
	if result.OK || !strings.Contains(result.Message, "propriedade obrigatória sem valor: path") {
		t.Fatalf("esperado falha por propriedade ausente, obtido ok=%v msg=%q", result.OK, result.Message)
	}
}

func TestTestTipoSemDriverInforma(t *testing.T) {
	svc := newTestService(t)

	created := createDatasource(t, svc, "Legado", TypeOracle)

	result, err := svc.Test(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("testar fonte de dados: %v", err)
	}
	if result.OK || !strings.Contains(result.Message, "driver ainda não disponível") {
		t.Fatalf("esperado aviso de driver indisponível, obtido ok=%v msg=%q", result.OK, result.Message)
	}
}

func TestTestFonteInexistenteRetornaNil(t *testing.T) {
	svc := newTestService(t)

	result, err := svc.Test(context.Background(), 999)
	if err != nil {
		t.Fatalf("testar fonte de dados: %v", err)
	}
	if result != nil {
		t.Fatalf("esperado nil para fonte inexistente, obtido %+v", result)
	}
}

func TestPropertyValuesDecifraValorProtegido(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created := createDatasource(t, svc, "Com senha", TypeSQLServer)
	property, err := svc.CreateProperty(ctx, dto.DatasourcePropertyCreateRequest{
		DatasourceID: created.ID,
		Property:     "password",
		Value:        strPtr("s3nh4-forte"),
		Encrypted:    boolPtr(true),
	})
	if err != nil {
		t.Fatalf("criar propriedade protegida: %v", err)
	}
	if stored := storedValue(t, svc, property.ID); stored == "s3nh4-forte" {
		t.Fatal("valor protegido deveria estar cifrado no banco")
	}

	values, err := svc.repo.PropertyValues(ctx, created.ID)
	if err != nil {
		t.Fatalf("ler valores das propriedades: %v", err)
	}
	if got := values["password"]; got.Value != "s3nh4-forte" || !got.Encrypted {
		t.Fatalf("valor decifrado inesperado: %+v", got)
	}
}

func TestRedactSecretsOcultaValorProtegido(t *testing.T) {
	props := propertyMap{
		"password": {Value: "s3nh4-forte", Encrypted: true},
		"username": {Value: "sa"},
	}

	message := redactSecrets(`login failed for user sa with password s3nh4-forte`, props)

	if strings.Contains(message, "s3nh4-forte") {
		t.Fatalf("mensagem ainda expõe o segredo: %q", message)
	}
	if !strings.Contains(message, "sa") {
		t.Fatalf("mensagem deveria manter o valor não protegido: %q", message)
	}
}

func TestSQLServerDSN(t *testing.T) {
	t.Run("connection_string tem precedência", func(t *testing.T) {
		props := propertyMap{
			"connection_string": {Value: "sqlserver://user:pass@srv?database=hub"},
			"host":              {Value: "outro"},
		}

		dsn, err := sqlServerDSN(props)
		if err != nil {
			t.Fatalf("montar DSN: %v", err)
		}
		if dsn != "sqlserver://user:pass@srv?database=hub" {
			t.Fatalf("DSN inesperado: %q", dsn)
		}
	})

	t.Run("host e porta", func(t *testing.T) {
		props := propertyMap{
			"host":          {Value: "srv01"},
			"port":          {Value: "1433"},
			"database_name": {Value: "hub"},
			"username":      {Value: "sa"},
			"password":      {Value: "p@ss", Encrypted: true},
		}

		dsn, err := sqlServerDSN(props)
		if err != nil {
			t.Fatalf("montar DSN: %v", err)
		}
		if !strings.Contains(dsn, "@srv01:1433?") || !strings.Contains(dsn, "database=hub") {
			t.Fatalf("DSN inesperado: %q", dsn)
		}
	})

	t.Run("instância nomeada não recebe porta", func(t *testing.T) {
		props := propertyMap{"host": {Value: `srv01\ERP`}}

		dsn, err := sqlServerDSN(props)
		if err != nil {
			t.Fatalf("montar DSN: %v", err)
		}
		if strings.Contains(dsn, "1433") || !strings.Contains(dsn, "ERP") {
			t.Fatalf("DSN inesperado: %q", dsn)
		}
	})

	t.Run("host obrigatório", func(t *testing.T) {
		if _, err := sqlServerDSN(propertyMap{}); err == nil {
			t.Fatal("esperado erro por host ausente")
		}
	})
}

func TestPostgresDSNEscapaValores(t *testing.T) {
	props := propertyMap{
		"host":          {Value: "localhost"},
		"database_name": {Value: "hub"},
		"username":      {Value: "app"},
		"password":      {Value: "senha com espaço", Encrypted: true},
	}

	dsn, err := postgresDSN(props)
	if err != nil {
		t.Fatalf("montar DSN: %v", err)
	}
	if !strings.Contains(dsn, `password='senha com espaço'`) {
		t.Fatalf("senha deveria estar entre aspas: %q", dsn)
	}
	if !strings.Contains(dsn, "port=5432") || !strings.Contains(dsn, "sslmode=disable") {
		t.Fatalf("DSN sem valores padrão: %q", dsn)
	}
}

func TestResolveTestTimeoutLimita(t *testing.T) {
	if got := resolveTestTimeout(propertyMap{}); got != defaultTestTimeout {
		t.Fatalf("esperado timeout padrão, obtido %v", got)
	}
	if got := resolveTestTimeout(propertyMap{"timeout_seconds": {Value: "5"}}); got.Seconds() != 5 {
		t.Fatalf("esperado 5s, obtido %v", got)
	}
	if got := resolveTestTimeout(propertyMap{"timeout_seconds": {Value: "9999"}}); got != maxTestTimeout {
		t.Fatalf("esperado teto de %v, obtido %v", maxTestTimeout, got)
	}
}
