package usuario

import (
	"net/http"

	"github.com/manoelmarquesfor/flowtime/internal/helpauth"
	"github.com/manoelmarquesfor/flowtime/internal/middleware"
	"github.com/manoelmarquesfor/flowtime/internal/webutil"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) RegisterRoutes(router chi.Router, validateSessaoMiddleware *middleware.ValidateSessaoMiddleware) {
	router.Route("/usuario", func(r chi.Router) {
		r.Use(validateSessaoMiddleware.ValidateCookie)
		r.Get("/", h.getAll)
		r.Get("/perfil", h.perfil)
		r.Put("/perfil", h.atualizarPerfil)
		r.Get("/{id}", h.get)
		r.Post("/", h.create)
		r.Put("/alterar-situacao/{id}", h.alterarSituacao)
		r.Delete("/{id}", h.delete)
		r.Put("/{id}/senha", h.redefinirSenha)
	})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	usuarioAutenticado, err := helpauth.GetUserRequisicao(r)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	id := chi.URLParam(r, "id")

	user, err := h.service.get(r.Context(), id, usuarioAutenticado)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	webutil.Response(w, http.StatusOK, user)
}

func (h *Handler) getAll(w http.ResponseWriter, r *http.Request) {
	usuarioAutenticado, err := helpauth.GetUserRequisicao(r)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	ativo := r.URL.Query().Get("ativo")

	users, err := h.service.getAll(r.Context(), usuarioAutenticado, ativo)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	webutil.Response(w, http.StatusOK, users)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	usuarioAutenticado, err := helpauth.GetUserRequisicao(r)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	var usuario UsuarioCreate

	err = webutil.DecodeJSON(r.Body, &usuario)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	userCreated, err := h.service.create(r.Context(), usuario, usuarioAutenticado)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	webutil.Response(w, http.StatusCreated, userCreated)
}

func (h *Handler) alterarSituacao(w http.ResponseWriter, r *http.Request) {
	usuarioAutenticado, err := helpauth.GetUserRequisicao(r)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	id := chi.URLParam(r, "id")

	userUpdated, err := h.service.alterarSituacao(r.Context(), id, usuarioAutenticado)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	webutil.Response(w, http.StatusOK, userUpdated)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	usuarioAutenticado, err := helpauth.GetUserRequisicao(r)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	id := chi.URLParam(r, "id")

	err = h.service.delete(r.Context(), id, usuarioAutenticado)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	response := DeleteUsuarioResponse{
		ID:     id,
		Detail: "Usuário deletado com sucesso",
	}

	webutil.Response(w, http.StatusOK, response)
}

func (h *Handler) perfil(w http.ResponseWriter, r *http.Request) {
	usuarioAutenticado, err := helpauth.GetUserRequisicao(r)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	user, err := h.service.perfil(r.Context(), usuarioAutenticado)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	webutil.Response(w, http.StatusOK, user)
}

func (h *Handler) atualizarPerfil(w http.ResponseWriter, r *http.Request) {
	usuarioAutenticado, err := helpauth.GetUserRequisicao(r)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	var dados PerfilUpdate

	err = webutil.DecodeJSON(r.Body, &dados)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	err = h.service.atualizarPerfil(r.Context(), dados, usuarioAutenticado)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	webutil.ClearSessionCookie(w)
	webutil.Response(w, http.StatusOK, DetailResponse{Detail: "Perfil atualizado. Faça login novamente."})
}

func (h *Handler) redefinirSenha(w http.ResponseWriter, r *http.Request) {
	usuarioAutenticado, err := helpauth.GetUserRequisicao(r)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	var dados SenhaRedefinir

	err = webutil.DecodeJSON(r.Body, &dados)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	id := chi.URLParam(r, "id")

	err = h.service.redefinirSenha(r.Context(), id, dados, usuarioAutenticado)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	webutil.Response(w, http.StatusOK, DetailResponse{Detail: "Senha redefinida com sucesso"})
}
