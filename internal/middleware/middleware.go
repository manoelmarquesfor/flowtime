package middleware

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Sem CORS: as telas saem do mesmo servidor que a API, então o navegador não precisa de liberação
// de origem, e outro site não consegue ler as respostas.
func Setup(router *chi.Mux) {
	router.Use(middleware.Logger)
}
