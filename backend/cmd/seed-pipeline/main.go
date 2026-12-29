// Command seed-pipeline grava no banco de controle pipelines de exemplo.
// Pode ser executado mais de uma vez: as visões são recriadas a cada rodada.
package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/busato/hub/backend/internal/database"
	"github.com/busato/hub/backend/internal/modules/datasource"
	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
)

const (
	requisicoesViewName = "Requisições de compra pendentes"
	pessoasViewName     = "Pessoas físicas e jurídicas"
	itensScriptCode     = "PIPELINE_ITENS_REQUISICAO"
	fisicasScriptCode   = "PESSOAS_FISICAS"
	juridicasScriptCode = "PESSOAS_JURIDICAS"
)

const itensScriptText = `SELECT i.PCADREQ_COD,
       i.SEQ,
       i.SPRODUTO_COD,
       i.PRODUTO_DESCR,
       i.UN,
       i.QTDE,
       i.QTDE_RECEBIDA,
       i.VALOR,
       i.TOTAL,
       i.SCCUSTO_COD,
       i.ALMOX_COD
FROM PITENREQ i
INNER JOIN PCADREQ r ON r.PCADREQ_COD = i.PCADREQ_COD
WHERE r.DT_EMISSAO >= DATEADD(DAY, -30, GETDATE())`

type field struct {
	source     string
	target     string
	dataType   string
	expression string
	isKey      bool
}

type condition struct {
	field     string
	operator  string
	valueKind string
	value     string
}

type step struct {
	order             int
	name              string
	stepType          string
	useOrigin         bool
	useTarget         bool
	scriptCode        string
	inputName         string
	rightInput        string
	outputName        string
	tableName         string
	incrementalColumn string
	lookbackDays      *int
	joinKind          string
	matchMode         string
	unionMode         string
	loadMode          string
	fields            []field
	conditions        []condition
}

func requisicoesSteps() []step {
	lookback := 30

	return []step{
		{
			order:             1,
			name:              "Extrair requisições do ERP",
			stepType:          "EXTRACT",
			useOrigin:         true,
			tableName:         "PCADREQ",
			incrementalColumn: "DT_EMISSAO",
			lookbackDays:      &lookback,
			outputName:        "requisicoes",
			fields: []field{
				{source: "PCADREQ_COD"},
				{source: "SPESSOAS_COD"},
				{source: "SCCUSTO_COD"},
				{source: "DT_EMISSAO"},
				{source: "STATUS"},
				{source: "TOTAL"},
			},
		},
		{
			order:      2,
			name:       "Buscar itens das requisições",
			stepType:   "SQL",
			useOrigin:  true,
			scriptCode: itensScriptCode,
			outputName: "itens",
		},
		{
			order:      3,
			name:       "Juntar requisições com itens",
			stepType:   "JOIN",
			inputName:  "requisicoes",
			rightInput: "itens",
			joinKind:   "INNER",
			outputName: "requisicoes_itens",
			conditions: []condition{
				{field: "PCADREQ_COD", operator: "EQ", valueKind: "FIELD", value: "PCADREQ_COD"},
			},
		},
		{
			order:      4,
			name:       "Manter apenas o que está em aberto",
			stepType:   "FILTER",
			inputName:  "requisicoes_itens",
			matchMode:  "ALL",
			outputName: "requisicoes_abertas",
			conditions: []condition{
				{field: "STATUS", operator: "IN", valueKind: "LITERAL", value: "A,P"},
				{field: "QTDE_RECEBIDA", operator: "LT", valueKind: "FIELD", value: "QTDE"},
			},
		},
		{
			order:      5,
			name:       "Padronizar colunas e calcular pendências",
			stepType:   "TRANSFORM",
			inputName:  "requisicoes_abertas",
			outputName: "requisicoes_normalizadas",
			fields: []field{
				{source: "PCADREQ_COD", target: "requisicao"},
				{source: "SPRODUTO_COD", target: "produto"},
				{source: "PRODUTO_DESCR", target: "produto_descricao"},
				{source: "SCCUSTO_COD", target: "centro_custo"},
				{source: "DT_EMISSAO", target: "data_emissao", dataType: "DATE"},
				{source: "QTDE", dataType: "DECIMAL"},
				{source: "VALOR", dataType: "DECIMAL"},
				{target: "qtde_pendente", expression: "QTDE - QTDE_RECEBIDA", dataType: "DECIMAL"},
				{target: "valor_pendente", expression: "(QTDE - QTDE_RECEBIDA) * VALOR", dataType: "DECIMAL"},
			},
		},
		{
			order:     6,
			name:      "Gravar consolidado no destino",
			stepType:  "LOAD",
			useTarget: true,
			inputName: "requisicoes_normalizadas",
			tableName: "BUSATO_STAGING_REQUISICOES_PENDENTES",
			loadMode:  "UPSERT",
			fields: []field{
				{source: "requisicao", isKey: true},
				{source: "produto", isKey: true},
				{source: "produto_descricao"},
				{source: "centro_custo"},
				{source: "data_emissao"},
				{source: "qtde_pendente"},
				{source: "valor_pendente"},
			},
		},
	}
}

