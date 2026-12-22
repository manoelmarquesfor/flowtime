package relatorio

import (
	"database/sql"
	"strings"

	"github.com/google/uuid"
)

type ColaboradorResumo struct {
	ID   uuid.UUID `json:"id"   db:"id"`
	Nome string    `json:"nome" db:"nome"`
}

type colaboradorRelatorio struct {
	ID        uuid.UUID `db:"id"`
	Nome      string    `db:"nome"`
	Ativo     bool      `db:"ativo"`
	DtCriacao string    `db:"dt_criacao"`
}

type batidaRelatorio struct {
	ColaboradorID uuid.UUID `db:"colaborador_id"`
	Data          string    `db:"data"`
	DataHora      string    `db:"data_hora"`
}

type UsuarioResumo struct {
	ID    uuid.UUID `json:"id"`
	Nome  string    `json:"nome"`
	Ativo bool      `json:"ativo"`
}

// diaAjustado é uma linha do ponto_dia. O usuário que a criou é o responsável pelo dia.
type diaAjustado struct {
	ColaboradorID    uuid.UUID      `db:"colaborador_id"`
	Data             string         `db:"data"`
	Status           sql.NullString `db:"status"`
	Observacao       sql.NullString `db:"observacao"`
	UsuarioID        uuid.UUID      `db:"usuario_id"`
	ResponsavelNome  string         `db:"responsavel_nome"`
	ResponsavelAtivo bool           `db:"responsavel_ativo"`
	Alterado         bool           `db:"alterado"`
}

func (d diaAjustado) responsavel() *UsuarioResumo {
	return &UsuarioResumo{ID: d.UsuarioID, Nome: d.ResponsavelNome, Ativo: d.ResponsavelAtivo}
}

// ajusteDia é uma linha do ponto_ajuste, o histórico de cada alteração feita em um dia.
type ajusteDia struct {
	ColaboradorID      uuid.UUID
	Data               string
	UsuarioID          uuid.UUID
	Acao               string
	StatusAnterior     *string
	ObservacaoAnterior *string
	StatusNovo         *string
	ObservacaoNovo     *string
	DtAlteracao        string
}

// Registro é uma linha do relatório: um colaborador em um dia do período.
// Os horários vêm prontos em hh:mm:ss, no fuso do config.toml, para a tela não depender do fuso do navegador.
type Registro struct {
	Colaborador ColaboradorResumo `json:"colaborador"`
	Data        string            `json:"data"`
	DiaSemana   string            `json:"dia_semana"`
	Status      *string           `json:"status"`
	Observacao  *string           `json:"observacao"`
	Responsavel *UsuarioResumo    `json:"responsavel"`
	Alterado    bool              `json:"alterado"`
	Entrada1    *string           `json:"entrada1"`
	Saida1      *string           `json:"saida1"`
	Entrada2    *string           `json:"entrada2"`
	Saida2      *string           `json:"saida2"`
	Entrada3    *string           `json:"entrada3"`
	Saida3      *string           `json:"saida3"`
}

func (r *Registro) horarios() []**string {
	return []**string{&r.Entrada1, &r.Saida1, &r.Entrada2, &r.Saida2, &r.Entrada3, &r.Saida3}
}

type AjusteRequest struct {
	Status     *string `json:"status"`
	Observacao *string `json:"observacao"`
}

// normalizar trata texto vazio como ausência de valor.
func (a AjusteRequest) normalizar() AjusteRequest {
	limpar := func(v *string) *string {
		if v == nil {
			return nil
		}
		texto := strings.TrimSpace(*v)
		if texto == "" {
			return nil
		}
		return &texto
	}

	return AjusteRequest{Status: limpar(a.Status), Observacao: limpar(a.Observacao)}
}

type AjusteResponse struct {
	ColaboradorID uuid.UUID      `json:"colaborador_id"`
	Data          string         `json:"data"`
	Status        *string        `json:"status"`
	Observacao    *string        `json:"observacao"`
	Responsavel   *UsuarioResumo `json:"responsavel"`
	Alterado      bool           `json:"alterado"`
}

type PreenchimentoResponse struct {
	Detail      string `json:"detail"`
	Preenchidos int    `json:"preenchidos"`
}

func mesmoTexto(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}

	return *a == *b
}

func textoOuNulo(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}

	return &v.String
}
