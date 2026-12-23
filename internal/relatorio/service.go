package relatorio

import (
	"context"
	"fmt"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/manoelmarquesfor/flowtime/internal/config"
	"github.com/manoelmarquesfor/flowtime/internal/constantes"
	"github.com/manoelmarquesfor/flowtime/internal/errs"
	"github.com/manoelmarquesfor/flowtime/internal/helpauth"

	"github.com/google/uuid"
)

const tamanhoMaximoObservacao = 500

type Service struct {
	repository *Repository
	local      *time.Location
	jornada    config.Jornada
	agora      func() time.Time
}

func NewService(repository *Repository, configPonto config.Ponto) *Service {
	return &Service{
		repository: repository,
		local:      configPonto.Local,
		jornada:    configPonto.Jornada,
		agora:      time.Now,
	}
}

// colaboradores alimenta o filtro da tela. Devolve só id e nome, para o USER, que não tem acesso
// à área de colaboradores, poder consultar o relatório.
func (s *Service) colaboradores(ctx context.Context, ativo string) ([]ColaboradorResumo, error) {
	ativoBool, err := lerAtivo(ativo)
	if err != nil {
		return nil, err
	}

	return s.repository.ColaboradoresResumo(ctx, ativoBool)
}

func (s *Service) periodo(ctx context.Context, inicio, fim, idColaborador, ativo string) ([]Registro, error) {
	p, err := s.montarPeriodo(ctx, inicio, fim, idColaborador, ativo)

	return p.registros, err
}

// periodoMontado guarda, além das linhas, o que a planilha precisa e a tela não: setor e nome dos feriados.
type periodoMontado struct {
	registros     []Registro
	colaboradores []ColaboradorRelatorio
	feriados      map[string]string
}

func (s *Service) montarPeriodo(ctx context.Context, inicio, fim, idColaborador, ativo string) (periodoMontado, error) {
	dataInicio, dataFim, err := validarPeriodo(inicio, fim)
	if err != nil {
		return periodoMontado{}, err
	}

	colaboradores, err := s.colaboradoresDoFiltro(ctx, idColaborador, ativo)
	if err != nil {
		return periodoMontado{}, err
	}

	de, ate := dataInicio.Format(formatoDataBanco), dataFim.Format(formatoDataBanco)

	batidas, err := s.repository.Batidas(ctx, de, ate)
	if err != nil {
		return periodoMontado{}, err
	}

	ajustes, err := s.repository.DiasAjustados(ctx, de, ate)
	if err != nil {
		return periodoMontado{}, err
	}

	feriados, err := s.repository.Feriados(ctx, de, ate)
	if err != nil {
		return periodoMontado{}, err
	}

	registros, err := s.montarRegistros(colaboradores, diasDoPeriodo(dataInicio, dataFim), batidas, ajustes, feriados)
	if err != nil {
		return periodoMontado{}, err
	}

	return periodoMontado{registros: registros, colaboradores: colaboradores, feriados: feriados}, nil
}

func (s *Service) montarRegistros(
	colaboradores []ColaboradorRelatorio,
	dias []string,
	batidas []BatidaRelatorio,
	ajustes []DiaAjustado,
	feriados map[string]string,
) ([]Registro, error) {
	type chave struct {
		colaborador uuid.UUID
		data        string
	}

	horarios := map[chave][]time.Time{}

	for _, b := range batidas {
		hora, err := time.Parse(time.RFC3339, b.DataHora)
		if err != nil {
			return nil, errs.NewInternalError("Batida gravada com horário inválido: " + b.DataHora)
		}

		k := chave{b.ColaboradorID, b.Data}
		horarios[k] = append(horarios[k], hora.In(s.local))
	}

	hoje := s.agora().In(s.local).Format(formatoDataBanco)

	ajustados := map[chave]DiaAjustado{}
	for _, a := range ajustes {
		ajustados[chave{a.ColaboradorID, a.Data}] = a
	}

	registros := []Registro{}

	for _, c := range colaboradores {
		for _, dia := range dias {
			// Dias antes do cadastro do colaborador não entram no relatório.
			if dia < c.DtCriacao {
				continue
			}

			r := Registro{
				Colaborador: ColaboradorResumo{ID: c.ID, Nome: c.Nome},
				Data:        dia,
				DiaSemana:   diaDaSemana(dia),
			}

			k := chave{c.ID, dia}
			if a, ok := ajustados[k]; ok {
				r.Status = textoOuNulo(a.Status)
				r.Observacao = textoOuNulo(a.Observacao)
				r.Responsavel = a.responsavel()
				r.Alterado = a.Alterado
			}

			campos := r.horarios()
			for i, hora := range horarios[k] {
				if i < len(campos) {
					texto := hora.Format(formatoHora)
					*campos[i] = &texto
				}
			}

			r.aplicarHoras(calcularHoras(s.jornada, diaParaCalculo{
				Data:      dia,
				Hoje:      hoje,
				DiaSemana: diaDaSemanaTime(dia),
				Batidas:   horarios[k],
				Feriado:   ehFeriado(feriados, dia),
				Status:    r.Status,
			}))

			registros = append(registros, r)
		}
	}

	return registros, nil
}

