-- Banco de controle SQLite (preferências e dados locais do Hub)

-- Criado automaticamente na inicialização do servidor.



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



CREATE TABLE IF NOT EXISTS user_screen_policy (

    user_id     TEXT NOT NULL PRIMARY KEY,

    configured  INTEGER NOT NULL DEFAULT 0,

    updated_at  TEXT NOT NULL DEFAULT (datetime('now'))

);



-- Chaves conhecidas:

--   theme_mode  -> "light" | "dark"


