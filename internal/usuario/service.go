package usuario

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/manoelmarquesfor/flowtime/internal/constantes"
	"github.com/manoelmarquesfor/flowtime/internal/errs"
	"github.com/manoelmarquesfor/flowtime/internal/helpauth"
	"github.com/manoelmarquesfor/flowtime/internal/webutil"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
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
	idUsuario string,
	usuarioAutenticado helpauth.UsuarioAutenticado,
) (Usuario, error) {
	var result Usuario

	if !helpauth.PerfilIsAdmin(usuarioAutenticado) {
		return result, errs.NewForbiddenError()
	}

	userID, err := uuid.Parse(idUsuario)
	if err != nil {
		return result, errs.NewValidationError("ID inválido")
	}

	usuarioRepository, err := s.repository.UsuarioByID(ctx, userID)
	if err != nil {
		return result, err
	}

	return usuarioRepository.ToUsuario(), nil
}

func (s *Service) getAll(
	ctx context.Context,
	usuarioAutenticado helpauth.UsuarioAutenticado,
	ativo string,
) ([]Usuario, error) {
	result := []Usuario{}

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

	usuariosRepository, err := s.repository.UsuarioAll(ctx, &ativoBool)
	if err != nil {
		return result, err
	}

	for _, usuarioRepository := range usuariosRepository {
		result = append(result, usuarioRepository.ToUsuario())
	}

	return result, nil
}

func (s *Service) create(
	ctx context.Context,
	usuario UsuarioCreate,
	usuarioAutenticado helpauth.UsuarioAutenticado,
) (Usuario, error) {
	var result Usuario

	if !helpauth.PerfilIsAdmin(usuarioAutenticado) {
		return result, errs.NewForbiddenError()
	}

	// Antes de validar, para que um nome só com espaços seja recusado.
	usuario.Nome = strings.TrimSpace(usuario.Nome)
	usuario.Email = strings.TrimSpace(usuario.Email)

	err := webutil.ValidateStruct(usuario)
	if err != nil {
		return result, errs.NewValidationError(err.Error())
	}

	if usuario.Perfil == constantes.PerfilAdmin && usuarioAutenticado.Perfil != constantes.PerfilMaster {
		return result, errs.NewValidationError("Apenas o master pode criar um admin")
	}

	newSenha, err := bcrypt.GenerateFromPassword([]byte(usuario.Password), bcrypt.DefaultCost)
	if err != nil {
		return result, errs.NewValidationError("Erro ao gerar senha")
	}

	var errNotFound *errs.NotFoundError

	usuarioRepository, err := s.repository.UsuarioByEmail(ctx, usuario.Email)
	if err != nil && !errors.As(err, &errNotFound) {
		return result, err
	}

	if usuarioRepository.ID != uuid.Nil {
		return result, errs.NewValidationError("Email já cadastrado")
	}

	usuarioCreate := usuario.UsuarioCreateRepository(string(newSenha))

	err = s.repository.UsuarioCreate(ctx, usuarioCreate)
	if err != nil {
		return result, err
	}

	return usuarioCreate.ToUsuario(), nil
}

func (s *Service) delete(
	ctx context.Context,
	idUsuario string,
	usuarioAutenticado helpauth.UsuarioAutenticado,
) error {
	if !helpauth.PerfilIsAdmin(usuarioAutenticado) {
		return errs.NewForbiddenError()
	}

	userID, err := uuid.Parse(idUsuario)
	if err != nil {
		return errs.NewValidationError("ID inválido")
	}

	alvo, err := s.repository.UsuarioByID(ctx, userID)
	if err != nil {
		return err
	}

	if err := validarGerenciamento(alvo, usuarioAutenticado, "excluir"); err != nil {
		return err
	}

	// A auditoria do relatório de ponto aponta para o usuário: excluí-lo apagaria quem fez cada ajuste.
	temRegistro, err := s.repository.UsuarioTemRegistroPonto(ctx, userID)
	if err != nil {
		return err
	}

	if temRegistro {
		return errs.NewEntidadeError("Usuário com registros no relatório de ponto não pode ser excluído, apenas inativado")
	}

	return s.repository.UsuarioDelete(ctx, userID)
}

