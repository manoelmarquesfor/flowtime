package colaborador

import "github.com/google/uuid"

type CreateRequest struct {
	Nome  string `json:"nome"      validate:"required,min=1,max=255"`
	Tag   string `json:"tag"       validate:"required,min=1,max=15"`
	Setor string `json:"setor"     validate:"required,min=1,max=30"`
	Foto  string `json:"foto"`
}

type UpdateRequest struct {
	Nome  string `json:"nome"      validate:"required,min=1,max=255"`
	Tag   string `json:"tag"       validate:"required,min=1,max=15"`
	Setor string `json:"setor"     validate:"required,min=1,max=30"`
}

type FotoRequest struct {
	Foto string `json:"foto"`
}

type Colaborador struct {
	ID      uuid.UUID `json:"id"`
	Nome    string    `json:"nome"`
	Tag     string    `json:"tag"`
	Setor   string    `json:"setor"`
	Ativo   bool      `json:"ativo"`
	TemFoto bool      `json:"tem_foto"`
}

type ColaboradorRepository struct {
	ID      uuid.UUID `db:"id"`
	Nome    string    `db:"nome"`
	Tag     string    `db:"tag_id"`
	Setor   string    `db:"setor"`
	Ativo   bool      `db:"ativo"`
	TemFoto bool      `db:"tem_foto"`
}
