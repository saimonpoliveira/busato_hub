package dfeconsulta

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/busato/hub/backend/internal/modules/datasource"
	"github.com/busato/hub/backend/internal/modules/dfeempresa"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

type conectorFalho struct {
	chamado bool
	err     error
}

func (c *conectorFalho) Connect(context.Context, int) (*datasource.Connection, error) {
	c.chamado = true
	return nil, c.err
}

func TestListSemBaseNaoConecta(t *testing.T) {
	repo := dfeempresa.NewRepository(setupConsultaDB(t))
	empresa, err := dfeempresa.NewService(repo).Create(context.Background(), dto.DfeEmpresaWriteRequest{
		Tipo: dfeempresa.TipoCNPJ, Nome: "FHO", CNPJ: "69799690000197", UF: "BA", Ativo: true,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	conector := &conectorFalho{err: errors.New("não deveria conectar")}
	_, _, err = NewService(repo, conector).List(context.Background(), empresa.ID, ListParams{})
	if !errors.Is(err, ErrSemBase) {
		t.Fatalf("err = %v", err)
	}
	if conector.chamado {
		t.Fatal("conectou sem base")
	}
}

func TestListPropagaFalhaDeConexao(t *testing.T) {
	repo := dfeempresa.NewRepository(setupConsultaDB(t))
	base := 9
	empresa, err := dfeempresa.NewService(repo).ComFontes(fonteSQLServer{}).Create(context.Background(), dto.DfeEmpresaWriteRequest{
		Tipo: dfeempresa.TipoCNPJ, Nome: "FHO", CNPJ: "69799690000197", UF: "BA", Ativo: true, DatasourceID: &base,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	conector := &conectorFalho{err: errors.New("conectar na fonte de dados: login failed")}
	_, _, err = NewService(repo, conector).List(context.Background(), empresa.ID, ListParams{})
	if err == nil || !strings.Contains(err.Error(), "login failed") {
		t.Fatalf("err = %v", err)
	}
	if !conector.chamado {
		t.Fatal("não conectou")
	}
}

func TestTabelaAusenteReconheceCIMPNFE(t *testing.T) {
	if !tabelaAusente(errors.New("contar CIMPNFE: Invalid object name 'dbo.CIMPNFE'")) {
		t.Fatal("não reconheceu a tabela ausente")
	}
	if tabelaAusente(errors.New("timeout")) {
		t.Fatal("timeout não é tabela ausente")
	}
}

type fonteSQLServer struct{}

func (fonteSQLServer) TipoFonte(context.Context, int) (string, bool, error) {
	return "sqlserver", true, nil
}

func setupConsultaDB(t *testing.T) *sqlx.DB {
	t.Helper()
	db, err := sqlx.Connect("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("conectar sqlite: %v", err)
	}
	if _, err := db.Exec(`
		CREATE TABLE z_datasource (
			id INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			type TEXT NOT NULL
		);
		CREATE TABLE z_dfe_empresa (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tipo TEXT NOT NULL,
			nome TEXT NOT NULL,
			nome_fantasia TEXT NOT NULL DEFAULT '',
			cnpj TEXT,
			uf TEXT NOT NULL,
			inscricao_estadual TEXT NOT NULL DEFAULT '',
			ativo INTEGER NOT NULL DEFAULT 1,
			datasource_id INTEGER
		);
	`); err != nil {
		t.Fatalf("criar tabela: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}
