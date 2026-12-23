package relatorio

import (
	"context"
	"fmt"
	"time"

	"github.com/manoelmarquesfor/flowtime/internal/errs"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

const (
	ConteudoXLSX = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

	abaRelatorio = "Relatório"

	// Linhas em branco entre o bloco de um colaborador e o do seguinte.
	linhasEntreBlocos = 2
)

type Planilha struct {
	Nome     string
	Conteudo []byte
}

type estilosPlanilha struct {
	rotulo, valor, total, totalHoras, cabecalho, data, texto, hora, horaCalculada int
}

// excel monta o relatório em blocos, um por colaborador. As colunas calculadas são fórmulas, com as
// mesmas regras de calcularHoras: corrigir uma batida, o status ou a tolerância na planilha refaz as contas.
// Textos vindos do sistema (nome, setor, observação) são gravados como texto, nunca como fórmula.
func (s *Service) excel(ctx context.Context, inicio, fim, idColaborador, ativo string) (Planilha, error) {
	p, err := s.montarPeriodo(ctx, inicio, fim, idColaborador, ativo)
	if err != nil {
		return Planilha{}, err
	}

	if len(p.registros) == 0 {
		return Planilha{}, errs.NewValidationError("Nenhum registro no período para exportar")
	}

	porColaborador := map[uuid.UUID][]Registro{}
	for _, r := range p.registros {
		porColaborador[r.Colaborador.ID] = append(porColaborador[r.Colaborador.ID], r)
	}

	f := excelize.NewFile()
	defer f.Close()

	if err := f.SetSheetName("Sheet1", abaRelatorio); err != nil {
		return Planilha{}, errs.NewInternalError("Erro ao montar a planilha: " + err.Error())
	}

	estilos, err := criarEstilos(f)
	if err != nil {
		return Planilha{}, errs.NewInternalError("Erro ao montar a planilha: " + err.Error())
	}

	linha := 1

	for _, c := range p.colaboradores {
		registros := porColaborador[c.ID]
		if len(registros) == 0 {
			continue
		}

		proxima, err := s.escreverBloco(f, estilos, linha, c, registros, p.feriados)
		if err != nil {
			return Planilha{}, errs.NewInternalError("Erro ao montar a planilha: " + err.Error())
		}

		linha = proxima + linhasEntreBlocos
	}

	if err := formatarColunas(f); err != nil {
		return Planilha{}, errs.NewInternalError("Erro ao montar a planilha: " + err.Error())
	}

	if err := configurarImpressao(f); err != nil {
		return Planilha{}, errs.NewInternalError("Erro ao montar a planilha: " + err.Error())
	}

	calcularAoAbrir := true
	if err := f.SetCalcProps(&excelize.CalcPropsOptions{FullCalcOnLoad: &calcularAoAbrir}); err != nil {
		return Planilha{}, errs.NewInternalError("Erro ao montar a planilha: " + err.Error())
	}

	buffer, err := f.WriteToBuffer()
	if err != nil {
		return Planilha{}, errs.NewInternalError("Erro ao gerar a planilha: " + err.Error())
	}

	return Planilha{
		Nome:     "relatorio_ponto_" + s.agora().In(s.local).Format("20060102_150405") + ".xlsx",
		Conteudo: buffer.Bytes(),
	}, nil
}

// escreverBloco escreve o cabeçalho, os totais e os dias de um colaborador. Devolve a linha seguinte ao bloco.
func (s *Service) escreverBloco(
	f *excelize.File,
	e estilosPlanilha,
	inicio int,
	c ColaboradorRelatorio,
	registros []Registro,
	feriados map[string]string,
) (int, error) {
	w := escritor{f: f}
	tolerancia := fmt.Sprintf("$K$%d", inicio)

	// Cabeçalho do colaborador.
	w.texto(celula("A", inicio), "Funcionário:", e.rotulo)
	w.mesclar(celula("B", inicio), celula("D", inicio))
	w.texto(celula("B", inicio), c.Nome, e.valor)
	w.texto(celula("E", inicio), "Setor:", e.rotulo)
	w.mesclar(celula("F", inicio), celula("G", inicio))
	w.texto(celula("F", inicio), c.Setor, e.valor)
	w.mesclar(celula("I", inicio), celula("J", inicio))
	w.texto(celula("I", inicio), "Tolerância (min):", e.rotulo)
	w.numero(celula("K", inicio), float64(s.jornada.ToleranciaMinutos), e.valor)

	// Títulos em três linhas, como no modelo.
	t := inicio + 2
	for _, col := range []struct{ coluna, titulo string }{
		{"A", "DATA"}, {"B", "SEMANA"}, {"C", "STATUS"}, {"D", "CH/DIA"}, {"K", "TOTAL HORA/DIA"}, {"P", "OBS"},
	} {
		w.mesclar(celula(col.coluna, t), celula(col.coluna, t+2))
		w.texto(celula(col.coluna, t), col.titulo, e.cabecalho)
	}

	w.mesclar(celula("E", t), celula("J", t))
	w.texto(celula("E", t), "Horário de Trabalho", e.cabecalho)
	w.mesclar(celula("L", t), celula("M", t+1))
	w.texto(celula("L", t), "Rendimentos", e.cabecalho)
	w.mesclar(celula("N", t), celula("O", t+1))
	w.texto(celula("N", t), "Descontos", e.cabecalho)

	for i, par := range []string{"1º", "2º", "3º"} {
		coluna := string(rune('E' + 2*i))
		w.mesclar(celula(coluna, t+1), celula(string(rune('F'+2*i)), t+1))
		w.texto(celula(coluna, t+1), par, e.cabecalho)
	}

	for i, titulo := range []string{"ENTRADA", "SAÍDA", "ENTRADA", "SAÍDA", "ENTRADA", "SAÍDA"} {
		w.texto(celula(string(rune('E'+i)), t+2), titulo, e.cabecalho)
	}

	w.texto(celula("L", t+2), fmt.Sprintf("HE %d%%", s.jornada.PercentualExtra), e.cabecalho)
	w.texto(celula("M", t+2), fmt.Sprintf("HE %d%%", s.jornada.PercentualExtraDomingoFeriado), e.cabecalho)
	w.texto(celula("N", t+2), "ATRASO", e.cabecalho)
	w.texto(celula("O", t+2), "FALTA", e.cabecalho)

	// Dias.
	primeira := t + 3
	for i, r := range registros {
		l := primeira + i
		_, feriado := feriados[r.Data]

		data, err := time.Parse(formatoDataBanco, r.Data)
		if err != nil {
			return 0, err
		}

		w.numero(celula("A", l), serialExcel(data), e.data)
		w.texto(celula("B", l), r.DiaSemana, e.texto)
		w.texto(celula("C", l), textoOuVazio(r.Status), e.texto)

		// CH/DIA parte do turno do dia da semana e não do registro, que já vem zerado nos dias abonados:
		// assim, trocar o status na planilha também muda a jornada.
		jornada := 0
		if turno := s.jornada.TurnoDoDia(data.Weekday()); turno != nil && !feriado {
			jornada = int(turno.Duracao() / time.Minute)
		}

		if jornada > 0 {
			w.formula(celula("D", l), fmt.Sprintf(
				`IF(OR(C%[1]d="%[2]s",C%[1]d="%[3]s",C%[1]d="%[4]s",C%[1]d="%[5]s"),0,%[6]d/1440)`,
				l, StatusFolga, StatusFerias, StatusAtestado, StatusFeriado, jornada), e.horaCalculada)
		} else {
			w.numero(celula("D", l), 0, e.horaCalculada)
		}

		for j, hora := range r.horarios() {
			if *hora == nil {
				w.estilo(celula(string(rune('E'+j)), l), e.hora)

				continue
			}

			minutos, err := minutosDoDia(**hora)
			if err != nil {
				return 0, err
			}

			w.numero(celula(string(rune('E'+j)), l), float64(minutos)/1440, e.hora)
		}

		w.formula(celula("K", l), fmt.Sprintf(
			`IF(MOD(COUNT(E%[1]d:J%[1]d),2)=1,"Pendente",(F%[1]d-E%[1]d)+(H%[1]d-G%[1]d)+(J%[1]d-I%[1]d))`, l), e.horaCalculada)

		calcula := fmt.Sprintf(`AND(ISNUMBER(K%[1]d),OR(A%[1]d<TODAY(),AND(A%[1]d=TODAY(),COUNT(E%[1]d:J%[1]d)>0)))`, l)
		diferenca := fmt.Sprintf(`ROUND((K%[1]d-D%[1]d)*1440,0)`, l)
		domingoOuFeriado := fmt.Sprintf(`OR(WEEKDAY(A%[1]d)=1,C%[1]d="%[2]s",%[3]s)`, l, StatusFeriado, verdadeiroOuFalso(feriado))

		w.formula(celula("L", l), fmt.Sprintf(`IF(%s,IF(AND(%s>%s,NOT(%s)),%s/1440,0),0)`,
			calcula, diferenca, tolerancia, domingoOuFeriado, diferenca), e.horaCalculada)
		w.formula(celula("M", l), fmt.Sprintf(`IF(%s,IF(AND(%s>%s,%s),%s/1440,0),0)`,
			calcula, diferenca, tolerancia, domingoOuFeriado, diferenca), e.horaCalculada)
		w.formula(celula("N", l), fmt.Sprintf(`IF(%s,IF(AND(K%d>0,%s<-%s),-%s/1440,0),0)`,
			calcula, l, diferenca, tolerancia, diferenca), e.horaCalculada)
		w.formula(celula("O", l), fmt.Sprintf(`IF(%s,IF(AND(K%d=0,%s<-%s),-%s/1440,0),0)`,
			calcula, l, diferenca, tolerancia, diferenca), e.horaCalculada)

		obs := textoOuVazio(r.Observacao)
		if obs == "" {
			obs = feriados[r.Data]
		}

		w.texto(celula("P", l), obs, e.texto)
	}

	ultima := primeira + len(registros) - 1

	// Totais do período.
	w.texto(celula("C", inicio+1), "TOTAL CH:", e.total)

	for _, coluna := range []string{"D", "K", "L", "M", "N", "O"} {
		w.formula(celula(coluna, inicio+1), fmt.Sprintf("SUM(%s%d:%s%d)", coluna, primeira, coluna, ultima), e.totalHoras)
	}

	validacao := excelize.NewDataValidation(true)

	validacao.Sqref = fmt.Sprintf("C%d:C%d", primeira, ultima)
	if err := validacao.SetDropList(listaStatus()); err != nil {
		return 0, err
	}

	if err := f.AddDataValidation(abaRelatorio, validacao); err != nil {
		return 0, err
	}

	return ultima + 1, w.err
}

// escritor guarda o primeiro erro, para o bloco não precisar conferir cada célula.
type escritor struct {
	f   *excelize.File
	err error
}

func (w *escritor) guardar(err error) {
	if w.err == nil {
		w.err = err
	}
}

func (w *escritor) texto(c, valor string, estilo int) {
	w.guardar(w.f.SetCellStr(abaRelatorio, c, valor))
	w.estilo(c, estilo)
}

func (w *escritor) numero(c string, valor float64, estilo int) {
	w.guardar(w.f.SetCellFloat(abaRelatorio, c, valor, -1, 64))
	w.estilo(c, estilo)
}

func (w *escritor) formula(c, formula string, estilo int) {
	w.guardar(w.f.SetCellFormula(abaRelatorio, c, formula))
	w.estilo(c, estilo)
}

func (w *escritor) estilo(c string, estilo int) {
	w.guardar(w.f.SetCellStyle(abaRelatorio, c, c, estilo))
}

func (w *escritor) mesclar(de, ate string) {
	w.guardar(w.f.MergeCell(abaRelatorio, de, ate))
}

func celula(coluna string, linha int) string {
	return fmt.Sprintf("%s%d", coluna, linha)
}

// serialExcel converte a data no número de dias que o Excel usa, contados a partir de 30/12/1899.
func serialExcel(data time.Time) float64 {
	return float64(data.Sub(time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)) / (24 * time.Hour))
}

