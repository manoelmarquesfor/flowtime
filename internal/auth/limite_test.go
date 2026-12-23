package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func routerComLimite(limite LimiteLogin, recebido *string) http.Handler {
	router := chi.NewRouter()
	router.With(limitarLogin(limite)...).Post("/login", func(w http.ResponseWriter, r *http.Request) {
		corpo, _ := io.ReadAll(r.Body)
		if recebido != nil {
			*recebido = string(corpo)
		}

		w.WriteHeader(http.StatusOK)
	})

	return router
}

func tentarLogin(t *testing.T, router http.Handler, ip, corpo string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/login", strings.NewReader(corpo))
	req.RemoteAddr = ip + ":40000"
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	return rec
}

func loginJSON(email string) string {
	return fmt.Sprintf(`{"email":%q,"password":"x"}`, email)
}

func TestLimiteLoginPorEmail(t *testing.T) {
	router := routerComLimite(LimiteLogin{PorEmail: 3, PorIP: 100}, nil)

	emails := []string{"ana@x.com", "ANA@x.com", " ana@x.com "}
	for i, email := range emails {
		if rec := tentarLogin(t, router, fmt.Sprintf("10.0.0.%d", i+1), loginJSON(email)); rec.Code != http.StatusOK {
			t.Fatalf("tentativa %d: esperado 200, veio %d", i+1, rec.Code)
		}
	}

	rec := tentarLogin(t, router, "10.0.0.9", loginJSON("ana@x.com"))
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("passou do limite por email, mesmo trocando de IP e de maiúsculas: esperado 429, veio %d", rec.Code)
	}

	var resposta LoginResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resposta); err != nil || resposta.Detail != mensagemLimiteLogin {
		t.Fatalf("resposta do 429: %q (%v)", rec.Body.String(), err)
	}

	if rec := tentarLogin(t, router, "10.0.0.9", loginJSON("bruno@x.com")); rec.Code != http.StatusOK {
		t.Fatalf("outro email não pode ser bloqueado: esperado 200, veio %d", rec.Code)
	}
}

func TestLimiteLoginPorIP(t *testing.T) {
	router := routerComLimite(LimiteLogin{PorEmail: 100, PorIP: 3}, nil)

	for i := range 3 {
		if rec := tentarLogin(t, router, "10.0.0.1", loginJSON(fmt.Sprintf("u%d@x.com", i))); rec.Code != http.StatusOK {
			t.Fatalf("tentativa %d: esperado 200, veio %d", i+1, rec.Code)
		}
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/login", strings.NewReader(loginJSON("outro@x.com")))
	req.RemoteAddr = "10.0.0.1:40001"
	req.Header.Set("X-Forwarded-For", "203.0.113.7")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("passou do limite por IP, mesmo com X-Forwarded-For: esperado 429, veio %d", rec.Code)
	}

	if rec := tentarLogin(t, router, "10.0.0.2", loginJSON("outro@x.com")); rec.Code != http.StatusOK {
		t.Fatalf("outro IP não pode ser bloqueado: esperado 200, veio %d", rec.Code)
	}
}

func TestLimiteLoginEntregaOCorpoInteiro(t *testing.T) {
	var recebido string

	router := routerComLimite(LimiteLogin{PorEmail: 5, PorIP: 5}, &recebido)

	corpo := `{"email":"ana@x.com","password":"` + strings.Repeat("a", tamanhoLeituraEmail*2) + `"}`

	if rec := tentarLogin(t, router, "10.0.0.1", corpo); rec.Code != http.StatusOK {
		t.Fatalf("esperado 200, veio %d", rec.Code)
	}

	if recebido != corpo {
		t.Fatalf("o handler recebeu %d bytes, esperado %d", len(recebido), len(corpo))
	}
}
