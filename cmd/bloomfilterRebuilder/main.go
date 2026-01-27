package main

import (
	"context"
	"flag"
	"shoturl/config"
	"shoturl/repo"
	"shoturl/services"
	"shoturl/utils"
	"shoturl/utils/bloomfilter"
	"shoturl/utils/logger"

	"go.uber.org/zap"
)

func main() {

	var configPath string
	flag.StringVar(&configPath, "config", "config.yaml", "config path")

	var chunkSize int64 = 10000
	flag.Int64Var(&chunkSize, "chunk-size", chunkSize, "chunk size")
	flag.Parse()
	if err := config.Init(configPath); err != nil {
		panic(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	logger.InitLogger()
	defer logger.Sync()
	if err := utils.InitDB(); err != nil {
		logger.SugaredLogger.Fatal("InitDB failed", zap.Error(err))
	}
	if err := utils.InitRedis(ctx); err != nil {
		logger.SugaredLogger.Fatal("InitRedis failed", zap.Error(err))
	}

	RebuildEncodedBloomFilter(ctx, chunkSize)
}

func RebuildEncodedBloomFilter(ctx context.Context, chunkSize int64) {
	total, err := repo.NewShortURLRepo().GetShortURLsCount(ctx)
	if err != nil {
		logger.SugaredLogger.Fatal("GetShortURLsCount failed", zap.Error(err))
	}
	logger.SugaredLogger.Info("Total short URLs", zap.Int64("total", total))

	if total == 0 {
		logger.SugaredLogger.Info("No short URLs found")
		return
	}

	repo := repo.NewShortURLRepo()

	logger.SugaredLogger.Info("Rebuilding bloom filter")
	logger.SugaredLogger.Info("Clean old bloom filter")

	newBloomFilter := bloomfilter.NewBloomFilter(services.ShortURL_BF_KEY)
	if err := newBloomFilter.Delete(ctx); err != nil {
		logger.SugaredLogger.Fatal("Delete bloom filter failed", zap.Error(err))
	}

	logger.SugaredLogger.Info("Created new bloom filter")

	var processed int64 = 0
	var offset int = 0
	limit := int(chunkSize)

	for processed < total {
		shortURLs, err := repo.GetShortURLsByOffsetLimit(ctx, offset, limit)
		if err != nil {
			logger.SugaredLogger.Error("GetShortURLsByOffsetLimit failed",
				zap.Int("offset", offset),
				zap.Int("limit", limit),
				zap.Error(err))
			return
		}

		for _, su := range shortURLs {
			newBloomFilter.Add(ctx, su.Encoded)
			processed++
		}

		logger.SugaredLogger.Info("Processed chunk",
			zap.Int64("processed", processed),
			zap.Int64("total", total),
			zap.Int("chunk_size", len(shortURLs)))

		offset += limit
	}

	logger.SugaredLogger.Info("Bloom filter rebuilt successfully",
		zap.Int64("total_encoded", processed))
}
