package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"subscribe-service/internal/config"
	"subscribe-service/internal/handler"
	"subscribe-service/internal/repository/postgres"
	"subscribe-service/internal/service"
	"subscribe-service/pkg/system"
	"syscall"
	"time"

	"github.com/rs/zerolog/log"
)

// @title           Subscription Service API
// @version         1.0
// @description     REST API для управления подписками пользователей: CRUD и расчёт суммарной стоимости за период.
// @description     Даты подписок (start_date, end_date, from, to) передаются в формате MM-YYYY.
// @BasePath        /
// @accept          json
// @produce         json
func main() {
	ctx := context.Background()
	if err := system.EnsureEnvLoaded(); err != nil {
		log.Fatal().Err(err).Msg("Failed to load environment variables")
	}

	appConfig, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	pool, err := postgres.NewPool(ctx, appConfig.DB)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create database pool")
	}
	defer pool.Close()
	repo := postgres.NewRepo(pool)
	svc := service.NewSubscriptionService(repo)
	h := handler.NewSubscriptionHandler(svc)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", appConfig.HTTP.Port),
		Handler:           handler.NewRouter(h),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// ловим остановку сервера по сигналу ОС
	shutdownCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	// в горутине, чтобы ждать завершения сервера и не блокировать основной поток
	go func() {
		log.Info().Msgf("Starting server on port %d", appConfig.HTTP.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	<-shutdownCtx.Done()
	log.Info().Msg("Shutting down server...")

	ctxTimeout, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctxTimeout); err != nil {
		log.Error().Err(err).Msg("Server shutdown failed")
	}
	log.Info().Msg("Server exited gracefully")

}
