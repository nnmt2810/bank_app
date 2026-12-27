package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// setupTransfer: account 1 belongs to An (1000 VND), account 2 to Binh (0).
func setupTransfer(t *testing.T) (*gin.Engine, string, string) {
	t.Helper()
	r := newTestRouter(t)
	an := signUpAndLogin(t, r)["access_token"].(string)
	openAccount(t, r, an)

	user := gin.H{"email": "binh@test.com", "password": "secret123", "full_name": "Binh"}
	status, _ := call(t, r, "POST", "/users", user, "")
	expect(t, status, http.StatusCreated)
	status, body := call(t, r, "POST", "/auth/login", user, "")
	expect(t, status, http.StatusOK)
	binh := body["access_token"].(string)
	openAccount(t, r, binh)

	status, _ = call(t, r, "POST", "/accounts/1/deposit", gin.H{"amount": 1000}, an)
	expect(t, status, http.StatusOK)
	return r, an, binh
}

func transferBody(from, to, amount int) gin.H {
	return gin.H{"from_account_id": from, "to_account_id": to, "amount": amount, "currency": "VND"}
}

func checkBalance(t *testing.T, r *gin.Engine, bearer string, id int, want float64) {
	t.Helper()
	status, body := call(t, r, "GET", fmt.Sprintf("/accounts/%d", id), nil, bearer)
	expect(t, status, http.StatusOK)
	if body["balance"] != want {
		t.Fatalf("account %d balance = %v, want %v", id, body["balance"], want)
	}
}

func transferCount(t *testing.T) int {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM transfers").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// sendAsync is safe to call from a goroutine (it never stops the test).
func sendAsync(r *gin.Engine, bearer string, from, to, amount int) int {
	body := fmt.Sprintf(`{"from_account_id":%d,"to_account_id":%d,"amount":%d,"currency":"VND"}`, from, to, amount)
	req := httptest.NewRequest("POST", "/transfers", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+bearer)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec.Code
}

func TestTransfer(t *testing.T) {
	r, an, binh := setupTransfer(t)

	status, _ := call(t, r, "POST", "/transfers", transferBody(1, 2, 300), an)
	expect(t, status, http.StatusCreated)
	checkBalance(t, r, an, 1, 700)
	checkBalance(t, r, binh, 2, 300)
	if transferCount(t) != 1 || entryCount(t) != 3 { // 1 deposit + 2 transfer entries
		t.Fatal("want one transfer and three entries")
	}
}

func TestTransferErrors(t *testing.T) {
	r, an, binh := setupTransfer(t)
	status, _ := call(t, r, "POST", "/accounts", gin.H{"currency": "USD"}, an) // account 3
	expect(t, status, http.StatusCreated)

	cases := []struct {
		name   string
		bearer string
		body   gin.H
		want   int
	}{
		{"insufficient", an, transferBody(1, 2, 1001), http.StatusUnprocessableEntity},
		{"currency mismatch", an, transferBody(1, 3, 10), http.StatusUnprocessableEntity},
		{"same account", an, transferBody(1, 1, 10), http.StatusBadRequest},
		{"zero amount", an, transferBody(1, 2, 0), http.StatusBadRequest},
		{"not owner", binh, transferBody(1, 2, 10), http.StatusNotFound},
		{"missing destination", an, transferBody(1, 99, 10), http.StatusNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, _ := call(t, r, "POST", "/transfers", tc.body, tc.bearer)
			expect(t, status, tc.want)
		})
	}
	checkBalance(t, r, an, 1, 1000)
	checkBalance(t, r, binh, 2, 0)
	if transferCount(t) != 0 || entryCount(t) != 1 {
		t.Fatal("failed transfers must change nothing")
	}
}

func TestConcurrentTransfers(t *testing.T) {
	r, an, binh := setupTransfer(t)

	codes := make(chan int, 10)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes <- sendAsync(r, an, 1, 2, 300)
		}()
	}
	wg.Wait()
	close(codes)

	count := map[int]int{}
	for code := range codes {
		count[code]++
	}
	if count[http.StatusCreated] != 3 || count[http.StatusUnprocessableEntity] != 7 {
		t.Fatalf("results = %v, want 3 created and 7 rejected", count)
	}
	checkBalance(t, r, an, 1, 100)
	checkBalance(t, r, binh, 2, 900)
}

func TestOppositeTransfers(t *testing.T) {
	r, an, binh := setupTransfer(t)
	status, _ := call(t, r, "POST", "/accounts/2/deposit", gin.H{"amount": 1000}, binh)
	expect(t, status, http.StatusOK)

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		bearer, from, to := an, 1, 2
		if i%2 == 1 {
			bearer, from, to = binh, 2, 1
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			if code := sendAsync(r, bearer, from, to, 10); code != http.StatusCreated {
				t.Errorf("status = %d", code)
			}
		}()
	}
	wg.Wait()
	checkBalance(t, r, an, 1, 1000)
	checkBalance(t, r, binh, 2, 1000)
}