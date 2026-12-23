package colaborador

import (
	"net/http"

	"github.com/manoelmarquesfor/flowtime/internal/helpauth"
	"github.com/manoelmarquesfor/flowtime/internal/middleware"
	"github.com/manoelmarquesfor/flowtime/internal/webutil"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

// A foto em base64 ocupa 4/3 do tamanho; a folga cobre os demais campos do JSON.
const tamanhoMaximoCorpo = tamanhoMaximoFoto*4/3 + 16*1024

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) RegisterRoutes(router chi.Router, validateSessaoMiddleware *middleware.ValidateSessaoMiddleware) {
	router.Route("/colaborador", func(r chi.Router) {
		r.Use(validateSessaoMiddleware.ValidateCookie)
		r.Get("/", h.getAll)
		r.Get("/{id}", h.get)
		r.With(chimiddleware.RequestSize(tamanhoMaximoCorpo)).Post("/", h.create)
		r.Put("/alterar-situacao/{id}", h.alterarSituacao)
		r.Put("/{id}", h.update)
		r.Get("/{id}/foto", h.foto)
		r.With(chimiddleware.RequestSize(tamanhoMaximoCorpo)).Put("/{id}/foto", h.atualizarFoto)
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

	colaboradores, err := h.service.getAll(r.Context(), usuarioAutenticado, ativo)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	webutil.Response(w, http.StatusOK, colaboradores)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	usuarioAutenticado, err := helpauth.GetUserRequisicao(r)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	var colaborador CreateRequest

	err = webutil.DecodeJSON(r.Body, &colaborador)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	colaboradorCreated, err := h.service.create(r.Context(), colaborador, usuarioAutenticado)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	webutil.Response(w, http.StatusCreated, colaboradorCreated)
}

func (h *Handler) alterarSituacao(w http.ResponseWriter, r *http.Request) {
	usuarioAutenticado, err := helpauth.GetUserRequisicao(r)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	id := chi.URLParam(r, "id")

	colaboradorUpdated, err := h.service.alterarSituacao(r.Context(), id, usuarioAutenticado)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	webutil.Response(w, http.StatusOK, colaboradorUpdated)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	usuarioAutenticado, err := helpauth.GetUserRequisicao(r)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	var request UpdateRequest

	err = webutil.DecodeJSON(r.Body, &request)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	colaboradorUpdated, err := h.service.update(r.Context(), chi.URLParam(r, "id"), request, usuarioAutenticado)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	webutil.Response(w, http.StatusOK, colaboradorUpdated)
}

func (h *Handler) foto(w http.ResponseWriter, r *http.Request) {
	usuarioAutenticado, err := helpauth.GetUserRequisicao(r)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	foto, err := h.service.foto(r.Context(), chi.URLParam(r, "id"), usuarioAutenticado)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	w.Header().Set("Content-Type", "image/jpeg")
	// A foto pode ser trocada a qualquer momento, então o navegador não reaproveita a cópia antiga.
	w.Header().Set("Cache-Control", "private, no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(foto)
}

func (h *Handler) atualizarFoto(w http.ResponseWriter, r *http.Request) {
	usuarioAutenticado, err := helpauth.GetUserRequisicao(r)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	var request FotoRequest

	err = webutil.DecodeJSON(r.Body, &request)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	colaboradorUpdated, err := h.service.atualizarFoto(r.Context(), chi.URLParam(r, "id"), request, usuarioAutenticado)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	webutil.Response(w, http.StatusOK, colaboradorUpdated)
}
