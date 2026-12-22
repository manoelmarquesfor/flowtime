package ponto

import (
	"errors"
	"time"
)

var (
	ErrLimiteBatidas   = errors.New("limite de batidas do dia atingido")
	ErrIntervaloMinimo = errors.New("batida dentro do intervalo mínimo")
)

// ValidarProximaBatida aplica as regras do dia a uma nova batida.
// batidas são as já registradas no dia, em ordem de horário.
func ValidarProximaBatida(batidas []time.Time, agora time.Time, intervalo time.Duration, maxBatidas int) error {
	if len(batidas) >= maxBatidas {
		return ErrLimiteBatidas
	}

	// Também recusa hora anterior à última batida, o que só acontece se o relógio do servidor voltar.
	if len(batidas) > 0 && agora.Sub(batidas[len(batidas)-1]) < intervalo {
		return ErrIntervaloMinimo
	}

	return nil
}

// As batidas alternam entrada e saída, começando pela entrada.
func tipoBatida(posicao int) string {
	if posicao%2 == 0 {
		return "entrada"
	}

	return "saida"
}
