package datasource

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/jmoiron/sqlx"
)

// Connection é uma conexão aberta a partir de uma fonte de dados cadastrada. O consumidor
// é responsável por fechá-la.
type Connection struct {
	DB   *sqlx.DB
	Type string
	// TimeoutSeconds vem da propriedade timeout_seconds; 0 quando não configurada.
	TimeoutSeconds int

	props propertyMap
}

func (c *Connection) Close() error {
	return c.DB.Close()
}

// Redact remove valores protegidos de mensagens vindas do driver, que costumam repetir
// parte da string de conexão.
func (c *Connection) Redact(message string) string {
	return redactSecrets(message, c.props)
}

// Connect abre a conexão de uma fonte de dados SQL usando as propriedades cadastradas.
func (s *Service) Connect(ctx context.Context, datasourceID int) (*Connection, error) {
	item, err := s.repo.Get(ctx, datasourceID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrFonteInexistente
	}
	if !IsSQLType(item.Type) {
		return nil, fmt.Errorf("%w: %s", ErrTipoNaoSQL, item.Type)
	}

	values, err := s.repo.PropertyValues(ctx, datasourceID)
	if err != nil {
		return nil, err
	}
	props := propertyMap(values)

	driver, dsn, err := resolveSQLDSN(item.Type, props)
	if err != nil {
		return nil, err
	}

	db, err := sqlx.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("abrir conexão: %w", redactError(err, props))
	}
	// Conexão de uso pontual: sem pool para não deixar sessão ociosa no banco de origem.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(0)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("conectar na fonte de dados: %w", redactError(err, props))
	}

	timeout, err := strconv.Atoi(props.value("timeout_seconds"))
	if err != nil || timeout < 0 {
		timeout = 0
	}

	return &Connection{DB: db, Type: item.Type, TimeoutSeconds: timeout, props: props}, nil
}

func redactError(err error, props propertyMap) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s", redactSecrets(err.Error(), props))
}
