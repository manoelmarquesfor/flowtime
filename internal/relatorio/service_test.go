package relatorio

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/manoelmarquesfor/flowtime/internal/config"
	"github.com/manoelmarquesfor/flowtime/internal/database"
	"github.com/manoelmarquesfor/flowtime/internal/errs"
	"github.com/manoelmarquesfor/flowtime/internal/helpauth"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

var (
	admin      = helpauth.UsuarioAutenticado{ID: uuid.MustParse("00000000-0000-0000-0000-00000000000a"), Nome: "Ana", Perfil: "ADMIN"}
	outroAdmin = helpauth.UsuarioAutenticado{ID: uuid.MustParse("00000000-0000-0000-0000-00000000000b"), Nome: "Bruno", Perfil: "ADMIN"}
	master     = helpauth.UsuarioAutenticado{ID: uuid.MustParse("439b7929-1906-44bb-b8af-158a7dd5d6de"), Nome: "Administrador", Perfil: "MASTER"}
	usuario    = helpauth.UsuarioAutenticado{ID: uuid.MustParse("00000000-0000-0000-0000-00000000000c"), Nome: "Carla", Perfil: "USER"}
)

type cenario struct {
	db      *sqlx.DB
	service *Service
	maria   uuid.UUID
	joao    uuid.UUID
}

