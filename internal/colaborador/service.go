package colaborador

import (
	"context"
	"errors"
	"strconv"

	"github.com/manoelmarquesfor/flowtime/internal/errs"
	"github.com/manoelmarquesfor/flowtime/internal/helpauth"
	"github.com/manoelmarquesfor/flowtime/internal/webutil"

	"github.com/google/uuid"
)

type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) get(
	ctx context.Context,
	idColaborador string,
	usuarioAutenticado helpauth.UsuarioAutenticado,
) (Colaborador, error) {
	var result Colaborador

	if !helpauth.PerfilIsAdmin(usuarioAutenticado) {
		return result, errs.NewForbiddenError()
	}

	colaboradorID, err := uuid.Parse(idColaborador)
	if err != nil {
		return result, errs.NewValidationError("ID inválido")
	}

	colaboradorRepository, err := s.repository.ByID(ctx, colaboradorID)
	if err != nil {
		return result, err
	}

	return colaboradorRepository.toColaborador(), nil
}

func (s *Service) getAll(
	ctx context.Context,
	usuarioAutenticado helpauth.UsuarioAutenticado,
	ativo string,
) ([]Colaborador, error) {
	result := []Colaborador{}

	if !helpauth.PerfilIsAdmin(usuarioAutenticado) {
		return result, errs.NewForbiddenError()
	}

	ativoBool := true

	if ativo != "" {
		var err error

		ativoBool, err = strconv.ParseBool(ativo)
		if err != nil {
			return result, errs.NewValidationError("Erro ao converter parâmetro 'ativo' para booleano")
		}
	}

	colaboradoresRepository, err := s.repository.All(ctx, &ativoBool)
	if err != nil {
		return result, err
	}

	for _, colaboradorRepository := range colaboradoresRepository {
		result = append(result, colaboradorRepository.toColaborador())
	}

	return result, nil
}

func (s *Service) create(
	ctx context.Context,
	colaborador CreateRequest,
	usuarioAutenticado helpauth.UsuarioAutenticado,
) (Colaborador, error) {
	var result Colaborador

	if !helpauth.PerfilIsAdmin(usuarioAutenticado) {
		return result, errs.NewForbiddenError()
	}

	colaborador = colaborador.normalizar()

	err := webutil.ValidateStruct(colaborador)
	if err != nil {
		return result, errs.NewValidationError(err.Error())
	}

	var errNotFound *errs.NotFoundError

	colaboradoresRepository, err := s.repository.All(ctx, nil)
	if err != nil && !errors.As(err, &errNotFound) {
		return result, err
	}

	colaboradorCreate := colaborador.toRepositoryCreate()

	for _, colab := range colaboradoresRepository {
		if colab.Tag == colaboradorCreate.Tag {
			return result, errs.NewValidationError("Tag ja cadastrada")
		}
	}

	foto, err := processarFoto(colaborador.Foto)
	if err != nil {
		return result, err
	}

	colaboradorCreate.TemFoto = true

	err = s.repository.Create(ctx, colaboradorCreate, foto)
	if err != nil {
		return result, err
	}

	return colaboradorCreate.toColaborador(), nil
}

func (s *Service) update(
	ctx context.Context,
	idColaborador string,
	request UpdateRequest,
	usuarioAutenticado helpauth.UsuarioAutenticado,
) (Colaborador, error) {
	var result Colaborador

	if !helpauth.PerfilIsAdmin(usuarioAutenticado) {
		return result, errs.NewForbiddenError()
	}

	colaboradorID, err := uuid.Parse(idColaborador)
	if err != nil {
		return result, errs.NewValidationError("ID inválido")
	}

	request = request.normalizar()

	if err := webutil.ValidateStruct(request); err != nil {
		return result, errs.NewValidationError(err.Error())
	}

	colaboradorRepository, err := s.repository.ByID(ctx, colaboradorID)
	if err != nil {
		return result, err
	}

	colaboradores, err := s.repository.All(ctx, nil)
	if err != nil {
		return result, err
	}

	for _, colab := range colaboradores {
		if colab.ID != colaboradorID && colab.Tag == request.Tag {
			return result, errs.NewValidationError("Tag ja cadastrada")
		}
	}

	colaboradorRepository.Nome = request.Nome
	colaboradorRepository.Tag = request.Tag
	colaboradorRepository.Setor = request.Setor

	if err := s.repository.Update(ctx, colaboradorRepository); err != nil {
		return result, err
	}

	return colaboradorRepository.toColaborador(), nil
}

func (s *Service) foto(
	ctx context.Context,
	idColaborador string,
	usuarioAutenticado helpauth.UsuarioAutenticado,
) ([]byte, error) {
	if !helpauth.PerfilIsAdmin(usuarioAutenticado) {
		return nil, errs.NewForbiddenError()
	}

	colaboradorID, err := uuid.Parse(idColaborador)
	if err != nil {
		return nil, errs.NewValidationError("ID inválido")
	}

	return s.repository.Foto(ctx, colaboradorID)
}

func (s *Service) atualizarFoto(
	ctx context.Context,
	idColaborador string,
	request FotoRequest,
	usuarioAutenticado helpauth.UsuarioAutenticado,
) (Colaborador, error) {
	var result Colaborador

	if !helpauth.PerfilIsAdmin(usuarioAutenticado) {
		return result, errs.NewForbiddenError()
	}

	colaboradorID, err := uuid.Parse(idColaborador)
	if err != nil {
		return result, errs.NewValidationError("ID inválido")
	}

	foto, err := processarFoto(request.Foto)
	if err != nil {
		return result, err
	}

	if err := s.repository.AtualizarFoto(ctx, colaboradorID, foto); err != nil {
		return result, err
	}

	colaboradorRepository, err := s.repository.ByID(ctx, colaboradorID)
	if err != nil {
		return result, err
	}

	return colaboradorRepository.toColaborador(), nil
}

func (s *Service) alterarSituacao(
	ctx context.Context,
	idColaborador string,
	usuarioAutenticado helpauth.UsuarioAutenticado,
) (Colaborador, error) {
	var result Colaborador

	if !helpauth.PerfilIsAdmin(usuarioAutenticado) {
		return result, errs.NewForbiddenError()
	}

	colaboradorID, err := uuid.Parse(idColaborador)
	if err != nil {
		return result, errs.NewValidationError("ID inválido")
	}

	colaboradorRepository, err := s.repository.ByID(ctx, colaboradorID)
	if err != nil {
		return result, err
	}

	colaboradorRepository.Ativo = !colaboradorRepository.Ativo

	err = s.repository.Update(ctx, colaboradorRepository)
	if err != nil {
		return result, err
	}

	return colaboradorRepository.toColaborador(), nil
}
