package datasource

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/busato/hub/backend/internal/secrets"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

const testDatasourceSchema = `
CREATE TABLE z_datasource (
	id   INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	type TEXT NOT NULL
);

CREATE TABLE z_datasource_property (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	datasource_id INTEGER NOT NULL,
	property      TEXT NOT NULL,
	value         TEXT,
	encrypted     INTEGER NOT NULL DEFAULT 0,
	from_template INTEGER NOT NULL DEFAULT 0,
	FOREIGN KEY (datasource_id) REFERENCES z_datasource(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX z_datasource_property_key ON z_datasource_property(datasource_id, property);

CREATE TABLE z_properties_datasource (
	id        INTEGER PRIMARY KEY AUTOINCREMENT,
	type      TEXT NOT NULL,
	property  TEXT NOT NULL,
	value     TEXT,
	encrypted INTEGER NOT NULL DEFAULT 0
);

CREATE UNIQUE INDEX z_properties_datasource_key ON z_properties_datasource(type, property);
`

func newTestService(t *testing.T) *Service {
	t.Helper()

	db, err := sqlx.Connect("sqlite", "file::memory:?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("conectar SQLite em memória: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })

	if _, err := db.Exec(testDatasourceSchema); err != nil {
		t.Fatalf("criar schema de teste: %v", err)
	}

	return NewService(NewRepository(db, newTestCipher(t)))
}

func newTestCipher(t *testing.T) *secrets.Cipher {
	t.Helper()

	key := make([]byte, secrets.KeySize)
	for i := range key {
		key[i] = byte(i)
	}

	cipher, err := secrets.NewCipher(key)
	if err != nil {
		t.Fatalf("criar cifra de teste: %v", err)
	}
	return cipher
}

// storedValue lê a coluna value crua, sem a máscara aplicada pelas consultas do módulo.
func storedValue(t *testing.T, svc *Service, id int) string {
	t.Helper()

	var value string
	if err := svc.repo.db.Get(&value, `SELECT value FROM z_datasource_property WHERE id = ?`, id); err != nil {
		t.Fatalf("ler valor gravado: %v", err)
	}
	return value
}

func createDatasource(t *testing.T, svc *Service, name, dsType string) *dto.Datasource {
	t.Helper()

	item, err := svc.Create(context.Background(), dto.DatasourceCreateRequest{Name: name, Type: dsType})
	if err != nil {
		t.Fatalf("criar fonte de dados: %v", err)
	}
	return item
}

func strPtr(value string) *string { return &value }
func boolPtr(value bool) *bool    { return &value }

func TestCreateDatasourceNormalizaTipo(t *testing.T) {
	svc := newTestService(t)

	item := createDatasource(t, svc, "  ERP Produção  ", "SQLServer")

	if item.Name != "ERP Produção" {
		t.Fatalf("nome esperado sem espaços, obtido %q", item.Name)
	}
	if item.Type != TypeSQLServer {
		t.Fatalf("tipo esperado %q, obtido %q", TypeSQLServer, item.Type)
	}
}

func TestCreateDatasourceValidacoes(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	if _, err := svc.Create(ctx, dto.DatasourceCreateRequest{Name: "   ", Type: TypeSQLite}); !errors.Is(err, ErrNomeObrigatorio) {
		t.Fatalf("esperado ErrNomeObrigatorio, obtido %v", err)
	}
	if _, err := svc.Create(ctx, dto.DatasourceCreateRequest{Name: "X", Type: "mongodb"}); !errors.Is(err, ErrTipoInvalido) {
		t.Fatalf("esperado ErrTipoInvalido, obtido %v", err)
	}
}

func TestCreateDatasourceAceitaTiposDeArquivo(t *testing.T) {
	svc := newTestService(t)

	for _, dsType := range []string{TypeCSVFile, TypeExcelFile, TypeJSONFile} {
		item := createDatasource(t, svc, "arquivo "+dsType, dsType)
		if item.Type != dsType {
			t.Fatalf("tipo esperado %q, obtido %q", dsType, item.Type)
		}
	}
}

