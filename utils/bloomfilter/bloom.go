package bloomfilter

import (
	"context"
	"fmt"
	"shoturl/utils"
)

const BF_KEY_PREFIX = "bloomfilter:"

type BloomFilter struct {
	key string
}

func NewBloomFilter(key string) *BloomFilter {
	return &BloomFilter{
		key: fmt.Sprintf("%s%s", BF_KEY_PREFIX, key),
	}
}

func (bf *BloomFilter) Add(ctx context.Context, item string) error {
	if item == "" {
		return fmt.Errorf("item is empty")
	}
	_, err := utils.Rds.BFAdd(ctx, bf.key, item).Result()
	if err != nil {
		return err
	}
	return nil
}

func (bf *BloomFilter) MultiAdd(ctx context.Context, items []interface{}) error {
	for _, item := range items {
		if item == "" {
			return fmt.Errorf("item is empty")
		}
	}
	_, err := utils.Rds.BFMAdd(ctx, bf.key, items...).Result()
	if err != nil {
		return err
	}
	return nil
}

func (bf *BloomFilter) Check(ctx context.Context, item string) (bool, error) {
	if item == "" {
		return false, fmt.Errorf("item is empty")
	}
	return utils.Rds.BFExists(ctx, bf.key, item).Result()
}

func (bf *BloomFilter) MultiCheck(ctx context.Context, items []interface{}) ([]bool, error) {
	return utils.Rds.BFMExists(ctx, bf.key, items...).Result()
}

func (bf *BloomFilter) Delete(ctx context.Context) error {
	return utils.Rds.Del(ctx, bf.key).Err()
}
