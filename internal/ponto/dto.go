package ponto

import (
	"encoding/base64"
	"time"

	"github.com/google/uuid"
)

const (
	formatoDataHora = "02/01/2006 15:04:05"
	imagemPadrao    = "/assets/default.svg"
)

type ColaboradorPonto struct {
	ID    uuid.UUID `db:"id"`
	Nome  string    `db:"nome"`
	Ativo bool      `db:"ativo"`
	Foto  []byte    `db:"foto"`
}

type Batida struct {
	Nome     string
	Foto     []byte
	Tipo     string
	DataHora time.Time
}

// BatidaRegistrada é o que o aparelho recebe na resposta e o que as telas recebem no evento
// "entidade" do SSE: os dois mostram a mesma informação.
type BatidaRegistrada struct {
	Nome     string `json:"nome"`
	Imagem   string `json:"imagem"`
	Tipo     string `json:"tipo"`
	DataHora string `json:"data_hora"`
}

func (b Batida) toRegistrada() BatidaRegistrada {
	imagem := imagemPadrao
	if len(b.Foto) > 0 {
		imagem = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(b.Foto)
	}

	return BatidaRegistrada{
		Nome:     b.Nome,
		Imagem:   imagem,
		Tipo:     b.Tipo,
		DataHora: b.DataHora.Format(formatoDataHora),
	}
}

// BatidaRecusada é a resposta de erro e o evento "detail": o mesmo formato {"detail"} das outras rotas.
type BatidaRecusada struct {
	Detail string `json:"detail"`
}
