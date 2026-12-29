package pitenreq

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/busato/hub/backend/internal/database"
	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
)

const fromClause = `
FROM PITENREQ i
LEFT JOIN SPRODUTO pr ON RTRIM(pr.CPRODUTOS) = RTRIM(i.SPRODUTO_COD)
`

const selectFields = `
	RTRIM(i.PCADREQ_COD) AS PCADREQ_COD,
	i.SEQ,
	RTRIM(i.SPRODUTO_COD) AS SPRODUTO_COD,
	RTRIM(pr.DESCRICAO) AS SPRODUTO_DESCRICAO,
	i.QTDE,
	i.TOTAL
`

type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

type ListParams struct {
	Page       int
	PageSize   int
	PCadReqCod string
	SkipCount  bool
	AfterSeq   int
	BeforeSeq  int
	LastPage   bool
}

func isSingleRecordNavigation(pcadreqCod string, page, pageSize int, afterSeq, beforeSeq int, lastPage bool) bool {
	return pcadreqCod != "" && pageSize == 1 &&
		(lastPage || afterSeq > 0 || beforeSeq > 0 || page == 1)
}

func (r *Repository) db(ctx context.Context) (*sqlx.DB, error) {
	return database.FromContext(ctx)
}

func (r *Repository) List(ctx context.Context, params ListParams) ([]dto.PItenReq, int, error) {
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

	if isSingleRecordNavigation(pcadreqCod, page, pageSize, params.AfterSeq, params.BeforeSeq, params.LastPage) {
		items, err := r.selectNeighborPage(ctx, pcadreqCod, params.AfterSeq, params.BeforeSeq, params.LastPage)
		if err != nil {
			return nil, 0, err
		}
		if items == nil {
			items = []dto.PItenReq{}
		}
		return items, 0, nil
	}

	offset := (page - 1) * pageSize

	var total int
	var items []dto.PItenReq

	if pcadreqCod != "" {
		if !params.SkipCount {
			if err := db.GetContext(ctx, &total,
				"SELECT COUNT(*) FROM PITENREQ WHERE PCADREQ_COD = @p1", pcadreqCod); err != nil {
				return nil, 0, fmt.Errorf("contar PITENREQ: %w", err)
			}
		}
		query := fmt.Sprintf(
			"SELECT %s %s WHERE i.PCADREQ_COD = @p1 ORDER BY i.SEQ OFFSET @p2 ROWS FETCH NEXT @p3 ROWS ONLY",
			selectFields, fromClause,
		)
		if err := db.SelectContext(ctx, &items, query, pcadreqCod, offset, pageSize); err != nil {
			return nil, 0, fmt.Errorf("listar PITENREQ: %w", err)
		}
	} else {
		if !params.SkipCount {
			if err := db.GetContext(ctx, &total, "SELECT COUNT(*) FROM PITENREQ"); err != nil {
				return nil, 0, fmt.Errorf("contar PITENREQ: %w", err)
			}
		}
		query := fmt.Sprintf(
			"SELECT %s %s ORDER BY i.PCADREQ_COD, i.SEQ OFFSET @p1 ROWS FETCH NEXT @p2 ROWS ONLY",
			selectFields, fromClause,
		)
		if err := db.SelectContext(ctx, &items, query, offset, pageSize); err != nil {
			return nil, 0, fmt.Errorf("listar PITENREQ: %w", err)
		}
	}

	if items == nil {
		items = []dto.PItenReq{}
	}
	return items, total, nil
}

