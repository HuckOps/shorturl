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
	CreateShortURL(ctx context.Context, source string) (*models.ShortURL, error)
	GetSourceURL(ctx context.Context, encoded string) (string, error)
}

type shortURLService struct {
	ShortURLRepo repo.ShortURLRepo
}

func NewShortURLService() ShortURLService {
	return &shortURLService{
		ShortURLRepo: repo.NewShortURLRepo(),
	}
}

func (s *shortURLService) CreateShortURL(ctx context.Context, source string) (*models.ShortURL, error) {
	shorturl, err := s.ShortURLRepo.GetShortURLBySource(ctx, source)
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

	shorturl, err = s.ShortURLRepo.CreateShortURL(ctx, source, id)
	if err != nil {
		return nil, err
	}
	return shorturl, nil
}

func (s *shortURLService) GetSourceURL(ctx context.Context, encoded string) (string, error) {
	var source string

	if err := utils.Rds.Get(ctx, encoded).Scan(&source); err == nil {
		return source, nil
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
			shorturl.Source,
			3600*time.Second,
		).Err()

		if err != nil {
			fmt.Printf("Set cache failed: encoded=%s, err=%v\n", encoded, err)
		}
	}()

	return shorturl.Source, nil
}
