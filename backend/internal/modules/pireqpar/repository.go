package pireqpar

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/busato/hub/backend/internal/database"
	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
)

const selectFields = `
	RTRIM(PCADREQ_COD) AS PCADREQ_COD,
	PARCELA,
	DT_VENCTO,
	VALOR,
	VALOR_VINCULADO,
	RTRIM(DOCUMENTO) AS DOCUMENTO
`

type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

type ListParams struct {
	Page          int
	PageSize      int
	PCadReqCod    string
	SkipCount     bool
	AfterParcela  int
	BeforeParcela int
	LastPage      bool
}

func isSingleRecordNavigation(pcadreqCod string, page, pageSize int, afterParcela, beforeParcela int, lastPage bool) bool {
	return pcadreqCod != "" && pageSize == 1 &&
		(lastPage || afterParcela > 0 || beforeParcela > 0 || page == 1)
}

func (r *Repository) db(ctx context.Context) (*sqlx.DB, error) {
	return database.FromContext(ctx)
}

func (r *Repository) List(ctx context.Context, params ListParams) ([]dto.PIReqPar, int, error) {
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
	pcadreqCod := params.PCadReqCod

	if isSingleRecordNavigation(pcadreqCod, page, pageSize, params.AfterParcela, params.BeforeParcela, params.LastPage) {
		items, err := r.selectNeighborPage(ctx, pcadreqCod, params.AfterParcela, params.BeforeParcela, params.LastPage)
		if err != nil {
			return nil, 0, err
		}
		if items == nil {
			items = []dto.PIReqPar{}
		}
		return items, 0, nil
	}

	offset := (page - 1) * pageSize

	var total int
	var items []dto.PIReqPar

	if pcadreqCod != "" {
		if !params.SkipCount {
			if err := db.GetContext(ctx, &total,
				"SELECT COUNT(*) FROM PIREQPAR WHERE RTRIM(PCADREQ_COD) = RTRIM(@p1)", pcadreqCod); err != nil {
				return nil, 0, fmt.Errorf("contar PIREQPAR: %w", err)
			}
		}
		query := fmt.Sprintf(
			"SELECT %s FROM PIREQPAR WHERE RTRIM(PCADREQ_COD) = RTRIM(@p1) ORDER BY PARCELA OFFSET @p2 ROWS FETCH NEXT @p3 ROWS ONLY",
			selectFields,
		)
		if err := db.SelectContext(ctx, &items, query, pcadreqCod, offset, pageSize); err != nil {
			return nil, 0, fmt.Errorf("listar PIREQPAR: %w", err)
		}
	} else {
		if !params.SkipCount {
			if err := db.GetContext(ctx, &total, "SELECT COUNT(*) FROM PIREQPAR"); err != nil {
				return nil, 0, fmt.Errorf("contar PIREQPAR: %w", err)
			}
		}
		query := fmt.Sprintf(
			"SELECT %s FROM PIREQPAR ORDER BY PCADREQ_COD, PARCELA OFFSET @p1 ROWS FETCH NEXT @p2 ROWS ONLY",
			selectFields,
		)
		if err := db.SelectContext(ctx, &items, query, offset, pageSize); err != nil {
			return nil, 0, fmt.Errorf("listar PIREQPAR: %w", err)
		}
	}

	if items == nil {
		items = []dto.PIReqPar{}
	}
	return items, total, nil
}

func (r *Repository) selectNeighborPage(
	ctx context.Context,
	pcadreqCod string,
	afterParcela, beforeParcela int,
	lastPage bool,
) ([]dto.PIReqPar, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, err
	}

	var items []dto.PIReqPar

	switch {
	case lastPage:
		query := fmt.Sprintf(`
			SELECT %s FROM PIREQPAR
			WHERE RTRIM(PCADREQ_COD) = RTRIM(@p1)
			ORDER BY PARCELA DESC
			OFFSET 0 ROWS FETCH NEXT 1 ROWS ONLY`, selectFields)
		if err := db.SelectContext(ctx, &items, query, pcadreqCod); err != nil {
			return nil, fmt.Errorf("vizinho PIREQPAR (último): %w", err)
		}
		return items, nil

	case afterParcela > 0:
		query := fmt.Sprintf(`
			SELECT %s FROM PIREQPAR
			WHERE RTRIM(PCADREQ_COD) = RTRIM(@p1) AND PARCELA > @p2
			ORDER BY PARCELA ASC
			OFFSET 0 ROWS FETCH NEXT 1 ROWS ONLY`, selectFields)
		if err := db.SelectContext(ctx, &items, query, pcadreqCod, afterParcela); err != nil {
			return nil, fmt.Errorf("vizinho PIREQPAR (próximo): %w", err)
		}
		return items, nil

	case beforeParcela > 0:
		query := fmt.Sprintf(`
			SELECT %s FROM PIREQPAR
			WHERE RTRIM(PCADREQ_COD) = RTRIM(@p1) AND PARCELA < @p2
			ORDER BY PARCELA DESC
			OFFSET 0 ROWS FETCH NEXT 1 ROWS ONLY`, selectFields)
		if err := db.SelectContext(ctx, &items, query, pcadreqCod, beforeParcela); err != nil {
			return nil, fmt.Errorf("vizinho PIREQPAR (anterior): %w", err)
		}
		return items, nil

	default:
		query := fmt.Sprintf(`
			SELECT %s FROM PIREQPAR
			WHERE RTRIM(PCADREQ_COD) = RTRIM(@p1)
			ORDER BY PARCELA ASC
			OFFSET 0 ROWS FETCH NEXT 1 ROWS ONLY`, selectFields)
		if err := db.SelectContext(ctx, &items, query, pcadreqCod); err != nil {
			return nil, fmt.Errorf("vizinho PIREQPAR (primeiro): %w", err)
		}
		return items, nil
	}
}

