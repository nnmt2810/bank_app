package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func openAccount(t *testing.T, r *gin.Engine, bearer string) {
	t.Helper()
	status, _ := call(t, r, "POST", "/accounts", gin.H{"currency": "VND"}, bearer)
	expect(t, status, http.StatusCreated)
}

func balance(t *testing.T, r *gin.Engine, bearer string) float64 {
	t.Helper()
	status, body := call(t, r, "GET", "/accounts/1", nil, bearer)
	expect(t, status, http.StatusOK)
	return body["balance"].(float64)
}

func entryCount(t *testing.T) int {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM entries").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestAccountsAndDeposit(t *testing.T) {
	r := newTestRouter(t)
	bearer := signUpAndLogin(t, r)["access_token"].(string)
	openAccount(t, r, bearer)

	status, _ := call(t, r, "POST", "/accounts", gin.H{"currency": "VND"}, bearer)
	expect(t, status, http.StatusConflict)

	status, list := call(t, r, "GET", "/accounts", nil, bearer)
	expect(t, status, http.StatusOK)
	if len(list["accounts"].([]any)) != 1 {
		t.Fatal("want exactly one account")
	}

	for _, amount := range []any{0, -5, 1.5, maxDeposit + 1} {
		status, _ = call(t, r, "POST", "/accounts/1/deposit", gin.H{"amount": amount}, bearer)
		expect(t, status, http.StatusBadRequest)
	}

	status, _ = call(t, r, "POST", "/accounts/1/deposit", gin.H{"amount": 500}, bearer)
	expect(t, status, http.StatusOK)
	if balance(t, r, bearer) != 500 || entryCount(t) != 1 {
		t.Fatal("want balance 500 and one entry")
	}
}

func TestOtherUsersAccount(t *testing.T) {
	r := newTestRouter(t)
	owner := signUpAndLogin(t, r)["access_token"].(string)
	openAccount(t, r, owner)

	other := gin.H{"email": "binh@test.com", "password": "secret123", "full_name": "Binh"}
	status, _ := call(t, r, "POST", "/users", other, "")
	expect(t, status, http.StatusCreated)
	status, body := call(t, r, "POST", "/auth/login", other, "")
	expect(t, status, http.StatusOK)
	intruder := body["access_token"].(string)

	status, _ = call(t, r, "GET", "/accounts/1", nil, intruder)
	expect(t, status, http.StatusNotFound)
	status, _ = call(t, r, "POST", "/accounts/1/deposit", gin.H{"amount": 500}, intruder)
	expect(t, status, http.StatusNotFound)

	if balance(t, r, owner) != 0 || entryCount(t) != 0 {
		t.Fatal("account must be unchanged")
	}
}

func TestConcurrentDeposits(t *testing.T) {
	r := newTestRouter(t)
	bearer := signUpAndLogin(t, r)["access_token"].(string)
	openAccount(t, r, bearer)

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() { // each deposit runs in its own goroutine
			defer wg.Done()
			req := httptest.NewRequest("POST", "/accounts/1/deposit", strings.NewReader(`{"amount":100}`))
			req.Header.Set("Authorization", "Bearer "+bearer)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Errorf("status = %d", rec.Code)
			}
		}()
	}
	wg.Wait() // wait for all 10

	if balance(t, r, bearer) != 1000 || entryCount(t) != 10 {
		t.Fatal("want balance 1000 and ten entries")
	}
}