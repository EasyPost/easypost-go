package easypost

import "errors"

func (c *ClientTests) TestGetPaymentMethodEndpointUnknownType() {
	assert := c.Assert()

	client := c.MockClient(nil)

	_, err := client.getPaymentMethodEndpoint(&PaymentMethodObject{ID: "pm_123", Object: "Unknown"})

	assert.True(errors.As(err, new(*InvalidObjectError)))
}
