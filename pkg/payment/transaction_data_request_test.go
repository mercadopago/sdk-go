package payment

import (
	"encoding/json"
	"testing"
)

// marshalToMap serializes v and decodes it into a generic map so tests can
// assert on key presence as well as on values.
func marshalToMap(t *testing.T, v any) map[string]any {
	t.Helper()
	body, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return m
}

func boolPtr(v bool) *bool { return &v }

func TestTransactionDataRequest_MITSendsFirstTransactionFalse(t *testing.T) {
	m := marshalToMap(t, TransactionDataRequest{
		FirstTransaction:     boolPtr(false),
		Storage:              "stored",
		TransactionInitiator: "merchant",
		NetworkData: &NetworkDataRequest{
			TransactionID:     "MDSKDILUR0909",
			TransactionLinkID: "8fhc6lioSIexrqS6au-SPA",
		},
		SubscriptionID:       "87654321",
		SubscriptionSequence: &SubscriptionSequenceRequest{Number: 2, Total: 12},
		InvoicePeriod:        &InvoicePeriodRequest{Type: "monthly", Period: 1},
		BillingDate:          "2026-02-25",
		Reference:            &ReferenceRequest{ID: "20792195335"},
	})

	firstTransaction, found := m["first_transaction"]
	if !found {
		t.Fatal("first_transaction must be sent when set to false")
	}
	if firstTransaction != false {
		t.Fatalf("first_transaction = %v, want false", firstTransaction)
	}
	if m["storage"] != "stored" || m["transaction_initiator"] != "merchant" {
		t.Fatalf("unexpected storage/initiator: %v / %v", m["storage"], m["transaction_initiator"])
	}
	if m["subscription_id"] != "87654321" || m["billing_date"] != "2026-02-25" {
		t.Fatalf("unexpected subscription fields: %v / %v", m["subscription_id"], m["billing_date"])
	}
	if m["reference"].(map[string]any)["id"] != "20792195335" {
		t.Fatalf("unexpected reference: %v", m["reference"])
	}
	networkData := m["network_data"].(map[string]any)
	if networkData["transaction_id"] != "MDSKDILUR0909" || networkData["transaction_link_id"] != "8fhc6lioSIexrqS6au-SPA" {
		t.Fatalf("unexpected network_data: %v", networkData)
	}
	if _, found := m["first_time_use"]; found {
		t.Fatal("legacy first_time_use must not be sent on a credential-on-file request")
	}
}

func TestTransactionDataRequest_CITSendsFirstTransactionTrue(t *testing.T) {
	m := marshalToMap(t, TransactionDataRequest{
		FirstTransaction:     boolPtr(true),
		Storage:              "store",
		TransactionInitiator: "customer",
		SubscriptionID:       "87654321",
	})

	if m["first_transaction"] != true {
		t.Fatalf("first_transaction = %v, want true", m["first_transaction"])
	}
	if m["storage"] != "store" {
		t.Fatalf("storage = %v, want store", m["storage"])
	}
}

func TestTransactionDataRequest_FirstTransactionIsNotInferred(t *testing.T) {
	m := marshalToMap(t, TransactionDataRequest{Storage: "stored", TransactionInitiator: "merchant"})

	if _, found := m["first_transaction"]; found {
		t.Fatal("first_transaction must not be sent when the integrator did not set it")
	}
	if _, found := m["first_time_use"]; found {
		t.Fatal("first_time_use must not be sent when the integrator did not set it")
	}
}

func TestTransactionDataRequest_NilFirstTransactionIsOmitted(t *testing.T) {
	m := marshalToMap(t, TransactionDataRequest{FirstTransaction: nil, SubscriptionID: "87654321"})

	if _, found := m["first_transaction"]; found {
		t.Fatal("first_transaction must be omitted when nil")
	}
}

func TestTransactionDataRequest_LegacyOmitsFirstTransaction(t *testing.T) {
	m := marshalToMap(t, TransactionDataRequest{FirstTimeUse: true, SubscriptionID: "87654321"})

	if _, found := m["first_transaction"]; found {
		t.Fatal("first_transaction must not be sent when not set")
	}
	if m["first_time_use"] != true {
		t.Fatalf("first_time_use = %v, want true", m["first_time_use"])
	}
}

func TestPaymentRequest_UnscheduledMITPayload(t *testing.T) {
	m := marshalToMap(t, Request{
		TransactionAmount: 15,
		Token:             "card-token",
		PaymentMethodID:   "master",
		Payer:             &PayerRequest{Type: "customer", ID: "123456789-jxOV430go9fx2e"},
		PointOfInteraction: &PointOfInteractionRequest{
			Type:    "CREDENTIAL_ON_FILE",
			SubType: "unscheduled",
			TransactionData: &TransactionDataRequest{
				FirstTransaction:     boolPtr(false),
				Storage:              "stored",
				TransactionInitiator: "merchant",
				NetworkData: &NetworkDataRequest{
					TransactionID:     "MDSKDILUR0909",
					TransactionLinkID: "8fhc6lioSIexrqS6au-SPA",
				},
				Reference: &ReferenceRequest{ID: "20792195335"},
			},
		},
	})

	poi := m["point_of_interaction"].(map[string]any)
	if poi["type"] != "CREDENTIAL_ON_FILE" || poi["sub_type"] != "unscheduled" {
		t.Fatalf("unexpected point_of_interaction type/sub_type: %v / %v", poi["type"], poi["sub_type"])
	}
	transactionData := poi["transaction_data"].(map[string]any)
	firstTransaction, found := transactionData["first_transaction"]
	if !found || firstTransaction != false {
		t.Fatalf("first_transaction = %v (found=%v), want false and present", firstTransaction, found)
	}
	for _, key := range []string{"subscription_id", "billing_date", "subscription_sequence", "invoice_period"} {
		if _, found := transactionData[key]; found {
			t.Fatalf("%s must not be sent on an unscheduled charge", key)
		}
	}
}

func TestPointOfInteractionRequest_SendsLocation(t *testing.T) {
	m := marshalToMap(t, PointOfInteractionRequest{
		Type:     "CREDENTIAL_ON_FILE",
		SubType:  "unscheduled",
		Location: &LocationRequest{StateID: "MX-DIF", Source: "collector"},
	})

	location, ok := m["location"].(map[string]any)
	if !ok {
		t.Fatalf("location = %v, want an object", m["location"])
	}
	if location["state_id"] != "MX-DIF" || location["source"] != "collector" {
		t.Fatalf("unexpected location: %v", location)
	}
}

func TestPointOfInteractionRequest_NilLocationIsOmitted(t *testing.T) {
	m := marshalToMap(t, PointOfInteractionRequest{Type: "CREDENTIAL_ON_FILE", SubType: "recurring"})

	if _, found := m["location"]; found {
		t.Fatal("location must be omitted when nil")
	}
}

func TestPointOfInteractionResponse_DecodesLocation(t *testing.T) {
	var poi PointOfInteractionResponse
	body := `{"type":"CREDENTIAL_ON_FILE","sub_type":"recurring","location":{"state_id":"AR-B","source":"payer"}}`
	if err := json.Unmarshal([]byte(body), &poi); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if poi.Location == nil || poi.Location.StateID != "AR-B" || poi.Location.Source != "payer" {
		t.Fatalf("unexpected location: %+v", poi.Location)
	}

	var withoutLocation PointOfInteractionResponse
	if err := json.Unmarshal([]byte(`{"type":"CREDENTIAL_ON_FILE"}`), &withoutLocation); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if withoutLocation.Location != nil {
		t.Fatalf("location = %+v, want nil", withoutLocation.Location)
	}
}
