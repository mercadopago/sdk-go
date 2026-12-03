package order

import (
	"context"
	"errors"
	"net/http"

	"github.com/mercadopago/sdk-go/pkg/internal/httpclient"
)

// EventsClient exposes Point order simulation on the client returned by [NewClient].
// Use a type assertion to access it from a [Client].
type EventsClient interface {
	// SimulateStatus requests a final status for an order created with test credentials.
	// A successful request returns no content.
	SimulateStatus(ctx context.Context, orderID string, request EventRequest) error
}

// EventRequest describes the status and optional payment details to simulate.
type EventRequest struct {
	Status            string `json:"status"`
	PaymentMethodType string `json:"payment_method_type,omitempty"`
	Installments      int    `json:"installments,omitempty"`
	PaymentMethodID   string `json:"payment_method_id,omitempty"`
	StatusDetail      string `json:"status_detail,omitempty"`
}

var _ EventsClient = (*client)(nil)

func (c *client) SimulateStatus(ctx context.Context, orderID string, request EventRequest) error {
	if orderID == "" || orderID == "." || orderID == ".." {
		return errors.New("order: invalid order ID")
	}
	_, err := httpclient.DoRequest[any](ctx, c.cfg, httpclient.RequestData{
		Body:       request,
		Method:     http.MethodPost,
		URL:        urlWithOrderID + "/events",
		PathParams: map[string]string{"orderID": orderID},
	})
	return err
}
