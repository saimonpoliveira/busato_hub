package dataview

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/busato/hub/backend/internal/modules/scripts"
)

// Limite interno das etapas intermediárias; o maxRows do pedido corta só o resultado final.
const pipelineInternalMaxRows = 10000

type dataFrame struct {
	Columns []string
	Rows    [][]any
}

// executePipeline carrega as etapas ativas na ordem e mantém conjuntos nomeados em memória.
// LOAD não grava no destino na execução de exibição: o dataset anterior permanece o resultado.
func (s *Service) executePipeline(ctx context.Context, dataviewID, maxRows int) (*dto.SQLQueryResult, error) {
	if s.scripts == nil || s.queries == nil {
		return nil, ErrExecucaoNaoSuportada
	}

	steps, err := s.repo.ListStepsForExecution(ctx, dataviewID)
	if err != nil {
		return nil, err
	}
	if len(steps) == 0 {
		return nil, ErrPipelineVazio
	}

	started := time.Now()
	bags := map[string]*dataFrame{}
	var last *dataFrame
	lastDatasourceID := 0

	for _, step := range steps {
		switch step.StepType {
		case StepLoad:
			// Persistência fica fora do execute de painel/consulta.
			continue
		case StepExtract:
			frame, dsID, err := s.runExtractStep(ctx, step)
			if err != nil {
				return nil, pipelineStepError(step, err)
			}
			lastDatasourceID = dsID
			if err := putFrame(bags, step, frame); err != nil {
				return nil, err
			}
			last = frame
		case StepSQL:
			frame, dsID, err := s.runSQLStep(ctx, step, lastDatasourceID)
			if err != nil {
				return nil, pipelineStepError(step, err)
			}
			lastDatasourceID = dsID
			if err := putFrame(bags, step, frame); err != nil {
				return nil, err
			}
			last = frame
		case StepUnion:
			frame, err := runUnionStep(bags, step)
			if err != nil {
				return nil, pipelineStepError(step, err)
			}
			if err := putFrame(bags, step, frame); err != nil {
				return nil, err
			}
			last = frame
		case StepFilter:
			frame, err := s.runFilterStep(ctx, bags, step)
			if err != nil {
				return nil, pipelineStepError(step, err)
			}
			if err := putFrame(bags, step, frame); err != nil {
				return nil, err
			}
			last = frame
		case StepJoin:
			frame, err := s.runJoinStep(ctx, bags, step)
			if err != nil {
				return nil, pipelineStepError(step, err)
			}
			if err := putFrame(bags, step, frame); err != nil {
				return nil, err
			}
			last = frame
		case StepTransform:
			frame, err := s.runTransformStep(ctx, bags, step)
			if err != nil {
				return nil, pipelineStepError(step, err)
			}
			if err := putFrame(bags, step, frame); err != nil {
				return nil, err
			}
			last = frame
		default:
			return nil, pipelineStepError(step, fmt.Errorf("%w: %s", ErrPipelineEtapaNaoSuportada, step.StepType))
		}
	}

	if last == nil {
		return nil, ErrPipelineSemResultado
	}

	result := frameToResult(last, maxRows)
	result.ElapsedMS = time.Since(started).Milliseconds()
	return result, nil
}

func putFrame(bags map[string]*dataFrame, step dto.DataViewStep, frame *dataFrame) error {
	name := strings.TrimSpace(step.OutputName)
	if name == "" {
		return pipelineStepError(step, ErrPipelineSaidaObrigatoria)
	}
	bags[name] = frame
	return nil
}

func pipelineStepError(step dto.DataViewStep, err error) error {
	return fmt.Errorf("etapa %d (%s): %w", step.StepOrder, step.Name, err)
}

func requireBag(bags map[string]*dataFrame, name string) (*dataFrame, error) {
	frame, ok := bags[strings.TrimSpace(name)]
	if !ok || frame == nil {
		return nil, fmt.Errorf("%w: %s", ErrPipelineConjuntoInexistente, name)
	}
	return frame, nil
}

