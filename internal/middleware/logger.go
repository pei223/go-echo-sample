package middleware

import (
	"log/slog"
	"time"

	"github.com/labstack/echo/v4"
)

const (
	loggerKey = "middleware.logger"
)

// StructuredLogger returns a middleware that logs requests using structured logging
func StructuredLogger(logger *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			req := c.Request()
			res := c.Response()

			requestID := RequestIDFromContext(c)
			requestLogger := logger.With(slog.String("request_id", requestID.String()))

			c.Set(loggerKey, requestLogger)

			err := next(c)

			latency := time.Since(start)

			requestLogger.Info("request completed",
				slog.String("method", req.Method),
				slog.String("uri", req.RequestURI),
				slog.String("remote_ip", c.RealIP()),
				slog.Int("status", res.Status),
				slog.Duration("latency", latency),
				slog.Int64("bytes_out", res.Size),
				slog.String("user_agent", req.UserAgent()),
			)

			if err != nil {
				requestLogger.Info("request error",
					slog.String("error", err.Error()),
				)
			}

			return err
		}
	}
}

func GetLogger(c echo.Context) *slog.Logger {
	logger := c.Get(loggerKey)
	if logger == nil {
		panic("logger not found in context")
	}
	return logger.(*slog.Logger)
}
