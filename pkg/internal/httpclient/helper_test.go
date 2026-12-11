package httpclient

import (
	"net/http"
	"testing"

	"github.com/mercadopago/sdk-go/pkg/config"
)

func TestSetHeaders_ExpandResponseNodes(t *testing.T) {
	req, err := http.NewRequest(http.MethodPost, "https://api.mercadopago.com/v1/payments", nil)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{AccessToken: "TEST", ExpandNodes: "gateway.reference"}

	setHeaders(req, cfg, RequestData{Method: http.MethodPost})

	if got := req.Header.Get("X-Expand-Response-Nodes"); got != "gateway.reference" {
		t.Fatalf("X-Expand-Response-Nodes = %q, want gateway.reference", got)
	}
	if got := req.Header.Values("X-Expand-Responde-Nodes"); len(got) != 0 {
		t.Fatalf("legacy X-Expand-Responde-Nodes must not be sent alongside, got %v", got)
	}
}

func TestSetHeaders_NoExpandHeaderWhenUnset(t *testing.T) {
	req, err := http.NewRequest(http.MethodPost, "https://api.mercadopago.com/v1/payments", nil)
	if err != nil {
		t.Fatal(err)
	}

	setHeaders(req, &config.Config{AccessToken: "TEST"}, RequestData{Method: http.MethodPost})

	for _, name := range []string{"X-Expand-Response-Nodes", "X-Expand-Responde-Nodes"} {
		if got := req.Header.Values(name); len(got) != 0 {
			t.Fatalf("%s must not be sent when ExpandNodes is empty, got %v", name, got)
		}
	}
}

func TestSetPathParamsEscapesPathTraversal(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://api.mercadopago.com/v1/customers/{id}", nil)
	if err != nil {
		t.Fatal(err)
	}

	if err := setPathParams(req, map[string]string{"id": "../../applications/123"}); err != nil {
		t.Fatal(err)
	}

	if req.URL.EscapedPath() != "/v1/customers/..%2F..%2Fapplications%2F123" {
		t.Fatalf("unexpected path: %s", req.URL.Path)
	}
}
