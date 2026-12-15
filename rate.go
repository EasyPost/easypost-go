package easypost

import (
	"context"
	"net/http"
)

// A Rate contains information on shipping cost and delivery time.
type Rate struct {
	ID                     string       `json:"id,omitempty" url:"id,omitempty"`
	Object                 string       `json:"object,omitempty" url:"object,omitempty"`
	Mode                   string       `json:"mode,omitempty" url:"mode,omitempty"`
	CreatedAt              *DateTime    `json:"created_at,omitempty" url:"created_at,omitempty"`
	UpdatedAt              *DateTime    `json:"updated_at,omitempty" url:"updated_at,omitempty"`
	Service                string       `json:"service,omitempty" url:"service,omitempty"`
	Carrier                string       `json:"carrier,omitempty" url:"carrier,omitempty"`
	CarrierAccountID       string       `json:"carrier_account_id,omitempty" url:"carrier_account_id,omitempty"`
	ShipmentID             string       `json:"shipment_id,omitempty" url:"shipment_id,omitempty"`
	Rate                   string       `json:"rate,omitempty" url:"rate,omitempty"`
	Currency               string       `json:"currency,omitempty" url:"currency,omitempty"`
	RetailRate             string       `json:"retail_rate,omitempty" url:"retail_rate,omitempty"`
	RetailCurrency         string       `json:"retail_currency,omitempty" url:"retail_currency,omitempty"`
	ListRate               string       `json:"list_rate,omitempty" url:"list_rate,omitempty"`
	ListCurrency           string       `json:"list_currency,omitempty" url:"list_currency,omitempty"`
	DeliveryDays           int          `json:"delivery_days,omitempty" url:"delivery_days,omitempty"`
	DeliveryDate           *DateTime    `json:"delivery_date,omitempty" url:"delivery_date,omitempty"`
	DeliveryDateGuaranteed bool         `json:"delivery_date_guaranteed,omitempty" url:"delivery_date_guaranteed,omitempty"`
	EstDeliveryDays        int          `json:"est_delivery_days,omitempty" url:"est_delivery_days,omitempty"`
	BillingType            string       `json:"billing_type,omitempty" url:"billing_type,omitempty"`
	Surcharges             []*Surcharge `json:"surcharges,omitempty" url:"surcharges,omitempty"`
}

// A SmartRate contains information on shipping cost and delivery time in addition to time-in-transit details.
type SmartRate struct {
	ID                     string         `json:"id,omitempty" url:"id,omitempty"`
	Object                 string         `json:"object,omitempty" url:"object,omitempty"`
	Mode                   string         `json:"mode,omitempty" url:"mode,omitempty"`
	CreatedAt              *DateTime      `json:"created_at,omitempty" url:"created_at,omitempty"`
	UpdatedAt              *DateTime      `json:"updated_at,omitempty" url:"updated_at,omitempty"`
	Service                string         `json:"service,omitempty" url:"service,omitempty"`
	Carrier                string         `json:"carrier,omitempty" url:"carrier,omitempty"`
	CarrierAccountID       string         `json:"carrier_account_id,omitempty" url:"carrier_account_id,omitempty"`
	ShipmentID             string         `json:"shipment_id,omitempty" url:"shipment_id,omitempty"`
	Rate                   float64        `json:"rate,omitempty" url:"rate,omitempty"`
	Currency               string         `json:"currency,omitempty" url:"currency,omitempty"`
	RetailRate             float64        `json:"retail_rate,omitempty" url:"retail_rate,omitempty"`
	RetailCurrency         string         `json:"retail_currency,omitempty" url:"retail_currency,omitempty"`
	ListRate               float64        `json:"list_rate,omitempty" url:"list_rate,omitempty"`
	ListCurrency           string         `json:"list_currency,omitempty" url:"list_currency,omitempty"`
	DeliveryDays           int            `json:"delivery_days,omitempty" url:"delivery_days,omitempty"`
	DeliveryDate           *DateTime      `json:"delivery_date,omitempty" url:"delivery_date,omitempty"`
	DeliveryDateGuaranteed bool           `json:"delivery_date_guaranteed,omitempty" url:"delivery_date_guaranteed,omitempty"`
	EstDeliveryDays        int            `json:"est_delivery_days,omitempty" url:"est_delivery_days,omitempty"`
	TimeInTransit          *TimeInTransit `json:"time_in_transit,omitempty" url:"time_in_transit,omitempty"`
	BillingType            string         `json:"billing_type,omitempty" url:"billing_type,omitempty"`
}

