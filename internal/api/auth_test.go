package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sqlc "bank/internal/db/sqlc"
	"bank/internal/token"
	"bank/internal/store"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

const testSecret = "test-secret-that-is-at-least-32-bytes"

// newTestRouter rebuilds the test database, so every test starts empty.
func newTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	_ = godotenv.Load("../../.env")
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)

	// Safety: never wipe a database that is not a test database.
	if !strings.HasSuffix(pool.Config().ConnConfig.Database, "_test") {
		t.Fatal("TEST_DATABASE_URL must point to a database ending in _test")
	}
	if _, err := pool.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"); err != nil {
		t.Fatalf("reset schema: %v", err)
	}
	files, err := filepath.Glob("../db/migration/*.up.sql")
	if err != nil || len(files) == 0 {
		t.Fatal("no migration files found")
	}
	for _, file := range files {
		script, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(script)); err != nil {
			t.Fatalf("migrate %s: %v", file, err)
		}
	}
	return NewRouter(pool, sqlc.New(pool), token.NewMaker(testSecret), store.New(pool))
}

// call sends one request and returns the status and decoded JSON body.
func call(t *testing.T, r *gin.Engine, method, path string, body any, bearer string) (int, map[string]any) {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	out := map[string]any{}
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode response: %v", err)
		}
	}
	return rec.Code, out
}

func expect(t *testing.T, got, want int) {
	t.Helper()
	if got != want {
		t.Fatalf("status = %d, want %d", got, want)
	}
}

var newUser = gin.H{"email": "an@test.com", "password": "secret123", "full_name": "An"}

func signUpAndLogin(t *testing.T, r *gin.Engine) map[string]any {
	t.Helper()
	status, _ := call(t, r, "POST", "/users", newUser, "")
	expect(t, status, http.StatusCreated)
	status, body := call(t, r, "POST", "/auth/login", newUser, "")
	expect(t, status, http.StatusOK)
	return body
}

func TestSignUpAndLogin(t *testing.T) {
	r := newTestRouter(t)
	session := signUpAndLogin(t, r)

	status, me := call(t, r, "GET", "/users/me", nil, session["access_token"].(string))
	expect(t, status, http.StatusOK)
	if me["email"] != "an@test.com" {
		t.Fatalf("email = %v", me["email"])
	}
	if _, leaked := me["password_hash"]; leaked {
		t.Fatal("password_hash must not be returned")
	}
}

func TestSignUpErrors(t *testing.T) {
	r := newTestRouter(t)

	status, _ := call(t, r, "POST", "/users", gin.H{"email": "bad", "password": "1", "full_name": ""}, "")
	expect(t, status, http.StatusBadRequest)

	status, _ = call(t, r, "POST", "/users", newUser, "")
	expect(t, status, http.StatusCreated)
	status, _ = call(t, r, "POST", "/users", newUser, "")
	expect(t, status, http.StatusConflict)
}

func TestLoginFailures(t *testing.T) {
	r := newTestRouter(t)
	signUpAndLogin(t, r)

	status, wrong := call(t, r, "POST", "/auth/login", gin.H{"email": "an@test.com", "password": "wrongpass"}, "")
	expect(t, status, http.StatusUnauthorized)
	status, unknown := call(t, r, "POST", "/auth/login", gin.H{"email": "no@test.com", "password": "wrongpass"}, "")
	expect(t, status, http.StatusUnauthorized)
	if wrong["error"] != unknown["error"] {
		t.Fatal("both failures must return the same message")
	}
}

func TestInvalidAccessToken(t *testing.T) {
	r := newTestRouter(t)

	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   "1",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute)),
	}).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatal(err)
	}
	forged, err := token.NewMaker("another-secret-that-is-32-bytes-long").Create(1)
	if err != nil {
		t.Fatal(err)
	}

	for name, raw := range map[string]string{"missing": "", "expired": expired, "forged": forged} {
		t.Run(name, func(t *testing.T) {
			status, _ := call(t, r, "GET", "/users/me", nil, raw)
			expect(t, status, http.StatusUnauthorized)
		})
	}
}

func TestRefreshAndLogout(t *testing.T) {
	r := newTestRouter(t)
	session := signUpAndLogin(t, r)
	body := gin.H{"refresh_token": session["refresh_token"]}

	status, _ := call(t, r, "POST", "/auth/refresh", body, "")
	expect(t, status, http.StatusOK)
	status, _ = call(t, r, "POST", "/auth/logout", body, "")
	expect(t, status, http.StatusNoContent)
	status, _ = call(t, r, "POST", "/auth/refresh", body, "")
	expect(t, status, http.StatusUnauthorized)
}