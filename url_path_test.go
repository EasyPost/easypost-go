package easypost

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// recordingTransport records the request line instead of sending the request.
type recordingTransport struct {
	requests []string
	body     string
}

func (r *recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r.requests = append(r.requests, req.Method+" "+req.URL.RequestURI())
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(r.body)),
		Request:    req,
	}, nil
}

func newRecordingClient() (*Client, *recordingTransport) {
	transport := &recordingTransport{body: `{"id":"hook_123"}`}
	client := New("EZTK_dummy")
	client.Client = &http.Client{Transport: transport}
	return client, transport
}

func assertRequests(t *testing.T, transport *recordingTransport, want []string) {
	t.Helper()
	if strings.Join(transport.requests, "\n") != strings.Join(want, "\n") {
		t.Errorf("requests:\n%s\nwant:\n%s", strings.Join(transport.requests, "\n"), strings.Join(want, "\n"))
	}
}

func TestEscapePathSegment(t *testing.T) {
	cases := map[string]string{
		"shp_123":     "shp_123",
		"../api_keys": "..%2Fapi_keys",
		"a?b#c%2e":    "a%3Fb%23c%252e",
	}
	for in, want := range cases {
		if got := escapePathSegment(in); got != want {
			t.Errorf("escapePathSegment(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIDsCannotChangeTheRequestPath(t *testing.T) {
	client, transport := newRecordingClient()

	_ = client.DeleteWebhook("../api_keys/ak_123")
	_, _ = client.GetWebhook("%2e%2e/api_keys/ak_123")
	_, _ = client.GetWebhook("../../beta/x")
	_, _ = client.GetWebhook("wh_1?x=1#frag")
	_, _ = client.CancelClaim("../api_keys/ak_123")
	_, _ = client.GetEventPayload("evt_1", "../../api_keys")

	assertRequests(t, transport, []string{
		"DELETE /v2/webhooks/..%2Fapi_keys%2Fak_123",
		"GET /v2/webhooks/%252e%252e%2Fapi_keys%2Fak_123",
		"GET /v2/webhooks/..%2F..%2Fbeta%2Fx",
		"GET /v2/webhooks/wh_1%3Fx=1%23frag",
		"POST /v2/claims/..%2Fapi_keys%2Fak_123/cancel",
		"GET /v2/events/evt_1/payloads/..%2F..%2Fapi_keys",
	})
}

func TestReportTypeAndIDCannotChangeTheRequestPath(t *testing.T) {
	client, transport := newRecordingClient()

	_, _ = client.CreateReport("../api_keys", &Report{})
	_, _ = client.ListReports("%2e%2e/api_keys", &ListOptions{})
	_, _ = client.GetReport("shipment", "../api_keys/ak_123")

	assertRequests(t, transport, []string{
		"POST /v2/reports/..%2Fapi_keys",
		"GET /v2/reports/%252e%252e%2Fapi_keys",
		"GET /v2/reports/shipment/..%2Fapi_keys%2Fak_123",
	})
}

func TestFedExAccountNumberCannotChangeTheRequestPath(t *testing.T) {
	client, transport := newRecordingClient()
	accountNumber := "../api_keys/ak_123"
	params := map[string]interface{}{}

	_, _ = client.RegisterFedExAddress(accountNumber, params)
	_, _ = client.RequestFedExPin(accountNumber, "SMS", params)
	_, _ = client.ValidateFedExPin(accountNumber, params)
	_, _ = client.SubmitFedExInvoice(accountNumber, params)

	assertRequests(t, transport, []string{
		"POST /v2/fedex_registrations/..%2Fapi_keys%2Fak_123/address",
		"POST /v2/fedex_registrations/..%2Fapi_keys%2Fak_123/pin",
		"POST /v2/fedex_registrations/..%2Fapi_keys%2Fak_123/pin/validate",
		"POST /v2/fedex_registrations/..%2Fapi_keys%2Fak_123/invoice",
	})
}

func TestPaymentMethodIDCannotChangeTheRequestPath(t *testing.T) {
	client, transport := newRecordingClient()
	transport.body = `{"id":"cust_123","primary_payment_method":{"id":"../api_keys/ak_123","object":"CreditCard"}}`

	_ = client.FundWallet("100", PrimaryPaymentMethodPriority)
	_ = client.DeletePaymentMethod(PrimaryPaymentMethodPriority)

	assertRequests(t, transport, []string{
		"GET /v2/payment_methods",
		"POST /v2/credit_cards/..%2Fapi_keys%2Fak_123/charges",
		"GET /v2/payment_methods",
		"DELETE /v2/credit_cards/..%2Fapi_keys%2Fak_123",
	})
}

func TestUnencodedDotSegmentsAreRejectedBeforeAnyRequest(t *testing.T) {
	client, transport := newRecordingClient()

	for _, path := range []string{
		"webhooks/../api_keys",
		"/webhooks/./x",
		"webhooks/%2e%2E/x",
		"webhooks/.%2e/x",
		`webhooks\..\x`,
		"webhooks//x",
		"webhooks/",
	} {
		_, err := client.MakeAPICall(http.MethodGet, path, nil)
		var invalid *InvalidParameterError
		if !errors.As(err, &invalid) {
			t.Errorf("MakeAPICall(%q) error = %v, want InvalidParameterError", path, err)
		}
	}
	assertRequests(t, transport, nil)

	if err := checkPathSegments("/shipments/shp_123/buy?next=/../x"); err != nil {
		t.Errorf("checkPathSegments rejected a query string: %v", err)
	}
}

func TestDotSegmentIDsAreRejectedBeforeAnyRequest(t *testing.T) {
	client, transport := newRecordingClient()

	for _, id := range []string{"", ".", ".."} {
		err := client.DeleteWebhook(id)
		var invalid *InvalidParameterError
		if !errors.As(err, &invalid) {
			t.Errorf("DeleteWebhook(%q) error = %v, want InvalidParameterError", id, err)
		}
	}
	if len(transport.requests) != 0 {
		t.Errorf("expected no requests, got %v", transport.requests)
	}
}

func TestBetaPathsStillResolveToTheBetaAPI(t *testing.T) {
	client, transport := newRecordingClient()

	_, _ = client.BetaRefundByAmount(100)

	if len(transport.requests) != 1 || transport.requests[0] != "POST /beta/referral_customers/refunds" {
		t.Errorf("requests = %v", transport.requests)
	}
}
