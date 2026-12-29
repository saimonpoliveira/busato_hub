package dataview

import (
	"context"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/busato/hub/backend/internal/modules/scripts"
	"github.com/busato/hub/backend/internal/modules/sqlquery"
)

const (
	maxNameLen        = 200
	maxDescriptionLen = 500
)

// scriptLoader e queryRunner isolam as dependências usadas só na execução,
// para os testes de cadastro não precisarem montar sqlquery/scripts.
type scriptLoader interface {
	Get(ctx context.Context, id int) (*dto.Script, error)
}

type queryRunner interface {
	Execute(ctx context.Context, req dto.SQLQueryRequest) (*dto.SQLQueryResult, error)
}

type Service struct {
	repo    *Repository
	scripts scriptLoader
	queries queryRunner
}

func NewService(repo *Repository, scriptsSvc *scripts.Service, queries *sqlquery.Service) *Service {
	return &Service{repo: repo, scripts: scriptsSvc, queries: queries}
}

func (s *Service) List(ctx context.Context, params ListParams) ([]dto.DataView, int, error) {
	return s.repo.List(ctx, params)
}

func (s *Service) Get(ctx context.Context, id int) (*dto.DataView, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, req dto.DataViewCreateRequest) (*dto.DataView, error) {
	item, err := s.normalizeDataView(ctx, dto.DataViewUpdateRequest{
		Name:         req.Name,
		Description:  req.Description,
		Type:         req.Type,
		DatasourceID: req.DatasourceID,
		ScriptID:     req.ScriptID,
		Endpoint:     req.Endpoint,
		HTTPMethod:   req.HTTPMethod,
	})
	if err != nil {
		return nil, err
	}

	return s.repo.Create(ctx, item)
}

func (s *Service) Update(ctx context.Context, id int, req dto.DataViewUpdateRequest) (bool, error) {
	item, err := s.normalizeDataView(ctx, req)
	if err != nil {
		return false, err
	}

	return s.repo.Update(ctx, id, item)
}

func (s *Service) Delete(ctx context.Context, id int) (bool, error) {
	return s.repo.Delete(ctx, id)
}

// Execute roda a visão. SQL_QUERY executa o script vinculado; PIPELINE percorre
// as etapas em memória e devolve o último conjunto produzido.
func (s *Service) Execute(ctx context.Context, id int, maxRows int) (*dto.SQLQueryResult, error) {
	view, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if view == nil {
		return nil, ErrVisaoInexistente
	}

	switch view.Type {
	case TypeSQLQuery:
		return s.executeSQLQuery(ctx, view, maxRows)
	case TypePipeline:
		return s.executePipeline(ctx, view.ID, maxRows)
	default:
		return nil, ErrExecucaoNaoSuportada
	}
}

func (s *Service) executeSQLQuery(ctx context.Context, view *dto.DataView, maxRows int) (*dto.SQLQueryResult, error) {
	if view.DatasourceID == nil {
		return nil, ErrFonteObrigatoria
	}
	if view.ScriptID == nil {
		return nil, ErrScriptObrigatorio
	}
	if s.scripts == nil || s.queries == nil {
		return nil, ErrExecucaoNaoSuportada
	}

	script, err := s.scripts.Get(ctx, *view.ScriptID)
	if err != nil {
		return nil, err
	}
	if script == nil {
		return nil, ErrScriptInexistente
	}
	if script.Type != scripts.TypeSQL {
		return nil, ErrScriptNaoSQL
	}
	if strings.TrimSpace(script.ScriptText) == "" {
		return nil, ErrScriptVazio
	}

	return s.queries.Execute(ctx, dto.SQLQueryRequest{
		DatasourceID: *view.DatasourceID,
		SQL:          script.ScriptText,
		MaxRows:      maxRows,
	})
}

