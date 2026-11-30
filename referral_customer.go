package easypost

import (
	"context"
	"net/http"
)

// A BetaPaymentRefund that has the refund details for the refund request.
type BetaPaymentRefund struct {
	RefundedAmount      int        `json:"refunded_amount,omitempty" url:"refunded_amount,omitempty"`
	RefundedPaymentLogs []string   `json:"refunded_payment_log,omitempty" url:"refunded_payment_log,omitempty"`
	PaymentLogID        string     `json:"payment_log_id,omitempty" url:"payment_log_id,omitempty"`
	Errors              []APIError `json:"errors,omitempty" url:"errors,omitempty"`
}

// A ReferralCustomer contains data about an EasyPost referral customer.
type ReferralCustomer struct {
	User
}

// ListReferralCustomersResult holds the results from the list referral customers API call.
type ListReferralCustomersResult struct {
	ReferralCustomers []*ReferralCustomer `json:"referral_customers,omitempty" url:"referral_customers,omitempty"`
	StartDateTime     *DateTime           `json:"-"`
	EndDateTime       *DateTime           `json:"-"`
	PaginatedCollection
}

// CreditCardOptions specifies options for creating or updating a credit card.
type CreditCardOptions struct {
	Number   string `json:"number,omitempty" url:"number,omitempty"`
	ExpMonth string `json:"expiration_month,omitempty" url:"expiration_month,omitempty"`
	ExpYear  string `json:"expiration_year,omitempty" url:"expiration_year,omitempty"`
	Cvc      string `json:"cvc,omitempty" url:"cvc,omitempty"`
}

// MandateData specifies the mandate data needed for adding a bank account from stripe.
type MandateData struct {
	IPAddress  string `json:"ip_address,omitempty" url:"ip_address,omitempty"`
	UserAgent  string `json:"user_agent,omitempty" url:"user_agent,omitempty"`
	AcceptedAt int64  `json:"accepted_at,omitempty" url:"accepted_at,omitempty"`
}

type stripeAPIKeyResponse struct {
	PublicKey string `json:"public_key,omitempty" url:"public_key,omitempty"`
}

type referralCustomerRequest struct {
	UserOptions *UserOptions `json:"user,omitempty" url:"user,omitempty"`
}

type clientSecretResponse struct {
	ClientSecret string `json:"client_secret,omitempty" url:"client_secret,omitempty"`
}

// CreateReferralCustomer creates a new referral customer.
func (c *Client) CreateReferralCustomer(in *UserOptions) (out *ReferralCustomer, err error) {
	return c.CreateReferralCustomerWithContext(context.Background(), in)
}

// CreateReferralCustomerWithContext performs the same operation as CreateReferralCustomer, but allows
// specifying a context that can interrupt the request.
func (c *Client) CreateReferralCustomerWithContext(ctx context.Context, in *UserOptions) (out *ReferralCustomer, err error) {
	err = c.do(ctx, http.MethodPost, "referral_customers", &referralCustomerRequest{UserOptions: in}, &out)
	return
}

// ListReferralCustomers provides a paginated result of ReferralCustomer objects.
func (c *Client) ListReferralCustomers(opts *ListOptions) (out *ListReferralCustomersResult, err error) {
	return c.ListReferralCustomersWithContext(context.Background(), opts)
}

// ListReferralCustomersWithContext performs the same operation as ListReferralCustomers, but
// allows specifying a context that can interrupt the request.
func (c *Client) ListReferralCustomersWithContext(ctx context.Context, opts *ListOptions) (out *ListReferralCustomersResult, err error) {
	err = c.do(ctx, http.MethodGet, "referral_customers", opts, &out)
	// Store the original query parameters for reuse when getting the next page
	if err == nil && out != nil && opts != nil {
		out.StartDateTime = opts.StartDateTime
		out.EndDateTime = opts.EndDateTime
	}
	return
}

// GetNextReferralCustomerPage returns the next page of referral customers
func (c *Client) GetNextReferralCustomerPage(collection *ListReferralCustomersResult) (out *ListReferralCustomersResult, err error) {
	return c.GetNextReferralCustomerPageWithContext(context.Background(), collection)
}

// GetNextReferralCustomerPageWithPageSize returns the next page of referral customers with a specific page size
func (c *Client) GetNextReferralCustomerPageWithPageSize(collection *ListReferralCustomersResult, pageSize int) (out *ListReferralCustomersResult, err error) {
	return c.GetNextReferralCustomerPageWithPageSizeWithContext(context.Background(), collection, pageSize)
}

// GetNextReferralCustomerPageWithContext performs the same operation as GetNextReferralCustomerPage, but
// allows specifying a context that can interrupt the request.
func (c *Client) GetNextReferralCustomerPageWithContext(ctx context.Context, collection *ListReferralCustomersResult) (out *ListReferralCustomersResult, err error) {
	return c.GetNextReferralCustomerPageWithPageSizeWithContext(ctx, collection, 0)
}

