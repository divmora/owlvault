package main

import (
	"log"

	"github.com/divmora/owlvault/config"
	"github.com/divmora/owlvault/routes"
)

func main() {
	// Read configurations
	cfg, err := config.ReadConfig()
	if err != nil {
		log.Fatalf("Failed to read configuration: %v", err)
	}

	r := routes.GinEngine(cfg)

	// Start HTTP server
	addr := cfg.Server.Addr
	log.Printf("Server listening on addr %s", addr)
	err = r.Run(addr)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

}
