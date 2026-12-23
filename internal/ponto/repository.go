package ponto

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/manoelmarquesfor/flowtime/internal/errs"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ColaboradorPorTag(ctx context.Context, tag string) (ColaboradorPonto, error) {
	var colaborador ColaboradorPonto

	query := `SELECT id, nome, ativo, foto FROM colaboradores WHERE tag_id = ?`

	err := r.db.GetContext(ctx, &colaborador, query, tag)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return colaborador, errs.NewNotFoundError("Tag não cadastrada")
		}

		return colaborador, errs.NewRepositoryError("Erro ao buscar colaborador por tag: " + err.Error())
	}

	return colaborador, nil
}

func (r *Repository) IniciarTransacao(ctx context.Context) (*sqlx.Tx, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, errs.NewRepositoryError("Erro ao iniciar transação: " + err.Error())
	}

	return tx, nil
}

func (r *Repository) BatidasDoDia(ctx context.Context, tx *sqlx.Tx, colaboradorID uuid.UUID, data string) ([]time.Time, error) {
	var valores []string

	query := `SELECT data_hora FROM batida WHERE colaborador_id = ? AND data = ? ORDER BY data_hora`

	if err := tx.SelectContext(ctx, &valores, query, colaboradorID, data); err != nil {
		return nil, errs.NewRepositoryError("Erro ao buscar as batidas do dia: " + err.Error())
	}

	batidas := make([]time.Time, 0, len(valores))
	for _, valor := range valores {
		hora, err := time.Parse(time.RFC3339, valor)
		if err != nil {
			return nil, errs.NewInternalError("Batida gravada com horário inválido: " + valor)
		}

		batidas = append(batidas, hora)
	}

	return batidas, nil
}

func (r *Repository) InserirBatida(ctx context.Context, tx *sqlx.Tx, colaboradorID uuid.UUID, data string, hora time.Time, aparelho string) error {
	query := `INSERT INTO batida (id, colaborador_id, data, data_hora, aparelho) VALUES (?, ?, ?, ?, ?)`

	_, err := tx.ExecContext(ctx, query, uuid.New(), colaboradorID, data, hora.Format(time.RFC3339), aparelho)
	if err != nil {
		return errs.NewRepositoryError("Erro ao registrar a batida: " + err.Error())
	}

	return nil
}
