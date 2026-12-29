package dataview

import (
	"context"
	"errors"
	"testing"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/busato/hub/backend/internal/modules/scripts"
)

type mockScripts struct {
	byID map[int]*dto.Script
}

func (m *mockScripts) Get(_ context.Context, id int) (*dto.Script, error) {
	return m.byID[id], nil
}

type mockQueries struct {
	calls []dto.SQLQueryRequest
	bySQL map[string]*dto.SQLQueryResult
	err   error
}

func (m *mockQueries) Execute(_ context.Context, req dto.SQLQueryRequest) (*dto.SQLQueryResult, error) {
	m.calls = append(m.calls, req)
	if m.err != nil {
		return nil, m.err
	}
	if result, ok := m.bySQL[req.SQL]; ok {
		return result, nil
	}
	// Chave alternativa por datasource+trecho para EXTRACT gerado.
	for sql, result := range m.bySQL {
		if sql == req.SQL {
			return result, nil
		}
	}
	return &dto.SQLQueryResult{
		Columns:     []string{"col"},
		Rows:        [][]any{{1}},
		RowCount:    1,
		IsResultSet: true,
	}, nil
}

func TestExecuteRecusaTipoNaoSuportado(t *testing.T) {
	service := newTestService(t)
	view, err := service.Create(context.Background(), dto.DataViewCreateRequest{
		Name:     "REST",
		Type:     TypeREST,
		Endpoint: "https://exemplo.com",
	})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	_, err = service.Execute(context.Background(), view.ID, 10)
	if !errors.Is(err, ErrExecucaoNaoSuportada) {
		t.Fatalf("err = %v, want %v", err, ErrExecucaoNaoSuportada)
	}
}

func TestExecutePipelineUnion(t *testing.T) {
	base := newTestService(t)
	scriptsSvc := &mockScripts{byID: map[int]*dto.Script{
		1: {ID: 1, Type: scripts.TypeSQL, ScriptText: "SELECT A"},
		2: {ID: 2, Type: scripts.TypeSQL, ScriptText: "SELECT B"},
	}}
	queries := &mockQueries{bySQL: map[string]*dto.SQLQueryResult{
		"SELECT A": {
			Columns:     []string{"codigo", "nome"},
			Rows:        [][]any{{"1", "Ana"}, {"2", "Bruno"}},
			RowCount:    2,
			IsResultSet: true,
		},
		"SELECT B": {
			Columns:     []string{"codigo", "nome"},
			Rows:        [][]any{{"3", "Cia"}},
			RowCount:    1,
			IsResultSet: true,
		},
	}}
	service := &Service{repo: base.repo, scripts: scriptsSvc, queries: queries}

	if _, err := base.repo.db.Exec(`INSERT INTO z_scripts (id, code, description, script_text) VALUES (2, 'S2', 'Script 2', 'SELECT B')`); err != nil {
		t.Fatalf("inserir script 2: %v", err)
	}

	view := createPipeline(t, service, "Pessoas união")
	ds := 1
	scriptA, scriptB := 1, 2

	if _, err := service.CreateStep(context.Background(), dto.DataViewStepCreateRequest{
		DataViewID: view.ID, Name: "Físicas", StepType: StepSQL,
		DatasourceID: &ds, ScriptID: &scriptA, OutputName: "fisicas",
	}); err != nil {
		t.Fatalf("etapa 1: %v", err)
	}
	if _, err := service.CreateStep(context.Background(), dto.DataViewStepCreateRequest{
		DataViewID: view.ID, Name: "Jurídicas", StepType: StepSQL,
		DatasourceID: &ds, ScriptID: &scriptB, OutputName: "juridicas",
	}); err != nil {
		t.Fatalf("etapa 2: %v", err)
	}
	if _, err := service.CreateStep(context.Background(), dto.DataViewStepCreateRequest{
		DataViewID: view.ID, Name: "Unir", StepType: StepUnion,
		InputName: "fisicas", RightInput: "juridicas", UnionMode: UnionAll, OutputName: "pessoas",
	}); err != nil {
		t.Fatalf("etapa 3: %v", err)
	}

	result, err := service.Execute(context.Background(), view.ID, 50)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if result.RowCount != 3 {
		t.Fatalf("row_count = %d, want 3", result.RowCount)
	}
	if len(result.Columns) != 2 || result.Columns[0] != "codigo" {
		t.Fatalf("columns = %#v", result.Columns)
	}
}

