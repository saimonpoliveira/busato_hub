package pcadreq

import (
	"context"
	"os"
	"testing"

	"github.com/busato/hub/backend/internal/config"
	"github.com/busato/hub/backend/internal/database"
	"github.com/joho/godotenv"
)

func TestListSearchByCodIntegration(t *testing.T) {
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

	items, total, err := repo.List(ctx, ListParams{
		Page:     1,
		PageSize: 20,
		Search:   "0000048",
	})
	if err != nil {
		t.Fatalf("list search: %v", err)
	}

	t.Logf("total=%d items=%d", total, len(items))
	for _, item := range items {
		t.Logf("cod=%q", item.PCadReqCod)
	}

	got, err := repo.Get(ctx, "0000048")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got == nil {
		t.Fatal("get returned nil for 0000048")
	}
	t.Logf("get cod=%q", got.PCadReqCod)
}
