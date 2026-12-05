// Package clients talks to the other Cravo services over HTTP.
package clients

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// CartItem / Fee / Cart mirror fastapi/data/CartSchema.py.
type CartItem struct {
	ProductID   string  `json:"product_id"`
	ProductName string  `json:"product_name"`
	Quantity    int32   `json:"quantity"`
	Price       float64 `json:"price"`
}

type Fee struct {
	Total       float64 `json:"total"`
	PlatformFee float64 `json:"platform_fee"`
	Surge       float64 `json:"surge"`
	Delivery    float64 `json:"delivery"`
	Tax         float64 `json:"tax"`
	Discount    float64 `json:"discount"`
	Final       float64 `json:"final"`
}

type Cart struct {
	UserID string     `json:"user_id"`
	Items  []CartItem `json:"items"`
	Fee    Fee        `json:"fee"`
	Coupon string     `json:"coupon"`
}

var httpClient = &http.Client{Timeout: 5 * time.Second}

func catalogURL() string {
	if u := os.Getenv("CATALOG_URL"); u != "" {
		return u
	}
	return "http://localhost:8000"
}

// call forwards the customer's own auth cookie, so the catalog service sees
// the same user and applies its own checks; no service-to-service secret needed.
func call(method, path, authToken string) (*http.Response, error) {
	req, err := http.NewRequest(method, catalogURL()+path, nil)
	if err != nil {
		return nil, err
	}
	req.AddCookie(&http.Cookie{Name: "auth", Value: authToken})
	return httpClient.Do(req)
}

// FetchCart returns the logged in user's cart, priced by the catalog service.
func FetchCart(authToken string) (*Cart, error) {
	resp, err := call(http.MethodGet, "/cart", authToken)
	if err != nil {
		return nil, fmt.Errorf("catalog service unreachable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("catalog service returned %d for /cart", resp.StatusCode)
	}
	var cart Cart
	if err := json.NewDecoder(resp.Body).Decode(&cart); err != nil {
		return nil, fmt.Errorf("could not read cart: %w", err)
	}
	return &cart, nil
}

// ClearCart empties the cart after the order has been created.
func ClearCart(authToken string) error {
	resp, err := call(http.MethodDelete, "/cart", authToken)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}
