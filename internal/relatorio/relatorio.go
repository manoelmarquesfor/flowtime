package relatorio

import (
	"fmt"
	"time"

	"github.com/manoelmarquesfor/flowtime/internal/errs"
)

const (
	formatoDataTela  = "02/01/2006"
	formatoDataBanco = time.DateOnly
	formatoHora      = "15:04:05"

	// Limita o tamanho da resposta: colaboradores × dias.
	maxDiasPeriodo = 32

	StatusNormal      = "Normal"
	StatusFimDeSemana = "Fim de semana"
	StatusFeriado     = "Feriado"
	StatusFolga       = "Folga"
	StatusFalta       = "Falta"
	StatusAtestado    = "Atestado"
	StatusFerias      = "Ferias"

	// Valores de ponto_ajuste.acao.
	AcaoAjuste        = "ajuste"
	AcaoPreenchimento = "preenchimento"
)

var statusValidos = map[string]bool{
	StatusNormal: true, StatusFimDeSemana: true, StatusFeriado: true, StatusFolga: true,
	StatusFalta: true, StatusAtestado: true, StatusFerias: true,
}

var diasDaSemana = [...]string{
	"domingo", "segunda-feira", "terça-feira", "quarta-feira", "quinta-feira", "sexta-feira", "sábado",
}

// validarPeriodo lê as datas no formato das telas (dd/mm/aaaa).
func validarPeriodo(inicio, fim string) (time.Time, time.Time, error) {
	dataInicio, err := time.Parse(formatoDataTela, inicio)
	if err != nil {
		return time.Time{}, time.Time{}, errs.NewValidationError("data_inicio deve estar no formato dd/mm/aaaa")
	}

	dataFim, err := time.Parse(formatoDataTela, fim)
	if err != nil {
		return time.Time{}, time.Time{}, errs.NewValidationError("data_fim deve estar no formato dd/mm/aaaa")
	}

	if dataFim.Before(dataInicio) {
		return time.Time{}, time.Time{}, errs.NewValidationError("data_fim não pode ser anterior a data_inicio")
	}

	if dias := int(dataFim.Sub(dataInicio).Hours()/24) + 1; dias > maxDiasPeriodo {
		return time.Time{}, time.Time{}, errs.NewValidationError(fmt.Sprintf("O período pode ter no máximo %d dias", maxDiasPeriodo))
	}

	return dataInicio, dataFim, nil
}

// diasDoPeriodo devolve as datas de inicio a fim, inclusive, em AAAA-MM-DD.
func diasDoPeriodo(inicio, fim time.Time) []string {
	var dias []string
	for d := inicio; !d.After(fim); d = d.AddDate(0, 0, 1) {
		dias = append(dias, d.Format(formatoDataBanco))
	}

	return dias
}

func diaDaSemana(data string) string {
	return diasDaSemana[diaDaSemanaTime(data)]
}

// diaDaSemanaTime recebe datas montadas por diasDoPeriodo, sempre válidas.
func diaDaSemanaTime(data string) time.Weekday {
	d, _ := time.Parse(formatoDataBanco, data)

	return d.Weekday()
}

// statusPreenchimento decide o status de um dia sem batida e sem ajuste, nesta ordem de prioridade:
// Feriado, Fim de semana e Falta. Não gera Falta para hoje nem para o futuro, que ainda não terminaram.
func statusPreenchimento(data, hoje string, feriado bool) (string, bool) {
	if feriado {
		return StatusFeriado, true
	}

	d, err := time.Parse(formatoDataBanco, data)
	if err != nil {
		return "", false
	}

	if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
		return StatusFimDeSemana, true
	}

	if data < hoje {
		return StatusFalta, true
	}

	return "", false
}
