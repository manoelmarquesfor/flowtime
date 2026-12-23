package usuario

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/manoelmarquesfor/flowtime/internal/database"
	"github.com/manoelmarquesfor/flowtime/internal/errs"
	"github.com/manoelmarquesfor/flowtime/internal/helpauth"

	"github.com/google/uuid"
)

func TestDeleteRecusaUsuarioComRegistroDePonto(t *testing.T) {
	db, err := database.Conect(filepath.Join(t.TempDir(), "usuario.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { db.Close() })

	if err := database.Migrate(db.DB); err != nil {
		t.Fatal(err)
	}

	master := helpauth.UsuarioAutenticado{ID: uuid.MustParse("439b7929-1906-44bb-b8af-158a7dd5d6de"), Perfil: "MASTER"}
	comRegistro, semRegistro, colaborador := uuid.New(), uuid.New(), uuid.New()

	for _, query := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO usuario (id, nome, email, password, perfil) VALUES (?, 'Ana', 'ana@teste', 'x', 'ADMIN')`, []any{comRegistro}},
		{`INSERT INTO usuario (id, nome, email, password, perfil) VALUES (?, 'Bruno', 'bruno@teste', 'x', 'ADMIN')`, []any{semRegistro}},
		{`INSERT INTO colaboradores (id, tag_id, nome, setor) VALUES (?, 'M1', 'Maria', 'TI')`, []any{colaborador}},
		{`INSERT INTO ponto_ajuste (id, colaborador_id, data, usuario_id, acao, status_novo, dt_alteracao)
			VALUES (?, ?, '2026-12-21', ?, 'ajuste', 'Folga', '2026-12-22T10:00:00-03:00')`, []any{uuid.New(), colaborador, comRegistro}},
	} {
		if _, err := db.ExecContext(t.Context(), query.sql, query.args...); err != nil {
			t.Fatal(err)
		}
	}

	service := NewService(NewRepository(db))

	err = service.delete(context.Background(), comRegistro.String(), master)

	var errEntidade *errs.EntidadeError
	if !errors.As(err, &errEntidade) {
		t.Fatalf("usuário com histórico no relatório de ponto não pode ser excluído: veio %v", err)
	}

	if err := service.delete(context.Background(), semRegistro.String(), master); err != nil {
		t.Fatalf("usuário sem registros de ponto pode ser excluído: %v", err)
	}
}
