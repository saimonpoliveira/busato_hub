package stagingpireqpar

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
)

var ErrStagingApplyValidation = errors.New("validação do staging")

type stagingApplyRow struct {
	PireqparRecnum sql.NullInt64 `db:"PIREQPAR_RECNUM"`
	PCadReqCod     string        `db:"PIREQPAR_PCADREQ_COD"`
	Parcela        int           `db:"PIREQPAR_PARCELA"`
	DtVencto       *time.Time    `db:"PIREQPAR_DT_VENCTO"`
	Valor          *float64      `db:"PIREQPAR_VALOR"`
	Documento      string        `db:"PIREQPAR_DOCUMENTO"`
	ValorVinculado *float64      `db:"PIREQPAR_VALOR_VINCULADO"`
	Cindice        *string       `db:"PIREQPAR_CINDICE"`
	ValorIndice    *float64      `db:"PIREQPAR_VALOR_INDICE"`
	CodFornec      *string       `db:"PIREQPAR_COD_FORNEC"`
}

type erpParcelaValues struct {
	DtVencto *time.Time `db:"DT_VENCTO"`
	Valor    *float64   `db:"VALOR"`
}

func (r *Repository) ApplyToERP(ctx context.Context, userID, pcadreqCod string) (updated, inserted, deleted int, err error) {
	db, err := r.db(ctx)
	if err != nil {
		return 0, 0, 0, err
	}

	rows, err := r.listApplyRows(ctx, db, userID, pcadreqCod)
	if err != nil {
		return 0, 0, 0, err
	}
	if len(rows) == 0 {
		return 0, 0, 0, fmt.Errorf("%w: informe ao menos uma parcela", ErrStagingApplyValidation)
	}

	if err := validateApplyRows(rows); err != nil {
		return 0, 0, 0, err
	}

	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("iniciar transação de aplicação: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	for _, row := range rows {
		if isExistingPIReqParRow(row.PireqparRecnum) {
			changed, err := r.applyExistingRow(ctx, tx, row)
			if err != nil {
				return 0, 0, 0, err
			}
			if changed {
				updated++
			}
			continue
		}

		if err := r.insertNewRow(ctx, tx, row); err != nil {
			return 0, 0, 0, err
		}
		inserted++
	}

	deletedCount, err := r.deletePIReqParNotInStaging(ctx, tx, userID, pcadreqCod)
	if err != nil {
		return 0, 0, 0, err
	}
	deleted = int(deletedCount)

	deleteQuery := `
		DELETE FROM BUSATO_STAGING_PIREQPAR
		WHERE SUSR_ID = @p1 AND RTRIM(PIREQPAR_PCADREQ_COD) = @p2
	`
	if _, err := tx.ExecContext(ctx, deleteQuery, userID, pcadreqCod); err != nil {
		return 0, 0, 0, fmt.Errorf("limpar staging após aplicação: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, 0, 0, fmt.Errorf("confirmar aplicação: %w", err)
	}

	return updated, inserted, deleted, nil
}

func (r *Repository) deletePIReqParNotInStaging(ctx context.Context, tx *sqlx.Tx, userID, pcadreqCod string) (int64, error) {
	result, err := tx.ExecContext(ctx, `
		DELETE p
		FROM PIREQPAR p
		WHERE RTRIM(p.PCADREQ_COD) = @p1
		  AND NOT EXISTS (
			SELECT 1
			FROM BUSATO_STAGING_PIREQPAR s
			WHERE s.SUSR_ID = @p2
			  AND RTRIM(s.PIREQPAR_PCADREQ_COD) = @p1
			  AND RTRIM(s.PIREQPAR_DOCUMENTO) = RTRIM(p.DOCUMENTO)
		  )
	`, pcadreqCod, userID)
	if err != nil {
		return 0, fmt.Errorf("excluir parcelas sem documento no staging: %w", err)
	}

	affected, _ := result.RowsAffected()
	return affected, nil
}

func (r *Repository) listApplyRows(ctx context.Context, db *sqlx.DB, userID, pcadreqCod string) ([]stagingApplyRow, error) {
	query := `
		SELECT
			PIREQPAR_RECNUM,
			ISNULL(RTRIM(PIREQPAR_PCADREQ_COD), '') AS PIREQPAR_PCADREQ_COD,
			ISNULL(PIREQPAR_PARCELA, 0) AS PIREQPAR_PARCELA,
			PIREQPAR_DT_VENCTO,
			PIREQPAR_VALOR,
			ISNULL(RTRIM(PIREQPAR_DOCUMENTO), '') AS PIREQPAR_DOCUMENTO,
			PIREQPAR_VALOR_VINCULADO,
			PIREQPAR_CINDICE,
			PIREQPAR_VALOR_INDICE,
			PIREQPAR_COD_FORNEC
		FROM BUSATO_STAGING_PIREQPAR
		WHERE SUSR_ID = @p1 AND RTRIM(PIREQPAR_PCADREQ_COD) = @p2
		ORDER BY PIREQPAR_PARCELA
	`

	var rows []stagingApplyRow
	if err := db.SelectContext(ctx, &rows, query, userID, pcadreqCod); err != nil {
		return nil, fmt.Errorf("listar staging para aplicação: %w", err)
	}
	return rows, nil
}

func validateApplyRows(rows []stagingApplyRow) error {
	var messages []string

	for _, row := range rows {
		if row.DtVencto == nil {
			messages = append(messages, fmt.Sprintf("Parcela %d: informe o vencimento.", row.Parcela))
		}
		if row.Valor == nil {
			messages = append(messages, fmt.Sprintf("Parcela %d: informe o valor do documento.", row.Parcela))
		}
		if strings.TrimSpace(row.Documento) == "" {
			messages = append(messages, fmt.Sprintf("Parcela %d: informe o documento.", row.Parcela))
		}
		vinculado := float64(0)
		if row.ValorVinculado != nil {
			vinculado = *row.ValorVinculado
		}
		if row.Valor != nil && *row.Valor < vinculado {
			messages = append(messages, fmt.Sprintf(
				"Parcela %d: Valor Doc. não pode ser menor que o Valor vinculado.",
				row.Parcela,
			))
		}
	}

	if len(messages) > 0 {
		return fmt.Errorf("%w: %s", ErrStagingApplyValidation, strings.Join(messages, " "))
	}
	return nil
}

func (r *Repository) applyExistingRow(ctx context.Context, tx *sqlx.Tx, row stagingApplyRow) (bool, error) {
	var current erpParcelaValues
	if err := tx.GetContext(ctx, &current, `
		SELECT DT_VENCTO, VALOR
		FROM PIREQPAR
		WHERE RECNUM = @p1
	`, row.PireqparRecnum.Int64); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, fmt.Errorf(
				"%w: parcela %d não encontrada no ERP (RECNUM %d)",
				ErrStagingApplyValidation,
				row.Parcela,
				row.PireqparRecnum.Int64,
			)
		}
		return false, fmt.Errorf("buscar parcela ERP RECNUM %d: %w", row.PireqparRecnum.Int64, err)
	}

	stagingDt := row.DtVencto
	erpDt := current.DtVencto
	if !parcelaNeedsUpdate(stagingDt, row.Valor, erpDt, current.Valor) {
		return false, nil
	}

	result, err := tx.ExecContext(ctx, `
		UPDATE PIREQPAR
		SET DT_VENCTO = @p1, VALOR = @p2
		WHERE RECNUM = @p3
	`, row.DtVencto, row.Valor, row.PireqparRecnum.Int64)
	if err != nil {
		return false, fmt.Errorf("atualizar PIREQPAR RECNUM %d: %w", row.PireqparRecnum.Int64, err)
	}

	affected, _ := result.RowsAffected()
	return affected > 0, nil
}

func (r *Repository) insertNewRow(ctx context.Context, tx *sqlx.Tx, row stagingApplyRow) error {
	vinculado := float64(0)
	if row.ValorVinculado != nil {
		vinculado = *row.ValorVinculado
	}

	_, err := tx.ExecContext(ctx, `
		INSERT INTO PIREQPAR (
			PCADREQ_COD, PARCELA, DT_VENCTO, VALOR, DOCUMENTO, VALOR_VINCULADO,
			CINDICE, VALOR_INDICE, COD_FORNEC
		)
		VALUES (@p1, @p2, @p3, @p4, @p5, @p6, @p7, @p8, @p9)
	`,
		strings.TrimSpace(row.PCadReqCod),
		row.Parcela,
		row.DtVencto,
		row.Valor,
		row.Documento,
		vinculado,
		row.Cindice,
		row.ValorIndice,
		row.CodFornec,
	)
	if err != nil {
		return fmt.Errorf("inserir PIREQPAR parcela %d: %w", row.Parcela, err)
	}
	return nil
}
