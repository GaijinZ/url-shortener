package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"url-shortener/internal/api/config"
	"url-shortener/internal/api/handler"
	"url-shortener/internal/api/repository"
	"url-shortener/internal/api/router"
	"url-shortener/internal/api/server"
	"url-shortener/pkg/redis"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.LoadFromEnv()
	if err != nil {
		fmt.Printf("configuration error: %v\n", err)
		os.Exit(1)
	}

	redisClient, err := redis.NewRedis(cfg)
	if err != nil {
		fmt.Printf("Failed to create Redis client: %v\n", err)
		os.Exit(1)
	}

	if err := redisClient.Ping(ctx); err != nil {
		fmt.Printf("Failed to ping Redis: %v\n", err)
		os.Exit(1)
	}

	defer func() {
		if err := redisClient.Close(); err != nil {
			fmt.Printf("Failed to close Redis client: %v\n", err)
		}
	}()

	shortenerRepo := repository.NewShortenerRepository(redisClient)
	shortener := handler.NewShortenerHandler(cfg, shortenerRepo)

	r := router.SetupRoutes(shortener)

	srv, err := server.NewServer(
		server.WithRouter(r),
		server.WithHost(cfg.Host),
		server.WithPort(cfg.Port),
	)
	if err != nil {
		fmt.Printf("failed to create server: %v\n", err)
		os.Exit(1)
	}

	go func() {
		if err := srv.Run(); err != nil {
			fmt.Printf("server stopped: %v\n", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		fmt.Printf("failed to shutdown server: %v\n", err)
	}

	fmt.Println("server stopped")
}
