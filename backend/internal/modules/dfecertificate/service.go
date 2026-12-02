package dfecertificate

import (
	"context"
	"encoding/base64"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/busato/hub/backend/internal/secrets"
)

const (
	maxApelidoLen = 100
	maxSenhaLen   = 200
	maxFileBytes  = 2 * 1024 * 1024
)

type Service struct {
	repo   *Repository
	cipher *secrets.Cipher
}

func NewService(repo *Repository, cipher *secrets.Cipher) *Service {
	return &Service{repo: repo, cipher: cipher}
}

func (s *Service) List(ctx context.Context, params ListParams) ([]dto.DfeCertificate, int, error) {
	return s.repo.List(ctx, params)
}

func (s *Service) Get(ctx context.Context, id int) (*dto.DfeCertificate, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, req dto.DfeCertificateWriteRequest) (*dto.DfeCertificate, error) {
	apelido, err := normalizeApelido(req.Apelido)
	if err != nil {
		return nil, err
	}
	fileName, fileContent, err := s.encodeFile(req.FileName, req.FileContent, true)
	if err != nil {
		return nil, err
	}
	password, err := s.encodePassword(req.Senha, true)
	if err != nil {
		return nil, err
	}

	return s.repo.Create(ctx, storedCertificate{
		Apelido:     apelido,
		FileName:    fileName,
		FileContent: fileContent,
		Password:    password,
	})
}

func (s *Service) Update(ctx context.Context, id int, req dto.DfeCertificateWriteRequest) (bool, error) {
	current, err := s.repo.getStored(ctx, id)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, nil
	}

	apelido, err := normalizeApelido(req.Apelido)
	if err != nil {
		return false, err
	}

	fileName := current.FileName
	fileContent := current.FileContent
	if strings.TrimSpace(req.FileContent) != "" {
		fileName, fileContent, err = s.encodeFile(req.FileName, req.FileContent, true)
		if err != nil {
			return false, err
		}
	}

	password := current.Password
	if strings.TrimSpace(req.Senha) != "" {
		password, err = s.encodePassword(req.Senha, true)
		if err != nil {
			return false, err
		}
	}

	return s.repo.Update(ctx, storedCertificate{
		ID:          id,
		Apelido:     apelido,
		FileName:    fileName,
		FileContent: fileContent,
		Password:    password,
	})
}

func (s *Service) Delete(ctx context.Context, id int) (bool, error) {
	current, err := s.repo.Get(ctx, id)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, nil
	}
	used, err := s.repo.InUse(ctx, id)
	if err != nil {
		return false, err
	}
	if used {
		return false, ErrCertificadoEmUso
	}
	return s.repo.Delete(ctx, id)
}

func normalizeApelido(value string) (string, error) {
	apelido := strings.TrimSpace(value)
	switch {
	case apelido == "":
		return "", ErrApelidoObrigatorio
	case len([]rune(apelido)) > maxApelidoLen:
		return "", ErrApelidoMuitoLongo
	default:
		return apelido, nil
	}
}

func (s *Service) encodePassword(value string, required bool) (string, error) {
	password := strings.TrimSpace(value)
	switch {
	case password == "" && required:
		return "", ErrSenhaObrigatoria
	case len([]rune(password)) > maxSenhaLen:
		return "", ErrSenhaMuitoLonga
	case password == "":
		return "", nil
	}

	encrypted, err := s.cipher.Encrypt(password)
	if err != nil {
		return "", err
	}
	return encrypted, nil
}

func (s *Service) encodeFile(name, content string, required bool) (string, string, error) {
	fileName := strings.TrimSpace(name)
	raw, err := decodeFile(content)
	if err != nil {
		return "", "", err
	}
	if len(raw) == 0 {
		if required {
			return "", "", ErrArquivoObrigatorio
		}
		return "", "", nil
	}
	if fileName == "" {
		return "", "", ErrArquivoObrigatorio
	}

	encrypted, err := s.cipher.Encrypt(base64.StdEncoding.EncodeToString(raw))
	if err != nil {
		return "", "", err
	}
	return fileName, encrypted, nil
}

func decodeFile(content string) ([]byte, error) {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		return nil, nil
	}
	raw, err := base64.StdEncoding.DecodeString(trimmed)
	if err != nil {
		return nil, ErrArquivoInvalido
	}
	if len(raw) > maxFileBytes {
		return nil, ErrArquivoMuitoGrande
	}
	return raw, nil
}
