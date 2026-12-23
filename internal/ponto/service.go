package ponto

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/manoelmarquesfor/flowtime/internal/config"
	"github.com/manoelmarquesfor/flowtime/internal/errs"
)

type Service struct {
	repository *Repository
	config     config.Ponto
	agora      func() time.Time
}

func NewService(repository *Repository, config config.Ponto) *Service {
	return &Service{
		repository: repository,
		config:     config,
		agora:      time.Now,
	}
}

func (s *Service) RegistrarPorTag(ctx context.Context, tag, aparelho string) (Batida, error) {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return Batida{}, errs.NewValidationError("Tag obrigatória")
	}

	colaborador, err := s.repository.ColaboradorPorTag(ctx, tag)
	if err != nil {
		return Batida{}, err
	}

	if !colaborador.Ativo {
		return Batida{}, errs.NewValidationError("Colaborador inativo")
	}

	// A conexão usa _txlock=immediate: a transação já começa com a escrita reservada, então duas
	// batidas simultâneas do mesmo colaborador ficam em fila e a segunda vê a primeira.
	tx, err := s.repository.IniciarTransacao(ctx)
	if err != nil {
		return Batida{}, err
	}
	defer tx.Rollback() //nolint:errcheck // sem efeito depois do Commit

	// A hora é lida dentro da transação, para que a ordem das batidas siga a ordem de gravação.
	// O RFC 3339 gravado não tem fração de segundo; truncar mantém a comparação do intervalo igual à do banco.
	agora := s.agora().In(s.config.Local).Truncate(time.Second)
	data := agora.Format(time.DateOnly)

	batidas, err := s.repository.BatidasDoDia(ctx, tx, colaborador.ID, data)
	if err != nil {
		return Batida{}, err
	}

	if err := ValidarProximaBatida(batidas, agora, s.config.IntervaloMinimo(), s.config.MaxBatidasDia); err != nil {
		return Batida{}, s.erroRegra(err)
	}

	if err := s.repository.InserirBatida(ctx, tx, colaborador.ID, data, agora, aparelho); err != nil {
		return Batida{}, err
	}

	if err := tx.Commit(); err != nil {
		return Batida{}, errs.NewRepositoryError("Erro ao confirmar a batida: " + err.Error())
	}

	return Batida{
		Nome:     colaborador.Nome,
		Foto:     colaborador.Foto,
		Tipo:     tipoBatida(len(batidas)),
		DataHora: agora,
	}, nil
}

func (s *Service) erroRegra(err error) error {
	switch {
	case errors.Is(err, ErrLimiteBatidas):
		return errs.NewValidationError(fmt.Sprintf("Limite de %d batidas no dia atingido", s.config.MaxBatidasDia))
	case errors.Is(err, ErrIntervaloMinimo):
		return errs.NewValidationError(fmt.Sprintf("Aguarde %d minuto(s) entre as batidas", s.config.IntervaloMinimoMinutos))
	default:
		return err
	}
}
