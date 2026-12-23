package ponto

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/manoelmarquesfor/flowtime/internal/config"

	"github.com/go-chi/chi/v5"
)

const tokenTeste = "token-do-aparelho-de-teste"

func novoRouterTeste(t *testing.T) (*chi.Mux, *Broker) {
	t.Helper()

	db := novoBancoTeste(t)
	agora := time.Date(2026, 12, 22, 11, 0, 0, 0, time.UTC)

	var chamadas int

	service := novoServiceTeste(t, db, func() time.Time {
		chamadas++

		return agora.Add(time.Duration(chamadas) * time.Hour)
	})

	broker := NewBroker()
	router := chi.NewRouter()
	NewHandler(service, broker).RegisterRoutes(router, []config.Aparelho{{Nome: aparelhoTeste, Token: tokenTeste}})

	return router, broker
}

func registrar(t *testing.T, router http.Handler, tag, authorization string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/ponto/registrar/tag/"+tag, nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	return rec
}

func TestRegistrarPorTagExigeTokenDoAparelho(t *testing.T) {
	router, broker := novoRouterTeste(t)

	ch := broker.inscrever()
	defer broker.cancelar(ch)

	for nome, auth := range map[string]string{
		"sem cabeçalho":  "",
		"sem Bearer":     tokenTeste,
		"token errado":   "Bearer token-que-nao-existe-aqui",
		"token parecido": "Bearer " + tokenTeste + "x",
	} {
		if rec := registrar(t, router, tagTeste, auth); rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s: esperava 401, veio %d", nome, rec.Code)
		}
	}

	select {
	case evento := <-ch:
		t.Fatalf("requisição sem token válido não deveria avisar as telas, veio %+v", evento)
	default:
	}
}

func TestRegistrarPorTagRespondeOMesmoQueEnviaPorSSE(t *testing.T) {
	router, broker := novoRouterTeste(t)

	ch := broker.inscrever()
	defer broker.cancelar(ch)

	rec := registrar(t, router, tagTeste, "Bearer "+tokenTeste)
	if rec.Code != http.StatusCreated {
		t.Fatalf("esperava 201, veio %d: %s", rec.Code, rec.Body.String())
	}

	evento := <-ch
	if evento.Tipo != EventoEntidade {
		t.Fatalf("esperava evento entidade, veio %s", evento.Tipo)
	}

	conferirMesmoJSON(t, rec.Body.Bytes(), evento.Dados)

	var resposta BatidaRegistrada
	if err := json.Unmarshal(rec.Body.Bytes(), &resposta); err != nil {
		t.Fatal(err)
	}

	if resposta.Nome != "Maria" || resposta.Tipo != "entrada" || resposta.DataHora == "" || resposta.Imagem == "" {
		t.Fatalf("resposta incompleta: %+v", resposta)
	}
}

func TestRegistrarPorTagRecusadaRespondeOMesmoQueEnviaPorSSE(t *testing.T) {
	router, broker := novoRouterTeste(t)

	ch := broker.inscrever()
	defer broker.cancelar(ch)

	rec := registrar(t, router, "NAOEXISTE", "Bearer "+tokenTeste)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("esperava 404, veio %d", rec.Code)
	}

	evento := <-ch
	if evento.Tipo != EventoDetail {
		t.Fatalf("esperava evento detail, veio %s", evento.Tipo)
	}

	conferirMesmoJSON(t, rec.Body.Bytes(), evento.Dados)
}

func conferirMesmoJSON(t *testing.T, resposta []byte, dadosEvento any) {
	t.Helper()

	evento, err := json.Marshal(dadosEvento)
	if err != nil {
		t.Fatal(err)
	}

	var a, b any
	if err := json.Unmarshal(resposta, &a); err != nil {
		t.Fatal(err)
	}

	if err := json.Unmarshal(evento, &b); err != nil {
		t.Fatal(err)
	}

	ja, _ := json.Marshal(a)

	jb, _ := json.Marshal(b)
	if string(ja) != string(jb) {
		t.Fatalf("resposta e evento diferentes:\nresposta: %s\nevento:   %s", ja, jb)
	}
}
