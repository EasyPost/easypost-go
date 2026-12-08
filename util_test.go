package easypost

import (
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
