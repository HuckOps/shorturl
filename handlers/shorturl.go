package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"shoturl/config"
	"shoturl/services"
	"shoturl/utils/restful"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gin-gonic/gin"
)

type CreateShortRequest struct {
	Origin string `json:"origin"`
}

func CreateShortURL(c *gin.Context) {
	verifier, ok := c.Get("verifier")
	if !ok {
		c.String(http.StatusInternalServerError, "无效的token")
		return
	}

	verifierInfo, ok := verifier.(oidc.IDToken)
	if !ok {
		c.String(http.StatusInternalServerError, "无效的token")
		return
	}

	var request CreateShortRequest
	if err := c.Bind(&request); err != nil {
		c.JSON(http.StatusBadRequest, restful.Restful[any]{
			Code: restful.Fail,
			Msg:  "参数错误",
			Data: nil,
		})
		return
	}
	parsedURL, err := url.Parse(request.Origin)
	if parsedURL.Scheme == "" || parsedURL.Host == "" || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		c.JSON(http.StatusBadRequest, restful.Restful[any]{
			Code: restful.Fail,
			Msg:  "传入链接不合法",
			Data: nil,
		})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, restful.Restful[any]{
			Code: restful.Fail,
			Msg:  "传入链接不合法",
			Data: nil,
		})
		return
	}
	svc := services.NewShortURLService()
	s, err := json.Marshal(verifierInfo)
	fmt.Println(string(s), err)
	shortURL, err := svc.CreateShortURL(c, verifierInfo.Subject, request.Origin)
	if err != nil {
		c.JSON(http.StatusInternalServerError, restful.Restful[any]{
			Code: restful.Fail,
			Msg:  fmt.Sprintf("创建失败: %s", err.Error()),
			Data: nil,
		})
		return
	}
	c.JSON(http.StatusOK, restful.Restful[string]{
		Code: restful.Success,
		Msg:  "创建成功",
		Data: fmt.Sprintf("%s://%s/m/%s", config.Cfg.ShortURL.Protocol, config.Cfg.ShortURL.Host, shortURL.Encoded),
	})
}

func RedirectShortURL(c *gin.Context) {
	encode := c.Param("encoded")
	origin, err := services.NewShortURLService().GetOriginURL(c.Request.Context(), encode)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.Header("Cache-Control", "public, max-age=86400")
	expiresTime := time.Now().Add(24 * time.Hour).UTC().Format(time.RFC1123)
	c.Header("Expires", expiresTime)

	c.Redirect(http.StatusMovedPermanently, origin)
}
