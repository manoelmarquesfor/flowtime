package middleware

import (
	"errors"
	"net/http"
	"time"

	"github.com/manoelmarquesfor/flowtime/internal/errs"
	"github.com/manoelmarquesfor/flowtime/internal/helpauth"

	"github.com/manoelmarquesfor/flowtime/internal/webutil"
)

type ValidateSessaoMiddleware struct {
	helpAuthRepository *helpauth.Repository
	duracaoSessao      time.Duration
}

func NewValidateSessaoMiddleware(helpAuthRepository *helpauth.Repository, duracaoSessao time.Duration) *ValidateSessaoMiddleware {
	return &ValidateSessaoMiddleware{
		helpAuthRepository: helpAuthRepository,
		duracaoSessao:      duracaoSessao,
	}
}

func (m *ValidateSessaoMiddleware) ValidateCookie(h http.Handler) http.Handler {
	fn := func(writer http.ResponseWriter, request *http.Request) {
		sessao := webutil.GetSessionCookie(request)
		if sessao == nil {
			webutil.ResponseError(writer, errs.NewUnauthorizedError())

			return
		}

		usuarioRepository, err := m.helpAuthRepository.UsuarioBySessao(request.Context(), *sessao)
		if err != nil {
			var notFoundErr *errs.NotFoundError
			if errors.As(err, &notFoundErr) {
				webutil.ResponseError(writer, errs.NewUnauthorizedError())

				return
			}

			webutil.ResponseError(writer, err)

			return
		}

		if !usuarioRepository.Ativo || sessaoVencida(usuarioRepository, time.Now(), m.duracaoSessao) {
			webutil.ResponseError(writer, errs.NewUnauthorizedError())

			return
		}

		h.ServeHTTP(writer, helpauth.SetUserRequisicao(request, usuarioRepository.ToUsuarioAutenticado()))
	}

	return http.HandlerFunc(fn)
}

// sessaoVencida aplica no servidor a mesma validade do cookie: o navegador apaga o cookie
// vencido, mas uma cópia dele continuaria valendo sem esta checagem.
func sessaoVencida(usuario helpauth.UsuarioRepository, agora time.Time, duracao time.Duration) bool {
	if !usuario.DtLogin.Valid {
		return true
	}

	return !usuario.DtLogin.Time.Add(duracao).After(agora)
}
