package easypost

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// recordingTransport records the request line instead of sending the request.
type recordingTransport struct{ requests []string }

func (r *recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r.requests = append(r.requests, req.Method+" "+req.URL.RequestURI())
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"id":"hook_123"}`)),
		Request:    req,
	}, nil
}

func newRecordingClient() (*Client, *recordingTransport) {
	transport := &recordingTransport{}
	client := New("EZTK_dummy")
	client.Client = &http.Client{Transport: transport}
	return client, transport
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
	_, _ = client.GetWebhook("../../beta/x")
	_, _ = client.GetWebhook("wh_1?x=1#frag")
	_, _ = client.CancelClaim("../api_keys/ak_123")
	_, _ = client.GetEventPayload("evt_1", "../../api_keys")

	want := []string{
		"DELETE /v2/webhooks/..%2Fapi_keys%2Fak_123",
		"GET /v2/webhooks/..%2F..%2Fbeta%2Fx",
		"GET /v2/webhooks/wh_1%3Fx=1%23frag",
		"POST /v2/claims/..%2Fapi_keys%2Fak_123/cancel",
		"GET /v2/events/evt_1/payloads/..%2F..%2Fapi_keys",
	}
	if strings.Join(transport.requests, "\n") != strings.Join(want, "\n") {
		t.Errorf("requests:\n%s\nwant:\n%s", strings.Join(transport.requests, "\n"), strings.Join(want, "\n"))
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
