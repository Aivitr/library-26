package service

import (
	"sync"
	"testing"
	"time"
)

func TestSessionExpiry(t *testing.T) {
	sessionsMu.Lock()
	sessions["expired"] = session{userID: 1, expiresAt: time.Now().Add(-time.Second)}
	sessionsMu.Unlock()
	if _, ok := sessionUserID("expired"); ok {
		t.Fatal("expired session accepted")
	}
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	if _, ok := sessions["expired"]; ok {
		t.Fatal("expired session retained")
	}
}

func TestSessionIsolation(t *testing.T) {
	var wg sync.WaitGroup
	for id := uint(1); id <= 32; id++ {
		wg.Go(func() {
			first, err := newSession(id)
			if err != nil {
				t.Error(err)
				return
			}
			second, err := newSession(id)
			if err != nil {
				t.Error(err)
				return
			}
			Logout(first)
			if _, ok := sessionUserID(first); ok {
				t.Error("session survived logout")
			}
			if got, ok := sessionUserID(second); !ok || got != id {
				t.Errorf("unexpected session owner %d, want %d", got, id)
			}
			logoutAll(id)
			if _, ok := sessionUserID(second); ok {
				t.Error("session survived password change")
			}
		})
	}
	wg.Wait()
}
