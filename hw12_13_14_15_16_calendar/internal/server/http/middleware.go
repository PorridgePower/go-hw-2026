package internalhttp

import (
	"net/http"
	"time"
)

type customWriter struct {
	http.ResponseWriter
	status int
}

func (w *customWriter) WriteHeader(statusCode int) {
	w.status = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

func loggingMiddleware(next http.Handler, log Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		writer := customWriter{
			status:         200,
			ResponseWriter: w,
		}
		next.ServeHTTP(&writer, r)
		diration := float64(time.Since(start)) / float64(time.Millisecond)
		ctx := r.Context()
		log.Info(ctx, "request completed",
			"IP", r.RemoteAddr,
			"method", r.Method,
			"status", writer.status,
			"path", r.URL.Path,
			"duration_ms", diration,
			"client", r.UserAgent(),
		)

	})
}
