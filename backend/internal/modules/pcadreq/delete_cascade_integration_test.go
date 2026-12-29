package pcadreq

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/busato/hub/backend/internal/config"
	"github.com/busato/hub/backend/internal/database"
	"github.com/busato/hub/backend/internal/dto"
	"github.com/busato/hub/backend/internal/modules/pireqpar"
	"github.com/busato/hub/backend/internal/modules/pitenreq"
	"github.com/joho/godotenv"
)

func connectDeleteCascadeIntegrationDB(t *testing.T) (context.Context, *sql.DB, func()) {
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

func newDeleteCascadeService() *Service {
	return NewService(NewRepository(), pitenreq.NewRepository(), pireqpar.NewRepository())
}

func TestDeleteCascadeBlockedByValorVinculadoIntegration(t *testing.T) {
	ctx, db, cleanup := connectDeleteCascadeIntegrationDB(t)
	defer cleanup()

	var pcadreqCod string
	err := db.QueryRowContext(ctx, `
		SELECT TOP 1 RTRIM(PCADREQ_COD)
		FROM PIREQPAR
		WHERE ISNULL(VALOR_VINCULADO, 0) > 0
	`).Scan(&pcadreqCod)
	if err == sql.ErrNoRows {
		t.Skip("nenhuma parcela com valor vinculado encontrada para o teste")
	}
	if err != nil {
		t.Fatalf("buscar requisição bloqueada: %v", err)
	}

	service := newDeleteCascadeService()
	err = service.DeleteCascade(ctx, pcadreqCod)
	msg, ok := DeleteBlockedMessage(err)
	if !ok {
		t.Fatalf("esperava DeleteBlockedError, obteve: %v", err)
	}
	if msg != DeleteBlockedParcelaVinculadaMessage {
		t.Fatalf("message=%q, want %q", msg, DeleteBlockedParcelaVinculadaMessage)
	}

	var remaining int
	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM PCADREQ WHERE RTRIM(PCADREQ_COD) = RTRIM(@p1)
	`, pcadreqCod).Scan(&remaining); err != nil {
		t.Fatalf("verificar PCADREQ após bloqueio: %v", err)
	}
	if remaining != 1 {
		t.Fatalf("requisição %q não deveria ter sido excluída", pcadreqCod)
	}
}

func TestDeleteCascadeSuccessIntegration(t *testing.T) {
	ctx, db, cleanup := connectDeleteCascadeIntegrationDB(t)
	defer cleanup()

	var spessoasCod, sprodutoCod string
	if err := db.QueryRowContext(ctx, `
		SELECT TOP 1 RTRIM(p.SPESSOAS_COD), RTRIM(i.SPRODUTO_COD)
		FROM PCADREQ p
		INNER JOIN PITENREQ i ON i.PCADREQ_COD = p.PCADREQ_COD
		WHERE RTRIM(p.SPESSOAS_COD) <> ''
		  AND RTRIM(i.SPRODUTO_COD) <> ''
	`).Scan(&spessoasCod, &sprodutoCod); err == sql.ErrNoRows {
		t.Skip("nenhum par SPESSOAS/SPRODUTO encontrado para montar dados de teste")
	} else if err != nil {
		t.Fatalf("buscar referências: %v", err)
	}

	testCod := fmt.Sprintf("T%07d", time.Now().UnixNano()%10_000_000)
	t.Cleanup(func() {
		_, _ = db.ExecContext(ctx, "DELETE FROM PIREQPAR WHERE PCADREQ_COD = @p1", testCod)
		_, _ = db.ExecContext(ctx, "DELETE FROM PITENREQ WHERE PCADREQ_COD = @p1", testCod)
		_, _ = db.ExecContext(ctx, "DELETE FROM PCADREQ WHERE PCADREQ_COD = @p1", testCod)
	})

	pcadreqRepo := NewRepository()
	if err := pcadreqRepo.Create(ctx, dto.PCadReqCreateRequest{
		PCadReqCod:  testCod,
		SPessoasCod: spessoasCod,
		Status:      "A",
	}); err != nil {
		t.Fatalf("criar PCADREQ de teste: %v", err)
	}

	pitenreqRepo := pitenreq.NewRepository()
	qtde := 1.0
	total := 10.0
	if err := pitenreqRepo.Create(ctx, dto.PItenReqCreateRequest{
		PCadReqCod:  testCod,
		Seq:         1,
		SProdutoCod: sprodutoCod,
		Qtde:        &qtde,
		Total:       &total,
	}); err != nil {
		t.Fatalf("criar PITENREQ de teste: %v", err)
	}

	pireqparRepo := pireqpar.NewRepository()
	valor := 10.0
	if err := pireqparRepo.Create(ctx, dto.PIReqParCreateRequest{
		PCadReqCod: testCod,
		Parcela:    1,
		Valor:      &valor,
	}); err != nil {
		t.Fatalf("criar PIREQPAR de teste: %v", err)
	}

	service := newDeleteCascadeService()
	if err := service.DeleteCascade(ctx, testCod); err != nil {
		t.Fatalf("DeleteCascade: %v", err)
	}

	for _, table := range []string{"PIREQPAR", "PITENREQ", "PCADREQ"} {
		var count int
		if err := db.QueryRowContext(ctx, fmt.Sprintf(`
			SELECT COUNT(*) FROM %s WHERE RTRIM(PCADREQ_COD) = RTRIM(@p1)
		`, table), testCod).Scan(&count); err != nil {
			t.Fatalf("verificar %s: %v", table, err)
		}
		if count != 0 {
			t.Fatalf("esperava 0 registros em %s para %q, obteve %d", table, testCod, count)
		}
	}
}
