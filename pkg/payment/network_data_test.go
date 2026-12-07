package payment

import (
	"encoding/json"
	"testing"
)

func TestNetworkDataIsNestedInTransactionData(t *testing.T) {
	request := Request{PointOfInteraction: &PointOfInteractionRequest{TransactionData: &TransactionDataRequest{
		NetworkTransactionID: "network-transaction-id",
		NetworkData: &NetworkDataRequest{
			TransactionID:     "VISA-TID-ABC123",
			TransactionLinkID: "550e8400-e29b-41d4-a716-446655440000",
		},
	}}}

	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	poi := payload["point_of_interaction"].(map[string]any)
	transactionData := poi["transaction_data"].(map[string]any)
	networkData := transactionData["network_data"].(map[string]any)
	if networkData["transaction_id"] != "VISA-TID-ABC123" || networkData["transaction_link_id"] != "550e8400-e29b-41d4-a716-446655440000" {
		t.Fatalf("unexpected network data: %#v", networkData)
	}
	if _, found := poi["network_data"]; found {
		t.Fatal("network_data must not be serialized at point_of_interaction level")
	}
}

func TestNetworkDataIsDeserializedFromTransactionData(t *testing.T) {
	var response Response
	if err := json.Unmarshal([]byte(`{"point_of_interaction":{"transaction_data":{"network_data":{"transaction_id":"VISA-TID-ABC123","transaction_link_id":"550e8400-e29b-41d4-a716-446655440000"}}}}`), &response); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if response.PointOfInteraction.TransactionData.NetworkData.TransactionID != "VISA-TID-ABC123" {
		t.Fatal("transaction_id was not deserialized")
	}
}

func TestExpandedGatewayReferenceDeprecatedNetworkDataStillDeserializes(t *testing.T) {
	var response Response
	if err := json.Unmarshal([]byte(`{"expanded":{"gateway":{"reference":{"network_data":{"transaction_id":"ABC123","transaction_link_id":"550e8400"}}}}}`), &response); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if response.Expanded.Gateway.Reference.NetworkData == nil || response.Expanded.Gateway.Reference.NetworkData.TransactionID != "ABC123" {
		t.Fatal("deprecated expanded gateway network_data must keep deserializing for 1.15.0-1.16.1 users")
	}
}

func TestReferenceResponse_RealExpandedPayload(t *testing.T) {
	var response Response
	body := `{"id":1,"status":"approved","point_of_interaction":null,"expanded":{"gateway":{"reference":{"network_transaction_id":"MDSNGCVWM0917","network_transaction_link_id":"Io20sTh_QtWjHMkJ047gmw"}}}}`
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	reference := response.Expanded.Gateway.Reference
	if reference.NetworkTransactionID != "MDSNGCVWM0917" {
		t.Fatalf("NetworkTransactionID = %q, want MDSNGCVWM0917", reference.NetworkTransactionID)
	}
	if reference.NetworkTransactionLinkID != "Io20sTh_QtWjHMkJ047gmw" {
		t.Fatalf("NetworkTransactionLinkID = %q, want Io20sTh_QtWjHMkJ047gmw", reference.NetworkTransactionLinkID)
	}
}

func TestReferenceResponse_VisaWithoutLinkID(t *testing.T) {
	var response Response
	if err := json.Unmarshal([]byte(`{"expanded":{"gateway":{"reference":{"network_transaction_id":"VISA123"}}}}`), &response); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	reference := response.Expanded.Gateway.Reference
	if reference.NetworkTransactionID != "VISA123" {
		t.Fatalf("NetworkTransactionID = %q, want VISA123", reference.NetworkTransactionID)
	}
	if reference.NetworkTransactionLinkID != "" {
		t.Fatalf("NetworkTransactionLinkID = %q, want empty", reference.NetworkTransactionLinkID)
	}
}

func TestResponse_NullPointOfInteraction(t *testing.T) {
	var response Response
	if err := json.Unmarshal([]byte(`{"id":1,"point_of_interaction":null}`), &response); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if response.PointOfInteraction.Type != "" {
		t.Fatalf("PointOfInteraction.Type = %q, want empty", response.PointOfInteraction.Type)
	}
}
