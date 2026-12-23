package helpauth

import (
	"context"
	"net/http"

	"github.com/manoelmarquesfor/flowtime/internal/constantes"
	"github.com/manoelmarquesfor/flowtime/internal/errs"
)

type contextKey string

const (
	userContextKey contextKey = "usuario"
)

func GetUserRequisicao(r *http.Request) (UsuarioAutenticado, error) {
	userContext := r.Context().Value(userContextKey)
	if userContext == nil {
		return UsuarioAutenticado{}, errs.NewInternalError("Usuário não encontrado no contexto da requisição")
	}

	usuario, ok := userContext.(*UsuarioAutenticado)
	if !ok {
		return UsuarioAutenticado{}, errs.NewInternalError("Usuário no contexto da requisição tem tipo incorreto")
	}

	return *usuario, nil
}

func SetUserRequisicao(r *http.Request, user *UsuarioAutenticado) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), userContextKey, user))
}

func PerfilIsAdmin(usuario UsuarioAutenticado) bool {
	return usuario.Perfil == constantes.PerfilAdmin || usuario.Perfil == constantes.PerfilMaster
}

func PerfilIsUser(usuario UsuarioAutenticado) bool {
	return usuario.Perfil == constantes.PerfilUser
}
