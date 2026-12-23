package relatorio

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

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ColaboradoresResumo(ctx context.Context, ativo bool) ([]ColaboradorResumo, error) {
	colaboradores := []ColaboradorResumo{}

	query := `SELECT id, nome FROM colaboradores WHERE ativo = ? ORDER BY nome`

	if err := r.db.SelectContext(ctx, &colaboradores, query, ativo); err != nil {
		return nil, errs.NewRepositoryError("Erro ao buscar colaboradores: " + err.Error())
	}

	return colaboradores, nil
}

// substr: a data de criação foi gravada com hora e fuso; o relatório só precisa do dia.
const selectColaborador = `SELECT id, nome, setor, ativo, substr(dt_criacao, 1, 10) AS dt_criacao FROM colaboradores`

func (r *Repository) Colaboradores(ctx context.Context, ativo bool) ([]ColaboradorRelatorio, error) {
	var colaboradores []ColaboradorRelatorio

	if err := r.db.SelectContext(ctx, &colaboradores, selectColaborador+` WHERE ativo = ? ORDER BY nome`, ativo); err != nil {
		return nil, errs.NewRepositoryError("Erro ao buscar colaboradores: " + err.Error())
	}

	return colaboradores, nil
}

func (r *Repository) Colaborador(ctx context.Context, id uuid.UUID) (ColaboradorRelatorio, error) {
	var colaborador ColaboradorRelatorio

	err := r.db.GetContext(ctx, &colaborador, selectColaborador+` WHERE id = ?`, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return colaborador, errs.NewNotFoundError("Colaborador não encontrado")
		}

		return colaborador, errs.NewRepositoryError("Erro ao buscar colaborador: " + err.Error())
	}

	return colaborador, nil
}

func (r *Repository) Batidas(ctx context.Context, inicio, fim string) ([]BatidaRelatorio, error) {
	var batidas []BatidaRelatorio

	query := `
		SELECT colaborador_id, data, data_hora FROM batida
		WHERE data BETWEEN ? AND ?
		ORDER BY data_hora`

	if err := r.db.SelectContext(ctx, &batidas, query, inicio, fim); err != nil {
		return nil, errs.NewRepositoryError("Erro ao buscar batidas: " + err.Error())
	}

	return batidas, nil
}

// alterado: o primeiro registro do histórico é o preenchimento; qualquer outro é uma alteração.
const selectDiaAjustado = `
	SELECT p.colaborador_id, p.data, p.status, p.observacao, p.usuario_id,
		u.nome AS responsavel_nome, u.ativo AS responsavel_ativo,
		(SELECT COUNT(*) FROM ponto_ajuste a WHERE a.colaborador_id = p.colaborador_id AND a.data = p.data) > 1 AS alterado
	FROM ponto_dia p JOIN usuario u ON u.id = p.usuario_id`

func (r *Repository) DiasAjustados(ctx context.Context, inicio, fim string) ([]DiaAjustado, error) {
	var dias []DiaAjustado

	if err := r.db.SelectContext(ctx, &dias, selectDiaAjustado+` WHERE p.data BETWEEN ? AND ?`, inicio, fim); err != nil {
		return nil, errs.NewRepositoryError("Erro ao buscar ajustes: " + err.Error())
	}

	return dias, nil
}

// Feriados devolve a descrição de cada feriado do período, pela data AAAA-MM-DD.
func (r *Repository) Feriados(ctx context.Context, inicio, fim string) (map[string]string, error) {
	var lista []struct {
		Data      string `db:"data"`
		Descricao string `db:"descricao"`
	}

	// substr devolve texto: sem ele, o driver converte a coluna DATE em time.Time.
	query := `SELECT substr(data, 1, 10) AS data, descricao FROM feriados WHERE data BETWEEN ? AND ?`

	if err := r.db.SelectContext(ctx, &lista, query, inicio, fim); err != nil {
		return nil, errs.NewRepositoryError("Erro ao buscar feriados: " + err.Error())
	}

	feriados := make(map[string]string, len(lista))
	for _, f := range lista {
		feriados[f.Data] = f.Descricao
	}

	return feriados, nil
}