func TestUpdateEDeleteDatasource(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created := createDatasource(t, svc, "Origem", TypeSQLite)

	ok, err := svc.Update(ctx, created.ID, dto.DatasourceUpdateRequest{Name: "Origem 2", Type: TypePostgres})
	if err != nil || !ok {
		t.Fatalf("atualizar fonte de dados: ok=%v err=%v", ok, err)
	}

	updated, err := svc.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("buscar fonte de dados: %v", err)
	}
	if updated.Name != "Origem 2" || updated.Type != TypePostgres {
		t.Fatalf("fonte de dados não atualizada: %+v", updated)
	}

	ok, err = svc.Delete(ctx, created.ID)
	if err != nil || !ok {
		t.Fatalf("excluir fonte de dados: ok=%v err=%v", ok, err)
	}

	removed, err := svc.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("buscar fonte de dados excluída: %v", err)
	}
	if removed != nil {
		t.Fatal("fonte de dados deveria ter sido excluída")
	}
}

func TestCreateDatasourceCopiaPropriedadesModelo(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.repo.db
	if _, err := db.Exec(`
		INSERT INTO z_properties_datasource (type, property, value, encrypted) VALUES
			('sqlserver', 'host', 'localhost', 0),
			('sqlserver', 'password', 's3cr3t', 1),
			('csv', 'path', NULL, 0)
	`); err != nil {
		t.Fatalf("semear propriedades modelo: %v", err)
	}

	ds := createDatasource(t, svc, "ERP", TypeSQLServer)

	items, total, err := svc.ListProperties(ctx, PropertyListParams{DatasourceID: ds.ID})
	if err != nil {
		t.Fatalf("listar propriedades: %v", err)
	}
	if total != 2 {
		t.Fatalf("esperado 2 propriedades copiadas, obtido %d", total)
	}

	byProperty := map[string]dto.DatasourceProperty{}
	for _, item := range items {
		byProperty[item.Property] = item
	}

	host, ok := byProperty["host"]
	if !ok || host.Value == nil || *host.Value != "localhost" {
		t.Fatalf("host deveria ser copiado com o valor modelo: %+v", host)
	}

	password, ok := byProperty["password"]
	if !ok || !password.Encrypted || !password.HasValue || password.Value != nil {
		t.Fatalf("password deveria ser copiada como protegida e sem expor o valor: %+v", password)
	}
	if !host.FromTemplate || !password.FromTemplate {
		t.Fatal("propriedades copiadas deveriam ser marcadas como vindas do modelo")
	}
}

