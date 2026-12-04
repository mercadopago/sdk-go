package order

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/mercadopago/sdk-go/pkg/config"
	"github.com/mercadopago/sdk-go/pkg/internal/httpclient"
	"github.com/mercadopago/sdk-go/pkg/mperror"
	"github.com/mercadopago/sdk-go/pkg/requestoptions"
)

func TestPointEventsWire(t *testing.T) {
	const orderID = "01HZX9T6V4W4V2ZKX1N7R3B6QF"
	for _, tt := range []struct {
		name   string
		status int
	}{
		{name: "empty response", status: http.StatusNoContent},
		{name: "API error", status: http.StatusBadRequest},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			mock := &httpclient.Mock{DoMock: func(req *http.Request) (*http.Response, error) {
				calls++
				if req.Method != http.MethodPost || req.URL.String() != "https://api.mercadopago.com/v1/orders/"+orderID+"/events" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
				}
				if req.Header.Get("X-Idempotency-Key") != "point-test-key" {
					t.Fatal("idempotency key was not forwarded")
				}
				if req.Body == nil {
					t.Fatal("expected JSON request body")
				}
				defer func() { _ = req.Body.Close() }()
				var body map[string]any
				if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
					t.Fatalf("decode request: %v", err)
				}
				if len(body) != 5 || body["status"] != "processed" || body["payment_method_type"] != "credit_card" ||
					body["installments"] != float64(3) || body["payment_method_id"] != "visa" || body["status_detail"] != "accredited" {
					t.Fatalf("unexpected body: %+v", body)
				}
				response := &http.Response{StatusCode: tt.status, Body: http.NoBody}
				if tt.status == http.StatusBadRequest {
					response.Body = io.NopCloser(strings.NewReader(`{"message":"invalid status"}`))
				}
				return response, nil
			}}
			cfg, err := config.New("test_token", config.WithHTTPClient(mock))
			if err != nil {
				t.Fatal(err)
			}
			events, ok := NewClient(cfg).(EventsClient)
			if !ok {
				t.Fatal("NewClient does not provide Point events")
			}
			ctx := requestoptions.WithIdempotencyKey(context.Background(), "point-test-key")
			err = events.SimulateStatus(ctx, orderID, EventRequest{
				Status: "processed", PaymentMethodType: "credit_card", Installments: 3,
				PaymentMethodID: "visa", StatusDetail: "accredited",
			})
			if calls != 1 {
				t.Fatalf("expected one request, got %d", calls)
			}
			if tt.status == http.StatusNoContent {
				if err != nil {
					t.Fatalf("expected 204 to succeed, got %v", err)
				}
				return
			}
			var responseErr *mperror.ResponseError
			if !errors.As(err, &responseErr) || responseErr.StatusCode != tt.status {
				t.Fatalf("expected HTTP %d error, got %v", tt.status, err)
			}
		})
	}
}
