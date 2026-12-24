package handler

import (
	"errors"
	"net/http"
	"strings"

	"library/service"

	"github.com/gin-gonic/gin"
)

func userError(c *gin.Context, err error) {
	var status int
	switch {
	case errors.Is(err, service.ErrEmptyName), errors.Is(err, service.ErrNameTooLong),
		errors.Is(err, service.ErrInvalidPassword), errors.Is(err, service.ErrOldPassword):
		status = http.StatusBadRequest
	case errors.Is(err, service.ErrLoginFailed), errors.Is(err, service.ErrSessionInvalid):
		status = http.StatusUnauthorized
	case errors.Is(err, service.ErrUserDisabled), errors.Is(err, service.ErrInvalidUserStatus),
		errors.Is(err, service.ErrNotAdmin):
		status = http.StatusForbidden
	case errors.Is(err, service.ErrUsernameTaken):
		status = http.StatusConflict
	default:
		_ = c.Error(err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": "服务器内部错误"})
		return
	}
	c.AbortWithStatusJSON(status, gin.H{"message": err.Error()})
}

func Register(c *gin.Context) {
	var req service.RegisterRecord

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, gin.H{
			"message": "JSON解析错误",
		})
		return
	}

	name, err := service.Register(req)
	if err != nil {
		if errors.Is(err, service.ErrEmptyName) || errors.Is(err, service.ErrNameTooLong) ||
			errors.Is(err, service.ErrInvalidPassword) {
			c.JSON(400, gin.H{
				"message": err.Error(),
			})
			return
		}

		if errors.Is(err, service.ErrUsernameTaken) {
			c.JSON(409, gin.H{
				"message": err.Error(),
			})
			return
		}

		_ = c.Error(err)
		c.JSON(500, gin.H{
			"message": "服务器内部错误",
		})
		return
	}

	c.JSON(201, gin.H{
		"message":  "注册成功",
		"username": name,
	})
}

func setSessionCookie(c *gin.Context, sid string) {
	maxAge := int(service.SessionTTL.Seconds())
	if sid == "" {
		maxAge = -1
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(service.Cookie, sid, maxAge, "/", "", c.Request.TLS != nil, true)
}

func Login(c *gin.Context) {
	var req service.RegisterRecord

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, gin.H{
			"message": "JSON解析错误",
		})
		return
	}

	sid, err := service.Login(req)
	if err != nil {
		if errors.Is(err, service.ErrLoginFailed) || errors.Is(err, service.ErrSessionInvalid) {
			c.JSON(401, gin.H{
				"message": err.Error(),
			})
			return
		}

		if errors.Is(err, service.ErrUserDisabled) || errors.Is(err, service.ErrInvalidUserStatus) {
			c.JSON(403, gin.H{
				"message": err.Error(),
			})
			return
		}

		_ = c.Error(err)
		c.JSON(500, gin.H{
			"message": "服务器内部错误",
		})
		return
	}

	setSessionCookie(c, sid)
	c.JSON(200, gin.H{
		"message": "登录成功",
	})
}

func Logout(c *gin.Context) {
	if sid, err := c.Cookie(service.Cookie); err == nil {
		service.Logout(sid)
	}
	setSessionCookie(c, "")
	c.JSON(200, gin.H{
		"message": "退出登录成功",
	})
}

func UpdateProfile(c *gin.Context) {
	userID := c.GetUint("user_id")
	if userID == 0 {
		c.JSON(401, gin.H{
			"message": "请先登录",
		})
		return
	}

	var req service.UpdateNickname

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, gin.H{
			"message": "JSON解析错误",
		})
		return
	}

	err = service.UpdateNick(userID, req)
	if err != nil {
		if errors.Is(err, service.ErrEmptyName) || errors.Is(err, service.ErrNameTooLong) {
			c.JSON(400, gin.H{
				"message": err.Error(),
			})
			return
		}

		_ = c.Error(err)
		c.JSON(500, gin.H{
			"message": "服务器内部错误",
		})
		return
	}

	c.JSON(200, gin.H{
		"message":  "更新昵称成功",
		"nickname": strings.TrimSpace(req.NickName),
	})
}

func UpdatePassword(c *gin.Context) {
	userID := c.GetUint("user_id")
	if userID == 0 {
		c.JSON(401, gin.H{
			"message": "请先登录",
		})
		return
	}

	var req service.UpdatePassword

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, gin.H{
			"message": "JSON解析错误",
		})
		return
	}

	err = service.UpdatePass(userID, req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidPassword) || errors.Is(err, service.ErrOldPassword) {
			c.JSON(400, gin.H{
				"message": err.Error(),
			})
			return
		}

		_ = c.Error(err)
		c.JSON(500, gin.H{
			"message": "服务器内部错误",
		})
		return
	}

	setSessionCookie(c, "")
	c.JSON(200, gin.H{
		"message": "密码修改成功，请重新登录",
	})
}
