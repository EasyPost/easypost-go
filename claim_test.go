package easypost

import (
	"context"
	"errors"
	"net/url"
	"reflect"
	"strconv"
	"strings"
)

func prepareInsuredShipment(client *Client, shipmentCreateParams *Shipment, claimAmount float64) *Shipment {
	shipment, err := client.CreateShipment(shipmentCreateParams)
	if err != nil {
		panic(err)
	}
	rate, err := client.LowestShipmentRate(shipment)
	if err != nil {
		panic(err)
	}
	claimAmountStr := strconv.FormatFloat(claimAmount, 'f', 2, 64)
	purchasedShipment, err := client.BuyShipment(shipment.ID, &rate, claimAmountStr)
	if err != nil {
		panic(err)
	}

	return purchasedShipment
}

func (c *ClientTests) TestClaimCreate() {
	client := c.testClient()
	assert, require := c.Assert(), c.Require()

	claimAmount := 100.0
	claimAmountStr := strconv.FormatFloat(claimAmount, 'f', 2, 64)

	createShipmentParams := c.fixture.FullShipment()
	insuredShipment := prepareInsuredShipment(client, createShipmentParams, claimAmount)

	createClaimParams := c.fixture.BasicClaim()
	createClaimParams.TrackingCode = insuredShipment.TrackingCode
	createClaimParams.Amount = claimAmount

	claim, err := client.CreateClaim(createClaimParams)
	require.NoError(err)

	assert.Equal(reflect.TypeOf(&Claim{}), reflect.TypeOf(claim))
	assert.True(strings.HasPrefix(claim.ID, "clm_"))
	assert.Equal(createClaimParams.TrackingCode, claim.TrackingCode)
	assert.Equal(claimAmountStr, claim.RequestedAmount)
}

func (c *ClientTests) TestClaimRetrieve() {
	client := c.testClient()
	assert, require := c.Assert(), c.Require()

	claimAmount := 100.0

	createShipmentParams := c.fixture.FullShipment()
	insuredShipment := prepareInsuredShipment(client, createShipmentParams, claimAmount)

	createClaimParams := c.fixture.BasicClaim()
	createClaimParams.TrackingCode = insuredShipment.TrackingCode
	createClaimParams.Amount = claimAmount

	claim, err := client.CreateClaim(createClaimParams)
	require.NoError(err)

	retrievedClaim, err := client.GetClaim(claim.ID)
	require.NoError(err)

	assert.Equal(reflect.TypeOf(&Claim{}), reflect.TypeOf(retrievedClaim))
	assert.Equal(claim.ID, retrievedClaim.ID)
}

func (c *ClientTests) TestClaimAll() {
	client := c.testClient()
	assert, require := c.Assert(), c.Require()

	listClaimsParams := &ListClaimsParameters{
		PageSize: c.fixture.pageSize(),
	}

	claims, err := client.ListClaims(listClaimsParams)
	require.NoError(err)

	claimsList := claims.Claims

	assert.LessOrEqual(len(claimsList), c.fixture.pageSize())
	assert.NotNil(claims.HasMore)
	for _, claim := range claimsList {
		assert.Equal(reflect.TypeOf(&Claim{}), reflect.TypeOf(claim))
	}
}

func (c *ClientTests) TestClaimGetNextPage() {
	client := c.testClient()
	assert, require := c.Assert(), c.Require()

	listClaimsParams := &ListClaimsParameters{
		PageSize: c.fixture.pageSize(),
	}

	firstPage, err := client.ListClaims(listClaimsParams)
	require.NoError(err)

	nextPage, err := client.GetNextClaimPageWithPageSize(firstPage, c.fixture.pageSize())
	defer func() {
		if err == nil {
			assert.True(len(nextPage.Claims) <= c.fixture.pageSize())

			lastIDOfFirstPage := firstPage.Claims[len(firstPage.Claims)-1].ID
			firstIDOfSecondPage := nextPage.Claims[0].ID

			assert.NotEqual(lastIDOfFirstPage, firstIDOfSecondPage)
		}
	}()
	if err != nil {
		var endOfPaginationErr *EndOfPaginationError
		if errors.As(err, &endOfPaginationErr) {
			assert.Equal(err.Error(), endOfPaginationErr.Error())
			return
		}
		require.NoError(err)
	}
}

func (c *ClientTests) TestClaimsGetNextPageDropsAfterID() {
	assert, require := c.Assert(), c.Require()

	client := New("not-a-real-key")
	client.MockRequests = []MockRequest{{
		MatchRule:    MockRequestMatchRule{Method: "GET", URLRegexPattern: "v2/claims"},
		ResponseInfo: MockRequestResponseInfo{StatusCode: 200, Body: `{"claims":[{"id":"clm_1"}],"has_more":true}`},
	}}
	var query url.Values
	client.Hooks.AddRequestEventSubscriber(RequestHookEventSubscriber{
		Callback: func(_ context.Context, event RequestHookEvent) error {
			query = event.URL.Query()
			return nil
		},
	})

	firstPage, err := client.ListClaims(&ListClaimsParameters{AfterID: "clm_0"})
	require.NoError(err)

	_, err = client.GetNextClaimPage(firstPage)
	require.NoError(err)
	assert.Equal("clm_1", query.Get("before_id"))
	assert.False(query.Has("after_id"))
}

func (c *ClientTests) TestClaimCancel() {
	client := c.testClient()
	assert, require := c.Assert(), c.Require()

	claimAmount := 100.0

	createShipmentParams := c.fixture.FullShipment()
	insuredShipment := prepareInsuredShipment(client, createShipmentParams, claimAmount)

	createClaimParams := c.fixture.BasicClaim()
	createClaimParams.TrackingCode = insuredShipment.TrackingCode
	createClaimParams.Amount = claimAmount

	claim, err := client.CreateClaim(createClaimParams)
	require.NoError(err)

	cancelledClaim, err := client.CancelClaim(claim.ID)
	require.NoError(err)

	assert.Equal(reflect.TypeOf(&Claim{}), reflect.TypeOf(cancelledClaim))
	assert.True(strings.HasPrefix(cancelledClaim.ID, "clm_"))
	assert.Equal("cancelled", cancelledClaim.Status)
}