func (s *Service) runExtractStep(ctx context.Context, step dto.DataViewStep) (*dataFrame, int, error) {
	if step.DatasourceID == nil {
		return nil, 0, ErrEtapaFonteObrigatoria
	}
	fields, err := s.repo.ListFieldsForStep(ctx, step.ID)
	if err != nil {
		return nil, 0, err
	}
	sqlText, err := buildExtractSQL(step, fields)
	if err != nil {
		return nil, 0, err
	}
	frame, err := s.queryFrame(ctx, *step.DatasourceID, sqlText)
	if err != nil {
		return nil, 0, err
	}
	return frame, *step.DatasourceID, nil
}

func (s *Service) runSQLStep(ctx context.Context, step dto.DataViewStep, lastDatasourceID int) (*dataFrame, int, error) {
	if step.ScriptID == nil {
		return nil, 0, ErrEtapaScriptObrigatorio
	}
	datasourceID, err := resolveSQLDatasource(step, lastDatasourceID)
	if err != nil {
		return nil, 0, err
	}

	script, err := s.scripts.Get(ctx, *step.ScriptID)
	if err != nil {
		return nil, 0, err
	}
	if script == nil {
		return nil, 0, ErrScriptInexistente
	}
	if script.Type != scripts.TypeSQL {
		return nil, 0, ErrScriptNaoSQL
	}
	if strings.TrimSpace(script.ScriptText) == "" {
		return nil, 0, ErrScriptVazio
	}

	frame, err := s.queryFrame(ctx, datasourceID, script.ScriptText)
	if err != nil {
		return nil, 0, err
	}
	return frame, datasourceID, nil
}

func resolveSQLDatasource(step dto.DataViewStep, lastDatasourceID int) (int, error) {
	if step.DatasourceID != nil && *step.DatasourceID > 0 {
		return *step.DatasourceID, nil
	}
	if lastDatasourceID > 0 {
		return lastDatasourceID, nil
	}
	return 0, ErrPipelineSemFonte
}

func (s *Service) queryFrame(ctx context.Context, datasourceID int, sqlText string) (*dataFrame, error) {
	result, err := s.queries.Execute(ctx, dto.SQLQueryRequest{
		DatasourceID: datasourceID,
		SQL:          sqlText,
		MaxRows:      pipelineInternalMaxRows,
	})
	if err != nil {
		return nil, err
	}
	if result == nil || !result.IsResultSet {
		return nil, ErrPipelineSemResultado
	}
	return &dataFrame{Columns: result.Columns, Rows: result.Rows}, nil
}

func buildExtractSQL(step dto.DataViewStep, fields []dto.DataViewStepField) (string, error) {
	table, err := quoteIdent(step.TableName)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrPipelineIdentificadorInvalido, err)
	}

	selectList := "*"
	if len(fields) > 0 {
		parts := make([]string, 0, len(fields))
		for _, field := range fields {
			source := strings.TrimSpace(field.SourceField)
			if source == "" {
				continue
			}
			quoted, err := quoteIdent(source)
			if err != nil {
				return "", fmt.Errorf("%w: %v", ErrPipelineIdentificadorInvalido, err)
			}
			target := strings.TrimSpace(field.TargetField)
			if target != "" && !strings.EqualFold(target, source) {
				alias, err := quoteIdent(target)
				if err != nil {
					return "", fmt.Errorf("%w: %v", ErrPipelineIdentificadorInvalido, err)
				}
				parts = append(parts, quoted+" AS "+alias)
			} else {
				parts = append(parts, quoted)
			}
		}
		if len(parts) == 0 {
			return "", ErrPipelineExtractSemColunas
		}
		selectList = strings.Join(parts, ", ")
	}

	var b strings.Builder
	b.WriteString("SELECT ")
	b.WriteString(selectList)
	b.WriteString(" FROM ")
	b.WriteString(table)

	incr := strings.TrimSpace(step.IncrementalColumn)
	if incr != "" && step.LookbackDays != nil {
		col, err := quoteIdent(incr)
		if err != nil {
			return "", fmt.Errorf("%w: %v", ErrPipelineIdentificadorInvalido, err)
		}
		fmt.Fprintf(&b, " WHERE %s >= DATEADD(DAY, -%d, CAST(GETDATE() AS date))", col, *step.LookbackDays)
	}

	return b.String(), nil
}

