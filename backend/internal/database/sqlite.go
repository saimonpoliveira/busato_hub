package database

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

const controlSchema = `
CREATE TABLE IF NOT EXISTS user_preferences (
	user_id    TEXT NOT NULL,
	pref_key   TEXT NOT NULL,
	pref_value TEXT NOT NULL,
	updated_at TEXT NOT NULL DEFAULT (datetime('now')),
	PRIMARY KEY (user_id, pref_key)
);

CREATE INDEX IF NOT EXISTS idx_user_preferences_user_id ON user_preferences(user_id);

CREATE TABLE IF NOT EXISTS app_screens (
	id     INTEGER NOT NULL PRIMARY KEY,
	code   TEXT NOT NULL UNIQUE,
	modulo INTEGER NOT NULL DEFAULT 0,
	nome   TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS user_screen_access (
	user_id    TEXT NOT NULL,
	screen_id  INTEGER NOT NULL,
	updated_at TEXT NOT NULL DEFAULT (datetime('now')),
	PRIMARY KEY (user_id, screen_id),
	FOREIGN KEY (screen_id) REFERENCES app_screens(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_user_screen_access_user_id ON user_screen_access(user_id);

CREATE TABLE IF NOT EXISTS app_modules (
	id         INTEGER NOT NULL PRIMARY KEY,
	code       TEXT NOT NULL UNIQUE,
	nome       TEXT NOT NULL,
	sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS app_module_screens (
	module_id  INTEGER NOT NULL,
	screen_id  INTEGER NOT NULL,
	sort_order INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (module_id, screen_id),
	FOREIGN KEY (module_id) REFERENCES app_modules(id) ON DELETE CASCADE,
	FOREIGN KEY (screen_id) REFERENCES app_screens(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_app_module_screens_screen ON app_module_screens(screen_id);

CREATE TABLE IF NOT EXISTS z_dfe_empresa (
	id                 INTEGER PRIMARY KEY AUTOINCREMENT,
	tipo               TEXT NOT NULL,
	nome               TEXT NOT NULL,
	nome_fantasia      TEXT NOT NULL DEFAULT '',
	cnpj               TEXT,
	uf                 TEXT NOT NULL,
	inscricao_estadual TEXT NOT NULL DEFAULT '',
	ativo              INTEGER NOT NULL DEFAULT 1,
	datasource_id      INTEGER,
	FOREIGN KEY (datasource_id) REFERENCES z_datasource(id)
);

CREATE UNIQUE INDEX IF NOT EXISTS z_dfe_empresa_cnpj
	ON z_dfe_empresa(cnpj)
	WHERE cnpj IS NOT NULL AND cnpj <> '';

CREATE TABLE IF NOT EXISTS z_dfe_produtor (
	id                 INTEGER PRIMARY KEY AUTOINCREMENT,
	empresa_id         INTEGER NOT NULL,
	nome               TEXT NOT NULL,
	documento          TEXT NOT NULL,
	tipo_documento     TEXT NOT NULL,
	inscricao_estadual TEXT NOT NULL,
	ativo              INTEGER NOT NULL DEFAULT 1,
	FOREIGN KEY (empresa_id) REFERENCES z_dfe_empresa(id)
);

CREATE UNIQUE INDEX IF NOT EXISTS z_dfe_produtor_documento
	ON z_dfe_produtor(empresa_id, documento);

CREATE TABLE IF NOT EXISTS z_dfe_empresa_certificado (
	id             INTEGER PRIMARY KEY AUTOINCREMENT,
	empresa_id     INTEGER NOT NULL,
	certificado_id INTEGER NOT NULL,
	tipo_dfe       TEXT NOT NULL,
	ambiente       TEXT NOT NULL,
	UNIQUE (empresa_id, tipo_dfe, ambiente),
	FOREIGN KEY (empresa_id) REFERENCES z_dfe_empresa(id) ON DELETE CASCADE,
	FOREIGN KEY (certificado_id) REFERENCES z_dfe_certificate(id)
);

CREATE TABLE IF NOT EXISTS z_dfe_produtor_certificado (
	id             INTEGER PRIMARY KEY AUTOINCREMENT,
	produtor_id    INTEGER NOT NULL,
	certificado_id INTEGER NOT NULL,
	tipo_dfe       TEXT NOT NULL,
	ambiente       TEXT NOT NULL,
	UNIQUE (produtor_id, tipo_dfe, ambiente),
	FOREIGN KEY (produtor_id) REFERENCES z_dfe_produtor(id) ON DELETE CASCADE,
	FOREIGN KEY (certificado_id) REFERENCES z_dfe_certificate(id)
);

CREATE TABLE IF NOT EXISTS z_dfe_certificate (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	apelido      TEXT NOT NULL,
	file_name    TEXT NOT NULL,
	file_content TEXT NOT NULL,
	password     TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS user_screen_policy (
	user_id     TEXT NOT NULL PRIMARY KEY,
	configured  INTEGER NOT NULL DEFAULT 0,
	updated_at  TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS z_scripts (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	code        VARCHAR(100) NOT NULL,
	description VARCHAR(100) NOT NULL,
	type        TEXT NOT NULL DEFAULT 'SQL',
	script_text TEXT NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS z_scripts_code_key ON z_scripts(code);

CREATE TABLE IF NOT EXISTS z_datasource (
	id   INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	type TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS z_datasource_property (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	datasource_id INTEGER NOT NULL,
	property      TEXT NOT NULL,
	value         TEXT,
	encrypted     INTEGER NOT NULL DEFAULT 0,
	from_template INTEGER NOT NULL DEFAULT 0,
	FOREIGN KEY (datasource_id) REFERENCES z_datasource(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_z_datasource_property_datasource ON z_datasource_property(datasource_id);

CREATE UNIQUE INDEX IF NOT EXISTS z_datasource_property_key ON z_datasource_property(datasource_id, property);

-- Modelo de propriedades copiado para z_datasource_property ao criar uma fonte de dados.
CREATE TABLE IF NOT EXISTS z_properties_datasource (
	id        INTEGER PRIMARY KEY AUTOINCREMENT,
	type      TEXT NOT NULL,
	property  TEXT NOT NULL,
	value     TEXT,
	encrypted INTEGER NOT NULL DEFAULT 0
);

CREATE UNIQUE INDEX IF NOT EXISTS z_properties_datasource_key ON z_properties_datasource(type, property);

-- Visão de dados: o que o Hub entrega ao usuário, independente de como é produzida.
-- datasource_id, script_id, endpoint e http_method são a configuração dos tipos que
-- não usam etapas; o tipo PIPELINE se configura em z_dataview_step.
CREATE TABLE IF NOT EXISTS z_dataview (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	name          TEXT NOT NULL,
	description   TEXT,
	type          TEXT NOT NULL,
	datasource_id INTEGER,
	script_id     INTEGER,
	endpoint      TEXT,
	http_method   TEXT,
	FOREIGN KEY (datasource_id) REFERENCES z_datasource(id) ON DELETE SET NULL,
	FOREIGN KEY (script_id) REFERENCES z_scripts(id) ON DELETE SET NULL
);

-- Cada coluna abaixo pertence a um ou dois tipos de etapa: table_name,
-- incremental_column e lookback_days ao EXTRACT e ao LOAD; right_input e
-- join_kind ao JOIN; right_input e union_mode ao UNION; match_mode ao FILTER;
-- load_mode ao LOAD.
CREATE TABLE IF NOT EXISTS z_dataview_step (
	id                 INTEGER PRIMARY KEY AUTOINCREMENT,
	dataview_id        INTEGER NOT NULL,
	step_order         INTEGER NOT NULL DEFAULT 1,
	name               TEXT NOT NULL,
	step_type          TEXT NOT NULL,
	datasource_id      INTEGER,
	script_id          INTEGER,
	input_name         TEXT,
	right_input        TEXT,
	output_name        TEXT,
	table_name         TEXT,
	incremental_column TEXT,
	lookback_days      INTEGER,
	join_kind          TEXT,
	match_mode         TEXT,
	union_mode         TEXT,
	load_mode          TEXT,
	enabled            INTEGER NOT NULL DEFAULT 1,
	FOREIGN KEY (dataview_id) REFERENCES z_dataview(id) ON DELETE CASCADE,
	FOREIGN KEY (datasource_id) REFERENCES z_datasource(id) ON DELETE SET NULL,
	FOREIGN KEY (script_id) REFERENCES z_scripts(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_z_dataview_step_dataview ON z_dataview_step(dataview_id);

-- Colunas manipuladas pela etapa: lidas no EXTRACT, renomeadas, convertidas ou
-- calculadas no TRANSFORM, gravadas no LOAD.
CREATE TABLE IF NOT EXISTS z_dataview_step_field (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	step_id      INTEGER NOT NULL,
	ordinal      INTEGER NOT NULL DEFAULT 1,
	source_field TEXT,
	target_field TEXT,
	data_type    TEXT,
	expression   TEXT,
	is_key       INTEGER NOT NULL DEFAULT 0,
	FOREIGN KEY (step_id) REFERENCES z_dataview_step(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_z_dataview_step_field_step ON z_dataview_step_field(step_id);

-- Comparações da etapa: condições do FILTER e chaves de junção do JOIN, onde o
-- valor comparado é outra coluna (value_kind = 'FIELD').
CREATE TABLE IF NOT EXISTS z_dataview_step_condition (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	step_id    INTEGER NOT NULL,
	ordinal    INTEGER NOT NULL DEFAULT 1,
	field      TEXT NOT NULL,
	operator   TEXT NOT NULL,
	value_kind TEXT NOT NULL DEFAULT 'LITERAL',
	value      TEXT,
	FOREIGN KEY (step_id) REFERENCES z_dataview_step(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_z_dataview_step_condition_step ON z_dataview_step_condition(step_id);

-- Card: visualização reutilizável alimentada por uma visão de dados.
CREATE TABLE IF NOT EXISTS z_card (
	id                 INTEGER PRIMARY KEY AUTOINCREMENT,
	name               TEXT NOT NULL,
	description        TEXT,
	type               TEXT NOT NULL,
	dataview_id        INTEGER,
	chart_kind         TEXT,
	chart_aggregation  TEXT,
	category_field     TEXT,
	value_field        TEXT,
	value_fields       TEXT,
	enabled            INTEGER NOT NULL DEFAULT 1,
	FOREIGN KEY (dataview_id) REFERENCES z_dataview(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_z_card_dataview ON z_card(dataview_id);

-- Dashboard: painel que agrupa widgets.
CREATE TABLE IF NOT EXISTS z_dashboard (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	name        TEXT NOT NULL,
	description TEXT,
	enabled     INTEGER NOT NULL DEFAULT 1
);

-- Widget: posicionamento de um card em um dashboard.
CREATE TABLE IF NOT EXISTS z_widget (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	dashboard_id INTEGER NOT NULL,
	card_id      INTEGER NOT NULL,
	title        TEXT,
	ordinal      INTEGER NOT NULL DEFAULT 1,
	col          INTEGER NOT NULL DEFAULT 0,
	row          INTEGER NOT NULL DEFAULT 0,
	col_span     INTEGER NOT NULL DEFAULT 1,
	row_span     INTEGER NOT NULL DEFAULT 1,
	enabled      INTEGER NOT NULL DEFAULT 1,
	FOREIGN KEY (dashboard_id) REFERENCES z_dashboard(id) ON DELETE CASCADE,
	FOREIGN KEY (card_id) REFERENCES z_card(id) ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_z_widget_dashboard ON z_widget(dashboard_id);
CREATE INDEX IF NOT EXISTS idx_z_widget_card ON z_widget(card_id);
`

