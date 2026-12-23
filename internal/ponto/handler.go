package ponto

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/manoelmarquesfor/flowtime/internal/config"
	"github.com/manoelmarquesfor/flowtime/internal/errs"
	"github.com/manoelmarquesfor/flowtime/internal/webutil"

	"github.com/go-chi/chi/v5"
)

const (
	// intervaloPing mantém a conexão viva em proxies e detecta clientes que caíram.
	intervaloPing     = 30 * time.Second
	esperaReconexaoMs = 3000
)

type Handler struct {
	service *Service
	broker  *Broker
}

func NewHandler(service *Service, broker *Broker) *Handler {
	return &Handler{
		service: service,
		broker:  broker,
	}
}

func (h *Handler) RegisterRoutes(router chi.Router, aparelhos []config.Aparelho) {
	router.Route("/ponto", func(r chi.Router) {
		r.Get("/eventos", h.eventos)
		r.With(autenticarAparelho(aparelhos)).Post("/registrar/tag/{tag}", h.registrarPorTag)
	})
}

// registrarPorTag responde ao aparelho e avisa as telas com os mesmos dados: o aparelho que lê a tag
// nem sempre é o que mostra a tela.
func (h *Handler) registrarPorTag(w http.ResponseWriter, r *http.Request) {
	batida, err := h.service.RegistrarPorTag(r.Context(), chi.URLParam(r, "tag"), aparelhoDaRequisicao(r))
	if err != nil {
		status, mensagem := webutil.StatusEMensagem(err)
		recusada := BatidaRecusada{Detail: mensagem}

		h.broker.Publicar(Evento{Tipo: EventoDetail, Dados: recusada})
		webutil.Response(w, status, recusada)

		return
	}

	registrada := batida.toRegistrada()

	h.broker.Publicar(Evento{Tipo: EventoEntidade, Dados: registrada})
	webutil.Response(w, http.StatusCreated, registrada)
}

func (h *Handler) eventos(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)

	// O servidor tem WriteTimeout; esta conexão é longa, então o prazo é removido só aqui.
	if err := rc.SetWriteDeadline(time.Time{}); err != nil {
		webutil.ResponseError(w, errs.NewInternalError("SSE indisponível: "+err.Error()))

		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no") // desliga o buffer em proxies como o nginx

	ch := h.broker.inscrever()
	defer h.broker.cancelar(ch)

	if !escrever(w, rc, fmt.Sprintf("retry: %d\n\n", esperaReconexaoMs)) {
		return
	}

	ping := time.NewTicker(intervaloPing)
	defer ping.Stop()

	for {
		select {
		case <-r.Context().Done():
			return

		case <-h.broker.encerrado:
			return

		case <-ping.C:
			if !escrever(w, rc, ": ping\n\n") {
				return
			}

		case evento := <-ch:
			dados, err := json.Marshal(evento.Dados)
			if err != nil {
				log.Printf("SSE: evento %q inválido: %v", evento.Tipo, err)

				continue
			}

			if !escrever(w, rc, fmt.Sprintf("event: %s\ndata: %s\n\n", evento.Tipo, dados)) {
				return
			}
		}
	}
}

func escrever(w http.ResponseWriter, rc *http.ResponseController, mensagem string) bool {
	if _, err := fmt.Fprint(w, mensagem); err != nil {
		return false
	}

	return rc.Flush() == nil
}