func quoteIdent(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", fmt.Errorf("identificador vazio")
	}
	parts := strings.Split(trimmed, ".")
	quoted := make([]string, 0, len(parts))
	for _, part := range parts {
		if !isSafeIdent(part) {
			return "", fmt.Errorf("%q", part)
		}
		quoted = append(quoted, "["+part+"]")
	}
	return strings.Join(quoted, "."), nil
}

func isSafeIdent(value string) bool {
	if value == "" {
		return false
	}
	for i, r := range value {
		if i == 0 {
			if !unicode.IsLetter(r) && r != '_' {
				return false
			}
			continue
		}
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			return false
		}
	}
	return true
}

func runUnionStep(bags map[string]*dataFrame, step dto.DataViewStep) (*dataFrame, error) {
	left, err := requireBag(bags, step.InputName)
	if err != nil {
		return nil, err
	}
	right, err := requireBag(bags, step.RightInput)
	if err != nil {
		return nil, err
	}
	if len(left.Columns) != len(right.Columns) {
		return nil, ErrPipelineUnionColunas
	}

	out := &dataFrame{
		Columns: append([]string{}, left.Columns...),
		Rows:    make([][]any, 0, len(left.Rows)+len(right.Rows)),
	}
	out.Rows = append(out.Rows, cloneRows(left.Rows)...)
	out.Rows = append(out.Rows, cloneRows(right.Rows)...)

	mode := step.UnionMode
	if mode == "" {
		mode = UnionAll
	}
	if mode == UnionDistinct {
		out.Rows = distinctRows(out.Rows)
	}
	return out, nil
}

func (s *Service) runFilterStep(ctx context.Context, bags map[string]*dataFrame, step dto.DataViewStep) (*dataFrame, error) {
	input, err := requireBag(bags, step.InputName)
	if err != nil {
		return nil, err
	}
	conditions, err := s.repo.ListConditionsForStep(ctx, step.ID)
	if err != nil {
		return nil, err
	}
	if len(conditions) == 0 {
		return cloneFrame(input), nil
	}

	matchMode := step.MatchMode
	if matchMode == "" {
		matchMode = MatchAll
	}

	index := columnIndex(input.Columns)
	out := &dataFrame{Columns: append([]string{}, input.Columns...), Rows: make([][]any, 0, len(input.Rows))}
	for _, row := range input.Rows {
		ok, err := rowMatches(row, index, conditions, matchMode)
		if err != nil {
			return nil, err
		}
		if ok {
			out.Rows = append(out.Rows, cloneRow(row))
		}
	}
	return out, nil
}

