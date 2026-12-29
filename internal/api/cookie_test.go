package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func send(r *gin.Engine, path string, cookie *http.Cookie, csrf bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", path, nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	if csrf {
		req.Header.Set(csrfHeader, "1")
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestCookieSession(t *testing.T) {
	r := newTestRouter(t)
	status, _ := call(t, r, "POST", "/users", newUser, "")
	expect(t, status, http.StatusCreated)

	req := httptest.NewRequest("POST", "/auth/login",
		strings.NewReader(`{"email":"an@test.com","password":"secret123"}`))
	login := httptest.NewRecorder()
	r.ServeHTTP(login, req)
	expect(t, login.Code, http.StatusOK)
	if strings.Contains(login.Body.String(), "refresh_token") {
		t.Fatal("refresh token must not be in the body")
	}
	cookies := login.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	ck := cookies[0]
	if !ck.HttpOnly || !ck.Secure || ck.SameSite != http.SameSiteStrictMode ||
		ck.Path != "/auth" || ck.MaxAge != int(refreshTTL.Seconds()) {
		t.Fatalf("wrong cookie attributes: %+v", ck)
	}

	expect(t, send(r, "/auth/refresh", ck, true).Code, http.StatusOK)
	expect(t, send(r, "/auth/refresh", ck, false).Code, http.StatusForbidden)
	expect(t, send(r, "/auth/logout", ck, false).Code, http.StatusForbidden)
	expect(t, send(r, "/auth/refresh", nil, true).Code, http.StatusUnauthorized)

	out := send(r, "/auth/logout", ck, true)
	expect(t, out.Code, http.StatusNoContent)
	cleared := out.Result().Cookies()
	if len(cleared) != 1 || cleared[0].MaxAge >= 0 {
		t.Fatal("logout must clear the cookie")
	}
	expect(t, send(r, "/auth/refresh", ck, true).Code, http.StatusUnauthorized)
}