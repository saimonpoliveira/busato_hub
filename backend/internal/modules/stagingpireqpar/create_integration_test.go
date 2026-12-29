package stagingpireqpar

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"github.com/busato/hub/backend/internal/config"
	"github.com/busato/hub/backend/internal/database"
	"github.com/joho/godotenv"
)

func TestCreateStagingCopiesPCadReqFieldsIntegration(t *testing.T) {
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
	defer db.Close()

	ctx := database.ContextWithDB(context.Background(), db)
	repo := NewRepository()

	const userID = "TEST.USER"
	const pcadreqCod = "0000048"

	_, _ = db.ExecContext(ctx, `
		DELETE FROM BUSATO_STAGING_PIREQPAR
		WHERE SUSR_ID = @p1 AND RTRIM(PIREQPAR_PCADREQ_COD) = @p2
	`, userID, pcadreqCod)

	var scadind, spessoas sql.NullString
	var vlrIndice sql.NullFloat64
	if err := db.QueryRowContext(ctx, `
		SELECT RTRIM(SCADIND_COD), VLR_INDICE, RTRIM(SPESSOAS_COD)
		FROM PCADREQ
		WHERE RTRIM(PCADREQ_COD) = @p1
	`, pcadreqCod).Scan(&scadind, &vlrIndice, &spessoas); err != nil {
		t.Fatalf("buscar PCADREQ: %v", err)
	}

	item, err := repo.Create(ctx, userID, pcadreqCod)
	if err != nil {
		t.Fatalf("create staging: %v", err)
	}

	var cindice, codFornec sql.NullString
	var valorIndice sql.NullFloat64
	err = db.QueryRowContext(ctx, `
		SELECT RTRIM(PIREQPAR_CINDICE), PIREQPAR_VALOR_INDICE, RTRIM(PIREQPAR_COD_FORNEC)
		FROM BUSATO_STAGING_PIREQPAR
		WHERE RECNUM = @p1
	`, item.Recnum).Scan(&cindice, &valorIndice, &codFornec)
	if err != nil {
		t.Fatalf("buscar staging criado: %v", err)
	}

	if scadind.Valid && cindice.String != scadind.String {
		t.Fatalf("PIREQPAR_CINDICE=%q, esperado %q", cindice.String, scadind.String)
	}
	if spessoas.Valid && codFornec.String != spessoas.String {
		t.Fatalf("PIREQPAR_COD_FORNEC=%q, esperado %q", codFornec.String, spessoas.String)
	}
	if vlrIndice.Valid && (!valorIndice.Valid || valorIndice.Float64 != vlrIndice.Float64) {
		t.Fatalf("PIREQPAR_VALOR_INDICE=%v, esperado %v", valorIndice, vlrIndice.Float64)
	}

	_, _ = db.ExecContext(ctx, `
		DELETE FROM BUSATO_STAGING_PIREQPAR
		WHERE RECNUM = @p1
	`, item.Recnum)
}
