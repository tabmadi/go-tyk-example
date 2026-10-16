// Package main is the entry point for the application.
package main

import (
	"log"

	"github.com/tabmadi/go-tyk-example/internal/config"
	"github.com/tabmadi/go-tyk-example/internal/server"
)

func main() {
	cfg := config.Load()

	log.Printf("Starting server on %s", cfg.ListenAddress)

	srv := server.NewServer(cfg)

	err := srv.Start()
	if err != nil {
		panic(err)
	}
}
