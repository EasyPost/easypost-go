package easypost

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (c *ClientTests) TestStringPointer() {
	assert := c.Assert()

	stringPointer := *StringPtr("test")
	assert.Equal(stringPointer, "test")
}

func (c *ClientTests) TestBoolPointer() {
	assert := c.Assert()

	boolPointer := *BoolPtr(true)
	assert.Equal(boolPointer, true)
}

// Possible if multiple carrier accounts for the same carrier are used in one rating call
func TestLowestStatelessRateSameCarrierAndService(t *testing.T) {
	client := &Client{}
	rates := []*StatelessRate{
		{
			Carrier:          "USPS",
			Service:          "Priority",
			CarrierAccountID: "ca_expensive",
			Rate:             "10.00",
		},
		{
			Carrier:          "USPS",
			Service:          "Priority",
			CarrierAccountID: "ca_cheap",
			Rate:             "5.00",
		},
	}

	lowest, err := client.LowestStatelessRate(rates)
	require.NoError(t, err)
	assert.Equal(t, "5.00", lowest.Rate)
	assert.Equal(t, "ca_cheap", lowest.CarrierAccountID)
}

func TestLowestSmartrateReturnsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"code":"APIKEY.INACTIVE","message":"This api key is no longer active."}}`))
	}))
	defer server.Close()

	baseURL, err := url.Parse(server.URL + "/")
	require.NoError(t, err)
	client := &Client{APIKey: "bad_key", BaseURL: baseURL}

	_, err = client.LowestSmartrate(&Shipment{ID: "shp_123"}, 3, "percentile_90")

	var apiErr *UnauthorizedError
	require.ErrorAs(t, err, &apiErr)
}

func TestLowestRateUnparseableRate(t *testing.T) {
	client := &Client{}
	shipment := &Shipment{
		Rates: []*Rate{
			{ID: "rate_invalid", Carrier: "USPS", Service: "Priority", Rate: "N/A"},
			{ID: "rate_valid", Carrier: "USPS", Service: "Express", Rate: "5.00"},
		},
	}

	_, err := client.LowestShipmentRate(shipment)

	var invalidObjectError *InvalidObjectError
	require.ErrorAs(t, err, &invalidObjectError)
}
