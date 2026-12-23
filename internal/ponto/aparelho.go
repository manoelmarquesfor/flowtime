package ponto

import (
	"context"
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/manoelmarquesfor/flowtime/internal/config"
	"github.com/manoelmarquesfor/flowtime/internal/errs"
	"github.com/manoelmarquesfor/flowtime/internal/webutil"
)

type contextKey string

const aparelhoContextKey contextKey = "aparelho"

// autenticarAparelho aceita só requisições com "Authorization: Bearer <token>" de um aparelho
// do config.toml e guarda o nome do aparelho no contexto.
func autenticarAparelho(aparelhos []config.Aparelho) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok {
				webutil.ResponseError(w, errs.NewUnauthorizedError())

				return
			}

			nome, ok := aparelhoPorToken(aparelhos, strings.TrimSpace(token))
			if !ok {
				webutil.ResponseError(w, errs.NewUnauthorizedError())

				return
			}

			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), aparelhoContextKey, nome)))
		})
	}
}

func aparelhoPorToken(aparelhos []config.Aparelho, token string) (string, bool) {
	nome, encontrado := "", false

	// Compara com todos, em tempo constante, para não revelar pelo tempo de resposta qual token chegou perto.
	for _, a := range aparelhos {
		if subtle.ConstantTimeCompare([]byte(a.Token), []byte(token)) == 1 {
			nome, encontrado = a.Nome, true
		}
	}

	return nome, encontrado
}

func aparelhoDaRequisicao(r *http.Request) string {
	nome, _ := r.Context().Value(aparelhoContextKey).(string)

	return nome
}
