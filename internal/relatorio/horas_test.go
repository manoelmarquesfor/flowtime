package relatorio

import (
	"testing"
	"time"

	"github.com/manoelmarquesfor/flowtime/internal/config"
)

// jornadaTeste: segunda a sexta das 08:00 às 17:00 (9h), sábado das 08:00 às 12:00 (4h), domingo sem turno.
var jornadaTeste = config.Jornada{
	ToleranciaMinutos:             10,
	PercentualExtra:               50,
	PercentualExtraDomingoFeriado: 100,
	Seg:                           &config.Turno{Inicio: "08:00", Fim: "17:00"},
	Ter:                           &config.Turno{Inicio: "08:00", Fim: "17:00"},
	Qua:                           &config.Turno{Inicio: "08:00", Fim: "17:00"},
	Qui:                           &config.Turno{Inicio: "08:00", Fim: "17:00"},
	Sex:                           &config.Turno{Inicio: "08:00", Fim: "17:00"},
	Sab:                           &config.Turno{Inicio: "08:00", Fim: "12:00"},
}

func batidasEm(t *testing.T, data string, horas ...string) []time.Time {
	t.Helper()

	batidas := make([]time.Time, 0, len(horas))

	for _, h := range horas {
		b, err := time.Parse("2006-01-02 15:04:05", data+" "+h)
		if err != nil {
			t.Fatal(err)
		}

		batidas = append(batidas, b)
	}

	return batidas
}

func TestCalcularHoras(t *testing.T) {
	const hoje = "2026-12-23" // quarta

	segunda, sabado, domingo := "2026-12-21", "2026-12-19", "2026-12-20"
	texto := func(s string) *string { return &s }

	casos := []struct {
		nome        string
		data        string
		batidas     []string
		feriado     bool
		status      *string
		turno       string
		trabalhadas string
		extras      string
		percentual  int
		faltantes   string
		pendente    bool
	}{
		{"jornada exata", segunda, []string{"08:00:00", "17:00:00"}, false, nil, "08:00-17:00", "09:00", "", 0, "", false},
		{"8 minutos a mais ficam na tolerância", segunda, []string{"08:00:00", "17:08:00"}, false, nil, "08:00-17:00", "09:08", "", 0, "", false},
		{"10 minutos a mais ainda ficam na tolerância", segunda, []string{"08:00:00", "17:10:00"}, false, nil, "08:00-17:00", "09:10", "", 0, "", false},
		{"12 minutos a mais contam inteiros", segunda, []string{"08:00:00", "17:12:00"}, false, nil, "08:00-17:00", "09:12", "00:12", 50, "", false},
		{"10 minutos a menos ficam na tolerância", segunda, []string{"08:10:00", "17:00:00"}, false, nil, "08:00-17:00", "08:50", "", 0, "", false},
		{"11 minutos a menos contam inteiros", segunda, []string{"08:11:00", "17:00:00"}, false, nil, "08:00-17:00", "08:49", "", 0, "00:11", false},
		{"almoço batido conta como hora a menos", segunda, []string{"08:00:00", "12:00:00", "13:00:00", "17:00:00"}, false, nil, "08:00-17:00", "08:00", "", 0, "01:00", false},
		{"segundos das batidas não contam", segunda, []string{"08:00:59", "17:00:00"}, false, nil, "08:00-17:00", "09:00", "", 0, "", false},
		{"dia útil passado sem batida", segunda, nil, false, nil, "08:00-17:00", "00:00", "", 0, "09:00", false},
		{"sábado com turno, 1h a mais", sabado, []string{"08:00:00", "13:00:00"}, false, nil, "08:00-12:00", "05:00", "01:00", 50, "", false},
		{"domingo sem turno: tudo é extra a 100%", domingo, []string{"08:00:00", "12:00:00"}, false, nil, "", "04:00", "04:00", 100, "", false},
		{"domingo sem batida não falta", domingo, nil, false, nil, "", "00:00", "", 0, "", false},
		{"feriado: sem jornada e extra a 100%", segunda, []string{"08:00:00", "10:00:00"}, true, nil, "", "02:00", "02:00", 100, "", false},
		{"status Feriado vale como feriado", segunda, []string{"08:00:00", "10:00:00"}, false, texto(StatusFeriado), "", "02:00", "02:00", 100, "", false},
		{"atestado abona a jornada", segunda, nil, false, texto(StatusAtestado), "", "00:00", "", 0, "", false},
		{"trabalho na folga é extra a 50%", segunda, []string{"08:00:00", "10:00:00"}, false, texto(StatusFolga), "", "02:00", "02:00", 50, "", false},
		{"falta não abona", segunda, nil, false, texto(StatusFalta), "08:00-17:00", "00:00", "", 0, "09:00", false},
		{"batida sem saída fica pendente", segunda, []string{"08:00:00", "12:00:00", "13:00:00"}, false, nil, "08:00-17:00", "", "", 0, "", true},
		{"hoje sem batida ainda não conta", hoje, nil, false, nil, "08:00-17:00", "", "", 0, "", false},
		{"hoje com batidas já conta", hoje, []string{"08:00:00", "17:30:00"}, false, nil, "08:00-17:00", "09:30", "00:30", 50, "", false},
		{"dia futuro mostra só o turno", "2026-12-24", nil, false, nil, "08:00-17:00", "", "", 0, "", false},
	}

	valorOuVazio := func(p *string) string {
		if p == nil {
			return ""
		}

		return *p
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			h := calcularHoras(jornadaTeste, diaParaCalculo{
				Data:      c.data,
				Hoje:      hoje,
				DiaSemana: diaDaSemanaTime(c.data),
				Batidas:   batidasEm(t, c.data, c.batidas...),
				Feriado:   c.feriado,
				Status:    c.status,
			})

			turno := ""
			if h.TurnoInicio != nil {
				turno = *h.TurnoInicio + "-" + *h.TurnoFim
			}

			percentual := 0
			if h.PercentualExtra != nil {
				percentual = *h.PercentualExtra
			}

			veio := []any{turno, valorOuVazio(h.Trabalhadas), valorOuVazio(h.Extras), percentual, valorOuVazio(h.Faltantes), h.Pendente}

			esperado := []any{c.turno, c.trabalhadas, c.extras, c.percentual, c.faltantes, c.pendente}
			for i := range esperado {
				if veio[i] != esperado[i] {
					t.Fatalf("turno, trabalhadas, extras, percentual, faltantes, pendente:\nesperava %v\nveio      %v", esperado, veio)
				}
			}
		})
	}
}
