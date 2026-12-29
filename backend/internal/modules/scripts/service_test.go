package scripts

import (
	"context"
	"errors"
	"testing"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

const testScriptsSchema = `
CREATE TABLE z_scripts (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	code        VARCHAR(100) NOT NULL,
	description VARCHAR(100) NOT NULL,
	type        TEXT NOT NULL DEFAULT 'SQL',
	script_text TEXT NOT NULL
);

CREATE UNIQUE INDEX z_scripts_code_key ON z_scripts(code);
`

func setupScriptsTestDB(t *testing.T) *sqlx.DB {
	t.Helper()

	db, err := sqlx.Connect("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("conectar sqlite: %v", err)
	}

	if _, err := db.Exec(testScriptsSchema); err != nil {
		t.Fatalf("criar schema: %v", err)
	}

	t.Cleanup(func() { _ = db.Close() })
	return db
}

func newTestService(t *testing.T) *Service {
	t.Helper()
	return NewService(NewRepository(setupScriptsTestDB(t)))
}

func TestCreateAndGetScript(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	created, err := service.Create(ctx, dto.ScriptCreateRequest{
		Code:        "  REQ_PENDENTES  ",
		Description: " Requisições pendentes ",
		ScriptText:  "SELECT * FROM PCADREQ\n",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID == 0 {
		t.Fatalf("id deveria ser gerado pelo banco")
	}
	if created.Code != "REQ_PENDENTES" {
		t.Fatalf("code = %q, want %q", created.Code, "REQ_PENDENTES")
	}
	if created.Description != "Requisições pendentes" {
		t.Fatalf("description = %q", created.Description)
	}
	if created.ScriptText != "SELECT * FROM PCADREQ" {
		t.Fatalf("script_text = %q", created.ScriptText)
	}
	if created.Type != TypeSQL {
		t.Fatalf("type = %q, want %q", created.Type, TypeSQL)
	}

	found, err := service.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if found == nil || found.Code != created.Code {
		t.Fatalf("Get deveria retornar o script criado, veio %+v", found)
	}
}

func TestCreateScriptPython(t *testing.T) {
	service := newTestService(t)

	created, err := service.Create(context.Background(), dto.ScriptCreateRequest{
		Code:        "CARGA_PRODUTOS",
		Description: "Carga de produtos",
		Type:        " python ",
		ScriptText:  "print('ok')",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.Type != TypePython {
		t.Fatalf("type = %q, want %q", created.Type, TypePython)
	}
}

func TestGetScriptInexistente(t *testing.T) {
	service := newTestService(t)

	found, err := service.Get(context.Background(), 999)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if found != nil {
		t.Fatalf("script inexistente deveria retornar nil, veio %+v", found)
	}
}

func TestCreateScriptCodigoDuplicado(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	req := dto.ScriptCreateRequest{Code: "DUP", Description: "Primeiro", ScriptText: "SELECT 1"}
	if _, err := service.Create(ctx, req); err != nil {
		t.Fatalf("Create: %v", err)
	}

	req.Description = "Segundo"
	if _, err := service.Create(ctx, req); !errors.Is(err, ErrCodigoDuplicado) {
		t.Fatalf("err = %v, want ErrCodigoDuplicado", err)
	}
}

func TestCreateScriptValidacoes(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	longo := ""
	for i := 0; i < 101; i++ {
		longo += "a"
	}

	cases := []struct {
		name string
		req  dto.ScriptCreateRequest
		want error
	}{
		{"código vazio", dto.ScriptCreateRequest{Code: "   ", Description: "D", ScriptText: "SELECT 1"}, ErrCodigoObrigatorio},
		{"código longo", dto.ScriptCreateRequest{Code: longo, Description: "D", ScriptText: "SELECT 1"}, ErrCodigoMuitoLongo},
		{"descrição vazia", dto.ScriptCreateRequest{Code: "C", Description: " ", ScriptText: "SELECT 1"}, ErrDescricaoObrigatoria},
		{"descrição longa", dto.ScriptCreateRequest{Code: "C", Description: longo, ScriptText: "SELECT 1"}, ErrDescricaoMuitoLonga},
		{"script vazio", dto.ScriptCreateRequest{Code: "C", Description: "D", ScriptText: "\n\t "}, ErrScriptObrigatorio},
		{
			"tipo inválido",
			dto.ScriptCreateRequest{Code: "C", Description: "D", Type: "BASH", ScriptText: "echo 1"},
			ErrTipoInvalido,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := service.Create(ctx, tc.req); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestUpdateScript(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	created, err := service.Create(ctx, dto.ScriptCreateRequest{Code: "C1", Description: "D1", ScriptText: "SELECT 1"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	ok, err := service.Update(ctx, created.ID, dto.ScriptUpdateRequest{
		Code:        "C2",
		Description: "D2",
		ScriptText:  "SELECT 2",
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !ok {
		t.Fatalf("Update deveria encontrar o registro")
	}

	found, err := service.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if found.Code != "C2" || found.Description != "D2" || found.ScriptText != "SELECT 2" {
		t.Fatalf("script não atualizado: %+v", found)
	}
}

func TestUpdateScriptMantemProprioCodigo(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	created, err := service.Create(ctx, dto.ScriptCreateRequest{Code: "C1", Description: "D1", ScriptText: "SELECT 1"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	ok, err := service.Update(ctx, created.ID, dto.ScriptUpdateRequest{
		Code:        "C1",
		Description: "D1 alterada",
		ScriptText:  "SELECT 1",
	})
	if err != nil {
		t.Fatalf("Update com o próprio código deveria ser permitido: %v", err)
	}
	if !ok {
		t.Fatalf("Update deveria encontrar o registro")
	}
}

func TestUpdateScriptCodigoDeOutroRegistro(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	if _, err := service.Create(ctx, dto.ScriptCreateRequest{Code: "C1", Description: "D1", ScriptText: "SELECT 1"}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	segundo, err := service.Create(ctx, dto.ScriptCreateRequest{Code: "C2", Description: "D2", ScriptText: "SELECT 2"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	_, err = service.Update(ctx, segundo.ID, dto.ScriptUpdateRequest{Code: "C1", Description: "D2", ScriptText: "SELECT 2"})
	if !errors.Is(err, ErrCodigoDuplicado) {
		t.Fatalf("err = %v, want ErrCodigoDuplicado", err)
	}
}

func TestUpdateScriptInexistente(t *testing.T) {
	service := newTestService(t)

	ok, err := service.Update(context.Background(), 999, dto.ScriptUpdateRequest{
		Code:        "C",
		Description: "D",
		ScriptText:  "SELECT 1",
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if ok {
		t.Fatalf("Update de script inexistente deveria retornar false")
	}
}

func TestDeleteScript(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	created, err := service.Create(ctx, dto.ScriptCreateRequest{Code: "C1", Description: "D1", ScriptText: "SELECT 1"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	ok, err := service.Delete(ctx, created.ID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !ok {
		t.Fatalf("Delete deveria encontrar o registro")
	}

	ok, err = service.Delete(ctx, created.ID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if ok {
		t.Fatalf("segundo Delete deveria retornar false")
	}
}

func TestListScriptsComBuscaEPaginacao(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	seeds := []dto.ScriptCreateRequest{
		{Code: "AAA", Description: "Requisições pendentes", ScriptText: "SELECT 1"},
		{Code: "BBB", Description: "Parcelas vencidas", ScriptText: "SELECT 2"},
		{Code: "CCC", Description: "Adiantamentos", ScriptText: "SELECT 3"},
	}
	for _, seed := range seeds {
		if _, err := service.Create(ctx, seed); err != nil {
			t.Fatalf("Create %s: %v", seed.Code, err)
		}
	}

	items, total, err := service.List(ctx, ListParams{Page: 1, PageSize: 2})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total != 3 {
		t.Fatalf("total = %d, want 3", total)
	}
	if len(items) != 2 || items[0].Code != "AAA" {
		t.Fatalf("primeira página = %+v", items)
	}

	items, total, err = service.List(ctx, ListParams{Page: 2, PageSize: 2})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(items) != 1 || items[0].Code != "CCC" {
		t.Fatalf("segunda página = %+v", items)
	}

	items, total, err = service.List(ctx, ListParams{Page: 1, PageSize: 50, Search: "parcelas"})
	if err != nil {
		t.Fatalf("List com busca: %v", err)
	}
	if total != 1 || len(items) != 1 || items[0].Code != "BBB" {
		t.Fatalf("busca = %+v (total %d)", items, total)
	}
}
