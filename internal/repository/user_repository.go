package repository

import (
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/pei223/go-echo-sample/internal/model"
	"gorm.io/gorm"

	apperrors "github.com/pei223/go-echo-sample/internal/errors"
)

type UserRepository interface {
	WithTx(tx *gorm.DB) UserRepository
	Create(user *model.User) error
	FindByID(id uuid.UUID) (*model.User, error)
	FindAll(nameFilter string) ([]model.User, error)
	Update(user *model.User) error
	Delete(id uuid.UUID) error
	UpdateAvatar(id uuid.UUID, avatar []byte) error
	GetAvatar(id uuid.UUID) ([]byte, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) WithTx(tx *gorm.DB) UserRepository {
	return &userRepository{db: tx}
}

func (r *userRepository) Create(user *model.User) error {
	if err := r.db.Create(user).Error; err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") {
			return apperrors.NewDuplicateError("email already exists")
		}
		return apperrors.NewInternalError("failed to create user")
	}
	return nil
}

func (r *userRepository) FindByID(id uuid.UUID) (*model.User, error) {
	var user model.User
	if err := r.db.Where("id = ?", id).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError("user not found")
		}
		return nil, apperrors.NewInternalError("failed to find user")
	}
	return &user, nil
}

func (r *userRepository) FindAll(nameFilter string) ([]model.User, error) {
	var users []model.User
	query := r.db

	// Apply name filter if provided
	if nameFilter != "" {
		query = query.Where("name LIKE ?", "%"+nameFilter+"%")
	}

	if err := query.Find(&users).Error; err != nil {
		return nil, apperrors.NewInternalError("failed to fetch users")
	}
	return users, nil
}

func (r *userRepository) Update(user *model.User) error {
	if err := r.db.Save(user).Error; err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") {
			return apperrors.NewDuplicateError("email already exists")
		}
		return apperrors.NewInternalError("failed to update user")
	}
	return nil
}

func (r *userRepository) Delete(id uuid.UUID) error {
	result := r.db.Where("id = ?", id).Delete(&model.User{})
	if result.Error != nil {
		return apperrors.NewInternalError("failed to delete user")
	}
	if result.RowsAffected == 0 {
		return apperrors.NewNotFoundError("user not found")
	}
	return nil
}

func (r *userRepository) UpdateAvatar(id uuid.UUID, avatar []byte) error {
	result := r.db.Model(&model.User{}).Where("id = ?", id).Update("avatar", avatar)
	if result.Error != nil {
		return apperrors.NewInternalError("failed to update avatar")
	}
	if result.RowsAffected == 0 {
		return apperrors.NewNotFoundError("user not found")
	}
	return nil
}

func (r *userRepository) GetAvatar(id uuid.UUID) ([]byte, error) {
	var user model.User
	if err := r.db.Select("avatar").Where("id = ?", id).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError("user not found")
		}
		return nil, apperrors.NewInternalError("failed to get avatar")
	}
	if user.Avatar == nil {
		return nil, apperrors.NewNotFoundError("avatar not found")
	}
	return user.Avatar, nil
}
