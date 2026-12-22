package ponto

import "sync"

// Tipos de evento enviados às telas de ponto. O formato de cada um está em
// web/assets/ponto-sse.js.
const (
	EventoEntidade = "entidade" // batida registrada: {"nome", "imagem", "data_hora"}
	EventoDetail   = "detail"   // aviso ou erro: {"detail"}
	EventoClear    = "clear"    // limpa a tela: {}
)

// tamanhoFilaCliente é quantos eventos um cliente pode acumular sem ler.
// Acima disso, os eventos novos são descartados para esse cliente.
const tamanhoFilaCliente = 16

type Evento struct {
	Tipo  string
	Dados any
}

// Broker distribui eventos para as telas conectadas por SSE.
type Broker struct {
	mu       sync.Mutex
	clientes map[chan Evento]struct{}
}

func NewBroker() *Broker {
	return &Broker{
		clientes: make(map[chan Evento]struct{}),
	}
}

func (b *Broker) inscrever() chan Evento {
	ch := make(chan Evento, tamanhoFilaCliente)

	b.mu.Lock()
	b.clientes[ch] = struct{}{}
	b.mu.Unlock()

	return ch
}

func (b *Broker) cancelar(ch chan Evento) {
	b.mu.Lock()
	delete(b.clientes, ch)
	b.mu.Unlock()
}

// Publicar envia o evento para todos os clientes conectados. Nunca bloqueia:
// um cliente lento perde o evento em vez de atrasar os outros.
func (b *Broker) Publicar(evento Evento) {
	b.mu.Lock()
	defer b.mu.Unlock()

	for ch := range b.clientes {
		select {
		case ch <- evento:
		default:
		}
	}
}

// Clientes informa quantas telas estão conectadas.
func (b *Broker) Clientes() int {
	b.mu.Lock()
	defer b.mu.Unlock()

	return len(b.clientes)
}
