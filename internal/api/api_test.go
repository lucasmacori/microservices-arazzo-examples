package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCatalogProductAndNotFound(t *testing.T) {
	s := httptest.NewServer(Handler("catalog")); defer s.Close()
	for _, tc := range []struct{ path string; want int }{{"/products/p-001", 200}, {"/products/nope", 404}} {
		res, err := http.Get(s.URL + tc.path); if err != nil { t.Fatal(err) }; res.Body.Close()
		if res.StatusCode != tc.want { t.Errorf("GET %s: got %d, want %d", tc.path, res.StatusCode, tc.want) }
	}
}

func TestCartAddsKnownProduct(t *testing.T) {
	catalog := httptest.NewServer(Handler("catalog")); defer catalog.Close()
	t.Setenv("CATALOG_URL", catalog.URL)
	cart := httptest.NewServer(Handler("cart")); defer cart.Close()
	res, err := http.Post(cart.URL+"/cart/items", "application/json", strings.NewReader(`{"productId":"p-001","quantity":2}`)); if err != nil { t.Fatal(err) }; defer res.Body.Close()
	if res.StatusCode != 201 { t.Fatalf("got %d, want 201", res.StatusCode) }
}

func TestCartRejectsInvalidQuantity(t *testing.T) {
	ts := httptest.NewServer(Handler("cart")); defer ts.Close()
	res, err := http.Post(ts.URL+"/cart/items", "application/json", strings.NewReader(`{"productId":"p-001","quantity":0}`)); if err != nil { t.Fatal(err) }; defer res.Body.Close()
	if res.StatusCode != 400 { t.Fatalf("got %d, want 400", res.StatusCode) }
}

func TestPaymentReturnsSimulatedTransaction(t *testing.T) {
	ts := httptest.NewServer(Handler("payment")); defer ts.Close()
	res, err := http.Post(ts.URL+"/payments", "application/json", strings.NewReader(`{"orderId":"o-1","amount":25,"method":"card"}`)); if err != nil { t.Fatal(err) }; defer res.Body.Close()
	if res.StatusCode != 200 { t.Fatalf("got %d, want 200", res.StatusCode) }
}