func (s *Service) runJoinStep(ctx context.Context, bags map[string]*dataFrame, step dto.DataViewStep) (*dataFrame, error) {
	left, err := requireBag(bags, step.InputName)
	if err != nil {
		return nil, err
	}
	right, err := requireBag(bags, step.RightInput)
	if err != nil {
		return nil, err
	}
	conditions, err := s.repo.ListConditionsForStep(ctx, step.ID)
	if err != nil {
		return nil, err
	}
	if len(conditions) == 0 {
		return nil, ErrPipelineJoinSemChave
	}

	joinKind := step.JoinKind
	if joinKind == "" {
		joinKind = JoinInner
	}

	leftIndex := columnIndex(left.Columns)
	rightIndex := columnIndex(right.Columns)

	outColumns, rightKeep := joinOutputColumns(left.Columns, right.Columns, conditions)
	out := &dataFrame{Columns: outColumns, Rows: [][]any{}}

	rightBuckets := map[string][][]any{}
	for _, row := range right.Rows {
		key, err := joinKey(row, rightIndex, conditions, true)
		if err != nil {
			return nil, err
		}
		rightBuckets[key] = append(rightBuckets[key], row)
	}

	matchedRight := map[string]bool{}
	for _, leftRow := range left.Rows {
		key, err := joinKey(leftRow, leftIndex, conditions, false)
		if err != nil {
			return nil, err
		}
		matches := rightBuckets[key]
		if len(matches) == 0 {
			if joinKind == JoinLeft || joinKind == JoinFull {
				out.Rows = append(out.Rows, mergeJoinRow(leftRow, nil, rightKeep, len(right.Columns)))
			}
			continue
		}
		matchedRight[key] = true
		for _, rightRow := range matches {
			out.Rows = append(out.Rows, mergeJoinRow(leftRow, rightRow, rightKeep, len(right.Columns)))
		}
	}

	if joinKind == JoinRight || joinKind == JoinFull {
		for key, rows := range rightBuckets {
			if matchedRight[key] {
				continue
			}
			for _, rightRow := range rows {
				out.Rows = append(out.Rows, mergeJoinRow(nil, rightRow, rightKeep, len(left.Columns)))
			}
		}
	}

	if joinKind == JoinInner || joinKind == JoinLeft || joinKind == JoinRight || joinKind == JoinFull {
		return out, nil
	}
	return nil, ErrEtapaJuncaoInvalida
}

func joinOutputColumns(leftCols, rightCols []string, conditions []dto.DataViewStepCondition) ([]string, []int) {
	skipRight := map[string]bool{}
	for _, condition := range conditions {
		if condition.Operator != "EQ" || condition.ValueKind != ValueField {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(condition.Field), strings.TrimSpace(condition.Value)) {
			skipRight[strings.ToLower(strings.TrimSpace(condition.Value))] = true
		}
	}

	out := append([]string{}, leftCols...)
	used := map[string]bool{}
	for _, col := range leftCols {
		used[strings.ToLower(col)] = true
	}

	keep := make([]int, 0, len(rightCols))
	for i, col := range rightCols {
		lower := strings.ToLower(col)
		if skipRight[lower] {
			continue
		}
		name := col
		if used[lower] {
			name = col + "_r"
			lower = strings.ToLower(name)
		}
		used[lower] = true
		out = append(out, name)
		keep = append(keep, i)
	}
	return out, keep
}

func joinKey(row []any, index map[string]int, conditions []dto.DataViewStepCondition, rightSide bool) (string, error) {
	parts := make([]string, 0, len(conditions))
	for _, condition := range conditions {
		if condition.Operator != "EQ" {
			return "", ErrPipelineJoinOperador
		}
		fieldName := condition.Field
		if rightSide {
			if condition.ValueKind != ValueField {
				return "", ErrPipelineJoinValor
			}
			fieldName = condition.Value
		}
		value, err := cellByName(row, index, fieldName)
		if err != nil {
			return "", err
		}
		parts = append(parts, normalizeCompareKey(value))
	}
	return strings.Join(parts, "\x1f"), nil
}

func mergeJoinRow(leftRow, rightRow []any, rightKeep []int, pad int) []any {
	var out []any
	if leftRow != nil {
		out = append(out, cloneRow(leftRow)...)
	} else {
		out = append(out, make([]any, pad)...)
	}
	if rightRow != nil {
		for _, idx := range rightKeep {
			if idx >= 0 && idx < len(rightRow) {
				out = append(out, rightRow[idx])
			} else {
				out = append(out, nil)
			}
		}
	} else {
		out = append(out, make([]any, len(rightKeep))...)
	}
	return out
}

