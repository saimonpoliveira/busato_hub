package scripts

import (
	"context"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
)

const maxCodeLen = 100

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, params ListParams) ([]dto.Script, int, error) {
	return s.repo.List(ctx, params)
}

func (s *Service) Get(ctx context.Context, id int) (*dto.Script, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, req dto.ScriptCreateRequest) (*dto.Script, error) {
	item, err := normalize(req.Code, req.Description, req.Type, req.ScriptText)
	if err != nil {
		return nil, err
	}

	duplicated, err := s.repo.CodeExists(ctx, item.Code, 0)
	if err != nil {
		return nil, err
	}
	if duplicated {
		return nil, ErrCodigoDuplicado
	}

	return s.repo.Create(ctx, item)
}

func (s *Service) Update(ctx context.Context, id int, req dto.ScriptUpdateRequest) (bool, error) {
	item, err := normalize(req.Code, req.Description, req.Type, req.ScriptText)
	if err != nil {
		return false, err
	}

	duplicated, err := s.repo.CodeExists(ctx, item.Code, id)
	if err != nil {
		return false, err
	}
	if duplicated {
		return false, ErrCodigoDuplicado
	}

	return s.repo.Update(ctx, id, item)
}

func (s *Service) Delete(ctx context.Context, id int) (bool, error) {
	return s.repo.Delete(ctx, id)
}

// normalize valida os campos e preserva a formatação original do script.
func normalize(code, description, scriptType, scriptText string) (dto.Script, error) {
	item := dto.Script{
		Code:        strings.TrimSpace(code),
		Description: strings.TrimSpace(description),
		ScriptText:  strings.TrimRight(scriptText, " \t\r\n"),
	}

	switch {
	case item.Code == "":
		return dto.Script{}, ErrCodigoObrigatorio
	case len([]rune(item.Code)) > maxCodeLen:
		return dto.Script{}, ErrCodigoMuitoLongo
	case item.Description == "":
		return dto.Script{}, ErrDescricaoObrigatoria
	case len([]rune(item.Description)) > maxCodeLen:
		return dto.Script{}, ErrDescricaoMuitoLonga
	case strings.TrimSpace(item.ScriptText) == "":
		return dto.Script{}, ErrScriptObrigatorio
	}

	normalizedType, ok := normalizeType(scriptType)
	if !ok {
		return dto.Script{}, ErrTipoInvalido
	}
	item.Type = normalizedType

	return item, nil
}
