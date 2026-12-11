package order

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/mercadopago/sdk-go/pkg/config"
	"github.com/mercadopago/sdk-go/pkg/internal/httpclient"
)

type ordersWireExchange struct {
	method   string
	path     string
	request  string
	status   int
	response string
}

func newOrdersWireClient(t *testing.T, exchange ordersWireExchange) Client {
	t.Helper()
	called := false
	mock := &httpclient.Mock{DoMock: func(req *http.Request) (*http.Response, error) {
		if called {
			t.Fatal("unexpected second request")
		}
		called = true
		if req.Method != exchange.method || req.URL.Host != "api.mercadopago.com" || req.URL.RequestURI() != exchange.path {
			t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
		}
		if exchange.request == "" {
			if req.Body != nil {
				t.Fatal("expected a request without a body")
			}
		} else {
			if req.Body == nil {
				t.Fatal("expected a JSON request body")
			}
			defer func() { _ = req.Body.Close() }()
			body, err := io.ReadAll(req.Body)
			if err != nil {
				t.Fatalf("read request: %v", err)
			}
			assertOrdersWireJSON(t, body, exchange.request)
		}
		return &http.Response{StatusCode: exchange.status, Body: io.NopCloser(strings.NewReader(exchange.response))}, nil
	}}
	t.Cleanup(func() {
		if !called {
			t.Error("expected one request")
		}
	})
	cfg, err := config.New("test_token", config.WithHTTPClient(mock))
	if err != nil {
		t.Fatalf("configure client: %v", err)
	}
	return NewClient(cfg)
}

func assertOrdersWireJSON(t *testing.T, actual []byte, expected string) {
	t.Helper()
	var got, want any
	if err := json.Unmarshal(actual, &got); err != nil {
		t.Fatalf("decode request: %v", err)
	}
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatalf("decode expected request: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("request = %s, want %s", actual, expected)
	}
}

func TestCheckoutAPICreateShipmentTaxesWire(t *testing.T) {
	for _, tt := range []struct {
		name     string
		request  Request
		wire     string
		response string
		check    func(*testing.T, *Response)
	}{
		{
			name: "Colombia VAT",
			request: Request{
				Taxes: []TaxRequest{{Type: "IVA", Value: "5"}},
				Items: []ItemsRequest{{CurrencyID: "COP"}},
			},
			wire:     `{"taxes":[{"type":"IVA","value":"5"}],"items":[{"currency_id":"COP"}]}`,
			response: `{"transactions":{"payments":[{"taxes_amount":"5.00","payment_method":{"installment_amount":"12.00"}}]}}`,
			check: func(t *testing.T, got *Response) {
				if len(got.Transactions.Payments) != 1 || got.Transactions.Payments[0].TaxesAmount != "5.00" ||
					got.Transactions.Payments[0].PaymentMethod.InstallmentAmount != "12.00" {
					t.Fatalf("unexpected payment: %+v", got.Transactions.Payments)
				}
			},
		},
		{
			name: "Brazil shipment and location",
			request: Request{
				Shipment:       &ShipmentRequest{Address: &AddressRequest{ZipCode: "01310-100", StreetName: "Rua Teste"}},
				Config:         &ConfigRequest{Location: &LocationConfigRequest{StateID: "BR-SP"}},
				AdditionalInfo: &AdditionalInfoRequest{Payer: &AdditionalPayerRequest{IPAddress: "192.0.2.1"}},
			},
			wire:     `{"shipment":{"address":{"zip_code":"01310-100","street_name":"Rua Teste"}},"config":{"location":{"state_id":"BR-SP"}},"additional_info":{"payer":{"ip_address":"192.0.2.1"}}}`,
			response: `{"shipment":{"address":{"zip_code":"01310-100","street_name":"Rua Teste"}}}`,
			check: func(t *testing.T, got *Response) {
				if got.Shipment == nil || got.Shipment.Address == nil || got.Shipment.Address.ZipCode != "01310-100" {
					t.Fatalf("unexpected shipment: %+v", got.Shipment)
				}
			},
		},
		{
			name:     "legacy omission",
			request:  Request{Type: "online"},
			wire:     `{"type":"online"}`,
			response: `{"id":"order-1"}`,
			check: func(t *testing.T, got *Response) {
				if got.ID != "order-1" || got.Shipment != nil {
					t.Fatalf("unexpected response: %+v", got)
				}
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := newOrdersWireClient(t, ordersWireExchange{
				method: http.MethodPost, path: "/v1/orders", status: http.StatusCreated, request: tt.wire, response: tt.response,
			})
			got, err := client.Create(context.Background(), tt.request)
			if err != nil {
				t.Fatal(err)
			}
			tt.check(t, got)
		})
	}
}

