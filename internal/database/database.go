package database

import (
	"errors"

	"github.com/jmoiron/sqlx"

	// Registra o driver SQLite no database/sql.
	_ "modernc.org/sqlite"
)

var ErrDatabaseNotConnected = errors.New("database not connected")

// Os pragmas valem para cada conexão do pool:
//   - foreign_keys: o SQLite vem com as chaves estrangeiras desligadas;
//   - busy_timeout: espera até 5s pelo bloqueio em vez de falhar na hora com SQLITE_BUSY;
//   - journal_mode(WAL): leituras não esperam as gravações;
//   - _txlock=immediate: a transação reserva a escrita no início, evitando SQLITE_BUSY no meio dela;
//   - _time_format=sqlite: grava datas como "2006-01-02 15:04:05-07:00", que o SQLite ordena e compara,
//     em vez do formato de time.Time.String().
const opcoesConexao = "?_pragma=foreign_keys(1)" +
	"&_pragma=busy_timeout(5000)" +
	"&_pragma=journal_mode(WAL)" +
	"&_txlock=immediate" +
	"&_time_format=sqlite"

func Conect(databaseURL string) (*sqlx.DB, error) {
	db, err := sqlx.Connect("sqlite", databaseURL+opcoesConexao)
	if err != nil {
		return nil, ErrDatabaseNotConnected
	}

	return db, nil
}
