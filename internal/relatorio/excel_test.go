package relatorio

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"strconv"
	"testing"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

// planilhaDeTeste acrescenta ao cenário um dia de cada caso e devolve a planilha aberta.
// As datas ficam antes de 23/12/2026: as fórmulas usam TODAY(), e esses dias já passaram em qualquer data real.
func planilhaDeTeste(t *testing.T) (cenario, *excelize.File) {
	t.Helper()

	c := novoCenario(t)
	ctx := context.Background()
	texto := func(s string) *string { return &s }

	batidas := map[string][]string{
		"2026-12-21": {"08:00:00", "19:00:00"},             // segunda: 11h, extra 2h a 50%
		"2026-12-20": {"08:00:00", "12:00:00"},             // domingo: extra 4h a 100%
		"2026-12-17": {"08:00:00", "12:00:00", "13:00:00"}, // quinta: sem saída, pendente
		"2026-12-16": {"08:00:00", "17:08:00"},             // quarta: dentro da tolerância
	}
	for data, horas := range batidas {
		for _, h := range horas {
			_, err := c.db.ExecContext(t.Context(), `INSERT INTO batida (id, colaborador_id, data, data_hora, aparelho) VALUES (?, ?, ?, ?, 'Entrada')`,
				uuid.New(), c.maria, data, data+"T"+h+"-03:00")
			if err != nil {
				t.Fatal(err)
			}
		}
	}

	if _, err := c.service.ajustarDia(ctx, admin, c.maria.String(), "2026-12-15", AjusteRequest{Status: texto(StatusAtestado)}); err != nil {
		t.Fatal(err)
	}

	if _, err := c.service.ajustarDia(ctx, admin, c.maria.String(), "2026-12-14", AjusteRequest{Observacao: texto("=1+1")}); err != nil {
		t.Fatal(err)
	}

	planilha, err := c.service.excel(ctx, "14/12/2026", "22/12/2026", c.maria.String(), "")
	if err != nil {
		t.Fatal(err)
	}

	f, err := excelize.OpenReader(bytes.NewReader(planilha.Conteudo))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { f.Close() })

	return c, f
}

// minutosDaCelula calcula a fórmula da célula e devolve o resultado em minutos, ou o texto quando não é número.
func minutosDaCelula(t *testing.T, f *excelize.File, c string) string {
	t.Helper()

	valor, err := f.CalcCellValue(abaRelatorio, c, excelize.Options{RawCellValue: true})
	if err != nil {
		t.Fatalf("%s: %v", c, err)
	}

	numero, err := strconv.ParseFloat(valor, 64)
	if err != nil {
		return valor
	}

	minutos := int(math.Round(numero * 1440))

	return fmt.Sprintf("%02d:%02d", minutos/60, minutos%60)
}

// linhaDaData procura a linha do dia na coluna A, que guarda a data como número de série do Excel.
func linhaDaData(t *testing.T, f *excelize.File, data string) int {
	t.Helper()

	linhas, err := f.GetRows(abaRelatorio, excelize.Options{RawCellValue: true})
	if err != nil {
		t.Fatal(err)
	}

	for i, linha := range linhas {
		if len(linha) == 0 {
			continue
		}

		serial, err := strconv.ParseFloat(linha[0], 64)
		if err != nil {
			continue
		}

		if dataDoSerial(serial) == data {
			return i + 1
		}
	}

	t.Fatalf("dia %s não encontrado na planilha", data)

	return 0
}

func dataDoSerial(serial float64) string {
	data, err := excelize.ExcelDateToTime(serial, false)
	if err != nil {
		return ""
	}

	return data.Format(formatoDataBanco)
}

