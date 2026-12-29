package dataview

import (
	"context"
	"errors"
	"testing"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

const testDataViewSchema = `
CREATE TABLE z_scripts (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	code        VARCHAR(100) NOT NULL,
	description VARCHAR(100) NOT NULL,
	script_text TEXT NOT NULL
);

CREATE TABLE z_datasource (
	id   INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	type TEXT NOT NULL
);

CREATE TABLE z_dataview (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	name          TEXT NOT NULL,
	description   TEXT,
	type          TEXT NOT NULL,
	datasource_id INTEGER,
	script_id     INTEGER,
	endpoint      TEXT,
	http_method   TEXT
);

CREATE TABLE z_dataview_step (
	id                 INTEGER PRIMARY KEY AUTOINCREMENT,
	dataview_id        INTEGER NOT NULL,
	step_order         INTEGER NOT NULL DEFAULT 1,
	name               TEXT NOT NULL,
	step_type          TEXT NOT NULL,
	datasource_id      INTEGER,
	script_id          INTEGER,
	input_name         TEXT,
	right_input        TEXT,
	output_name        TEXT,
	table_name         TEXT,
	incremental_column TEXT,
	lookback_days      INTEGER,
	join_kind          TEXT,
	match_mode         TEXT,
	union_mode         TEXT,
	load_mode          TEXT,
	enabled            INTEGER NOT NULL DEFAULT 1,
	FOREIGN KEY (dataview_id) REFERENCES z_dataview(id) ON DELETE CASCADE
);

CREATE TABLE z_dataview_step_field (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	step_id      INTEGER NOT NULL,
	ordinal      INTEGER NOT NULL DEFAULT 1,
	source_field TEXT,
	target_field TEXT,
	data_type    TEXT,
	expression   TEXT,
	is_key       INTEGER NOT NULL DEFAULT 0,
	FOREIGN KEY (step_id) REFERENCES z_dataview_step(id) ON DELETE CASCADE
);

CREATE TABLE z_dataview_step_condition (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	step_id    INTEGER NOT NULL,
	ordinal    INTEGER NOT NULL DEFAULT 1,
	field      TEXT NOT NULL,
	operator   TEXT NOT NULL,
	value_kind TEXT NOT NULL DEFAULT 'LITERAL',
	value      TEXT,
	FOREIGN KEY (step_id) REFERENCES z_dataview_step(id) ON DELETE CASCADE
);

INSERT INTO z_datasource (id, name, type) VALUES (1, 'ERP', 'sqlserver');
INSERT INTO z_scripts (id, code, description, script_text) VALUES (1, 'S1', 'Script', 'SELECT 1');
`

func newTestService(t *testing.T) *Service {
	t.Helper()

	db, err := sqlx.Connect("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("conectar sqlite: %v", err)
	}
	if _, err := db.Exec(testDataViewSchema); err != nil {
		t.Fatalf("criar schema: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	return NewService(NewRepository(db), nil, nil)
}

func intPtr(value int) *int    { return &value }
func boolPtr(value bool) *bool { return &value }

func createPipeline(t *testing.T, service *Service, name string) *dto.DataView {
	t.Helper()

	created, err := service.Create(context.Background(), dto.DataViewCreateRequest{
		Name: name,
		Type: "pipeline",
	})
	if err != nil {
		t.Fatalf("criar visão: %v", err)
	}
	return created
}

func TestCreateDataViewNormalizaTipoEBuscaPorID(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	created, err := service.Create(ctx, dto.DataViewCreateRequest{
		Name:         "  Produtos  ",
		Description:  " Catálogo de produtos ",
		Type:         "sql_query",
		DatasourceID: intPtr(1),
		ScriptID:     intPtr(1),
	})
	if err != nil {
		t.Fatalf("criar visão: %v", err)
	}

	if created.Name != "Produtos" {
		t.Fatalf("name = %q, want Produtos", created.Name)
	}
	if created.Description != "Catálogo de produtos" {
		t.Fatalf("description = %q", created.Description)
	}
	if created.Type != TypeSQLQuery {
		t.Fatalf("type = %q, want %q", created.Type, TypeSQLQuery)
	}

	found, err := service.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("buscar visão: %v", err)
	}
	if found == nil || found.DatasourceID == nil || *found.DatasourceID != 1 {
		t.Fatalf("visão gravada sem a fonte de dados: %+v", found)
	}
}

func TestCreateDataViewValidacoes(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	cases := []struct {
		name string
		req  dto.DataViewCreateRequest
		want error
	}{
		{"nome vazio", dto.DataViewCreateRequest{Name: " ", Type: TypePipeline}, ErrNomeObrigatorio},
		{"tipo inválido", dto.DataViewCreateRequest{Name: "N", Type: "GRAFICO"}, ErrTipoInvalido},
		{"sql sem fonte", dto.DataViewCreateRequest{Name: "N", Type: TypeSQLQuery}, ErrFonteObrigatoria},
		{
			"sql sem script",
			dto.DataViewCreateRequest{Name: "N", Type: TypeSQLQuery, DatasourceID: intPtr(1)},
			ErrScriptObrigatorio,
		},
		{"python sem script", dto.DataViewCreateRequest{Name: "N", Type: TypePython}, ErrScriptObrigatorio},
		{"rest sem endpoint", dto.DataViewCreateRequest{Name: "N", Type: TypeREST}, ErrEndpointObrigatorio},
		{
			"método inválido",
			dto.DataViewCreateRequest{Name: "N", Type: TypeREST, Endpoint: "http://x", HTTPMethod: "FETCH"},
			ErrMetodoInvalido,
		},
		{
			"fonte inexistente",
			dto.DataViewCreateRequest{Name: "N", Type: TypeSQLQuery, DatasourceID: intPtr(99), ScriptID: intPtr(1)},
			ErrFonteInexistente,
		},
		{
			"script inexistente",
			dto.DataViewCreateRequest{Name: "N", Type: TypePython, ScriptID: intPtr(99)},
			ErrScriptInexistente,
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

func TestExecutePipelineVazio(t *testing.T) {
	base := newTestService(t)
	service := &Service{repo: base.repo, scripts: &mockScripts{}, queries: &mockQueries{}}
	view := createPipeline(t, service, "Pipeline vazio")

	_, err := service.Execute(context.Background(), view.ID, 10)
	if !errors.Is(err, ErrPipelineVazio) {
		t.Fatalf("err = %v, want %v", err, ErrPipelineVazio)
	}
}

func TestCreateDataViewRestAssumeGet(t *testing.T) {
	service := newTestService(t)

	created, err := service.Create(context.Background(), dto.DataViewCreateRequest{
		Name:     "Cotações",
		Type:     TypeREST,
		Endpoint: "https://api.exemplo.com/cotacoes",
	})
	if err != nil {
		t.Fatalf("criar visão REST: %v", err)
	}
	if created.HTTPMethod != "GET" {
		t.Fatalf("http_method = %q, want GET", created.HTTPMethod)
	}
}

func TestCreateStepSequenciaAOrdem(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()
	view := createPipeline(t, service, "Pipeline de pedidos")

	first, err := service.CreateStep(ctx, dto.DataViewStepCreateRequest{
		DataViewID:   view.ID,
		Name:         "Ler pedidos",
		StepType:     "extract",
		DatasourceID: intPtr(1),
		TableName:    "PCADREQ",
		OutputName:   "pedidos",
	})
	if err != nil {
		t.Fatalf("criar primeira etapa: %v", err)
	}
	if first.StepOrder != 1 {
		t.Fatalf("step_order = %d, want 1", first.StepOrder)
	}
	if !first.Enabled {
		t.Fatalf("etapa deveria nascer ativa")
	}
	if first.TableName != "PCADREQ" || first.OutputName != "pedidos" {
		t.Fatalf("configuração do extract não gravada: %+v", first)
	}

	second, err := service.CreateStep(ctx, dto.DataViewStepCreateRequest{
		DataViewID: view.ID,
		Name:       "Consolidar",
		StepType:   StepTransform,
		InputName:  "pedidos",
		OutputName: "pedidos_consolidados",
		Enabled:    boolPtr(false),
	})
	if err != nil {
		t.Fatalf("criar segunda etapa: %v", err)
	}
	if second.StepOrder != 2 {
		t.Fatalf("step_order = %d, want 2", second.StepOrder)
	}
	if second.Enabled {
		t.Fatalf("etapa deveria estar inativa")
	}
	if second.InputName != "pedidos" {
		t.Fatalf("input_name = %q", second.InputName)
	}

	steps, total, err := service.ListSteps(ctx, StepListParams{DataViewID: view.ID})
	if err != nil {
		t.Fatalf("listar etapas: %v", err)
	}
	if total != 2 || len(steps) != 2 {
		t.Fatalf("total = %d, len = %d, want 2", total, len(steps))
	}
	if steps[0].ID != first.ID || steps[1].ID != second.ID {
		t.Fatalf("etapas fora da ordem de execução")
	}
}

func TestCreateStepExigePipeline(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	view, err := service.Create(ctx, dto.DataViewCreateRequest{
		Name:         "Consulta",
		Type:         TypeSQLQuery,
		DatasourceID: intPtr(1),
		ScriptID:     intPtr(1),
	})
	if err != nil {
		t.Fatalf("criar visão: %v", err)
	}

	_, err = service.CreateStep(ctx, dto.DataViewStepCreateRequest{
		DataViewID: view.ID,
		Name:       "Etapa",
		StepType:   StepTransform,
		InputName:  "origem",
	})
	if !errors.Is(err, ErrEtapaForaDePipeline) {
		t.Fatalf("err = %v, want %v", err, ErrEtapaForaDePipeline)
	}

	_, err = service.CreateStep(ctx, dto.DataViewStepCreateRequest{
		DataViewID: 999,
		Name:       "Etapa",
		StepType:   StepTransform,
		InputName:  "origem",
	})
	if !errors.Is(err, ErrVisaoInexistente) {
		t.Fatalf("err = %v, want %v", err, ErrVisaoInexistente)
	}
}

func TestCreateStepValidacoes(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()
	view := createPipeline(t, service, "Pipeline de validações")

	cases := []struct {
		name string
		req  dto.DataViewStepCreateRequest
		want error
	}{
		{"nome vazio", dto.DataViewStepCreateRequest{Name: "  ", StepType: StepTransform}, ErrEtapaNomeObrigatorio},
		{"tipo inválido", dto.DataViewStepCreateRequest{Name: "E", StepType: "MERGE"}, ErrEtapaTipoInvalido},
		{"extract sem fonte", dto.DataViewStepCreateRequest{Name: "E", StepType: StepExtract}, ErrEtapaFonteObrigatoria},
		{
			"extract sem tabela",
			dto.DataViewStepCreateRequest{Name: "E", StepType: StepExtract, DatasourceID: intPtr(1)},
			ErrEtapaTabelaObrigatoria,
		},
		{
			"extract com janela negativa",
			dto.DataViewStepCreateRequest{
				Name: "E", StepType: StepExtract, DatasourceID: intPtr(1),
				TableName: "PCADREQ", LookbackDays: intPtr(-1),
			},
			ErrEtapaJanelaInvalida,
		},
		{"load sem fonte", dto.DataViewStepCreateRequest{Name: "E", StepType: StepLoad}, ErrEtapaFonteObrigatoria},
		{
			"load sem entrada",
			dto.DataViewStepCreateRequest{
				Name: "E", StepType: StepLoad, DatasourceID: intPtr(1), TableName: "DESTINO",
			},
			ErrEtapaEntradaObrigatoria,
		},
		{
			"load com modo inválido",
			dto.DataViewStepCreateRequest{
				Name: "E", StepType: StepLoad, DatasourceID: intPtr(1), TableName: "DESTINO",
				InputName: "origem", LoadMode: "MERGE",
			},
			ErrEtapaGravacaoInvalida,
		},
		{"sql sem script", dto.DataViewStepCreateRequest{Name: "E", StepType: StepSQL}, ErrEtapaScriptObrigatorio},
		{
			"transform sem entrada",
			dto.DataViewStepCreateRequest{Name: "E", StepType: StepTransform},
			ErrEtapaEntradaObrigatoria,
		},
		{
			"join sem lado direito",
			dto.DataViewStepCreateRequest{Name: "E", StepType: StepJoin, InputName: "esquerda"},
			ErrEtapaDireitaObrigatoria,
		},
		{
			"join com tipo inválido",
			dto.DataViewStepCreateRequest{
				Name: "E", StepType: StepJoin, InputName: "esquerda", RightInput: "direita", JoinKind: "CROSS",
			},
			ErrEtapaJuncaoInvalida,
		},
		{
			"union sem lado direito",
			dto.DataViewStepCreateRequest{Name: "E", StepType: StepUnion, InputName: "esquerda"},
			ErrEtapaDireitaObrigatoria,
		},
		{
			"union com modo inválido",
			dto.DataViewStepCreateRequest{
				Name: "E", StepType: StepUnion, InputName: "esquerda", RightInput: "direita", UnionMode: "MERGE",
			},
			ErrEtapaUniaoInvalida,
		},
		{
			"filter com combinação inválida",
			dto.DataViewStepCreateRequest{Name: "E", StepType: StepFilter, InputName: "origem", MatchMode: "TALVEZ"},
			ErrEtapaCombinacaoInvalida,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := tc.req
			req.DataViewID = view.ID
			if _, err := service.CreateStep(ctx, req); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestUpdateStepMantemOrdemEEstado(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()
	view := createPipeline(t, service, "Pipeline de ajustes")

	created, err := service.CreateStep(ctx, dto.DataViewStepCreateRequest{
		DataViewID: view.ID,
		StepOrder:  7,
		Name:       "Filtrar",
		StepType:   StepFilter,
		InputName:  "pedidos",
		Enabled:    boolPtr(false),
	})
	if err != nil {
		t.Fatalf("criar etapa: %v", err)
	}
	if created.MatchMode != MatchAll {
		t.Fatalf("match_mode = %q, want %q", created.MatchMode, MatchAll)
	}

	updated, err := service.UpdateStep(ctx, created.ID, dto.DataViewStepUpdateRequest{
		Name:      "Filtrar cancelados",
		StepType:  StepFilter,
		InputName: "pedidos",
	})
	if err != nil {
		t.Fatalf("atualizar etapa: %v", err)
	}
	if !updated {
		t.Fatalf("etapa deveria ter sido atualizada")
	}

	found, err := service.GetStep(ctx, created.ID)
	if err != nil {
		t.Fatalf("buscar etapa: %v", err)
	}
	if found.StepOrder != 7 {
		t.Fatalf("step_order = %d, want 7", found.StepOrder)
	}
	if found.Enabled {
		t.Fatalf("etapa deveria continuar inativa")
	}
	if found.Name != "Filtrar cancelados" {
		t.Fatalf("name = %q", found.Name)
	}
}

func createStep(t *testing.T, service *Service, req dto.DataViewStepCreateRequest) *dto.DataViewStep {
	t.Helper()

	created, err := service.CreateStep(context.Background(), req)
	if err != nil {
		t.Fatalf("criar etapa %s: %v", req.StepType, err)
	}
	return created
}

func TestCreateUnionAssumeAll(t *testing.T) {
	service := newTestService(t)
	view := createPipeline(t, service, "Pipeline de união")

	created, err := service.CreateStep(context.Background(), dto.DataViewStepCreateRequest{
		DataViewID: view.ID,
		Name:       "Unir pessoas",
		StepType:   StepUnion,
		InputName:  "fisicas",
		RightInput: "juridicas",
		OutputName: "pessoas",
	})
	if err != nil {
		t.Fatalf("criar etapa UNION: %v", err)
	}
	if created.UnionMode != UnionAll {
		t.Fatalf("union_mode = %q, want %q", created.UnionMode, UnionAll)
	}
	if created.InputName != "fisicas" || created.RightInput != "juridicas" {
		t.Fatalf("entradas da união: %+v", created)
	}
}

func TestCreateFieldSequenciaAOrdem(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()
	view := createPipeline(t, service, "Pipeline de colunas")
	step := createStep(t, service, dto.DataViewStepCreateRequest{
		DataViewID: view.ID,
		Name:       "Padronizar",
		StepType:   StepTransform,
		InputName:  "origem",
	})

	first, err := service.CreateField(ctx, dto.DataViewStepFieldCreateRequest{
		StepID:      step.ID,
		SourceField: " PCADREQ_COD ",
		TargetField: "requisicao",
		DataType:    "text",
	})
	if err != nil {
		t.Fatalf("criar coluna: %v", err)
	}
	if first.Ordinal != 1 {
		t.Fatalf("ordinal = %d, want 1", first.Ordinal)
	}
	if first.SourceField != "PCADREQ_COD" {
		t.Fatalf("source_field = %q", first.SourceField)
	}
	if first.DataType != "TEXT" {
		t.Fatalf("data_type = %q, want TEXT", first.DataType)
	}

	// Coluna calculada dispensa origem.
	second, err := service.CreateField(ctx, dto.DataViewStepFieldCreateRequest{
		StepID:      step.ID,
		TargetField: "qtde_pendente",
		Expression:  "QTDE - QTDE_RECEBIDA",
	})
	if err != nil {
		t.Fatalf("criar coluna calculada: %v", err)
	}
	if second.Ordinal != 2 {
		t.Fatalf("ordinal = %d, want 2", second.Ordinal)
	}

	items, total, err := service.ListFields(ctx, StepChildListParams{StepID: step.ID})
	if err != nil {
		t.Fatalf("listar colunas: %v", err)
	}
	if total != 2 || len(items) != 2 || items[0].ID != first.ID {
		t.Fatalf("colunas fora de ordem: total=%d items=%+v", total, items)
	}
}

func TestCreateFieldValidacoes(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()
	view := createPipeline(t, service, "Pipeline de validação de colunas")
	transform := createStep(t, service, dto.DataViewStepCreateRequest{
		DataViewID: view.ID,
		Name:       "Padronizar",
		StepType:   StepTransform,
		InputName:  "origem",
	})
	filter := createStep(t, service, dto.DataViewStepCreateRequest{
		DataViewID: view.ID,
		Name:       "Filtrar",
		StepType:   StepFilter,
		InputName:  "origem",
	})

	cases := []struct {
		name string
		req  dto.DataViewStepFieldCreateRequest
		want error
	}{
		{"sem origem nem expressão", dto.DataViewStepFieldCreateRequest{StepID: transform.ID}, ErrColunaOrigemObrigatoria},
		{
			"tipo de dado inválido",
			dto.DataViewStepFieldCreateRequest{StepID: transform.ID, SourceField: "A", DataType: "MOEDA"},
			ErrColunaTipoInvalido,
		},
		{"etapa inexistente", dto.DataViewStepFieldCreateRequest{StepID: 999, SourceField: "A"}, ErrEtapaInexistente},
		{"etapa que não aceita colunas", dto.DataViewStepFieldCreateRequest{StepID: filter.ID, SourceField: "A"}, ErrEtapaSemColunas},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := service.CreateField(ctx, tc.req); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestCreateConditionAssumeLiteral(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()
	view := createPipeline(t, service, "Pipeline de condições")
	step := createStep(t, service, dto.DataViewStepCreateRequest{
		DataViewID: view.ID,
		Name:       "Filtrar",
		StepType:   StepFilter,
		InputName:  "origem",
	})

	created, err := service.CreateCondition(ctx, dto.DataViewStepConditionCreateRequest{
		StepID:   step.ID,
		Field:    "STATUS",
		Operator: "eq",
		Value:    "A",
	})
	if err != nil {
		t.Fatalf("criar condição: %v", err)
	}
	if created.ValueKind != ValueLiteral {
		t.Fatalf("value_kind = %q, want %q", created.ValueKind, ValueLiteral)
	}
	if created.Operator != "EQ" {
		t.Fatalf("operator = %q, want EQ", created.Operator)
	}

	// IS_NULL descarta o valor informado.
	semValor, err := service.CreateCondition(ctx, dto.DataViewStepConditionCreateRequest{
		StepID:   step.ID,
		Field:    "DT_BAIXA",
		Operator: OpIsNull,
		Value:    "ignorado",
	})
	if err != nil {
		t.Fatalf("criar condição sem valor: %v", err)
	}
	if semValor.Value != "" {
		t.Fatalf("value = %q, want vazio", semValor.Value)
	}
}

func TestCreateConditionValidacoes(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()
	view := createPipeline(t, service, "Pipeline de validação de condições")
	filter := createStep(t, service, dto.DataViewStepCreateRequest{
		DataViewID: view.ID,
		Name:       "Filtrar",
		StepType:   StepFilter,
		InputName:  "origem",
	})
	transform := createStep(t, service, dto.DataViewStepCreateRequest{
		DataViewID: view.ID,
		Name:       "Padronizar",
		StepType:   StepTransform,
		InputName:  "origem",
	})

	cases := []struct {
		name string
		req  dto.DataViewStepConditionCreateRequest
		want error
	}{
		{
			"campo vazio",
			dto.DataViewStepConditionCreateRequest{StepID: filter.ID, Field: " ", Operator: "EQ", Value: "1"},
			ErrCondicaoCampoObrigatorio,
		},
		{
			"operador inválido",
			dto.DataViewStepConditionCreateRequest{StepID: filter.ID, Field: "A", Operator: "ENTRE", Value: "1"},
			ErrCondicaoOperadorInvalido,
		},
		{
			"natureza inválida",
			dto.DataViewStepConditionCreateRequest{
				StepID: filter.ID, Field: "A", Operator: "EQ", Value: "1", ValueKind: "COLUNA",
			},
			ErrCondicaoNaturezaInvalida,
		},
		{
			"valor obrigatório",
			dto.DataViewStepConditionCreateRequest{StepID: filter.ID, Field: "A", Operator: "EQ"},
			ErrCondicaoValorObrigatorio,
		},
		{
			"etapa que não aceita condições",
			dto.DataViewStepConditionCreateRequest{StepID: transform.ID, Field: "A", Operator: "EQ", Value: "1"},
			ErrEtapaSemCondicoes,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := service.CreateCondition(ctx, tc.req); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestDeleteStepRemoveDetalhes(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()
	view := createPipeline(t, service, "Pipeline com detalhes")
	step := createStep(t, service, dto.DataViewStepCreateRequest{
		DataViewID: view.ID,
		Name:       "Filtrar",
		StepType:   StepFilter,
		InputName:  "origem",
	})

	if _, err := service.CreateCondition(ctx, dto.DataViewStepConditionCreateRequest{
		StepID:   step.ID,
		Field:    "STATUS",
		Operator: "EQ",
		Value:    "A",
	}); err != nil {
		t.Fatalf("criar condição: %v", err)
	}

	if _, err := service.DeleteStep(ctx, step.ID); err != nil {
		t.Fatalf("excluir etapa: %v", err)
	}

	_, total, err := service.ListConditions(ctx, StepChildListParams{StepID: step.ID})
	if err != nil {
		t.Fatalf("listar condições: %v", err)
	}
	if total != 0 {
		t.Fatalf("condições = %d, want 0", total)
	}
}

func TestDeleteDataViewRemoveEtapas(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()
	view := createPipeline(t, service, "Pipeline temporário")

	if _, err := service.CreateStep(ctx, dto.DataViewStepCreateRequest{
		DataViewID: view.ID,
		Name:       "Etapa",
		StepType:   StepTransform,
		InputName:  "origem",
	}); err != nil {
		t.Fatalf("criar etapa: %v", err)
	}

	removed, err := service.Delete(ctx, view.ID)
	if err != nil {
		t.Fatalf("excluir visão: %v", err)
	}
	if !removed {
		t.Fatalf("visão deveria ter sido excluída")
	}

	found, err := service.Get(ctx, view.ID)
	if err != nil {
		t.Fatalf("buscar visão: %v", err)
	}
	if found != nil {
		t.Fatalf("visão deveria ter sumido")
	}

	_, total, err := service.ListSteps(ctx, StepListParams{DataViewID: view.ID})
	if err != nil {
		t.Fatalf("listar etapas: %v", err)
	}
	if total != 0 {
		t.Fatalf("etapas = %d, want 0", total)
	}
}
