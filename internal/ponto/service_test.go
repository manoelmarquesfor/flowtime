package ponto

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/manoelmarquesfor/flowtime/internal/config"
	"github.com/manoelmarquesfor/flowtime/internal/database"
	"github.com/manoelmarquesfor/flowtime/internal/errs"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

const (
	tagTeste      = "TAG01"
	aparelhoTeste = "Entrada"

	// Com poucas goroutines elas terminam antes de se sobrepor e o teste não pega a disputa pelo banco.
	batidasSimultaneas = 60
)

func novoBancoTeste(t *testing.T) *sqlx.DB {
	t.Helper()

	// Arquivo em vez de :memory:, porque cada conexão do pool teria um banco em memória próprio.
	db, err := database.Conect(filepath.Join(t.TempDir(), "ponto.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { db.Close() })

	if err := database.Migrate(db.DB); err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(t.Context(), `INSERT INTO colaboradores (id, tag_id, nome, setor, ativo, foto) VALUES (?, ?, 'Maria', 'TI', 1, ?)`,
		uuid.New(), tagTeste, []byte{0xff, 0xd8, 0xff})
	if err != nil {
		t.Fatal(err)
	}

	return db
}

func novoServiceTeste(t *testing.T, db *sqlx.DB, agora func() time.Time) *Service {
	t.Helper()

	local, err := time.LoadLocation("America/Fortaleza")
	if err != nil {
		t.Fatal(err)
	}

	service := NewService(NewRepository(db), config.Ponto{
		Local:                  local,
		IntervaloMinimoMinutos: 1,
		MaxBatidasDia:          6,
	})
	service.agora = agora

	return service
}

func registrarAoMesmoTempo(service *Service, n int) (sucessos []Batida, falhas []error) {
	var (
		mu      sync.Mutex
		wg      sync.WaitGroup
		largada = make(chan struct{})
	)

	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()

			<-largada

			batida, err := service.RegistrarPorTag(context.Background(), tagTeste, aparelhoTeste)

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				falhas = append(falhas, err)
			} else {
				sucessos = append(sucessos, batida)
			}
		}()
	}

	close(largada)
	wg.Wait()

	return sucessos, falhas
}

func TestRegistrarSimultaneoNoMesmoInstanteGravaUmaBatida(t *testing.T) {
	agora := time.Date(2026, 12, 22, 8, 0, 0, 0, time.UTC)
	db := novoBancoTeste(t)
	service := novoServiceTeste(t, db, func() time.Time { return agora })

	sucessos, falhas := registrarAoMesmoTempo(service, batidasSimultaneas)

	if len(sucessos) != 1 || len(falhas) != batidasSimultaneas-1 {
		t.Fatalf("esperava 1 sucesso e %d falhas, veio %d e %d: %v", batidasSimultaneas-1, len(sucessos), len(falhas), falhas)
	}

	for _, err := range falhas {
		if err.Error() != "Aguarde 1 minuto(s) entre as batidas" {
			t.Fatalf("falha deveria ser do intervalo mínimo, veio %v", err)
		}
	}
}

func TestRegistrarSimultaneoRespeitaLimiteEOrdem(t *testing.T) {
	// Cada leitura do relógio avança 1 minuto, então só o limite do dia recusa.
	var minutos atomic.Int64

	inicio := time.Date(2026, 12, 22, 11, 0, 0, 0, time.UTC)
	db := novoBancoTeste(t)
	service := novoServiceTeste(t, db, func() time.Time {
		return inicio.Add(time.Duration(minutos.Add(1)) * time.Minute)
	})

	sucessos, falhas := registrarAoMesmoTempo(service, batidasSimultaneas)

	if len(sucessos) != 6 || len(falhas) != batidasSimultaneas-6 {
		t.Fatalf("esperava 6 sucessos e %d falhas, veio %d e %d: %v", batidasSimultaneas-6, len(sucessos), len(falhas), falhas)
	}

	for _, err := range falhas {
		if err.Error() != "Limite de 6 batidas no dia atingido" {
			t.Fatalf("falha deveria ser do limite do dia, veio %v", err)
		}
	}

	var gravadas int
	if err := db.Get(&gravadas, `SELECT COUNT(*) FROM batida`); err != nil {
		t.Fatal(err)
	}

	if gravadas != 6 {
		t.Fatalf("esperava 6 batidas gravadas, veio %d", gravadas)
	}

	// Em ordem de horário, os tipos precisam alternar: nenhuma posição foi repetida.
	entradas, saidas := 0, 0

	for _, b := range sucessos {
		if b.Tipo == "entrada" {
			entradas++
		} else {
			saidas++
		}
	}

	if entradas != 3 || saidas != 3 {
		t.Fatalf("esperava 3 entradas e 3 saídas, veio %d e %d", entradas, saidas)
	}
}

