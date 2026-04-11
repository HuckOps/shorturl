package repo

import (
	"context"
	"shoturl/models"
	"shoturl/utils"
)

type ShortURLRepo interface {
	CreateShortURL(ctx context.Context, userID string, origin string, encoded string) (*models.ShortURL, error)
	GetShortURL(ctx context.Context, encoded string) (*models.ShortURL, error)
	GetShortURLByOrigin(ctx context.Context, userID string, origin string) (*models.ShortURL, error)
	GetShortURLsByUserIDPagination(ctx context.Context, userID string, page int, pageSize int) (int64, []*models.ShortURL, error)
	DeleteShortURL(ctx context.Context, userID string, id string) (*models.ShortURL, error)

	SwitchShortURLStatus(ctx context.Context, userID string, id string, enabled bool) (*models.ShortURL, error)
	GetShortURLsCount(ctx context.Context) (int64, error)
	GetShortURLsByOffsetLimit(ctx context.Context, offset int, limit int) ([]*models.ShortURL, error)
}

type shortURLRepo struct{}

func NewShortURLRepo() ShortURLRepo {
	return &shortURLRepo{}
}

func (r shortURLRepo) GetShortURLByOrigin(ctx context.Context, userID string, origin string) (*models.ShortURL, error) {
	var su models.ShortURL
	err := utils.DB.WithContext(ctx).Where("user_id = ? AND origin = ?", userID, origin).First(&su).Error
	return &su, err
}

func (r shortURLRepo) GetShortURL(ctx context.Context, encoded string) (*models.ShortURL, error) {
	var su models.ShortURL
	err := utils.DB.WithContext(ctx).Where("encoded = ?", encoded).First(&su).Error
	return &su, err
}

func (r shortURLRepo) CreateShortURL(ctx context.Context, userID string, origin string, encoded string) (*models.ShortURL, error) {
	su := models.ShortURL{
		UserID:  userID,
		Origin:  origin,
		Encoded: encoded,
	}
	err := utils.DB.WithContext(ctx).Create(&su).Error
	return &su, err
}

func (r shortURLRepo) GetShortURLsByUserIDPagination(ctx context.Context, userID string, page int, pageSize int) (int64, []*models.ShortURL, error) {
	var su []*models.ShortURL
	var total int64
	err := utils.DB.WithContext(ctx).Model(&models.ShortURL{}).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&su).
		Count(&total).
		Error
	return total, su, err
}

func (r shortURLRepo) DeleteShortURL(ctx context.Context, userID string, id string) (*models.ShortURL, error) {
	var su models.ShortURL
	err := utils.DB.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).Delete(&su).Error
	return &su, err
}

func (r shortURLRepo) SwitchShortURLStatus(ctx context.Context, userID string, id string, enabled bool) (*models.ShortURL, error) {
	var su models.ShortURL
	err := utils.DB.Model(&models.ShortURL{}).WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).Update("enabled", enabled).Scan(&su).Error
	return &su, err
}

func (r shortURLRepo) GetShortURLsCount(ctx context.Context) (int64, error) {
	var total int64
	err := utils.DB.WithContext(ctx).Model(&models.ShortURL{}).Count(&total).Error
	return total, err
}

func (r shortURLRepo) GetShortURLsByOffsetLimit(ctx context.Context, offset int, limit int) ([]*models.ShortURL, error) {
	var shortURLs []*models.ShortURL
	err := utils.DB.WithContext(ctx).
		Order("id ASC").
		Offset(offset).
		Limit(limit).
		Find(&shortURLs).Error
	return shortURLs, err
}
