package main

import (
	"fmt"
	"log"
	"octovpn/internal/config"
	"octovpn/internal/layers/router"
)

func main() {
	cfg, err := config.GetConfig()
	if err != nil {
		log.Fatalf("Failed to get config: %v", err)
	}

	router := router.NewRouter(cfg.Router, nil)

	<-router.Done()
	fmt.Printf("Config: %+v\n", cfg)
}
