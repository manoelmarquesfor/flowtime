package colaborador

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

func (r *Repository) ByID(ctx context.Context, colaboradorID uuid.UUID) (ColaboradorRepository, error) {
	var colaborador ColaboradorRepository

	query := `
		SELECT
			id, 
			tag_id, 
			nome, 
			setor, 
			ativo,
			foto IS NOT NULL AS tem_foto
		FROM colaboradores WHERE id = ?`

	err := r.db.GetContext(ctx, &colaborador, query, colaboradorID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return colaborador, errs.NewNotFoundError("Colaborador não encontrado")
		}

		return colaborador, errs.NewRepositoryError("Erro ao buscar colaborador por id: " + err.Error())
	}

	return colaborador, nil
}

func (r *Repository) All(ctx context.Context, ativo *bool) ([]ColaboradorRepository, error) {
	var colaboradores []ColaboradorRepository

	where := ""
	args := []interface{}{}

	if ativo != nil {
		where = "WHERE ativo = ?"

		args = append(args, *ativo)
	}

	query := `
		SELECT
			id, 
			tag_id, 
			nome, 
			setor, 
			ativo,
			foto IS NOT NULL AS tem_foto
		FROM colaboradores
		` + where + `order by nome;`

	err := r.db.SelectContext(ctx, &colaboradores, query, args...)
	if err != nil {
		return colaboradores, errs.NewRepositoryError("Erro ao buscar colaboradores: " + err.Error())
	}

	return colaboradores, nil
}

func (r *Repository) Create(ctx context.Context, colaborador ColaboradorRepository, foto []byte) error {
	query := `
		INSERT INTO colaboradores 
		(id, tag_id, nome, setor, ativo, foto, dt_criacao)
		VALUES (?, ?, ?, ?, ?, ?, ?);`

	_, err := r.db.ExecContext(ctx, query,
		colaborador.ID,
		colaborador.Tag, colaborador.Nome,
		colaborador.Setor, colaborador.Ativo, foto, time.Now())
	if err != nil {
		return errs.NewRepositoryError("Erro ao criar colaborador: " + err.Error())
	}

	return nil
}

func (r *Repository) Update(ctx context.Context, colaborador ColaboradorRepository) error {
	query := `
		UPDATE colaboradores
			SET nome = ?,
				tag_id = ?,
				setor = ?,
			    ativo = ?
		WHERE id = ?;`

	result, err := r.db.ExecContext(ctx, query,
		colaborador.Nome, colaborador.Tag,
		colaborador.Setor, colaborador.Ativo, colaborador.ID)
	if err != nil {
		return errs.NewRepositoryError("Erro ao atualizar colaborador: " + err.Error())
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return errs.NewRepositoryError("Erro ao verificar atualização do colaborador: " + err.Error())
	}

	if rowsAffected == 0 {
		return errs.NewNotFoundError("Colaborador não encontrado")
	}

	return nil
}

func (r *Repository) Foto(ctx context.Context, colaboradorID uuid.UUID) ([]byte, error) {
	var foto []byte

	err := r.db.GetContext(ctx, &foto, `SELECT foto FROM colaboradores WHERE id = ?`, colaboradorID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.NewNotFoundError("Colaborador não encontrado")
		}

		return nil, errs.NewRepositoryError("Erro ao buscar a foto do colaborador: " + err.Error())
	}

	if len(foto) == 0 {
		return nil, errs.NewNotFoundError("Colaborador sem foto")
	}

	return foto, nil
}

func (r *Repository) AtualizarFoto(ctx context.Context, colaboradorID uuid.UUID, foto []byte) error {
	result, err := r.db.ExecContext(ctx, `UPDATE colaboradores SET foto = ? WHERE id = ?`, foto, colaboradorID)
	if err != nil {
		return errs.NewRepositoryError("Erro ao atualizar a foto do colaborador: " + err.Error())
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return errs.NewRepositoryError("Erro ao verificar atualização da foto: " + err.Error())
	}

	if rowsAffected == 0 {
		return errs.NewNotFoundError("Colaborador não encontrado")
	}

	return nil
}
