package pireqparadiant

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

const selectFields = `
	a.RECNUM,
	RTRIM(a.PCADREQ_COD) AS PCADREQ_COD,
	a.PARCELA,
	ISNULL(RTRIM(a.ADIANT_PES_CODIGO), '') AS ADIANT_PES_CODIGO,
	ISNULL(RTRIM(p.NOME_FANTASIA), '') AS ADIANT_PES_NOME_FANTASIA,
	ISNULL(RTRIM(a.ADIANT_DPR_DOCUM), '') AS ADIANT_DPR_DOCUM,
	ISNULL(a.ADIANT_VALOR_VINCULADO, 0) AS ADIANT_VALOR_VINCULADO,
	ISNULL(a.ADIANT_DESCONTO_VINCULADO, 0) AS ADIANT_DESCONTO_VINCULADO
`

const fromClause = `
	FROM BUSATO_PIREQPAR_ADIANT a
	LEFT JOIN SPESSOAS p ON RTRIM(p.PES_CODIGO) = RTRIM(a.ADIANT_PES_CODIGO)
`

type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) GetAdiantamentoVlrPagto(ctx context.Context, pesCodigo, dprDocum string) (float64, bool, error) {
	db, err := r.db(ctx)
	if err != nil {
		return 0, false, err
	}

	var vlr sql.NullFloat64
	if err := db.GetContext(ctx, &vlr, `
		SELECT VLR_PAGTO
		FROM FPAGREC
		WHERE RTRIM(PES_CODIGO) = RTRIM(@p1)
		  AND RTRIM(DPR_DOCUM) = RTRIM(@p2)
		  AND ST_ADIANTAMENTO = '1'
	`, strings.TrimSpace(pesCodigo), strings.TrimSpace(dprDocum)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, false, nil
		}
		return 0, false, fmt.Errorf("buscar VLR_PAGTO do adiantamento: %w", err)
	}

	if !vlr.Valid {
		return 0, true, nil
	}
	return vlr.Float64, true, nil
}

func (r *Repository) SumVinculadoByAdiantamento(ctx context.Context, pesCodigo, dprDocum string, excludeRecnum *int) (float64, error) {
	db, err := r.db(ctx)
	if err != nil {
		return 0, err
	}

	var sum float64
	if excludeRecnum != nil {
		if err := db.GetContext(ctx, &sum, `
			SELECT ISNULL(SUM(ISNULL(ADIANT_VALOR_VINCULADO, 0)), 0)
			FROM BUSATO_PIREQPAR_ADIANT
			WHERE RTRIM(ADIANT_PES_CODIGO) = RTRIM(@p1)
			  AND RTRIM(ADIANT_DPR_DOCUM) = RTRIM(@p2)
			  AND RECNUM <> @p3
		`, strings.TrimSpace(pesCodigo), strings.TrimSpace(dprDocum), *excludeRecnum); err != nil {
			return 0, fmt.Errorf("somar ADIANT_VALOR_VINCULADO por adiantamento: %w", err)
		}
		return sum, nil
	}

	if err := db.GetContext(ctx, &sum, `
		SELECT ISNULL(SUM(ISNULL(ADIANT_VALOR_VINCULADO, 0)), 0)
		FROM BUSATO_PIREQPAR_ADIANT
		WHERE RTRIM(ADIANT_PES_CODIGO) = RTRIM(@p1)
		  AND RTRIM(ADIANT_DPR_DOCUM) = RTRIM(@p2)
	`, strings.TrimSpace(pesCodigo), strings.TrimSpace(dprDocum)); err != nil {
		return 0, fmt.Errorf("somar ADIANT_VALOR_VINCULADO por adiantamento: %w", err)
	}
	return sum, nil
}

func (r *Repository) GetAdiantamentoDescontoTotal(ctx context.Context, pesCodigo, dprDocum string) (float64, bool, error) {
	db, err := r.db(ctx)
	if err != nil {
		return 0, false, err
	}

	var campo04 sql.NullString
	if err := db.GetContext(ctx, &campo04, `
		SELECT RTRIM(CAMPO04)
		FROM FPAGREC
		WHERE RTRIM(PES_CODIGO) = RTRIM(@p1)
		  AND RTRIM(DPR_DOCUM) = RTRIM(@p2)
		  AND ST_ADIANTAMENTO = '1'
	`, strings.TrimSpace(pesCodigo), strings.TrimSpace(dprDocum)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, false, nil
		}
		return 0, false, fmt.Errorf("buscar desconto total do adiantamento: %w", err)
	}

	descontoTotal, ok := parse.FinancialText(campo04.String)
	if !ok {
		return 0, true, nil
	}
	return descontoTotal, true, nil
}

