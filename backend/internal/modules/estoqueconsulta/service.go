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
	return s.consultar(ctx, params, false)
}

func (s *Service) Export(ctx context.Context, params ListParams) ([]dto.EstoqueSaldo, error) {
	items, _, err := s.consultar(ctx, params, true)
	return items, err
}

func paramsDetalhes(usuario, produto string) ListParams {
	return ListParams{
		Usuario:       usuario,
		Produto:       produto,
		Situacao:      "todos",
		Visao:         "almoxarifados",
		DetalhesAlmox: true,
	}
}

func filtroAlmoxConsulta(params ListParams, filtroUsuario string) string {
	filtro := strings.TrimSpace(filtroUsuario)
	if !params.DetalhesAlmox || filtro == "" {
		return filtro
	}
	return "((" + filtro + ") OR (ISNULL(SALDO_PSGA, 0) <> 0 OR ISNULL(SALDO_FHO, 0) <> 0 OR ISNULL(SALDO_TOTAL, 0) <> 0))"
}

func (s *Service) Detalhes(ctx context.Context, usuario, produto string) ([]dto.EstoqueSaldo, error) {
	items, _, err := s.consultar(ctx, paramsDetalhes(usuario, produto), true)
	return items, err
}

func (s *Service) consultar(ctx context.Context, params ListParams, todos bool) ([]dto.EstoqueSaldo, int, error) {
	filtroAlmox, err := s.filtroUsuario(ctx, params.Usuario)
	if err != nil {
		return nil, 0, err
	}
	params.FiltroAlmox = filtroAlmoxConsulta(params, filtroAlmox)
	params.FiltroDatabase = s.estoque.FiltroDatabase

	userDB, _ := database.FromContext(ctx)
	conn, err := openBIConnection(ctx, s.base, s.estoque, userDB)
	if err != nil {
		return nil, 0, err
	}
	defer func() { conn.Close() }()

	items, total, err := lerConsulta(ctx, conn, params, todos)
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
		items, total, err = lerConsulta(ctx, conn, params, todos)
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

func lerConsulta(ctx context.Context, conn *biConnection, params ListParams, todos bool) ([]dto.EstoqueSaldo, int, error) {
	if todos {
		items, err := listarTodos(ctx, conn.db, conn.from, params)
		return items, len(items), err
	}
	return listar(ctx, conn.db, conn.from, params)
}

func (s *Service) Almoxarifados(ctx context.Context, usuario string) ([]dto.EstoqueAlmox, error) {
	return s.almoxarifados(ctx, ListParams{Usuario: usuario}, false)
}

func (s *Service) AlmoxarifadosRelacionados(ctx context.Context, params ListParams) ([]dto.EstoqueAlmox, error) {
	return s.almoxarifados(ctx, params, true)
}

func (s *Service) almoxarifados(ctx context.Context, params ListParams, relacionados bool) ([]dto.EstoqueAlmox, error) {
	filtroAlmox, err := s.filtroUsuario(ctx, params.Usuario)
	if err != nil {
		return nil, err
	}
	params.FiltroAlmox = filtroAlmox
	params.FiltroDatabase = s.estoque.FiltroDatabase

	userDB, _ := database.FromContext(ctx)
	conn, err := openBIConnection(ctx, s.base, s.estoque, userDB)
	if err != nil {
		return nil, err
	}
	defer func() { conn.Close() }()

	items, err := lerAlmoxarifadosConsulta(ctx, conn, params, relacionados)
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
		items, err = lerAlmoxarifadosConsulta(ctx, conn, params, relacionados)
	}
	if err != nil {
		if viewAusente(err) {
			return nil, ErrViewAusente
		}
		return nil, fmt.Errorf("%s", conn.redactMessage(err.Error()))
	}
	return items, nil
}

func lerAlmoxarifadosConsulta(ctx context.Context, conn *biConnection, params ListParams, relacionados bool) ([]dto.EstoqueAlmox, error) {
	if relacionados {
		return listarAlmoxarifadosRelacionados(ctx, conn.db, conn.from, params)
	}
	return listarAlmoxarifados(ctx, conn.db, conn.from, params.FiltroAlmox)
}

func (s *Service) Grupos(ctx context.Context) ([]dto.EstoqueGrupo, error) {
	return listarGrupos(ctx, s.filtrosDB, s.estoque.FiltroDatabase)
}

func (s *Service) GruposRelacionados(ctx context.Context, params ListParams) ([]dto.EstoqueGrupo, error) {
	filtroAlmox, err := s.filtroUsuario(ctx, params.Usuario)
	if err != nil {
		return nil, err
	}
	params.FiltroAlmox = filtroAlmox
	params.FiltroDatabase = s.estoque.FiltroDatabase

	userDB, _ := database.FromContext(ctx)
	conn, err := openBIConnection(ctx, s.base, s.estoque, userDB)
	if err != nil {
		return nil, err
	}
	defer func() { conn.Close() }()

	items, err := listarGruposRelacionados(ctx, conn.db, conn.from, s.estoque.FiltroDatabase, params)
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
		items, err = listarGruposRelacionados(ctx, conn.db, conn.from, s.estoque.FiltroDatabase, params)
	}
	if err != nil {
		if viewAusente(err) {
			return nil, ErrViewAusente
		}
		return nil, fmt.Errorf("%s", conn.redactMessage(err.Error()))
	}
	return items, nil
}

func (s *Service) Subgrupos(ctx context.Context, grupos []string) ([]dto.EstoqueSubgrupo, error) {
	return listarSubgrupos(ctx, s.filtrosDB, s.estoque.FiltroDatabase, grupos)
}