func TestRegistrarUsaFusoDoConfigEGravaAparelho(t *testing.T) {
	// 01:30 UTC do dia 23 ainda é dia 22 em Fortaleza (UTC-3).
	agora := time.Date(2026, 12, 23, 1, 30, 0, 0, time.UTC)
	db := novoBancoTeste(t)
	service := novoServiceTeste(t, db, func() time.Time { return agora })

	batida, err := service.RegistrarPorTag(context.Background(), tagTeste, aparelhoTeste)
	if err != nil {
		t.Fatal(err)
	}

	var data, dataHora, aparelho string
	if err := db.QueryRowContext(t.Context(), `SELECT data, data_hora, aparelho FROM batida`).Scan(&data, &dataHora, &aparelho); err != nil {
		t.Fatal(err)
	}

	if data != "2026-12-22" || dataHora != "2026-12-22T22:30:00-03:00" || aparelho != aparelhoTeste {
		t.Fatalf("gravado data=%s data_hora=%s aparelho=%s", data, dataHora, aparelho)
	}

	registrada := batida.toRegistrada()
	if registrada.DataHora != "22/12/2026 22:30:00" || registrada.Tipo != "entrada" || registrada.Nome != "Maria" {
		t.Fatalf("batida registrada inesperada: %+v", registrada)
	}

	if registrada.Imagem != "data:image/jpeg;base64,/9j/" {
		t.Fatalf("imagem deveria ser a foto em base64, veio %q", registrada.Imagem)
	}
}

func TestRegistrarRecusaTagInexistenteEColaboradorInativo(t *testing.T) {
	db := novoBancoTeste(t)
	service := novoServiceTeste(t, db, time.Now)

	var errNaoEncontrado *errs.NotFoundError
	if _, err := service.RegistrarPorTag(context.Background(), "NAOEXISTE", aparelhoTeste); !errors.As(err, &errNaoEncontrado) {
		t.Fatalf("tag inexistente: esperava NotFound, veio %v", err)
	}

	if _, err := db.ExecContext(t.Context(), `UPDATE colaboradores SET ativo = 0`); err != nil {
		t.Fatal(err)
	}

	var errValidacao *errs.ValidationError

	_, err := service.RegistrarPorTag(context.Background(), tagTeste, aparelhoTeste)
	if !errors.As(err, &errValidacao) || err.Error() != "Colaborador inativo" {
		t.Fatalf("colaborador inativo: veio %v", err)
	}

	var n int
	if err := db.Get(&n, `SELECT COUNT(*) FROM batida`); err != nil {
		t.Fatal(err)
	}

	if n != 0 {
		t.Fatalf("nenhuma batida deveria ser gravada, veio %d", n)
	}
}

func TestRegistrarSemFotoUsaImagemPadrao(t *testing.T) {
	db := novoBancoTeste(t)
	if _, err := db.ExecContext(t.Context(), `UPDATE colaboradores SET foto = NULL`); err != nil {
		t.Fatal(err)
	}

	service := novoServiceTeste(t, db, time.Now)

	batida, err := service.RegistrarPorTag(context.Background(), tagTeste, aparelhoTeste)
	if err != nil {
		t.Fatal(err)
	}

	if img := batida.toRegistrada().Imagem; img != imagemPadrao {
		t.Fatalf("esperava a imagem padrão, veio %q", img)
	}
}
