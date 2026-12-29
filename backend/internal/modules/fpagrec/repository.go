package fpagrec

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/database"
	"github.com/busato/hub/backend/internal/dto"
	"github.com/busato/hub/backend/internal/parse"
	"github.com/jmoiron/sqlx"
)

const adiantamentoSelectFields = `
	RTRIM(PES_CODIGO) AS PES_CODIGO,
	RTRIM(DPR_DOCUM) AS DPR_DOCUM,
	DT_EMISSAO,
	DT_PAGTO,
	RTRIM(HISTORICO) AS HISTORICO,
	VALOR,
	VLR_PAGTO,
	RTRIM(CAMPO04) AS CAMPO04
`

const adiantamentoBaseWhere = `
	WHERE ST_ADIANTAMENTO = '1'
	  AND RTRIM(PES_CODIGO) = RTRIM(@p1)
`

type adiantamentoRow struct {
	PesCodigo string          `db:"PES_CODIGO"`
	DprDocum  string          `db:"DPR_DOCUM"`
	DtEmissao sql.NullTime    `db:"DT_EMISSAO"`
	DtPagto   sql.NullTime    `db:"DT_PAGTO"`
	Historico string          `db:"HISTORICO"`
	Valor     sql.NullFloat64 `db:"VALOR"`
	VlrPagto  sql.NullFloat64 `db:"VLR_PAGTO"`
	Campo04   sql.NullString  `db:"CAMPO04"`
}

func mapAdiantamentoRow(row adiantamentoRow) dto.FPagRecAdiantamento {
	item := dto.FPagRecAdiantamento{
		PesCodigo:     row.PesCodigo,
		DprDocum:      row.DprDocum,
		Historico:     row.Historico,
		DescontoTotal: parse.FinancialTextPtr(row.Campo04.String),
	}
	if row.DtEmissao.Valid {
		item.DtEmissao = &row.DtEmissao.Time
	}
	if row.DtPagto.Valid {
		item.DtPagto = &row.DtPagto.Time
	}
	if row.Valor.Valid {
		value := row.Valor.Float64
		item.Valor = &value
	}
	if row.VlrPagto.Valid {
		value := row.VlrPagto.Float64
		item.VlrPagto = &value
	}
	return item
}

func (r *Repository) selectAdiantamentoRows(ctx context.Context, db *sqlx.DB, query string, args ...any) ([]dto.FPagRecAdiantamento, error) {
	var rows []adiantamentoRow
	if err := db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}

	items := make([]dto.FPagRecAdiantamento, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapAdiantamentoRow(row))
	}
	return items, nil
}

type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) db(ctx context.Context) (*sqlx.DB, error) {
	return database.FromContext(ctx)
}

func (r *Repository) ListAdiantamentos(
	ctx context.Context,
	pesCodigo string,
	page, pageSize int,
	term string,
) ([]dto.FPagRecAdiantamento, int, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, 0, err
	}

	pesCodigo = strings.TrimSpace(pesCodigo)
	if pesCodigo == "" {
		return []dto.FPagRecAdiantamento{}, 0, nil
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize

	term = strings.TrimSpace(term)
	var total int
	var items []dto.FPagRecAdiantamento

	if term == "" {
		countQuery := "SELECT COUNT(*) FROM FPAGREC " + adiantamentoBaseWhere
		if err := db.GetContext(ctx, &total, countQuery, pesCodigo); err != nil {
			return nil, 0, fmt.Errorf("contar adiantamentos FPAGREC: %w", err)
		}

		query := fmt.Sprintf(`
			SELECT %s
			FROM FPAGREC
			%s
			ORDER BY DPR_DOCUM
			OFFSET @p2 ROWS FETCH NEXT @p3 ROWS ONLY
		`, adiantamentoSelectFields, adiantamentoBaseWhere)
		items, err = r.selectAdiantamentoRows(ctx, db, query, pesCodigo, offset, pageSize)
		if err != nil {
			return nil, 0, fmt.Errorf("listar adiantamentos FPAGREC: %w", err)
		}
	} else {
		searchClause := `
		  AND (
		    RTRIM(DPR_DOCUM) LIKE @p2
		    OR RTRIM(HISTORICO) LIKE '%' + @p3 + '%'
		  )
		`
		countQuery := "SELECT COUNT(*) FROM FPAGREC " + adiantamentoBaseWhere + searchClause
		if err := db.GetContext(ctx, &total, countQuery, pesCodigo, term+"%", term); err != nil {
			return nil, 0, fmt.Errorf("contar adiantamentos FPAGREC: %w", err)
		}

		query := fmt.Sprintf(`
			SELECT %s
			FROM FPAGREC
			%s
			%s
			ORDER BY DPR_DOCUM
			OFFSET @p4 ROWS FETCH NEXT @p5 ROWS ONLY
		`, adiantamentoSelectFields, adiantamentoBaseWhere, searchClause)
		items, err = r.selectAdiantamentoRows(ctx, db, query, pesCodigo, term+"%", term, offset, pageSize)
		if err != nil {
			return nil, 0, fmt.Errorf("listar adiantamentos FPAGREC: %w", err)
		}
	}

	if items == nil {
		items = []dto.FPagRecAdiantamento{}
	}
	return items, total, nil
}

func (r *Repository) GetAdiantamento(ctx context.Context, pesCodigo, dprDocum string) (*dto.FPagRecAdiantamento, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, err
	}

	pesCodigo = strings.TrimSpace(pesCodigo)
	dprDocum = strings.TrimSpace(dprDocum)
	if pesCodigo == "" || dprDocum == "" {
		return nil, nil
	}

	query := fmt.Sprintf(`
		SELECT %s
		FROM FPAGREC
		%s
		  AND RTRIM(DPR_DOCUM) = RTRIM(@p2)
	`, adiantamentoSelectFields, adiantamentoBaseWhere)

	var row adiantamentoRow
	if err := db.GetContext(ctx, &row, query, pesCodigo, dprDocum); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar adiantamento FPAGREC: %w", err)
	}
	item := mapAdiantamentoRow(row)
	return &item, nil
}

func (r *Repository) AdiantamentoExists(ctx context.Context, pesCodigo, dprDocum string) (bool, error) {
	item, err := r.GetAdiantamento(ctx, pesCodigo, dprDocum)
	if err != nil {
		return false, err
	}
	return item != nil, nil
}