func pessoasSteps() []step {
	return []step{
		{
			order:      1,
			name:       "Buscar pessoas físicas",
			stepType:   "SQL",
			useOrigin:  true,
			scriptCode: fisicasScriptCode,
			outputName: "fisicas",
		},
		{
			order:      2,
			name:       "Buscar pessoas jurídicas",
			stepType:   "SQL",
			useOrigin:  true,
			scriptCode: juridicasScriptCode,
			outputName: "juridicas",
		},
		{
			order:      3,
			name:       "Unir físicas e jurídicas",
			stepType:   "UNION",
			inputName:  "fisicas",
			rightInput: "juridicas",
			unionMode:  "ALL",
			outputName: "pessoas",
		},
	}
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("arquivo .env não encontrado, usando variáveis de ambiente do sistema")
	}

	controlPath := os.Getenv("CONTROL_DB_PATH")
	if controlPath == "" {
		controlPath = "./data/control.db"
	}

	db, err := database.ConnectControl(controlPath)
	if err != nil {
		log.Fatalf("conectar banco de controle: %v", err)
	}
	defer db.Close()
	log.Printf("banco de controle SQLite em %s", controlPath)

	if err := run(db); err != nil {
		log.Fatalf("semear pipeline: %v", err)
	}
}

func run(db *sqlx.DB) error {
	origin, target, err := pickDatasources(db)
	if err != nil {
		return err
	}
	log.Printf("fonte de origem: %s (id %d)", origin.Name, origin.ID)
	log.Printf("fonte de destino: %s (id %d)", target.Name, target.ID)

	if _, err := ensureScript(db, itensScriptCode, "Itens das requisições emitidas nos últimos 30 dias", itensScriptText); err != nil {
		return err
	}

	if err := seedPipeline(db, origin, target, requisicoesViewName,
		"Consolida requisições de compra ainda não atendidas, item a item, para acompanhamento de pendências.",
		requisicoesSteps()); err != nil {
		return err
	}

	if err := seedPipeline(db, origin, target, pessoasViewName,
		"Empilha os resultados dos scripts PESSOAS_FISICAS e PESSOAS_JURIDICAS com UNION ALL.",
		pessoasSteps()); err != nil {
		return err
	}

	return nil
}

func seedPipeline(
	db *sqlx.DB,
	origin, target datasourceRow,
	name, description string,
	items []step,
) error {
	dataViewID, err := recreateDataView(db, name, description)
	if err != nil {
		return err
	}
	log.Printf("visão de dados %q (id %d)", name, dataViewID)

	for _, item := range items {
		var datasourceID, stepScriptID any
		switch {
		case item.useOrigin:
			datasourceID = origin.ID
		case item.useTarget:
			datasourceID = target.ID
		}
		if item.scriptCode != "" {
			id, err := scriptIDByCode(db, item.scriptCode)
			if err != nil {
				return err
			}
			stepScriptID = id
		}

		result, err := db.Exec(`
			INSERT INTO z_dataview_step (
				dataview_id, step_order, name, step_type, datasource_id, script_id,
				input_name, right_input, output_name, table_name, incremental_column, lookback_days,
				join_kind, match_mode, union_mode, load_mode, enabled
			)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1)
		`, dataViewID, item.order, item.name, item.stepType, datasourceID, stepScriptID,
			nullIfEmpty(item.inputName), nullIfEmpty(item.rightInput), nullIfEmpty(item.outputName),
			nullIfEmpty(item.tableName), nullIfEmpty(item.incrementalColumn), item.lookbackDays,
			nullIfEmpty(item.joinKind), nullIfEmpty(item.matchMode), nullIfEmpty(item.unionMode),
			nullIfEmpty(item.loadMode))
		if err != nil {
			return fmt.Errorf("inserir etapa %q: %w", item.name, err)
		}

		stepID, err := result.LastInsertId()
		if err != nil {
			return fmt.Errorf("id da etapa %q: %w", item.name, err)
		}

		for i, column := range item.fields {
			if _, err := db.Exec(`
				INSERT INTO z_dataview_step_field
					(step_id, ordinal, source_field, target_field, data_type, expression, is_key)
				VALUES (?, ?, ?, ?, ?, ?, ?)
			`, stepID, i+1, nullIfEmpty(column.source), nullIfEmpty(column.target),
				nullIfEmpty(column.dataType), nullIfEmpty(column.expression), boolToInt(column.isKey)); err != nil {
				return fmt.Errorf("inserir coluna da etapa %q: %w", item.name, err)
			}
		}

		for i, comparison := range item.conditions {
			if _, err := db.Exec(`
				INSERT INTO z_dataview_step_condition (step_id, ordinal, field, operator, value_kind, value)
				VALUES (?, ?, ?, ?, ?, ?)
			`, stepID, i+1, comparison.field, comparison.operator,
				comparison.valueKind, nullIfEmpty(comparison.value)); err != nil {
				return fmt.Errorf("inserir condição da etapa %q: %w", item.name, err)
			}
		}

		log.Printf("etapa %d %s — %s (%d colunas, %d condições)",
			item.order, item.stepType, item.name, len(item.fields), len(item.conditions))
	}

	return nil
}

