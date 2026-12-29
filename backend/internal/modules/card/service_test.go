package card

import (
	"context"
	"errors"
	"testing"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

const testSchema = `
CREATE TABLE z_dataview (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	type TEXT NOT NULL
);
CREATE TABLE z_card (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	description TEXT,
	type TEXT NOT NULL,
	dataview_id INTEGER,
	chart_kind TEXT,
	chart_aggregation TEXT,
	category_field TEXT,
	value_field TEXT,
	value_fields TEXT,
	enabled INTEGER NOT NULL DEFAULT 1
);
INSERT INTO z_dataview (id, name, type) VALUES (1, 'Pessoas', 'PIPELINE');
`

func newTestService(t *testing.T) *Service {
	t.Helper()
	db, err := sqlx.Connect("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("conectar: %v", err)
	}
	if _, err := db.Exec(testSchema); err != nil {
		t.Fatalf("schema: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewService(NewRepository(db))
}

func intPtr(v int) *int { return &v }

func TestCreateCard(t *testing.T) {
	svc := newTestService(t)
	created, err := svc.Create(context.Background(), dto.CardCreateRequest{
		Name: "  Total pessoas  ", Type: "metric", DataViewID: intPtr(1),
	})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if created.Name != "Total pessoas" || created.Type != TypeMetric || !created.Enabled {
		t.Fatalf("card inesperado: %+v", created)
	}
}

func TestCreateCardGrafico(t *testing.T) {
	svc := newTestService(t)
	created, err := svc.Create(context.Background(), dto.CardCreateRequest{
		Name: "Por status", Type: TypeChart, DataViewID: intPtr(1),
		CategoryField: "STATUS", ValueField: "TOTAL",
	})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if created.ChartKind != ChartBar || created.ChartAggregation != AggSum ||
		created.CategoryField != "STATUS" || created.ValueField != "TOTAL" ||
		len(created.ValueFields) != 1 || created.ValueFields[0] != "TOTAL" {
		t.Fatalf("gráfico inesperado: %+v", created)
	}

	multi, err := svc.Create(context.Background(), dto.CardCreateRequest{
		Name: "Séries", Type: TypeChart, DataViewID: intPtr(1), ChartKind: ChartBarStacked,
		CategoryField: "STATUS", ValueFields: []string{"TOTAL", "QTDE", "TOTAL"},
	})
	if err != nil {
		t.Fatalf("criar multi: %v", err)
	}
	if multi.ChartKind != ChartBarStacked || len(multi.ValueFields) != 2 {
		t.Fatalf("séries inesperadas: %+v", multi)
	}

	counted, err := svc.Create(context.Background(), dto.CardCreateRequest{
		Name: "Contagem", Type: TypeChart, DataViewID: intPtr(1),
		ChartAggregation: AggCount, CategoryField: "STATUS",
	})
	if err != nil {
		t.Fatalf("criar contagem: %v", err)
	}
	if counted.ChartAggregation != AggCount {
		t.Fatalf("agregação = %q, want COUNT", counted.ChartAggregation)
	}

	metric, err := svc.Create(context.Background(), dto.CardCreateRequest{
		Name: "Métrica", Type: TypeMetric, ChartKind: ChartPie, ChartAggregation: AggAvg,
		CategoryField: "X", ValueFields: []string{"Y"},
	})
	if err != nil {
		t.Fatalf("criar métrica: %v", err)
	}
	if metric.ChartKind != "" || metric.ChartAggregation != "" || metric.CategoryField != "" ||
		metric.ValueField != "" || len(metric.ValueFields) != 0 {
		t.Fatalf("métrica não deve guardar config de gráfico: %+v", metric)
	}
}

func TestCreateCardValidacoes(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	cases := []struct {
		name string
		req  dto.CardCreateRequest
		want error
	}{
		{"nome vazio", dto.CardCreateRequest{Name: " ", Type: TypeMetric}, ErrNomeObrigatorio},
		{"tipo inválido", dto.CardCreateRequest{Name: "X", Type: "MAP"}, ErrTipoInvalido},
		{"visão inexistente", dto.CardCreateRequest{Name: "X", Type: TypeMetric, DataViewID: intPtr(99)}, ErrVisaoInexistente},
		{"gráfico inválido", dto.CardCreateRequest{Name: "X", Type: TypeChart, ChartKind: "AREA"}, ErrGraficoInvalido},
		{"agregação inválida", dto.CardCreateRequest{Name: "X", Type: TypeChart, ChartAggregation: "MEDIAN"}, ErrAgregacaoInvalida},
		{"séries demais", dto.CardCreateRequest{
			Name: "X", Type: TypeChart,
			ValueFields: []string{"a", "b", "c", "d", "e", "f", "g", "h", "i"},
		}, ErrSeriesDemais},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.Create(ctx, tc.req); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}
