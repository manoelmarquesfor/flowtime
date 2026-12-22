package config

import "time"

type Config struct {
	Database Database `toml:"database"`
	Server   Server   `toml:"server"`
	Sessao   Sessao   `toml:"sessao"`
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
