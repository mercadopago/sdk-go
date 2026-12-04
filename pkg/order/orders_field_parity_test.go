package order

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestCreateSplitRulesWire(t *testing.T) {
	for _, amountType := range []string{"fixed", "percentage"} {
		t.Run(amountType, func(t *testing.T) {
			client := newOrdersWireClient(t, ordersWireExchange{
				method: http.MethodPost, path: "/v1/orders", status: http.StatusCreated,
				request: `{"type":"online","config":{"split_rules":{"amount_type":"` + amountType + `"}},` +
					`"splits":[{"receiver_id":"owner","receiver_type":"owner","amount":"70"}]}`,
				response: `{"id":"split-order"}`,
			})
			_, err := client.Create(context.Background(), Request{
				Type:   "online",
				Config: &ConfigRequest{SplitRules: &SplitRulesRequest{AmountType: amountType}},
				Splits: []SplitRequest{{ReceiverID: "owner", ReceiverType: "owner", Amount: "70"}},
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCreateQRItemFieldsWire(t *testing.T) {
	client := newOrdersWireClient(t, ordersWireExchange{
		method: http.MethodPost, path: "/v1/orders", status: http.StatusCreated,
		request: `{"type":"qr","items":[{"title":"Item","unit_price":"50.00","quantity":1,` +
			`"unit_measure":"unit","external_categories":[{"id":"category"}]}],` +
			`"config":{"qr":{"external_pos_id":"pos","mode":"dynamic"}}}`,
		response: `{"id":"qr-order"}`,
	})
	_, err := client.Create(context.Background(), Request{
		Type: "qr",
		Items: []ItemsRequest{{Title: "Item", UnitPrice: "50.00", Quantity: 1,
			UnitMeasure: "unit", ExternalCategories: []ExternalCategoryRequest{{ID: "category"}}}},
		Config: &ConfigRequest{QR: &QRConfig{ExternalPOSID: "pos", Mode: "dynamic"}},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestExistingCreateOmitsNewFeaturesWire(t *testing.T) {
	client := newOrdersWireClient(t, ordersWireExchange{
		method: http.MethodPost, path: "/v1/orders", status: http.StatusCreated,
		request: `{"type":"online","total_amount":"500.00",` +
			`"items":[{"title":"Item","unit_price":"500.00","quantity":1}]}`,
		response: `{"id":"ordinary-order"}`,
	})
	_, err := client.Create(context.Background(), Request{
		Type: "online", TotalAmount: "500.00",
		Items: []ItemsRequest{{Title: "Item", UnitPrice: "500.00", Quantity: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestOrderResponsePreservesSplitShipmentAndCard(t *testing.T) {
	const response = `{
		"id":"order",
		"splits":[{"receiver_id":"owner","receiver_type":"owner","amount":"350.00","description":"Owner"}],
		"config":{"split_rules":{"amount_type":"fixed"},"location":{"state_id":"AR-B"}},
		"shipment":{"mode":"custom","local_pickup":false,"cost":"0.00","free_shipping":true,
			"free_methods":[{"id":1}],"address":{"street_name":"Street","country":"AR"},
			"receiver_address":{"city":"City","state":"State","city_name":"Legacy city","state_name":"Legacy state","country":"AR"},
			"width":0,"height":2.5,"express_shipment":false,"pick_up_on_seller":true},
		"transactions":{"payments":[{"card":{"id":"card","first_digits":"503175","last_digits":"0604",
			"first_six_digits":"503175","last_four_digits":"0604","expiration_month":11,"expiration_year":2030,
			"cardholder":{"name":"APRO","identification":{"type":"DNI","number":"12345678"}}}}]}}
	`
	client := newOrdersWireClient(t, ordersWireExchange{
		method: http.MethodGet, path: "/v1/orders/order", status: http.StatusOK, response: response,
	})
	got, err := client.Get(context.Background(), "order")
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(response), &raw); err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]any{"splits": got.Splits, "shipment": got.Shipment} {
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		assertOrdersWireJSON(t, encoded, string(raw[name]))
	}
	if got.Config.SplitRules == nil || got.Config.SplitRules.AmountType != "fixed" ||
		got.Config.Location == nil || got.Config.Location.StateID != "AR-B" {
		t.Fatalf("missing configuration: %+v", got.Config)
	}
	card := got.Transactions.Payments[0].Card
	if card == nil || card.ID != "card" || card.FirstDigits != "503175" || card.LastDigits != "0604" ||
		card.FirstSixDigits != "503175" || card.LastFourDigits != "0604" ||
		card.ExpirationMonth == nil || *card.ExpirationMonth != 11 ||
		card.ExpirationYear == nil || *card.ExpirationYear != 2030 ||
		card.Cardholder == nil || card.Cardholder.Name != "APRO" ||
		card.Cardholder.Identification == nil || card.Cardholder.Identification.Type != "DNI" ||
		card.Cardholder.Identification.Number != "12345678" {
		t.Fatalf("missing card fields: %+v", card)
	}
}

func TestShipmentRequestPreservesFalseAndZero(t *testing.T) {
	no := false
	zero := 0.0
	body, err := json.Marshal(ShipmentRequest{
		ReceiverAddress: &AddressRequest{Country: "AR", CityName: "City", StateName: "State"},
		Width:           &zero, Height: &zero, ExpressShipment: &no, PickUpOnSeller: &no,
	})
	if err != nil {
		t.Fatal(err)
	}
	assertOrdersWireJSON(t, body, `{"receiver_address":{"country":"AR","city_name":"City","state_name":"State"},`+
		`"width":0,"height":0,"express_shipment":false,"pick_up_on_seller":false}`)
}
