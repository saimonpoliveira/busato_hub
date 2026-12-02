package dfeconsulta

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
)

type ListParams struct {
	Page     int
	PageSize int
	Search   string
}

type notaRow struct {
	Chave                 string          `db:"chave"`
	Numero                string          `db:"numero"`
	Serie                 string          `db:"serie"`
	Emissao               sql.NullTime    `db:"emissao"`
	CNPJEmitente          string          `db:"cnpj_emitente"`
	Emitente              string          `db:"emitente"`
	DocumentoDestinatario string          `db:"documento_destinatario"`
	Destinatario          string          `db:"destinatario"`
	UF                    string          `db:"uf"`
	Valor                 sql.NullFloat64 `db:"valor"`
	Situacao              string          `db:"situacao"`
	Protocolo             string          `db:"protocolo"`
	Recebimento           sql.NullTime    `db:"recebimento"`
}

func (row notaRow) toDTO() dto.DfeNota {
	item := dto.DfeNota{
		Chave:                 strings.TrimSpace(row.Chave),
		Numero:                strings.TrimSpace(row.Numero),
		Serie:                 strings.TrimSpace(row.Serie),
		CNPJEmitente:          strings.TrimSpace(row.CNPJEmitente),
		Emitente:              strings.TrimSpace(row.Emitente),
		DocumentoDestinatario: strings.TrimSpace(row.DocumentoDestinatario),
		Destinatario:          strings.TrimSpace(row.Destinatario),
		UF:                    strings.TrimSpace(row.UF),
		Situacao:              strings.TrimSpace(row.Situacao),
		Protocolo:             strings.TrimSpace(row.Protocolo),
	}
	if row.Emissao.Valid {
		emissao := row.Emissao.Time
		item.Emissao = &emissao
	}
	if row.Recebimento.Valid {
		recebimento := row.Recebimento.Time
		item.Recebimento = &recebimento
	}
	if row.Valor.Valid {
		valor := row.Valor.Float64
		item.Valor = &valor
	}
	return item
}

func listar(ctx context.Context, db *sqlx.DB, params ListParams) ([]dto.DfeNota, int, error) {
	page := params.Page
	if page < 1 {
		page = 1
	}
	pageSize := params.PageSize
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}

	where := ""
	args := []any{}
	busca := strings.TrimSpace(params.Search)
	if busca != "" {
		if len(busca) > 80 {
			busca = busca[:80]
		}
		where = `
			WHERE CHAVE_NFE LIKE @busca
			   OR CNPJ LIKE @busca
			   OR NOME LIKE @busca
			   OR CNPJ_CPF_DESTINATARIO LIKE @busca
			   OR RAZAO_SOCIAL_DESTIATARIO LIKE @busca
			   OR NOTA_XML LIKE @busca`
		args = append(args, sql.Named("busca", "%"+busca+"%"))
	}

	var total int
	if err := db.GetContext(ctx, &total, `SELECT COUNT(*) FROM dbo.CIMPNFE`+where, args...); err != nil {
		return nil, 0, fmt.Errorf("contar CIMPNFE: %w", err)
	}

	query := `
		SELECT
			RTRIM(ISNULL(CHAVE_NFE, '')) AS chave,
			RTRIM(ISNULL(NOTA_XML, '')) AS numero,
			RTRIM(ISNULL(SERIE_XML, '')) AS serie,
			DATA_HORA_EMISSAO AS emissao,
			RTRIM(ISNULL(CNPJ, '')) AS cnpj_emitente,
			RTRIM(ISNULL(NOME, '')) AS emitente,
			RTRIM(ISNULL(CNPJ_CPF_DESTINATARIO, '')) AS documento_destinatario,
			RTRIM(ISNULL(RAZAO_SOCIAL_DESTIATARIO, '')) AS destinatario,
			RTRIM(ISNULL(UF_EMISSOR, '')) AS uf,
			CAST(VALOR_TOTAL AS float) AS valor,
			RTRIM(ISNULL(SITUACAO_NFE_DESC, '')) AS situacao,
			RTRIM(ISNULL(NUMERO_PROT, '')) AS protocolo,
			DATA_HORA_RECEBIMENTO AS recebimento
		FROM dbo.CIMPNFE` + where + `
		ORDER BY DATA_HORA_EMISSAO DESC, CHAVE_NFE
		OFFSET @offset ROWS FETCH NEXT @limite ROWS ONLY`
	args = append(args,
		sql.Named("offset", (page-1)*pageSize),
		sql.Named("limite", pageSize),
	)

	var rows []notaRow
	if err := db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, 0, fmt.Errorf("listar CIMPNFE: %w", err)
	}
	items := make([]dto.DfeNota, 0, len(rows))
	for _, row := range rows {
		items = append(items, row.toDTO())
	}
	return items, total, nil
}

func tabelaAusente(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	if !strings.Contains(msg, "cimpnfe") {
		return false
	}
	return strings.Contains(msg, "invalid object") ||
		strings.Contains(msg, "inválido") ||
		strings.Contains(msg, "invalido")
}
