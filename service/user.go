package service

import (
	"errors"
	"strings"
	"unicode/utf8"

	"library/model"
	"library/repository"

	"github.com/alexedwards/argon2id"
	"gorm.io/gorm"
)

type RegisterRecord struct {
	Username string `json:"username"`
	Password string `json:"password"`
	NickName string `json:"nickname"`
}

type UpdateNickname struct {
	NickName string `json:"nickname"`
}

type UpdatePassword struct {
	OldPassword string `json:"old_password"`
	Password    string `json:"password"`
}

func Register(req RegisterRecord) (string, error) {
	return createUser(req, model.RoleUser)
}

// CreateAdmin 只供内部初始化使用，不向注册接口开放角色参数。
func CreateAdmin(req RegisterRecord) (string, error) {
	return createUser(req, model.RoleAdmin)
}

func createUser(req RegisterRecord, role string) (string, error) {
	name := strings.TrimSpace(req.Username)
	nick := strings.TrimSpace(req.NickName)
	if name == "" {
		return "", ErrEmptyName
	}
	if nick == "" {
		nick = name
	}
	if utf8.RuneCountInString(name) > 50 || utf8.RuneCountInString(nick) > 50 {
		return "", ErrNameTooLong
	}
	if strings.TrimSpace(req.Password) == "" {
		return "", ErrInvalidPassword
	}
	hash, err := argon2id.CreateHash(req.Password, argon2id.DefaultParams)
	if err != nil {
		return "", err
	}
	user := model.User{
		UserName:     name,
		NickName:     nick,
		Role:         role,
		Status:       model.StatusActive,
		PasswordHash: hash,
	}
	if err := repository.CreateUser(&user); err != nil {
		return "", err
	}
	return name, nil
}

func checkStatus(user model.User) error {
	switch user.Status {
	case "", model.StatusActive: // 兼容旧用户的空状态
		return nil
	case model.StatusDisabled:
		return ErrUserDisabled
	default:
		return ErrInvalidUserStatus
	}
}

func Login(req RegisterRecord) (string, error) {
	name := strings.TrimSpace(req.Username)
	if name == "" || strings.TrimSpace(req.Password) == "" {
		return "", ErrLoginFailed
	}
	user, err := repository.UserByName(name)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", ErrLoginFailed
	}
	if err != nil {
		return "", err
	}
	if user.PasswordHash == "" {
		return "", ErrLoginFailed
	}
	match, err := argon2id.ComparePasswordAndHash(req.Password, user.PasswordHash)
	if err != nil {
		return "", err
	}
	if !match {
		return "", ErrLoginFailed
	}
	if err := checkStatus(user); err != nil {
		return "", err
	}
	sid, err := newSession(user.ID)
	if err != nil {
		return "", err
	}

	// 先创建会话再复查密码，避免错过并发改密时的 logoutAll。
	current, err := Authenticate(sid)
	if err != nil {
		Logout(sid)
		return "", err
	}
	if current.PasswordHash != user.PasswordHash {
		Logout(sid)
		return "", ErrLoginFailed
	}
	return sid, nil
}

func UpdateNick(id uint, req UpdateNickname) error {
	nickname := strings.TrimSpace(req.NickName)
	if nickname == "" {
		return ErrEmptyName
	}
	if utf8.RuneCountInString(nickname) > 50 {
		return ErrNameTooLong
	}
	return repository.UpdateNickname(id, nickname)
}

func UpdatePass(id uint, req UpdatePassword) error {
	if strings.TrimSpace(req.OldPassword) == "" || strings.TrimSpace(req.Password) == "" {
		return ErrInvalidPassword
	}
	user, err := repository.UserByID(id)
	if err != nil {
		return err
	}
	match, err := argon2id.ComparePasswordAndHash(req.OldPassword, user.PasswordHash)
	if err != nil {
		return err
	}
	if !match {
		return ErrOldPassword
	}
	hash, err := argon2id.CreateHash(req.Password, argon2id.DefaultParams)
	if err != nil {
		return err
	}
	err = repository.UpdatePassword(id, user.PasswordHash, hash)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrOldPassword
	}
	if err != nil {
		return err
	}
	logoutAll(id)
	return nil
}

func CheckIsAdmin(user model.User) error {
	stored, err := repository.UserByName(user.UserName)
	if err != nil {
		return err
	}
	if err := checkStatus(stored); err != nil {
		return err
	}
	if stored.Role != model.RoleAdmin {
		return ErrNotAdmin
	}
	return nil
}
