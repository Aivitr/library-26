package handler

import (
	"crypto/subtle"
	"net/http"
	"os"

	"library/model"
	"library/response"
	"library/service"

	"github.com/gin-gonic/gin"
)


func loadSession(c *gin.Context) bool {
	sid, err := c.Cookie(service.Cookie)
	if err != nil || sid == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "请先登录"})
		return false
	}
	user, err := service.Authenticate(sid)
	if err != nil {
		userError(c, err)
		return false
	}
	c.Set("user_id", user.ID)
	c.Set("role", user.Role)
	return true
}

// RequireBookAdmin 兼容原有 Bearer 令牌和新接入的管理员登录会话。
// 显式传入 Authorization 时只校验该凭据。普通读者的借还书操作仍必须使用 Cookie。
func RequireBookAdmin(c *gin.Context) {
	if auth := c.GetHeader("Authorization"); auth != "" {
		token := os.Getenv("BOOK_ADMIN_TOKEN")
		if token == "" {
			response.Fail(c, http.StatusServiceUnavailable, "未配置图书管理令牌")
			return
		}
		if subtle.ConstantTimeCompare([]byte(auth), []byte("Bearer "+token)) != 1 {
			response.Fail(c, http.StatusUnauthorized, "图书管理令牌无效")
			return
		}
	} else {
		if !loadSession(c) {
			return
		}
		if c.GetString("role") != model.RoleAdmin {
			userError(c, service.ErrNotAdmin)
			return
		}
	}
	c.Next()
}
