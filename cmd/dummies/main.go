package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	servers := []struct {
		addr string
		body string
	}{
		{":3001", "Hello from Server A"},
		{":3002", "Hello from Server B"},
	}

	for _, s := range servers {
		body := s.body
		mux := http.NewServeMux()
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			fmt.Fprint(w, body)
		})

		go func(addr, body string, m *http.ServeMux) {
			log.Printf("listening on %s (%q)", addr, body)
			if err := http.ListenAndServe(addr, m); err != nil {
				log.Fatalf("%s: %v", addr, err)
			}
		}(s.addr, s.body, mux)
	}
	log.Println("dummy servers running — Ctrl+C to stop")
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}
