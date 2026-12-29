package pcadreq

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/database"
	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
)

type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) db(ctx context.Context) (*sqlx.DB, error) {
	return database.FromContext(ctx)
}

const fromClause = `
FROM PCADREQ p
LEFT JOIN SPESSOAS s ON s.PES_CODIGO = p.SPESSOAS_COD
LEFT JOIN STABIND i ON i.CODIGO = p.SCADIND_COD
`

const selectFields = `
	RTRIM(p.PCADREQ_COD) AS PCADREQ_COD,
	RTRIM(p.SPESSOAS_COD) AS SPESSOAS_COD,
	RTRIM(ISNULL(s.NOME_FANTASIA, '')) AS NOME_FANTASIA,
	RTRIM(ISNULL(s.RAZAO_SOCIAL, '')) AS RAZAO_SOCIAL,
	p.DT_EMISSAO,
	p.TOTAL,
	p.PARCELAS,
	RTRIM(ISNULL(p.SCADIND_COD, '')) + ' - ' + RTRIM(ISNULL(i.DESCRICAO, '')) AS MOEDA,
	p.VLR_INDICE,
	RTRIM(p.STATUS) AS STATUS
`

const neighborSelectFields = `RTRIM(PCADREQ_COD) AS PCADREQ_COD`

func isSingleRecordNavigation(
	search string,
	page, pageSize int,
	afterCod, beforeCod string,
	lastPage bool,
) bool {
	return search == "" && pageSize == 1 &&
		(lastPage || afterCod != "" || beforeCod != "" || page == 1)
}

func (r *Repository) selectNeighborPage(
	ctx context.Context,
	afterCod, beforeCod string,
	lastPage bool,
) ([]dto.PCadReq, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, err
	}

	var items []dto.PCadReq

	switch {
	case lastPage:
		query := `
			SELECT ` + neighborSelectFields + `
			FROM PCADREQ
			WHERE RTRIM(PCADREQ_COD) = (
				SELECT TOP (1) RTRIM(PCADREQ_COD)
				FROM PCADREQ
				ORDER BY PCADREQ_COD DESC
			)`
		if err := db.SelectContext(ctx, &items, query); err != nil {
			return nil, fmt.Errorf("vizinho PCADREQ (último): %w", err)
		}
		return items, nil

	case afterCod != "":
		query := `
			SELECT TOP (1) ` + neighborSelectFields + `
			FROM PCADREQ
			WHERE RTRIM(PCADREQ_COD) > RTRIM(@p1)
			ORDER BY PCADREQ_COD ASC`
		if err := db.SelectContext(ctx, &items, query, afterCod); err != nil {
			return nil, fmt.Errorf("vizinho PCADREQ (próximo): %w", err)
		}
		return items, nil

	case beforeCod != "":
		query := `
			SELECT TOP (1) ` + neighborSelectFields + `
			FROM PCADREQ
			WHERE RTRIM(PCADREQ_COD) < RTRIM(@p1)
			ORDER BY PCADREQ_COD DESC`
		if err := db.SelectContext(ctx, &items, query, beforeCod); err != nil {
			return nil, fmt.Errorf("vizinho PCADREQ (anterior): %w", err)
		}
		return items, nil

	default:
		query := `
			SELECT TOP (1) ` + neighborSelectFields + `
			FROM PCADREQ
			ORDER BY PCADREQ_COD ASC`
		if err := db.SelectContext(ctx, &items, query); err != nil {
			return nil, fmt.Errorf("vizinho PCADREQ (primeiro): %w", err)
		}
		return items, nil
	}
}

func searchWhereClause(search, reqAlias, pessoaAlias, param string) string {
	clauses := fmt.Sprintf(
		"RTRIM(%s.PCADREQ_COD) LIKE %s OR RTRIM(%s.SPESSOAS_COD) LIKE %s",
		reqAlias, param, reqAlias, param,
	)
	clauses += fmt.Sprintf(
		" OR RTRIM(%s.NOME_FANTASIA) LIKE %s OR RTRIM(%s.RAZAO_SOCIAL) LIKE %s",
		pessoaAlias, param, pessoaAlias, param,
	)
	return "WHERE " + clauses
}

func searchFilterClause(search, reqAlias, pessoaAlias, param string) string {
	if search == "" {
		return ""
	}
	clauses := fmt.Sprintf(
		"RTRIM(%s.PCADREQ_COD) LIKE %s OR RTRIM(%s.SPESSOAS_COD) LIKE %s",
		reqAlias, param, reqAlias, param,
	)
	clauses += fmt.Sprintf(
		" OR RTRIM(%s.NOME_FANTASIA) LIKE %s OR RTRIM(%s.RAZAO_SOCIAL) LIKE %s",
		pessoaAlias, param, pessoaAlias, param,
	)
	return "AND (" + clauses + ")"
}

