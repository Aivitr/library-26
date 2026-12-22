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

func bindUserJSON(c *gin.Context, req any) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "JSON解析错误"})
		return false
	}
	return true
}

func Register(c *gin.Context) {
	var req service.RegisterRecord
	if !bindUserJSON(c, &req) {
		return
	}
	name, err := service.Register(req)
	if err != nil {
		userError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "注册成功", "username": name})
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
	if !bindUserJSON(c, &req) {
		return
	}
	sid, err := service.Login(req)
	if err != nil {
		userError(c, err)
		return
	}
	setSessionCookie(c, sid)
	c.JSON(http.StatusOK, gin.H{"message": "登录成功"})
}

func Logout(c *gin.Context) {
	if sid, err := c.Cookie(service.Cookie); err == nil {
		service.Logout(sid)
	}
	setSessionCookie(c, "")
	c.JSON(http.StatusOK, gin.H{"message": "退出登录成功"})
}

func UpdateProfile(c *gin.Context) {
	var req service.UpdateNickname
	if !bindUserJSON(c, &req) {
		return
	}
	if err := service.UpdateNick(c.GetUint("user_id"), req); err != nil {
		userError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "更新昵称成功", "nickname": strings.TrimSpace(req.NickName)})
}

func UpdatePassword(c *gin.Context) {
	var req service.UpdatePassword
	if !bindUserJSON(c, &req) {
		return
	}
	if err := service.UpdatePass(c.GetUint("user_id"), req); err != nil {
		userError(c, err)
		return
	}
	setSessionCookie(c, "")
	c.JSON(http.StatusOK, gin.H{"message": "密码修改成功，请重新登录"})
}
