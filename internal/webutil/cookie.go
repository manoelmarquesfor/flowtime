package webutil

import (
	"net/http"
	"time"

	"github.com/google/uuid"
)

const SessionCookieName = "session_id"

func SetSessionCookie(
	w http.ResponseWriter,
	sessionID uuid.UUID,
	duracao time.Duration,
	seguro bool,
) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    sessionID.String(),
		Path:     "/",
		HttpOnly: true,
		Secure:   seguro,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(duracao.Seconds()),
		Expires:  time.Now().Add(duracao),
	})
}

func ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
}

func GetSessionCookie(r *http.Request) *uuid.UUID {
	cookie, err := r.Cookie(SessionCookieName)
	if err != nil {
		return nil
	}

	if cookie.Value == "" {
		return nil
	}

	sessionID, err := uuid.Parse(cookie.Value)
	if err != nil {
		return nil
	}

	return &sessionID
}
