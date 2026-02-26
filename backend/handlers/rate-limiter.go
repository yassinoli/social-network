package handlers

import (
	"net"
	"net/http"
	"strings"
	"time"
)

func (app *App) GetLimiter(ip string) bool {
	limiter, exists := app.Visitors.IPs[ip]
	if !exists {
		limiter = &RateLimiter{
			RequestTimeByNS: []int64{},
		}
		app.Visitors.IPs[ip] = limiter
	} else {
		currentRequest := time.Now().UnixNano()
		if len(limiter.RequestTimeByNS) >= 100 {
			if currentRequest-limiter.RequestTimeByNS[0] < int64(1*time.Second) {
				return false
			} else {
				limiter.RequestTimeByNS = limiter.RequestTimeByNS[1:]
				limiter.RequestTimeByNS = append(limiter.RequestTimeByNS, time.Now().UnixNano())
				return true
			}
		} else {
			limiter.RequestTimeByNS = append(limiter.RequestTimeByNS, time.Now().UnixNano())
			return true
		}
	}
	limiter.RequestTimeByNS = append(limiter.RequestTimeByNS, time.Now().UnixNano())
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
			// handle error message or set a time out
			// ReturnError(w, errors.New("too  many requests"), http.StatusRequestTimeout)
			return
		}
		next.ServeHTTP(w, r)
	})
}