func TestExecutePipelineFilterJoinTransform(t *testing.T) {
	base := newTestService(t)
	scriptsSvc := &mockScripts{byID: map[int]*dto.Script{
		1: {ID: 1, Type: scripts.TypeSQL, ScriptText: "SELECT ITENS"},
	}}
	extractSQL := "SELECT [PCADREQ_COD], [STATUS], [TOTAL] FROM [PCADREQ] WHERE [DT_EMISSAO] >= DATEADD(DAY, -30, CAST(GETDATE() AS date))"
	queries := &mockQueries{bySQL: map[string]*dto.SQLQueryResult{
		extractSQL: {
			Columns: []string{"PCADREQ_COD", "STATUS", "TOTAL"},
			Rows: [][]any{
				{"R1", "A", 10},
				{"R2", "C", 20},
				{"R3", "P", 30},
			},
			RowCount:    3,
			IsResultSet: true,
		},
		"SELECT ITENS": {
			Columns: []string{"PCADREQ_COD", "SPRODUTO_COD", "QTDE", "QTDE_RECEBIDA", "VALOR"},
			Rows: [][]any{
				{"R1", "P1", 10.0, 2.0, 5.0},
				{"R3", "P2", 4.0, 4.0, 7.0},
			},
			RowCount:    2,
			IsResultSet: true,
		},
	}}
	service := &Service{repo: base.repo, scripts: scriptsSvc, queries: queries}
	ctx := context.Background()
	view := createPipeline(t, service, "Requisições")

	ds, lookback, scriptID := 1, 30, 1
	extract, err := service.CreateStep(ctx, dto.DataViewStepCreateRequest{
		DataViewID: view.ID, Name: "Extrair", StepType: StepExtract,
		DatasourceID: &ds, TableName: "PCADREQ", IncrementalColumn: "DT_EMISSAO",
		LookbackDays: &lookback, OutputName: "requisicoes",
	})
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	for _, source := range []string{"PCADREQ_COD", "STATUS", "TOTAL"} {
		if _, err := service.CreateField(ctx, dto.DataViewStepFieldCreateRequest{
			StepID: extract.ID, SourceField: source,
		}); err != nil {
			t.Fatalf("campo extract: %v", err)
		}
	}

	if _, err := service.CreateStep(ctx, dto.DataViewStepCreateRequest{
		DataViewID: view.ID, Name: "Itens", StepType: StepSQL,
		DatasourceID: &ds, ScriptID: &scriptID, OutputName: "itens",
	}); err != nil {
		t.Fatalf("sql: %v", err)
	}

	join, err := service.CreateStep(ctx, dto.DataViewStepCreateRequest{
		DataViewID: view.ID, Name: "Juntar", StepType: StepJoin,
		InputName: "requisicoes", RightInput: "itens", JoinKind: JoinInner, OutputName: "juntas",
	})
	if err != nil {
		t.Fatalf("join: %v", err)
	}
	if _, err := service.CreateCondition(ctx, dto.DataViewStepConditionCreateRequest{
		StepID: join.ID, Field: "PCADREQ_COD", Operator: "EQ", ValueKind: ValueField, Value: "PCADREQ_COD",
	}); err != nil {
		t.Fatalf("cond join: %v", err)
	}

	filter, err := service.CreateStep(ctx, dto.DataViewStepCreateRequest{
		DataViewID: view.ID, Name: "Filtrar", StepType: StepFilter,
		InputName: "juntas", MatchMode: MatchAll, OutputName: "abertas",
	})
	if err != nil {
		t.Fatalf("filter: %v", err)
	}
	if _, err := service.CreateCondition(ctx, dto.DataViewStepConditionCreateRequest{
		StepID: filter.ID, Field: "STATUS", Operator: "IN", ValueKind: ValueLiteral, Value: "A,P",
	}); err != nil {
		t.Fatalf("cond status: %v", err)
	}
	if _, err := service.CreateCondition(ctx, dto.DataViewStepConditionCreateRequest{
		StepID: filter.ID, Field: "QTDE_RECEBIDA", Operator: "LT", ValueKind: ValueField, Value: "QTDE",
	}); err != nil {
		t.Fatalf("cond qtde: %v", err)
	}

	transform, err := service.CreateStep(ctx, dto.DataViewStepCreateRequest{
		DataViewID: view.ID, Name: "Transformar", StepType: StepTransform,
		InputName: "abertas", OutputName: "final",
	})
	if err != nil {
		t.Fatalf("transform: %v", err)
	}
	for _, field := range []dto.DataViewStepFieldCreateRequest{
		{StepID: transform.ID, SourceField: "PCADREQ_COD", TargetField: "requisicao"},
		{StepID: transform.ID, SourceField: "SPRODUTO_COD", TargetField: "produto"},
		{StepID: transform.ID, TargetField: "qtde_pendente", Expression: "QTDE - QTDE_RECEBIDA", DataType: "DECIMAL"},
		{StepID: transform.ID, TargetField: "valor_pendente", Expression: "(QTDE - QTDE_RECEBIDA) * VALOR", DataType: "DECIMAL"},
	} {
		if _, err := service.CreateField(ctx, field); err != nil {
			t.Fatalf("campo transform: %v", err)
		}
	}

	// LOAD deve ser ignorado na execução de exibição.
	if _, err := service.CreateStep(ctx, dto.DataViewStepCreateRequest{
		DataViewID: view.ID, Name: "Gravar", StepType: StepLoad,
		DatasourceID: &ds, TableName: "STAGING", InputName: "final", LoadMode: LoadUpsert,
	}); err != nil {
		t.Fatalf("load: %v", err)
	}

	result, err := service.Execute(ctx, view.ID, 50)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if result.RowCount != 1 {
		t.Fatalf("row_count = %d, want 1 (só R1/P1 sobra)", result.RowCount)
	}
	if got := result.Rows[0][0]; got != "R1" {
		t.Fatalf("requisicao = %#v", got)
	}
	if got := result.Rows[0][2]; got != 8.0 {
		t.Fatalf("qtde_pendente = %#v, want 8", got)
	}
	if got := result.Rows[0][3]; got != 40.0 {
		t.Fatalf("valor_pendente = %#v, want 40", got)
	}
}

func TestBuildExtractSQL(t *testing.T) {
	lookback := 7
	sql, err := buildExtractSQL(dto.DataViewStep{
		TableName:         "PCADREQ",
		IncrementalColumn: "DT_EMISSAO",
		LookbackDays:      &lookback,
	}, []dto.DataViewStepField{
		{SourceField: "PCADREQ_COD"},
		{SourceField: "STATUS", TargetField: "situacao"},
	})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	want := "SELECT [PCADREQ_COD], [STATUS] AS [situacao] FROM [PCADREQ] WHERE [DT_EMISSAO] >= DATEADD(DAY, -7, CAST(GETDATE() AS date))"
	if sql != want {
		t.Fatalf("sql =\n%s\nwant\n%s", sql, want)
	}
}

func TestEvalExpression(t *testing.T) {
	got, err := evalExpression("(QTDE - QTDE_RECEBIDA) * VALOR", map[string]any{
		"qtde": 10.0, "qtde_recebida": 2.0, "valor": 5.0,
	})
	if err != nil {
		t.Fatalf("eval: %v", err)
	}
	if got != 40.0 {
		t.Fatalf("got %v, want 40", got)
	}
}