// A StatelessRate contains information on shipping cost and delivery time, but does not have an ID (is ephemeral).
type StatelessRate struct {
	BillingType            string    `json:"billing_type,omitempty" url:"billing_type,omitempty"`
	Carrier                string    `json:"carrier,omitempty" url:"carrier,omitempty"`
	CarrierAccountID       string    `json:"carrier_account_id,omitempty" url:"carrier_account_id,omitempty"`
	Currency               string    `json:"currency,omitempty" url:"currency,omitempty"`
	DeliveryDate           *DateTime `json:"delivery_date,omitempty" url:"delivery_date,omitempty"`
	DeliveryDateGuaranteed bool      `json:"delivery_date_guaranteed,omitempty" url:"delivery_date_guaranteed,omitempty"`
	DeliveryDays           int       `json:"delivery_days,omitempty" url:"delivery_days,omitempty"`
	EstDeliveryDays        int       `json:"est_delivery_days,omitempty" url:"est_delivery_days,omitempty"`
	ListCurrency           string    `json:"list_currency,omitempty" url:"list_currency,omitempty"`
	ListRate               string    `json:"list_rate,omitempty" url:"list_rate,omitempty"`
	Mode                   string    `json:"mode,omitempty" url:"mode,omitempty"`
	Object                 string    `json:"object,omitempty" url:"object,omitempty"`
	Rate                   string    `json:"rate,omitempty" url:"rate,omitempty"`
	RetailCurrency         string    `json:"retail_currency,omitempty" url:"retail_currency,omitempty"`
	RetailRate             string    `json:"retail_rate,omitempty" url:"retail_rate,omitempty"`
	Service                string    `json:"service,omitempty" url:"service,omitempty"`
	ShipmentID             string    `json:"shipment_id,omitempty" url:"shipment_id,omitempty"`
}

// TimeInTransit provides details on the probability your package will arrive within a certain number of days
type TimeInTransit struct {
	Percentile50 int `json:"percentile_50,omitempty" url:"percentile_50,omitempty"`
	Percentile75 int `json:"percentile_75,omitempty" url:"percentile_75,omitempty"`
	Percentile85 int `json:"percentile_85,omitempty" url:"percentile_85,omitempty"`
	Percentile90 int `json:"percentile_90,omitempty" url:"percentile_90,omitempty"`
	Percentile95 int `json:"percentile_95,omitempty" url:"percentile_95,omitempty"`
	Percentile97 int `json:"percentile_97,omitempty" url:"percentile_97,omitempty"`
	Percentile99 int `json:"percentile_99,omitempty" url:"percentile_99,omitempty"`
}

// Surcharge provides a list of surcharges and their details for a rate
type Surcharge struct {
	Object       string `json:"object,omitempty" url:"object,omitempty"`
	Type         string `json:"type,omitempty" url:"type,omitempty"`
	Category     string `json:"category,omitempty" url:"category,omitempty"`
	Amount       string `json:"amount,omitempty" url:"amount,omitempty"`
	ListAmount   string `json:"list_amount,omitempty" url:"list_amount,omitempty"`
	RetailAmount string `json:"retail_amount,omitempty" url:"retail_amount,omitempty"`
	Currency     string `json:"currency,omitempty" url:"currency,omitempty"`
}

// GetStatelessRatesResult is the full response from the beta stateless rates
// endpoint, including rates and any rating errors in Messages.
type GetStatelessRatesResult struct {
	FromAddress *Address          `json:"from_address,omitempty" url:"from_address,omitempty"`
	ToAddress   *Address          `json:"to_address,omitempty" url:"to_address,omitempty"`
	Parcel      *Parcel           `json:"parcel,omitempty" url:"parcel,omitempty"`
	Options     *ShipmentOptions  `json:"options,omitempty" url:"options,omitempty"`
	Messages    []*CarrierMessage `json:"messages,omitempty" url:"messages,omitempty"`
	Rates       []*StatelessRate  `json:"rates,omitempty" url:"rates,omitempty"`
}

// GetRate retrieves a previously-created rate by its ID.
func (c *Client) GetRate(rateID string) (out *Rate, err error) {
	return c.GetRateWithContext(context.Background(), rateID)
}

// GetRateWithContext performs the same operation as GetRate, but allows
// specifying a context that can interrupt the request.
func (c *Client) GetRateWithContext(ctx context.Context, rateID string) (out *Rate, err error) {
	err = c.do(ctx, http.MethodGet, "rates/"+escapePathSegment(rateID), nil, &out)
	return
}

// BetaGetStatelessRates fetches a stateless rates response, including any
// rating errors in the Messages field. Read rates from the Rates field.
func (c *Client) BetaGetStatelessRates(in *Shipment) (out *GetStatelessRatesResult, err error) {
	return c.BetaGetStatelessRatesWithContext(context.Background(), in)
}

// BetaGetStatelessRatesWithContext performs the same operation as BetaGetStatelessRates,
// but allows specifying a context that can interrupt the request.
func (c *Client) BetaGetStatelessRatesWithContext(ctx context.Context, in *Shipment) (out *GetStatelessRatesResult, err error) {
	req := &createShipmentRequest{Shipment: in}
	err = c.do(ctx, http.MethodPost, "/beta/rates", &req, &out)
	return
}

// LowestStatelessRate gets the lowest stateless rate from a list of stateless rates
func (c *Client) LowestStatelessRate(rates []*StatelessRate) (out StatelessRate, err error) {
	return c.LowestStatelessRateWithCarrier(rates, nil)
}

// LowestStatelessRateWithCarrier performs the same operation as LowestStatelessRate,
// but allows specifying a list of carriers for the lowest rate
func (c *Client) LowestStatelessRateWithCarrier(rates []*StatelessRate, carriers []string) (out StatelessRate, err error) {
	return c.LowestStatelessRateWithCarrierAndService(rates, carriers, nil)
}

// LowestStatelessRateWithCarrierAndService performs the same operation as LowestStatelessRate,
// but allows specifying a list of carriers and service for the lowest rate
func (c *Client) LowestStatelessRateWithCarrierAndService(rates []*StatelessRate, carriers []string, services []string) (out StatelessRate, err error) {
	return c.lowestStatelessRate(rates, carriers, services)
}
