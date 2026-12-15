# CHANGELOG

## Next Release

- Encodes ids and other path parameters as single URL path segments and returns an `InvalidParameterError` for empty, `.` and `..` values, so an id containing `/` or `..` can no longer redirect a request to a different API resource
- Adds `InvalidParameterError`

## v6.1.2 (2026-12-10)

- Fixes `DeletePaymentMethod` and `FundWallet` panicking with a nil pointer dereference instead of returning the error when the payment method lookup fails
- Fixes `BuildErrorFromResponse` panicking with a nil pointer dereference when an error response body is `null`
- Fixes `LibraryError.Error` panicking when the API error message is not a string (e.g. a list of messages)
- Fixes API errors reporting `<nil>` as the message when the response has no `error` object; they now fall back to the HTTP status text
- Fixes a failure to read an error response body being hidden; the read error is now included in the error message
- Fixes `DeletePaymentMethod` and `FundWallet` treating an unknown payment method type as a credit card instead of returning an error
- Fixes `LowestShipmentRate`, `LowestOrderRate`, `LowestPickupRate` and `LowestStatelessRate` (and their `WithCarrier` and `WithCarrierAndService` variants) returning the wrong rate when a rate's price can't be parsed; they now return an `InvalidObjectError`
- Fixes GET and DELETE requests silently dropping query parameters that can't be encoded; the encoding error is now returned
- Fixes an invalid `MockRequestMatchRule.URLRegexPattern` silently never matching; the regex error is now returned

## v6.1.1 (2026-12-09)

- Fixes `LowestSmartrate` returning "No rates found matching the given filters" instead of the API error when fetching smartrates fails

## v6.1.0 (2026-12-08)

