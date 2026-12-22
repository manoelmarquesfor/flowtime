package colaborador

import (
	"strings"

	"github.com/google/uuid"
)

// normalizar roda antes da validação, para que um campo só com espaços seja recusado como vazio.
func (c CreateRequest) normalizar() CreateRequest {
	c.Nome = strings.TrimSpace(c.Nome)
	c.Setor = strings.TrimSpace(c.Setor)
	c.Tag = strings.TrimSpace(c.Tag)

	return c
}

func (u UpdateRequest) normalizar() UpdateRequest {
	u.Nome = strings.TrimSpace(u.Nome)
	u.Setor = strings.TrimSpace(u.Setor)
	u.Tag = strings.TrimSpace(u.Tag)

	return u
}

func (c CreateRequest) toRepositoryCreate() ColaboradorRepository {
	return ColaboradorRepository{
		ID:    uuid.New(),
		Nome:  c.Nome,
		Tag:   c.Tag,
		Setor: c.Setor,
		Ativo: true,
	}
}

func (c ColaboradorRepository) toColaborador() Colaborador {
	return Colaborador(c)
}
