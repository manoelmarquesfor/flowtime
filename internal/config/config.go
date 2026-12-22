package config

import (
	"errors"
	"fmt"

	"github.com/BurntSushi/toml"
)

// 30 dias: acima disso a sessão praticamente não vence.
const duracaoMaximaSessaoHoras = 720

var ErrFalhaCarregarConfig = errors.New("falha ao carregar o arquivo de configuração")

func LoadConfig() (*Config, error) {
	var cfg Config
	if _, err := toml.DecodeFile("config.toml", &cfg); err != nil {
		return nil, ErrFalhaCarregarConfig
	}

	if err := cfg.Sessao.validar(); err != nil {
		return nil, fmt.Errorf("config.toml [sessao]: %w", err)
	}

	return &cfg, nil
}

func (s Sessao) validar() error {
	if s.DuracaoHoras < 1 || s.DuracaoHoras > duracaoMaximaSessaoHoras {
		return fmt.Errorf("duracao_horas deve estar entre 1 e %d", duracaoMaximaSessaoHoras)
	}

	return nil
}
