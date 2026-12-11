package main

import (
	"context"
	"fmt"

	"github.com/mercadopago/sdk-go/pkg/config"
	"github.com/mercadopago/sdk-go/pkg/payment"
)

// Merchant-initiated charge triggered by a usage event, without a fixed schedule (MIT).
// Unscheduled charges do not send the subscription fields.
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
		TransactionAmount: 15,
		Token:             "{{CARD_TOKEN}}",
		Installments:      1,
		PaymentMethodID:   "master",
		Payer: &payment.PayerRequest{
			Type: "customer",
			ID:   "{{CUSTOMER_ID}}",
		},
		PointOfInteraction: &payment.PointOfInteractionRequest{
			Type:    "CREDENTIAL_ON_FILE",
			SubType: "unscheduled",
			// Location is optional: sellers that must inform the province or state for tax
			// reasons can add Location: &payment.LocationRequest{StateID: "AR-B", Source: "collector"}.
			TransactionData: &payment.TransactionDataRequest{
				FirstTransaction:     &firstTransaction,
				Storage:              "stored",
				TransactionInitiator: "merchant",
				NetworkData: &payment.NetworkDataRequest{
					TransactionID:     "{{NETWORK_TRANSACTION_ID}}",
					TransactionLinkID: "{{NETWORK_TRANSACTION_LINK_ID}}", // Mastercard only
				},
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
