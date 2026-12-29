package api

import (
	"fmt"
	"net/http"
	"testing"
)

func TestHistory(t *testing.T) {
	r, an, binh := setupTransfer(t) // account 1 already has one deposit

	status, empty := call(t, r, "GET", "/accounts/2/entries", nil, binh)
	expect(t, status, http.StatusOK)
	if len(empty["entries"].([]any)) != 0 || empty["next_before_id"] != nil {
		t.Fatalf("want an empty list, got %v", empty)
	}

	for i := 0; i < 4; i++ {
		status, _ = call(t, r, "POST", "/transfers", transferBody(1, 2, 10), an)
		expect(t, status, http.StatusCreated)
	}

	// 5 entries with limit 2 give pages of 2, 2 and 1.
	var all []map[string]any
	path := "/accounts/1/entries?limit=2"
	for pages := 0; pages < 5; pages++ {
		status, body := call(t, r, "GET", path, nil, an)
		expect(t, status, http.StatusOK)
		for _, e := range body["entries"].([]any) {
			all = append(all, e.(map[string]any))
		}
		if body["next_before_id"] == nil {
			break
		}
		path = fmt.Sprintf("/accounts/1/entries?limit=2&before_id=%.0f", body["next_before_id"])
	}

	if len(all) != 5 {
		t.Fatalf("got %d entries, want 5", len(all))
	}
	for i := 1; i < len(all); i++ {
		if all[i]["id"].(float64) >= all[i-1]["id"].(float64) {
			t.Fatal("entries must be newest first without duplicates")
		}
	}
	if all[0]["amount"] != -10.0 || all[0]["counterparty_account_id"] != 2.0 {
		t.Fatalf("wrong transfer entry: %v", all[0])
	}
	if all[4]["amount"] != 1000.0 || all[4]["counterparty_account_id"] != nil {
		t.Fatalf("wrong deposit entry: %v", all[4])
	}

	status, body := call(t, r, "GET", "/accounts/2/entries", nil, binh)
	expect(t, status, http.StatusOK)
	first := body["entries"].([]any)[0].(map[string]any)
	if first["amount"] != 10.0 || first["counterparty_account_id"] != 1.0 {
		t.Fatalf("wrong recipient entry: %v", first)
	}
}

func TestHistoryErrors(t *testing.T) {
	r, an, binh := setupTransfer(t)

	status, _ := call(t, r, "GET", "/accounts/1/entries", nil, binh)
	expect(t, status, http.StatusNotFound)

	for _, query := range []string{"limit=0", "limit=101", "limit=abc", "before_id=0"} {
		status, _ = call(t, r, "GET", "/accounts/1/entries?"+query, nil, an)
		expect(t, status, http.StatusBadRequest)
	}
}