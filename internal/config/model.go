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
	Port                          int `toml:"port"`
	ShutdownTimeout               int `toml:"shutdown_timeout"`
	LoginTentativasPorMinutoEmail int `toml:"login_tentativas_por_minuto_email"`
	LoginTentativasPorMinutoIP    int `toml:"login_tentativas_por_minuto_ip"`
}

type Sessao struct {
	DuracaoHoras int  `toml:"duracao_horas"`
	CookieSeguro bool `toml:"cookie_seguro"`
}

func (s Sessao) Duracao() time.Duration {
	return time.Duration(s.DuracaoHoras) * time.Hour
}

type Ponto struct {
	Fuso                   string     `toml:"fuso"`
	IntervaloMinimoMinutos int        `toml:"intervalo_minimo_minutos"`
	MaxBatidasDia          int        `toml:"max_batidas_dia"`
	Aparelhos              []Aparelho `toml:"aparelhos"`
	Jornada                Jornada    `toml:"jornada"`

	Local *time.Location `toml:"-"`
}

func (p Ponto) IntervaloMinimo() time.Duration {
	return time.Duration(p.IntervaloMinimoMinutos) * time.Minute
}

// Jornada tem o turno de cada dia da semana. Dia sem turno não tem jornada esperada.
type Jornada struct {
	ToleranciaMinutos             int `toml:"tolerancia_minutos"`
	PercentualExtra               int `toml:"percentual_extra"`
	PercentualExtraDomingoFeriado int `toml:"percentual_extra_domingo_feriado"`

	Seg *Turno `toml:"seg"`
	Ter *Turno `toml:"ter"`
	Qua *Turno `toml:"qua"`
	Qui *Turno `toml:"qui"`
	Sex *Turno `toml:"sex"`
	Sab *Turno `toml:"sab"`
	Dom *Turno `toml:"dom"`
}

func (j Jornada) Tolerancia() time.Duration {
	return time.Duration(j.ToleranciaMinutos) * time.Minute
}

// TurnoDoDia devolve nil quando o dia da semana não tem turno.
func (j Jornada) TurnoDoDia(dia time.Weekday) *Turno {
	return j.turnos()[dia]
}

func (j *Jornada) turnos() [7]*Turno {
	return [7]*Turno{j.Dom, j.Seg, j.Ter, j.Qua, j.Qui, j.Sex, j.Sab}
}

type Turno struct {
	Inicio string `toml:"inicio"`
	Fim    string `toml:"fim"`
}

// Duracao é a jornada esperada no dia: fim menos início. Os horários já foram validados ao carregar o config.toml.
func (t Turno) Duracao() time.Duration {
	inicio, _ := time.Parse(formatoHoraTurno, t.Inicio)
	fim, _ := time.Parse(formatoHoraTurno, t.Fim)

	return fim.Sub(inicio)
}

type Aparelho struct {
	Nome  string `toml:"nome"`
	Token string `toml:"token"`
}
