package usuario

import (
	"time"

	"github.com/google/uuid"
)

type UsuarioCreate struct {
	Nome     string `json:"nome"     validate:"required,min=1,max=255"`
	Email    string `json:"email"    validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,min=6,max=40"`
	Perfil   string `json:"perfil"    validate:"required,oneof=ADMIN USER"`
}

type UsuarioCreateRepository struct {
	ID        uuid.UUID `db:"id"`
	Nome      string    `db:"nome"`
	Email     string    `db:"email"`
	Password  string    `db:"password"`
	Perfil    string    `db:"perfil"`
	Ativo     bool      `db:"ativo"`
	DtCreated time.Time `db:"dt_criacao"`
}

type UsuarioRepository struct {
	ID     uuid.UUID `db:"id"`
	Nome   string    `db:"nome"`
	Email  string    `db:"email"`
	Perfil string    `db:"perfil"`
	Ativo  bool      `db:"ativo"`
}

type Usuario struct {
	ID     uuid.UUID `json:"id"`
	Nome   string    `json:"nome"`
	Email  string    `json:"email"`
	Perfil string    `json:"perfil"`
	Ativo  bool      `json:"ativo"`
}

type DeleteUsuarioResponse struct {
	ID     string `json:"id"`
	Detail string `json:"detail"`
}

type PerfilUpdate struct {
	Nome       string `json:"nome"        validate:"required,min=1,max=255"`
	SenhaAtual string `json:"senha_atual"`
	NovaSenha  string `json:"nova_senha"  validate:"omitempty,min=6,max=40"`
}

type SenhaRedefinir struct {
	NovaSenha string `json:"nova_senha" validate:"required,min=6,max=40"`
}

type DetailResponse struct {
	Detail string `json:"detail"`
}