func (s *Service) ajustarDia(
	ctx context.Context,
	usuarioAutenticado helpauth.UsuarioAutenticado,
	idColaborador, data string,
	request AjusteRequest,
) (AjusteResponse, error) {
	if !helpauth.PerfilIsAdmin(usuarioAutenticado) {
		return AjusteResponse{}, errs.NewForbiddenError()
	}

	colaboradorID, err := uuid.Parse(idColaborador)
	if err != nil {
		return AjusteResponse{}, errs.NewValidationError("ID inválido")
	}

	if _, err := time.Parse(formatoDataBanco, data); err != nil {
		return AjusteResponse{}, errs.NewValidationError("Data deve estar no formato AAAA-MM-DD")
	}

	request = request.normalizar()

	if request.Status != nil && !statusValidos[*request.Status] {
		return AjusteResponse{}, errs.NewValidationError("Status inválido: " + *request.Status)
	}

	if request.Observacao != nil && utf8.RuneCountInString(*request.Observacao) > tamanhoMaximoObservacao {
		return AjusteResponse{}, errs.NewValidationError(fmt.Sprintf("Observação deve ter no máximo %d caracteres", tamanhoMaximoObservacao))
	}

	colaborador, err := s.repository.Colaborador(ctx, colaboradorID)
	if err != nil {
		return AjusteResponse{}, err
	}

	// O relatório não lista dias antes do cadastro: um ajuste neles ficaria invisível.
	if data < colaborador.DtCriacao {
		return AjusteResponse{}, errs.NewValidationError("Data anterior ao cadastro do colaborador")
	}

	// Com _txlock=immediate, dois ajustes simultâneos do mesmo dia ficam em fila: o segundo já vê o responsável.
	tx, err := s.repository.IniciarTransacao(ctx)
	if err != nil {
		return AjusteResponse{}, err
	}
	defer tx.Rollback() //nolint:errcheck // sem efeito depois do Commit

	atual, existe, err := s.repository.DiaAjustado(ctx, tx, colaboradorID, data)
	if err != nil {
		return AjusteResponse{}, err
	}

	resposta := AjusteResponse{
		ColaboradorID: colaboradorID,
		Data:          data,
		Status:        request.Status,
		Observacao:    request.Observacao,
	}

	if !existe && request.Status == nil && request.Observacao == nil {
		return resposta, nil
	}

	ajuste := ajusteDia{
		ColaboradorID:  colaboradorID,
		Data:           data,
		UsuarioID:      usuarioAutenticado.ID,
		Acao:           AcaoAjuste,
		StatusNovo:     request.Status,
		ObservacaoNovo: request.Observacao,
		DtAlteracao:    s.agora().In(s.local).Format(time.RFC3339),
	}

	resposta.Responsavel = &UsuarioResumo{ID: usuarioAutenticado.ID, Nome: usuarioAutenticado.Nome, Ativo: true}

	if existe {
		if !podeAlterarDia(atual, usuarioAutenticado) {
			return AjusteResponse{}, errs.NewEntidadeError(
				fmt.Sprintf("Dia preenchido por %s: somente esse usuário pode alterar", atual.ResponsavelNome))
		}

		// O responsável não muda quando o master altera o dia de um usuário inativo.
		resposta.Responsavel = atual.responsavel()
		resposta.Alterado = atual.Alterado

		ajuste.StatusAnterior = textoOuNulo(atual.Status)
		ajuste.ObservacaoAnterior = textoOuNulo(atual.Observacao)

		if mesmoTexto(ajuste.StatusAnterior, ajuste.StatusNovo) && mesmoTexto(ajuste.ObservacaoAnterior, ajuste.ObservacaoNovo) {
			return resposta, nil
		}
	}

	if err := s.repository.SalvarDia(ctx, tx, ajuste); err != nil {
		return AjusteResponse{}, err
	}

	if err := s.repository.RegistrarAjuste(ctx, tx, ajuste); err != nil {
		return AjusteResponse{}, err
	}

	resposta.Alterado = existe

	if err := tx.Commit(); err != nil {
		return AjusteResponse{}, errs.NewRepositoryError("Erro ao confirmar o ajuste do dia: " + err.Error())
	}

	return resposta, nil
}