// normalizeDataView valida os campos e a configuração exigida pelo tipo escolhido.
func (s *Service) normalizeDataView(ctx context.Context, req dto.DataViewUpdateRequest) (dto.DataView, error) {
	item := dto.DataView{
		Name:         strings.TrimSpace(req.Name),
		Description:  strings.TrimSpace(req.Description),
		DatasourceID: req.DatasourceID,
		ScriptID:     req.ScriptID,
		Endpoint:     strings.TrimSpace(req.Endpoint),
	}

	switch {
	case item.Name == "":
		return dto.DataView{}, ErrNomeObrigatorio
	case len([]rune(item.Name)) > maxNameLen:
		return dto.DataView{}, ErrNomeMuitoLongo
	case len([]rune(item.Description)) > maxDescriptionLen:
		return dto.DataView{}, ErrDescricaoMuitoLonga
	}

	viewType, ok := normalizeType(req.Type)
	if !ok {
		return dto.DataView{}, ErrTipoInvalido
	}
	item.Type = viewType

	if method := strings.TrimSpace(req.HTTPMethod); method != "" {
		normalized, ok := normalizeHTTPMethod(method)
		if !ok {
			return dto.DataView{}, ErrMetodoInvalido
		}
		item.HTTPMethod = normalized
	}

	switch {
	case contains(datasourceTypes, item.Type) && item.DatasourceID == nil:
		return dto.DataView{}, ErrFonteObrigatoria
	case (item.Type == TypeSQLQuery || item.Type == TypePython) && item.ScriptID == nil:
		return dto.DataView{}, ErrScriptObrigatorio
	case item.Type == TypeREST && item.Endpoint == "":
		return dto.DataView{}, ErrEndpointObrigatorio
	}

	if item.Type == TypeREST && item.HTTPMethod == "" {
		item.HTTPMethod = "GET"
	}

	if err := s.checkReferences(ctx, item.DatasourceID, item.ScriptID); err != nil {
		return dto.DataView{}, err
	}

	return item, nil
}

func (s *Service) ListSteps(ctx context.Context, params StepListParams) ([]dto.DataViewStep, int, error) {
	return s.repo.ListSteps(ctx, params)
}

func (s *Service) GetStep(ctx context.Context, id int) (*dto.DataViewStep, error) {
	return s.repo.GetStep(ctx, id)
}

func (s *Service) CreateStep(ctx context.Context, req dto.DataViewStepCreateRequest) (*dto.DataViewStep, error) {
	parent, err := s.repo.Get(ctx, req.DataViewID)
	if err != nil {
		return nil, err
	}
	if parent == nil {
		return nil, ErrVisaoInexistente
	}
	if parent.Type != TypePipeline {
		return nil, ErrEtapaForaDePipeline
	}

	item, err := s.normalizeStep(ctx, dto.DataViewStepUpdateRequest{
		StepOrder:         req.StepOrder,
		Name:              req.Name,
		StepType:          req.StepType,
		DatasourceID:      req.DatasourceID,
		ScriptID:          req.ScriptID,
		InputName:         req.InputName,
		RightInput:        req.RightInput,
		OutputName:        req.OutputName,
		TableName:         req.TableName,
		IncrementalColumn: req.IncrementalColumn,
		LookbackDays:      req.LookbackDays,
		JoinKind:          req.JoinKind,
		MatchMode:         req.MatchMode,
		UnionMode:         req.UnionMode,
		LoadMode:          req.LoadMode,
		Enabled:           req.Enabled,
	}, true)
	if err != nil {
		return nil, err
	}
	item.DataViewID = req.DataViewID

	if item.StepOrder < 1 {
		next, err := s.repo.NextStepOrder(ctx, req.DataViewID)
		if err != nil {
			return nil, err
		}
		item.StepOrder = next
	}

	return s.repo.CreateStep(ctx, item)
}

func (s *Service) UpdateStep(ctx context.Context, id int, req dto.DataViewStepUpdateRequest) (bool, error) {
	current, err := s.repo.GetStep(ctx, id)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, nil
	}

	item, err := s.normalizeStep(ctx, req, current.Enabled)
	if err != nil {
		return false, err
	}
	item.DataViewID = current.DataViewID
	if item.StepOrder < 1 {
		item.StepOrder = current.StepOrder
	}

	return s.repo.UpdateStep(ctx, id, item)
}