func (r *Repository) selectNeighborPage(
	ctx context.Context,
	pcadreqCod string,
	afterSeq, beforeSeq int,
	lastPage bool,
) ([]dto.PItenReq, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, err
	}

	var items []dto.PItenReq

	switch {
	case lastPage:
		query := fmt.Sprintf(`
			SELECT %s %s
			WHERE i.PCADREQ_COD = @p1
			ORDER BY i.SEQ DESC
			OFFSET 0 ROWS FETCH NEXT 1 ROWS ONLY`, selectFields, fromClause)
		if err := db.SelectContext(ctx, &items, query, pcadreqCod); err != nil {
			return nil, fmt.Errorf("vizinho PITENREQ (último): %w", err)
		}
		return items, nil

	case afterSeq > 0:
		query := fmt.Sprintf(`
			SELECT %s %s
			WHERE i.PCADREQ_COD = @p1 AND i.SEQ > @p2
			ORDER BY i.SEQ ASC
			OFFSET 0 ROWS FETCH NEXT 1 ROWS ONLY`, selectFields, fromClause)
		if err := db.SelectContext(ctx, &items, query, pcadreqCod, afterSeq); err != nil {
			return nil, fmt.Errorf("vizinho PITENREQ (próximo): %w", err)
		}
		return items, nil

	case beforeSeq > 0:
		query := fmt.Sprintf(`
			SELECT %s %s
			WHERE i.PCADREQ_COD = @p1 AND i.SEQ < @p2
			ORDER BY i.SEQ DESC
			OFFSET 0 ROWS FETCH NEXT 1 ROWS ONLY`, selectFields, fromClause)
		if err := db.SelectContext(ctx, &items, query, pcadreqCod, beforeSeq); err != nil {
			return nil, fmt.Errorf("vizinho PITENREQ (anterior): %w", err)
		}
		return items, nil

	default:
		query := fmt.Sprintf(`
			SELECT %s %s
			WHERE i.PCADREQ_COD = @p1
			ORDER BY i.SEQ ASC
			OFFSET 0 ROWS FETCH NEXT 1 ROWS ONLY`, selectFields, fromClause)
		if err := db.SelectContext(ctx, &items, query, pcadreqCod); err != nil {
			return nil, fmt.Errorf("vizinho PITENREQ (primeiro): %w", err)
		}
		return items, nil
	}
}

func (r *Repository) Get(ctx context.Context, cod string, seq int) (*dto.PItenReq, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf("SELECT %s %s WHERE i.PCADREQ_COD = @p1 AND i.SEQ = @p2", selectFields, fromClause)
	var item dto.PItenReq
	if err := db.GetContext(ctx, &item, query, cod, seq); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar PITENREQ: %w", err)
	}
	return &item, nil
}

func (r *Repository) Create(ctx context.Context, req dto.PItenReqCreateRequest) error {
	db, err := r.db(ctx)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO PITENREQ (PCADREQ_COD, SEQ, SPRODUTO_COD, QTDE, TOTAL)
		VALUES (@p1, @p2, @p3, @p4, @p5)
	`
	_, err = db.ExecContext(ctx, query, req.PCadReqCod, req.Seq, req.SProdutoCod, req.Qtde, req.Total)
	if err != nil {
		return fmt.Errorf("inserir PITENREQ: %w", err)
	}
	return nil
}

func (r *Repository) Update(ctx context.Context, cod string, seq int, req dto.PItenReqUpdateRequest) (bool, error) {
	db, err := r.db(ctx)
	if err != nil {
		return false, err
	}

	query := `
		UPDATE PITENREQ
		SET SPRODUTO_COD = @p1, QTDE = @p2, TOTAL = @p3
		WHERE PCADREQ_COD = @p4 AND SEQ = @p5
	`
	result, err := db.ExecContext(ctx, query, req.SProdutoCod, req.Qtde, req.Total, cod, seq)
	if err != nil {
		return false, fmt.Errorf("atualizar PITENREQ: %w", err)
	}
	rows, _ := result.RowsAffected()
	return rows > 0, nil
}

func (r *Repository) Delete(ctx context.Context, cod string, seq int) (bool, error) {
	db, err := r.db(ctx)
	if err != nil {
		return false, err
	}

	result, err := db.ExecContext(ctx, "DELETE FROM PITENREQ WHERE PCADREQ_COD = @p1 AND SEQ = @p2", cod, seq)
	if err != nil {
		return false, fmt.Errorf("excluir PITENREQ: %w", err)
	}
	rows, _ := result.RowsAffected()
	return rows > 0, nil
}

func (r *Repository) DeleteByParent(ctx context.Context, ext sqlx.ExtContext, pcadreqCod string) error {
	_, err := ext.ExecContext(ctx, "DELETE FROM PITENREQ WHERE PCADREQ_COD = @p1", pcadreqCod)
	if err != nil {
		return fmt.Errorf("excluir PITENREQ por requisição: %w", err)
	}
	return nil
}
