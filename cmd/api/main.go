package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"weaversoft/worldbuilder-api/internal/config"
	"weaversoft/worldbuilder-api/internal/http"
	"weaversoft/worldbuilder-api/internal/platform/db"
	"weaversoft/worldbuilder-api/internal/server"
)

func main() {
	cfg := config.Load()

	pool, err := db.Open(context.Background(), cfg.DBDSN)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	// Router has health/ready wired (ready pings DB)
	router := http.NewRouter(pool)

	srv := server.New(cfg.Port, router)
	go func() {
		if err := srv.Start(); err != nil {
			log.Fatalf("server: %v", err)
		}
	}()

	// graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	srv.Stop()
}
