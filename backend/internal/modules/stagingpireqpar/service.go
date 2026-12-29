package stagingpireqpar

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

func (s *Service) Load(ctx context.Context, userID, pcadreqCod string) error {
	return s.repo.LoadFromERP(ctx, strings.TrimSpace(userID), strings.TrimSpace(pcadreqCod))
}

func (s *Service) List(ctx context.Context, userID, pcadreqCod string) ([]dto.StagingPIReqPar, error) {
	return s.repo.ListByUserAndReq(ctx, strings.TrimSpace(userID), strings.TrimSpace(pcadreqCod))
}

func (s *Service) Create(ctx context.Context, userID, pcadreqCod string) (*dto.StagingPIReqPar, error) {
	return s.repo.Create(ctx, strings.TrimSpace(userID), strings.TrimSpace(pcadreqCod))
}

func (s *Service) Update(ctx context.Context, userID string, recnum int, req dto.StagingPIReqParUpdateRequest) (bool, error) {
	return s.repo.Update(ctx, strings.TrimSpace(userID), recnum, req)
}

func (s *Service) Delete(ctx context.Context, userID string, recnum int) (bool, error) {
	return s.repo.Delete(ctx, strings.TrimSpace(userID), recnum)
}

func (s *Service) Apply(ctx context.Context, userID, pcadreqCod string) (dto.StagingPIReqParApplyResponse, error) {
	userID = strings.TrimSpace(userID)
	pcadreqCod = strings.TrimSpace(pcadreqCod)

	updated, inserted, deleted, err := s.repo.ApplyToERP(ctx, userID, pcadreqCod)
	if err != nil {
		return dto.StagingPIReqParApplyResponse{}, err
	}

	return dto.StagingPIReqParApplyResponse{
		Updated:  updated,
		Inserted: inserted,
		Deleted:  deleted,
		Message:  "ajustes aplicados",
	}, nil
}
