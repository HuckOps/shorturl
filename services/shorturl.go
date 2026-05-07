package services

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"shoturl/config"
	"shoturl/models"
	"shoturl/repo"
	"shoturl/utils"
	"shoturl/utils/bloomfilter"
	"shoturl/utils/logger"
	"shoturl/utils/snowflake"
	"time"

	"go.uber.org/zap"
)

const ShortURL_BF_KEY = "shorturl"

type ShortURLService interface {
	CreateShortURL(ctx context.Context, userID string, origin string) (*models.ShortURL, error)
	GetOriginURL(ctx context.Context, encoded string) (string, error)
	GetShortURLsByUserIDPagination(ctx context.Context, userID string, page int, pageSize int) (int64, []*models.ShortURL, error)
	SwitchShortURLStatus(ctx context.Context, userID string, id string, enabled bool) error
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
	if config.Cfg.Service.OriginDomainRegex != "" {
		urlOrigin, err := url.Parse(origin)
		if err != nil {
			return nil, err
		}
		domain := urlOrigin.Hostname()
		re, err := regexp.Compile(config.Cfg.Service.OriginDomainRegex)
		if err != nil {
			return nil, err
		}
		if !re.MatchString(domain) {
			return nil, fmt.Errorf("origin domain not allow: %s", domain)
		}
	}

	shorturl, err := s.ShortURLRepo.GetShortURLByOrigin(ctx, userID, origin)
	if err == nil {
		return shorturl, nil
	}

	sf, err := snowflake.New()
	if err != nil {
		return nil, err
	}
	encoded, err := sf.NextBase62Id()
	if err != nil {
		return nil, err
	}

	// 先添加到布隆过滤器
	// Redis故障时，拒绝新增请求，保护数据完整性和一致性
	if config.Cfg.Service.BloomfilterEnable {
		if err = bloomfilter.NewBloomFilter(ShortURL_BF_KEY).Add(ctx, encoded); err != nil {
			logger.SugaredLogger.Error("Add to bloomfilter failed, reject request to protect data consistency",
				zap.String("encoded", encoded),
				zap.Error(err))
			return nil, fmt.Errorf("服务暂时不可用，请稍后重试")
		}
	}

	// 再写数据库
	return s.ShortURLRepo.CreateShortURL(ctx, userID, origin, encoded)
}

func (s *shortURLService) GetOriginURL(ctx context.Context, encoded string) (string, error) {
	// 注入bloomfilter，检查encoded是否存在于布隆过滤器中
	// 服务降级策略：
	// 1. 如果布隆过滤器未启用，直接查询数据库
	// 2. 如果布隆过滤器启用但Redis故障，降级到直接查询数据库
	// 3. 布隆过滤器返回false时，快速返回
	bloomFilterEnabled := config.Cfg.Service.BloomfilterEnable

	if bloomFilterEnabled {
		exists, err := bloomfilter.NewBloomFilter(ShortURL_BF_KEY).Check(ctx, encoded)
		logger.SugaredLogger.Debug("Check from bloomfilter",
			zap.String("encoded", encoded),
			zap.Bool("exists", exists),
			zap.Error(err))

		if err != nil {
			// Redis故障，降级到直接查询数据库
			logger.SugaredLogger.Warn("Bloomfilter check failed, fallback to database query",
				zap.String("encoded", encoded),
				zap.Error(err))

		} else if !exists {
			// 布隆过滤器明确返回不存在，快速返回
			return "", fmt.Errorf("链接不存在")
		}
	}

	// 布隆过滤器返回true或未启用，继续查询缓存和数据库
	var origin string

	// 尝试从缓存获取，缓流程

	if cache, err := utils.Rds.HGetAll(ctx, encoded).Result(); err == nil && cache != nil && len(cache) > 0 {
		origin = cache["origin"]
		if origin == "" {
			logger.SugaredLogger.Warn("Cache hit, but origin is empty",
				zap.String("encoded", encoded))
			return "", fmt.Errorf("链接缓存已失效，请稍后重试")
		}
		if cache["enabled"] == "true" {
			return origin, nil
		} else {
			return "", fmt.Errorf("链接已禁用")
		}
	}

	// 缓存未命中或Redis故障，查询数据库
	shorturl, err := s.ShortURLRepo.GetShortURL(ctx, encoded)
	if err != nil {
		return "", fmt.Errorf("链接不存在")
	}

	// 异步设置缓存，缓存失败不影响主流程
	go func() {
		cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		err := utils.Rds.HSet(
			cacheCtx,
			encoded,
			"origin", shorturl.Origin,
			"enabled", fmt.Sprintf("%v", shorturl.Enabled),
		).Err()

		if err == nil {
			utils.Rds.Expire(cacheCtx, encoded, 3600*time.Second)
		}

		if err != nil {
			logger.SugaredLogger.Warn("Set cache failed (non-critical)",
				zap.String("encoded", encoded),
				zap.Error(err))
		}
	}()

	if shorturl.Enabled {
		return shorturl.Origin, nil
	}

	return "", fmt.Errorf("链接已禁用")
}

func (s *shortURLService) GetShortURLsByUserIDPagination(ctx context.Context, userID string, page int, pageSize int) (int64, []*models.ShortURL, error) {
	return s.ShortURLRepo.GetShortURLsByUserIDPagination(ctx, userID, page, pageSize)
}

func (s *shortURLService) SwitchShortURLStatus(ctx context.Context, userID string, id string, enabled bool) error {
	shorturl, err := s.ShortURLRepo.SwitchShortURLStatus(ctx, userID, id, enabled)
	if err != nil {
		return err
	}
	// 异步更新缓存
	go func() {
		cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		exists, err := utils.Rds.Exists(cacheCtx, shorturl.Encoded).Result()
		if err != nil || exists == 0 {
			logger.SugaredLogger.Warn("Check cache exists failed or cache not exists, skip update",
				zap.String("id", id),
				zap.Error(err))
			return
		}

		err = utils.Rds.HSet(
			cacheCtx,
			shorturl.Encoded,
			"enabled", fmt.Sprintf("%v", enabled),
		).Err()

		if err == nil {
			utils.Rds.Expire(cacheCtx, shorturl.Encoded, 3600*time.Second)
		}

		if err != nil {
			logger.SugaredLogger.Warn("Set cache failed (non-critical)",
				zap.String("id", id),
				zap.Error(err))
		}
	}()
	return err
}