func (r *Repository) List(ctx context.Context, params ListParams) ([]dto.PCadReq, int, error) {
	page := params.Page
	if page < 1 {
		page = 1
	}
	pageSize := params.PageSize
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}

	search := strings.TrimSpace(params.Search)
	total := 0

	if !params.SkipCount {
		var err error
		total, err = r.count(ctx, search)
		if err != nil {
			return nil, 0, err
		}
	}

	items, err := r.selectPage(ctx, page, pageSize, search, params.AfterCod, params.BeforeCod, params.LastPage)
	if err != nil {
		return nil, 0, err
	}
	if items == nil {
		items = []dto.PCadReq{}
	}
	return items, total, nil
}

func (r *Repository) count(ctx context.Context, search string) (int, error) {
	db, err := r.db(ctx)
	if err != nil {
		return 0, err
	}

	if search == "" {
		var total int
		if err := db.GetContext(ctx, &total, "SELECT COUNT(*) FROM PCADREQ"); err != nil {
			return 0, fmt.Errorf("contar PCADREQ: %w", err)
		}
		return total, nil
	}

	pattern := "%" + search + "%"
	whereClause := searchWhereClause(search, "p", "s", "@p1")
	countQuery := `SELECT COUNT(*) ` + fromClause + whereClause
	var total int
	if err := db.GetContext(ctx, &total, countQuery, pattern); err != nil {
		return 0, fmt.Errorf("contar PCADREQ: %w", err)
	}
	return total, nil
}

func (r *Repository) selectPage(
	ctx context.Context,
	page, pageSize int,
	search, afterCod, beforeCod string,
	lastPage bool,
) ([]dto.PCadReq, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, err
	}

	var items []dto.PCadReq

	if isSingleRecordNavigation(search, page, pageSize, afterCod, beforeCod, lastPage) {
		return r.selectNeighborPage(ctx, afterCod, beforeCod, lastPage)
	}

	switch {
	case lastPage:
		if search == "" {
			query := fmt.Sprintf(`
				SELECT %s %s
				WHERE p.PCADREQ_COD IN (
					SELECT TOP (@p1) PCADREQ_COD
					FROM PCADREQ
					ORDER BY PCADREQ_COD DESC
				)
				ORDER BY p.PCADREQ_COD
			`, selectFields, fromClause)
			if err := db.SelectContext(ctx, &items, query, pageSize); err != nil {
				return nil, fmt.Errorf("listar PCADREQ: %w", err)
			}
			return items, nil
		}

		pattern := "%" + search + "%"
		whereClause := searchWhereClause(search, "p2", "s2", "@p2")
		query := fmt.Sprintf(`
			SELECT %s %s
			WHERE p.PCADREQ_COD IN (
				SELECT TOP (@p1) p2.PCADREQ_COD
				FROM PCADREQ p2
				LEFT JOIN SPESSOAS s2 ON s2.PES_CODIGO = p2.SPESSOAS_COD
				%s
				ORDER BY p2.PCADREQ_COD DESC
			)
			ORDER BY p.PCADREQ_COD
		`, selectFields, fromClause, whereClause)
		if err := db.SelectContext(ctx, &items, query, pageSize, pattern); err != nil {
			return nil, fmt.Errorf("listar PCADREQ: %w", err)
		}
		return items, nil

	case afterCod != "":
		query := fmt.Sprintf(`
			SELECT %s %s
			WHERE p.PCADREQ_COD > @p1
			%s
			ORDER BY p.PCADREQ_COD
			OFFSET 0 ROWS FETCH NEXT @p2 ROWS ONLY
		`, selectFields, fromClause, searchFilterClause(search, "p", "s", "@p3"))
		args := []any{afterCod, pageSize}
		if search != "" {
			args = append(args, "%"+search+"%")
		}
		if err := db.SelectContext(ctx, &items, query, args...); err != nil {
			return nil, fmt.Errorf("listar PCADREQ: %w", err)
		}
		return items, nil

	case beforeCod != "":
		query := fmt.Sprintf(`
			SELECT %s %s
			WHERE RTRIM(p.PCADREQ_COD) < RTRIM(@p1)
			%s
			ORDER BY RTRIM(p.PCADREQ_COD) DESC
			OFFSET 0 ROWS FETCH NEXT @p2 ROWS ONLY
		`, selectFields, fromClause, searchFilterClause(search, "p", "s", "@p3"))
		args := []any{beforeCod, pageSize}
		if search != "" {
			args = append(args, "%"+search+"%")
		}
		if err := db.SelectContext(ctx, &items, query, args...); err != nil {
			return nil, fmt.Errorf("listar PCADREQ: %w", err)
		}
		reversePCadReq(items)
		return items, nil
	}

	offset := (page - 1) * pageSize
	if search == "" {
		query := fmt.Sprintf(`
			SELECT %s %s
			WHERE p.PCADREQ_COD IN (
				SELECT PCADREQ_COD
				FROM PCADREQ
				ORDER BY PCADREQ_COD
				OFFSET @p1 ROWS FETCH NEXT @p2 ROWS ONLY
			)
			ORDER BY p.PCADREQ_COD
		`, selectFields, fromClause)
		if err := db.SelectContext(ctx, &items, query, offset, pageSize); err != nil {
			return nil, fmt.Errorf("listar PCADREQ: %w", err)
		}
		return items, nil
	}

	pattern := "%" + search + "%"
	whereClause := searchWhereClause(search, "p2", "s2", "@p1")
	query := fmt.Sprintf(`
		SELECT %s %s
		WHERE p.PCADREQ_COD IN (
			SELECT p2.PCADREQ_COD
			FROM PCADREQ p2
			LEFT JOIN SPESSOAS s2 ON s2.PES_CODIGO = p2.SPESSOAS_COD
			%s
			ORDER BY p2.PCADREQ_COD
			OFFSET @p2 ROWS FETCH NEXT @p3 ROWS ONLY
		)
		ORDER BY p.PCADREQ_COD
	`, selectFields, fromClause, whereClause)
	if err := db.SelectContext(ctx, &items, query, pattern, offset, pageSize); err != nil {
		return nil, fmt.Errorf("listar PCADREQ: %w", err)
	}
	return items, nil
}

