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

	"github.com/emount4/typing-generator/internal/config"
	"github.com/emount4/typing-generator/internal/corpus"
	"github.com/emount4/typing-generator/internal/exercise"
	"github.com/emount4/typing-generator/internal/transport"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	for _, lang := range []string{"ru", "en"} {
		if _, err := corpus.Load(lang); err != nil {
			log.Fatal(err)
		}
	}
	server := &http.Server{Addr: ":" + cfg.Port,
		Handler:           transport.NewHandler(cfg.InternalToken, cfg.GenerationTimeout, cfg.MaxConcurrent, exercise.Generate),
		ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 3 * time.Second, WriteTimeout: 3 * time.Second, IdleTimeout: 30 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	failures := make(chan error, 1)
	go func() { failures <- server.ListenAndServe() }()
	log.Printf("typing-generator слушает порт %s, версия %s", cfg.Port, exercise.Version)
	select {
	case err := <-failures:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			log.Fatal(err)
		}
	}
}
