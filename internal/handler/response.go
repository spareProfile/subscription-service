package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"subscribe-service/internal/service"

	"github.com/rs/zerolog"
)

func writeJSON(ctx context.Context, w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body != nil {
		if err := json.NewEncoder(w).Encode(body); err != nil {
			zerolog.Ctx(ctx).Error().Err(err).Msg("failed to write JSON response")
		}
	}
}

func writeError(ctx context.Context, w http.ResponseWriter, status int, msg string) {
	writeJSON(ctx, w, status, responseError{Message: msg})
}

func writeServiceError(ctx context.Context, w http.ResponseWriter, err error) {
	var ve *service.ValidationError
	switch {
	case errors.As(err, &ve):
		writeJSON(ctx, w, http.StatusBadRequest, responseError{
			Message: "validation failed",
			Fields:  ve.FieldErrors,
		})
	case errors.Is(err, service.ErrSubscriptionNotFound):
		zerolog.Ctx(ctx).Info().Err(err).Msg("subscription not found")
		writeError(ctx, w, http.StatusNotFound, err.Error())
	case errors.Is(err, context.Canceled):
		zerolog.Ctx(ctx).Info().Err(err).Msg("request canceled")
		return
	case errors.Is(err, context.DeadlineExceeded):
		zerolog.Ctx(ctx).Info().Err(err).Msg("request deadline exceeded")
		writeError(ctx, w, http.StatusServiceUnavailable, "request deadline exceeded")
	default:
		zerolog.Ctx(ctx).Error().Err(err).Msg("internal server error")
		writeError(ctx, w, http.StatusInternalServerError, "internal error")
	}
}