func TestCheckoutProGetWire(t *testing.T) {
	client := newOrdersWireClient(t, ordersWireExchange{
		method: http.MethodGet, path: "/v1/orders/order-1", status: http.StatusOK,
		response: `{"user_id":"42","payer":{"email":"payer@example.com"},"transactions":{"payments":[{"confirmed_amount":"100.00","authorization_code":"123456","installment_amount":"100.00"}]}}`,
	})
	got, err := client.Get(context.Background(), "order-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.UserID != "42" || got.Payer.Email != "payer@example.com" || len(got.Transactions.Payments) != 1 {
		t.Fatalf("unexpected order: %+v", got)
	}
	payment := got.Transactions.Payments[0]
	if payment.ConfirmedAmount != "100.00" || payment.AuthorizationCode != "123456" || payment.InstallmentAmount != "100.00" {
		t.Fatalf("unexpected payment: %+v", payment)
	}
}

func TestCheckoutAPIGetPaymentAmountsWire(t *testing.T) {
	client := newOrdersWireClient(t, ordersWireExchange{
		method: http.MethodGet, path: "/v1/orders/order-1", status: http.StatusOK,
		response: `{"transactions":{"payments":[{"taxes_amount":"5.00","payment_method":{"installment_amount":"12.00"}}]}}`,
	})
	got, err := client.Get(context.Background(), "order-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Transactions.Payments) != 1 || got.Transactions.Payments[0].TaxesAmount != "5.00" ||
		got.Transactions.Payments[0].PaymentMethod.InstallmentAmount != "12.00" {
		t.Fatalf("unexpected payment: %+v", got.Transactions.Payments)
	}
}

func TestSplitOrderCreateWire(t *testing.T) {
	client := newOrdersWireClient(t, ordersWireExchange{
		method: http.MethodPost, path: "/v1/orders", status: http.StatusCreated,
		request:  `{"splits":[{"receiver_id":"42","receiver_type":"owner","amount":"25.00","description":"Primary receiver"}],"transactions":{"payments":[{"amount":"25.00"}]}}`,
		response: `{"id":"order-1"}`,
	})
	got, err := client.Create(context.Background(), Request{
		Splits:       []SplitRequest{{ReceiverID: "42", ReceiverType: "owner", Amount: "25.00", Description: "Primary receiver"}},
		Transactions: &TransactionRequest{Payments: []PaymentRequest{{Amount: "25.00"}}},
	})
	if err != nil || got == nil || got.ID != "order-1" {
		t.Fatalf("create = %v, %v", got, err)
	}
}

func TestOrderRefundWire(t *testing.T) {
	for _, tt := range []struct {
		name    string
		request *RefundRequest
		wire    string
	}{
		{
			name:    "Split receiver",
			request: &RefundRequest{Splits: []RefundSplitRequest{{ReceiverID: "receiver-1", Amount: "50.00"}}},
			wire:    `{"splits":[{"receiver_id":"receiver-1","amount":"50.00"}]}`,
		},
		{
			name:    "Checkout Pro user",
			request: &RefundRequest{Splits: []RefundSplitRequest{{UserID: 42, Amount: "50.00"}}},
			wire:    `{"splits":[{"user_id":42,"amount":"50.00"}]}`,
		},
		{name: "bodyless full refund"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := newOrdersWireClient(t, ordersWireExchange{
				method: http.MethodPost, path: "/v1/orders/order-1/refund", request: tt.wire,
				status: http.StatusCreated, response: `{"transactions":{"refunds":[{"id":"refund-1","e2e_id":"e2e-1"}]}}`,
			})
			got, err := client.Refund(context.Background(), "order-1", tt.request)
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Transactions.Refunds) != 1 || got.Transactions.Refunds[0].E2eID != "e2e-1" {
				t.Fatalf("unexpected refund: %+v", got.Transactions.Refunds)
			}
		})
	}
}

