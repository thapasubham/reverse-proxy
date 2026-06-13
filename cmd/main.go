package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	consts "github.com/thapasubham/reverse-proxy/cmd/conts"
	"github.com/thapasubham/reverse-proxy/cmd/middleware"
)

func main() {
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, syscall.SIGTERM)

	var backends []*middleware.Backend
	for _, rawURL := range consts.BackendURLs {
		b, err := middleware.NewBackend(rawURL)
		if err != nil {
			log.Println(err)
			continue
		}
		backends = append(backends, b)
		log.Printf("registered backend: %s", b.URL)
	}

	if len(backends) == 0 {
		log.Fatal("no valid backends configured")
	}

	middleware.InitServerPool(backends)

	healthCtx, stopHealth := context.WithCancel(context.Background())
	defer stopHealth()
	middleware.StartHealthCheck(healthCtx, consts.HealthCheckInterval)

	mux := http.NewServeMux()
	lb := http.HandlerFunc(middleware.LoadBalancer)
	mux.Handle("/", middleware.RateLimit(consts.RateLimitPerSecond, consts.RateLimitBurst)(lb))

	server := &http.Server{
		Addr:    consts.ListenAddr,
		Handler: mux,
	}

	go func() {
		fmt.Printf("Proxy running at http://localhost%s\n", consts.ListenAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-signalChan
	log.Println("shutting down proxy...")
	stopHealth()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}
