package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"blog-rest-api/internal/handler"
	"blog-rest-api/internal/logger"
	"blog-rest-api/internal/model"
	"blog-rest-api/internal/storage"
	"blog-rest-api/pkg/auth"
)

const tokenLifetimeHours = 24

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := model.LoadConfig()
	if err != nil {
		return err
	}
	store, err := storage.Open(cfg.DataDir)
	if err != nil {
		return err
	}
	tokens := auth.NewJWTManager(cfg.JWTSecret, tokenLifetimeHours)

	events, err := logger.NewEventLogger(cfg.LogFile)
	if err != nil {
		return err
	}
	events.Start()
	defer events.Stop()

	server := &http.Server{
		Addr:              cfg.Address,
		Handler:           handler.NewRouter(store, tokens, events),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverErr := make(chan error, 1)
	go func() {
		log.Printf("Сервер слушает %s", server.Addr)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		log.Print("Завершение работы сервера")
	}

	// Даем обработчикам завершить запросы до закрытия канала событий
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		server.Close()
		return err
	}
	return nil
}
