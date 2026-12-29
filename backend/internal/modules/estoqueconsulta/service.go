package estoqueconsulta

import (
	"context"
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/config"
	"github.com/busato/hub/backend/internal/database"
	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
)

type Service struct {
	filtrosDB *sqlx.DB
	base      config.DatabaseConfig
	estoque   config.EstoqueConsultaConfig
}

func NewService(filtrosDB *sqlx.DB, base config.DatabaseConfig, estoque config.EstoqueConsultaConfig) *Service {
	return &Service{filtrosDB: filtrosDB, base: base, estoque: estoque}
}

func (s *Service) filtroUsuario(ctx context.Context, usuario string) (string, error) {
	filtros, err := buscarFiltrosAlmox(ctx, s.filtrosDB, s.estoque.FiltroDatabase, usuario)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrFiltroAlmox, err)
	}
	filtroAlmox, err := combinarFiltrosAlmox(filtros)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrFiltroAlmox, err)
	}
	return filtroAlmox, nil
}

func (s *Service) List(ctx context.Context, params ListParams) ([]dto.EstoqueSaldo, int, error) {
	filtroAlmox, err := s.filtroUsuario(ctx, params.Usuario)
	if err != nil {
		return nil, 0, err
	}
	params.FiltroAlmox = filtroAlmox
	params.FiltroDatabase = s.estoque.FiltroDatabase

	userDB, _ := database.FromContext(ctx)
	conn, err := openBIConnection(ctx, s.base, s.estoque, userDB)
	if err != nil {
		return nil, 0, err
	}
	defer func() { conn.Close() }()

	items, total, err := listar(ctx, conn.db, conn.from, params)
	if err != nil && !conn.own && (len(params.Grupos) > 0 || len(params.Subgrupos) > 0) && acessoNegado(err) {
		conn.Close()
		dbName := strings.TrimSpace(s.estoque.DatabaseName)
		if dbName == "" {
			dbName = "PSGA_BI"
		}
		conn, err = openBIFallback(ctx, s.base, s.estoque, dbName)
		if err != nil {
			return nil, 0, err
		}
		items, total, err = listar(ctx, conn.db, conn.from, params)
	}
	if err != nil {
		if viewAusente(err) {
			return nil, 0, ErrViewAusente
		}
		return nil, 0, fmt.Errorf("%s", conn.redactMessage(err.Error()))
	}
	if err := completarGrupos(ctx, s.filtrosDB, s.estoque.FiltroDatabase, items); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *Service) Almoxarifados(ctx context.Context, usuario string) ([]dto.EstoqueAlmox, error) {
	filtroAlmox, err := s.filtroUsuario(ctx, usuario)
	if err != nil {
		return nil, err
	}

	userDB, _ := database.FromContext(ctx)
	conn, err := openBIConnection(ctx, s.base, s.estoque, userDB)
	if err != nil {
		return nil, err
	}
	defer func() { conn.Close() }()

	items, err := listarAlmoxarifados(ctx, conn.db, conn.from, filtroAlmox)
	if err != nil && !conn.own && acessoNegado(err) {
		conn.Close()
		dbName := strings.TrimSpace(s.estoque.DatabaseName)
		if dbName == "" {
			dbName = "PSGA_BI"
		}
		conn, err = openBIFallback(ctx, s.base, s.estoque, dbName)
		if err != nil {
			return nil, err
		}
		items, err = listarAlmoxarifados(ctx, conn.db, conn.from, filtroAlmox)
	}
	if err != nil {
		if viewAusente(err) {
			return nil, ErrViewAusente
		}
		return nil, fmt.Errorf("%s", conn.redactMessage(err.Error()))
	}
	return items, nil
}

func (s *Service) Grupos(ctx context.Context) ([]dto.EstoqueGrupo, error) {
	return listarGrupos(ctx, s.filtrosDB, s.estoque.FiltroDatabase)
}

func (s *Service) Subgrupos(ctx context.Context, grupos []string) ([]dto.EstoqueSubgrupo, error) {
	return listarSubgrupos(ctx, s.filtrosDB, s.estoque.FiltroDatabase, grupos)
}