func TestPointOrderCreateAndGetWire(t *testing.T) {
	const terminal = "NEWLAND_N950__SBX0000001"
	t.Run("create", func(t *testing.T) {
		client := newOrdersWireClient(t, ordersWireExchange{
			method: http.MethodPost, path: "/v1/orders", status: http.StatusCreated,
			request:  `{"type":"point","config":{"point":{"terminal_id":"NEWLAND_N950__SBX0000001"},"payment_method":{"default_type":"credit_card","installments_cost":"seller"}},"taxes":[{"payer_condition":"payment_taxable_iva"}]}`,
			response: `{"config":{"point":{"terminal_id":"NEWLAND_N950__SBX0000001"}}}`,
		})
		got, err := client.Create(context.Background(), Request{
			Type: "point",
			Config: &ConfigRequest{
				Point:         &PointConfig{TerminalID: terminal},
				PaymentMethod: &PaymentMethodConfigRequest{DefaultType: "credit_card", InstallmentsCost: "seller"},
			},
			Taxes: []TaxRequest{{PayerCondition: "payment_taxable_iva"}},
		})
		if err != nil || got == nil || got.Config.Point == nil || got.Config.Point.TerminalID != terminal {
			t.Fatalf("create = %v, %v", got, err)
		}
	})
	t.Run("get", func(t *testing.T) {
		client := newOrdersWireClient(t, ordersWireExchange{
			method: http.MethodGet, path: "/v1/orders/order-1", status: http.StatusOK,
			response: `{"config":{"point":{"terminal_id":"NEWLAND_N950__SBX0000001"}},"transactions":{"payments":[{"tip_amount":"14","card":{"first_digits":"411111","last_digits":"1111"}}]}}`,
		})
		got, err := client.Get(context.Background(), "order-1")
		if err != nil {
			t.Fatal(err)
		}
		if got.Config.Point == nil || got.Config.Point.TerminalID != terminal || len(got.Transactions.Payments) != 1 {
			t.Fatalf("unexpected order: %+v", got)
		}
		payment := got.Transactions.Payments[0]
		if payment.TipAmount != "14" || payment.Card == nil || payment.Card.FirstDigits != "411111" || payment.Card.LastDigits != "1111" {
			t.Fatalf("unexpected payment: %+v", payment)
		}
	})
}

