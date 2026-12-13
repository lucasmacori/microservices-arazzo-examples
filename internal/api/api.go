package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
)

type Product struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type Item struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

type PaymentRequest struct {
	OrderID string  `json:"orderId"`
	Amount  float64 `json:"amount"`
	Method  string  `json:"method"`
}

var products = map[string]Product{
	"p-001": {ID: "p-001", Name: "Café en grains", Price: 12.50},
	"p-002": {ID: "p-002", Name: "Thé vert", Price: 8.25},
}

func Handler(service string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok", "service": service}) })
	mux.HandleFunc("GET /openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		data, err := os.ReadFile("contracts/" + service + ".yaml")
		if err != nil { http.Error(w, "contract unavailable", http.StatusInternalServerError); return }
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(data)
	})
	switch service {
	case "catalog":
		mux.HandleFunc("GET /products", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, map[string][]Product{"items": {products["p-001"], products["p-002"]}}) })
		mux.HandleFunc("GET /products/{productId}", func(w http.ResponseWriter, r *http.Request) {
			p, ok := products[r.PathValue("productId")]
			if !ok { writeJSON(w, 404, map[string]string{"error": "product not found"}); return }
			writeJSON(w, 200, p)
		})
	case "cart":
		mux.HandleFunc("POST /cart/items", addToCart)
	case "payment":
		mux.HandleFunc("POST /payments", processPayment)
	}
	return mux
}

func addToCart(w http.ResponseWriter, r *http.Request) {
	var item Item
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil || item.ProductID == "" || item.Quantity < 1 {
		writeJSON(w, 400, map[string]string{"error": "productId and positive quantity are required"}); return
	}
	base := strings.TrimRight(os.Getenv("CATALOG_URL"), "/")
	if base == "" { base = "http://localhost:8081" }
	resp, err := http.Get(base + "/products/" + item.ProductID)
	if err != nil { writeJSON(w, 502, map[string]string{"error": "catalog unavailable"}); return }
	defer resp.Body.Close()
	if resp.StatusCode != 200 { writeJSON(w, 404, map[string]string{"error": "product not found"}); return }
	var p Product
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil { writeJSON(w, 502, map[string]string{"error": "invalid catalog response"}); return }
	writeJSON(w, 201, map[string]any{"productId": p.ID, "quantity": item.Quantity, "total": p.Price * float64(item.Quantity)})
}

func processPayment(w http.ResponseWriter, r *http.Request) {
	var req PaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.OrderID == "" || req.Amount <= 0 || req.Method != "card" {
		writeJSON(w, 400, map[string]string{"error": "orderId, positive amount and method=card are required"}); return
	}
	writeJSON(w, 200, map[string]any{"status": "accepted", "transactionId": fmt.Sprintf("tx-%s", req.OrderID)})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func Listen(service, defaultPort string) error {
	port := os.Getenv("PORT")
	if port == "" { port = defaultPort }
	if _, err := strconv.Atoi(port); err != nil { return fmt.Errorf("invalid PORT %q", port) }
	return http.ListenAndServe(":"+port, Handler(service))
}
