package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"udp-recorder/internal/api"
	"udp-recorder/internal/config"
	"udp-recorder/internal/storage"
	"udp-recorder/internal/udp"
)

func main() {
	// Root Logger
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// Load Config
	if err := config.LoadConfig(); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Init Storage
	sm, err := storage.NewStorageManager()
	if err != nil {
		log.Fatalf("Failed to init storage: %v", err)
	}
	defer sm.Close()

	// Start UDP Server
	server := udp.NewUDPServer(sm)
	if err := server.Start(); err != nil {
		log.Fatalf("Failed to start UDP server: %v", err)
	}
	defer server.Stop()

	// Start API Server
	handler := api.NewAPIHandler(sm)
	handler.RegisterRoutes()

	serverAddr := ":8207" // As per user_rule, using 8000 + project prefix if needed
	fmt.Printf("Backend HTTP server starting on %s\n", serverAddr)

	go func() {
		if err := http.ListenAndServe(serverAddr, nil); err != nil {
			log.Printf("HTTP server stopped: %v", err)
		}
	}()

	// Wait for Signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down...")
}
