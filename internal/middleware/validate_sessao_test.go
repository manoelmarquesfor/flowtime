package middleware

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/manoelmarquesfor/flowtime/internal/database"
	"github.com/manoelmarquesfor/flowtime/internal/helpauth"
	"github.com/manoelmarquesfor/flowtime/internal/webutil"

	"github.com/google/uuid"
)

func TestValidateCookieRecusaSessaoVencida(t *testing.T) {
	db, err := database.Conect(filepath.Join(t.TempDir(), "teste.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := database.Migrate(db.DB); err != nil {
		t.Fatal(err)
	}

	const duracao = 24 * time.Hour

	m := NewValidateSessaoMiddleware(helpauth.NewRepository(db), duracao)
	protegida := m.ValidateCookie(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	casos := []struct {
		nome    string
		dtLogin any
		status  int
	}{
		{"login há 1 hora", time.Now().UTC().Add(-time.Hour), http.StatusOK},
		{"login há quase 24 horas", time.Now().UTC().Add(-duracao + time.Minute), http.StatusOK},
		{"login há 24 horas", time.Now().UTC().Add(-duracao), http.StatusUnauthorized},
		{"login há 2 dias", time.Now().UTC().Add(-48 * time.Hour), http.StatusUnauthorized},
		{"sem data de login", nil, http.StatusUnauthorized},
	}

	for i, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			sessao := uuid.New()

			_, err := db.Exec(`INSERT INTO usuario (id, nome, email, password, perfil, ativo, sessao_id, dt_login)
				VALUES (?, 'Teste', ?, 'x', 'USER', 1, ?, ?)`,
				uuid.New(), uuid.NewString()+"@teste.com", sessao, c.dtLogin)
			if err != nil {
				t.Fatalf("caso %d: %v", i, err)
			}

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			req.AddCookie(&http.Cookie{Name: webutil.SessionCookieName, Value: sessao.String()})

			rec := httptest.NewRecorder()

			protegida.ServeHTTP(rec, req)

			if rec.Code != c.status {
				t.Fatalf("esperava %d, veio %d: %s", c.status, rec.Code, rec.Body.String())
			}
		})
	}
}
