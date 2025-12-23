package main

import (
	"log"
	"net/http"

	"github.com/pinting/data-saver-proxy/internal/cert"
	"github.com/pinting/data-saver-proxy/internal/config"
	"github.com/pinting/data-saver-proxy/internal/proxy"
)

func main() {
	config.Load()

	certManager, err := cert.NewManager(config.CACertPath, config.CAKeyPath)

	if err != nil {
		log.Printf("Failed to load certificates: %v", err)

		return
	}

	proxyServer := proxy.NewServer(certManager)

	server := &http.Server{
		Addr:    config.ListenAddr,
		Handler: proxyServer,
	}

	log.Printf("Starting proxy on %s", config.ListenAddr)

	if err := server.ListenAndServe(); err != nil {
		log.Printf("Failed to serve: %v", err)

		return
	}
}
