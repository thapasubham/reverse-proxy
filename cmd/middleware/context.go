package middleware

import "net/http"

type ctxKey int

const (
	Attempts ctxKey = iota
	Retry
)

func getAttemptsFromContext(r *http.Request) int {
	if v, ok := r.Context().Value(Attempts).(int); ok {
		return v
	}
	return 0
}

func getRetryFromContext(r *http.Request) int {
	if v, ok := r.Context().Value(Retry).(int); ok {
		return v
	}
	return 0
}
