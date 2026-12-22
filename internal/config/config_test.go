package config

import (
	"testing"
	"time"
)

func TestSessaoValidar(t *testing.T) {
	casos := map[int]bool{0: false, -1: false, 1: true, 24: true, 720: true, 721: false}

	for horas, valido := range casos {
		err := Sessao{DuracaoHoras: horas}.validar()
		if valido != (err == nil) {
			t.Fatalf("%d horas: esperava válido=%v, veio %v", horas, valido, err)
		}
	}
}

func TestSessaoDuracao(t *testing.T) {
	if d := (Sessao{DuracaoHoras: 24}).Duracao(); d != 24*time.Hour {
		t.Fatalf("esperava 24h, veio %v", d)
	}
}
