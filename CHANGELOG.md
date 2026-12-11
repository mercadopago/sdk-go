## VERSION 1.18.0 - 2026-12-11
- feat(payment): add optional `PointOfInteractionRequest.Location` and `PointOfInteractionResponse.Location` (`state_id`, `source`) for sellers that must inform the province or state of a credential-on-file payment for tax reasons; `nil` omits it and the SDK does not validate the values
- fix(payment): `TransactionDataRequest.FirstTransaction` is now `*bool`, so `first_transaction` is sent whenever the integrator sets it, including `false`, and omitted when `nil`; previously a `bool` tagged `omitempty` could never send `false`, which every charge after the one that stores the card requires. The SDK does not infer the flag from other fields. This breaks only at compile time for code that assigns a `bool` literal (use a pointer, e.g. `v := false; FirstTransaction: &v`); there is no other runtime change
- fix(payment): map `network_transaction_link_id` in `expanded.gateway.reference`, where the API returns the card-network identifiers flat; `ReferenceResponse.NetworkData` (added in 1.15.0) is removed because the API never returns `network_data` in that node; this breaks only at compile time for code that referenced the field (it was always nil, so there is no runtime change). `network_data` in `point_of_interaction.transaction_data` (request and response) is unchanged
- fix(config): `WithExpandNodes` now sends the documented `X-Expand-Response-Nodes` header instead of `X-Expand-Responde-Nodes`; the option is unchanged and the API accepts both spellings. Test mocks or proxies that match the old header name literally must be updated
- docs: add credential-on-file payment examples (CIT, recurring MIT, unscheduled MIT)

## VERSION 1.17.0 - 2026-12-03
- feat(order): add Split Payments 1:N allocations, refund participants, split rules, QR discounts, taxes, and cash-out request fields
- feat(order): complete item, shipment, location, and card response models while preserving existing field types and optional request fields
- feat(order): expose Point test status simulation through the optional EventsClient interface
- fix(order): accept object/list payment discounts and boolean/string item warranties in API responses

## VERSION 1.16.1 - 2026-11-25
- fix: accept webhook timestamps in seconds and milliseconds when checking tolerance
- ci: harden workflows and audit dependencies with a supported Go release

## VERSION 1.16.0 - 2026-08-27
- feat: add nested credential-on-file network data, expanded gateway network data, and automatic payment subscription support

## VERSION 1.15.0 - 2026-08-25
- feat: add COF network data support — new fields on `pkg/payment/request.go`, `pkg/payment/response.go`, and `pkg/order/response.go`

## VERSION 1.14.0 - 2026-08-11
- feat(go): expose `SearchAll()` on `PaymentClient`, `CustomerClient`, `PreapprovalClient`, `PreapprovalPlanClient` ([#142](https://github.com/mercadopago/sdk-go/pull/142))
- feat(order): add Automatic Payments example — two-step recurring flow ([#142](https://github.com/mercadopago/sdk-go/pull/142))
- feat: add `Delete` to `CustomerClient`, `Get` to `CardTokenClient`, `GetPaymentIntentList` and `GetPaymentIntentStatus` to `PointClient` ([#142](https://github.com/mercadopago/sdk-go/pull/142))
- fix(order): rename `PrevTransactionRef` to `PreviousTransactionReference` in stored credential ([#142](https://github.com/mercadopago/sdk-go/pull/142))
- ci: standardize CI/CD workflows, fix Go matrix and govulncheck ([#145](https://github.com/mercadopago/sdk-go/pull/145))

## VERSION 1.13.0 - 2026-08-04
- feat: SDK ergonomics — typed errors, configurable retry and auto-pagination ([#143](https://github.com/mercadopago/sdk-go/pull/143)). New typed error hierarchy with 12 specific subtypes per HTTP status code. Request config gains optional `MaxRetries`, `RetryOn`, `InitialDelayMs`, `MaxDelayMs` and `OnRetry` callback. New auto-pagination support on search endpoints.
- feat: add missing API methods — `DisbursementRefund.List()`, `AdvancedPayment.Update()`, `CustomerCard.Update()`, `Payment.Update()` ([#141](https://github.com/mercadopago/sdk-go/pull/141))
- feat: add CREDENTIAL_ON_FILE messaging fields to Payment types ([#137](https://github.com/mercadopago/sdk-go/pull/137)): `FirstTransaction`, `Storage`, `TransactionInitiator`, `Reference`
- Bump `actions/checkout` to `v7.0.1` ([#140](https://github.com/mercadopago/sdk-go/pull/140))
- Bump `actions/setup-go` to `v7.0.0` ([#136](https://github.com/mercadopago/sdk-go/pull/136))

## VERSION 1.12.1 - 2026-07-22
- Patch release: dependency updates and bug fixes.

## VERSION 1.12.0 - 2026-06-30
- Orders: added Checkout Pro request and response fields.

## VERSION 1.11.0 - 2026-05-27
- AdvancedPayment: marketplace split-payment management — Create, Get, Search, Update, Capture, Cancel, UpdateReleaseDate (`POST/GET/PUT /v1/advanced_payments`).
- DisbursementRefund: refund management for split payments — ListAll, CreateAll, Create (`GET/POST /v1/advanced_payments/{id}/refunds`).
- Chargeback: read-only access to payment dispute records — Get, Search (`GET /v1/chargebacks`).

## VERSION 1.10.0

Added webhook capability

## VERSION 1.9.1

Updated inline comments within codebase and PSE fields in orders

## VERSION 1.9.0

Updated go version

## VERSION 1.8.1

Added search orders

## VERSION 1.8.0

Added support for 3DS (3D Secure) in Orders.

## VERSION 1.7.0

Added Orders fields

## VERSION 1.6.0

Added CBP fields

## VERSION 1.5.0

Update release version to 1.5.0

## VERSION 1.4.1

Fix `store_id` in `DeviceResponse` to accept string values.

## VERSION 1.4.0

Include `network-transaction-id`

## VERSION 1.3.0

Include Order Industry Data Fields and Example

## VERSION 1.2.0

Include Payment Industry Data Fields and Example

## VERSION 1.1.0

Include Order feature

## VERSION 1.0.9

Fix `FirstInvoiceOffset` to int in `Response`

## VERSION 1.0.8

Fix `LastChargedAmount` to float64 in `Response`

## VERSION 1.0.7

Fix `CardID` to string in `Response` from the `pre-approval flow`

Fix `UserID` to int64

## VERSION 1.0.6

Include `reference_id` in `DataResponse` in `PaymentMethodResponse` in `Payment`.

Include `external_reference_id` in `DataResponse` in `PaymentMethodResponse` in `Payment`.

Include `external_resource_url` in `DataResponse` in `PaymentMethodResponse` in `Payment`.

## VERSION 1.0.5

Fix `is_same_bank_account_owner` type. Now it is `bool` instead of `string`.

## VERSION 1.0.4

Include `sub_type` in `PointOfInteractionRequest` in `Payment`.

## VERSION 1.0.3

Include `sub_merchant` in `ForwardData` in `Payment`.

## VERSION 1.0.2

Fix `differential_pricing_id` type. Now it is `int` instead of `string`.

## VERSION 1.0.1

Solution for issue [56](https://github.com/mercadopago/sdk-go/issues/56).

## VERSION 1.0.0

Initial release
