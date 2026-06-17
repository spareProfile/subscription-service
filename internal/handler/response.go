package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"subscribe-service/internal/service"

	"github.com/rs/zerolog/log"
)

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body != nil {
		if err := json.NewEncoder(w).Encode(body); err != nil {
			log.Error().Err(err).Msg("failed to encode response")
		}
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, responseError{Message: msg})
}

func writeServiceError(w http.ResponseWriter, err error) {
	var ve *service.ValidationError
	switch {
	case errors.As(err, &ve):
		writeJSON(w, http.StatusBadRequest, responseError{
			Message: "validation failed",
			Fields:  ve.FieldErrors,
		})
	case errors.Is(err, service.ErrSubscriptionNotFound):
		log.Info().Err(err).Msg("subscription not found")
		writeError(w, http.StatusNotFound, err.Error()) // 404
	case errors.Is(err, context.Canceled):
		log.Info().Err(err).Msg("request canceled")
		return
	case errors.Is(err, context.DeadlineExceeded):
		log.Info().Err(err).Msg("request deadline exceeded")
		writeError(w, http.StatusServiceUnavailable, "request deadline exceeded")
	default:
		log.Error().Err(err).Msg("internal error")
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}
