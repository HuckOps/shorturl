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
