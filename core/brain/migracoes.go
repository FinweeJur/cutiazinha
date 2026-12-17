package brain

import (
	"database/sql"
	"fmt"
)

// migracoes em ordem. Nunca edite uma migração já publicada: crie outra.
var migracoes = []string{
	// 1 — esquema inicial
	`CREATE TABLE IF NOT EXISTS configs (
		chave TEXT PRIMARY KEY,
		valor TEXT NOT NULL,
		atualizado_em INTEGER DEFAULT (strftime('%s', 'now'))
	);
	CREATE TABLE IF NOT EXISTS conversas (
		id TEXT PRIMARY KEY,
		titulo TEXT NOT NULL,
		criada_em INTEGER DEFAULT (strftime('%s', 'now')),
		atualizada_em INTEGER DEFAULT (strftime('%s', 'now'))
	);
	CREATE TABLE IF NOT EXISTS mensagens (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		conversa_id TEXT NOT NULL,
		papel TEXT NOT NULL,
		conteudo TEXT NOT NULL,
		enviada_em INTEGER DEFAULT (strftime('%s', 'now')),
		FOREIGN KEY (conversa_id) REFERENCES conversas(id) ON DELETE CASCADE
	);`,
	// 2 — provedor e tokens por mensagem
	`ALTER TABLE mensagens ADD COLUMN provedor TEXT NOT NULL DEFAULT '';
	ALTER TABLE mensagens ADD COLUMN tokens_entrada INTEGER NOT NULL DEFAULT 0;
	ALTER TABLE mensagens ADD COLUMN tokens_saida INTEGER NOT NULL DEFAULT 0;
	CREATE INDEX IF NOT EXISTS idx_mensagens_conversa ON mensagens(conversa_id, id);`,
	// 3 — presets e votos da comparação
	`CREATE TABLE IF NOT EXISTS presets (
		id TEXT PRIMARY KEY,
		nome TEXT NOT NULL,
		descricao TEXT NOT NULL DEFAULT '',
		prompt_sistema TEXT NOT NULL DEFAULT '',
		temperatura REAL NOT NULL DEFAULT 0,
		provedor TEXT NOT NULL DEFAULT '',
		skills TEXT NOT NULL DEFAULT '',
		criado_em INTEGER DEFAULT (strftime('%s', 'now'))
	);
	CREATE TABLE IF NOT EXISTS votos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		comparacao_id TEXT NOT NULL,
		vencedor TEXT NOT NULL,
		participantes TEXT NOT NULL,
		criado_em INTEGER DEFAULT (strftime('%s', 'now'))
	);`,
}

// aplicaMigracoes leva o banco até a versão mais recente.
func aplicaMigracoes(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_version (versao INTEGER NOT NULL)`); err != nil {
		return err
	}
	var versao int
	err := db.QueryRow(`SELECT versao FROM schema_version LIMIT 1`).Scan(&versao)
	if err == sql.ErrNoRows {
		if _, err := db.Exec(`INSERT INTO schema_version (versao) VALUES (0)`); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	// Bancos da versão antiga já têm as tabelas, mas sem schema_version:
	// a migração 1 usa IF NOT EXISTS, então é segura.
	for i := versao; i < len(migracoes); i++ {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migracoes[i]); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migração %d falhou: %w", i+1, err)
		}
		if _, err := tx.Exec(`UPDATE schema_version SET versao = ?`, i+1); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}
