package auth

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/manoelmarquesfor/flowtime/internal/webutil"

	"github.com/go-chi/httprate"
)

const (
	janelaLimiteLogin = time.Minute

	// O corpo do login é pequeno; só esse tanto é lido para achar o email.
	tamanhoLeituraEmail = 4 * 1024

	mensagemLimiteLogin = "Muitas tentativas de login. Aguarde 1 minuto e tente novamente."
)

type LimiteLogin struct {
	PorEmail int
	PorIP    int
}

func limitarLogin(limite LimiteLogin) []func(http.Handler) http.Handler {
	respostaLimite := httprate.WithLimitHandler(func(w http.ResponseWriter, _ *http.Request) {
		webutil.Response(w, http.StatusTooManyRequests, LoginResponse{Detail: mensagemLimiteLogin})
	})

	return []func(http.Handler) http.Handler{
		httprate.LimitBy(limite.PorIP, janelaLimiteLogin, chavePorIP, respostaLimite),
		httprate.LimitBy(limite.PorEmail, janelaLimiteLogin, chavePorEmail, respostaLimite),
	}
}

// Usa só o endereço da conexão: cabeçalhos como X-Forwarded-For são do cliente
// e deixariam trocar de chave a cada tentativa.
func chavePorIP(r *http.Request) (string, error) {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}

	return httprate.CanonicalizeIP(ip), nil
}

// Lê o começo do corpo para achar o email e devolve o corpo inteiro para o handler.
func chavePorEmail(r *http.Request) (string, error) {
	inicio, err := io.ReadAll(io.LimitReader(r.Body, tamanhoLeituraEmail))
	if err != nil {
		return "", err
	}

	r.Body = struct {
		io.Reader
		io.Closer
	}{io.MultiReader(bytes.NewReader(inicio), r.Body), r.Body}

	var login struct {
		Email string `json:"email"`
	}

	_ = json.Unmarshal(inicio, &login)

	return strings.ToLower(strings.TrimSpace(login.Email)), nil
}
