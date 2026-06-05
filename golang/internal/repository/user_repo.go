package repository

import (
	"context"

	"github.com/anti-projects/oss-backend/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserRepository 負責 auth_user 的資料存取（§1.1 分層：只做存取，不做業務判斷）。
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new UserRepository.
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// FindByEmail finds an active (non-deleted) user by email. §9.2 參數化查詢。
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*model.AuthUser, error) {
	var u model.AuthUser
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

// FindByID finds a user by UUID.
func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.AuthUser, error) {
	var u model.AuthUser
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

// List returns paginated users filtered by an optional keyword (email / display_name ILIKE).
func (r *UserRepository) List(ctx context.Context, keyword string, page, pageSize int) ([]model.AuthUser, int64, error) {
	q := r.db.WithContext(ctx).Model(&model.AuthUser{})
	if keyword != "" {
		kw := "%" + keyword + "%"
		q = q.Where("email ILIKE ? OR display_name ILIKE ?", kw, kw)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var users []model.AuthUser
	err := q.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&users).Error
	return users, total, err
}

// Create inserts a new user.
func (r *UserRepository) Create(ctx context.Context, u *model.AuthUser) error {
	return r.db.WithContext(ctx).Create(u).Error
}

// Update saves changes to a user.
func (r *UserRepository) Update(ctx context.Context, u *model.AuthUser) error {
	return r.db.WithContext(ctx).Save(u).Error
}

// Delete soft-deletes a user by ID.
func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.AuthUser{}).Error
}

// UpdateLastLogin stamps last_login_at = now() for the user.
func (r *UserRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&model.AuthUser{}).
		Where("id = ?", id).
		Update("last_login_at", gorm.Expr("now()")).Error
}
