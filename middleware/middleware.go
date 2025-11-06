package middleware

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

const AUTH_KEY = "api-key-12345"

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		logFile, err := os.OpenFile("api.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			log.Printf("Error opening log file: %v", err)
		} else {
			defer logFile.Close()
			logEntry := fmt.Sprintf("[%s] %s %s\n",
				start.Format("2006-01-02 15:04:05"),
				r.Method,
				r.URL.Path)
			logFile.WriteString(logEntry)
		}

		fmt.Printf("[%s] %s %s\n",
			start.Format("15:04:05"),
			r.Method,
			r.URL.Path)

		next.ServeHTTP(w, r)
	})
}

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-API-Key")

		if apiKey != AUTH_KEY {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "Unauthorized: invalid or missing API key"}`))
			return
		}

		next.ServeHTTP(w, r)
	})
}

func ChainMiddleware(middlewares ...func(http.Handler) http.Handler) func(http.Handler) http.Handler {
	return func(final http.Handler) http.Handler {
		for i := len(middlewares) - 1; i >= 0; i-- {
			final = middlewares[i](final)
		}
		return final
	}
}