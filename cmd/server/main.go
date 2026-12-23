package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/manoelmarquesfor/flowtime/internal/auth"
	"github.com/manoelmarquesfor/flowtime/internal/colaborador"
	"github.com/manoelmarquesfor/flowtime/internal/config"
	"github.com/manoelmarquesfor/flowtime/internal/database"
	"github.com/manoelmarquesfor/flowtime/internal/feriado"
	"github.com/manoelmarquesfor/flowtime/internal/helpauth"
	"github.com/manoelmarquesfor/flowtime/internal/middleware"
	"github.com/manoelmarquesfor/flowtime/internal/ponto"
	"github.com/manoelmarquesfor/flowtime/internal/relatorio"
	"github.com/manoelmarquesfor/flowtime/internal/usuario"
	"github.com/manoelmarquesfor/flowtime/web"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
)

const (
	HEADERTIMEOUT time.Duration = 10 * time.Second

	timeoutHealthcheck = 3 * time.Second
)

func main() {
	// A imagem distroless não tem shell nem wget: o Compose chama o próprio binário.
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}

	log.Println("Iniciando o servidor...")

	config, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	srv, database := setupServer(config)
	defer database.Close()

	go func() {
		log.Printf("Server is running on port %d \n", config.Server.Port)

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err.Error())
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(config.Server.ShutdownTimeout)*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Print(err.Error())

		return
	}

	log.Println("server exiting")
}

func setupServer(config *config.Config) (*http.Server, *sqlx.DB) {
	database, err := database.Setup(config)
	if err != nil {
		log.Fatal(err)
	}

	helpauthRepository := helpauth.NewRepository(database)
	validateSessaoMiddleware := middleware.NewValidateSessaoMiddleware(helpauthRepository, config.Sessao.Duracao())

	pontoBroker := ponto.NewBroker()

	router := chi.NewRouter()
	middleware.Setup(router)
	web.Setup(router)

	router.Route("/api", func(api chi.Router) {
		setupHealthCheckRouter(api, database)
		setupRouterAuth(api, database, validateSessaoMiddleware, config)
		setupRouterUsuario(api, database, validateSessaoMiddleware)
		setupRouterFeriado(api, database, validateSessaoMiddleware)
		setupRouterColaborador(api, database, validateSessaoMiddleware)
		setupRouterPonto(api, database, pontoBroker, config.Ponto)
		setupRouterRelatorio(api, database, validateSessaoMiddleware, config.Ponto)
	})
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", config.Server.Port),
		Handler:           router,
		ReadHeaderTimeout: HEADERTIMEOUT,
		WriteTimeout:      HEADERTIMEOUT,
	}
	srv.RegisterOnShutdown(pontoBroker.Encerrar)

	return srv, database
}

func setupRouterAuth(
	router chi.Router,
	database *sqlx.DB,
	validateSessaoMiddleware *middleware.ValidateSessaoMiddleware,
	config *config.Config,
) {
	authRepository := auth.NewRepository(database)
	authService := auth.NewService(authRepository)
	authHandler := auth.NewHandler(authService, config.Sessao, auth.LimiteLogin{
		PorEmail: config.Server.LoginTentativasPorMinutoEmail,
		PorIP:    config.Server.LoginTentativasPorMinutoIP,
	})

	authHandler.RegisterRoutes(router, validateSessaoMiddleware)
}

func setupRouterUsuario(
	router chi.Router,
	database *sqlx.DB,
	validateSessaoMiddleware *middleware.ValidateSessaoMiddleware,
) {
	usuarioRepository := usuario.NewRepository(database)
	usuarioService := usuario.NewService(usuarioRepository)
	usuarioHandler := usuario.NewHandler(usuarioService)

	usuarioHandler.RegisterRoutes(router, validateSessaoMiddleware)
}

func setupRouterFeriado(
	router chi.Router,
	database *sqlx.DB,
	validateSessaoMiddleware *middleware.ValidateSessaoMiddleware,
) {
	feriadoRepository := feriado.NewRepository(database)
	feriadoService := feriado.NewService(feriadoRepository)
	feriadoHandler := feriado.NewHandler(feriadoService)

	feriadoHandler.RegisterRoutes(router, validateSessaoMiddleware)
}

func setupRouterColaborador(
	router chi.Router,
	database *sqlx.DB,
	validateSessaoMiddleware *middleware.ValidateSessaoMiddleware,
) {
	colaboradorRepository := colaborador.NewRepository(database)
	colaboradorService := colaborador.NewService(colaboradorRepository)
	colaboradorHandler := colaborador.NewHandler(colaboradorService)

	colaboradorHandler.RegisterRoutes(router, validateSessaoMiddleware)
}

func setupRouterPonto(router chi.Router, database *sqlx.DB, broker *ponto.Broker, configPonto config.Ponto) {
	pontoRepository := ponto.NewRepository(database)
	pontoService := ponto.NewService(pontoRepository, configPonto)
	pontoHandler := ponto.NewHandler(pontoService, broker)

	pontoHandler.RegisterRoutes(router, configPonto.Aparelhos)
}

func setupRouterRelatorio(
	router chi.Router,
	database *sqlx.DB,
	validateSessaoMiddleware *middleware.ValidateSessaoMiddleware,
	configPonto config.Ponto,
) {
	relatorioRepository := relatorio.NewRepository(database)
	relatorioService := relatorio.NewService(relatorioRepository, configPonto)
	relatorioHandler := relatorio.NewHandler(relatorioService)

	relatorioHandler.RegisterRoutes(router, validateSessaoMiddleware)
}

func setupHealthCheckRouter(router chi.Router, database *sqlx.DB) {
	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeoutHealthcheck)
		defer cancel()

		if err := database.PingContext(ctx); err != nil {
			log.Printf("healthcheck: banco indisponível: %v", err)
			w.WriteHeader(http.StatusServiceUnavailable)

			return
		}

		w.WriteHeader(http.StatusOK)
	})
}

// healthcheck devolve o código de saída esperado pelo Docker: 0 saudável, 1 com problema.
func healthcheck() int {
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeoutHealthcheck)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/api/health", cfg.Server.Port), nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "healthcheck: status %d\n", resp.StatusCode)

		return 1
	}

	return 0
}
