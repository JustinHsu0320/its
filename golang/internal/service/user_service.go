package service

import (
	"context"
	"fmt"

	"github.com/anti-projects/oss-backend/internal/config"
	"github.com/anti-projects/oss-backend/internal/dto"
	"github.com/anti-projects/oss-backend/internal/model"
	"github.com/anti-projects/oss-backend/internal/repository"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// UserService 處理使用者管理（admin 用）。
type UserService struct {
	userRepo *repository.UserRepository
	cfg      *config.Config
}

// NewUserService creates a new UserService.
func NewUserService(userRepo *repository.UserRepository, cfg *config.Config) *UserService {
	return &UserService{userRepo: userRepo, cfg: cfg}
}

// List returns paginated users.
func (s *UserService) List(ctx context.Context, keyword string, page, pageSize int) ([]model.AuthUser, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	return s.userRepo.List(ctx, keyword, page, pageSize)
}

// GetByID finds a user by id.
func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (*model.AuthUser, error) {
	return s.userRepo.FindByID(ctx, id)
}

// Create inserts a new user with a bcrypt-hashed password（§7.1 cost ≥ 12）。
func (s *UserService) Create(ctx context.Context, req dto.CreateUserRequest) (*model.AuthUser, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), s.cfg.BcryptCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	u := &model.AuthUser{
		Email:        req.Email,
		PasswordHash: string(hash),
		DisplayName:  req.DisplayName,
		IsActive:     active,
		// 管理者建立的帳號為環境配發密碼，依準則須初次登入強制變更。
		MustChangePassword: true,
	}
	if err := s.userRepo.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

// Update modifies a user; password is re-hashed only when provided.
func (s *UserService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateUserRequest) (*model.AuthUser, error) {
	u, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.DisplayName != nil {
		u.DisplayName = *req.DisplayName
	}
	if req.IsActive != nil {
		u.IsActive = *req.IsActive
	}
	if req.Password != nil && *req.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(*req.Password), s.cfg.BcryptCost)
		if err != nil {
			return nil, fmt.Errorf("hash password: %w", err)
		}
		u.PasswordHash = string(hash)
		u.MustChangePassword = true
	}
	if err := s.userRepo.Update(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

// Delete soft-deletes a user.
func (s *UserService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.userRepo.Delete(ctx, id)
}
