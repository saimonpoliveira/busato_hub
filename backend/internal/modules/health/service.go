package health

import (
	"context"

	"github.com/busato/hub/backend/internal/dto"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Check(ctx context.Context) (*dto.HealthResponse, error) {
	if err := s.repo.Ping(ctx); err != nil {
		return &dto.HealthResponse{
			Status:   "degraded",
			Database: "disconnected",
			Driver:   s.repo.Driver(),
		}, err
	}

	return &dto.HealthResponse{
		Status:   "ok",
		Database: "connected",
		Driver:   s.repo.Driver(),
	}, nil
}