func (s *Service) DeleteStep(ctx context.Context, id int) (bool, error) {
	return s.repo.DeleteStep(ctx, id)
}

// normalizeStep valida a etapa. enabledDefault é usado quando o pedido não informa
// o campo, o que mantém o valor atual em edições. Só os campos que pertencem ao
// tipo da etapa são aproveitados; os demais são descartados.
func (s *Service) normalizeStep(
	ctx context.Context,
	req dto.DataViewStepUpdateRequest,
	enabledDefault bool,
) (dto.DataViewStep, error) {
	item := dto.DataViewStep{
		StepOrder:  req.StepOrder,
		Name:       strings.TrimSpace(req.Name),
		OutputName: strings.TrimSpace(req.OutputName),
		Enabled:    enabledDefault,
	}
	if req.Enabled != nil {
		item.Enabled = *req.Enabled
	}

	switch {
	case item.Name == "":
		return dto.DataViewStep{}, ErrEtapaNomeObrigatorio
	case len([]rune(item.Name)) > maxNameLen:
		return dto.DataViewStep{}, ErrEtapaNomeMuitoLongo
	}

	stepType, ok := normalizeStepType(req.StepType)
	if !ok {
		return dto.DataViewStep{}, ErrEtapaTipoInvalido
	}
	item.StepType = stepType

	if err := applyStepTypeFields(&item, req); err != nil {
		return dto.DataViewStep{}, err
	}

	if err := s.checkReferences(ctx, item.DatasourceID, item.ScriptID); err != nil {
		return dto.DataViewStep{}, err
	}

	return item, nil
}

// applyStepTypeFields copia para a etapa apenas a configuração que o tipo usa e
// cobra o que ele exige.
func applyStepTypeFields(item *dto.DataViewStep, req dto.DataViewStepUpdateRequest) error {
	input := strings.TrimSpace(req.InputName)
	table := strings.TrimSpace(req.TableName)

	switch item.StepType {
	case StepExtract:
		if req.DatasourceID == nil {
			return ErrEtapaFonteObrigatoria
		}
		if table == "" {
			return ErrEtapaTabelaObrigatoria
		}
		if req.LookbackDays != nil && *req.LookbackDays < 0 {
			return ErrEtapaJanelaInvalida
		}
		item.DatasourceID = req.DatasourceID
		item.TableName = table
		item.IncrementalColumn = strings.TrimSpace(req.IncrementalColumn)
		item.LookbackDays = req.LookbackDays

	case StepSQL:
		if req.ScriptID == nil {
			return ErrEtapaScriptObrigatorio
		}
		item.ScriptID = req.ScriptID
		item.DatasourceID = req.DatasourceID

	case StepTransform:
		if input == "" {
			return ErrEtapaEntradaObrigatoria
		}
		item.InputName = input

	case StepFilter:
		if input == "" {
			return ErrEtapaEntradaObrigatoria
		}
		matchMode, err := enumOrDefault(req.MatchMode, MatchAll, normalizeMatchMode, ErrEtapaCombinacaoInvalida)
		if err != nil {
			return err
		}
		item.InputName = input
		item.MatchMode = matchMode

	case StepJoin:
		right := strings.TrimSpace(req.RightInput)
		if input == "" {
			return ErrEtapaEntradaObrigatoria
		}
		if right == "" {
			return ErrEtapaDireitaObrigatoria
		}
		joinKind, err := enumOrDefault(req.JoinKind, JoinInner, normalizeJoinKind, ErrEtapaJuncaoInvalida)
		if err != nil {
			return err
		}
		item.InputName = input
		item.RightInput = right
		item.JoinKind = joinKind

	case StepUnion:
		right := strings.TrimSpace(req.RightInput)
		if input == "" {
			return ErrEtapaEntradaObrigatoria
		}
		if right == "" {
			return ErrEtapaDireitaObrigatoria
		}
		unionMode, err := enumOrDefault(req.UnionMode, UnionAll, normalizeUnionMode, ErrEtapaUniaoInvalida)
		if err != nil {
			return err
		}
		item.InputName = input
		item.RightInput = right
		item.UnionMode = unionMode

	case StepLoad:
		if req.DatasourceID == nil {
			return ErrEtapaFonteObrigatoria
		}
		if table == "" {
			return ErrEtapaTabelaObrigatoria
		}
		if input == "" {
			return ErrEtapaEntradaObrigatoria
		}
		loadMode, err := enumOrDefault(req.LoadMode, LoadAppend, normalizeLoadMode, ErrEtapaGravacaoInvalida)
		if err != nil {
			return err
		}
		item.DatasourceID = req.DatasourceID
		item.TableName = table
		item.InputName = input
		item.LoadMode = loadMode
		// O destino é a própria tabela, então a etapa não nomeia uma saída.
		item.OutputName = ""
	}

	return nil
}

