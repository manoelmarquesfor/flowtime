package ponto

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github/manoelmarquesfor/flowtime/internal/errs"
	"github/manoelmarquesfor/flowtime/internal/webutil"

	"github.com/go-chi/chi/v5"
)

const (
	// intervaloPing mantém a conexão viva em proxies e detecta clientes que caíram.
	intervaloPing = 30 * time.Second
	// esperaReconexao é o tempo, em milissegundos, que o navegador espera para reconectar.
	esperaReconexao = 3000
)

type Handler struct {
	broker *Broker
}

func NewHandler(broker *Broker) *Handler {
	return &Handler{
		broker: broker,
	}
}

func (h *Handler) RegisterRoutes(router chi.Router) {
	router.Route("/ponto", func(r chi.Router) {
		r.Get("/eventos", h.eventos)
	})
}

// eventos mantém uma conexão SSE aberta e repassa à tela os eventos do Broker.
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

	if !escrever(w, rc, fmt.Sprintf("retry: %d\n\n", esperaReconexao)) {
		return
	}

	ping := time.NewTicker(intervaloPing)
	defer ping.Stop()

	for {
		select {
		case <-r.Context().Done():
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
