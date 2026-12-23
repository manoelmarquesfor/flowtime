package config

import (
	"strings"
	"testing"
	"time"
)

func TestServerValidar(t *testing.T) {
	casos := []struct {
		email, ip int
		valido    bool
	}{
		{5, 20, true},
		{1, 1, true},
		{0, 20, false},
		{5, 0, false},
		{-1, 20, false},
	}

	for _, c := range casos {
		err := Server{LoginTentativasPorMinutoEmail: c.email, LoginTentativasPorMinutoIP: c.ip}.validar()
		if c.valido != (err == nil) {
			t.Fatalf("email=%d ip=%d: esperava válido=%v, veio %v", c.email, c.ip, c.valido, err)
		}
	}
}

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

func pontoValido() Ponto {
	return Ponto{
		Fuso:                   "America/Fortaleza",
		IntervaloMinimoMinutos: 1,
		MaxBatidasDia:          6,
		Aparelhos:              []Aparelho{{Nome: "Entrada", Token: "token-com-16-caracteres"}},
		Jornada: Jornada{
			ToleranciaMinutos:             10,
			PercentualExtra:               50,
			PercentualExtraDomingoFeriado: 100,
			Seg:                           &Turno{Inicio: "08:00", Fim: "17:00"},
			Sab:                           &Turno{Inicio: "08:00", Fim: "12:00"},
		},
	}
}

func TestPontoValidar(t *testing.T) {
	casos := []struct {
		nome    string
		alterar func(*Ponto)
		valido  bool
	}{
		{"configuração válida", func(*Ponto) {}, true},
		{"fuso vazio", func(p *Ponto) { p.Fuso = "" }, false},
		{"fuso inexistente", func(p *Ponto) { p.Fuso = "America/Nada" }, false},
		{"intervalo zero", func(p *Ponto) { p.IntervaloMinimoMinutos = 0 }, false},
		{"zero batidas", func(p *Ponto) { p.MaxBatidasDia = 0 }, false},
		{"sete batidas", func(p *Ponto) { p.MaxBatidasDia = 7 }, false},
		{"sem aparelhos", func(p *Ponto) { p.Aparelhos = nil }, false},
		{"aparelho sem nome", func(p *Ponto) { p.Aparelhos[0].Nome = "  " }, false},
		{"nome com 51 caracteres", func(p *Ponto) { p.Aparelhos[0].Nome = strings.Repeat("a", 51) }, false},
		{"nome repetido", func(p *Ponto) {
			p.Aparelhos = append(p.Aparelhos, Aparelho{Nome: "Entrada", Token: "outro-token-com-16-caracteres"})
		}, false},
		{"token curto", func(p *Ponto) { p.Aparelhos[0].Token = "curto" }, false},
		{"token curto após trim", func(p *Ponto) { p.Aparelhos[0].Token = "  abc            " }, false},
		{"token repetido", func(p *Ponto) {
			p.Aparelhos = append(p.Aparelhos, Aparelho{Nome: "Saída", Token: p.Aparelhos[0].Token})
		}, false},
		{"tolerância zero", func(p *Ponto) { p.Jornada.ToleranciaMinutos = 0 }, true},
		{"tolerância negativa", func(p *Ponto) { p.Jornada.ToleranciaMinutos = -1 }, false},
		{"tolerância de 11 minutos", func(p *Ponto) { p.Jornada.ToleranciaMinutos = 11 }, false},
		{"extra abaixo de 50%", func(p *Ponto) { p.Jornada.PercentualExtra = 49 }, false},
		{"extra de convenção, 60%", func(p *Ponto) { p.Jornada.PercentualExtra = 60 }, true},
		{"domingo e feriado abaixo de 100%", func(p *Ponto) { p.Jornada.PercentualExtraDomingoFeriado = 99 }, false},
		{"sem nenhum turno", func(p *Ponto) { p.Jornada.Seg, p.Jornada.Sab = nil, nil }, false},
		{"início fora do formato", func(p *Ponto) { p.Jornada.Seg.Inicio = "8h" }, false},
		{"hora inexistente", func(p *Ponto) { p.Jornada.Seg.Fim = "25:00" }, false},
		{"fim igual ao início", func(p *Ponto) { p.Jornada.Seg.Fim = "08:00" }, false},
		{"turno que passa da meia-noite", func(p *Ponto) { p.Jornada.Seg = &Turno{Inicio: "22:00", Fim: "06:00"} }, false},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			p := pontoValido()
			c.alterar(&p)

			err := p.validar()
			if c.valido && err != nil {
				t.Fatalf("esperava válido, veio erro: %v", err)
			}

			if !c.valido && err == nil {
				t.Fatal("esperava erro, veio válido")
			}
		})
	}
}

func TestPontoValidarCarregaFuso(t *testing.T) {
	p := pontoValido()
	if err := p.validar(); err != nil {
		t.Fatal(err)
	}

	if p.Local == nil || p.Local.String() != "America/Fortaleza" {
		t.Fatalf("fuso não carregado: %v", p.Local)
	}
}

func TestJornadaTurnoDoDia(t *testing.T) {
	p := pontoValido()
	if err := p.validar(); err != nil {
		t.Fatal(err)
	}

	if turno := p.Jornada.TurnoDoDia(time.Monday); turno == nil || turno.Duracao() != 9*time.Hour {
		t.Fatalf("segunda de 08:00 às 17:00 deveria durar 9h, veio %+v", turno)
	}

	if turno := p.Jornada.TurnoDoDia(time.Saturday); turno == nil || turno.Duracao() != 4*time.Hour {
		t.Fatalf("sábado de 08:00 às 12:00 deveria durar 4h, veio %+v", turno)
	}

	if turno := p.Jornada.TurnoDoDia(time.Sunday); turno != nil {
		t.Fatalf("domingo não tem turno, veio %+v", turno)
	}

	if p.Jornada.Tolerancia() != 10*time.Minute {
		t.Fatalf("tolerância deveria ser 10min, veio %v", p.Jornada.Tolerancia())
	}
}