- Adds `CommerceType` to `ShipmentOptions` (`commerce_type`: `B2B`, `B2C`, `C2B` or `C2C`) for the [EU regulatory updates](https://docs.easypost.com/guides/eu-regulatory-updates-guide)
- Fixes requests overwriting the `Timeout` of `http.DefaultClient` or of the `*http.Client` set on `Client.Client`
- Fixes `LowestStatelessRate`, `LowestStatelessRateWithCarrier` and `LowestStatelessRateWithCarrierAndService` returning a more expensive rate when several stateless rates share the same carrier and service

## v6.0.2 (2026-11-30)

- Fixes `GetNextShipmentPage` dropping the `StartDateTime` and `EndDateTime` filters of the original list call (thanks @pcbeingused33)
- Fixes `GetNextEventPage`, `GetNextInsurancePage`, `GetNextPickupPage`, `GetNextRefundPage` and `GetNextScanFormPage` dropping the `StartDateTime` and `EndDateTime` filters of the original list call
- Fixes `GetNextClaimPage` sending both `before_id` and `after_id` when the original list call used `AfterID`

## v6.0.1 (2026-11-25)

- Fixes `ListClaims` and `ListShipments` panicking with a nil pointer dereference when called with `nil` options (thanks @pcbeingused33)
- Fixes `UpdateWebhook` panicking with a nil pointer dereference when called with `nil` options

## v6.0.0 (2026-11-17)

See our [Upgrade Guide](UPGRADE_GUIDE.md#upgrading-from-5x-to-60) for more details.

- BREAKING: The module path is now `github.com/EasyPost/easypost-go/v6`; update your imports and `go get github.com/EasyPost/easypost-go/v6`
- BREAKING: Drops support for Go 1.16 through 1.19
  - Minimum supported version is now Go 1.20
- Bumps dependencies: `golang.org/x/text` v0.11.0 to v0.22.0 and `github.com/google/go-querystring` v1.1.0 to v1.2.0
  - Known issue: `govulncheck` reports [GO-2026-5970](https://pkg.go.dev/vuln/GO-2026-5970) (CVE-2026-56852, an infinite loop in `golang.org/x/text` on invalid UTF-8) as reachable through `ValidateWebhook`/`ValidateWebhookWithContext`, which normalizes your own webhook secret. The risk is low. The fix needs Go 1.25, so it isn't included here; on Go 1.25 or later you can require `golang.org/x/text` v0.41.0 or later in your own module, which also clears GO-2026-6629
- BREAKING: Renames exported identifiers to use Go initialisms (e.g. `Id` to `ID`, `Url` to `URL`); JSON and URL tags are unchanged
  - Types: `ExternalApiError`, `UnknownHttpError`
  - Functions: `RetrieveEasypostStripeApiKey(WithContext)`, `BetaCreateBankAccountClientSecretWithReturlUrl` to `BetaCreateBankAccountClientSecretWithReturnURL` (fixes the `Returl` typo), `BetaCreateBankAccountClientSecretWithReturnUrlWithContext`
  - Variables: `ApiDidNotReturnErrorDetails`, `ApiErrorDetailsParsingError`, `JsonDeserializationErrorMessage`, `JsonNoDataErrorMessage`, `JsonSerializationErrorMessage`, `NoUserFoundForId`
  - Struct fields: `BetaPaymentRefund.PaymentLogId`, `Claim.InsuranceId`, `Claim.ShipmentId`, `CustomerPortalAccountLinkParameters.UserId/RefreshUrl/ReturnUrl`, `EmbeddablesSession.SessionId`, `EmbeddablesSessionParameters.UserId`, `MandateData.IpAddress`, `MockRequestMatchRule.UrlRegexPattern`, `RequestHookEvent.Id/Url`, `ResponseHookEvent.HttpStatus/Id/Url`, `TaxIdentifier.TaxId/TaxIdType`
- Upgrades golangci-lint to v2
- BREAKING: Changes `ShipmentOptions.Machinable` from `bool` to `*bool` so an explicit `false` is sent; callers use `easypost.BoolPtr(...)`. Previously `false` was dropped and most USPS paths rated the parcel as machinable (closes #297, thanks @pcbeingused33)
- Fixes `BetaRefundByAmount` and `BetaRefundByPaymentLog` failing to decode a successful response
- Fixes `BetaAddPaymentMethod` failing to decode a successful response
- Fixes `AddReferralCustomerBankAccountFromStripe` sending `mandata_data` instead of `mandate_data`
- BREAKING: `BetaGetStatelessRates` and `BetaGetStatelessRatesWithContext` now return the full response (`*GetStatelessRatesResult`) rather than only the `rates` key, so rating errors and other fields are available. Read rates from the `Rates` field.
- BREAKING: Removes the singular `TrackingCode` parameter from `ListTrackersOptions`. Use `TrackingCodes` to filter the tracker list by one or more tracking codes, or `GetTracker` to retrieve a single tracker by ID.
- BREAKING: Removes `TrackingCode` from `ListTrackersResult`. `GetNextTrackerPage` now carries `TrackingCodes`, `StartDateTime`, and `EndDateTime` forward.
- `ListTrackersOptions.TrackingCodes` is now sent as `tracking_codes[]`, which fixes filtering the tracker list by more than one tracking code.

## v5.13.0 (2026-11-09)

- Adds `DeliveryEvidence` property and model to `Tracker` model

## v5.12.0 (2026-10-29)

- Adds `ManufacturerProductID` and `StandardizedProductID` to `CustomsItem`
- Adds `Address` to `TaxIdentifier`
- Adds `CarrierOptions` to `ShipmentOptions` (e.g. UPS `shipper_type` and `consignee_type`)

## v5.11.0 (2026-10-27)

- Adds `Surcharges` property to `Rate` model
- Adds support for `FedexDefaultAccount`, `GofoWalletAccount`, `UpsDapAccount`, `UniUniWalletAccount`, and `VehoWalletAccount` by properly routing carrier-account create requests to the `/carrier_accounts/open` endpoint

## v5.10.1 (2026-09-29)

- Fixes `ListEndShipperResult` using an incorrect `endshippers` JSON/URL tag instead of `end_shippers`, which prevented the `EndShippers` field from being populated when listing end shippers

## v5.10.0 (2026-09-24)

- Removes the deprecated, unusable `AddReferralCustomerCreditCard` function
  - Stripe has disabled the ability to pass plain credit card details over the wire and now requires using [Stripe.js/Elements/Checkout](https://support.stripe.com/questions/card-tokenization-restrictions-using-publishable-keys). Follow the [Decentralized (EasyPost-Manage Billing) Guide](https://docs.easypost.com/guides/get-started-with-forge/easypost-managed-billing-guide#referralcustomer-billing-management) for more details on the new flow to use.
  - Makes `RetrieveEasypostStripeApiKey` public to help facilitate adding credit cards using Stripe.js

## v5.9.1 (2026-09-09)

- Fixes calling `UnmarshalJSON` on `Event` objects in Go 1.27

## v5.9.0 (2026-06-25)

- Adds `params` to `RequestFedExPin` ensuring users can pass `easypost_details` to the call

## v5.8.1 (2026-03-10)

- Fixes the possibility for a panic when listing claims, reports, shipments, or trackers (closes #276)

## v5.8.0 (2026-02-25)

- Adds generic `MakeAPICall` function

## v5.7.0 (2026-02-20)

- Adds the following functions:
  - `RegisterFedExAddress`
  - `RequestFedExPin`
  - `ValidateFedExPin`
  - `SubmitFedExInvoice`

## v5.6.0 (2026-02-03)

- Adds the following functions usable by child and referral customer users:
  - `CreateAPIKey`
  - `DeleteAPIKey`
  - `EnableAPIKey`
  - `DisableAPIKey`
- Adds `DeleteTracker` function
- Adds `LineItems` to `Shipment` object

## v5.5.0 (2025-11-24)

- Adds the following functions:
  - `CreateCustomerPortalAccountLink`
  - `CreateEmbeddablesSession`

## v5.4.0 (2025-11-10)

- Adds support for `UspsShipAccount`
- Adds `RetrieveTrackerBatch` function
- Adds `VerifyCarrier` address param

## v5.3.1 (2025-10-16)

- Corrects the type of `CarrierInsuranceAmount` from string to float64

## v5.3.0 (2025-09-12)

- Adds `CarrierInsuranceAmount` to `ShipmentOptions`

## v5.2.1 (2025-09-08)

- Switches a `break` to a `continue` when calling `lowestSmartRate` so that if a rate doesn't match, we move on to the next rate instead of continuing the logic (closes #253)

## v5.2.0 (2025-06-18)

- Adds the following functions
  - `CreateAndBuyLumaShipment`
  - `BuyLumaShipment`
  - `GetLumaPromise`
- Corrects error message for Oauth carrier account creation

## v5.1.0 (2025-05-29)

- Add `Reference` to Claims

## v5.0.1 (2025-05-27)

- Corrects the endpoint used for creating/updating UPS accounts

## v5.0.0 (2025-04-29)

See our [Upgrade Guide](UPGRADE_GUIDE.md#upgrading-from-4x-to-50) for more details.

- Adds `WebhookCustomHeader` type, allowing `custom_headers: []WebhookCustomHeader` to be passed when creating/updating a webhook.
- Adds the following functions to assist ReferralCustomers add credit cards and bank accounts:
  - `AddReferralCustomerCreditCardFromStripe`
  - `AddReferralCustomerBankAccountFromStripe`
  - `BetaCreateCreditCardClientSecret`
  - `BetaCreateBankAccountClientSecret`
  - `BetaCreateBankAccountClientSecretWithReturlUrl`
- Routes `AmazonShippingAccount` to correct endpoint on create
- Adds `TrackingCodes` to tracker list function
- Adds `EstDeliveryDate` to `TrackerDetail`
- Fixes error parsing
  - Allows for alternative format of `errors` field (previously we deserialized the `errors` field into a list of `Error` objects; however, sometimes the errors are simply a list of strings. This change makes the `errors` field an `interface`, allowing for either the renamed `FieldError` object or a list of strings. Users will need to check for the type of error returned and handle appropriately)
  - Renamed the `Error` struct to `FieldError` to better match API docs and language
- Address `Verify` and `VerifyStrict` params changed from lists of strings to bools
- Swaps order of params for `UpdateBrand` so `ID` comes first followed by params like every other function
- Renames errors to match other error names
  - `EndOfPaginationErrorType` to `EndOfPaginationError`
  - `MissingWebhookSignatureErrorType` to `MissingWebhookSignatureError`
  - `MismatchWebhookSignatureErrorType` to `MismatchWebhookSignatureError`
- Renames `CreateWebhookWithDetails` to `CreateWebhook`
- Removes the deprecated `create_list` tracker endpoint function as it is no longer available via API

## v4.6.0 (2024-08-16)

- Add improved inheritance tree for error types, allowing end-user to properly cast and check for specific error types and sub-types

## v4.5.1 (2024-08-09)

- Update HTTP logic to use query for GET/DELETE requests and body for POST/PUT/PATCH requests
- Fix parameters for retrieving next page of child users

## v4.5.0 (2024-07-24)

- Add new claim-related functions: `CreateClaim`, `GetClaim`, `ListClaims`, `GetNextClaimPage` and `CancelClaim`

## v4.4.0 (2024-07-16)

- Adds new `EstimateDeliveryDateForZipPair`, `RecommendShipDateForShipment` and `RecommendShipDateForZipPair`
- New `CreateUpsCarrierAccount` and `UpdateUpsCarrierAccount` methods and associated parameter structs, required to use for UPS accounts due to new `/ups_oauth_registrations` endpoint.
  - Starting `2024-08-05`, UPS accounts will require a new payload to register or update. See [UPS OAuth 2.0 Update](https://support.easypost.com/hc/en-us/articles/26635027512717-UPS-OAuth-2-0-Update) for more details.
  - Attempting to use the generic `CreateCarrierAccount` and `UpdateCarrierAccount` methods with UPS accounts will throw an `InvalidFunctionError`.

## v4.3.1 (2024-07-01)

- Adds missing `Readable` and `Logo` fields to `CarrierType` struct

## v4.3.0 (2024-04-15)

- Adds `ContentDescription`, `DropoffMaxDatetime`, and `PickupMaxDatetime` shipment options

## v4.2.0 (2024-04-10)

- Fix payment method funding and deletion failures due to undetermined payment method type
- Adds `RefundInsurance` function in Insurance service for requesting a refund for a standalone insurance

## v4.1.1 (2024-03-26)

- Fix `DateTime`-type parameters not being included in GET requests

## v4.1.0 (2024-01-08)

- Add `ListChildUsers` and `GetNextChildUserPage` functions to `User` service

## v4.0.0 (2023-12-06)

See our [Upgrade Guide](UPGRADE_GUIDE.md#upgrading-from-3x-to-40) for more details.

- Removes the undocumented `CreateAndBuy` function from the Batch service. The proper usage is to create a batch first and buy it separately
- Removed `CarbonOffset` parameter from `createShipmentRequest`, `buyShipmentRequest`, and `buyShipmentRequest` structs as EasyPost now offers Carbon Neutral shipments by default for free

## v3.2.0 (2023-10-11)

- Add `GetAPIKeysForUser` under API Key service to retrieve API keys for a specific user ID

## v3.1.0 (2023-09-29)

- Adds `CommercialInvoiceSignature` and `CommercialInvoiceLetterhead` shipment options

## v3.0.1 (2023-09-05)

- Fix endpoint for creating a FedEx Smartpost carrier account

## v3.0.0 (2023-08-03)

See our [Upgrade Guide](UPGRADE_GUIDE.md#upgrading-from-2x-to-30) for more details.

- Drop support for Go 1.15
  - Minimum supported version is now Go 1.16
- Adds specific error types for API and local errors
  - All errors inherit the `LibraryError` interface
    - API errors inherit the `APIError` interface, which inherits the `LibraryError` interface
    - Local errors inherit the `LocalError` interface, which inherits the `LibraryError` interface
  - Common error messages are now available as constants for parsing (e.g. regex)
- All uses of `*time.Time` have been replaced with new `easypost.DateTime` class
  - `DateTime` is a wrapper around `time.Time` that handles unexpected date formats from the API
- Previously-marked deprecated functions and structs have been removed:
  - `ListReportOptions` struct -> use `ListOptions` struct instead
  - Beta carrier metadata functions -> use non-beta functions instead
  - `LowestRate` shipment functions -> use `LowestShipmentRate` functions instead
  - `CreateWebhook` function -> use `CreateWebhookWithDetails` function instead
  - `EnableWebhook` function -> use `UpdateWebhook` function instead
- `TrackingCodes` string array on `ListTrackersOptions` struct is now `TrackingCode` single string
- `AddShipmentsToBatch` and `RemoveShipmentsFromBatch` functions now explicitly accept `Shipment` structs instead of generic `interface{}` types
  - Functions will no longer accept solely IDs; users will need to provide whole `Shipment` structs

## v2.20.0 (2023-07-28)

- Adds hooks to introspect the request and response of an API call (see `HTTP Hooks` section of the README for more information)

## v2.19.0 (2023-06-06)

- Migrates Carrier Metadata to GA (now available via `GetCarrierMetadata`)

## v2.18.0 (2023-05-02)

- Adds `GetShipmentEstimatedDeliveryDate` and `GetShipmentEstimatedDeliveryDateWithContext` functions

## v2.17.0 (2023-04-26)

- Adds `SuppressETD` to `ShipmentOptions`

## v2.16.0 (2023-04-26)

- Adds missing `CustomsInfo` to the Order struct

## v2.15.0 (2023-04-18)

- Adds `BetaGetCarrierMetadata`, `BetaGetCarrierMetadataWithCarriers`, `BetaGetCarrierMetadataWithTypes`, and `BetaGetCarrierMetadataWithCarriersAndTypes` function
- The `Message` attribute of an `APIError` is now an `interface{}` rather than a `string`, due to potential inconsistent data structure from the API response
  - Behind-the-scenes, the `message` portion of the JSON response is transformed to a concatenated string. Users should be able to safely cast the `Message` attribute to a string when accessing it via `myApiError.Message.(string)`

## v2.14.0 (2023-04-04)

- Adds `GetNextXPage` functions (e.g. `GetNextShipmentPage`) to retrieve the next page of results for a provided paginated list

## v2.13.1 (2023-03-22)

- Adds missing `StatusDetail` property to `Tracker` and `TrackingDetail` structs
- Removes unusable `FullTestTracker` field from `CreateTrackerOptions`

## v2.13.0 (2023-02-17)

- Adds `StatelessRate` object struct, `BetaGetStatelessRates` function to get ephemeral rates.
- Adds `LowestStatelessRate`, `LowestStatelessRateWithCarrier` and `LowestStatelessRateWithCarrierAndService` functions to get the lowest stateless rate from a list of stateless rates.

## v2.12.0 (2023-01-18)

- Adds function to retrieve a specific payload for a specific event, `GetEventPayload`
- Adds `ListPickups` function to `Pickup` to retrieve all pickups

## v2.11.1 (2023-01-11)

- Removes `BetaAddPaymentMethodWithPrimaryOrSecondary` and adds the `primaryOrSecondary` parameter from that function to the `BetaAddPaymentMethod` function which was the initial intention

## v2.11.0 (2023-01-11)

- Adds new beta billing functionality for ReferralCustomer users
  - `BetaAddPaymentMethod` can add a pre-existing Stripe bank account or credit card to your EasyPost account
  - `BetaRefundByAmount` refunds your wallet by a dollar amount
  - `BetaRefundByPaymentLog` refunds you wallet by a PaymentLog ID
- Adds new `PickupMinDatetime` and `DeliveryMaxDatetime` Shipment options

## v2.10.0 (2022-12-07)

- Routes requests for creating a carrier account with a custom workflow (eg: FedEx, UPS) to the correct endpoint when using the `CreateCarrierAccount` function

## v2.9.0 (2022-11-15)

- Adds `LabelSize` shipment option

## v2.8.0 (2022-09-21)

- Adds `EndShipperID` shipment option
- Adds support to pass an `EndShipperID` when buying a shipment
- Adds White Label support:
  - Create a referral customer
  - Update a referral customer's email address
  - List all referral customers
  - Add a credit card to a referral customer's account

## v2.7.0 (2022-08-25)

- Adds `CreateEndShipper()`, `GetEndShipper()`, `ListEndShippers()`, and `UpdateEndShippers()` functions
- Adds `duty_payment` and `duty_payment_account` to Shipment options

## v2.6.0 (2022-08-02)

- Adds Carbon Offset support
  - Adds the ability to create a shipment with carbon offset
  - Adds the ability to buy a shipment with carbon offset
  - Adds the ability to one-call-buy a shipment with carbon offset
  - Adds the ability to re-rate a shipment with carbon offset
- Adds `ValidateWebhook` function that returns your webhook or raises an error if there is a `webhook_secret` mismatch

## v2.5.0 (2022-07-18)

- Add support for generating shipment forms via `GenerateShipmentForm` function

## v2.4.0 (2022-07-11)

- Adds `RetrievePaymentMethods`, `FundWallet` and `DeletePaymentMethod` functions
- Adds `BillingType` in CarrierAccount and Rate structs
- Adds new lowest rate functions for Shipments, Orders and Pickups
- Adds new lowest smartrate functions for Shipments
- Adds OS details to the User-Agent header
- Adds support for webhook secrets
- Update methods now use `patch` instead of `put` behind the scenes to better match the API expectation and documentation. Update functions should still behave the same as before
- Enforces passing an API key on each request (the library will now fail fast instead of sending an impossible-to-service HTTP request)

## v2.3.0 (2022-04-13)

- Adds `Columns` and `AdditionalColumns` params to `Report` struct
- Adds `Declaration` attribute in `CustomsInfo` struct

## v2.2.0 (2022-03-08)

- Adds missing `CreateAndVerifyAddress` and `CreateAndVerifyAddressWithContext` functions

## v2.1.0 (2022-03-07)

- Adds `CreateRefund`, `CreateRefundWithContext`, `ListRefunds`, `ListRefundsWithContext`, `GetRefund`, and `GetRefundWithContext` in the Refund file
- Adds missing `ID` attribute to `Brand` struct
- Fixes a bug where the `AddShipmentsToBatch`, and `AddShipmentsToBatchWithContext` functions wouldn't allow a Shipment object to be passed by changing the params from `string` to `interface{}`
- Fixes a bug where the `RemoveShipmentsFromBatch`, and `RemoveShipmentsFromBatchWithContext` functions wouldn't allow a Shipment IDs to be passed by changing the params from `*Shipment` to `interface{}`
- Fixes the return type of `ListBatchesResult` from `batch` to `insurance`
- Fixes the HTTP method from `GET` to `POST` for `GetBatchLabels` and `GetBatchLabelsWithContext`
- Adds comprehensive test coverage

## v2.0.1 (2022-02-10)

- Corrects namespace for v2 release from `github.com/EasyPost/easypost-go` to `github.com/EasyPost/easypost-go/v2`

## v2.0.0 (2022-02-09)

**NOTE: Do not use this release, use v2.0.1 or later due to this release being incorrectly packaged.**

See our [Upgrade Guide](UPGRADE_GUIDE.md#upgrading-from-1x-to-20) for more details.

- Bumps minimum Go version from `1.12` to `1.15`
- Bumps dependencies
- Lints the entire project
- adds a `client.RetrieveMe()` function to retrieve the authenticated user
- Adds support to one-call buy an order by passing a `Service` and `CarrierAccount`
- Adds support to update user brand via `client.UpdateBrand()`
- Adds support to create a list of trackers via `client.CreateTrackerList()`
- Adds support for getting the lowest rate of a shipment via `client.LowestRate()`
- Adds support to rerate a shipment via the `client.RerateShipment()` method
- Adds a default timeout of 60 seconds to requests. This can be overridden by setting the `Client.Timeout` option in milliseconds
- Fixed a spelling error for `origin_location` on the Tracker struct
- Removed `GetShipmentRates()` and `GetShipmentRatesWithContext()` methods since the shipment struct already has rates. If you need to get new rates for a shipment, please use the `RerateShipment()` method instead
- Adds a `SmartRate` struct since the structure of the `Rate` and `SmartRate` objects are different (previously the SmartRate object borrowed the Rate struct)

## v1.4.0 (2021-10-06)

- Adds support for `TaxIdentifiers`
- Remove experimental undocumented methods `ListTrackersUpdated` and `ListTrackersUpdatedWithContext`

## v1.3.1 (2021-06-23)

- Corrects `CODAmount` from a `float64` to a `string`

## v1.3.0 (2021-05-27)

- Adds `Smartrate` functionality to the `Shipments` object (available by calling `GetShipmentSmartrates()`)

## v1.2.0 (2021-04-06)

- Fix batch scan form functionality; replace GetBatchScanForms with
  CreateBatchScanForms

## v1.1.0 (2020-06-10)

- Update example code.
- Add GetRate method and example.
- Remove ListCustomsInfos, ListCustomsItems, ListOrders and ListPickups
  methods.
- Add GetEvent, ListEvents and ListEventPayloads methods. Add example code
  for using these methods as well as using the Event type in a webhook
  handler.

## v1.0.3 (2020-05-30)

- Fix issue in List actions that take query parameters

## v1.0.2 (2020-05-08)

- Add shipment options for certified and registered mail.
- Changes to unit tests.

## v1.0.1 (2020-03-17)

- Update URL in installation instructions.
- Properly format the carrier_accounts parameter in create shipment requests.
  Prior to this change, specifying a carrier account would result in a failed
  request. This removes the undocumented parameter from the CreateShipment and
  CreateShipmentWithContext methods, and adds a CarrierAccountIDs field to
  the Shipment struct type.
- Add proper struct tag to CarrierAccount.Fields so that it has the proper
  key name when serialized to JSON. Prior to this change, values in the Fields
  field were not recognized by the API.

## v1.0.0 (2019-09-03)

- Initial release.
