package ponto

import (
	"errors"
	"testing"
	"time"
)

var inicio = time.Date(2026, 12, 22, 8, 0, 0, 0, time.UTC)

func TestValidarProximaBatidaPrimeiraAceita(t *testing.T) {
	if err := ValidarProximaBatida(nil, inicio, time.Minute, 6); err != nil {
		t.Fatalf("primeira batida recusada: %v", err)
	}
}

func TestValidarProximaBatidaSeisAceitasESetimaRecusada(t *testing.T) {
	batidas := make([]time.Time, 0, 6)

	for n := range 6 {
		agora := inicio.Add(time.Duration(n) * time.Hour)
		if err := ValidarProximaBatida(batidas, agora, time.Minute, 6); err != nil {
			t.Fatalf("batida %d recusada: %v", n+1, err)
		}

		batidas = append(batidas, agora)
	}

	err := ValidarProximaBatida(batidas, inicio.Add(7*time.Hour), time.Minute, 6)
	if !errors.Is(err, ErrLimiteBatidas) {
		t.Fatalf("sétima batida deveria ser recusada, veio %v", err)
	}
}

func TestValidarProximaBatidaRespeitaMaxBatidasDoConfig(t *testing.T) {
	batidas := []time.Time{inicio, inicio.Add(time.Hour)}

	err := ValidarProximaBatida(batidas, inicio.Add(2*time.Hour), time.Minute, 2)
	if !errors.Is(err, ErrLimiteBatidas) {
		t.Fatalf("esperava limite com max 2, veio %v", err)
	}
}

func TestValidarProximaBatidaIntervaloMinimo(t *testing.T) {
	batidas := []time.Time{inicio}

	err := ValidarProximaBatida(batidas, inicio.Add(59*time.Second), time.Minute, 6)
	if !errors.Is(err, ErrIntervaloMinimo) {
		t.Fatalf("batida dentro do intervalo deveria ser recusada, veio %v", err)
	}

	if err := ValidarProximaBatida(batidas, inicio.Add(time.Minute), time.Minute, 6); err != nil {
		t.Fatalf("batida exatamente no limite do intervalo deveria ser aceita, veio %v", err)
	}
}

func TestValidarProximaBatidaRecusaHoraAnteriorAUltima(t *testing.T) {
	err := ValidarProximaBatida([]time.Time{inicio}, inicio.Add(-time.Hour), time.Minute, 6)
	if !errors.Is(err, ErrIntervaloMinimo) {
		t.Fatalf("relógio voltando deveria ser recusado, veio %v", err)
	}
}

func TestTipoBatidaAlternaEntradaESaida(t *testing.T) {
	esperado := []string{"entrada", "saida", "entrada", "saida", "entrada", "saida"}
	for i, tipo := range esperado {
		if tipoBatida(i) != tipo {
			t.Fatalf("posição %d: esperava %s, veio %s", i, tipo, tipoBatida(i))
		}
	}
}