// minutosDoDia ignora os segundos, como o cálculo de horas.
func minutosDoDia(hora string) (int, error) {
	h, err := time.Parse(formatoHora, hora)
	if err != nil {
		return 0, err
	}

	return h.Hour()*60 + h.Minute(), nil
}

func verdadeiroOuFalso(v bool) string {
	if v {
		return "TRUE"
	}

	return "FALSE"
}

func textoOuVazio(v *string) string {
	if v == nil {
		return ""
	}

	return *v
}

func listaStatus() []string {
	return []string{StatusNormal, StatusFimDeSemana, StatusFeriado, StatusFolga, StatusFalta, StatusAtestado, StatusFerias}
}

func formatarColunas(f *excelize.File) error {
	larguras := []struct {
		de, ate string
		largura float64
	}{
		{"A", "A", 12.7}, {"B", "B", 14.7}, {"C", "C", 14.7}, {"D", "D", 10.7}, {"E", "J", 10.7},
		{"K", "K", 16.7}, {"L", "O", 11.7}, {"P", "P", 30.7},
	}

	for _, l := range larguras {
		if err := f.SetColWidth(abaRelatorio, l.de, l.ate, l.largura); err != nil {
			return err
		}
	}

	return nil
}

// configurarImpressao usa folha deitada e encaixa as 16 colunas na largura da página.
func configurarImpressao(f *excelize.File) error {
	paisagem := "landscape"
	umaPaginaDeLargura, alturaLivre := 1, 0
	encaixar := true

	if err := f.SetPageLayout(abaRelatorio, &excelize.PageLayoutOptions{
		Orientation: &paisagem,
		FitToWidth:  &umaPaginaDeLargura,
		FitToHeight: &alturaLivre,
	}); err != nil {
		return err
	}

	return f.SetSheetProps(abaRelatorio, &excelize.SheetPropsOptions{FitToPage: &encaixar})
}

