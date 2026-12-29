package preferences

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrEmptyPreferences = errors.New("nenhuma preferência informada")
	ErrInvalidThemeMode = errors.New("theme_mode deve ser light ou dark")
)

const PrefThemeMode = "theme_mode"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Get(ctx context.Context, userID string) (map[string]string, error) {
	prefs, err := s.repo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if prefs == nil {
		prefs = map[string]string{}
	}
	return prefs, nil
}

func (s *Service) Update(ctx context.Context, userID string, prefs map[string]string) (map[string]string, error) {
	if len(prefs) == 0 {
		return nil, ErrEmptyPreferences
	}

	normalized := make(map[string]string, len(prefs))
	for key, value := range prefs {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		normalizedValue, err := normalizePreference(key, value)
		if err != nil {
			return nil, err
		}
		normalized[key] = normalizedValue
	}

	if len(normalized) == 0 {
		return nil, ErrEmptyPreferences
	}

	if err := s.repo.UpsertMany(ctx, userID, normalized); err != nil {
		return nil, err
	}

	return s.repo.ListByUser(ctx, userID)
}

func normalizePreference(key, value string) (string, error) {
	value = strings.TrimSpace(value)
	switch key {
	case PrefThemeMode:
		mode := strings.ToLower(value)
		if mode != "light" && mode != "dark" {
			return "", ErrInvalidThemeMode
		}
		return mode, nil
	default:
		if value == "" {
			return "", fmt.Errorf("valor inválido para preferência %q", key)
		}
		return value, nil
	}
}
