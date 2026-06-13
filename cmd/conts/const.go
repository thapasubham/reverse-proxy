package consts

import "time"

const ListenAddr = ":42069"

const HealthCheckInterval = 20 * time.Second

const RateLimitPerSecond = 10
const RateLimitBurst = 20

// BackendURLs — run dummies first: go run cmd/dummies/main.go
var BackendURLs = []string{
	"http://localhost:3001",
	"http://localhost:3002",
}