func (r *Repository) IniciarTransacao(ctx context.Context) (*sqlx.Tx, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, errs.NewRepositoryError("Erro ao iniciar transação: " + err.Error())
	}

	return tx, nil
}

// DiaAjustado devolve false quando o dia ainda não foi preenchido por ninguém.
func (r *Repository) DiaAjustado(ctx context.Context, tx *sqlx.Tx, colaboradorID uuid.UUID, data string) (DiaAjustado, bool, error) {
	var dia DiaAjustado

	err := tx.GetContext(ctx, &dia, selectDiaAjustado+` WHERE p.colaborador_id = ? AND p.data = ?`, colaboradorID, data)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return dia, false, nil
		}

		return dia, false, errs.NewRepositoryError("Erro ao buscar o ajuste do dia: " + err.Error())
	}

	return dia, true, nil
}

// SalvarDia grava status e observação. Numa linha existente o usuario_id não muda: o responsável é quem preencheu primeiro.
func (r *Repository) SalvarDia(ctx context.Context, tx *sqlx.Tx, ajuste ajusteDia) error {
	query := `
		INSERT INTO ponto_dia (colaborador_id, data, status, observacao, usuario_id, dt_alteracao) VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (colaborador_id, data) DO UPDATE SET
			status = excluded.status, observacao = excluded.observacao, dt_alteracao = excluded.dt_alteracao`

	_, err := tx.ExecContext(ctx, query,
		ajuste.ColaboradorID, ajuste.Data, ajuste.StatusNovo, ajuste.ObservacaoNovo, ajuste.UsuarioID, ajuste.DtAlteracao)
	if err != nil {
		return errs.NewRepositoryError("Erro ao salvar o ajuste do dia: " + err.Error())
	}

	return nil
}

func (r *Repository) RegistrarAjuste(ctx context.Context, tx *sqlx.Tx, ajuste ajusteDia) error {
	query := `
		INSERT INTO ponto_ajuste (id, colaborador_id, data, usuario_id, acao,
			status_anterior, observacao_anterior, status_novo, observacao_novo, dt_alteracao)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := tx.ExecContext(ctx, query, uuid.New(), ajuste.ColaboradorID, ajuste.Data, ajuste.UsuarioID, ajuste.Acao,
		ajuste.StatusAnterior, ajuste.ObservacaoAnterior, ajuste.StatusNovo, ajuste.ObservacaoNovo, ajuste.DtAlteracao)
	if err != nil {
		return errs.NewRepositoryError("Erro ao registrar a auditoria do ajuste: " + err.Error())
	}

	return nil
}

// Preencher grava os status sem sobrescrever: dia que já tem responsável fica como está.
// Só os dias gravados entram no histórico.
func (r *Repository) Preencher(ctx context.Context, ajustes []ajusteDia) (int, error) {
	tx, err := r.IniciarTransacao(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() //nolint:errcheck // sem efeito depois do Commit

	query := `
		INSERT INTO ponto_dia (colaborador_id, data, status, usuario_id, dt_alteracao) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT DO NOTHING`

	gravados := 0

	for _, a := range ajustes {
		result, err := tx.ExecContext(ctx, query, a.ColaboradorID, a.Data, a.StatusNovo, a.UsuarioID, a.DtAlteracao)
		if err != nil {
			return 0, errs.NewRepositoryError("Erro ao gerar o preenchimento: " + err.Error())
		}

		linhas, err := result.RowsAffected()
		if err != nil {
			return 0, errs.NewRepositoryError("Erro ao conferir o preenchimento: " + err.Error())
		}

		if linhas == 0 {
			continue
		}

		if err := r.RegistrarAjuste(ctx, tx, a); err != nil {
			return 0, err
		}

		gravados++
	}

	if err := tx.Commit(); err != nil {
		return 0, errs.NewRepositoryError("Erro ao confirmar o preenchimento: " + err.Error())
	}

	return gravados, nil
}
