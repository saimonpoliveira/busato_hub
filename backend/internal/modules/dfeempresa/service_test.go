package dfeempresa

import (
	"context"
	"errors"
	"testing"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

func TestCreateEmpresaGuardaCNPJSemMascara(t *testing.T) {
	service := NewService(NewRepository(setupEmpresaDB(t)))

	created, err := service.Create(context.Background(), dto.DfeEmpresaWriteRequest{
		Tipo: TipoCNPJ, Nome: "Fazenda Boa", CNPJ: "11.222.333/0001-81", UF: "mt", Ativo: true,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.CNPJ != "11222333000181" || created.UF != "MT" || !created.Ativo {
		t.Fatalf("empresa = %+v", created)
	}
}

func TestCreateCondominioNaoAceitaCNPJ(t *testing.T) {
	service := NewService(NewRepository(setupEmpresaDB(t)))

	_, err := service.Create(context.Background(), dto.DfeEmpresaWriteRequest{
		Tipo: TipoCondominio, Nome: "Cond", CNPJ: "11222333000181", UF: "MT",
	})
	if !errors.Is(err, ErrCondominioCNPJ) {
		t.Fatalf("err = %v", err)
	}
}

func TestCreateRejeitaCNPJDuplicado(t *testing.T) {
	service := NewService(NewRepository(setupEmpresaDB(t)))
	ctx := context.Background()
	req := dto.DfeEmpresaWriteRequest{Tipo: TipoCNPJ, Nome: "Um", CNPJ: "11222333000181", UF: "SP", Ativo: true}
	if _, err := service.Create(ctx, req); err != nil {
		t.Fatalf("primeiro: %v", err)
	}
	req.Nome = "Dois"
	if _, err := service.Create(ctx, req); !errors.Is(err, ErrCNPJDuplicado) {
		t.Fatalf("err = %v", err)
	}
}

func TestUpdateNaoTrocaTipo(t *testing.T) {
	service := NewService(NewRepository(setupEmpresaDB(t)))
	ctx := context.Background()
	created, err := service.Create(ctx, dto.DfeEmpresaWriteRequest{
		Tipo: TipoCondominio, Nome: "Cond", UF: "SP", Ativo: true,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	_, err = service.Update(ctx, created.ID, dto.DfeEmpresaWriteRequest{
		Tipo: TipoCNPJ, Nome: "Cond", CNPJ: "11222333000181", UF: "SP", Ativo: true,
	})
	if !errors.Is(err, ErrTipoImutavel) {
		t.Fatalf("err = %v", err)
	}
}

func setupEmpresaDB(t *testing.T) *sqlx.DB {
	t.Helper()
	db, err := sqlx.Connect("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("conectar sqlite: %v", err)
	}
	if _, err := db.Exec(`
		CREATE TABLE z_dfe_empresa (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tipo TEXT NOT NULL,
			nome TEXT NOT NULL,
			nome_fantasia TEXT NOT NULL DEFAULT '',
			cnpj TEXT,
			uf TEXT NOT NULL,
			inscricao_estadual TEXT NOT NULL DEFAULT '',
			ativo INTEGER NOT NULL DEFAULT 1
		);
		CREATE UNIQUE INDEX z_dfe_empresa_cnpj ON z_dfe_empresa(cnpj) WHERE cnpj IS NOT NULL AND cnpj <> '';
	`); err != nil {
		t.Fatalf("criar tabela: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}
