package handler

import (
	"net/http"
	"time"

	"github.com/rs/zerolog/log"
)

func NewRouter(h *SubscriptionHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /subscriptions", h.create)
	mux.HandleFunc("GET /subscriptions/{id}", h.getByID)
	mux.HandleFunc("PUT /subscriptions/{id}", h.update)
	mux.HandleFunc("DELETE /subscriptions/{id}", h.delete)
	mux.HandleFunc("GET /subscriptions", h.list)
	mux.HandleFunc("GET /subscriptions/calculate-cost", h.calculateCost)

	return withMiddleware(mux)
}

func withMiddleware(next http.Handler) http.Handler {
	return recoverer(logging(requireJSON(next)))
}

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Error().Interface("panic", rec).Msg("recovered panic")
				writeError(w, http.StatusInternalServerError, "internal error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Info().Str("method", r.Method).Str("path", r.URL.Path).
			Dur("took", time.Since(start)).Msg("request")
	})
}

func requireJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch {
			if !hasJSONContentType(r) {
				log.Debug().Str("method", r.Method).Str("path", r.URL.Path).Msg("request with invalid content type")
				writeError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
