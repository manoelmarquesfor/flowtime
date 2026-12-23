package ponto

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func TestPublicarNaoBloqueiaComClienteLento(t *testing.T) {
	broker := NewBroker()
	lento := broker.inscrever()

	feito := make(chan struct{})

	go func() {
		for range tamanhoFilaCliente * 2 {
			broker.Publicar(Evento{Tipo: EventoClear, Dados: struct{}{}})
		}

		close(feito)
	}()

	select {
	case <-feito:
	case <-time.After(time.Second):
		t.Fatal("Publicar bloqueou com um cliente que não lê")
	}

	if len(lento) != tamanhoFilaCliente {
		t.Fatalf("fila do cliente lento: esperado %d, veio %d", tamanhoFilaCliente, len(lento))
	}
}

func TestEventosSobreviveAoWriteTimeout(t *testing.T) {
	broker := NewBroker()

	router := chi.NewRouter()
	router.Use(middleware.Logger) // o mesmo middleware da aplicação, que envolve o ResponseWriter
	NewHandler(nil, broker).RegisterRoutes(router, nil)

	srv := httptest.NewUnstartedServer(router)
	srv.Config.WriteTimeout = 500 * time.Millisecond

	srv.Start()
	defer srv.Close()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+"/ponto/eventos", nil)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("conectar: %v", err)
	}
	defer resp.Body.Close()

	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("Content-Type: esperado text/event-stream, veio %q", ct)
	}

	linhas := make(chan string)

	go func(corpo io.Reader) {
		scanner := bufio.NewScanner(corpo)
		for scanner.Scan() {
			linhas <- scanner.Text()
		}

		close(linhas)
	}(resp.Body)

	// Passa do WriteTimeout antes de publicar.
	time.Sleep(time.Second)

	if broker.Clientes() != 1 {
		t.Fatalf("clientes conectados: esperado 1, veio %d", broker.Clientes())
	}

	broker.Publicar(Evento{Tipo: EventoEntidade, Dados: map[string]string{"nome": "Maria"}})

	timeout := time.After(2 * time.Second)

	for {
		select {
		case linha, ok := <-linhas:
			if !ok {
				t.Fatal("a conexão fechou antes do evento chegar")
			}

			if strings.HasPrefix(linha, "data: ") {
				if linha != `data: {"nome":"Maria"}` {
					t.Fatalf("dados do evento: %q", linha)
				}

				return
			}
		case <-timeout:
			t.Fatal("o evento não chegou")
		}
	}
}

func TestEventosEncerraNoShutdown(t *testing.T) {
	broker := NewBroker()

	router := chi.NewRouter()
	NewHandler(nil, broker).RegisterRoutes(router, nil)

	srv := httptest.NewUnstartedServer(router)
	srv.Config.RegisterOnShutdown(broker.Encerrar)

	srv.Start()
	defer srv.Close()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+"/ponto/eventos", nil)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("conectar: %v", err)
	}
	defer resp.Body.Close()

	if _, err := bufio.NewReader(resp.Body).ReadString('\n'); err != nil {
		t.Fatalf("ler o retry: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := srv.Config.Shutdown(ctx); err != nil {
		t.Fatalf("shutdown com cliente SSE conectado: %v", err)
	}
}
