package service

import (
	"errors"

	"library/repository"
)

var (
	ErrEmptyName         = errors.New("用户名或昵称不能为空")
	ErrNameTooLong       = errors.New("用户名和昵称不能超过50个字符")
	ErrInvalidPassword   = errors.New("密码不能为空")
	ErrOldPassword       = errors.New("原密码输入错误")
	ErrLoginFailed       = errors.New("用户名或密码错误")
	ErrUserDisabled      = errors.New("用户已被禁用")
	ErrInvalidUserStatus = errors.New("用户状态不合法")
	ErrNotAdmin          = errors.New("需要管理员权限")
	ErrSessionInvalid    = errors.New("登录状态失效，请重新登录")
	ErrUsernameTaken     = repository.ErrUsernameTaken
	ErrBookUnavailable   = repository.ErrBookUnavailable
	ErrRecordNotFound    = repository.ErrRecordNotFound
)
