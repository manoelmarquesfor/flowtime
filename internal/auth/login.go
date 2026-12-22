package auth

import "github.com/google/uuid"

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Detail string `json:"detail"`
}

type LogoutResponse struct {
	Detail string `json:"detail"`
}

type MeResponse struct {
	ID     uuid.UUID `json:"id"`
	Nome   string    `json:"nome"`
	Email  string    `json:"email"`
	Perfil string    `json:"perfil"`
}
