package bloomfilter

import (
	"context"
	"fmt"
	"shoturl/config"
	"shoturl/utils"
	"testing"
)

func init() {
	config.Cfg.Redis.Addr = "localhost:6379"
	config.Cfg.Redis.Password = ""
	config.Cfg.Redis.DB = 0

	if err := utils.InitRedis(context.Background()); err != nil {
		panic(err)
	}
}

func TestBloomFilter_Add(t *testing.T) {
	bf := NewBloomFilter("one_by_one")

	testKeys := []string{"a", "b", "c"}
	for _, key := range testKeys {
		if err := bf.Add(context.Background(), key); err != nil {
			t.Errorf("Add failed: %v", err)
		}
	}
}

// 随机生成10000个key,测试redis大小
func TestBloomFilter_AddRandom(t *testing.T) {
	bf := NewBloomFilter("one_by_one")

	testKeys := make([]string, 0)
	for i := 0; i < 100000; i++ {
		testKeys = append(testKeys, fmt.Sprintf("%d", i))
	}

	for _, key := range testKeys {
		if err := bf.Add(context.Background(), key); err != nil {
			t.Errorf("Add failed: %v", err)
		}
	}
}

func TestBloomFilter_Check(t *testing.T) {
	bf := NewBloomFilter("one_by_one")

	// 测试存在
	testKeys := []string{"a", "b", "c"}
	for _, key := range testKeys {
		if exists, err := bf.Check(context.Background(), key); !exists {
			t.Errorf("Check failed: %v", err)
		}
	}

	// 测试不存在
	testKeys = []string{"d", "e", "f"}
	for _, key := range testKeys {
		if exists, err := bf.Check(context.Background(), key); exists {
			t.Errorf("Check failed: %v", err)
		}
	}
}

func TestBloomFilter_MultiCheck(t *testing.T) {
	bf := NewBloomFilter("one_by_one")

	testKeys := []interface{}{"a", "b", "c"}
	exists, err := bf.MultiCheck(context.Background(), testKeys)
	if err != nil {
		t.Errorf("MultiCheck failed: %v", err)
	}

	if len(exists) != len(testKeys) {
		t.Errorf("MultiCheck failed: %v", err)
	}
	for _, exist := range exists {
		if !exist {
			t.Errorf("MultiCheck failed: %v", exist)
		}
	}
}
