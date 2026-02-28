package main

import (
	"log"
	"net/http"

	"codereview/internal/gateway"
	"codereview/pkg/config"
)

func main() {
	cfg := config.Load()

	wsHub := gateway.NewWSHub()

	handlers, err := gateway.NewHandlers(cfg.UserSvcAddr, cfg.ReviewSvcAddr, cfg.NotifSvcAddr, wsHub)
	if err != nil {
		log.Fatalf("Failed to create handlers: %v", err)
	}
	defer handlers.Close()

	router := gateway.NewRouter(handlers, cfg.JWTSecret)

	log.Printf("API Gateway started on :%s", cfg.GatewayPort)
	if err := http.ListenAndServe(":"+cfg.GatewayPort, router); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