func ConnectControl(dbPath string) (*sqlx.DB, error) {
	if dbPath == "" {
		return nil, fmt.Errorf("CONTROL_DB_PATH não configurado")
	}

	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("criar diretório do banco de controle: %w", err)
	}

	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)", filepath.ToSlash(dbPath))
	db, err := sqlx.Connect("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("conectar SQLite de controle: %w", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if err := migrateControl(db); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}

func migrateControl(db *sqlx.DB) error {
	if _, err := db.Exec(controlSchema); err != nil {
		return fmt.Errorf("migrar banco de controle: %w", err)
	}
	if _, err := db.Exec(`DROP TABLE IF EXISTS STAGING_PIREQPAR`); err != nil {
		return fmt.Errorf("remover STAGING_PIREQPAR do controle: %w", err)
	}
	// z_connections foi substituída por z_datasource + z_datasource_property.
	if _, err := db.Exec(`DROP TABLE IF EXISTS z_connections`); err != nil {
		return fmt.Errorf("remover z_connections do controle: %w", err)
	}
	if err := migrateAppScreensSchema(db); err != nil {
		return err
	}
	if err := seedAppScreens(db); err != nil {
		return err
	}
	if err := seedAppModules(db); err != nil {
		return err
	}
	if err := migrateDatasourcePropertyOrigin(db); err != nil {
		return err
	}
	if err := seedDatasourceProperties(db); err != nil {
		return err
	}
	if err := syncDatasourcePropertyProtection(db); err != nil {
		return err
	}
	if err := migrateScriptsType(db); err != nil {
		return err
	}
	if err := migrateDataViewDropCode(db); err != nil {
		return err
	}
	if err := migrateDataViewStepColumns(db); err != nil {
		return err
	}
	if err := migrateCardChartColumns(db); err != nil {
		return err
	}
	if err := migrateControlAccessData(db); err != nil {
		return err
	}
	if err := migrateDfeEmpresaDatasource(db); err != nil {
		return err
	}
	return nil
}

func migrateDfeEmpresaDatasource(db *sqlx.DB) error {
	var count int
	if err := db.Get(&count, `
		SELECT COUNT(*) FROM pragma_table_info('z_dfe_empresa') WHERE name = 'datasource_id'
	`); err != nil {
		return fmt.Errorf("verificar base DF-e da empresa: %w", err)
	}
	if count > 0 {
		return nil
	}
	if _, err := db.Exec(`
		ALTER TABLE z_dfe_empresa
		ADD COLUMN datasource_id INTEGER REFERENCES z_datasource(id)
	`); err != nil {
		return fmt.Errorf("adicionar base DF-e da empresa: %w", err)
	}
	return nil
}

func migrateControlAccessData(db *sqlx.DB) error {
	if _, err := db.Exec(`
		UPDATE user_screen_access
		SET user_id = UPPER(TRIM(user_id))
		WHERE user_id != UPPER(TRIM(user_id))
	`); err != nil {
		return fmt.Errorf("normalizar user_id em user_screen_access: %w", err)
	}
	return nil
}
