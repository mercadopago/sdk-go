package main

import (
	"context"
	"fmt"

	"github.com/mercadopago/sdk-go/pkg/config"
	"github.com/mercadopago/sdk-go/pkg/payment"
)

// First charge of a subscription with the cardholder present (customer-initiated, CIT).
// This transaction stores the card and starts the credential-on-file chain.
func main() {
	accessToken := "{{ACCESS_TOKEN}}"

	// Ask the API to return the card-network identifiers in expanded.gateway.reference.
	cfg, err := config.New(accessToken, config.WithExpandNodes("gateway.reference"))
	if err != nil {
		fmt.Println(err)
		return
	}

	client := payment.NewClient(cfg)

	// true only on the charge that stores the card. Leave it nil to omit the field.
	firstTransaction := true

	request := payment.Request{
		TransactionAmount: 100,
		Token:             "{{CARD_TOKEN}}",
		Installments:      1,
		PaymentMethodID:   "master",
		Payer: &payment.PayerRequest{
			Type: "customer",
			ID:   "{{CUSTOMER_ID}}",
		},
		PointOfInteraction: &payment.PointOfInteractionRequest{
			Type:    "CREDENTIAL_ON_FILE",
			SubType: "recurring",
			// Location is optional: sellers that must inform the province or state for tax
			// reasons can add Location: &payment.LocationRequest{StateID: "AR-B", Source: "collector"}.
			TransactionData: &payment.TransactionDataRequest{
				FirstTransaction:     &firstTransaction,
				Storage:              "store",
				TransactionInitiator: "customer",
				SubscriptionID:       "{{SUBSCRIPTION_ID}}",
				SubscriptionSequence: &payment.SubscriptionSequenceRequest{Number: 1, Total: 12},
				InvoicePeriod:        &payment.InvoicePeriodRequest{Period: 1, Type: "monthly"},
				BillingDate:          "2026-01-25",
			},
		},
	}

	resource, err := client.Create(context.Background(), request)
	if err != nil {
		fmt.Println(err)
		return
	}

	// Store these values: the payment ID is sent as reference.id and the network
	// identifiers as network_data in every following charge of this chain.
	fmt.Println("payment id:", resource.ID)
	if resource.Expanded != nil && resource.Expanded.Gateway != nil && resource.Expanded.Gateway.Reference != nil {
		fmt.Println("network_transaction_id:", resource.Expanded.Gateway.Reference.NetworkTransactionID)
		fmt.Println("network_transaction_link_id:", resource.Expanded.Gateway.Reference.NetworkTransactionLinkID)
	}
}