func enumOrDefault(
	value, fallback string,
	normalize func(string) (string, bool),
	invalid error,
) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return fallback, nil
	}
	normalized, ok := normalize(trimmed)
	if !ok {
		return "", invalid
	}
	return normalized, nil
}

func (s *Service) ListFields(
	ctx context.Context,
	params StepChildListParams,
) ([]dto.DataViewStepField, int, error) {
	return s.repo.ListFields(ctx, params)
}

func (s *Service) GetField(ctx context.Context, id int) (*dto.DataViewStepField, error) {
	return s.repo.GetField(ctx, id)
}

func (s *Service) CreateField(
	ctx context.Context,
	req dto.DataViewStepFieldCreateRequest,
) (*dto.DataViewStepField, error) {
	if err := s.checkStepAccepts(ctx, req.StepID, AcceptsFields, ErrEtapaSemColunas); err != nil {
		return nil, err
	}

	item, err := normalizeField(dto.DataViewStepFieldUpdateRequest{
		Ordinal:     req.Ordinal,
		SourceField: req.SourceField,
		TargetField: req.TargetField,
		DataType:    req.DataType,
		Expression:  req.Expression,
		IsKey:       req.IsKey,
	}, false)
	if err != nil {
		return nil, err
	}
	item.StepID = req.StepID

	if item.Ordinal < 1 {
		next, err := s.repo.NextFieldOrdinal(ctx, req.StepID)
		if err != nil {
			return nil, err
		}
		item.Ordinal = next
	}

	return s.repo.CreateField(ctx, item)
}

func (s *Service) UpdateField(ctx context.Context, id int, req dto.DataViewStepFieldUpdateRequest) (bool, error) {
	current, err := s.repo.GetField(ctx, id)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, nil
	}

	item, err := normalizeField(req, current.IsKey)
	if err != nil {
		return false, err
	}
	item.StepID = current.StepID
	if item.Ordinal < 1 {
		item.Ordinal = current.Ordinal
	}

	return s.repo.UpdateField(ctx, id, item)
}

func (s *Service) DeleteField(ctx context.Context, id int) (bool, error) {
	return s.repo.DeleteField(ctx, id)
}

func normalizeField(req dto.DataViewStepFieldUpdateRequest, isKeyDefault bool) (dto.DataViewStepField, error) {
	item := dto.DataViewStepField{
		Ordinal:     req.Ordinal,
		SourceField: strings.TrimSpace(req.SourceField),
		TargetField: strings.TrimSpace(req.TargetField),
		Expression:  strings.TrimSpace(req.Expression),
		IsKey:       isKeyDefault,
	}
	if req.IsKey != nil {
		item.IsKey = *req.IsKey
	}

	// Uma coluna calculada dispensa origem; as demais precisam dizer de onde vêm.
	if item.SourceField == "" && item.Expression == "" {
		return dto.DataViewStepField{}, ErrColunaOrigemObrigatoria
	}

	dataType, err := enumOrDefault(req.DataType, "", normalizeDataType, ErrColunaTipoInvalido)
	if err != nil {
		return dto.DataViewStepField{}, err
	}
	item.DataType = dataType

	return item, nil
}

func (s *Service) ListConditions(
	ctx context.Context,
	params StepChildListParams,
) ([]dto.DataViewStepCondition, int, error) {
	return s.repo.ListConditions(ctx, params)
}