func criarEstilos(f *excelize.File) (estilosPlanilha, error) {
	borda := []excelize.Border{
		{Type: "left", Color: "A6A6A6", Style: 1},
		{Type: "right", Color: "A6A6A6", Style: 1},
		{Type: "top", Color: "A6A6A6", Style: 1},
		{Type: "bottom", Color: "A6A6A6", Style: 1},
	}
	centro := &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true}
	// Horas acima de 24 nos totais, e zero em branco nas linhas, para destacar o que tem valor.
	horas := "[h]:mm"
	horasSemZero := "[h]:mm;-[h]:mm;"
	hora := "hh:mm"
	data := "dd/mm/yyyy"

	definicoes := []*excelize.Style{
		{Font: &excelize.Font{Bold: true}},
		{Font: &excelize.Font{Color: "1F4E79"}},
		{Font: &excelize.Font{Bold: true}, Alignment: &excelize.Alignment{Horizontal: "right"}},
		{Font: &excelize.Font{Bold: true}, Alignment: centro, CustomNumFmt: &horas},
		{
			Font:      &excelize.Font{Bold: true, Color: "FFFFFF"},
			Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"1F4E79"}},
			Alignment: centro,
			Border:    borda,
		},
		{Alignment: centro, Border: borda, CustomNumFmt: &data},
		{Alignment: &excelize.Alignment{Vertical: "center"}, Border: borda},
		{Alignment: centro, Border: borda, CustomNumFmt: &hora},
		{Alignment: centro, Border: borda, CustomNumFmt: &horasSemZero},
	}

	ids := make([]int, len(definicoes))
	for i, d := range definicoes {
		id, err := f.NewStyle(d)
		if err != nil {
			return estilosPlanilha{}, err
		}

		ids[i] = id
	}

	return estilosPlanilha{
		rotulo: ids[0], valor: ids[1], total: ids[2], totalHoras: ids[3], cabecalho: ids[4],
		data: ids[5], texto: ids[6], hora: ids[7], horaCalculada: ids[8],
	}, nil
}
