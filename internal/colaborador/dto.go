package colaborador

import (
	"strings"

	"github.com/google/uuid"
)

// normalizar remove os espaços das pontas. Deve rodar antes da validação,
// para que um campo só com espaços seja recusado como vazio.
func (c CreateRequest) normalizar() CreateRequest {
	c.Nome = strings.TrimSpace(c.Nome)
	c.Matricula = strings.TrimSpace(c.Matricula)
	c.Setor = strings.TrimSpace(c.Setor)
	c.Tag = strings.TrimSpace(c.Tag)

	return c
}

func (c CreateRequest) toRepositoryCreate() ColaboradorRepository {
	return ColaboradorRepository{
		ID:        uuid.New(),
		Nome:      c.Nome,
		Matricula: c.Matricula,
		Tag:       c.Tag,
		Setor:     c.Setor,
		Ativo:     true,
	}
}

func (c ColaboradorRepository) toColaborador() Colaborador {
	return Colaborador(c)
}