type datasourceRow struct {
	ID   int    `db:"id"`
	Name string `db:"name"`
	Type string `db:"type"`
}

// pickDatasources usa a primeira fonte SQL como origem e a seguinte como destino,
// caindo na mesma fonte quando só existe uma cadastrada.
func pickDatasources(db *sqlx.DB) (datasourceRow, datasourceRow, error) {
	var rows []datasourceRow
	if err := db.Select(&rows, `SELECT id, name, type FROM z_datasource ORDER BY id`); err != nil {
		return datasourceRow{}, datasourceRow{}, fmt.Errorf("listar fontes de dados: %w", err)
	}

	var sqlRows []datasourceRow
	for _, row := range rows {
		if datasource.IsSQLType(row.Type) {
			sqlRows = append(sqlRows, row)
		}
	}
	if len(sqlRows) == 0 {
		return datasourceRow{}, datasourceRow{}, errors.New(
			"nenhuma fonte de dados SQL cadastrada; cadastre uma em Configurações > Fontes de Dados antes de rodar o seed",
		)
	}

	origin := sqlRows[0]
	target := origin
	if len(sqlRows) > 1 {
		target = sqlRows[1]
	}

	return origin, target, nil
}

func ensureScript(db *sqlx.DB, code, description, text string) (int, error) {
	var id int
	err := db.Get(&id, `SELECT id FROM z_scripts WHERE code = ?`, code)
	if err == nil {
		if _, err := db.Exec(`
			UPDATE z_scripts SET description = ?, type = 'SQL', script_text = ? WHERE id = ?
		`, description, text, id); err != nil {
			return 0, fmt.Errorf("atualizar script %s: %w", code, err)
		}
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("buscar script %s: %w", code, err)
	}

	result, err := db.Exec(`
		INSERT INTO z_scripts (code, description, type, script_text) VALUES (?, ?, 'SQL', ?)
	`, code, description, text)
	if err != nil {
		return 0, fmt.Errorf("inserir script %s: %w", code, err)
	}
	newID, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("id do script %s: %w", code, err)
	}

	return int(newID), nil
}

func scriptIDByCode(db *sqlx.DB, code string) (int, error) {
	var id int
	if err := db.Get(&id, `SELECT id FROM z_scripts WHERE code = ?`, code); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("script %s não encontrado; cadastre-o antes de rodar o seed", code)
		}
		return 0, fmt.Errorf("buscar script %s: %w", code, err)
	}
	return id, nil
}

// recreateDataView apaga a visão de exemplo e suas etapas antes de gravar de novo,
// para que rodar o seed várias vezes não duplique etapas.
func recreateDataView(db *sqlx.DB, name, description string) (int, error) {
	var ids []int
	if err := db.Select(&ids, `SELECT id FROM z_dataview WHERE name = ?`, name); err != nil {
		return 0, fmt.Errorf("buscar visão de dados: %w", err)
	}
	for _, id := range ids {
		if _, err := db.Exec(`DELETE FROM z_dataview WHERE id = ?`, id); err != nil {
			return 0, fmt.Errorf("remover visão antiga: %w", err)
		}
	}

	result, err := db.Exec(`
		INSERT INTO z_dataview (name, description, type) VALUES (?, ?, 'PIPELINE')
	`, name, description)
	if err != nil {
		return 0, fmt.Errorf("inserir visão de dados: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("id da visão de dados: %w", err)
	}

	return int(id), nil
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
