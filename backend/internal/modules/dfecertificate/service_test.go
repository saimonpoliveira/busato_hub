package dfecertificate

import (
	"context"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/busato/hub/backend/internal/secrets"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

func TestCreateStoresEncryptedFileAndPassword(t *testing.T) {
	db := setupCertificateDB(t)
	service := NewService(NewRepository(db), newTestCipher(t))
	ctx := context.Background()

	created, err := service.Create(ctx, dto.DfeCertificateWriteRequest{
		Apelido:     "Matriz",
		FileName:    "matriz.pfx",
		FileContent: base64.StdEncoding.EncodeToString([]byte("pfx-bytes")),
		Senha:       "segredo",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.Apelido != "Matriz" || created.FileName != "matriz.pfx" {
		t.Fatalf("cadastro = %+v", created)
	}

	var stored storedCertificate
	if err := db.Get(&stored, `SELECT id, apelido, file_name, file_content, password FROM z_dfe_certificate WHERE id = ?`, created.ID); err != nil {
		t.Fatalf("ler gravado: %v", err)
	}
	if !secrets.IsEncrypted(stored.FileContent) || !secrets.IsEncrypted(stored.Password) {
		t.Fatalf("arquivo e senha deveriam estar cifrados")
	}
	if stored.Password == "segredo" || stored.FileContent == base64.StdEncoding.EncodeToString([]byte("pfx-bytes")) {
		t.Fatalf("conteúdo sensível foi gravado em claro")
	}

	items, _, err := service.List(ctx, ListParams{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(items) != 1 || items[0].FileName != "matriz.pfx" {
		t.Fatalf("lista = %+v", items)
	}
}

func TestUpdateKeepsFileAndPasswordWhenOmitted(t *testing.T) {
	db := setupCertificateDB(t)
	service := NewService(NewRepository(db), newTestCipher(t))
	ctx := context.Background()

	created, err := service.Create(ctx, dto.DfeCertificateWriteRequest{
		Apelido:     "Filial",
		FileName:    "filial.pfx",
		FileContent: base64.StdEncoding.EncodeToString([]byte("arquivo")),
		Senha:       "senha-antiga",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	var before storedCertificate
	if err := db.Get(&before, `SELECT id, apelido, file_name, file_content, password FROM z_dfe_certificate WHERE id = ?`, created.ID); err != nil {
		t.Fatalf("ler antes: %v", err)
	}

	ok, err := service.Update(ctx, created.ID, dto.DfeCertificateWriteRequest{Apelido: "Filial 2"})
	if err != nil || !ok {
		t.Fatalf("Update: ok=%v err=%v", ok, err)
	}

	var after storedCertificate
	if err := db.Get(&after, `SELECT id, apelido, file_name, file_content, password FROM z_dfe_certificate WHERE id = ?`, created.ID); err != nil {
		t.Fatalf("ler depois: %v", err)
	}
	if after.Apelido != "Filial 2" || after.FileName != before.FileName || after.FileContent != before.FileContent || after.Password != before.Password {
		t.Fatalf("edição sem arquivo/senha alterou o conteúdo protegido")
	}
}

func TestDeleteRejeitaCertificadoVinculado(t *testing.T) {
	db := setupCertificateDB(t)
	service := NewService(NewRepository(db), newTestCipher(t))
	ctx := context.Background()
	created, err := service.Create(ctx, dto.DfeCertificateWriteRequest{
		Apelido: "Matriz", FileName: "a.pfx", FileContent: base64.StdEncoding.EncodeToString([]byte("pfx")), Senha: "senha",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO z_dfe_empresa_certificado (empresa_id, certificado_id, tipo_dfe, ambiente) VALUES (1, ?, 'nfe', 'producao')`, created.ID); err != nil {
		t.Fatalf("vincular: %v", err)
	}
	if _, err := service.Delete(ctx, created.ID); !errors.Is(err, ErrCertificadoEmUso) {
		t.Fatalf("err = %v", err)
	}
}

func setupCertificateDB(t *testing.T) *sqlx.DB {
	t.Helper()
	db, err := sqlx.Connect("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("conectar sqlite: %v", err)
	}
	if _, err := db.Exec(`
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
			ambiente TEXT NOT NULL
		);
		CREATE TABLE z_dfe_produtor_certificado (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			produtor_id INTEGER NOT NULL,
			certificado_id INTEGER NOT NULL,
			tipo_dfe TEXT NOT NULL,
			ambiente TEXT NOT NULL
		);
	`); err != nil {
		t.Fatalf("criar tabela: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func newTestCipher(t *testing.T) *secrets.Cipher {
	t.Helper()
	key := make([]byte, secrets.KeySize)
	for i := range key {
		key[i] = byte(i + 1)
	}
	cipher, err := secrets.NewCipher(key)
	if err != nil {
		t.Fatalf("cifra: %v", err)
	}
	return cipher
}