func TestQRCreateDiscountsWire(t *testing.T) {
	client := newOrdersWireClient(t, ordersWireExchange{
		method: http.MethodPost, path: "/v1/orders", status: http.StatusCreated,
		request:  `{"type":"qr","config":{"qr":{"external_pos_id":"POS-1","mode":"static"}},"discounts":{"payment_methods":[{"new_total_amount":"25.00","type":"account_money"}]}}`,
		response: `{"config":{"qr":{"external_pos_id":"POS-1","mode":"static"}},"discounts":{"payment_methods":[{"new_total_amount":"25.00","type":"account_money"}]}}`,
	})
	got, err := client.Create(context.Background(), Request{
		Type:      "qr",
		Config:    &ConfigRequest{QR: &QRConfig{ExternalPOSID: "POS-1", Mode: "static"}},
		Discounts: &DiscountsRequest{PaymentMethods: []DiscountPaymentMethodRequest{{Type: "account_money", NewTotalAmount: "25.00"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Config.QR == nil || got.Config.QR.ExternalPOSID != "POS-1" || got.Config.QR.Mode != "static" ||
		got.Discounts == nil || len(got.Discounts.PaymentMethods) != 1 || got.Discounts.PaymentMethods[0].NewTotalAmount != "25.00" {
		t.Fatalf("unexpected QR order: %+v", got)
	}
}

func TestQRCAOrderCashOutWire(t *testing.T) {
	const response = `{"config":{"qr":{"external_pos_id":"POS-1","mode":"hybrid"}},"transactions":{"cash_outs":[{"id":"cash-out-1","amount":"20.00","additional_info":{"external_cashier_id":42}}]}}`
	for _, tt := range []struct {
		name     string
		exchange ordersWireExchange
		call     func(Client) (*Response, error)
	}{
		{
			name: "create",
			exchange: ordersWireExchange{
				method: http.MethodPost, path: "/v1/orders", status: http.StatusCreated,
				request: `{"type":"qr","config":{"qr":{"external_pos_id":"POS-1","mode":"hybrid"}},"transactions":{"cash_outs":[{"amount":"20.00","additional_info":{"external_cashier_id":42}}]}}`,
			},
			call: func(client Client) (*Response, error) {
				return client.Create(context.Background(), Request{
					Type:   "qr",
					Config: &ConfigRequest{QR: &QRConfig{ExternalPOSID: "POS-1", Mode: "hybrid"}},
					Transactions: &TransactionRequest{CashOuts: []CashOutRequest{
						{Amount: "20.00", AdditionalInfo: &CashOutInfo{ExternalCashierID: "42"}},
					}},
				})
			},
		},
		{
			name:     "get",
			exchange: ordersWireExchange{method: http.MethodGet, path: "/v1/orders/order-1", status: http.StatusOK},
			call:     func(client Client) (*Response, error) { return client.Get(context.Background(), "order-1") },
		},
		{
			name:     "cancel",
			exchange: ordersWireExchange{method: http.MethodPost, path: "/v1/orders/order-1/cancel", status: http.StatusOK},
			call:     func(client Client) (*Response, error) { return client.Cancel(context.Background(), "order-1") },
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.exchange.response = response
			got, err := tt.call(newOrdersWireClient(t, tt.exchange))
			if err != nil {
				t.Fatal(err)
			}
			if got.Config.QR == nil || got.Config.QR.ExternalPOSID != "POS-1" || len(got.Transactions.CashOuts) != 1 {
				t.Fatalf("unexpected QR CA order: %+v", got)
			}
			cashOut := got.Transactions.CashOuts[0]
			if cashOut.ID != "cash-out-1" || cashOut.Amount != "20.00" || cashOut.AdditionalInfo == nil ||
				cashOut.AdditionalInfo.ExternalCashierID != "42" {
				t.Fatalf("unexpected cash out: %+v", cashOut)
			}
		})
	}
}

func TestWalletConnectCreateSubMerchantWire(t *testing.T) {
	client := newOrdersWireClient(t, ordersWireExchange{
		method: http.MethodPost, path: "/v1/orders", status: http.StatusCreated,
		request: `{"type":"online","additional_info":{"sub_merchant":{"id":"123","mcc":"5462","country":"BRA","address_door_number":15,
"zip":"01000-000","document_number":"12345","city":"São Paulo","address_street":"Rua A","legal_name":"Example Store",
"region_code_iso":"BR-SP","region_code":"BR","document_type":"CNPJ","phone":"test-phone","url":"https://example.com"}}}`,
		response: `{"id":"wallet-order-1","status":"created","transactions":{"payments":[{"id":"payment-1"}]}}`,
	})
	got, err := client.Create(context.Background(), Request{
		Type: "online",
		AdditionalInfo: &AdditionalInfoRequest{SubMerchant: &SubMerchantRequest{
			ID: "123", MCC: "5462", Country: "BRA", AddressDoorNumber: 15, ZIP: "01000-000", DocumentNumber: "12345",
			City: "São Paulo", AddressStreet: "Rua A", LegalName: "Example Store", RegionCodeISO: "BR-SP", RegionCode: "BR",
			DocumentType: "CNPJ", Phone: "test-phone", URL: "https://example.com",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "wallet-order-1" || got.Status != "created" || len(got.Transactions.Payments) != 1 || got.Transactions.Payments[0].ID != "payment-1" {
		t.Fatalf("unexpected Wallet Connect order: %+v", got)
	}
}

func TestOrderResponseAcceptsDocumentedAndLegacyWireTypes(t *testing.T) {
	for _, tt := range []struct {
		name     string
		discount string
		warranty string
		want     string
	}{
		{name: "documented", discount: `{"type":"account_money"}`, warranty: "false", want: "false"},
		{name: "legacy", discount: `[{"type":"account_money"}]`, warranty: `"legacy"`, want: "legacy"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := newOrdersWireClient(t, ordersWireExchange{
				method: http.MethodGet, path: "/v1/orders/order-1", status: http.StatusOK,
				response: `{"items":[{"title":"Item","warranty":` + tt.warranty + `}],"transactions":{"payments":[{"id":"payment-1","discounts":` + tt.discount + `}]}}`,
			})
			got, err := client.Get(context.Background(), "order-1")
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Items) != 1 || got.Items[0].Title != "Item" || got.Items[0].Warranty != tt.want {
				t.Fatalf("unexpected item: %+v", got.Items)
			}
			if len(got.Transactions.Payments) != 1 || got.Transactions.Payments[0].ID != "payment-1" {
				t.Fatalf("unexpected payment: %+v", got.Transactions.Payments)
			}
			discounts := got.Transactions.Payments[0].Discounts
			if len(discounts) != 1 || discounts[0].Type != "account_money" {
				t.Fatalf("unexpected discounts: %+v", discounts)
			}
		})
	}
}
