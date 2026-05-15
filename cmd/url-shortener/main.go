package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yashlt224/url-shortener/internal/config"
	urlhandler "github.com/yashlt224/url-shortener/internal/http/handlers/url"
	"github.com/yashlt224/url-shortener/internal/storage/mysql"
)

func main() {

	// load config
	cfg := config.MustLoad()

	// connect to database
	store, err := mysql.New(cfg)

	if err != nil {
		log.Fatal("failed to connect to database:", err)
	}
	slog.Info("connected to mysql successfully")

	// setup router
	router := http.NewServeMux()

	router.HandleFunc("POST /shorten", urlhandler.Shorten(store))
	router.HandleFunc("GET /{code}", urlhandler.Redirect(store))
	router.HandleFunc("GET /stats/{code}", urlhandler.Stats(store))

	// setup server
	server := &http.Server{
		Addr:    cfg.HTTPServer.Addr,
		Handler: router,
	}

	// graceful shutdown
	// Create a channel to listen for interrupt or terminate signals from the OS.
	done := make(chan os.Signal, 1)

	// signal.Notify registers the given channel to receive notifications of the specified signals.
	//Notify(channel.,ctrl+c, kill command)
	signal.Notify(done, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("failed to start server:", err)
		}
	}()

	slog.Info("server started", slog.String("address", cfg.HTTPServer.Addr))
	<-done

	slog.Info("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("shutdown error", slog.String("error", err.Error()))
	}

	slog.Info("server stopped")
}
