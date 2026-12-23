package ponto

import "sync"

const (
	EventoEntidade = "entidade" // batida registrada: BatidaRegistrada
	EventoDetail   = "detail"   // batida recusada ou erro: BatidaRecusada
	EventoClear    = "clear"    // limpa a tela: {}
)

// Eventos acima desse limite, ainda não lidos pelo cliente, são descartados para ele.
const tamanhoFilaCliente = 16

type Evento struct {
	Tipo  string
	Dados any
}

type Broker struct {
	mu        sync.Mutex
	clientes  map[chan Evento]struct{}
	encerrado chan struct{}
	encerrar  sync.Once
}

func NewBroker() *Broker {
	return &Broker{
		clientes:  make(map[chan Evento]struct{}),
		encerrado: make(chan struct{}),
	}
}

// Encerrar derruba as conexões SSE abertas. Sem isso o shutdown do servidor
// esperaria o prazo inteiro, porque essas conexões nunca ficam ociosas.
func (b *Broker) Encerrar() {
	b.encerrar.Do(func() { close(b.encerrado) })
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

func (b *Broker) Clientes() int {
	b.mu.Lock()
	defer b.mu.Unlock()

	return len(b.clientes)
}
