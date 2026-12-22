package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"

	"library/model"
	"library/repository"

	"gorm.io/gorm"
)

const (
	Cookie     = "session_id"
	SessionTTL = 2 * time.Hour
)

type session struct {
	userID    uint
	expiresAt time.Time
	timer     *time.Timer
}

var (
	sessionsMu sync.Mutex
	sessions   = make(map[string]session)
)

func newSession(userID uint) (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	sid := hex.EncodeToString(b[:])
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	// 即使客户端不再发送请求，也能释放过期会话。
	sessions[sid] = session{
		userID:    userID,
		expiresAt: time.Now().Add(SessionTTL),
		timer:     time.AfterFunc(SessionTTL, func() { Logout(sid) }),
	}
	return sid, nil
}

func sessionUserID(sid string) (uint, bool) {
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	s, ok := sessions[sid]
	if !ok || !time.Now().Before(s.expiresAt) {
		removeSessionLocked(sid)
		return 0, false
	}
	return s.userID, true
}

// 每次鉴权读取当前状态和角色，禁用用户或回收权限后立即生效。
func Authenticate(sid string) (model.User, error) {
	id, ok := sessionUserID(sid)
	if !ok {
		return model.User{}, ErrSessionInvalid
	}
	user, err := repository.UserByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		Logout(sid)
		return model.User{}, ErrSessionInvalid
	}
	if err != nil {
		return model.User{}, err
	}
	if err := checkStatus(user); err != nil {
		Logout(sid)
		return model.User{}, err
	}
	return user, nil
}

func Logout(sid string) {
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	removeSessionLocked(sid)
}

func removeSessionLocked(sid string) {
	if timer := sessions[sid].timer; timer != nil {
		timer.Stop()
	}
	delete(sessions, sid)
}

func logoutAll(userID uint) {
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	for sid, s := range sessions {
		if s.userID == userID {
			removeSessionLocked(sid)
		}
	}
}
