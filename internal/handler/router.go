package handler

import (
	"context"
	"net/http"
	"time"

	_ "subscribe-service/docs"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	httpSwagger "github.com/swaggo/http-swagger"
)

const requestIDHeader = "X-Request-ID"

func NewRouter(h *SubscriptionHandler) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)
	mux.HandleFunc("POST /subscriptions", h.create)
	mux.HandleFunc("GET /subscriptions/{id}", h.getByID)
	mux.HandleFunc("PUT /subscriptions/{id}", h.update)
	mux.HandleFunc("DELETE /subscriptions/{id}", h.delete)
	mux.HandleFunc("GET /subscriptions", h.list)
	mux.HandleFunc("GET /subscriptions/calculate-cost", h.calculateCost)
	mux.HandleFunc("GET /healthz", h.healthCheck)

	return withMiddleware(mux)
}

func withMiddleware(next http.Handler) http.Handler {
	return requestID(logging(recoverer(timeout(5 * time.Second)(requireJSON(next)))))
}

type statusRecorder struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (r *statusRecorder) WriteHeader(code int) {
	if r.wroteHeader {
		return
	}
	r.status = code
	r.wroteHeader = true
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if !r.wroteHeader {
		r.WriteHeader(http.StatusOK)
	}
	return r.ResponseWriter.Write(b)
}

func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(requestIDHeader)
		if id == "" {
			id = uuid.NewString()
		}
		w.Header().Set(requestIDHeader, id)

		reqLogger := log.With().Str("request_id", id).Logger()
		ctx := reqLogger.WithContext(r.Context())
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				ctx := r.Context()
				zerolog.Ctx(ctx).Error().Interface("panic", rec).Msg("recovered panic")
				writeError(ctx, w, http.StatusInternalServerError, "internal error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		defer func() { // лог даже при панике
			zerolog.Ctx(r.Context()).Info().
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Int("status", rec.status).
				Dur("took", time.Since(start)).
				Msg("request")
		}()
		next.ServeHTTP(rec, r)
	})
}

func requireJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch {
			if !hasJSONContentType(r) {
				ctx := r.Context()
				zerolog.Ctx(ctx).Debug().Str("method", r.Method).Str("path", r.URL.Path).Msg("request with invalid content type")
				writeError(ctx, w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func timeout(d time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), d)
			defer cancel()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
