package dashboards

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
CREATE TABLE z_dashboard (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	description TEXT,
	enabled INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE z_widget (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	dashboard_id INTEGER NOT NULL,
	card_id INTEGER NOT NULL,
	title TEXT,
	ordinal INTEGER NOT NULL DEFAULT 1,
	col INTEGER NOT NULL DEFAULT 0,
	row INTEGER NOT NULL DEFAULT 0,
	col_span INTEGER NOT NULL DEFAULT 1,
	row_span INTEGER NOT NULL DEFAULT 1,
	enabled INTEGER NOT NULL DEFAULT 1,
	FOREIGN KEY (dashboard_id) REFERENCES z_dashboard(id) ON DELETE CASCADE
);
INSERT INTO z_dataview (id, name, type) VALUES (1, 'Pessoas', 'PIPELINE');
INSERT INTO z_card (id, name, description, type, dataview_id)
VALUES (1, 'Métrica', 'Total', 'METRIC', 1);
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

func TestCreateDashboardEWidget(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	board, err := svc.Create(ctx, dto.DashboardBoardCreateRequest{Name: "  Operacional  "})
	if err != nil {
		t.Fatalf("criar dashboard: %v", err)
	}
	if board.Name != "Operacional" || !board.Enabled {
		t.Fatalf("dashboard: %+v", board)
	}

	widget, err := svc.CreateWidget(ctx, dto.WidgetCreateRequest{
		DashboardID: board.ID,
		CardID:      1,
		Title:       "Pessoas",
	})
	if err != nil {
		t.Fatalf("criar widget: %v", err)
	}
	if widget.Ordinal != 1 || widget.ColSpan != 1 || widget.Title != "Pessoas" {
		t.Fatalf("widget: %+v", widget)
	}

	items, total, err := svc.ListWidgets(ctx, WidgetListParams{DashboardID: board.ID})
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("listar widgets: total=%d err=%v", total, err)
	}
}

func TestGetViewIncluiCardEVisao(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	board, err := svc.Create(ctx, dto.DashboardBoardCreateRequest{
		Name: "Operacional", Description: "Painel do dia",
	})
	if err != nil {
		t.Fatalf("criar dashboard: %v", err)
	}
	if _, err := svc.CreateWidget(ctx, dto.WidgetCreateRequest{
		DashboardID: board.ID, CardID: 1, Col: 0, Row: 0, ColSpan: 4, RowSpan: 2,
	}); err != nil {
		t.Fatalf("criar widget: %v", err)
	}

	view, err := svc.GetView(ctx, board.ID)
	if err != nil {
		t.Fatalf("get view: %v", err)
	}
	if view == nil || view.Name != "Operacional" || len(view.Widgets) != 1 {
		t.Fatalf("view inesperada: %+v", view)
	}
	w := view.Widgets[0]
	if w.Title != "Métrica" || w.CardType != "METRIC" || w.DataViewName != "Pessoas" || w.ColSpan != 4 {
		t.Fatalf("widget da view: %+v", w)
	}

	// Dashboard inativo some da exibição.
	disabled := false
	if _, err := svc.Update(ctx, board.ID, dto.DashboardBoardUpdateRequest{
		Name: board.Name, Enabled: &disabled,
	}); err != nil {
		t.Fatalf("desativar: %v", err)
	}
	hidden, err := svc.GetView(ctx, board.ID)
	if err != nil {
		t.Fatalf("get view inativo: %v", err)
	}
	if hidden != nil {
		t.Fatalf("dashboard inativo não deveria aparecer")
	}
}

func TestCreateWidgetValidacoes(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	board, err := svc.Create(ctx, dto.DashboardBoardCreateRequest{Name: "Painel"})
	if err != nil {
		t.Fatalf("criar dashboard: %v", err)
	}

	cases := []struct {
		name string
		req  dto.WidgetCreateRequest
		want error
	}{
		{"dashboard inexistente", dto.WidgetCreateRequest{DashboardID: 99, CardID: 1}, ErrDashboardInexistente},
		{"card inexistente", dto.WidgetCreateRequest{DashboardID: board.ID, CardID: 99}, ErrCardInexistente},
		{"posição negativa", dto.WidgetCreateRequest{DashboardID: board.ID, CardID: 1, Col: -1}, ErrPosicaoInvalida},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.CreateWidget(ctx, tc.req); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}
