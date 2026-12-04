package order

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/mercadopago/sdk-go/pkg/config"
	"github.com/mercadopago/sdk-go/pkg/internal/httpclient"
)

// splitWireMock returns a config whose requester captures the outgoing request
// and answers with a minimal successful order response.
func splitWireMock(t *testing.T, captured **http.Request) *config.Config {
	t.Helper()
	return &config.Config{
		Requester: &httpclient.Mock{
			DoMock: func(req *http.Request) (*http.Response, error) {
				*captured = req
				body := `{"id": "ord_123", "status": "processing"}`
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(body)),
					Header:     make(http.Header),
				}, nil
			},
		},
	}
}

func TestCreateSplitRulesFixedAmountType(t *testing.T) {
	var captured *http.Request
	cfg := splitWireMock(t, &captured)
	c := NewClient(cfg)

	_, err := c.Create(context.Background(), Request{
		Type:        "online",
		TotalAmount: "100.00",
		Config: &ConfigRequest{
			SplitRules: &SplitRulesConfigRequest{
				AmountType: "fixed",
			},
		},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if captured == nil {
		t.Fatal("request was not captured")
	}
	if captured.Method != http.MethodPost {
		t.Errorf("method = %v, want POST", captured.Method)
	}
	if captured.URL.Path != "/v1/orders" {
		t.Errorf("path = %v, want /v1/orders", captured.URL.Path)
	}

	var got map[string]any
	if err := json.NewDecoder(captured.Body).Decode(&got); err != nil {
		t.Fatalf("decode body error = %v", err)
	}
	configBody, ok := got["config"].(map[string]any)
	if !ok {
		t.Fatalf("config missing from body: %v", got)
	}
	splitRules, ok := configBody["split_rules"].(map[string]any)
	if !ok {
		t.Fatalf("config.split_rules missing from body: %v", configBody)
	}
	if splitRules["amount_type"] != "fixed" {
		t.Errorf("config.split_rules.amount_type = %v, want fixed", splitRules["amount_type"])
	}
	if got["total_amount"] != "100.00" {
		t.Errorf("total_amount = %v, want 100.00", got["total_amount"])
	}
}

func TestCreateSplitRulesPercentageAmountType(t *testing.T) {
	var captured *http.Request
	cfg := splitWireMock(t, &captured)
	c := NewClient(cfg)

	_, err := c.Create(context.Background(), Request{
		Type:        "online",
		TotalAmount: "100.00",
		Config: &ConfigRequest{
			SplitRules: &SplitRulesConfigRequest{
				AmountType: "percentage",
			},
		},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if captured == nil {
		t.Fatal("request was not captured")
	}
	if captured.Method != http.MethodPost {
		t.Errorf("method = %v, want POST", captured.Method)
	}
	if captured.URL.Path != "/v1/orders" {
		t.Errorf("path = %v, want /v1/orders", captured.URL.Path)
	}

	var got map[string]any
	if err := json.NewDecoder(captured.Body).Decode(&got); err != nil {
		t.Fatalf("decode body error = %v", err)
	}
	configBody, ok := got["config"].(map[string]any)
	if !ok {
		t.Fatalf("config missing from body: %v", got)
	}
	splitRules, ok := configBody["split_rules"].(map[string]any)
	if !ok {
		t.Fatalf("config.split_rules missing from body: %v", configBody)
	}
	if splitRules["amount_type"] != "percentage" {
		t.Errorf("config.split_rules.amount_type = %v, want percentage", splitRules["amount_type"])
	}
}

func TestCreateWithoutSplitRulesOmitsConfig(t *testing.T) {
	var captured *http.Request
	cfg := splitWireMock(t, &captured)
	c := NewClient(cfg)

	_, err := c.Create(context.Background(), Request{
		Type:        "online",
		TotalAmount: "100.00",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if captured == nil {
		t.Fatal("request was not captured")
	}
	if captured.Method != http.MethodPost {
		t.Errorf("method = %v, want POST", captured.Method)
	}
	if captured.URL.Path != "/v1/orders" {
		t.Errorf("path = %v, want /v1/orders", captured.URL.Path)
	}

	var got map[string]any
	if err := json.NewDecoder(captured.Body).Decode(&got); err != nil {
		t.Fatalf("decode body error = %v", err)
	}
	if _, exists := got["config"]; exists {
		t.Errorf("config key present in body, want absent: %v", got)
	}
	if got["total_amount"] != "100.00" {
		t.Errorf("total_amount = %v, want 100.00", got["total_amount"])
	}
}
