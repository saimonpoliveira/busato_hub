package datasource

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/busato/hub/backend/internal/secrets"
	"github.com/jmoiron/sqlx"
)

const datasourceSelectFields = `id, name, type`

// Propriedades marcadas como encrypted não têm o valor exposto pela API.
const propertySelectFields = `
	id,
	datasource_id,
	property,
	CASE WHEN encrypted = 1 THEN NULL ELSE value END AS value,
	encrypted,
	CASE WHEN value IS NOT NULL AND value <> '' THEN 1 ELSE 0 END AS has_value,
	from_template
`

type ListParams struct {
	Page     int
	PageSize int
	Search   string
}

type PropertyListParams struct {
	Page         int
	PageSize     int
	DatasourceID int
}

type propertyRow struct {
	ID           int            `db:"id"`
	DatasourceID int            `db:"datasource_id"`
	Property     string         `db:"property"`
	Value        sql.NullString `db:"value"`
	Encrypted    int            `db:"encrypted"`
	HasValue     int            `db:"has_value"`
	FromTemplate int            `db:"from_template"`
}

func mapPropertyRow(row propertyRow) dto.DatasourceProperty {
	item := dto.DatasourceProperty{
		ID:           row.ID,
		DatasourceID: row.DatasourceID,
		Property:     row.Property,
		Encrypted:    row.Encrypted == 1,
		HasValue:     row.HasValue == 1,
		FromTemplate: row.FromTemplate == 1,
	}
	if row.Value.Valid {
		value := row.Value.String
		item.Value = &value
	}
	return item
}

func normalizePaging(page, pageSize int) (int, int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	return page, pageSize, (page - 1) * pageSize
}

type Repository struct {
	db     *sqlx.DB
	cipher *secrets.Cipher
}

func NewRepository(db *sqlx.DB, cipher *secrets.Cipher) *Repository {
	return &Repository{db: db, cipher: cipher}
}

func (r *Repository) List(ctx context.Context, params ListParams) ([]dto.Datasource, int, error) {
	_, pageSize, offset := normalizePaging(params.Page, params.PageSize)

	where := ""
	var filterArgs []any
	if search := strings.TrimSpace(params.Search); search != "" {
		where = ` WHERE name LIKE ? OR type LIKE ?`
		term := "%" + search + "%"
		filterArgs = append(filterArgs, term, term)
	}

	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM z_datasource`+where, filterArgs...); err != nil {
		return nil, 0, fmt.Errorf("contar z_datasource: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT %s
		FROM z_datasource%s
		ORDER BY name
		LIMIT ? OFFSET ?
	`, datasourceSelectFields, where)

	args := append(append([]any{}, filterArgs...), pageSize, offset)

	items := []dto.Datasource{}
	if err := r.db.SelectContext(ctx, &items, query, args...); err != nil {
		return nil, 0, fmt.Errorf("listar z_datasource: %w", err)
	}
	return items, total, nil
}

func (r *Repository) Get(ctx context.Context, id int) (*dto.Datasource, error) {
	var item dto.Datasource
	query := fmt.Sprintf(`SELECT %s FROM z_datasource WHERE id = ?`, datasourceSelectFields)
	if err := r.db.GetContext(ctx, &item, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar fonte de dados: %w", err)
	}
	return &item, nil
}

// Create já grava as propriedades modelo do tipo escolhido (z_properties_datasource).
func (r *Repository) Create(ctx context.Context, item dto.Datasource) (*dto.Datasource, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("iniciar transação da fonte de dados: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	result, err := tx.ExecContext(ctx, `
		INSERT INTO z_datasource (name, type)
		VALUES (?, ?)
	`, item.Name, item.Type)
	if err != nil {
		return nil, fmt.Errorf("inserir fonte de dados: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obter id da fonte de dados inserida: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO z_datasource_property (datasource_id, property, value, encrypted, from_template)
		SELECT ?, property, value, encrypted, 1
		FROM z_properties_datasource
		WHERE type = ?
	`, id, item.Type); err != nil {
		return nil, fmt.Errorf("copiar propriedades modelo da fonte de dados: %w", err)
	}

	// O modelo guarda valores em texto puro; ao copiar, os protegidos são cifrados.
	if err := encryptPlainProtectedValues(ctx, tx, r.cipher, `datasource_id = ?`, id); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("confirmar criação da fonte de dados: %w", err)
	}

	return r.Get(ctx, int(id))
}

