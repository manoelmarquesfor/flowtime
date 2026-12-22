package config

import "time"

type Config struct {
	Database Database `toml:"database"`
	Server   Server   `toml:"server"`
	Sessao   Sessao   `toml:"sessao"`
	Ponto    Ponto    `toml:"ponto"`
}

type Database struct {
	Name string `toml:"name"`
}

type Server struct {
	Port            int `toml:"port"`
	ShutdownTimeout int `toml:"shutdown_timeout"`
}

type Sessao struct {
	DuracaoHoras int `toml:"duracao_horas"`
}

func (s Sessao) Duracao() time.Duration {
	return time.Duration(s.DuracaoHoras) * time.Hour
}

type Ponto struct {
	Fuso                   string     `toml:"fuso"`
	IntervaloMinimoMinutos int        `toml:"intervalo_minimo_minutos"`
	MaxBatidasDia          int        `toml:"max_batidas_dia"`
	Aparelhos              []Aparelho `toml:"aparelhos"`

	Local *time.Location `toml:"-"`
}

func (p Ponto) IntervaloMinimo() time.Duration {
	return time.Duration(p.IntervaloMinimoMinutos) * time.Minute
}

type Aparelho struct {
	Nome  string `toml:"nome"`
	Token string `toml:"token"`
}
