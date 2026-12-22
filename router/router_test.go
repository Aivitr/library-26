package router

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUnauthenticatedRequests(t *testing.T) {
	r := Router()
	for _, tc := range []struct {
		method, route, body string
		want                int
	}{
		{"POST", "/library/user/register", `{"username":"reader","password":" "}`, 400},
		{"POST", "/library/user/register", `{"password":"example"}`, 400},
		{"POST", "/library/user/login", `{}`, 401},
		{"POST", "/library/user/login", `{`, 400},
		{"PATCH", "/library/user/profile", `{}`, 401},
		{"PATCH", "/library/user/password", `{}`, 401},
		{"POST", "/api/users/me/borrows", `{}`, 401},
		{"POST", "/api/users/me/borrows/return", `{}`, 401},
		{"GET", "/api/users/me/borrows/current", "", 401},
		{"GET", "/api/users/me/borrows/history", "", 401},
	} {
		t.Run(tc.method+" "+tc.route, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.route, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(w, req)
			if w.Code != tc.want || !json.Valid(w.Body.Bytes()) || w.Header().Get("Set-Cookie") != "" {
				t.Fatalf("want %d and one JSON response without cookies, got %d %s", tc.want, w.Code, w.Body)
			}
		})
	}
}
