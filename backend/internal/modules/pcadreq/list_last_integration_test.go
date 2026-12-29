package pcadreq

import (
	"context"
	"os"
	"testing"

	"github.com/busato/hub/backend/internal/config"
	"github.com/busato/hub/backend/internal/database"
	"github.com/joho/godotenv"
)

func TestListLastIntegration(t *testing.T) {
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

	items, _, err := repo.List(ctx, ListParams{
		Page:      1,
		PageSize:  1,
		SkipCount: true,
		LastPage:  true,
	})
	if err != nil {
		t.Fatalf("list last: %v", err)
	}

	if len(items) == 0 {
		t.Fatal("expected at least one item")
	}

	t.Logf("last cod=%q", items[0].PCadReqCod)
}
