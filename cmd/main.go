package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	consts "github.com/thapasubham/reverse-proxy/cmd/conts"
	"github.com/thapasubham/reverse-proxy/cmd/middleware"
)

func main() {
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, syscall.SIGTERM)

	proxy := middleware.Proxy(consts.ServerAURL)
	proxy2 := middleware.Proxy(consts.ServerBURL)
	mux := http.NewServeMux()

	mux.Handle("/", proxy)
	mux.Handle("/api/", proxy2)
	loggingMiddleware := middleware.LoggingMiddleware(mux)
	server := &http.Server{
		Addr:    ":8080",
		Handler: loggingMiddleware,
	}

	go func() {
		fmt.Println("Proxy running at localhost:8080")

		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-signalChan
	log.Println("Shutting down proxy...")
	close(signalChan)
	os.Exit(0)
}