func (s *Service) runTransformStep(ctx context.Context, bags map[string]*dataFrame, step dto.DataViewStep) (*dataFrame, error) {
	input, err := requireBag(bags, step.InputName)
	if err != nil {
		return nil, err
	}
	fields, err := s.repo.ListFieldsForStep(ctx, step.ID)
	if err != nil {
		return nil, err
	}
	if len(fields) == 0 {
		return cloneFrame(input), nil
	}

	index := columnIndex(input.Columns)
	outColumns := make([]string, 0, len(fields))
	for _, field := range fields {
		outColumns = append(outColumns, transformColumnName(field))
	}

	out := &dataFrame{Columns: outColumns, Rows: make([][]any, 0, len(input.Rows))}
	for _, row := range input.Rows {
		values := make([]any, len(fields))
		env := rowEnv(row, input.Columns, index)
		for i, field := range fields {
			value, err := evalTransformField(field, row, index, env)
			if err != nil {
				return nil, err
			}
			values[i] = castValue(value, field.DataType)
		}
		out.Rows = append(out.Rows, values)
	}
	return out, nil
}

func transformColumnName(field dto.DataViewStepField) string {
	if target := strings.TrimSpace(field.TargetField); target != "" {
		return target
	}
	if source := strings.TrimSpace(field.SourceField); source != "" {
		return source
	}
	return strings.TrimSpace(field.Expression)
}

func evalTransformField(
	field dto.DataViewStepField,
	row []any,
	index map[string]int,
	env map[string]any,
) (any, error) {
	if expr := strings.TrimSpace(field.Expression); expr != "" {
		return evalExpression(expr, env)
	}
	return cellByName(row, index, field.SourceField)
}

func frameToResult(frame *dataFrame, maxRows int) *dto.SQLQueryResult {
	limit := maxRows
	if limit <= 0 {
		limit = pipelineInternalMaxRows
	}
	if limit > pipelineInternalMaxRows {
		limit = pipelineInternalMaxRows
	}

	rows := frame.Rows
	truncated := false
	if len(rows) > limit {
		rows = rows[:limit]
		truncated = true
	}

	return &dto.SQLQueryResult{
		Columns:     append([]string{}, frame.Columns...),
		Rows:        cloneRows(rows),
		RowCount:    len(rows),
		IsResultSet: true,
		Truncated:   truncated,
	}
}

func cloneFrame(frame *dataFrame) *dataFrame {
	return &dataFrame{
		Columns: append([]string{}, frame.Columns...),
		Rows:    cloneRows(frame.Rows),
	}
}

func cloneRows(rows [][]any) [][]any {
	out := make([][]any, len(rows))
	for i, row := range rows {
		out[i] = cloneRow(row)
	}
	return out
}

func cloneRow(row []any) []any {
	out := make([]any, len(row))
	copy(out, row)
	return out
}

func distinctRows(rows [][]any) [][]any {
	seen := map[string]bool{}
	out := make([][]any, 0, len(rows))
	for _, row := range rows {
		key := rowFingerprint(row)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, cloneRow(row))
	}
	return out
}

func rowFingerprint(row []any) string {
	parts := make([]string, len(row))
	for i, cell := range row {
		parts[i] = normalizeCompareKey(cell)
	}
	return strings.Join(parts, "\x1f")
}

func columnIndex(columns []string) map[string]int {
	index := make(map[string]int, len(columns))
	for i, col := range columns {
		index[strings.ToLower(strings.TrimSpace(col))] = i
	}
	return index
}

func cellByName(row []any, index map[string]int, name string) (any, error) {
	idx, ok := index[strings.ToLower(strings.TrimSpace(name))]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrPipelineColunaInexistente, name)
	}
	if idx < 0 || idx >= len(row) {
		return nil, nil
	}
	return row[idx], nil
}

func rowEnv(row []any, columns []string, index map[string]int) map[string]any {
	env := make(map[string]any, len(columns))
	for _, col := range columns {
		value, _ := cellByName(row, index, col)
		env[strings.ToLower(col)] = value
	}
	return env
}