func (s *Service) GetCondition(ctx context.Context, id int) (*dto.DataViewStepCondition, error) {
	return s.repo.GetCondition(ctx, id)
}

func (s *Service) CreateCondition(
	ctx context.Context,
	req dto.DataViewStepConditionCreateRequest,
) (*dto.DataViewStepCondition, error) {
	if err := s.checkStepAccepts(ctx, req.StepID, AcceptsConditions, ErrEtapaSemCondicoes); err != nil {
		return nil, err
	}

	item, err := normalizeCondition(dto.DataViewStepConditionUpdateRequest{
		Ordinal:   req.Ordinal,
		Field:     req.Field,
		Operator:  req.Operator,
		ValueKind: req.ValueKind,
		Value:     req.Value,
	})
	if err != nil {
		return nil, err
	}
	item.StepID = req.StepID

	if item.Ordinal < 1 {
		next, err := s.repo.NextConditionOrdinal(ctx, req.StepID)
		if err != nil {
			return nil, err
		}
		item.Ordinal = next
	}

	return s.repo.CreateCondition(ctx, item)
}

func (s *Service) UpdateCondition(
	ctx context.Context,
	id int,
	req dto.DataViewStepConditionUpdateRequest,
) (bool, error) {
	current, err := s.repo.GetCondition(ctx, id)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, nil
	}

	item, err := normalizeCondition(req)
	if err != nil {
		return false, err
	}
	item.StepID = current.StepID
	if item.Ordinal < 1 {
		item.Ordinal = current.Ordinal
	}

	return s.repo.UpdateCondition(ctx, id, item)
}

func (s *Service) DeleteCondition(ctx context.Context, id int) (bool, error) {
	return s.repo.DeleteCondition(ctx, id)
}

func normalizeCondition(req dto.DataViewStepConditionUpdateRequest) (dto.DataViewStepCondition, error) {
	item := dto.DataViewStepCondition{
		Ordinal: req.Ordinal,
		Field:   strings.TrimSpace(req.Field),
		Value:   strings.TrimSpace(req.Value),
	}
	if item.Field == "" {
		return dto.DataViewStepCondition{}, ErrCondicaoCampoObrigatorio
	}

	operator, ok := normalizeOperator(req.Operator)
	if !ok {
		return dto.DataViewStepCondition{}, ErrCondicaoOperadorInvalido
	}
	item.Operator = operator

	valueKind, err := enumOrDefault(req.ValueKind, ValueLiteral, normalizeValueKind, ErrCondicaoNaturezaInvalida)
	if err != nil {
		return dto.DataViewStepCondition{}, err
	}
	item.ValueKind = valueKind

	if operator == OpIsNull || operator == OpIsNotNull {
		item.Value = ""
		item.ValueKind = ValueLiteral
		return item, nil
	}
	if item.Value == "" {
		return dto.DataViewStepCondition{}, ErrCondicaoValorObrigatorio
	}

	return item, nil
}

// checkStepAccepts confirma que a etapa existe e que o tipo dela aceita o
// detalhe que está sendo incluído.
func (s *Service) checkStepAccepts(
	ctx context.Context,
	stepID int,
	accepts func(string) bool,
	rejected error,
) error {
	step, err := s.repo.GetStep(ctx, stepID)
	if err != nil {
		return err
	}
	if step == nil {
		return ErrEtapaInexistente
	}
	if !accepts(step.StepType) {
		return rejected
	}
	return nil
}

func (s *Service) checkReferences(ctx context.Context, datasourceID, scriptID *int) error {
	if datasourceID != nil {
		exists, err := s.repo.DatasourceExists(ctx, *datasourceID)
		if err != nil {
			return err
		}
		if !exists {
			return ErrFonteInexistente
		}
	}

	if scriptID != nil {
		exists, err := s.repo.ScriptExists(ctx, *scriptID)
		if err != nil {
			return err
		}
		if !exists {
			return ErrScriptInexistente
		}
	}

	return nil
}
