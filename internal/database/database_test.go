package database

import (
	"context"
	"path/filepath"
	"testing"
)

func TestConectAplicaPragmasEmCadaConexao(t *testing.T) {
	db, err := Conect(filepath.Join(t.TempDir(), "teste.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	db.SetMaxOpenConns(3)

	ctx := context.Background()

	// Segura conexões diferentes do pool ao mesmo tempo, para não testar sempre a mesma.
	for i := range 3 {
		conn, err := db.Connx(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()

		var (
			foreignKeys, busyTimeout int
			journalMode              string
		)

		if err := conn.GetContext(ctx, &foreignKeys, "PRAGMA foreign_keys"); err != nil {
			t.Fatal(err)
		}

		if err := conn.GetContext(ctx, &busyTimeout, "PRAGMA busy_timeout"); err != nil {
			t.Fatal(err)
		}

		if err := conn.GetContext(ctx, &journalMode, "PRAGMA journal_mode"); err != nil {
			t.Fatal(err)
		}

		if foreignKeys != 1 || busyTimeout != 5000 || journalMode != "wal" {
			t.Fatalf("conexão %d: foreign_keys=%d busy_timeout=%d journal_mode=%s", i, foreignKeys, busyTimeout, journalMode)
		}
	}
}

func TestMigrateComChavesEstrangeirasLigadas(t *testing.T) {
	db, err := Conect(filepath.Join(t.TempDir(), "teste.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := Migrate(db.DB); err != nil {
		t.Fatal(err)
	}
}
