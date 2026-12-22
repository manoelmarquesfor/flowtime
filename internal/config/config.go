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
)

var ErrFalhaCarregarConfig = errors.New("falha ao carregar o arquivo de configuração")

func LoadConfig() (*Config, error) {
	var cfg Config
	if _, err := toml.DecodeFile("config.toml", &cfg); err != nil {
		return nil, ErrFalhaCarregarConfig
	}

	if err := cfg.Sessao.validar(); err != nil {
		return nil, fmt.Errorf("config.toml [sessao]: %w", err)
	}

	if err := cfg.Ponto.validar(); err != nil {
		return nil, fmt.Errorf("config.toml [ponto]: %w", err)
	}

	return &cfg, nil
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

	return nil
}
