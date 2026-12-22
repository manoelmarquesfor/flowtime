package config

type Config struct {
	Database Database `toml:"database"`
	Server   Server   `toml:"server"`
	Ponto    Ponto    `toml:"ponto"`
}

type Database struct {
	Name string `toml:"name"`
}

type Server struct {
	Port            int `toml:"port"`
	ShutdownTimeout int `toml:"shutdown_timeout"`
}

type Ponto struct {
	// RegistroPorTag define a tela aberta em "/": true para a de tag NFC, false para a de matrícula.
	RegistroPorTag bool `toml:"registro_por_tag"`
}
