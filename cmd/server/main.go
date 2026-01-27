package main

import (
	"context"
	"flag"
	"fmt"
	"shoturl/config"
	"shoturl/routes"
	"shoturl/utils"
	"shoturl/utils/logger"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var configPath string
	flag.StringVar(&configPath, "config", "config.yaml", "config path")
	flag.Parse()

	if err := config.Init(configPath); err != nil {
		panic(err)
	}

	if err := utils.InitDB(); err != nil {
		panic(err)
	}

	if err := utils.InitRedis(ctx); err != nil {
		panic(err)
	}

	if err := utils.InitOIDC(ctx); err != nil {
		panic(err)
	}

	logger.InitLogger()
	defer logger.Sync()

	r := gin.New()

	r.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		// 你的自定义格式
		return fmt.Sprintf("%s - [%s] \"%s %s %s %d %s \"%s\" %s\"\n",
			param.ClientIP,
			param.TimeStamp.Format(time.RFC1123),
			param.Method,
			param.Path,
			param.Request.Proto,
			param.StatusCode,
			param.Latency,
			param.Request.UserAgent(),
			param.ErrorMessage,
		)
	}))

	routes.ShortURL(r)
	if err := r.Run(":8888"); err != nil {
		panic(err)
	}

}
