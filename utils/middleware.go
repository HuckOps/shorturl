package utils

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authorization := c.Request.Header.Get("Authorization")
		if authorization == "" {
			c.String(http.StatusUnauthorized, "未授权")
			return
		}
		token := strings.TrimPrefix(authorization, "Bearer ")
		verifier, err := Verifier.Verify(c.Request.Context(), token)
		if err != nil {
			c.String(http.StatusUnauthorized, "无效的token")
			return
		}
		fmt.Println(*verifier)
		c.Set("verifier", *verifier)
		// 从verifier中提取用户信息
		// ...
		c.Next()
	}
}
