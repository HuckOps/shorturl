package handlers

import (
	"fmt"
	"net/http"
	"net/url"
	"shoturl/config"
	"shoturl/services"
	"shoturl/utils/restful"
	"strconv"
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
		c.JSON(http.StatusInternalServerError, restful.Restful[any]{
			Code: restful.Fail,
			Msg:  "无效的token",
			Data: nil,
		})
		return
	}

	verifierInfo, ok := verifier.(oidc.IDToken)
	if !ok {
		c.JSON(http.StatusInternalServerError, restful.Restful[any]{
			Code: restful.Fail,
			Msg:  "无效的token",
			Data: nil,
		})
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
		c.JSON(http.StatusInternalServerError, restful.Restful[any]{
			Code: restful.Fail,
			Msg:  fmt.Sprintf("获取失败: %s", err.Error()),
			Data: nil,
		})
		return
	}

	c.Header("Cache-Control", "public, max-age=86400")
	expiresTime := time.Now().Add(24 * time.Hour).UTC().Format(time.RFC1123)
	c.Header("Expires", expiresTime)

	c.Redirect(http.StatusMovedPermanently, origin)
}

type ShortURLItem struct {
	ID        uint      `json:"id"`
	Origin    string    `json:"origin"`
	ShortURL  string    `json:"shortURL"`
	CreatedAt time.Time `json:"createdAt"`
	Enabled   bool      `json:"enabled"`
}

func GetShortURLsByUserIDPagination(c *gin.Context) {
	verifier, ok := c.Get("verifier")
	if !ok {
		c.JSON(http.StatusInternalServerError, restful.Restful[any]{
			Code: restful.Fail,
			Msg:  "无效的token",
			Data: nil,
		})
		return
	}
	verifierInfo, ok := verifier.(oidc.IDToken)
	if !ok {
		c.JSON(http.StatusInternalServerError, restful.Restful[any]{
			Code: restful.Fail,
			Msg:  "无效的token",
			Data: nil,
		})
		return
	}
	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("pageSize", "10")

	pageInt, err1 := strconv.Atoi(page)
	pageSizeInt, err2 := strconv.Atoi(pageSize)
	if err1 != nil || err2 != nil {
		c.JSON(http.StatusBadRequest, restful.Restful[any]{
			Code: restful.Fail,
			Msg:  "参数错误",
			Data: nil,
		})
		return
	}

	svc := services.NewShortURLService()
	total, urls, err := svc.GetShortURLsByUserIDPagination(c, verifierInfo.Subject, pageInt, pageSizeInt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, restful.Restful[any]{
			Code: restful.Fail,
			Msg:  fmt.Sprintf("获取失败: %s", err.Error()),
			Data: nil,
		})
		return
	}
	items := make([]ShortURLItem, 0, len(urls))
	for _, url := range urls {
		items = append(items, ShortURLItem{
			ID:        url.ID,
			Origin:    url.Origin,
			ShortURL:  fmt.Sprintf("%s://%s/m/%s", config.Cfg.ShortURL.Protocol, config.Cfg.ShortURL.Host, url.Encoded),
			CreatedAt: url.CreatedAt,
			Enabled:   url.Enabled,
		})
	}

	c.JSON(http.StatusOK, restful.Restful[restful.Pagination[ShortURLItem]]{
		Code: restful.Success,
		Msg:  "获取成功",
		Data: restful.Pagination[ShortURLItem]{
			Total: total,
			Items: items,
		},
	})
}

type UpdateShortURLRequest struct {
	Enabled bool `json:"enabled"`
}

func UpdateShortURLStatus(c *gin.Context) {
	id := c.Param("id")

	verifier, ok := c.Get("verifier")
	if !ok {
		c.JSON(http.StatusInternalServerError, restful.Restful[any]{
			Code: restful.Fail,
			Msg:  "无效的token",
			Data: nil,
		})
		return
	}
	verifierInfo, ok := verifier.(oidc.IDToken)
	if !ok {
		c.JSON(http.StatusInternalServerError, restful.Restful[any]{
			Code: restful.Fail,
			Msg:  "无效的token",
			Data: nil,
		})
		return
	}

	req := UpdateShortURLRequest{}
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, restful.Restful[any]{
			Code: restful.Fail,
			Msg:  "参数错误",
			Data: nil,
		})
		return
	}

	svc := services.NewShortURLService()
	if err := svc.SwitchShortURLStatus(c, verifierInfo.Subject, id, req.Enabled); err != nil {
		c.JSON(http.StatusInternalServerError, restful.Restful[any]{
			Code: restful.Fail,
			Msg:  fmt.Sprintf("更新失败: %s", err.Error()),
			Data: nil,
		})
		return
	}
	c.JSON(http.StatusOK, restful.Restful[any]{
		Code: restful.Success,
		Msg:  "更新成功",
		Data: nil,
	})
}