func (r *Repository) SumDescontoVinculadoByAdiantamento(ctx context.Context, pesCodigo, dprDocum string, excludeRecnum *int) (float64, error) {
	db, err := r.db(ctx)
	if err != nil {
		return 0, err
	}

	var sum float64
	if excludeRecnum != nil {
		if err := db.GetContext(ctx, &sum, `
			SELECT ISNULL(SUM(ISNULL(ADIANT_DESCONTO_VINCULADO, 0)), 0)
			FROM BUSATO_PIREQPAR_ADIANT
			WHERE RTRIM(ADIANT_PES_CODIGO) = RTRIM(@p1)
			  AND RTRIM(ADIANT_DPR_DOCUM) = RTRIM(@p2)
			  AND RECNUM <> @p3
		`, strings.TrimSpace(pesCodigo), strings.TrimSpace(dprDocum), *excludeRecnum); err != nil {
			return 0, fmt.Errorf("somar ADIANT_DESCONTO_VINCULADO por adiantamento: %w", err)
		}
		return sum, nil
	}

	if err := db.GetContext(ctx, &sum, `
		SELECT ISNULL(SUM(ISNULL(ADIANT_DESCONTO_VINCULADO, 0)), 0)
		FROM BUSATO_PIREQPAR_ADIANT
		WHERE RTRIM(ADIANT_PES_CODIGO) = RTRIM(@p1)
		  AND RTRIM(ADIANT_DPR_DOCUM) = RTRIM(@p2)
	`, strings.TrimSpace(pesCodigo), strings.TrimSpace(dprDocum)); err != nil {
		return 0, fmt.Errorf("somar ADIANT_DESCONTO_VINCULADO por adiantamento: %w", err)
	}
	return sum, nil
}

type ListParams struct {
	Page       int
	PageSize   int
	PCadReqCod string
}

func (r *Repository) db(ctx context.Context) (*sqlx.DB, error) {
	return database.FromContext(ctx)
}

func (r *Repository) List(ctx context.Context, params ListParams) ([]dto.PIReqParAdiant, int, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, 0, err
	}

	page := params.Page
	if page < 1 {
		page = 1
	}
	pageSize := params.PageSize
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	pcadreqCod := strings.TrimSpace(params.PCadReqCod)
	if pcadreqCod == "" {
		return []dto.PIReqParAdiant{}, 0, nil
	}

	offset := (page - 1) * pageSize

	var total int
	if err := db.GetContext(ctx, &total, `
		SELECT COUNT(*)
		FROM BUSATO_PIREQPAR_ADIANT
		WHERE RTRIM(PCADREQ_COD) = RTRIM(@p1)
	`, pcadreqCod); err != nil {
		return nil, 0, fmt.Errorf("contar BUSATO_PIREQPAR_ADIANT: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT %s
		%s
		WHERE RTRIM(a.PCADREQ_COD) = RTRIM(@p1)
		ORDER BY a.PARCELA, a.RECNUM
		OFFSET @p2 ROWS FETCH NEXT @p3 ROWS ONLY
	`, selectFields, fromClause)

	var items []dto.PIReqParAdiant
	if err := db.SelectContext(ctx, &items, query, pcadreqCod, offset, pageSize); err != nil {
		return nil, 0, fmt.Errorf("listar BUSATO_PIREQPAR_ADIANT: %w", err)
	}
	if items == nil {
		items = []dto.PIReqParAdiant{}
	}
	return items, total, nil
}

func (r *Repository) Get(ctx context.Context, recnum int) (*dto.PIReqParAdiant, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		SELECT %s
		%s
		WHERE a.RECNUM = @p1
	`, selectFields, fromClause)

	var item dto.PIReqParAdiant
	if err := db.GetContext(ctx, &item, query, recnum); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar BUSATO_PIREQPAR_ADIANT: %w", err)
	}
	return &item, nil
}

func (r *Repository) GetParcelaValor(ctx context.Context, pcadreqCod string, parcela int) (float64, bool, error) {
	db, err := r.db(ctx)
	if err != nil {
		return 0, false, err
	}

	var valor sql.NullFloat64
	if err := db.GetContext(ctx, &valor, `
		SELECT VALOR
		FROM PIREQPAR
		WHERE RTRIM(PCADREQ_COD) = RTRIM(@p1) AND PARCELA = @p2
	`, pcadreqCod, parcela); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, false, nil
		}
		return 0, false, fmt.Errorf("buscar valor da parcela: %w", err)
	}

	if !valor.Valid {
		return 0, true, nil
	}

	return valor.Float64, true, nil
}

