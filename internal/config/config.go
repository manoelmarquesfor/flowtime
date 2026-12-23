package config

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
	// Embute a base de fusos no binário: a imagem distroless pode não ter /usr/share/zoneinfo.
	_ "time/tzdata"

	"github.com/BurntSushi/toml"
)

const (
	// 30 dias: acima disso a sessão praticamente não vence.
	duracaoMaximaSessaoHoras = 720

	// O relatório mostra até três pares de entrada e saída por dia.
	maxBatidasPossiveis = 6

	tamanhoMaximoNomeAparelho = 50
	tamanhoMinimoToken        = 16

	// Igual ao token do config.toml versionado, que é público.
	tokenExemplo = "troque-este-token-do-aparelho"

	formatoHoraTurno = "15:04"

	// Limites da CLT: tolerância de até 10 minutos por dia (art. 58, §1º), hora extra de no mínimo 50%
	// (Constituição, art. 7º, XVI) e domingo ou feriado trabalhado pago em dobro.
	toleranciaMaximaMinutos             = 10
	percentualMinimoExtra               = 50
	percentualMinimoExtraDomingoFeriado = 100
)

var nomesDias = [7]string{"dom", "seg", "ter", "qua", "qui", "sex", "sab"}

var ErrFalhaCarregarConfig = errors.New("falha ao carregar o arquivo de configuração")

func LoadConfig() (*Config, error) {
	var cfg Config
	if _, err := toml.DecodeFile("config.toml", &cfg); err != nil {
		return nil, ErrFalhaCarregarConfig
	}

	if err := cfg.Server.validar(); err != nil {
		return nil, fmt.Errorf("config.toml [server]: %w", err)
	}

	if err := cfg.Sessao.validar(); err != nil {
		return nil, fmt.Errorf("config.toml [sessao]: %w", err)
	}

	if err := cfg.Ponto.validar(); err != nil {
		return nil, fmt.Errorf("config.toml [ponto]: %w", err)
	}

	return &cfg, nil
}

func (s Server) validar() error {
	if s.LoginTentativasPorMinutoEmail < 1 {
		return errors.New("login_tentativas_por_minuto_email deve ser no mínimo 1")
	}

	if s.LoginTentativasPorMinutoIP < 1 {
		return errors.New("login_tentativas_por_minuto_ip deve ser no mínimo 1")
	}

	return nil
}

func (s Sessao) validar() error {
	if s.DuracaoHoras < 1 || s.DuracaoHoras > duracaoMaximaSessaoHoras {
		return fmt.Errorf("duracao_horas deve estar entre 1 e %d", duracaoMaximaSessaoHoras)
	}

	return nil
}

func (p *Ponto) validar() error {
	local, err := time.LoadLocation(p.Fuso)
	if p.Fuso == "" || err != nil {
		return fmt.Errorf("fuso %q inválido, use um nome como \"America/Fortaleza\"", p.Fuso)
	}

	p.Local = local

	if p.IntervaloMinimoMinutos < 1 {
		return errors.New("intervalo_minimo_minutos deve ser no mínimo 1")
	}

	if p.MaxBatidasDia < 1 || p.MaxBatidasDia > maxBatidasPossiveis {
		return fmt.Errorf("max_batidas_dia deve estar entre 1 e %d", maxBatidasPossiveis)
	}

	if len(p.Aparelhos) == 0 {
		return errors.New("cadastre pelo menos um aparelho em [[ponto.aparelhos]]")
	}

	nomes := make(map[string]bool, len(p.Aparelhos))

	tokens := make(map[string]bool, len(p.Aparelhos))
	for i := range p.Aparelhos {
		a := &p.Aparelhos[i]
		a.Nome = strings.TrimSpace(a.Nome)
		a.Token = strings.TrimSpace(a.Token)

		if a.Nome == "" {
			return fmt.Errorf("aparelho %d sem nome", i+1)
		}

		if len([]rune(a.Nome)) > tamanhoMaximoNomeAparelho {
			return fmt.Errorf("nome do aparelho %q deve ter no máximo %d caracteres", a.Nome, tamanhoMaximoNomeAparelho)
		}

		if nomes[a.Nome] {
			return fmt.Errorf("nome do aparelho %q repetido", a.Nome)
		}

		nomes[a.Nome] = true

		if len(a.Token) < tamanhoMinimoToken {
			return fmt.Errorf("token do aparelho %q deve ter no mínimo %d caracteres", a.Nome, tamanhoMinimoToken)
		}

		if tokens[a.Token] {
			return fmt.Errorf("token do aparelho %q repetido", a.Nome)
		}

		tokens[a.Token] = true

		if a.Token == tokenExemplo {
			log.Printf("AVISO: o aparelho %q usa o token de exemplo, que é público. Troque no config.toml.", a.Nome)
		}
	}

	if err := p.Jornada.validar(); err != nil {
		return fmt.Errorf("jornada: %w", err)
	}

	return nil
}

func (j *Jornada) validar() error {
	if j.ToleranciaMinutos < 0 || j.ToleranciaMinutos > toleranciaMaximaMinutos {
		return fmt.Errorf("tolerancia_minutos deve estar entre 0 e %d", toleranciaMaximaMinutos)
	}

	if j.PercentualExtra < percentualMinimoExtra {
		return fmt.Errorf("percentual_extra deve ser no mínimo %d", percentualMinimoExtra)
	}

	if j.PercentualExtraDomingoFeriado < percentualMinimoExtraDomingoFeriado {
		return fmt.Errorf("percentual_extra_domingo_feriado deve ser no mínimo %d", percentualMinimoExtraDomingoFeriado)
	}

	algum := false

	for dia, turno := range j.turnos() {
		if turno == nil {
			continue
		}

		algum = true

		if err := turno.validar(); err != nil {
			return fmt.Errorf("%s: %w", nomesDias[dia], err)
		}
	}

	if !algum {
		return errors.New("cadastre o turno de pelo menos um dia, como [ponto.jornada.seg]")
	}

	return nil
}

func (t *Turno) validar() error {
	inicio, err := time.Parse(formatoHoraTurno, t.Inicio)
	if err != nil {
		return fmt.Errorf("inicio %q deve estar no formato hh:mm", t.Inicio)
	}

	fim, err := time.Parse(formatoHoraTurno, t.Fim)
	if err != nil {
		return fmt.Errorf("fim %q deve estar no formato hh:mm", t.Fim)
	}

	// Turno que passa da meia-noite não é suportado: a batida pertence ao dia em que foi feita.
	if !fim.After(inicio) {
		return errors.New("fim deve ser depois do inicio, no mesmo dia")
	}

	return nil
}
