package webutil

import (
	"errors"
	"log"
	"net/http"

	"github.com/manoelmarquesfor/flowtime/internal/errs"
)

func ResponseError(writer http.ResponseWriter, erro error) {
	statusCode, msg := StatusEMensagem(erro)

	detailResponse := struct {
		Detail string `json:"detail"`
	}{
		Detail: msg,
	}

	Response(writer, statusCode, detailResponse)
}

// StatusEMensagem traduz o erro no status HTTP e na mensagem mostrada ao usuário.
// Erros internos viram uma mensagem genérica, e o detalhe vai só para o log.
func StatusEMensagem(erro error) (int, string) {
	var errValidation *errs.ValidationError

	var errUnauthorized *errs.UnauthorizedError

	var errForbidden *errs.ForbiddenError

	var errNotFound *errs.NotFoundError

	var errEntidade *errs.EntidadeError

	var errInternal *errs.InternalError

	var errRepository *errs.RepositoryError

	switch {
	case errors.As(erro, &errValidation):
		return http.StatusBadRequest, erro.Error()

	case errors.As(erro, &errUnauthorized):
		return http.StatusUnauthorized, erro.Error()

	case errors.As(erro, &errForbidden):
		return http.StatusForbidden, erro.Error()

	case errors.As(erro, &errNotFound):
		return http.StatusNotFound, erro.Error()

	case errors.As(erro, &errEntidade):
		return http.StatusUnprocessableEntity, erro.Error()

	case errors.As(erro, &errInternal) || errors.As(erro, &errRepository):
		log.Println(erro)

	default:
		log.Println("Erro nao identificado: " + erro.Error())
	}

	return http.StatusInternalServerError, "Erro interno do servidor"
}
