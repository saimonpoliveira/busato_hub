package dashboard

import (
	"github.com/busato/hub/backend/internal/dto"
)

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) GetInfo() *dto.DashboardResponse {
	return &dto.DashboardResponse{
		Title:       "Busato Hub",
		Description: "Ferramenta de apoio ao ERP",
	}
}
