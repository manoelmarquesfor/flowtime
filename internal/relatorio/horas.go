package relatorio

import (
	"fmt"
	"time"

	"github.com/manoelmarquesfor/flowtime/internal/config"
)

// statusAbonados zeram a jornada esperada do dia: não há horas faltantes, e o que for trabalhado é hora extra.
var statusAbonados = map[string]bool{StatusFolga: true, StatusFerias: true, StatusAtestado: true}

// horasDoDia é o resultado do cálculo de um dia. Campos nulos não se aplicam ao dia.
type horasDoDia struct {
	TurnoInicio     *string
	TurnoFim        *string
	Trabalhadas     *string
	Extras          *string
	PercentualExtra *int
	Faltantes       *string
	Pendente        bool
}

type diaParaCalculo struct {
	Data      string
	Hoje      string
	DiaSemana time.Weekday
	Batidas   []time.Time
	Feriado   bool
	Status    *string
}

// calcularHoras compara o tempo trabalhado com a jornada do config.toml.
// A diferença dentro da tolerância não conta. Passou dela, conta inteira, como manda a Súmula 366 do TST.
func calcularHoras(jornada config.Jornada, dia diaParaCalculo) horasDoDia {
	var resultado horasDoDia

	feriado := dia.Feriado || (dia.Status != nil && *dia.Status == StatusFeriado)
	abonado := dia.Status != nil && statusAbonados[*dia.Status]

	var esperado time.Duration
	if turno := jornada.TurnoDoDia(dia.DiaSemana); turno != nil && !feriado && !abonado {
		esperado = turno.Duracao()
		resultado.TurnoInicio = &turno.Inicio
		resultado.TurnoFim = &turno.Fim
	}

	// O dia futuro ainda não aconteceu, e hoje sem batida ainda pode começar.
	if dia.Data > dia.Hoje || (dia.Data == dia.Hoje && len(dia.Batidas) == 0) {
		return resultado
	}

	trabalhado, completo := tempoTrabalhado(dia.Batidas)
	if !completo {
		resultado.Pendente = true

		return resultado
	}

	resultado.Trabalhadas = formatarDuracao(trabalhado)

	diferenca := trabalhado - esperado
	if diferenca.Abs() <= jornada.Tolerancia() {
		return resultado
	}

	if diferenca < 0 {
		resultado.Faltantes = formatarDuracao(-diferenca)

		return resultado
	}

	percentual := jornada.PercentualExtra
	if dia.DiaSemana == time.Sunday || feriado {
		percentual = jornada.PercentualExtraDomingoFeriado
	}

	resultado.Extras = formatarDuracao(diferenca)
	resultado.PercentualExtra = &percentual

	return resultado
}

// tempoTrabalhado soma os pares de entrada e saída, ignorando os segundos de cada batida.
// Com número ímpar de batidas falta uma saída, e o dia fica incompleto.
func tempoTrabalhado(batidas []time.Time) (time.Duration, bool) {
	if len(batidas)%2 != 0 {
		return 0, false
	}

	var total time.Duration
	for i := 0; i < len(batidas); i += 2 {
		total += batidas[i+1].Truncate(time.Minute).Sub(batidas[i].Truncate(time.Minute))
	}

	return total, true
}

func formatarDuracao(d time.Duration) *string {
	minutos := int(d / time.Minute)
	texto := fmt.Sprintf("%02d:%02d", minutos/60, minutos%60)

	return &texto
}