func (s *Service) alterarSituacao(
	ctx context.Context,
	idUsuario string,
	usuarioAutenticado helpauth.UsuarioAutenticado,
) (Usuario, error) {
	var result Usuario

	if !helpauth.PerfilIsAdmin(usuarioAutenticado) {
		return result, errs.NewForbiddenError()
	}

	userID, err := uuid.Parse(idUsuario)
	if err != nil {
		return result, errs.NewValidationError("ID inválido")
	}

	alvo, err := s.repository.UsuarioByID(ctx, userID)
	if err != nil {
		return result, err
	}

	// Um MASTER inativo (estado herdado de versões antigas) pode ser reativado; nunca inativado.
	reativandoMaster := alvo.Perfil == constantes.PerfilMaster && !alvo.Ativo
	if !reativandoMaster {
		if err := validarGerenciamento(alvo, usuarioAutenticado, "inativar"); err != nil {
			return result, err
		}
	}

	alvo.Ativo = !alvo.Ativo

	err = s.repository.UsuarioAlterarSituacao(ctx, userID, alvo.Ativo)
	if err != nil {
		return result, err
	}

	return alvo.ToUsuario(), nil
}

func validarGerenciamento(alvo UsuarioRepository, autenticado helpauth.UsuarioAutenticado, acao string) error {
	if alvo.ID == autenticado.ID {
		return errs.NewValidationError("Não é permitido " + acao + " o próprio usuário")
	}

	if alvo.Perfil == constantes.PerfilMaster {
		return errs.NewValidationError("O usuário master não pode ser inativado nem excluído")
	}

	if alvo.Perfil == constantes.PerfilAdmin && autenticado.Perfil != constantes.PerfilMaster {
		return errs.NewValidationError("Apenas o master pode inativar ou excluir um admin")
	}

	return nil
}

func (s *Service) perfil(
	ctx context.Context,
	usuarioAutenticado helpauth.UsuarioAutenticado,
) (Usuario, error) {
	usuarioRepository, err := s.repository.UsuarioByID(ctx, usuarioAutenticado.ID)
	if err != nil {
		return Usuario{}, err
	}

	return usuarioRepository.ToUsuario(), nil
}

func (s *Service) atualizarPerfil(
	ctx context.Context,
	dados PerfilUpdate,
	usuarioAutenticado helpauth.UsuarioAutenticado,
) error {
	dados.Nome = strings.TrimSpace(dados.Nome)

	if err := webutil.ValidateStruct(dados); err != nil {
		return errs.NewValidationError(err.Error())
	}

	var novaSenha *string

	if dados.NovaSenha != "" {
		if dados.SenhaAtual == "" {
			return errs.NewValidationError("Informe a senha atual para trocar a senha")
		}

		senhaAtual, err := s.repository.UsuarioSenhaByID(ctx, usuarioAutenticado.ID)
		if err != nil {
			return err
		}

		if bcrypt.CompareHashAndPassword([]byte(senhaAtual), []byte(dados.SenhaAtual)) != nil {
			return errs.NewValidationError("Senha atual incorreta")
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(dados.NovaSenha), bcrypt.DefaultCost)
		if err != nil {
			return errs.NewValidationError("Erro ao gerar senha")
		}

		senha := string(hash)
		novaSenha = &senha
	}

	return s.repository.UsuarioPerfilUpdate(ctx, usuarioAutenticado.ID, dados.Nome, novaSenha)
}

func (s *Service) redefinirSenha(
	ctx context.Context,
	idUsuario string,
	dados SenhaRedefinir,
	usuarioAutenticado helpauth.UsuarioAutenticado,
) error {
	if usuarioAutenticado.Perfil != constantes.PerfilMaster {
		return errs.NewForbiddenError()
	}

	userID, err := uuid.Parse(idUsuario)
	if err != nil {
		return errs.NewValidationError("ID inválido")
	}

	if userID == usuarioAutenticado.ID {
		return errs.NewValidationError("Para alterar a própria senha, use o Perfil")
	}

	if err := webutil.ValidateStruct(dados); err != nil {
		return errs.NewValidationError(err.Error())
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(dados.NovaSenha), bcrypt.DefaultCost)
	if err != nil {
		return errs.NewValidationError("Erro ao gerar senha")
	}

	return s.repository.UsuarioSenhaUpdate(ctx, userID, string(hash))
}