func (r *Repository) ParcelaExists(ctx context.Context, pcadreqCod string, parcela int) (bool, error) {
	db, err := r.db(ctx)
	if err != nil {
		return false, err
	}

	var exists int
	if err := db.GetContext(ctx, &exists, `
		SELECT 1
		FROM PIREQPAR
		WHERE RTRIM(PCADREQ_COD) = RTRIM(@p1) AND PARCELA = @p2
	`, pcadreqCod, parcela); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("verificar parcela: %w", err)
	}
	return exists == 1, nil
}

func (r *Repository) Create(ctx context.Context, req dto.PIReqParAdiantCreateRequest) (*dto.PIReqParAdiant, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, err
	}

	pcadreqCod := strings.TrimSpace(req.PCadReqCod)
	adiantPesCodigo := strings.TrimSpace(req.AdiantPesCodigo)
	adiantDprDocum := strings.TrimSpace(req.AdiantDprDocum)

	query := fmt.Sprintf(`
		INSERT INTO BUSATO_PIREQPAR_ADIANT (
			PCADREQ_COD, PARCELA, ADIANT_PES_CODIGO, ADIANT_DPR_DOCUM, ADIANT_VALOR_VINCULADO, ADIANT_DESCONTO_VINCULADO
		)
		OUTPUT
			INSERTED.RECNUM,
			RTRIM(INSERTED.PCADREQ_COD) AS PCADREQ_COD,
			INSERTED.PARCELA,
			ISNULL(RTRIM(INSERTED.ADIANT_PES_CODIGO), '') AS ADIANT_PES_CODIGO,
			ISNULL(RTRIM(INSERTED.ADIANT_DPR_DOCUM), '') AS ADIANT_DPR_DOCUM,
			ISNULL(INSERTED.ADIANT_VALOR_VINCULADO, 0) AS ADIANT_VALOR_VINCULADO,
			ISNULL(INSERTED.ADIANT_DESCONTO_VINCULADO, 0) AS ADIANT_DESCONTO_VINCULADO
		VALUES (@p1, @p2, NULLIF(@p3, ''), NULLIF(@p4, ''), @p5, @p6)
	`)

	var inserted dto.PIReqParAdiant
	if err := db.GetContext(ctx, &inserted, query, pcadreqCod, req.Parcela, adiantPesCodigo, adiantDprDocum, req.AdiantValorVinculado, req.AdiantDescontoVinculado); err != nil {
		return nil, fmt.Errorf("criar BUSATO_PIREQPAR_ADIANT: %w", err)
	}

	item, err := r.Get(ctx, inserted.Recnum)
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (r *Repository) Update(ctx context.Context, recnum int, req dto.PIReqParAdiantUpdateRequest) (bool, error) {
	db, err := r.db(ctx)
	if err != nil {
		return false, err
	}

	adiantPesCodigo := strings.TrimSpace(req.AdiantPesCodigo)
	adiantDprDocum := strings.TrimSpace(req.AdiantDprDocum)

	result, err := db.ExecContext(ctx, `
		UPDATE BUSATO_PIREQPAR_ADIANT
		SET PARCELA = @p1,
			ADIANT_PES_CODIGO = NULLIF(@p2, ''),
			ADIANT_DPR_DOCUM = NULLIF(@p3, ''),
			ADIANT_VALOR_VINCULADO = @p4,
			ADIANT_DESCONTO_VINCULADO = @p5
		WHERE RECNUM = @p6
	`, req.Parcela, adiantPesCodigo, adiantDprDocum, req.AdiantValorVinculado, req.AdiantDescontoVinculado, recnum)
	if err != nil {
		return false, fmt.Errorf("atualizar BUSATO_PIREQPAR_ADIANT: %w", err)
	}

	rows, _ := result.RowsAffected()
	return rows > 0, nil
}

func (r *Repository) Delete(ctx context.Context, recnum int) (bool, error) {
	db, err := r.db(ctx)
	if err != nil {
		return false, err
	}

	result, err := db.ExecContext(ctx, `
		DELETE FROM BUSATO_PIREQPAR_ADIANT
		WHERE RECNUM = @p1
	`, recnum)
	if err != nil {
		return false, fmt.Errorf("excluir BUSATO_PIREQPAR_ADIANT: %w", err)
	}

	rows, _ := result.RowsAffected()
	return rows > 0, nil
}
