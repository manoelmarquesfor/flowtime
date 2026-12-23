package usuario

import (
	"context"
	"database/sql"
	"errors"

	"github.com/manoelmarquesfor/flowtime/internal/errs"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type Repository struct {
	db *sqlx.DB
}

func (r *Repository) UsuarioDelete(ctx context.Context, userID uuid.UUID) error {
	query := `
		DELETE FROM usuario WHERE id = ?;`

	result, err := r.db.ExecContext(ctx, query, userID)
	if err != nil {
		return errs.NewRepositoryError("Erro ao deletar usuário: " + err.Error())
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return errs.NewRepositoryError("Erro ao verificar deleção de usuário: " + err.Error())
	}

	if rowsAffected == 0 {
		return errs.NewNotFoundError("Usuário não encontrado")
	}

	return nil
}

// UsuarioTemRegistroPonto diz se o usuário aparece como responsável ou no histórico do relatório de ponto.
func (r *Repository) UsuarioTemRegistroPonto(ctx context.Context, userID uuid.UUID) (bool, error) {
	var existe bool

	query := `
		SELECT EXISTS (SELECT 1 FROM ponto_dia WHERE usuario_id = ?)
			OR EXISTS (SELECT 1 FROM ponto_ajuste WHERE usuario_id = ?)`

	if err := r.db.GetContext(ctx, &existe, query, userID, userID); err != nil {
		return false, errs.NewRepositoryError("Erro ao verificar registros de ponto do usuário: " + err.Error())
	}

	return existe, nil
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) UsuarioByEmail(ctx context.Context, email string) (UsuarioRepository, error) {
	var usuario UsuarioRepository

	query := `
		SELECT
			id,
			nome,
			email,
			perfil,
			ativo					
		FROM usuario WHERE email = ?`

	err := r.db.GetContext(ctx, &usuario, query, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return usuario, errs.NewNotFoundError("Usuário não encontrado")
		}

		return usuario, errs.NewRepositoryError("Erro ao buscar usuário por email: " + err.Error())
	}

	return usuario, nil
}

func (r *Repository) UsuarioByID(ctx context.Context, userID uuid.UUID) (UsuarioRepository, error) {
	var usuario UsuarioRepository

	query := `
		SELECT
			id,
			nome,
			email,
			perfil,
			ativo					
		FROM usuario WHERE id = ?`

	err := r.db.GetContext(ctx, &usuario, query, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return usuario, errs.NewNotFoundError("Usuário não encontrado")
		}

		return usuario, errs.NewRepositoryError("Erro ao buscar usuário por id: " + err.Error())
	}

	return usuario, nil
}

func (r *Repository) UsuarioAll(ctx context.Context, ativo *bool) ([]UsuarioRepository, error) {
	var usuarios []UsuarioRepository

	where := ""
	args := []interface{}{}

	if ativo != nil {
		where = "WHERE ativo = ?"

		args = append(args, *ativo)
	}

	query := `
		SELECT
			id,
			nome,
			email,
			perfil,
			ativo					
		FROM usuario
		` + where

	err := r.db.SelectContext(ctx, &usuarios, query, args...)
	if err != nil {
		return usuarios, errs.NewRepositoryError("Erro ao buscar usuários: " + err.Error())
	}

	return usuarios, nil
}

func (r *Repository) UsuarioCreate(ctx context.Context, user UsuarioCreateRepository) error {
	query := `
		INSERT INTO usuario 
		(id, nome, email, password, perfil, ativo,dt_criacao)
		VALUES (?, ?, ?, ?, ?, ?, ?);`

	_, err := r.db.ExecContext(ctx, query,
		user.ID, user.Nome, user.Email, user.Password, user.Perfil, user.Ativo, user.DtCreated)
	if err != nil {
		return errs.NewRepositoryError("Erro ao criar usuário: " + err.Error())
	}

	return nil
}

func (r *Repository) UsuarioSenhaByID(ctx context.Context, userID uuid.UUID) (string, error) {
	var senha string

	query := `SELECT password FROM usuario WHERE id = ?`

	err := r.db.GetContext(ctx, &senha, query, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return senha, errs.NewNotFoundError("Usuário não encontrado")
		}

		return senha, errs.NewRepositoryError("Erro ao buscar senha do usuário: " + err.Error())
	}

	return senha, nil
}

// UsuarioPerfilUpdate altera nome e, se informada, a senha. Encerra a sessão do usuário.
func (r *Repository) UsuarioPerfilUpdate(ctx context.Context, userID uuid.UUID, nome string, senha *string) error {
	query := `
		UPDATE usuario
			SET nome = ?,
				password = COALESCE(?, password),
				sessao_id = NULL
		WHERE id = ?;`

	return r.execUpdate(ctx, "Erro ao atualizar perfil: ", query, nome, senha, userID)
}

// UsuarioSenhaUpdate redefine a senha e encerra a sessão do usuário.
func (r *Repository) UsuarioSenhaUpdate(ctx context.Context, userID uuid.UUID, senha string) error {
	query := `
		UPDATE usuario
			SET password = ?,
				sessao_id = NULL
		WHERE id = ?;`

	return r.execUpdate(ctx, "Erro ao redefinir senha: ", query, senha, userID)
}

func (r *Repository) execUpdate(ctx context.Context, msgErro string, query string, args ...any) error {
	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return errs.NewRepositoryError(msgErro + err.Error())
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return errs.NewRepositoryError(msgErro + err.Error())
	}

	if rowsAffected == 0 {
		return errs.NewNotFoundError("Usuário não encontrado")
	}

	return nil
}

// UsuarioAlterarSituacao ativa ou inativa o usuário e encerra a sessão dele.
func (r *Repository) UsuarioAlterarSituacao(ctx context.Context, userID uuid.UUID, ativo bool) error {
	query := `
		UPDATE usuario
			SET ativo = ?,
				sessao_id = NULL
		WHERE id = ?;`

	return r.execUpdate(ctx, "Erro ao alterar situação do usuário: ", query, ativo, userID)
}
