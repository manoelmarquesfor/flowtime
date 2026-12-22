package config

import (
	"strings"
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

func pontoValido() Ponto {
	return Ponto{
		Fuso:                   "America/Fortaleza",
		IntervaloMinimoMinutos: 1,
		MaxBatidasDia:          6,
		Aparelhos:              []Aparelho{{Nome: "Entrada", Token: "token-com-16-caracteres"}},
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
