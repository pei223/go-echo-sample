package middleware

import (
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
	apperrors "github.com/pei223/go-echo-sample/internal/errors"
)

type ErrorResponse struct {
	Error     string `json:"error"`
	RequestID string `json:"request_id,omitempty"`
}

// CustomErrorHandler is a custom error handler for Echo
func CustomErrorHandler(err error, c echo.Context) {
	// Get logger and request ID from context
	logger := GetLogger(c)
	requestID := RequestIDFromContext(c)
	requestIDStr := requestID.String()

	if c.Response().Committed {
		return
	}

	if appErr, ok := err.(*apperrors.AppError); ok {
		logger.Debug("application error",
			slog.String("error_type", appErr.Err.Error()),
			slog.String("message", appErr.Message),
			slog.Int("status_code", appErr.StatusCode),
		)
		_ = c.JSON(appErr.StatusCode, ErrorResponse{
			Error:     appErr.Message,
			RequestID: requestIDStr,
		})
		return
	}

	logger.Warn("internal server error",
		slog.String("error", err.Error()),
	)
	_ = c.JSON(http.StatusInternalServerError, ErrorResponse{
		Error:     "internal server error",
		RequestID: requestIDStr,
	})
}