// podeAlterarDia: só o responsável altera o dia. A exceção é o master, quando o responsável está inativo,
// para o dia não ficar travado sem ninguém que possa corrigi-lo.
func podeAlterarDia(dia DiaAjustado, usuario helpauth.UsuarioAutenticado) bool {
	if dia.UsuarioID == usuario.ID {
		return true
	}

	return usuario.Perfil == constantes.PerfilMaster && !dia.ResponsavelAtivo
}

func (s *Service) gerarPreenchimento(
	ctx context.Context,
	usuarioAutenticado helpauth.UsuarioAutenticado,
	inicio, fim, idColaborador string,
) (PreenchimentoResponse, error) {
	if !helpauth.PerfilIsAdmin(usuarioAutenticado) {
		return PreenchimentoResponse{}, errs.NewForbiddenError()
	}

	dataInicio, dataFim, err := validarPeriodo(inicio, fim)
	if err != nil {
		return PreenchimentoResponse{}, err
	}

	// Só colaboradores ativos: de um inativo não se sabe a partir de quando deixou de trabalhar.
	colaboradores, err := s.colaboradoresDoFiltro(ctx, idColaborador, "true")
	if err != nil {
		return PreenchimentoResponse{}, err
	}

	if len(colaboradores) == 1 && !colaboradores[0].Ativo {
		return PreenchimentoResponse{}, errs.NewValidationError("Colaborador inativo")
	}

	de, ate := dataInicio.Format(formatoDataBanco), dataFim.Format(formatoDataBanco)

	batidas, err := s.repository.Batidas(ctx, de, ate)
	if err != nil {
		return PreenchimentoResponse{}, err
	}

	feriados, err := s.repository.Feriados(ctx, de, ate)
	if err != nil {
		return PreenchimentoResponse{}, err
	}

	comBatida := map[string]bool{}
	for _, b := range batidas {
		comBatida[b.ColaboradorID.String()+b.Data] = true
	}

	agora := s.agora().In(s.local)
	hoje := agora.Format(formatoDataBanco)

	var dias []ajusteDia

	for _, c := range colaboradores {
		for _, dia := range diasDoPeriodo(dataInicio, dataFim) {
			if dia < c.DtCriacao || comBatida[c.ID.String()+dia] {
				continue
			}

			status, ok := statusPreenchimento(dia, hoje, ehFeriado(feriados, dia))
			if !ok {
				continue
			}

			dias = append(dias, ajusteDia{
				ColaboradorID: c.ID,
				Data:          dia,
				UsuarioID:     usuarioAutenticado.ID,
				Acao:          AcaoPreenchimento,
				StatusNovo:    &status,
				DtAlteracao:   agora.Format(time.RFC3339),
			})
		}
	}

	gravados, err := s.repository.Preencher(ctx, dias)
	if err != nil {
		return PreenchimentoResponse{}, err
	}

	return PreenchimentoResponse{
		Detail:      fmt.Sprintf("%d dia(s) preenchido(s)", gravados),
		Preenchidos: gravados,
	}, nil
}

// colaboradoresDoFiltro devolve um colaborador, quando o id é informado, ou todos com a situação pedida.
func (s *Service) colaboradoresDoFiltro(ctx context.Context, idColaborador, ativo string) ([]ColaboradorRelatorio, error) {
	if idColaborador != "" {
		colaboradorID, err := uuid.Parse(idColaborador)
		if err != nil {
			return nil, errs.NewValidationError("ID inválido")
		}

		colaborador, err := s.repository.Colaborador(ctx, colaboradorID)
		if err != nil {
			return nil, err
		}

		return []ColaboradorRelatorio{colaborador}, nil
	}

	ativoBool, err := lerAtivo(ativo)
	if err != nil {
		return nil, err
	}

	return s.repository.Colaboradores(ctx, ativoBool)
}

func ehFeriado(feriados map[string]string, data string) bool {
	_, ok := feriados[data]

	return ok
}

func lerAtivo(ativo string) (bool, error) {
	if ativo == "" {
		return true, nil
	}

	valor, err := strconv.ParseBool(ativo)
	if err != nil {
		return false, errs.NewValidationError("Parâmetro 'ativo' deve ser true ou false")
	}

	return valor, nil
}
