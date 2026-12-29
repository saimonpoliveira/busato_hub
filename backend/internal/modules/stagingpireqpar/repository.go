package stagingpireqpar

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

const stagingSelectFields = `
	RECNUM,
	ISNULL(RTRIM(PIREQPAR_PCADREQ_COD), '') AS PCADREQ_COD,
	ISNULL(PIREQPAR_PARCELA, 0) AS PARCELA,
	PIREQPAR_DT_VENCTO AS DT_VENCTO,
	PIREQPAR_VALOR AS VALOR,
	ISNULL(PIREQPAR_VALOR_VINCULADO, 0) AS VALOR_VINCULADO,
	ISNULL(RTRIM(PIREQPAR_DOCUMENTO), '') AS DOCUMENTO
`

type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) db(ctx context.Context) (*sqlx.DB, error) {
	return database.FromContext(ctx)
}

func (r *Repository) LoadFromERP(ctx context.Context, userID, pcadreqCod string) error {
	db, err := r.db(ctx)
	if err != nil {
		return err
	}

	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar transação de staging: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	deleteQuery := `
		DELETE FROM BUSATO_STAGING_PIREQPAR
		WHERE SUSR_ID = @p1 AND RTRIM(PIREQPAR_PCADREQ_COD) = @p2
	`
	if _, err := tx.ExecContext(ctx, deleteQuery, userID, pcadreqCod); err != nil {
		return fmt.Errorf("limpar staging: %w", err)
	}

	insertQuery := `
		INSERT INTO BUSATO_STAGING_PIREQPAR (
			SUSR_ID,
			PIREQPAR_RECNUM,
			PIREQPAR_PCADREQ_COD, PIREQPAR_PARCELA, PIREQPAR_DT_VENCTO, PIREQPAR_VALOR,
			PIREQPAR_COD_FORNEC, PIREQPAR_DOCUMENTO, PIREQPAR_ST_ADIANTAMENTO,
			PIREQPAR_SYNC_SALVA_DT, PIREQPAR_SYNC_SALVA_CC, PIREQPAR_CINDICE,
			PIREQPAR_VALOR_INDICE, PIREQPAR_VLR_PARC_MOEDA_PADR, PIREQPAR_VLR_ADIANTADO_TITULO,
			PIREQPAR_TITULO_GERADO, PIREQPAR_CODIGO_BARRAS, PIREQPAR_COD_BANCO, PIREQPAR_COD_CONTA,
			PIREQPAR_PROV_ADIANTAMENTO, PIREQPAR_CONFERIDO, PIREQPAR_VALOR_VINCULADO,
			PIREQPAR_ACRESCIMO, PIREQPAR_JURO, PIREQPAR_MULTA, PIREQPAR_DESCONTO,
			PIREQPAR_GERADA_ANTES_AUTORIZACAO, PIREQPAR_TIPO_PIX, PIREQPAR_CHAVE_PIX
		)
		SELECT
			@p1,
			RECNUM,
			PCADREQ_COD, PARCELA, DT_VENCTO, VALOR,
			COD_FORNEC, DOCUMENTO, ST_ADIANTAMENTO,
			SYNC_SALVA_DT, SYNC_SALVA_CC, CINDICE,
			VALOR_INDICE, VLR_PARC_MOEDA_PADR, VLR_ADIANTADO_TITULO,
			TITULO_GERADO, CODIGO_BARRAS, COD_BANCO, COD_CONTA,
			PROV_ADIANTAMENTO, CONFERIDO, VALOR_VINCULADO,
			ACRESCIMO, JURO, MULTA, DESCONTO,
			GERADA_ANTES_AUTORIZACAO, TIPO_PIX, CHAVE_PIX
		FROM PIREQPAR
		WHERE PCADREQ_COD = @p2
	`
	if _, err := tx.ExecContext(ctx, insertQuery, userID, pcadreqCod); err != nil {
		return fmt.Errorf("carregar parcelas no staging: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("confirmar staging: %w", err)
	}
	return nil
}

func (r *Repository) ListByUserAndReq(ctx context.Context, userID, pcadreqCod string) ([]dto.StagingPIReqPar, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		SELECT %s
		FROM BUSATO_STAGING_PIREQPAR
		WHERE SUSR_ID = @p1 AND RTRIM(PIREQPAR_PCADREQ_COD) = @p2
		ORDER BY PIREQPAR_PARCELA
	`, stagingSelectFields)

	var items []dto.StagingPIReqPar
	if err := db.SelectContext(ctx, &items, query, userID, pcadreqCod); err != nil {
		return nil, fmt.Errorf("listar staging: %w", err)
	}
	if items == nil {
		items = []dto.StagingPIReqPar{}
	}
	return items, nil
}

func (r *Repository) Create(ctx context.Context, userID, pcadreqCod string) (*dto.StagingPIReqPar, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, err
	}

	pcadreqCod = strings.TrimSpace(pcadreqCod)

	var nextParcela int
	if err := db.GetContext(ctx, &nextParcela, `
		SELECT ISNULL(MAX(PIREQPAR_PARCELA), 0) + 1
		FROM BUSATO_STAGING_PIREQPAR
		WHERE SUSR_ID = @p1 AND RTRIM(PIREQPAR_PCADREQ_COD) = @p2
	`, userID, pcadreqCod); err != nil {
		return nil, fmt.Errorf("calcular próxima parcela: %w", err)
	}

	var documents []string
	if err := db.SelectContext(ctx, &documents, `
		SELECT ISNULL(RTRIM(PIREQPAR_DOCUMENTO), '')
		FROM BUSATO_STAGING_PIREQPAR
		WHERE SUSR_ID = @p1 AND RTRIM(PIREQPAR_PCADREQ_COD) = @p2
	`, userID, pcadreqCod); err != nil {
		return nil, fmt.Errorf("listar documentos do staging: %w", err)
	}
	documento := nextDocumento(documents)

	var item dto.StagingPIReqPar
	query := `
		INSERT INTO BUSATO_STAGING_PIREQPAR (
			SUSR_ID,
			PIREQPAR_PCADREQ_COD,
			PIREQPAR_PARCELA,
			PIREQPAR_VALOR_VINCULADO,
			PIREQPAR_DOCUMENTO,
			PIREQPAR_CINDICE,
			PIREQPAR_VALOR_INDICE,
			PIREQPAR_COD_FORNEC
		)
		OUTPUT
			INSERTED.RECNUM,
			ISNULL(RTRIM(INSERTED.PIREQPAR_PCADREQ_COD), '') AS PCADREQ_COD,
			ISNULL(INSERTED.PIREQPAR_PARCELA, 0) AS PARCELA,
			INSERTED.PIREQPAR_DT_VENCTO AS DT_VENCTO,
			INSERTED.PIREQPAR_VALOR AS VALOR,
			ISNULL(INSERTED.PIREQPAR_VALOR_VINCULADO, 0) AS VALOR_VINCULADO,
			ISNULL(RTRIM(INSERTED.PIREQPAR_DOCUMENTO), '') AS DOCUMENTO
		SELECT
			@p1,
			r.PCADREQ_COD,
			@p3,
			0,
			@p4,
			r.SCADIND_COD,
			r.VLR_INDICE,
			r.SPESSOAS_COD
		FROM PCADREQ r
		WHERE RTRIM(r.PCADREQ_COD) = @p2
	`
	if err := db.GetContext(ctx, &item, query, userID, pcadreqCod, nextParcela, documento); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("requisição %s não encontrada", pcadreqCod)
		}
		return nil, fmt.Errorf("criar staging: %w", err)
	}

	return &item, nil
}

func (r *Repository) Update(ctx context.Context, userID string, recnum int, req dto.StagingPIReqParUpdateRequest) (bool, error) {
	db, err := r.db(ctx)
	if err != nil {
		return false, err
	}

	query := `
		UPDATE BUSATO_STAGING_PIREQPAR
		SET PIREQPAR_DT_VENCTO = @p1,
			PIREQPAR_VALOR = @p2,
			PIREQPAR_VALOR_VINCULADO = @p3,
			PIREQPAR_DOCUMENTO = @p4
		WHERE RECNUM = @p5 AND SUSR_ID = @p6
	`
	documento := ""
	if req.Documento != nil {
		documento = strings.TrimSpace(*req.Documento)
	}

	result, err := db.ExecContext(ctx, query,
		req.DtVencto, req.Valor, req.ValorVinculado, documento, recnum, userID,
	)
	if err != nil {
		return false, fmt.Errorf("atualizar staging: %w", err)
	}

	rows, _ := result.RowsAffected()
	return rows > 0, nil
}

func (r *Repository) Delete(ctx context.Context, userID string, recnum int) (bool, error) {
	db, err := r.db(ctx)
	if err != nil {
		return false, err
	}

	result, err := db.ExecContext(ctx, `
		DELETE FROM BUSATO_STAGING_PIREQPAR
		WHERE RECNUM = @p1 AND SUSR_ID = @p2
	`, recnum, userID)
	if err != nil {
		return false, fmt.Errorf("excluir staging: %w", err)
	}

	rows, _ := result.RowsAffected()
	return rows > 0, nil
}

func (r *Repository) Get(ctx context.Context, userID string, recnum int) (*dto.StagingPIReqPar, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		SELECT %s
		FROM BUSATO_STAGING_PIREQPAR
		WHERE RECNUM = @p1 AND SUSR_ID = @p2
	`, stagingSelectFields)

	var item dto.StagingPIReqPar
	if err := db.GetContext(ctx, &item, query, userID, recnum); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar staging: %w", err)
	}
	return &item, nil
}