func TestExcelFormulasBatemComOCalculoDaTela(t *testing.T) {
	c, f := planilhaDeTeste(t)

	registros, err := c.service.periodo(context.Background(), "14/12/2026", "22/12/2026", c.maria.String(), "")
	if err != nil {
		t.Fatal(err)
	}

	zero := "00:00"

	for _, r := range registros {
		l := linhaDaData(t, f, r.Data)

		total := valor(r.Trabalhadas)
		if r.Pendente {
			total = "Pendente"
		}

		he50, he100, atraso, falta := zero, zero, zero, zero
		if r.Extras != nil && *r.PercentualExtra == 50 {
			he50 = *r.Extras
		}

		if r.Extras != nil && *r.PercentualExtra == 100 {
			he100 = *r.Extras
		}

		if r.Faltantes != nil && valor(r.Trabalhadas) == zero {
			falta = *r.Faltantes
		} else if r.Faltantes != nil {
			atraso = *r.Faltantes
		}

		esperado := []string{total, he50, he100, atraso, falta}

		veio := make([]string, 0, len(esperado))
		for _, coluna := range []string{"K", "L", "M", "N", "O"} {
			veio = append(veio, minutosDaCelula(t, f, celula(coluna, l)))
		}

		for i := range esperado {
			if veio[i] != esperado[i] {
				t.Fatalf("%s (linha %d), colunas K a O: tela %v, planilha %v", r.Data, l, esperado, veio)
			}
		}
	}

	// Totais na linha 2: 2h a 50% na segunda e 4h a 100% no domingo.
	if he50, he100 := minutosDaCelula(t, f, "L2"), minutosDaCelula(t, f, "M2"); he50 != "02:00" || he100 != "04:00" {
		t.Fatalf("totais de HE: 50%% %s, 100%% %s", he50, he100)
	}
}

func TestExcelRecalculaAoEditar(t *testing.T) {
	_, f := planilhaDeTeste(t)

	l := linhaDaData(t, f, "2026-12-21")
	// Saída às 20:00 em vez de 19:00: a hora extra passa de 2h para 3h.
	if err := f.SetCellFloat(abaRelatorio, celula("F", l), 20.0/24, -1, 64); err != nil {
		t.Fatal(err)
	}

	if he := minutosDaCelula(t, f, celula("L", l)); he != "03:00" {
		t.Fatalf("depois de editar a saída, esperava 03:00 de extra, veio %s", he)
	}

	// Atestado na planilha zera a jornada da sexta sem batida: a falta some.
	sexta := linhaDaData(t, f, "2026-12-18")
	if falta := minutosDaCelula(t, f, celula("O", sexta)); falta != "09:00" {
		t.Fatalf("sexta sem batida deveria ter 09:00 de falta, veio %s", falta)
	}

	if err := f.SetCellStr(abaRelatorio, celula("C", sexta), StatusAtestado); err != nil {
		t.Fatal(err)
	}

	if falta := minutosDaCelula(t, f, celula("O", sexta)); falta != "00:00" {
		t.Fatalf("com Atestado a falta deveria sumir, veio %s", falta)
	}

	// Tolerância de 10 para 5 minutos: os 8 minutos a mais da quarta passam a contar.
	if err := f.SetCellFloat(abaRelatorio, "K1", 5, -1, 64); err != nil {
		t.Fatal(err)
	}

	if he := minutosDaCelula(t, f, celula("L", linhaDaData(t, f, "2026-12-16"))); he != "00:08" {
		t.Fatalf("com tolerância de 5 minutos, esperava 00:08 de extra, veio %s", he)
	}
}

func TestExcelGravaTextoComoTexto(t *testing.T) {
	_, f := planilhaDeTeste(t)

	l := linhaDaData(t, f, "2026-12-14")

	formula, err := f.GetCellFormula(abaRelatorio, celula("P", l))
	if err != nil {
		t.Fatal(err)
	}

	texto, err := f.GetCellValue(abaRelatorio, celula("P", l))
	if err != nil {
		t.Fatal(err)
	}

	if formula != "" || texto != "=1+1" {
		t.Fatalf("observação que começa com = deveria ficar como texto: fórmula %q, valor %q", formula, texto)
	}
}

func TestExcelSemRegistros(t *testing.T) {
	c := novoCenario(t)

	if _, err := c.service.excel(context.Background(), "01/01/2026", "31/01/2026", "", "true"); err == nil {
		t.Fatal("período sem registros deveria ser recusado")
	}
}
