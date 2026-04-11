package utils

import (
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authorization := c.Request.Header.Get("Authorization")
		if authorization == "" {
			c.String(http.StatusUnauthorized, "未授权")
			c.Abort()
			return
		}
		token := strings.TrimPrefix(authorization, "Bearer ")
		verifier, err := Verifier.Verify(c.Request.Context(), token)
		if err != nil {
			log.Printf("Verify token failed: %v", err)
			c.String(http.StatusUnauthorized, "无效的token")
			c.Abort()
			return
		}
		c.Set("verifier", *verifier)
		// 从verifier中提取用户信息
		// ...
		c.Next()
	}
}
