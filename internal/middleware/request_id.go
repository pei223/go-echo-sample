package middleware

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

const (
	RequestIDHeader = "X-Request-ID"
	requestIDKey    = "middleware.request_id"
)

func RequestID() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			req := c.Request()
			res := c.Response()

			var id uuid.UUID
			ridStr := req.Header.Get(RequestIDHeader)
			if ridStr != "" {
				parsed, err := uuid.Parse(ridStr)
				if err == nil {
					id = parsed
				} else {
					id = uuid.New()
				}
			} else {
				id = uuid.New()
			}

			res.Header().Set(RequestIDHeader, id.String())
			c.Set(requestIDKey, id)
			return next(c)
		}
	}
}

func RequestIDFromContext(c echo.Context) uuid.UUID {
	rid := c.Get(requestIDKey)
	if rid == nil {
		panic("request ID not found in context")
	}
	return rid.(uuid.UUID)
}
