package service

import (
	"errors"
	"testing"

	"library/model"
	"library/repository"

	"github.com/alexedwards/argon2id"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func setupLoginDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(mysql.New(mysql.Config{SkipInitializeWithVersion: true}),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	repository.Init(db)
	t.Cleanup(func() {
		repository.Init(nil)
		conn.Close()
	})
	return db
}

func TestLoginRechecksPassword(t *testing.T) {
	const userID = 101
	hasSession := func() bool {
		sessionsMu.Lock()
		defer sessionsMu.Unlock()
		for _, s := range sessions {
			if s.userID == userID {
				return true
			}
		}
		return false
	}
	req := RegisterRecord{Username: "reader", Password: "old-password"}
	hash, err := argon2id.CreateHash(req.Password, argon2id.DefaultParams)
	if err != nil {
		t.Fatal(err)
	}
	readErr := errors.New("user lookup failed")
	for _, tc := range []struct {
		name        string
		currentHash string
		queryErr    error
		wantErr     error
	}{
		{"unchanged", hash, nil, nil},
		{"password changed during login", "new-hash", nil, ErrLoginFailed},
		{"recheck failed", hash, readErr, readErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := setupLoginDB(t)
			t.Cleanup(func() { logoutAll(userID) })
			reads := 0
			err := db.Callback().Query().After("gorm:query").Register("test:login", func(tx *gorm.DB) {
				reads++
				user := tx.Statement.Dest.(*model.User)
				user.ID = userID
				if reads == 1 {
					user.PasswordHash = hash
					return
				}
				// 若在创建会话前复查，改密仍可能在复查后、创建会话前完成。
				if !hasSession() {
					t.Error("password rechecked before session creation")
				}
				user.PasswordHash = tc.currentHash
				tx.AddError(tc.queryErr)
			})
			if err != nil {
				t.Fatal(err)
			}

			sid, err := Login(req)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Login error = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr == nil {
				if id, ok := sessionUserID(sid); !ok || id != userID {
					t.Fatal("successful login did not create a valid session")
				}
				return
			}
			if sid != "" {
				t.Fatal("failed login returned a session ID")
			}
			if hasSession() {
				t.Fatal("failed login left a session in the store")
			}
		})
	}
}
