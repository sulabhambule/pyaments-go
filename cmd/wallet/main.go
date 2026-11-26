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
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	// this is logger using slog package and itt logs in the formatted text of key value and standard output

	// http request router. router incoming request to appropriate handler func
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		logger.Info("health check", "remote", r.RemoteAddr)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}` + "\n"))
	})

	srv := &http.Server{
		Addr:              ":8081",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// signnal.notify gives the context that get canceled when the processes
	// recieves an interrupt, which is CTRL C in a terminal or SIGTERM (in docker & k8s )

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("wallet service listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Info("server failed", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done() // the main goroutine block here until it recieve the channle
	// ctx.Done() returns the closed channel and <- waits to recieve that closed channle due to interrupt
	logger.Info("Shutting down gracefully")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	// this context limit how long the shutdown context allowed to wait
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("SHupdown failed", "err", err)
	}

	logger.Info("Server stopped")
}
