package pireqpar

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"github.com/busato/hub/backend/internal/apperrors"
	"github.com/busato/hub/backend/internal/config"
	"github.com/busato/hub/backend/internal/database"
	"github.com/busato/hub/backend/internal/dto"
	"github.com/joho/godotenv"
)

func TestUpdateBlockedByValorVinculadoIntegration(t *testing.T) {
	ctx, db, cleanup := connectPIReqParIntegrationDB(t)
	defer cleanup()

	var pcadreqCod string
	var parcela int
	err := db.QueryRowContext(ctx, `
		SELECT TOP 1 RTRIM(PCADREQ_COD), PARCELA
		FROM PIREQPAR
		WHERE ISNULL(VALOR_VINCULADO, 0) > 0
	`).Scan(&pcadreqCod, &parcela)
	if err == sql.ErrNoRows {
		t.Skip("nenhuma parcela com valor vinculado encontrada para o teste")
	}
	if err != nil {
		t.Fatalf("buscar parcela bloqueada: %v", err)
	}

	service := NewService(NewRepository())
	_, err = service.Update(ctx, pcadreqCod, parcela, dtoPIReqParUpdate())
	msg, ok := apperrors.OperationBlockedMessage(err)
	if !ok {
		t.Fatalf("esperava OperationBlockedError, obteve: %v", err)
	}
	if msg != BlockedUpdateParcelaVinculadaMessage {
		t.Fatalf("message=%q, want %q", msg, BlockedUpdateParcelaVinculadaMessage)
	}
}

func TestDeleteBlockedByValorVinculadoIntegration(t *testing.T) {
	ctx, db, cleanup := connectPIReqParIntegrationDB(t)
	defer cleanup()

	var pcadreqCod string
	var parcela int
	err := db.QueryRowContext(ctx, `
		SELECT TOP 1 RTRIM(PCADREQ_COD), PARCELA
		FROM PIREQPAR
		WHERE ISNULL(VALOR_VINCULADO, 0) > 0
	`).Scan(&pcadreqCod, &parcela)
	if err == sql.ErrNoRows {
		t.Skip("nenhuma parcela com valor vinculado encontrada para o teste")
	}
	if err != nil {
		t.Fatalf("buscar parcela bloqueada: %v", err)
	}

	service := NewService(NewRepository())
	_, err = service.Delete(ctx, pcadreqCod, parcela)
	msg, ok := apperrors.OperationBlockedMessage(err)
	if !ok {
		t.Fatalf("esperava OperationBlockedError, obteve: %v", err)
	}
	if msg != BlockedDeleteParcelaVinculadaMessage {
		t.Fatalf("message=%q, want %q", msg, BlockedDeleteParcelaVinculadaMessage)
	}
}

func connectPIReqParIntegrationDB(t *testing.T) (context.Context, *sql.DB, func()) {
	t.Helper()

	if os.Getenv("RUN_DB_INTEGRATION") != "1" {
		t.Skip("set RUN_DB_INTEGRATION=1 to run")
	}

	_ = godotenv.Load("../../../.env")
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config: %v", err)
	}

	db, err := database.Connect(cfg.Database)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}

	ctx := database.ContextWithDB(context.Background(), db)
	return ctx, db.DB, func() { _ = db.Close() }
}

func dtoPIReqParUpdate() dto.PIReqParUpdateRequest {
	valor := 1.0
	return dto.PIReqParUpdateRequest{Valor: &valor}
}
