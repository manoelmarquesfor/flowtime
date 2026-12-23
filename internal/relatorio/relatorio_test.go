package relatorio

import (
	"testing"
)

func TestValidarPeriodo(t *testing.T) {
	casos := []struct {
		inicio, fim string
		valido      bool
	}{
		{"01/12/2026", "31/12/2026", true},
		{"22/12/2026", "22/12/2026", true},
		{"01/12/2026", "01/01/2027", true},
		{"01/12/2026", "02/01/2027", false},
		{"2026-12-01", "31/12/2026", false},
		{"01/12/2026", "", false},
		{"31/12/2026", "01/12/2026", false},
		{"31/02/2026", "01/03/2026", false},
	}

	for _, c := range casos {
		_, _, err := validarPeriodo(c.inicio, c.fim)
		if c.valido != (err == nil) {
			t.Fatalf("%s a %s: esperava válido=%v, veio %v", c.inicio, c.fim, c.valido, err)
		}
	}
}

func TestDiasDoPeriodoIncluiOsDoisExtremos(t *testing.T) {
	inicio, fim, _ := validarPeriodo("30/12/2026", "02/01/2027")

	dias := diasDoPeriodo(inicio, fim)
	esperado := []string{"2026-12-30", "2026-12-31", "2027-01-01", "2027-01-02"}

	if len(dias) != len(esperado) {
		t.Fatalf("esperava %v, veio %v", esperado, dias)
	}

	for i := range esperado {
		if dias[i] != esperado[i] {
			t.Fatalf("esperava %v, veio %v", esperado, dias)
		}
	}
}

func TestDiaDaSemana(t *testing.T) {
	if d := diaDaSemana("2026-12-22"); d != "terça-feira" {
		t.Fatalf("22/12/2026 é terça-feira, veio %s", d)
	}

	if d := diaDaSemana("2026-12-27"); d != "domingo" {
		t.Fatalf("27/12/2026 é domingo, veio %s", d)
	}
}

func TestStatusPreenchimento(t *testing.T) {
	hoje := "2026-12-23"

	casos := []struct {
		nome    string
		data    string
		feriado bool
		status  string
		gera    bool
	}{
		{"feriado em dia útil", "2026-12-25", true, StatusFeriado, true},
		{"feriado no sábado vence o fim de semana", "2026-11-21", true, StatusFeriado, true},
		{"sábado", "2026-12-19", false, StatusFimDeSemana, true},
		{"domingo futuro", "2026-12-27", false, StatusFimDeSemana, true},
		{"dia útil passado", "2026-12-22", false, StatusFalta, true},
		{"hoje não gera falta", "2026-12-23", false, "", false},
		{"dia útil futuro não gera falta", "2026-12-24", false, "", false},
	}

	for _, c := range casos {
		status, gera := statusPreenchimento(c.data, hoje, c.feriado)
		if status != c.status || gera != c.gera {
			t.Fatalf("%s: esperava %q/%v, veio %q/%v", c.nome, c.status, c.gera, status, gera)
		}
	}
}
