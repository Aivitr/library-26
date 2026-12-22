package handler

import (
	"net/http"

	"library/service"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		sid, err := c.Cookie(service.Cookie)
		if err != nil || sid == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "请先登录"})
			return
		}
		user, err := service.Authenticate(sid)
		if err != nil {
			userError(c, err)
			return
		}
		c.Set("user_id", user.ID)
		c.Set("role", user.Role)
		c.Next()
	}
}
