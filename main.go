package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"octovpn/internal/config"
	"octovpn/internal/layers/router"
)

func main() {
	cfg, err := config.GetConfig()
	if err != nil {
		log.Fatalf("Failed to get config: %v", err)
	}

	r := router.NewRouter(cfg.Router, nil)
	if r == nil {
		log.Fatal("Failed to create router")
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-r.Done():
	case s := <-sig:
		log.Printf("Received signal %s, shutting down", s)
	}

	r.Close()
	fmt.Printf("Config: %+v\n", cfg)
}
