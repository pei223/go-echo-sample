package handler

import (
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/pei223/go-echo-sample/internal/middleware"
	"github.com/pei223/go-echo-sample/internal/model"
	"github.com/pei223/go-echo-sample/internal/repository"
	"gorm.io/gorm"

	apperrors "github.com/pei223/go-echo-sample/internal/errors"
)

type UserHandler struct {
	repo repository.UserRepository
	db   *gorm.DB
}

func NewUserHandler(repo repository.UserRepository, db *gorm.DB) *UserHandler {
	return &UserHandler{
		repo: repo,
		db:   db,
	}
}

func (h *UserHandler) GetUsers(c echo.Context) error {
	logger := middleware.GetLogger(c)

	// Bind query parameters to struct
	var params model.UserSearchParams
	if err := c.Bind(&params); err != nil {
		logger.Debug("failed to bind query parameters", slog.String("error", err.Error()))
		return apperrors.NewBadRequestError("invalid query parameters")
	}

	// Validate query parameters
	if err := c.Validate(&params); err != nil {
		logger.Debug("query parameter validation failed", slog.String("error", err.Error()))
		return err
	}

	users, err := h.repo.FindAll(params.Name)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, users)
}

func (h *UserHandler) CreateUser(c echo.Context) error {
	logger := middleware.GetLogger(c)

	var req model.CreateUserRequest
	if err := c.Bind(&req); err != nil {
		logger.Debug("failed to bind request", slog.String("error", err.Error()))
		return apperrors.NewBadRequestError("invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		logger.Debug("validation failed", slog.String("error", err.Error()))
		return err
	}

	user := &model.User{
		Name:  req.Name,
		Email: req.Email,
	}

	if err := h.repo.Create(user); err != nil {
		logger.Info("failed to create user",
			slog.String("email", req.Email),
			slog.String("error", err.Error()),
		)
		return err
	}

	return c.JSON(http.StatusCreated, user)
}

func (h *UserHandler) GetUser(c echo.Context) error {
	id := middleware.UserIDFromContext(c)

	user, err := h.repo.FindByID(id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, user)
}

func (h *UserHandler) UpdateUser(c echo.Context) error {
	logger := middleware.GetLogger(c)
	id := middleware.UserIDFromContext(c)

	var req model.UpdateUserRequest
	if err := c.Bind(&req); err != nil {
		logger.Debug("failed to bind request", slog.String("error", err.Error()))
		return apperrors.NewBadRequestError("invalid request body")
	}

	if err := c.Validate(&req); err != nil {
		logger.Debug("validation failed", slog.String("error", err.Error()))
		return err
	}

	var updatedUser *model.User
	err := h.db.Transaction(func(tx *gorm.DB) error {
		txRepo := h.repo.WithTx(tx)
		user, err := txRepo.FindByID(id)
		if err != nil {
			return err
		}

		user.Name = req.Name
		user.Email = req.Email

		if err := txRepo.Update(user); err != nil {
			return err
		}

		updatedUser = user
		return nil
	})

	if err != nil {
		logger.Info("failed to update user",
			slog.String("user_id", id.String()),
			slog.String("error", err.Error()),
		)
		return err
	}

	return c.JSON(http.StatusOK, updatedUser)
}

func (h *UserHandler) DeleteUser(c echo.Context) error {
	logger := middleware.GetLogger(c)
	id := middleware.UserIDFromContext(c)

	if err := h.repo.Delete(id); err != nil {
		logger.Info("failed to delete user",
			slog.String("user_id", id.String()),
			slog.String("error", err.Error()),
		)
		return err
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "user deleted successfully",
	})
}

// UploadAvatar uploads a user's avatar image
// POST /users/:id/avatar
func (h *UserHandler) UploadAvatar(c echo.Context) error {
	logger := middleware.GetLogger(c)
	id := middleware.UserIDFromContext(c)

	// Get file from form
	file, err := c.FormFile("avatar")
	if err != nil {
		logger.Debug("failed to get avatar file", slog.String("error", err.Error()))
		return apperrors.NewBadRequestError("avatar file is required")
	}

	// Validate file size (max 5MB)
	if file.Size > 5*1024*1024 {
		return apperrors.NewBadRequestError("avatar file size must be less than 5MB")
	}

	// Validate file type (only images)
	contentType := file.Header.Get("Content-Type")
	if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/gif" {
		return apperrors.NewBadRequestError("avatar must be a JPEG, PNG, or GIF image")
	}

	// Open file
	src, err := file.Open()
	if err != nil {
		logger.Info("failed to open avatar file", slog.String("error", err.Error()))
		return apperrors.NewInternalError("failed to process avatar file")
	}
	defer src.Close()

	// Read file content
	avatar := make([]byte, file.Size)
	if _, err := src.Read(avatar); err != nil {
		logger.Info("failed to read avatar file", slog.String("error", err.Error()))
		return apperrors.NewInternalError("failed to process avatar file")
	}

	// Update avatar in database
	if err := h.repo.UpdateAvatar(id, avatar); err != nil {
		logger.Info("failed to update avatar",
			slog.String("user_id", id.String()),
			slog.String("error", err.Error()),
		)
		return err
	}

	logger.Info("avatar uploaded successfully", slog.String("user_id", id.String()))
	return c.JSON(http.StatusOK, map[string]string{
		"message": "avatar uploaded successfully",
	})
}

// GetAvatar gets a user's avatar image
// GET /users/:id/avatar
func (h *UserHandler) GetAvatar(c echo.Context) error {
	id := middleware.UserIDFromContext(c)

	avatar, err := h.repo.GetAvatar(id)
	if err != nil {
		return err
	}

	// Return image with appropriate content type
	return c.Blob(http.StatusOK, "image/jpeg", avatar)
}
