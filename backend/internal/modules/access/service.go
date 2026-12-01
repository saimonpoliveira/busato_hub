package access

import (
	"context"
	"fmt"

	"github.com/busato/hub/backend/internal/dto"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListScreens(ctx context.Context) ([]dto.AppScreen, error) {
	return s.repo.ListScreens(ctx)
}

func (s *Service) ListModules(ctx context.Context) ([]dto.AppModule, error) {
	return s.repo.ListModules(ctx)
}

func (s *Service) GetUserAccess(ctx context.Context, userID string) (dto.UserScreenAccessResponse, error) {
	userID = normalizeUserID(userID)
	if userID == "" {
		return dto.UserScreenAccessResponse{}, fmt.Errorf("usuário inválido")
	}

	screenIDs, screenCodes, err := s.repo.ListUserScreenAccess(ctx, userID)
	if err != nil {
		return dto.UserScreenAccessResponse{}, err
	}

	screenIDs, screenCodes = ensureHomeScreenAccess(screenIDs, screenCodes)

	return dto.UserScreenAccessResponse{
		UserID:      userID,
		ScreenIDs:   screenIDs,
		ScreenCodes: screenCodes,
		Restricted:  true,
	}, nil
}

func (s *Service) SetUserAccess(ctx context.Context, userID string, screenIDs []int) error {
	userID = normalizeUserID(userID)
	if userID == "" {
		return fmt.Errorf("usuário inválido")
	}

	unique := make(map[int]struct{}, len(screenIDs)+1)
	normalized := make([]int, 0, len(screenIDs)+1)

	for _, screenID := range append(screenIDs, HomeScreenID) {
		if screenID <= 0 {
			continue
		}
		if _, exists := unique[screenID]; exists {
			continue
		}
		exists, err := s.repo.ScreenExists(ctx, screenID)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("tela %d não cadastrada", screenID)
		}
		unique[screenID] = struct{}{}
		normalized = append(normalized, screenID)
	}

	return s.repo.ReplaceUserScreenIDs(ctx, userID, normalized)
}

func (s *Service) GetMyAccess(ctx context.Context, userID string) (dto.MyScreenAccessResponse, error) {
	access, err := s.GetUserAccess(ctx, userID)
	if err != nil {
		return dto.MyScreenAccessResponse{}, err
	}
	return dto.MyScreenAccessResponse{
		ScreenIDs:   access.ScreenIDs,
		ScreenCodes: access.ScreenCodes,
		Restricted:  access.Restricted,
	}, nil
}
