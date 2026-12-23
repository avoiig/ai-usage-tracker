package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ai-usage-tracker/api/internal/config"
	"ai-usage-tracker/api/internal/handler"
	"ai-usage-tracker/api/internal/repository"
	"ai-usage-tracker/api/internal/service"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("API encerrada com erro", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg := config.Load()

	repo, err := repository.NewDynamoDB(context.Background(), cfg)
	if err != nil {
		return err
	}
	svc := service.New(repo, time.Now)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler.New(svc, log),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Info("API no ar", "port", cfg.Port, "table", cfg.TableName, "dynamodb", cfg.DynamoDBEndpoint)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Info("encerrando API com graceful shutdown")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return err
		}
		return <-errCh
	}
}
