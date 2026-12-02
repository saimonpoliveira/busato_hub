package datasource

import (
	"context"
	"strings"
	"time"

	"github.com/busato/hub/backend/internal/dto"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, params ListParams) ([]dto.Datasource, int, error) {
	return s.repo.List(ctx, params)
}

func (s *Service) Get(ctx context.Context, id int) (*dto.Datasource, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) TipoFonte(ctx context.Context, id int) (string, bool, error) {
	item, err := s.Get(ctx, id)
	if err != nil {
		return "", false, err
	}
	if item == nil {
		return "", false, nil
	}
	return item.Type, true, nil
}

func (s *Service) Create(ctx context.Context, req dto.DatasourceCreateRequest) (*dto.Datasource, error) {
	item, err := normalizeDatasource(req.Name, req.Type)
	if err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, item)
}

func (s *Service) Duplicate(ctx context.Context, id int) (*dto.Datasource, error) {
	source, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if source == nil {
		return nil, nil
	}
	return s.repo.Duplicate(ctx, id, copyName(source.Name))
}

func copyName(name string) string {
	const suffix = " (cópia)"
	base := strings.TrimSpace(name)
	if base == "" {
		base = "Fonte"
	}
	maxBase := 200 - len([]rune(suffix))
	runes := []rune(base)
	if len(runes) > maxBase {
		base = strings.TrimSpace(string(runes[:maxBase]))
	}
	return base + suffix
}

func (s *Service) Update(ctx context.Context, id int, req dto.DatasourceUpdateRequest) (bool, error) {
	item, err := normalizeDatasource(req.Name, req.Type)
	if err != nil {
		return false, err
	}
	return s.repo.Update(ctx, id, item)
}

func (s *Service) Delete(ctx context.Context, id int) (bool, error) {
	return s.repo.Delete(ctx, id)
}

// Test tenta acessar a fonte de dados com as propriedades cadastradas. A falha de
// acesso volta no resultado, não como erro: quem chamou precisa mostrá-la ao usuário.
func (s *Service) Test(ctx context.Context, id int) (*dto.DatasourceTestResult, error) {
	item, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, nil
	}

	props, err := s.repo.PropertyValues(ctx, id)
	if err != nil {
		return nil, err
	}

	started := time.Now()
	testErr := testDatasource(ctx, item.Type, props)
	result := &dto.DatasourceTestResult{ElapsedMS: time.Since(started).Milliseconds()}

	if testErr != nil {
		result.Message = redactSecrets(testErr.Error(), props)
		return result, nil
	}

	result.OK = true
	result.Message = testSuccessMessage(item.Type)
	return result, nil
}

func (s *Service) ListProperties(ctx context.Context, params PropertyListParams) ([]dto.DatasourceProperty, int, error) {
	return s.repo.ListProperties(ctx, params)
}

func (s *Service) GetProperty(ctx context.Context, id int) (*dto.DatasourceProperty, error) {
	return s.repo.GetProperty(ctx, id)
}

func (s *Service) CreateProperty(ctx context.Context, req dto.DatasourcePropertyCreateRequest) (*dto.DatasourceProperty, error) {
	property := strings.TrimSpace(req.Property)
	if property == "" {
		return nil, ErrPropriedadeObrigatoria
	}

	exists, err := s.repo.Exists(ctx, req.DatasourceID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrFonteInexistente
	}

	duplicated, err := s.repo.PropertyExists(ctx, req.DatasourceID, property, 0)
	if err != nil {
		return nil, err
	}
	if duplicated {
		return nil, ErrPropriedadeDuplicada
	}

	return s.repo.CreateProperty(ctx, dto.DatasourceProperty{
		DatasourceID: req.DatasourceID,
		Property:     property,
		Value:        req.Value,
		Encrypted:    req.Encrypted != nil && *req.Encrypted,
	})
}

func (s *Service) UpdateProperty(ctx context.Context, id int, req dto.DatasourcePropertyUpdateRequest) (bool, error) {
	property := strings.TrimSpace(req.Property)
	if property == "" {
		return false, ErrPropriedadeObrigatoria
	}

	current, err := s.repo.GetProperty(ctx, id)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, nil
	}

	encrypted := current.Encrypted
	if req.Encrypted != nil {
		encrypted = *req.Encrypted
	}

	// Propriedade vinda do modelo do tipo: só o valor pode mudar.
	if current.FromTemplate {
		property = current.Property
		encrypted = current.Encrypted
	} else {
		duplicated, err := s.repo.PropertyExists(ctx, current.DatasourceID, property, id)
		if err != nil {
			return false, err
		}
		if duplicated {
			return false, ErrPropriedadeDuplicada
		}
	}

	return s.repo.UpdateProperty(ctx, id, property, req.Value, encrypted)
}

func (s *Service) DeleteProperty(ctx context.Context, id int) (bool, error) {
	current, err := s.repo.GetProperty(ctx, id)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, nil
	}
	if current.FromTemplate {
		return false, ErrPropriedadeDoModelo
	}

	return s.repo.DeleteProperty(ctx, id)
}

func normalizeDatasource(name, dsType string) (dto.Datasource, error) {
	item := dto.Datasource{Name: strings.TrimSpace(name)}
	if item.Name == "" {
		return dto.Datasource{}, ErrNomeObrigatorio
	}

	normalized, ok := normalizeType(dsType)
	if !ok {
		return dto.Datasource{}, ErrTipoInvalido
	}
	item.Type = normalized

	return item, nil
}
