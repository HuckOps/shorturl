package services

import (
	"context"
	"fmt"
	"shoturl/models"
	"shoturl/repo"
	"shoturl/utils"
	"shoturl/utils/snowflake"
	"time"
)

type ShortURLService interface {
	CreateShortURL(ctx context.Context, userID string, origin string) (*models.ShortURL, error)
	GetOriginURL(ctx context.Context, encoded string) (string, error)
	GetShortURLsByUserIDPagination(ctx context.Context, userID string, page int, pageSize int) (int64, []*models.ShortURL, error)
	DeleteShortURL(ctx context.Context, userID string, id string) error
}

type shortURLService struct {
	ShortURLRepo repo.ShortURLRepo
}

func NewShortURLService() ShortURLService {
	return &shortURLService{
		ShortURLRepo: repo.NewShortURLRepo(),
	}
}

func (s *shortURLService) CreateShortURL(ctx context.Context, userID string, origin string) (*models.ShortURL, error) {
	shorturl, err := s.ShortURLRepo.GetShortURLByOrigin(ctx, userID, origin)
	if err == nil {
		return shorturl, nil
	}

	sf, err := snowflake.New()
	if err != nil {
		return nil, err
	}
	id, err := sf.NextBase62Id()
	if err != nil {
		return nil, err
	}

	shorturl, err = s.ShortURLRepo.CreateShortURL(ctx, userID, origin, id)
	if err != nil {
		return nil, err
	}
	return shorturl, nil
}

func (s *shortURLService) GetOriginURL(ctx context.Context, encoded string) (string, error) {
	var origin string

	if err := utils.Rds.Get(ctx, encoded).Scan(&origin); err == nil {
		return origin, nil
	}

	shorturl, err := s.ShortURLRepo.GetShortURL(ctx, encoded)
	if err != nil {
		return "", err
	}

	go func() {
		cacheCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		err := utils.Rds.Set(
			cacheCtx,
			encoded,
			shorturl.Origin,
			3600*time.Second,
		).Err()

		if err != nil {
			fmt.Printf("Set cache failed: encoded=%s, err=%v\n", encoded, err)
		}
	}()

	return shorturl.Origin, nil
}

func (s *shortURLService) GetShortURLsByUserIDPagination(ctx context.Context, userID string, page int, pageSize int) (int64, []*models.ShortURL, error) {
	return s.ShortURLRepo.GetShortURLsByUserIDPagination(ctx, userID, page, pageSize)
}

func (s *shortURLService) DeleteShortURL(ctx context.Context, userID string, id string) error {
	_, err := s.ShortURLRepo.DeleteShortURL(ctx, userID, id)
	return err
}
