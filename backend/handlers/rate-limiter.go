package handlers

import (
	"net"
	"net/http"
	"strings"
	"time"
)

func (app *App) GetLimiter(ip string) bool {

	app.Mu.RLock()
	limiter, exists := app.Visitors.IPs[ip]
	app.Mu.RUnlock()

	if !exists {
		limiter = &RateLimiter{
			RequestTimeByNS: []int64{},
		}

		app.Mu.Lock()
		app.Visitors.IPs[ip] = limiter
		app.Mu.Unlock()
	}

	limiter.Mu.Lock()
	defer limiter.Mu.Unlock()

	currentRequest := time.Now().UnixNano()

	if len(limiter.RequestTimeByNS) >= 100 {

		if currentRequest-limiter.RequestTimeByNS[0] < int64(time.Second) {
			return false
		}

		limiter.RequestTimeByNS =
			limiter.RequestTimeByNS[1:]
	}

	limiter.RequestTimeByNS =
		append(limiter.RequestTimeByNS, currentRequest)

	return true
}
func (app *App) RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		if strings.Contains(r.URL.Path, "static") || strings.Contains(r.URL.Path, "icons") {
			next.ServeHTTP(w, r)
			return
		}
		limiterState := app.GetLimiter(ip)
		if !limiterState {
			return
		}
		next.ServeHTTP(w, r)
	})
}
