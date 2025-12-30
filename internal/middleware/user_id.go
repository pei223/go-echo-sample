package middleware

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	apperrors "github.com/pei223/go-echo-sample/internal/errors"
)

const (
	userIDKey = "middleware.user_id"
)

func UserID() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			id, err := uuid.Parse(c.Param("id"))
			if err != nil {
				return apperrors.NewBadRequestError("invalid user id")
			}

			c.Set(userIDKey, id)
			return next(c)
		}
	}
}

func UserIDFromContext(c echo.Context) uuid.UUID {
	id := c.Get(userIDKey)
	if id == nil {
		panic("user ID not found in context")
	}
	return id.(uuid.UUID)
}