// Duplicate cria outra fonte com o mesmo tipo e as mesmas propriedades, inclusive
// valores protegidos, sem cifrar de novo o que já está cifrado.
func (r *Repository) Duplicate(ctx context.Context, id int, name string) (*dto.Datasource, error) {
	source, err := r.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if source == nil {
		return nil, nil
	}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("iniciar duplicação da fonte de dados: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	result, err := tx.ExecContext(ctx, `
		INSERT INTO z_datasource (name, type)
		VALUES (?, ?)
	`, name, source.Type)
	if err != nil {
		return nil, fmt.Errorf("inserir fonte de dados duplicada: %w", err)
	}
	newID, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obter id da fonte de dados duplicada: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO z_datasource_property (datasource_id, property, value, encrypted, from_template)
		SELECT ?, property, value, encrypted, from_template
		FROM z_datasource_property
		WHERE datasource_id = ?
	`, newID, id); err != nil {
		return nil, fmt.Errorf("copiar propriedades da fonte de dados: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("confirmar duplicação da fonte de dados: %w", err)
	}
	return r.Get(ctx, int(newID))
}

func (r *Repository) Update(ctx context.Context, id int, item dto.Datasource) (bool, error) {
	result, err := r.db.ExecContext(ctx, `
		UPDATE z_datasource
		SET name = ?, type = ?
		WHERE id = ?
	`, item.Name, item.Type, id)
	if err != nil {
		return false, fmt.Errorf("atualizar fonte de dados: %w", err)
	}
	return rowsAffected(result, "atualização da fonte de dados")
}

// Delete remove também as propriedades, via ON DELETE CASCADE.
func (r *Repository) Delete(ctx context.Context, id int) (bool, error) {
	result, err := r.db.ExecContext(ctx, `DELETE FROM z_datasource WHERE id = ?`, id)
	if err != nil {
		if strings.Contains(err.Error(), "FOREIGN KEY constraint failed") {
			return false, ErrFonteEmUso
		}
		return false, fmt.Errorf("excluir fonte de dados: %w", err)
	}
	return rowsAffected(result, "exclusão da fonte de dados")
}

func (r *Repository) Exists(ctx context.Context, id int) (bool, error) {
	var count int
	if err := r.db.GetContext(ctx, &count, `SELECT COUNT(*) FROM z_datasource WHERE id = ?`, id); err != nil {
		return false, fmt.Errorf("verificar fonte de dados: %w", err)
	}
	return count > 0, nil
}

func (r *Repository) ListProperties(ctx context.Context, params PropertyListParams) ([]dto.DatasourceProperty, int, error) {
	_, pageSize, offset := normalizePaging(params.Page, params.PageSize)

	var total int
	if err := r.db.GetContext(ctx, &total, `
		SELECT COUNT(*) FROM z_datasource_property WHERE datasource_id = ?
	`, params.DatasourceID); err != nil {
		return nil, 0, fmt.Errorf("contar z_datasource_property: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT %s
		FROM z_datasource_property
		WHERE datasource_id = ?
		ORDER BY property
		LIMIT ? OFFSET ?
	`, propertySelectFields)

	var rows []propertyRow
	if err := r.db.SelectContext(ctx, &rows, query, params.DatasourceID, pageSize, offset); err != nil {
		return nil, 0, fmt.Errorf("listar z_datasource_property: %w", err)
	}

	items := make([]dto.DatasourceProperty, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapPropertyRow(row))
	}
	return items, total, nil
}

func (r *Repository) GetProperty(ctx context.Context, id int) (*dto.DatasourceProperty, error) {
	query := fmt.Sprintf(`SELECT %s FROM z_datasource_property WHERE id = ?`, propertySelectFields)

	var row propertyRow
	if err := r.db.GetContext(ctx, &row, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar propriedade: %w", err)
	}

	item := mapPropertyRow(row)
	return &item, nil
}

func (r *Repository) PropertyExists(ctx context.Context, datasourceID int, property string, excludeID int) (bool, error) {
	var count int
	if err := r.db.GetContext(ctx, &count, `
		SELECT COUNT(*)
		FROM z_datasource_property
		WHERE datasource_id = ? AND property = ? AND id <> ?
	`, datasourceID, property, excludeID); err != nil {
		return false, fmt.Errorf("verificar propriedade duplicada: %w", err)
	}
	return count > 0, nil
}

// PropertyValue é a propriedade pronta para uso interno, com o valor em texto puro.
type PropertyValue struct {
	Value     string
	Encrypted bool
}

// PropertyValues devolve as propriedades da fonte de dados com os valores protegidos
// decifrados. Só para uso interno: nunca é exposto pela API.
func (r *Repository) PropertyValues(ctx context.Context, datasourceID int) (map[string]PropertyValue, error) {
	type valueRow struct {
		Property  string         `db:"property"`
		Value     sql.NullString `db:"value"`
		Encrypted int            `db:"encrypted"`
	}

	var rows []valueRow
	if err := r.db.SelectContext(ctx, &rows, `
		SELECT property, value, encrypted
		FROM z_datasource_property
		WHERE datasource_id = ?
	`, datasourceID); err != nil {
		return nil, fmt.Errorf("listar valores das propriedades: %w", err)
	}

	values := make(map[string]PropertyValue, len(rows))
	for _, row := range rows {
		value := row.Value.String
		if row.Encrypted == 1 && secrets.IsEncrypted(value) {
			plain, err := r.cipher.Decrypt(value)
			if err != nil {
				return nil, fmt.Errorf("decifrar propriedade %q: %w", row.Property, err)
			}
			value = plain
		}
		values[row.Property] = PropertyValue{Value: value, Encrypted: row.Encrypted == 1}
	}
	return values, nil
}

func (r *Repository) CreateProperty(ctx context.Context, item dto.DatasourceProperty) (*dto.DatasourceProperty, error) {
	stored, err := r.resolveStoredValue(sql.NullString{}, item.Value, item.Encrypted)
	if err != nil {
		return nil, err
	}

	result, err := r.db.ExecContext(ctx, `
		INSERT INTO z_datasource_property (datasource_id, property, value, encrypted, from_template)
		VALUES (?, ?, ?, ?, 0)
	`, item.DatasourceID, item.Property, stored, boolToInt(item.Encrypted))
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrPropriedadeDuplicada
		}
		return nil, fmt.Errorf("inserir propriedade: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obter id da propriedade inserida: %w", err)
	}
	return r.GetProperty(ctx, int(id))
}

// UpdateProperty só altera o valor quando value não é nulo. O conteúdo gravado
// acompanha o flag de proteção: é cifrado ao proteger e decifrado ao desproteger.
func (r *Repository) UpdateProperty(ctx context.Context, id int, property string, value *string, encrypted bool) (bool, error) {
	var current struct {
		Value sql.NullString `db:"value"`
	}
	if err := r.db.GetContext(ctx, &current, `
		SELECT value FROM z_datasource_property WHERE id = ?
	`, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("buscar propriedade para atualizar: %w", err)
	}

	stored, err := r.resolveStoredValue(current.Value, value, encrypted)
	if err != nil {
		return false, err
	}

	result, err := r.db.ExecContext(ctx, `
		UPDATE z_datasource_property
		SET property = ?, value = ?, encrypted = ?
		WHERE id = ?
	`, property, stored, boolToInt(encrypted), id)
	if err != nil {
		if isUniqueViolation(err) {
			return false, ErrPropriedadeDuplicada
		}
		return false, fmt.Errorf("atualizar propriedade: %w", err)
	}
	return rowsAffected(result, "atualização da propriedade")
}

// resolveStoredValue decide o que vai para a coluna value: valor novo cifrado ou em
// texto puro conforme a proteção, ou o valor atual convertido quando a proteção muda.
func (r *Repository) resolveStoredValue(current sql.NullString, incoming *string, encrypted bool) (any, error) {
	if incoming != nil {
		if !encrypted {
			return *incoming, nil
		}
		sealed, err := r.cipher.Encrypt(*incoming)
		if err != nil {
			return nil, fmt.Errorf("cifrar valor da propriedade: %w", err)
		}
		return sealed, nil
	}

	if !current.Valid {
		return nil, nil
	}

	if encrypted && !secrets.IsEncrypted(current.String) {
		sealed, err := r.cipher.Encrypt(current.String)
		if err != nil {
			return nil, fmt.Errorf("cifrar valor da propriedade: %w", err)
		}
		return sealed, nil
	}

	if !encrypted && secrets.IsEncrypted(current.String) {
		plain, err := r.cipher.Decrypt(current.String)
		if err != nil {
			return nil, fmt.Errorf("decifrar valor da propriedade: %w", err)
		}
		return plain, nil
	}

	return current.String, nil
}

// EncryptStoredProtectedValues cifra, na inicialização, valores protegidos que foram
// gravados antes da cifragem existir.
func (r *Repository) EncryptStoredProtectedValues(ctx context.Context) error {
	return encryptPlainProtectedValues(ctx, r.db, r.cipher, `1 = 1`)
}

type sqlxExecutor interface {
	SelectContext(ctx context.Context, dest any, query string, args ...any) error
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func encryptPlainProtectedValues(
	ctx context.Context,
	ex sqlxExecutor,
	cipher *secrets.Cipher,
	where string,
	args ...any,
) error {
	type pendingRow struct {
		ID    int    `db:"id"`
		Value string `db:"value"`
	}

	query := fmt.Sprintf(`
		SELECT id, value
		FROM z_datasource_property
		WHERE encrypted = 1 AND value IS NOT NULL AND value <> '' AND (%s)
	`, where)

	var rows []pendingRow
	if err := ex.SelectContext(ctx, &rows, query, args...); err != nil {
		return fmt.Errorf("listar valores protegidos a cifrar: %w", err)
	}

	for _, row := range rows {
		if secrets.IsEncrypted(row.Value) {
			continue
		}

		sealed, err := cipher.Encrypt(row.Value)
		if err != nil {
			return fmt.Errorf("cifrar valor da propriedade %d: %w", row.ID, err)
		}
		if _, err := ex.ExecContext(ctx, `
			UPDATE z_datasource_property SET value = ? WHERE id = ?
		`, sealed, row.ID); err != nil {
			return fmt.Errorf("gravar valor cifrado da propriedade %d: %w", row.ID, err)
		}
	}

	return nil
}

func (r *Repository) DeleteProperty(ctx context.Context, id int) (bool, error) {
	result, err := r.db.ExecContext(ctx, `DELETE FROM z_datasource_property WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("excluir propriedade: %w", err)
	}
	return rowsAffected(result, "exclusão da propriedade")
}

func rowsAffected(result sql.Result, action string) (bool, error) {
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("verificar %s: %w", action, err)
	}
	return affected > 0, nil
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

// O driver SQLite não expõe código de erro tipado; a mensagem é o único discriminante.
func isUniqueViolation(err error) bool {
	return strings.Contains(err.Error(), "UNIQUE constraint failed")
}
