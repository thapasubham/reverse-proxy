package middleware

import (
	"log"
	"net/http"
	"net/http/httputil"
	"sync/atomic"
)

type loadBalancer struct {
	proxies []*httputil.ReverseProxy
	counter uint64
}

func LoadBalancer(urls ...string) http.Handler {
	lb := &loadBalancer{}
	for _, raw := range urls {
		proxy := Proxy(raw)

		lb.proxies = append(lb.proxies, proxy)
	}
	if len(lb.proxies) == 0 {
		log.Fatal("LoadBalancer: no backends")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := uint64(len(lb.proxies))
		i := atomic.AddUint64(&lb.counter, 1) - 1
		lb.proxies[i%n].ServeHTTP(w, r)
	})
}
