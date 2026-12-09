package easypost

func GetBillingMockRequests() []MockRequest {
	return []MockRequest{
		{
			MatchRule: MockRequestMatchRule{
				Method:          "POST",
				URLRegexPattern: "v2\\/bank_accounts\\/\\S*\\/charges$",
			},
			ResponseInfo: MockRequestResponseInfo{
				StatusCode: 200,
				Body:       `{}`,
			},
		},
		{
			MatchRule: MockRequestMatchRule{
				Method:          "POST",
				URLRegexPattern: "v2\\/credit_cards\\/\\S*\\/charges$",
			},
			ResponseInfo: MockRequestResponseInfo{
				StatusCode: 200,
				Body:       `{}`,
			},
		},
		{
			MatchRule: MockRequestMatchRule{
				Method:          "DELETE",
				URLRegexPattern: "v2\\/bank_accounts\\/\\S*$",
			},
			ResponseInfo: MockRequestResponseInfo{
				StatusCode: 200,
				Body:       `{}`,
			},
		},
		{
			MatchRule: MockRequestMatchRule{
				Method:          "DELETE",
				URLRegexPattern: "v2\\/credit_cards\\/\\S*$",
			},
			ResponseInfo: MockRequestResponseInfo{
				StatusCode: 200,
				Body:       `{}`,
			},
		},
		{
			MatchRule: MockRequestMatchRule{
				Method:          "GET",
				URLRegexPattern: "v2\\/payment_methods$",
			},
			ResponseInfo: MockRequestResponseInfo{
				StatusCode: 200,
				Body:       `{"id": "summary_123", "primary_payment_method": {"id": "pm_123", "object": "CreditCard", "last4": "1234"}, "secondary_payment_method": {"id": "pm_123", "object": "BankAccount", "bank_name": "Mock Bank"}}`,
			},
		},
	}
}

func (c *ClientTests) TestDeletePaymentMethod() {
	mockRequests := GetBillingMockRequests()

	client := c.MockClient(mockRequests)
	require := c.Require()

	err := client.DeletePaymentMethod(PrimaryPaymentMethodPriority)
	require.NoError(err)
}

func (c *ClientTests) TestFundWallet() {
	mockRequests := GetBillingMockRequests()

	client := c.MockClient(mockRequests)
	require := c.Require()

	err := client.FundWallet("2000", PrimaryPaymentMethodPriority)
	require.NoError(err)
}

func (c *ClientTests) TestRetrievePaymentMethods() {
	mockRequests := GetBillingMockRequests()

	client := c.MockClient(mockRequests)
	assert, require := c.Assert(), c.Require()

	paymentMethods, err := client.RetrievePaymentMethods()
	require.NoError(err)

	assert.True(paymentMethods.PrimaryPaymentMethod != nil)
	assert.True(paymentMethods.SecondaryPaymentMethod != nil)
}

func (c *ClientTests) TestGetPaymentMethodInfoByObjectType() {
	mockRequests := []MockRequest{
		{
			MatchRule: MockRequestMatchRule{
				Method:          "GET",
				URLRegexPattern: "v2\\/payment_methods$",
			},
			ResponseInfo: MockRequestResponseInfo{
				StatusCode: 200,
				Body:       `{"id": "summary_123", "primary_payment_method": {"id": "pm_123", "object": "CreditCard"}, "secondary_payment_method": {"id": "pm_123", "object": "BankAccount"}}`,
			},
		},
		{
			MatchRule: MockRequestMatchRule{
				Method:          "DELETE",
				URLRegexPattern: "v2\\/credit_cards\\/pm_123$",
			},
			ResponseInfo: MockRequestResponseInfo{
				StatusCode: 200,
				Body:       `{}`,
			},
		},
	}

	client := c.MockClient(mockRequests)
	require := c.Require()

	// getPaymentMethodObjectType is a private method, so we can't test it directly, but we can test it via DeletePaymentMethod
	// The mocking setup here makes it so only /v2/credit_cards/pm_123 is allowed to be called
	// If the method works correctly without error, we can assume it's because it found the correct payment method type
	err := client.DeletePaymentMethod(PrimaryPaymentMethodPriority)
	require.NoError(err)
}

func (c *ClientTests) TestDeletePaymentMethodReturnsLookupError() {
	mockRequests := []MockRequest{
		{
			MatchRule: MockRequestMatchRule{
				Method:          "GET",
				URLRegexPattern: "v2\\/payment_methods$",
			},
			ResponseInfo: MockRequestResponseInfo{
				StatusCode: 200,
				Body:       `{"id": "summary_123", "primary_payment_method": {"id": "pm_123", "object": "CreditCard"}}`,
			},
		},
	}

	client := c.MockClient(mockRequests)
	require := c.Require()

	// no secondary payment method is set up: must return an error instead of panicking
	err := client.DeletePaymentMethod(SecondaryPaymentMethodPriority)
	require.Error(err)
}

func (c *ClientTests) TestFundWalletReturnsLookupError() {
	mockRequests := []MockRequest{
		{
			MatchRule: MockRequestMatchRule{
				Method:          "GET",
				URLRegexPattern: "v2\\/payment_methods$",
			},
			ResponseInfo: MockRequestResponseInfo{
				StatusCode: 200,
				Body:       `{"id": "summary_123", "primary_payment_method": {"id": "pm_123", "object": "CreditCard"}}`,
			},
		},
	}

	client := c.MockClient(mockRequests)
	require := c.Require()

	err := client.FundWallet("2000", SecondaryPaymentMethodPriority)
	require.Error(err)
}