func TestPropriedadeDoModeloNaoPodeSerExcluida(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.repo.db
	if _, err := db.Exec(`
		INSERT INTO z_properties_datasource (type, property, value, encrypted)
		VALUES ('sqlserver', 'host', 'localhost', 0)
	`); err != nil {
		t.Fatalf("semear propriedades modelo: %v", err)
	}

	ds := createDatasource(t, svc, "ERP", TypeSQLServer)
	items, _, err := svc.ListProperties(ctx, PropertyListParams{DatasourceID: ds.ID})
	if err != nil {
		t.Fatalf("listar propriedades: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("esperado 1 propriedade, obtido %d", len(items))
	}

	if _, err := svc.DeleteProperty(ctx, items[0].ID); !errors.Is(err, ErrPropriedadeDoModelo) {
		t.Fatalf("esperado ErrPropriedadeDoModelo, obtido %v", err)
	}

	_, total, err := svc.ListProperties(ctx, PropertyListParams{DatasourceID: ds.ID})
	if err != nil {
		t.Fatalf("listar propriedades após tentativa de exclusão: %v", err)
	}
	if total != 1 {
		t.Fatal("propriedade do modelo não deveria ter sido excluída")
	}
}

func TestPropriedadeDoModeloIgnoraTrocaDeNomeEProtecao(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.repo.db
	if _, err := db.Exec(`
		INSERT INTO z_properties_datasource (type, property, value, encrypted)
		VALUES ('sqlserver', 'password', NULL, 1)
	`); err != nil {
		t.Fatalf("semear propriedades modelo: %v", err)
	}

	ds := createDatasource(t, svc, "ERP", TypeSQLServer)
	items, _, err := svc.ListProperties(ctx, PropertyListParams{DatasourceID: ds.ID})
	if err != nil {
		t.Fatalf("listar propriedades: %v", err)
	}
	modelo := items[0]

	ok, err := svc.UpdateProperty(ctx, modelo.ID, dto.DatasourcePropertyUpdateRequest{
		Property:  "outro_nome",
		Value:     strPtr("s3cr3t"),
		Encrypted: boolPtr(false),
	})
	if err != nil || !ok {
		t.Fatalf("atualizar propriedade do modelo: ok=%v err=%v", ok, err)
	}

	updated, err := svc.GetProperty(ctx, modelo.ID)
	if err != nil {
		t.Fatalf("buscar propriedade atualizada: %v", err)
	}
	if updated.Property != "password" {
		t.Fatalf("nome da propriedade do modelo não deveria mudar, obtido %q", updated.Property)
	}
	if !updated.Encrypted {
		t.Fatal("proteção da propriedade do modelo não deveria ser desligada")
	}
	if !updated.HasValue || updated.Value != nil {
		t.Fatalf("valor deveria ser gravado e permanecer oculto: %+v", updated)
	}
}

func TestValorProtegidoEhGravadoCifrado(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	ds := createDatasource(t, svc, "ERP", TypeSQLServer)
	created, err := svc.CreateProperty(ctx, dto.DatasourcePropertyCreateRequest{
		DatasourceID: ds.ID,
		Property:     "password",
		Value:        strPtr("senha-de-teste"),
		Encrypted:    boolPtr(true),
	})
	if err != nil {
		t.Fatalf("criar propriedade: %v", err)
	}

	stored := storedValue(t, svc, created.ID)
	if !secrets.IsEncrypted(stored) {
		t.Fatalf("valor deveria estar cifrado no banco: %q", stored)
	}
	if strings.Contains(stored, "senha-de-teste") {
		t.Fatal("texto puro não deveria aparecer no banco")
	}

	plain, err := newTestCipher(t).Decrypt(stored)
	if err != nil {
		t.Fatalf("decifrar: %v", err)
	}
	if plain != "senha-de-teste" {
		t.Fatalf("valor decifrado divergente: %q", plain)
	}
}

func TestValorNaoProtegidoFicaEmTextoPuro(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	ds := createDatasource(t, svc, "ERP", TypeSQLServer)
	created, err := svc.CreateProperty(ctx, dto.DatasourcePropertyCreateRequest{
		DatasourceID: ds.ID,
		Property:     "host",
		Value:        strPtr("SRV-SQL"),
	})
	if err != nil {
		t.Fatalf("criar propriedade: %v", err)
	}

	if stored := storedValue(t, svc, created.ID); stored != "SRV-SQL" {
		t.Fatalf("valor não protegido deveria ficar legível, obtido %q", stored)
	}
}

func TestAlternarProtecaoConverteValorGravado(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	ds := createDatasource(t, svc, "ERP", TypeSQLServer)
	created, err := svc.CreateProperty(ctx, dto.DatasourcePropertyCreateRequest{
		DatasourceID: ds.ID,
		Property:     "token",
		Value:        strPtr("abc123"),
	})
	if err != nil {
		t.Fatalf("criar propriedade: %v", err)
	}

	// Ligar a proteção sem informar valor novo cifra o que já estava gravado.
	if _, err := svc.UpdateProperty(ctx, created.ID, dto.DatasourcePropertyUpdateRequest{
		Property:  "token",
		Encrypted: boolPtr(true),
	}); err != nil {
		t.Fatalf("proteger propriedade: %v", err)
	}
	if stored := storedValue(t, svc, created.ID); !secrets.IsEncrypted(stored) {
		t.Fatalf("valor deveria ter sido cifrado, obtido %q", stored)
	}

	// Desligar devolve o valor legível, senão sobraria texto cifrado exposto na tela.
	if _, err := svc.UpdateProperty(ctx, created.ID, dto.DatasourcePropertyUpdateRequest{
		Property:  "token",
		Encrypted: boolPtr(false),
	}); err != nil {
		t.Fatalf("desproteger propriedade: %v", err)
	}
	if stored := storedValue(t, svc, created.ID); stored != "abc123" {
		t.Fatalf("valor deveria voltar a texto puro, obtido %q", stored)
	}
}

func TestValorProtegidoDoModeloEhCifradoNaCriacao(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	db := svc.repo.db
	if _, err := db.Exec(`
		INSERT INTO z_properties_datasource (type, property, value, encrypted)
		VALUES ('sqlserver', 'password', 'padrao-secreto', 1), ('sqlserver', 'host', 'localhost', 0)
	`); err != nil {
		t.Fatalf("semear propriedades modelo: %v", err)
	}

	ds := createDatasource(t, svc, "ERP", TypeSQLServer)
	items, _, err := svc.ListProperties(ctx, PropertyListParams{DatasourceID: ds.ID})
	if err != nil {
		t.Fatalf("listar propriedades: %v", err)
	}

	for _, item := range items {
		stored := storedValue(t, svc, item.ID)
		if item.Property == "password" {
			if !secrets.IsEncrypted(stored) {
				t.Fatalf("valor padrão protegido deveria ser cifrado na cópia: %q", stored)
			}
			continue
		}
		if stored != "localhost" {
			t.Fatalf("valor padrão sem proteção deveria ficar legível, obtido %q", stored)
		}
	}
}

func TestEncryptStoredProtectedValuesCifraValoresLegados(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	ds := createDatasource(t, svc, "ERP", TypeSQLServer)
	if _, err := svc.repo.db.Exec(`
		INSERT INTO z_datasource_property (datasource_id, property, value, encrypted, from_template)
		VALUES (?, 'password', 'texto puro legado', 1, 1), (?, 'host', 'localhost', 0, 1)
	`, ds.ID, ds.ID); err != nil {
		t.Fatalf("inserir propriedades legadas: %v", err)
	}

	if err := svc.repo.EncryptStoredProtectedValues(ctx); err != nil {
		t.Fatalf("cifrar valores legados: %v", err)
	}

	var protegido, aberto string
	if err := svc.repo.db.Get(&protegido, `
		SELECT value FROM z_datasource_property WHERE datasource_id = ? AND property = 'password'
	`, ds.ID); err != nil {
		t.Fatalf("ler valor protegido: %v", err)
	}
	if err := svc.repo.db.Get(&aberto, `
		SELECT value FROM z_datasource_property WHERE datasource_id = ? AND property = 'host'
	`, ds.ID); err != nil {
		t.Fatalf("ler valor aberto: %v", err)
	}

	if !secrets.IsEncrypted(protegido) {
		t.Fatalf("valor legado protegido deveria ser cifrado: %q", protegido)
	}
	plain, err := newTestCipher(t).Decrypt(protegido)
	if err != nil || plain != "texto puro legado" {
		t.Fatalf("valor legado deveria ser recuperável: plain=%q err=%v", plain, err)
	}
	if aberto != "localhost" {
		t.Fatalf("valor sem proteção não deveria ser alterado, obtido %q", aberto)
	}

	// Rodar de novo não deve cifrar duas vezes.
	if err := svc.repo.EncryptStoredProtectedValues(ctx); err != nil {
		t.Fatalf("cifrar novamente: %v", err)
	}
	var novamente string
	if err := svc.repo.db.Get(&novamente, `
		SELECT value FROM z_datasource_property WHERE datasource_id = ? AND property = 'password'
	`, ds.ID); err != nil {
		t.Fatalf("ler valor protegido: %v", err)
	}
	if novamente != protegido {
		t.Fatal("valor já cifrado não deveria ser cifrado outra vez")
	}
}

func TestPropriedadeManualPodeSerExcluida(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	ds := createDatasource(t, svc, "ERP", TypeSQLServer)
	created, err := svc.CreateProperty(ctx, dto.DatasourcePropertyCreateRequest{
		DatasourceID: ds.ID,
		Property:     "extra",
		Value:        strPtr("x"),
	})
	if err != nil {
		t.Fatalf("criar propriedade: %v", err)
	}
	if created.FromTemplate {
		t.Fatal("propriedade criada manualmente não deveria ser marcada como do modelo")
	}

	ok, err := svc.DeleteProperty(ctx, created.ID)
	if err != nil || !ok {
		t.Fatalf("excluir propriedade manual: ok=%v err=%v", ok, err)
	}
}

func TestCreateDatasourceSemPropriedadesModelo(t *testing.T) {
	svc := newTestService(t)

	ds := createDatasource(t, svc, "Sem modelo", TypeJSONFile)

	_, total, err := svc.ListProperties(context.Background(), PropertyListParams{DatasourceID: ds.ID})
	if err != nil {
		t.Fatalf("listar propriedades: %v", err)
	}
	if total != 0 {
		t.Fatalf("nenhuma propriedade deveria ser criada, obtido %d", total)
	}
}

func TestCreatePropertyExigeFonteExistente(t *testing.T) {
	svc := newTestService(t)

	_, err := svc.CreateProperty(context.Background(), dto.DatasourcePropertyCreateRequest{
		DatasourceID: 999,
		Property:     "host",
		Value:        strPtr("localhost"),
	})
	if !errors.Is(err, ErrFonteInexistente) {
		t.Fatalf("esperado ErrFonteInexistente, obtido %v", err)
	}
}

func TestCreatePropertyDuplicada(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	ds := createDatasource(t, svc, "Origem", TypeSQLServer)

	if _, err := svc.CreateProperty(ctx, dto.DatasourcePropertyCreateRequest{
		DatasourceID: ds.ID,
		Property:     "host",
		Value:        strPtr("localhost"),
	}); err != nil {
		t.Fatalf("criar propriedade: %v", err)
	}

	_, err := svc.CreateProperty(ctx, dto.DatasourcePropertyCreateRequest{
		DatasourceID: ds.ID,
		Property:     "host",
		Value:        strPtr("outro"),
	})
	if !errors.Is(err, ErrPropriedadeDuplicada) {
		t.Fatalf("esperado ErrPropriedadeDuplicada, obtido %v", err)
	}
}

func TestPropertyEncryptedNaoExpoeValor(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	ds := createDatasource(t, svc, "Origem", TypeSQLServer)

	created, err := svc.CreateProperty(ctx, dto.DatasourcePropertyCreateRequest{
		DatasourceID: ds.ID,
		Property:     "password",
		Value:        strPtr("s3cr3t"),
		Encrypted:    boolPtr(true),
	})
	if err != nil {
		t.Fatalf("criar propriedade: %v", err)
	}
	if created.Value != nil {
		t.Fatalf("valor de propriedade encrypted não deveria ser exposto: %v", *created.Value)
	}
	if !created.Encrypted || !created.HasValue {
		t.Fatalf("flags inesperadas: encrypted=%v has_value=%v", created.Encrypted, created.HasValue)
	}
}

func TestUpdatePropertyMantemValorQuandoNulo(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	ds := createDatasource(t, svc, "Origem", TypeSQLServer)
	created, err := svc.CreateProperty(ctx, dto.DatasourcePropertyCreateRequest{
		DatasourceID: ds.ID,
		Property:     "password",
		Value:        strPtr("s3cr3t"),
		Encrypted:    boolPtr(true),
	})
	if err != nil {
		t.Fatalf("criar propriedade: %v", err)
	}

	ok, err := svc.UpdateProperty(ctx, created.ID, dto.DatasourcePropertyUpdateRequest{
		Property:  "senha",
		Encrypted: boolPtr(true),
	})
	if err != nil || !ok {
		t.Fatalf("atualizar propriedade: ok=%v err=%v", ok, err)
	}

	kept, err := svc.GetProperty(ctx, created.ID)
	if err != nil {
		t.Fatalf("buscar propriedade: %v", err)
	}
	if kept.Property != "senha" || !kept.HasValue {
		t.Fatalf("propriedade deveria manter o valor: %+v", kept)
	}

	ok, err = svc.UpdateProperty(ctx, created.ID, dto.DatasourcePropertyUpdateRequest{
		Property:  "senha",
		Value:     strPtr(""),
		Encrypted: boolPtr(true),
	})
	if err != nil || !ok {
		t.Fatalf("limpar valor da propriedade: ok=%v err=%v", ok, err)
	}

	cleared, err := svc.GetProperty(ctx, created.ID)
	if err != nil {
		t.Fatalf("buscar propriedade limpa: %v", err)
	}
	if cleared.HasValue {
		t.Fatal("valor da propriedade deveria ter sido limpo")
	}
}

func TestDeleteDatasourceRemovePropriedades(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	ds := createDatasource(t, svc, "Origem", TypeSQLServer)
	if _, err := svc.CreateProperty(ctx, dto.DatasourcePropertyCreateRequest{
		DatasourceID: ds.ID,
		Property:     "host",
		Value:        strPtr("localhost"),
	}); err != nil {
		t.Fatalf("criar propriedade: %v", err)
	}

	if _, err := svc.Delete(ctx, ds.ID); err != nil {
		t.Fatalf("excluir fonte de dados: %v", err)
	}

	_, total, err := svc.ListProperties(ctx, PropertyListParams{DatasourceID: ds.ID})
	if err != nil {
		t.Fatalf("listar propriedades: %v", err)
	}
	if total != 0 {
		t.Fatalf("propriedades deveriam ter sido removidas em cascata, restaram %d", total)
	}
}

func TestListPropertiesSomenteDaFonte(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	primeira := createDatasource(t, svc, "Primeira", TypeSQLite)
	segunda := createDatasource(t, svc, "Segunda", TypeSQLite)

	for _, property := range []string{"path", "timeout"} {
		if _, err := svc.CreateProperty(ctx, dto.DatasourcePropertyCreateRequest{
			DatasourceID: primeira.ID,
			Property:     property,
			Value:        strPtr("x"),
		}); err != nil {
			t.Fatalf("criar propriedade: %v", err)
		}
	}
	if _, err := svc.CreateProperty(ctx, dto.DatasourcePropertyCreateRequest{
		DatasourceID: segunda.ID,
		Property:     "path",
		Value:        strPtr("y"),
	}); err != nil {
		t.Fatalf("criar propriedade: %v", err)
	}

	items, total, err := svc.ListProperties(ctx, PropertyListParams{DatasourceID: primeira.ID})
	if err != nil {
		t.Fatalf("listar propriedades: %v", err)
	}
	if total != 2 || len(items) != 2 {
		t.Fatalf("esperado 2 propriedades, obtido total=%d itens=%d", total, len(items))
	}
	if items[0].Property != "path" || items[1].Property != "timeout" {
		t.Fatalf("ordenação inesperada: %+v", items)
	}
}

func TestDuplicateCopiaPropriedadesEValores(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	if _, err := svc.repo.db.Exec(`
		INSERT INTO z_properties_datasource (type, property, value, encrypted) VALUES
			('sqlserver', 'host', 'localhost', 0),
			('sqlserver', 'password', '', 1)
	`); err != nil {
		t.Fatalf("semear modelo: %v", err)
	}

	origem := createDatasource(t, svc, "PSGA", TypeSQLServer)
	props, _, err := svc.ListProperties(ctx, PropertyListParams{DatasourceID: origem.ID})
	if err != nil {
		t.Fatalf("listar propriedades: %v", err)
	}
	var hostID, senhaID int
	for _, item := range props {
		switch item.Property {
		case "host":
			hostID = item.ID
		case "password":
			senhaID = item.ID
		}
	}
	if _, err := svc.UpdateProperty(ctx, hostID, dto.DatasourcePropertyUpdateRequest{
		Property: "host",
		Value:    strPtr("srv-sql"),
	}); err != nil {
		t.Fatalf("atualizar host: %v", err)
	}
	if _, err := svc.UpdateProperty(ctx, senhaID, dto.DatasourcePropertyUpdateRequest{
		Property: "password",
		Value:    strPtr("s3cr3t"),
	}); err != nil {
		t.Fatalf("atualizar senha: %v", err)
	}
	if _, err := svc.CreateProperty(ctx, dto.DatasourcePropertyCreateRequest{
		DatasourceID: origem.ID,
		Property:     "observacao",
		Value:        strPtr("base da FHO"),
	}); err != nil {
		t.Fatalf("criar propriedade extra: %v", err)
	}
	senhaOrigem := valorGravado(t, svc.repo.db, origem.ID, "password")
	if !secrets.IsEncrypted(senhaOrigem) {
		t.Fatal("senha de origem deveria estar cifrada")
	}

	copia, err := svc.Duplicate(ctx, origem.ID)
	if err != nil {
		t.Fatalf("duplicar: %v", err)
	}
	if copia == nil || copia.ID == origem.ID || copia.Name != "PSGA (cópia)" || copia.Type != TypeSQLServer {
		t.Fatalf("cópia = %+v", copia)
	}

	copiadas, total, err := svc.ListProperties(ctx, PropertyListParams{DatasourceID: copia.ID})
	if err != nil {
		t.Fatalf("listar cópia: %v", err)
	}
	if total != 3 {
		t.Fatalf("esperado 3 propriedades, obtido %d", total)
	}
	porNome := map[string]dto.DatasourceProperty{}
	for _, item := range copiadas {
		porNome[item.Property] = item
	}
	host := porNome["host"]
	if host.Value == nil || *host.Value != "srv-sql" || !host.FromTemplate {
		t.Fatalf("host = %+v", host)
	}
	senha := porNome["password"]
	if !senha.Encrypted || !senha.HasValue || senha.Value != nil || !senha.FromTemplate {
		t.Fatalf("senha = %+v", senha)
	}
	if valorGravado(t, svc.repo.db, copia.ID, "password") != senhaOrigem {
		t.Fatal("a senha cifrada da cópia divergiu da origem")
	}
	observacao := porNome["observacao"]
	if observacao.Value == nil || *observacao.Value != "base da FHO" || observacao.FromTemplate {
		t.Fatalf("observacao = %+v", observacao)
	}
}

func valorGravado(t *testing.T, db *sqlx.DB, datasourceID int, property string) string {
	t.Helper()
	var value string
	if err := db.Get(&value, `
		SELECT IFNULL(value, '') FROM z_datasource_property
		WHERE datasource_id = ? AND property = ?
	`, datasourceID, property); err != nil {
		t.Fatalf("ler valor gravado: %v", err)
	}
	return value
}