// novoCenario: hoje é 23/12/2026 (quarta). Maria foi cadastrada em 01/12 e bateu 4 vezes em 22/12.
// João foi cadastrado em 21/12 e está inativo. O master vem da migration; Ana, Bruno e Carla são criados aqui.
func novoCenario(t *testing.T) cenario {
	t.Helper()

	db, err := database.Conect(filepath.Join(t.TempDir(), "relatorio.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { db.Close() })

	if err := database.Migrate(db.DB); err != nil {
		t.Fatal(err)
	}

	c := cenario{db: db, maria: uuid.New(), joao: uuid.New()}

	exec := func(query string, args ...any) {
		t.Helper()

		if _, err := db.ExecContext(t.Context(), query, args...); err != nil {
			t.Fatal(err)
		}
	}

	for _, u := range []helpauth.UsuarioAutenticado{admin, outroAdmin, usuario} {
		exec(`INSERT INTO usuario (id, nome, email, password, perfil) VALUES (?, ?, ?, 'x', ?)`, u.ID, u.Nome, u.Nome+"@teste", u.Perfil)
	}

	exec(`INSERT INTO colaboradores (id, tag_id, nome, setor, ativo, dt_criacao) VALUES (?, 'M1', 'Maria', 'TI', 1, '2026-12-01 09:00:00-03:00')`, c.maria)
	exec(`INSERT INTO colaboradores (id, tag_id, nome, setor, ativo, dt_criacao) VALUES (?, 'J1', 'João', 'TI', 0, '2026-12-21 09:00:00-03:00')`, c.joao)

	for _, hora := range []string{"08:00:12", "12:00:00", "13:00:00", "17:30:45"} {
		exec(`INSERT INTO batida (id, colaborador_id, data, data_hora, aparelho) VALUES (?, ?, '2026-12-22', ?, 'Entrada')`,
			uuid.New(), c.maria, "2026-12-22T"+hora+"-03:00")
	}

	local, err := time.LoadLocation("America/Fortaleza")
	if err != nil {
		t.Fatal(err)
	}

	c.service = NewService(NewRepository(db), config.Ponto{Local: local, Jornada: jornadaTeste})
	c.service.agora = func() time.Time { return time.Date(2026, 12, 23, 10, 0, 0, 0, local) }

	return c
}

func (c cenario) contar(t *testing.T, query string, args ...any) int {
	t.Helper()

	var n int
	if err := c.db.Get(&n, query, args...); err != nil {
		t.Fatal(err)
	}

	return n
}

func porData(registros []Registro, colaborador uuid.UUID) map[string]Registro {
	m := map[string]Registro{}

	for _, r := range registros {
		if r.Colaborador.ID == colaborador {
			m[r.Data] = r
		}
	}

	return m
}

func valor(p *string) string {
	if p == nil {
		return "<nulo>"
	}

	return *p
}

func TestPeriodoListaTodosOsDiasComHorarios(t *testing.T) {
	c := novoCenario(t)

	registros, err := c.service.periodo(context.Background(), "20/12/2026", "26/12/2026", "", "true")
	if err != nil {
		t.Fatal(err)
	}

	if len(registros) != 7 {
		t.Fatalf("só Maria está ativa: esperava 7 dias, veio %d", len(registros))
	}

	dia := porData(registros, c.maria)["2026-12-22"]
	horarios := []string{valor(dia.Entrada1), valor(dia.Saida1), valor(dia.Entrada2), valor(dia.Saida2), valor(dia.Entrada3), valor(dia.Saida3)}

	esperado := []string{"08:00:12", "12:00:00", "13:00:00", "17:30:45", "<nulo>", "<nulo>"}
	for i := range esperado {
		if horarios[i] != esperado[i] {
			t.Fatalf("horários de 22/12: esperava %v, veio %v", esperado, horarios)
		}
	}

	if dia.DiaSemana != "terça-feira" || dia.Status != nil || dia.Observacao != nil {
		t.Fatalf("22/12 inesperado: %+v", dia)
	}

	// 08:00–12:00 e 13:00–17:30 dão 8h30, contra a jornada de 9h: faltam 30 minutos.
	if valor(dia.TurnoInicio) != "08:00" || valor(dia.TurnoFim) != "17:00" ||
		valor(dia.Trabalhadas) != "08:30" || valor(dia.Faltantes) != "00:30" || dia.Extras != nil {
		t.Fatalf("horas de 22/12 inesperadas: turno %s-%s, trabalhadas %s, faltantes %s, extras %s",
			valor(dia.TurnoInicio), valor(dia.TurnoFim), valor(dia.Trabalhadas), valor(dia.Faltantes), valor(dia.Extras))
	}

	// 25/12 é feriado (Natal, da migration): sem jornada esperada e sem falta.
	natal := porData(registros, c.maria)["2026-12-25"]
	if natal.TurnoInicio != nil || natal.Faltantes != nil {
		t.Fatalf("feriado não deveria ter turno nem falta: %+v", natal)
	}
}

func TestPeriodoNaoListaDiasAntesDoCadastro(t *testing.T) {
	c := novoCenario(t)

	registros, err := c.service.periodo(context.Background(), "15/12/2026", "23/12/2026", c.joao.String(), "")
	if err != nil {
		t.Fatal(err)
	}

	if len(registros) != 3 || registros[0].Data != "2026-12-21" {
		t.Fatalf("João foi cadastrado em 21/12: esperava 21 a 23/12, veio %d registros", len(registros))
	}
}

func TestPeriodoSemColaboradoresDevolveListaVazia(t *testing.T) {
	c := novoCenario(t)

	registros, err := c.service.periodo(context.Background(), "01/01/2026", "31/01/2026", "", "true")
	if err != nil {
		t.Fatal(err)
	}

	if registros == nil || len(registros) != 0 {
		t.Fatalf("antes de qualquer cadastro: esperava [] e não nil, veio %#v", registros)
	}
}

func TestAjustarDia(t *testing.T) {
	c := novoCenario(t)
	ctx := context.Background()
	texto := func(s string) *string { return &s }

	if _, err := c.service.ajustarDia(ctx, usuario, c.maria.String(), "2026-12-21", AjusteRequest{Status: texto(StatusFolga)}); !errors.As(err, new(*errs.ForbiddenError)) {
		t.Fatalf("USER não pode ajustar: veio %v", err)
	}

	if _, err := c.service.ajustarDia(ctx, admin, c.maria.String(), "2026-12-21", AjusteRequest{Status: texto("Viagem")}); err == nil {
		t.Fatal("status fora da lista deveria ser recusado")
	}

	if _, err := c.service.ajustarDia(ctx, admin, c.maria.String(), "21/12/2026", AjusteRequest{Status: texto(StatusFolga)}); err == nil {
		t.Fatal("data fora do formato AAAA-MM-DD deveria ser recusada")
	}

	if _, err := c.service.ajustarDia(ctx, admin, c.maria.String(), "2026-11-30", AjusteRequest{Status: texto(StatusFolga)}); err == nil {
		t.Fatal("dia anterior ao cadastro da Maria (01/12) deveria ser recusado")
	}

	longa := texto(string(make([]rune, 501)))
	if _, err := c.service.ajustarDia(ctx, admin, c.maria.String(), "2026-12-21", AjusteRequest{Observacao: longa}); err == nil {
		t.Fatal("observação com 501 caracteres deveria ser recusada")
	}

	_, err := c.service.ajustarDia(ctx, admin, c.maria.String(), "2026-12-21", AjusteRequest{Status: texto(StatusFolga), Observacao: texto("  Banco de horas  ")})
	if err != nil {
		t.Fatal(err)
	}

	registros, _ := c.service.periodo(ctx, "21/12/2026", "21/12/2026", c.maria.String(), "")
	if valor(registros[0].Status) != StatusFolga || valor(registros[0].Observacao) != "Banco de horas" {
		t.Fatalf("ajuste não aparece no relatório: %+v", registros[0])
	}

	if valor(registros[0].Status) == "<nulo>" || registros[0].Responsavel == nil || registros[0].Responsavel.Nome != "Ana" {
		t.Fatalf("o relatório deveria mostrar Ana como responsável: %+v", registros[0].Responsavel)
	}

	// Limpar status e observação mantém a linha: o dia continua sendo de quem preencheu.
	if _, err := c.service.ajustarDia(ctx, admin, c.maria.String(), "2026-12-21", AjusteRequest{Status: texto(""), Observacao: texto(" ")}); err != nil {
		t.Fatal(err)
	}

	if n := c.contar(t, `SELECT COUNT(*) FROM ponto_dia WHERE status IS NULL AND observacao IS NULL AND usuario_id = ?`, admin.ID); n != 1 {
		t.Fatalf("ajuste vazio deveria manter a linha com Ana como responsável, veio %d", n)
	}

	// Dia sem ninguém responsável e sem valores não cria linha.
	if _, err := c.service.ajustarDia(ctx, admin, c.maria.String(), "2026-12-20", AjusteRequest{}); err != nil {
		t.Fatal(err)
	}

	if n := c.contar(t, `SELECT COUNT(*) FROM ponto_dia WHERE data = '2026-12-20'`); n != 0 {
		t.Fatalf("ajuste vazio num dia livre não deveria gravar nada, veio %d", n)
	}
}

func TestAjustarDiaSoOResponsavelAltera(t *testing.T) {
	c := novoCenario(t)
	ctx := context.Background()
	texto := func(s string) *string { return &s }
	maria, dia := c.maria.String(), "2026-12-21"

	primeiro, err := c.service.ajustarDia(ctx, admin, maria, dia, AjusteRequest{Status: texto(StatusFolga)})
	if err != nil {
		t.Fatal(err)
	}

	if primeiro.Alterado {
		t.Fatal("o primeiro preenchimento não é alteração")
	}

	for _, outro := range []helpauth.UsuarioAutenticado{outroAdmin, master} {
		_, err := c.service.ajustarDia(ctx, outro, maria, dia, AjusteRequest{Status: texto(StatusFalta)})

		var errEntidade *errs.EntidadeError
		if !errors.As(err, &errEntidade) || !strings.Contains(err.Error(), "Ana") {
			t.Fatalf("%s não pode alterar o dia preenchido por Ana: veio %v", outro.Nome, err)
		}
	}

	segundo, err := c.service.ajustarDia(ctx, admin, maria, dia, AjusteRequest{Status: texto(StatusAtestado), Observacao: texto("Consulta")})
	if err != nil {
		t.Fatalf("Ana pode alterar o próprio preenchimento: %v", err)
	}

	if !segundo.Alterado {
		t.Fatal("mudar o dia depois do preenchimento deveria marcar alterado")
	}

	// Repetir os mesmos valores não gera histórico, e o dia continua alterado.
	repetido, err := c.service.ajustarDia(ctx, admin, maria, dia, AjusteRequest{Status: texto(StatusAtestado), Observacao: texto("Consulta")})
	if err != nil || !repetido.Alterado {
		t.Fatalf("repetir os valores deveria manter alterado: %+v %v", repetido, err)
	}

	registros, _ := c.service.periodo(ctx, "21/12/2026", "21/12/2026", maria, "")
	if !registros[0].Alterado {
		t.Fatal("o relatório deveria mostrar o dia como alterado")
	}

	var historico []struct {
		UsuarioID      uuid.UUID `db:"usuario_id"`
		Acao           string    `db:"acao"`
		StatusAnterior *string   `db:"status_anterior"`
		StatusNovo     *string   `db:"status_novo"`
		ObservacaoNovo *string   `db:"observacao_novo"`
	}

	err = c.db.Select(&historico, `SELECT usuario_id, acao, status_anterior, status_novo, observacao_novo FROM ponto_ajuste ORDER BY rowid`)
	if err != nil {
		t.Fatal(err)
	}

	if len(historico) != 2 {
		t.Fatalf("esperava 2 alterações no histórico (as recusadas e a repetida não entram), veio %d", len(historico))
	}

	if h := historico[0]; h.UsuarioID != admin.ID || h.Acao != AcaoAjuste || h.StatusAnterior != nil || valor(h.StatusNovo) != StatusFolga {
		t.Fatalf("primeira alteração inesperada: %+v", h)
	}

	if h := historico[1]; valor(h.StatusAnterior) != StatusFolga || valor(h.StatusNovo) != StatusAtestado || valor(h.ObservacaoNovo) != "Consulta" {
		t.Fatalf("segunda alteração inesperada: %+v", h)
	}
}

func TestAjustarDiaMasterAlteraQuandoResponsavelInativo(t *testing.T) {
	c := novoCenario(t)
	ctx := context.Background()
	texto := func(s string) *string { return &s }
	maria, dia := c.maria.String(), "2026-12-21"

	if _, err := c.service.ajustarDia(ctx, admin, maria, dia, AjusteRequest{Status: texto(StatusFolga)}); err != nil {
		t.Fatal(err)
	}

	if _, err := c.db.ExecContext(t.Context(), `UPDATE usuario SET ativo = 0 WHERE id = ?`, admin.ID); err != nil {
		t.Fatal(err)
	}

	if _, err := c.service.ajustarDia(ctx, outroAdmin, maria, dia, AjusteRequest{Status: texto(StatusFalta)}); err == nil {
		t.Fatal("só o master passa por cima de responsável inativo, não outro admin")
	}

	resposta, err := c.service.ajustarDia(ctx, master, maria, dia, AjusteRequest{Status: texto(StatusFalta)})
	if err != nil {
		t.Fatalf("master pode alterar o dia de responsável inativo: %v", err)
	}

	if resposta.Responsavel == nil || resposta.Responsavel.ID != admin.ID || resposta.Responsavel.Ativo {
		t.Fatalf("o responsável continua sendo Ana, inativa: %+v", resposta.Responsavel)
	}

	if n := c.contar(t, `SELECT COUNT(*) FROM ponto_dia WHERE status = ? AND usuario_id = ?`, StatusFalta, admin.ID); n != 1 {
		t.Fatalf("o dia deveria estar com Falta e Ana como responsável, veio %d", n)
	}

	if n := c.contar(t, `SELECT COUNT(*) FROM ponto_ajuste WHERE usuario_id = ? AND status_anterior = ? AND status_novo = ?`, master.ID, StatusFolga, StatusFalta); n != 1 {
		t.Fatalf("a alteração do master deveria estar no histórico, veio %d", n)
	}

	// Com Ana ativa de novo, o master volta a não poder alterar.
	if _, err := c.db.ExecContext(t.Context(), `UPDATE usuario SET ativo = 1 WHERE id = ?`, admin.ID); err != nil {
		t.Fatal(err)
	}

	if _, err := c.service.ajustarDia(ctx, master, maria, dia, AjusteRequest{Status: texto(StatusFolga)}); err == nil {
		t.Fatal("com a responsável ativa, nem o master altera")
	}
}

func TestGerarPreenchimento(t *testing.T) {
	c := novoCenario(t)
	ctx := context.Background()
	texto := func(s string) *string { return &s }

	if _, err := c.service.gerarPreenchimento(ctx, usuario, "19/12/2026", "27/12/2026", ""); !errors.As(err, new(*errs.ForbiddenError)) {
		t.Fatalf("USER não pode gerar: veio %v", err)
	}

	// Ajuste manual em 21/12 precisa ser preservado.
	if _, err := c.service.ajustarDia(ctx, admin, c.maria.String(), "2026-12-21", AjusteRequest{Status: texto(StatusAtestado)}); err != nil {
		t.Fatal(err)
	}

	resultado, err := c.service.gerarPreenchimento(ctx, admin, "19/12/2026", "27/12/2026", "")
	if err != nil {
		t.Fatal(err)
	}

	registros, _ := c.service.periodo(ctx, "19/12/2026", "27/12/2026", c.maria.String(), "")
	dias := porData(registros, c.maria)

	esperado := map[string]string{
		"2026-12-19": StatusFimDeSemana, // sábado
		"2026-12-20": StatusFimDeSemana, // domingo
		"2026-12-21": StatusAtestado,    // ajuste manual preservado
		"2026-12-22": "<nulo>",          // dia com batida não muda
		"2026-12-23": "<nulo>",          // hoje
		"2026-12-24": "<nulo>",          // dia útil futuro
		"2026-12-25": StatusFeriado,     // Natal, da migration de feriados
		"2026-12-26": StatusFimDeSemana,
		"2026-12-27": StatusFimDeSemana,
	}
	for data, status := range esperado {
		if got := valor(dias[data].Status); got != status {
			t.Fatalf("%s: esperava %s, veio %s", data, status, got)
		}

		if dias[data].Alterado {
			t.Fatalf("%s: dia só preenchido não deveria aparecer como alterado", data)
		}
	}

	if resultado.Preenchidos != 5 {
		t.Fatalf("esperava 5 dias preenchidos, veio %d", resultado.Preenchidos)
	}

	// Rodar de novo não muda nada.
	resultado, err = c.service.gerarPreenchimento(ctx, admin, "19/12/2026", "27/12/2026", "")
	if err != nil || resultado.Preenchidos != 0 {
		t.Fatalf("segunda execução deveria preencher 0, veio %d %v", resultado.Preenchidos, err)
	}

	if n := c.contar(t, `SELECT COUNT(*) FROM ponto_ajuste WHERE acao = ? AND usuario_id = ?`, AcaoPreenchimento, admin.ID); n != 5 {
		t.Fatalf("os 5 dias preenchidos deveriam estar no histórico em nome de Ana, veio %d", n)
	}

	// Quem gerou o preenchimento é o responsável pelos dias.
	if _, err := c.service.ajustarDia(ctx, outroAdmin, c.maria.String(), "2026-12-19", AjusteRequest{Status: texto(StatusFolga)}); err == nil {
		t.Fatal("Bruno não pode alterar o dia que Ana preencheu pelo Gerar Preenchimento")
	}

	// Colaborador inativo não é preenchido.
	if _, err := c.service.gerarPreenchimento(ctx, admin, "19/12/2026", "27/12/2026", c.joao.String()); err == nil {
		t.Fatal("preencher colaborador inativo deveria ser recusado")
	}
}

func TestColaboradoresDevolveSoIDENome(t *testing.T) {
	c := novoCenario(t)

	ativos, err := c.service.colaboradores(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}

	if len(ativos) != 1 || ativos[0].Nome != "Maria" {
		t.Fatalf("esperava só Maria entre os ativos, veio %+v", ativos)
	}

	inativos, _ := c.service.colaboradores(context.Background(), "false")
	if len(inativos) != 1 || inativos[0].Nome != "João" {
		t.Fatalf("esperava só João entre os inativos, veio %+v", inativos)
	}
}
