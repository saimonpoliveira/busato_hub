package dfeempresa

import (
	"context"
	"errors"
	"testing"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

type fonteFixa struct {
	tipo  string
	found bool
}

func (f fonteFixa) TipoFonte(context.Context, int) (string, bool, error) {
	return f.tipo, f.found, nil
}

func TestCreateGuardaBaseSQLServer(t *testing.T) {
	service := NewService(NewRepository(setupEmpresaDB(t))).ComFontes(fonteFixa{tipo: "sqlserver", found: true})
	base := 4
	created, err := service.Create(context.Background(), dto.DfeEmpresaWriteRequest{
		Tipo: TipoCNPJ, Nome: "FHO", CNPJ: "69799690000197", UF: "BA", Ativo: true, DatasourceID: &base,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.DatasourceID == nil || *created.DatasourceID != 4 {
		t.Fatalf("base = %+v", created.DatasourceID)
	}
}

func TestCreateRejeitaBaseQueNaoESQLServer(t *testing.T) {
	service := NewService(NewRepository(setupEmpresaDB(t))).ComFontes(fonteFixa{tipo: "postgres", found: true})
	base := 2
	_, err := service.Create(context.Background(), dto.DfeEmpresaWriteRequest{
		Tipo: TipoCNPJ, Nome: "FHO", CNPJ: "69799690000197", UF: "BA", Ativo: true, DatasourceID: &base,
	})
	if !errors.Is(err, ErrBaseInvalida) {
		t.Fatalf("err = %v", err)
	}
}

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

func TestCreateProdutorGuardaCPFSemMascara(t *testing.T) {
	service := NewService(NewRepository(setupEmpresaDB(t)))
	ctx := context.Background()
	empresa := criarCondominio(t, service)

	created, err := service.CreateProdutor(ctx, empresa.ID, dto.DfeProdutorWriteRequest{
		Nome: "André Busato", Documento: "529.982.247-25", InscricaoEstadual: "123456", Ativo: true,
	})
	if err != nil {
		t.Fatalf("CreateProdutor: %v", err)
	}
	if created.Documento != "52998224725" || created.TipoDocumento != "cpf" || !created.Ativo {
		t.Fatalf("produtor = %+v", created)
	}

	items, err := service.ListProdutores(ctx, empresa.ID)
	if err != nil || len(items) != 1 || items[0].Nome != "André Busato" {
		t.Fatalf("lista = %+v err=%v", items, err)
	}
}

func TestCreateProdutorRejeitaEmpresaCNPJ(t *testing.T) {
	service := NewService(NewRepository(setupEmpresaDB(t)))
	ctx := context.Background()
	empresa, err := service.Create(ctx, dto.DfeEmpresaWriteRequest{
		Tipo: TipoCNPJ, Nome: "Fazenda", CNPJ: "11222333000181", UF: "BA", Ativo: true,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	_, err = service.CreateProdutor(ctx, empresa.ID, dto.DfeProdutorWriteRequest{
		Nome: "André", Documento: "52998224725", InscricaoEstadual: "1", Ativo: true,
	})
	if !errors.Is(err, ErrProdutorSoCondominio) {
		t.Fatalf("err = %v", err)
	}
}

func TestCreateProdutorRejeitaDocumentoDuplicado(t *testing.T) {
	service := NewService(NewRepository(setupEmpresaDB(t)))
	ctx := context.Background()
	empresa := criarCondominio(t, service)
	req := dto.DfeProdutorWriteRequest{
		Nome: "André", Documento: "52998224725", InscricaoEstadual: "1", Ativo: true,
	}
	if _, err := service.CreateProdutor(ctx, empresa.ID, req); err != nil {
		t.Fatalf("primeiro: %v", err)
	}
	req.Nome = "Outro"
	if _, err := service.CreateProdutor(ctx, empresa.ID, req); !errors.Is(err, ErrProdutorDuplicado) {
		t.Fatalf("err = %v", err)
	}
}

func TestDeleteCondominioComProdutor(t *testing.T) {
	service := NewService(NewRepository(setupEmpresaDB(t)))
	ctx := context.Background()
	empresa := criarCondominio(t, service)
	produtor, err := service.CreateProdutor(ctx, empresa.ID, dto.DfeProdutorWriteRequest{
		Nome: "André", Documento: "52998224725", InscricaoEstadual: "1", Ativo: true,
	})
	if err != nil {
		t.Fatalf("CreateProdutor: %v", err)
	}
	if _, err := service.Delete(ctx, empresa.ID); !errors.Is(err, ErrCondominioComProdutores) {
		t.Fatalf("err = %v", err)
	}
	if err := service.DeleteProdutor(ctx, empresa.ID, produtor.ID); err != nil {
		t.Fatalf("DeleteProdutor: %v", err)
	}
	ok, err := service.Delete(ctx, empresa.ID)
	if err != nil || !ok {
		t.Fatalf("Delete ok=%v err=%v", ok, err)
	}
}

func TestSetEmpresaVinculosPorDocumentoEAmbiente(t *testing.T) {
	db := setupEmpresaDB(t)
	service := NewService(NewRepository(db))
	ctx := context.Background()
	empresa, err := service.Create(ctx, dto.DfeEmpresaWriteRequest{
		Tipo: TipoCNPJ, Nome: "Fazenda", CNPJ: "11222333000181", UF: "BA", Ativo: true,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	certificadoID := inserirCertificado(t, db, "Matriz")

	err = service.SetEmpresaVinculos(ctx, empresa.ID, dto.DfeVinculoWriteRequest{Vinculos: []dto.DfeVinculo{
		{CertificadoID: certificadoID, TipoDFE: "nfe", Ambiente: "producao"},
		{CertificadoID: certificadoID, TipoDFE: "cte", Ambiente: "homologacao"},
	}})
	if err != nil {
		t.Fatalf("SetEmpresaVinculos: %v", err)
	}
	items, err := service.ListEmpresaVinculos(ctx, empresa.ID)
	if err != nil || len(items) != 2 || items[0].Apelido != "Matriz" {
		t.Fatalf("vinculos = %+v err=%v", items, err)
	}

	if err := service.SetEmpresaVinculos(ctx, empresa.ID, dto.DfeVinculoWriteRequest{}); err != nil {
		t.Fatalf("limpar: %v", err)
	}
	items, err = service.ListEmpresaVinculos(ctx, empresa.ID)
	if err != nil || len(items) != 0 {
		t.Fatalf("depois de limpar = %+v err=%v", items, err)
	}
}

func TestSetEmpresaVinculosRejeitaCondominio(t *testing.T) {
	service := NewService(NewRepository(setupEmpresaDB(t)))
	empresa := criarCondominio(t, service)
	err := service.SetEmpresaVinculos(context.Background(), empresa.ID, dto.DfeVinculoWriteRequest{})
	if !errors.Is(err, ErrCondominioSemVinculo) {
		t.Fatalf("err = %v", err)
	}
}

func TestSetProdutorVinculos(t *testing.T) {
	db := setupEmpresaDB(t)
	service := NewService(NewRepository(db))
	ctx := context.Background()
	empresa := criarCondominio(t, service)
	produtor, err := service.CreateProdutor(ctx, empresa.ID, dto.DfeProdutorWriteRequest{
		Nome: "André", Documento: "52998224725", InscricaoEstadual: "1", Ativo: true,
	})
	if err != nil {
		t.Fatalf("CreateProdutor: %v", err)
	}
	certificadoID := inserirCertificado(t, db, "Produtor")
	err = service.SetProdutorVinculos(ctx, empresa.ID, produtor.ID, dto.DfeVinculoWriteRequest{Vinculos: []dto.DfeVinculo{
		{CertificadoID: certificadoID, TipoDFE: "nfse", Ambiente: "producao"},
		{CertificadoID: certificadoID, TipoDFE: "nfse", Ambiente: "producao"},
	}})
	if !errors.Is(err, ErrVinculoDuplicado) {
		t.Fatalf("duplicado err = %v", err)
	}
	err = service.SetProdutorVinculos(ctx, empresa.ID, produtor.ID, dto.DfeVinculoWriteRequest{Vinculos: []dto.DfeVinculo{
		{CertificadoID: certificadoID, TipoDFE: "mdfe", Ambiente: "homologacao"},
	}})
	if err != nil {
		t.Fatalf("SetProdutorVinculos: %v", err)
	}
	items, err := service.ListProdutorVinculos(ctx, empresa.ID, produtor.ID)
	if err != nil || len(items) != 1 || items[0].TipoDFE != "mdfe" || items[0].Ambiente != "homologacao" {
		t.Fatalf("vinculos = %+v err=%v", items, err)
	}
}

func inserirCertificado(t *testing.T, db *sqlx.DB, apelido string) int {
	t.Helper()
	result, err := db.Exec(`INSERT INTO z_dfe_certificate (apelido, file_name, file_content, password) VALUES (?, 'a.pfx', 'x', 'y')`, apelido)
	if err != nil {
		t.Fatalf("inserir certificado: %v", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("id do certificado: %v", err)
	}
	return int(id)
}

func criarCondominio(t *testing.T, service *Service) *dto.DfeEmpresa {
	t.Helper()
	empresa, err := service.Create(context.Background(), dto.DfeEmpresaWriteRequest{
		Tipo: TipoCondominio, Nome: "Condomínio Busato", UF: "BA", Ativo: true,
	})
	if err != nil {
		t.Fatalf("Create condomínio: %v", err)
	}
	return empresa
}

func setupEmpresaDB(t *testing.T) *sqlx.DB {
	t.Helper()
	db, err := sqlx.Connect("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("conectar sqlite: %v", err)
	}
	if _, err := db.Exec(`
		CREATE TABLE z_datasource (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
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
		CREATE UNIQUE INDEX z_dfe_empresa_cnpj ON z_dfe_empresa(cnpj) WHERE cnpj IS NOT NULL AND cnpj <> '';
		CREATE TABLE z_dfe_produtor (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			empresa_id INTEGER NOT NULL,
			nome TEXT NOT NULL,
			documento TEXT NOT NULL,
			tipo_documento TEXT NOT NULL,
			inscricao_estadual TEXT NOT NULL,
			ativo INTEGER NOT NULL DEFAULT 1
		);
		CREATE UNIQUE INDEX z_dfe_produtor_documento ON z_dfe_produtor(empresa_id, documento);
		CREATE TABLE z_dfe_certificate (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			apelido TEXT NOT NULL,
			file_name TEXT NOT NULL,
			file_content TEXT NOT NULL,
			password TEXT NOT NULL
		);
		CREATE TABLE z_dfe_empresa_certificado (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			empresa_id INTEGER NOT NULL,
			certificado_id INTEGER NOT NULL,
			tipo_dfe TEXT NOT NULL,
			ambiente TEXT NOT NULL,
			UNIQUE (empresa_id, tipo_dfe, ambiente)
		);
		CREATE TABLE z_dfe_produtor_certificado (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			produtor_id INTEGER NOT NULL,
			certificado_id INTEGER NOT NULL,
			tipo_dfe TEXT NOT NULL,
			ambiente TEXT NOT NULL,
			UNIQUE (produtor_id, tipo_dfe, ambiente)
		);
	`); err != nil {
		t.Fatalf("criar tabela: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}
