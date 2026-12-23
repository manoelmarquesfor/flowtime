package auth

import (
	"net/http"

	"github.com/manoelmarquesfor/flowtime/internal/config"
	"github.com/manoelmarquesfor/flowtime/internal/errs"
	"github.com/manoelmarquesfor/flowtime/internal/helpauth"
	"github.com/manoelmarquesfor/flowtime/internal/middleware"
	"github.com/manoelmarquesfor/flowtime/internal/webutil"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service *Service
	sessao  config.Sessao
	limite  LimiteLogin
}

func NewHandler(service *Service, sessao config.Sessao, limite LimiteLogin) *Handler {
	return &Handler{
		service: service,
		sessao:  sessao,
		limite:  limite,
	}
}

func (h *Handler) RegisterRoutes(router chi.Router, validateSessaoMiddleware *middleware.ValidateSessaoMiddleware) {
	router.Route("/auth", func(r chi.Router) {
		r.With(limitarLogin(h.limite)...).Post("/login", h.Login)
		r.Delete("/logout", h.Logout)
		r.With(validateSessaoMiddleware.ValidateCookie).Get("/me", h.Me)
	})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var loginRequest LoginRequest

	err := webutil.DecodeJSON(r.Body, &loginRequest)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	sessionID, err := h.service.Login(r.Context(), loginRequest.Email, loginRequest.Password)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	webutil.SetSessionCookie(w, sessionID, h.sessao.Duracao(), h.sessao.CookieSeguro)

	loginResponse := LoginResponse{
		Detail: "Login efetuado com sucesso",
	}

	webutil.Response(w, http.StatusOK, loginResponse)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	sessionID := webutil.GetSessionCookie(r)
	if sessionID == nil {
		webutil.ResponseError(w, errs.NewUnauthorizedError())

		return
	}

	err := h.service.Logout(r.Context(), *sessionID)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	webutil.ClearSessionCookie(w)
	webutil.Response(w, http.StatusOK, LogoutResponse{Detail: "Logout efetuado com sucesso"})
}

// A sessão já foi validada pelo middleware.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	usuario, err := helpauth.GetUserRequisicao(r)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	webutil.Response(w, http.StatusOK, MeResponse{
		ID:     usuario.ID,
		Nome:   usuario.Nome,
		Email:  usuario.Email,
		Perfil: usuario.Perfil,
	})
}
