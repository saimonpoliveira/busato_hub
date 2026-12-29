package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	erpauth "github.com/busato/hub/backend/internal/auth"
	"github.com/busato/hub/backend/internal/config"
	"github.com/busato/hub/backend/internal/database"
	"github.com/jmoiron/sqlx"
)

var ErrInvalidCredentials = errors.New("usuário ou senha inválidos")
var ErrDatabaseLogin = errors.New("não foi possível conectar ao banco com este usuário")

type Service struct {
	repo      *Repository
	userPool  *database.UserPool
	dbCfg     config.DatabaseConfig
	jwtSecret string
	jwtTTL    time.Duration
}

func NewService(
	repo *Repository,
	userPool *database.UserPool,
	dbCfg config.DatabaseConfig,
	jwtSecret string,
	jwtTTL time.Duration,
) *Service {
	return &Service{
		repo:      repo,
		userPool:  userPool,
		dbCfg:     dbCfg,
		jwtSecret: jwtSecret,
		jwtTTL:    jwtTTL,
	}
}

func (s *Service) Login(ctx context.Context, id, password string) (string, string, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return "", "", err
	}
	if user == nil {
		return "", "", ErrInvalidCredentials
	}

	passwordOK := erpauth.VerifyPassword(password, user.PWD)
	userDB, connectErr := s.connectUserDatabase(user.ID, id, password, user.PWD)
	if connectErr != nil {
		if passwordOK {
			return "", "", connectErr
		}
		return "", "", ErrInvalidCredentials
	}

	if !passwordOK {
		_ = userDB.Close()
		return "", "", ErrInvalidCredentials
	}

	s.userPool.Set(user.ID, userDB)

	token, err := erpauth.IssueToken(s.jwtSecret, user.ID, s.jwtTTL)
	if err != nil {
		s.userPool.Remove(user.ID)
		return "", "", err
	}
	return token, user.ID, nil
}

func (s *Service) connectUserDatabase(canonicalID, loginID, password, storedPWD string) (*sqlx.DB, error) {
	loginIDs := sqlLoginCandidates(s.dbCfg.Name, canonicalID, loginID)
	passwords := sqlPasswordCandidates(password, storedPWD)

	var lastErr error
	for _, userID := range loginIDs {
		for _, candidate := range passwords {
			userDB, err := database.ConnectForUser(s.dbCfg, userID, candidate)
			if err == nil {
				return userDB, nil
			}
			lastErr = err
		}
	}

	if lastErr != nil {
		return nil, fmt.Errorf("%w: %v", ErrDatabaseLogin, lastErr)
	}
	return nil, ErrDatabaseLogin
}

// erpSQLLoginName monta o login SQL do ERP: {base_em_minúsculas}.{id_em_minúsculas}.
func erpSQLLoginName(databaseName, userID string) string {
	db := strings.ToLower(strings.TrimSpace(databaseName))
	id := strings.ToLower(strings.TrimSpace(userID))
	if db == "" || id == "" {
		return ""
	}
	return db + "." + id
}

func sqlLoginCandidates(databaseName, canonicalID, loginID string) []string {
	candidates := []string{
		erpSQLLoginName(databaseName, canonicalID),
		erpSQLLoginName(databaseName, loginID),
		canonicalID,
		loginID,
	}
	for _, id := range []string{canonicalID, loginID} {
		if id == "" {
			continue
		}
		candidates = append(candidates, strings.ToLower(id))
		candidates = append(candidates, strings.ToUpper(id))
	}
	return uniqueNonEmpty(candidates...)
}

func sqlPasswordCandidates(password, storedPWD string) []string {
	passwords := uniqueNonEmpty(password)
	if decrypted := erpauth.DecryptDBPassword(storedPWD); decrypted != "" {
		passwords = append(passwords, decrypted)
	}
	return uniqueNonEmpty(passwords...)
}

func uniqueNonEmpty(values ...string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}

func (s *Service) ValidateToken(token string) (string, error) {
	claims, err := erpauth.ParseToken(s.jwtSecret, token)
	if err != nil {
		return "", err
	}
	return claims.UserID, nil
}