// GetNextReferralCustomerPageWithPageSizeWithContext performs the same operation as GetNextReferralCustomerPageWithPageSize, but
// allows specifying a context that can interrupt the request.
func (c *Client) GetNextReferralCustomerPageWithPageSizeWithContext(ctx context.Context, collection *ListReferralCustomersResult, pageSize int) (out *ListReferralCustomersResult, err error) {
	if len(collection.ReferralCustomers) == 0 {
		err = newEndOfPaginationError()
		return
	}
	lastID := collection.ReferralCustomers[len(collection.ReferralCustomers)-1].ID
	params, err := nextPageParameters(collection.HasMore, lastID, pageSize)
	if err != nil {
		return
	}
	params.StartDateTime = collection.StartDateTime
	params.EndDateTime = collection.EndDateTime
	return c.ListReferralCustomersWithContext(ctx, params)
}

// UpdateReferralCustomerEmail updates a ReferralCustomer's email address
func (c *Client) UpdateReferralCustomerEmail(userID string, email string) (out *ReferralCustomer, err error) {
	return c.UpdateReferralCustomerEmailWithContext(context.Background(), userID, email)
}

// UpdateReferralCustomerEmailWithContext performs the same operation as UpdateReferralCustomerEmail, but allows
// specifying a context that can interrupt the request.
func (c *Client) UpdateReferralCustomerEmailWithContext(ctx context.Context, userID string, email string) (out *ReferralCustomer, err error) {
	req := referralCustomerRequest{
		UserOptions: &UserOptions{
			Email: &email,
		},
	}
	err = c.do(ctx, http.MethodPut, "referral_customers/"+userID, req, &out)
	return
}

// AddReferralCustomerCreditCardFromStripe adds a credit card to EasyPost for a ReferralCustomer with a payment method ID from Stripe. This function requires the ReferralCustomer User's API key.
func (c *Client) AddReferralCustomerCreditCardFromStripe(referralCustomerAPIKey string, paymentMethodID string, priority PaymentMethodPriority) (out *PaymentMethodObject, err error) {
	return c.AddReferralCustomerCreditCardFromStripeWithContext(context.Background(), referralCustomerAPIKey, paymentMethodID, priority)
}

// AddReferralCustomerCreditCardFromStripeWithContext performs the same operation as AddReferralCustomerCreditCardFromStripe, but allows
// specifying a context that can interrupt the request.
func (c *Client) AddReferralCustomerCreditCardFromStripeWithContext(ctx context.Context, referralCustomerAPIKey string, paymentMethodID string, priority PaymentMethodPriority) (out *PaymentMethodObject, err error) {
	client := &Client{
		APIKey: referralCustomerAPIKey,
		Client: c.client(), // pass the current client's inner http.Client (configured to record) to the new client
	}

	params := map[string]interface{}{
		"credit_card": map[string]interface{}{
			"payment_method_id": paymentMethodID,
			"priority":          c.GetPaymentEndpointByPrimaryOrSecondary(priority),
		},
	}

	err = client.do(ctx, http.MethodPost, "credit_cards", params, &out)
	return
}

// AddReferralCustomerBankAccountFromStripe adds a credit card to EasyPost for a ReferralCustomer with a payment method ID from Stripe. This function requires the ReferralCustomer User's API key.
func (c *Client) AddReferralCustomerBankAccountFromStripe(referralCustomerAPIKey string, paymentMethodID string, mandateData *MandateData, priority PaymentMethodPriority) (out *PaymentMethodObject, err error) {
	return c.AddReferralCustomerBankAccountFromStripeWithContext(context.Background(), referralCustomerAPIKey, paymentMethodID, mandateData, priority)
}

// AddReferralCustomerBankAccountFromStripeWithContext performs the same operation as AddReferralCustomerBankAccountFromStripe, but allows
// specifying a context that can interrupt the request.
func (c *Client) AddReferralCustomerBankAccountFromStripeWithContext(ctx context.Context, referralCustomerAPIKey string, financialConnectionsID string, mandateData *MandateData, priority PaymentMethodPriority) (out *PaymentMethodObject, err error) {
	client := &Client{
		APIKey: referralCustomerAPIKey,
		Client: c.client(), // pass the current client's inner http.Client (configured to record) to the new client
	}

	params := map[string]interface{}{
		"financial_connections_id": financialConnectionsID,
		"mandate_data":             mandateData,
		"priority":                 c.GetPaymentEndpointByPrimaryOrSecondary(priority),
	}

	err = client.do(ctx, http.MethodPost, "bank_accounts", params, &out)
	return
}

// RetrieveEasypostStripeAPIKey retrieves EasyPost's Stripe public API key.
func (c *Client) RetrieveEasypostStripeAPIKey() (out string, err error) {
	return c.RetrieveEasypostStripeAPIKeyWithContext(context.Background())
}

// RetrieveEasypostStripeAPIKeyWithContext performs the same operation as RetrieveEasypostStripeAPIKey, but allows
// specifying a context that can interrupt the request.
func (c *Client) RetrieveEasypostStripeAPIKeyWithContext(ctx context.Context) (out string, err error) {
	response := &stripeAPIKeyResponse{}
	err = c.do(ctx, http.MethodGet, "partners/stripe_public_key", nil, &response)
	if err != nil {
		return
	}

	out = response.PublicKey
	return
}

