package relatorio

import (
	"log"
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
	router.Route("/relatorios", func(r chi.Router) {
		r.Use(validateSessaoMiddleware.ValidateCookie)
		r.Get("/colaboradores", h.colaboradores)
		r.Get("/periodo", h.periodo)
		r.Get("/periodo/colaborador/{id}", h.periodo)
		r.Put("/dia/{colaboradorId}/{data}", h.ajustarDia)
		r.Put("/gerar-preenchimento", h.gerarPreenchimento)
	})
}

func (h *Handler) colaboradores(w http.ResponseWriter, r *http.Request) {
	colaboradores, err := h.service.colaboradores(r.Context(), r.URL.Query().Get("ativo"))
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	webutil.Response(w, http.StatusOK, colaboradores)
}

func (h *Handler) periodo(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	if query.Get("output") == "excel" {
		h.excel(w, r)

		return
	}

	registros, err := h.service.periodo(r.Context(),
		query.Get("data_inicio"), query.Get("data_fim"), chi.URLParam(r, "id"), query.Get("ativo"))
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	webutil.Response(w, http.StatusOK, registros)
}

func (h *Handler) ajustarDia(w http.ResponseWriter, r *http.Request) {
	usuarioAutenticado, err := helpauth.GetUserRequisicao(r)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	var request AjusteRequest
	if err := webutil.DecodeJSON(r.Body, &request); err != nil {
		webutil.ResponseError(w, err)

		return
	}

	ajuste, err := h.service.ajustarDia(r.Context(), usuarioAutenticado,
		chi.URLParam(r, "colaboradorId"), chi.URLParam(r, "data"), request)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	webutil.Response(w, http.StatusOK, ajuste)
}

func (h *Handler) gerarPreenchimento(w http.ResponseWriter, r *http.Request) {
	usuarioAutenticado, err := helpauth.GetUserRequisicao(r)
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	query := r.URL.Query()

	resultado, err := h.service.gerarPreenchimento(r.Context(), usuarioAutenticado,
		query.Get("data_inicio"), query.Get("data_fim"), query.Get("colaborador"))
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	webutil.Response(w, http.StatusOK, resultado)
}

func (h *Handler) excel(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	planilha, err := h.service.excel(r.Context(),
		query.Get("data_inicio"), query.Get("data_fim"), chi.URLParam(r, "id"), query.Get("ativo"))
	if err != nil {
		webutil.ResponseError(w, err)

		return
	}

	w.Header().Set("Content-Type", ConteudoXLSX)
	w.Header().Set("Content-Disposition", `attachment; filename="`+planilha.Nome+`"`)
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(planilha.Conteudo); err != nil {
		log.Println("Erro ao enviar a planilha: " + err.Error())
	}
}