func reversePCadReq(items []dto.PCadReq) {
	for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
		items[i], items[j] = items[j], items[i]
	}
}

func (r *Repository) Get(ctx context.Context, cod string) (*dto.PCadReq, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, err
	}

	cod = strings.TrimSpace(cod)
	query := fmt.Sprintf("SELECT %s %s WHERE RTRIM(p.PCADREQ_COD) = @p1", selectFields, fromClause)
	var item dto.PCadReq
	if err := db.GetContext(ctx, &item, query, cod); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar PCADREQ: %w", err)
	}
	return &item, nil
}

func (r *Repository) Create(ctx context.Context, req dto.PCadReqCreateRequest) error {
	db, err := r.db(ctx)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO PCADREQ (PCADREQ_COD, SPESSOAS_COD, DT_EMISSAO, TOTAL, STATUS)
		VALUES (@p1, @p2, @p3, @p4, @p5)
	`
	_, err = db.ExecContext(ctx, query, req.PCadReqCod, req.SPessoasCod, req.DtEmissao, req.Total, req.Status)
	if err != nil {
		return fmt.Errorf("inserir PCADREQ: %w", err)
	}
	return nil
}

func (r *Repository) Update(ctx context.Context, cod string, req dto.PCadReqUpdateRequest) (bool, error) {
	db, err := r.db(ctx)
	if err != nil {
		return false, err
	}

	query := `
		UPDATE PCADREQ
		SET SPESSOAS_COD = @p1, DT_EMISSAO = @p2, TOTAL = @p3, STATUS = @p4
		WHERE PCADREQ_COD = @p5
	`
	result, err := db.ExecContext(ctx, query, req.SPessoasCod, req.DtEmissao, req.Total, req.Status, cod)
	if err != nil {
		return false, fmt.Errorf("atualizar PCADREQ: %w", err)
	}
	rows, _ := result.RowsAffected()
	return rows > 0, nil
}

func (r *Repository) Delete(ctx context.Context, cod string) (bool, error) {
	db, err := r.db(ctx)
	if err != nil {
		return false, err
	}

	result, err := db.ExecContext(ctx, "DELETE FROM PCADREQ WHERE PCADREQ_COD = @p1", cod)
	if err != nil {
		return false, fmt.Errorf("excluir PCADREQ: %w", err)
	}
	rows, _ := result.RowsAffected()
	return rows > 0, nil
}

func (r *Repository) DeleteTx(ctx context.Context, ext sqlx.ExtContext, cod string) (bool, error) {
	result, err := ext.ExecContext(ctx, "DELETE FROM PCADREQ WHERE PCADREQ_COD = @p1", cod)
	if err != nil {
		return false, fmt.Errorf("excluir PCADREQ: %w", err)
	}
	rows, _ := result.RowsAffected()
	return rows > 0, nil
}
