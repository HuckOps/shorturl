package utils

import (
	"context"
	"shoturl/config"
	"shoturl/models"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB
var Rds *redis.Client

func InitDB() error {
	var dialect gorm.Dialector
	if config.Cfg.MysqlDSN != "" {
		dialect = mysql.Open(
			config.Cfg.MysqlDSN,
		)
	} else if config.Cfg.PgDSN != "" {
		dialect = postgres.Open(
			config.Cfg.PgDSN,
		)
	}

	db, err := gorm.Open(dialect, &gorm.Config{
		SkipDefaultTransaction: true,
		PrepareStmt:            true,
		Logger:                 logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return err
	}
	DB = db

	if err := db.AutoMigrate(&models.ShortURL{}); err != nil {
		return err
	}
	return err
}

func InitRedis(ctx context.Context) error {
	rdb := redis.NewClient(&redis.Options{
		Addr:         config.Cfg.Redis.Addr,
		Password:     config.Cfg.Redis.Password,
		DB:           config.Cfg.Redis.DB,
		PoolSize:     1000,
		MinIdleConns: 20,
		PoolTimeout:  3 * time.Second,
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		return err
	}
	Rds = rdb
	return nil
}
