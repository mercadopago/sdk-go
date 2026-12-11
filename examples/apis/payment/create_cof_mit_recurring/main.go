package main

import (
	"context"
	"fmt"

	"github.com/mercadopago/sdk-go/pkg/config"
	"github.com/mercadopago/sdk-go/pkg/payment"
)

// Subsequent subscription charge on a fixed schedule, initiated by the merchant (MIT).
// Send the identifiers stored from the transaction that started the chain.
func main() {
	accessToken := "{{ACCESS_TOKEN}}"

	cfg, err := config.New(accessToken, config.WithExpandNodes("gateway.reference"))
	if err != nil {
		fmt.Println(err)
		return
	}

	client := payment.NewClient(cfg)

	// false on every charge after the one that stores the card. Leave it nil to omit the field.
	firstTransaction := false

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
				Storage:              "stored",
				TransactionInitiator: "merchant",
				// Values from expanded.gateway.reference of the reference transaction.
				NetworkData: &payment.NetworkDataRequest{
					TransactionID:     "{{NETWORK_TRANSACTION_ID}}",
					TransactionLinkID: "{{NETWORK_TRANSACTION_LINK_ID}}", // Mastercard only
				},
				SubscriptionID:       "{{SUBSCRIPTION_ID}}",
				SubscriptionSequence: &payment.SubscriptionSequenceRequest{Number: 2, Total: 12},
				InvoicePeriod:        &payment.InvoicePeriodRequest{Period: 1, Type: "monthly"},
				BillingDate:          "2026-02-25",
				// ID of the first CIT payment of the chain.
				Reference: &payment.ReferenceRequest{ID: "{{FIRST_PAYMENT_ID}}"},
			},
		},
	}

	resource, err := client.Create(context.Background(), request)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(resource.ID, resource.Status)
}
