package silangit

import (
	"context"
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/database"
	"github.com/busato/hub/backend/internal/dto"
	"github.com/jmoiron/sqlx"
)

const listByObjQuery = `
	SELECT RTRIM(OBJ) AS OBJ_KEY,
		[INDEX] AS ORDINATION,
		RTRIM(ITEM_SAVE) AS ITEM_SAVE,
		RTRIM(LABEL) AS LABEL,
		RTRIM(ITEM_SAVE) + ' - ' + RTRIM(LABEL) AS ID_AND_LABEL
	FROM SILANGIT
	WHERE RTRIM(OBJ) = @p1
	ORDER BY [INDEX]
`

type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) db(ctx context.Context) (*sqlx.DB, error) {
	return database.FromContext(ctx)
}

func (r *Repository) ListByObj(ctx context.Context, objKey string) ([]dto.SilangitItem, error) {
	db, err := r.db(ctx)
	if err != nil {
		return nil, err
	}

	var items []dto.SilangitItem
	if err := db.SelectContext(ctx, &items, listByObjQuery, strings.TrimSpace(objKey)); err != nil {
		return nil, fmt.Errorf("listar SILANGIT: %w", err)
	}
	if items == nil {
		items = []dto.SilangitItem{}
	}
	return items, nil
}
