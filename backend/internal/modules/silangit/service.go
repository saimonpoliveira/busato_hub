package silangit

import (
	"context"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListByObj(ctx context.Context, objKey string) ([]dto.SilangitItem, error) {
	return s.repo.ListByObj(ctx, strings.TrimSpace(objKey))
}
