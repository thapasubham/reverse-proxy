package middleware

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

func Proxy(proxyUrl string) http.Handler {
	target, err := url.Parse(proxyUrl)
	if err != nil {
		log.Fatalf("Failed to parse target URL: %v", err)
	}

	proxy := httputil.NewSingleHostReverseProxy(target)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxy.ServeHTTP(w, r)
	})
}