// BetaAddPaymentMethod adds Stripe payment method to referral customer.
func (c *Client) BetaAddPaymentMethod(stripeCustomerID string, paymentMethodReference string, priority PaymentMethodPriority) (out *PaymentMethodObject, err error) {
	return c.BetaAddPaymentMethodWithContext(context.Background(), stripeCustomerID, paymentMethodReference, priority)
}

// BetaAddPaymentMethodWithContext performs the same operation as BetaAddPaymentMethod, but allows
// specifying a context that can interrupt the request.
func (c *Client) BetaAddPaymentMethodWithContext(ctx context.Context, stripeCustomerID string, paymentMethodReference string, priority PaymentMethodPriority) (out *PaymentMethodObject, err error) {
	wrappedParams := map[string]interface{}{
		"payment_method": map[string]interface{}{
			"stripe_customer_id":       stripeCustomerID,
			"payment_method_reference": paymentMethodReference,
			"priority":                 c.GetPaymentEndpointByPrimaryOrSecondary(priority),
		},
	}

	err = c.do(ctx, http.MethodPost, "/beta/referral_customers/payment_method", wrappedParams, &out)
	return
}

// BetaRefundByAmount refunds a recent payment by amount in cents.
func (c *Client) BetaRefundByAmount(refundAmount int) (out *BetaPaymentRefund, err error) {
	return c.BetaRefundByAmountWithContext(context.Background(), refundAmount)
}

// BetaRefundByAmountWithContext performs the same operation as BetaRefundByAmount, but allows
// specifying a context that can interrupt the request.
func (c *Client) BetaRefundByAmountWithContext(ctx context.Context, refundAmount int) (out *BetaPaymentRefund, err error) {
	params := map[string]interface{}{
		"refund_amount": refundAmount,
	}

	err = c.do(ctx, http.MethodPost, "/beta/referral_customers/refunds", params, &out)
	return
}

// BetaRefundByPaymentLog refunds a payment by payment log ID.
func (c *Client) BetaRefundByPaymentLog(paymentLogID string) (out *BetaPaymentRefund, err error) {
	return c.BetaRefundByPaymentLogWithContext(context.Background(), paymentLogID)
}

// BetaRefundByPaymentLogWithContext performs the same operation as BetaRefundByPaymentLog, but allows
// specifying a context that can interrupt the request.
func (c *Client) BetaRefundByPaymentLogWithContext(ctx context.Context, paymentLogID string) (out *BetaPaymentRefund, err error) {
	params := map[string]interface{}{
		"payment_log_id": paymentLogID,
	}

	err = c.do(ctx, http.MethodPost, "/beta/referral_customers/refunds", params, &out)
	return
}

// BetaCreateCreditCardClientSecret creates a client secret to use with Stripe when adding a credit card.
func (c *Client) BetaCreateCreditCardClientSecret() (out *clientSecretResponse, err error) {
	return c.BetaCreateCreditCardClientSecretWithContext(context.Background())
}

// BetaCreateCreditCardClientSecretWithContext performs the same operation as BetaCreateCreditCardClientSecret, but allows
// specifying a context that can interrupt the request.
func (c *Client) BetaCreateCreditCardClientSecretWithContext(ctx context.Context) (out *clientSecretResponse, err error) {
	out = &clientSecretResponse{}
	err = c.do(ctx, http.MethodPost, "/beta/setup_intents", nil, out)
	return
}

// BetaCreateBankAccountClientSecret creates a client secret to use with Stripe when adding a bank account.
func (c *Client) BetaCreateBankAccountClientSecret() (out *clientSecretResponse, err error) {
	return c.BetaCreateBankAccountClientSecretWithContext(context.Background())
}

// BetaCreateBankAccountClientSecretWithContext performs the same operation as BetaCreateBankAccountClientSecret, but allows
// specifying a context that can interrupt the request.
func (c *Client) BetaCreateBankAccountClientSecretWithContext(ctx context.Context) (out *clientSecretResponse, err error) {
	out = &clientSecretResponse{}
	err = c.do(ctx, http.MethodPost, "/beta/financial_connections_sessions", nil, out)
	return
}

// BetaCreateBankAccountClientSecretWithReturnURL creates a client secret to use with Stripe when adding a bank account.
func (c *Client) BetaCreateBankAccountClientSecretWithReturnURL(returnURL string) (out *clientSecretResponse, err error) {
	return c.BetaCreateBankAccountClientSecretWithReturnURLWithContext(context.Background(), returnURL)
}

// BetaCreateBankAccountClientSecretWithReturnURLWithContext performs the same operation as BetaCreateBankAccountClientSecretWithReturnURL, but allows
// specifying a context that can interrupt the request.
func (c *Client) BetaCreateBankAccountClientSecretWithReturnURLWithContext(ctx context.Context, returnURL string) (out *clientSecretResponse, err error) {
	out = &clientSecretResponse{}
	params := map[string]interface{}{
		"return_url": returnURL,
	}
	err = c.do(ctx, http.MethodPost, "/beta/financial_connections_sessions", params, out)
	return
}