func (r *Repository) Get(ctx context.Context, cod string, parcela int) (*dto.PIReqPar, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf("SELECT %s FROM PIREQPAR WHERE PCADREQ_COD = @p1 AND PARCELA = @p2", selectFields)
	var item dto.PIReqPar
	if err := db.GetContext(ctx, &item, query, cod, parcela); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar PIREQPAR: %w", err)
	}
	return &item, nil
}

func (r *Repository) Create(ctx context.Context, req dto.PIReqParCreateRequest) error {
	db, err := r.db(ctx)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO PIREQPAR (PCADREQ_COD, PARCELA, DT_VENCTO, VALOR, DOCUMENTO)
		VALUES (@p1, @p2, @p3, @p4, @p5)
	`
	_, err = db.ExecContext(ctx, query, req.PCadReqCod, req.Parcela, req.DtVencto, req.Valor, req.Documento)
	if err != nil {
		return fmt.Errorf("inserir PIREQPAR: %w", err)
	}
	return nil
}

func (r *Repository) Update(ctx context.Context, cod string, parcela int, req dto.PIReqParUpdateRequest) (bool, error) {
	db, err := r.db(ctx)
	if err != nil {
		return false, err
	}

	query := `
		UPDATE PIREQPAR
		SET DT_VENCTO = @p1, VALOR = @p2, DOCUMENTO = @p3
		WHERE PCADREQ_COD = @p4 AND PARCELA = @p5
	`
	result, err := db.ExecContext(ctx, query, req.DtVencto, req.Valor, req.Documento, cod, parcela)
	if err != nil {
		return false, fmt.Errorf("atualizar PIREQPAR: %w", err)
	}
	rows, _ := result.RowsAffected()
	return rows > 0, nil
}

func (r *Repository) Delete(ctx context.Context, cod string, parcela int) (bool, error) {
	db, err := r.db(ctx)
	if err != nil {
		return false, err
	}

	result, err := db.ExecContext(ctx, "DELETE FROM PIREQPAR WHERE PCADREQ_COD = @p1 AND PARCELA = @p2", cod, parcela)
	if err != nil {
		return false, fmt.Errorf("excluir PIREQPAR: %w", err)
	}
	rows, _ := result.RowsAffected()
	return rows > 0, nil
}

func (r *Repository) CountBlockedByParent(ctx context.Context, ext sqlx.ExtContext, pcadreqCod string) (int, error) {
	var count int
	row := ext.QueryRowxContext(ctx, `
		SELECT COUNT(*)
		FROM PIREQPAR
		WHERE RTRIM(PCADREQ_COD) = RTRIM(@p1)
		  AND ISNULL(VALOR_VINCULADO, 0) > 0
	`, pcadreqCod)
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("verificar PIREQPAR bloqueadas: %w", err)
	}
	return count, nil
}

func (r *Repository) DeleteByParent(ctx context.Context, ext sqlx.ExtContext, pcadreqCod string) error {
	_, err := ext.ExecContext(ctx, "DELETE FROM PIREQPAR WHERE PCADREQ_COD = @p1", pcadreqCod)
	if err != nil {
		return fmt.Errorf("excluir PIREQPAR por requisição: %w", err)
	}
	return nil
}

func (r *Repository) SumValorVinculado(ctx context.Context, pcadreqCod string) (float64, error) {
	db, err := r.db(ctx)
	if err != nil {
		return 0, err
	}

	var sum float64
	if err := db.GetContext(ctx, &sum, `
		SELECT ISNULL(SUM(ISNULL(VALOR_VINCULADO, 0)), 0)
		FROM PIREQPAR
		WHERE RTRIM(PCADREQ_COD) = RTRIM(@p1)
	`, pcadreqCod); err != nil {
		return 0, fmt.Errorf("somar VALOR_VINCULADO PIREQPAR: %w", err)
	}
	return sum, nil
}
