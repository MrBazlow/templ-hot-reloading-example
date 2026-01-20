package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MrBazlow/templ-hot-reloading-example/internal/pages"
	"github.com/MrBazlow/templ-hot-reloading-example/internal/web"
	"github.com/a-h/templ"
)

const (
	shutdownString         string = "Shutdown signal received, shutting down server, press Ctrl+C again to force"
	shutdownForcedString   string = "Server forced to shutdown with error"
	shutdownStoppingString string = "Server stopping..."
	errorString            string = "error"
)

func handleShutdown(server *http.Server, ctx context.Context, shutdown chan bool) {
	notifyContext, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)

	defer stop()

	<-notifyContext.Done()

	slog.Info(shutdownString)

	stop()

	timeoutContext, cancel := context.WithTimeout(ctx, 5*time.Second)

	defer cancel()

	if err := server.Shutdown(timeoutContext); err != nil {
		slog.Error(shutdownForcedString, errorString, err)
	}

	slog.Info(shutdownStoppingString)

	shutdown <- true
}

func main() {
	ctx := context.Background()
	shutdown := make(chan bool, 1)
	server := http.Server{
		Addr:         fmt.Sprintf(":%d", 8080),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	go handleShutdown(&server, ctx, shutdown)

	mux := http.NewServeMux()

	resolver := web.ViteResolver{
		Dev: os.Getenv("ENVIRONMENT") != "production",
	}

	err := resolver.Setup()

	if err != nil {
		slog.Error("Failed to load Vite manifest", "error", err)
		panic(err)
	}

	mux.Handle("GET /", templ.Handler(pages.Page(&resolver)))
	mux.Handle("GET /dist/", http.FileServer(http.FS(web.FS)))

	server.Handler = http.NewCrossOriginProtection().Handler(mux)

	if err := server.ListenAndServe(); err != nil {
		slog.Error("Server stopped with error", "error", err)
		panic(err)
	}

	<-shutdown
}
