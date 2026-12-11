package order

import (
	"encoding/json"
	"strconv"
	"strings"
)

// Request represents the body sent to the MercadoPago Orders API when creating a new order.
// It contains all the information needed to describe the order, including total amount,
// payment transactions, payer details, line items, and checkout configuration.
type Request struct {
	Type                string                 `json:"type,omitempty"`
	TotalAmount         string                 `json:"total_amount,omitempty"`
	ExternalReference   string                 `json:"external_reference,omitempty"`
	CaptureMode         string                 `json:"capture_mode,omitempty"`
	ProcessingMode      string                 `json:"processing_mode,omitempty"`
	Description         string                 `json:"description,omitempty"`
	Marketplace         string                 `json:"marketplace,omitempty"`
	MarketPlaceFee      string                 `json:"marketplace_fee,omitempty"`
	ExpirationTime      string                 `json:"expiration_time,omitempty"`
	CheckoutAvailableAt string                 `json:"checkout_available_at,omitempty"`
	Currency            string                 `json:"currency,omitempty"`
	Transactions        *TransactionRequest    `json:"transactions,omitempty"`
	Payer               *PayerRequest          `json:"payer,omitempty"`
	Items               []ItemsRequest         `json:"items,omitempty"`
	Config              *ConfigRequest         `json:"config,omitempty"`
	Shipment            *ShipmentRequest       `json:"shipment,omitempty"`
	AdditionalInfo      *AdditionalInfoRequest `json:"additional_info,omitempty"`
	Taxes               []TaxRequest           `json:"taxes,omitempty"`
	Discounts           *DiscountsRequest      `json:"discounts,omitempty"`
	Splits              []SplitRequest         `json:"splits,omitempty"`
	// IntegrationData contains integration metadata identifying the integrator, platform,
	// corporation, and sponsor.
	IntegrationData *IntegrationDataRequest `json:"integration_data,omitempty"`
}

// TaxRequest represents an order tax or the payer's fiscal condition.
type TaxRequest struct {
	Type           string `json:"type,omitempty"`
	Value          string `json:"value,omitempty"`
	PayerCondition string `json:"payer_condition,omitempty"`
}

// DiscountsRequest specifies the discounts offered by payment method for an order.
type DiscountsRequest struct {
	PaymentMethods []DiscountPaymentMethodRequest `json:"payment_methods,omitempty"`
}

// DiscountPaymentMethodRequest sets the total amount for a discounted payment method.
type DiscountPaymentMethodRequest struct {
	Type           string `json:"type,omitempty"`
	NewTotalAmount string `json:"new_total_amount,omitempty"`
}

// SplitRequest allocates part of a Split 1:N order to a receiver.
type SplitRequest struct {
	ReceiverID   string `json:"receiver_id,omitempty"`
	ReceiverType string `json:"receiver_type,omitempty"`
	Amount       string `json:"amount,omitempty"`
	Description  string `json:"description,omitempty"`
}

// TravelPassengerRequest represents a passenger in a travel-related order.
// It is used within [AdditionalInfoRequest] to provide fraud-prevention data
// for airline or bus ticket purchases.
type TravelPassengerRequest struct {
	FirstName            string                 `json:"first_name,omitempty"`
	LastName             string                 `json:"last_name,omitempty"`
	Identification       *IdentificationRequest `json:"identification,omitempty"`
	IdentificationType   string                 `json:"identification_type,omitempty"`
	IdentificationNumber string                 `json:"identification_number,omitempty"`
	ItemReferences       []string               `json:"item_references,omitempty"`
}

// TravelRouteRequest represents a travel route segment for airline or bus ticket orders.
// It is used within [AdditionalInfoRequest] to supply itinerary details for risk analysis.
type TravelRouteRequest struct {
	Departure         string   `json:"departure,omitempty"`
	Destination       string   `json:"destination,omitempty"`
	DepartureDateTime string   `json:"departure_date_time,omitempty"`
	ArrivalDateTime   string   `json:"arrival_date_time,omitempty"`
	Company           string   `json:"company,omitempty"`
	ItemReferences    []string `json:"item_references,omitempty"`
}

// AdditionalInfoRequest represents supplementary data sent with an order to improve
// fraud analysis and risk scoring. It includes payer behavior details, shipment metadata,
// platform seller information, and travel itinerary data. The flat JSON keys
// (e.g., "payer.authentication_type") support the API's dot-notation format.
type AdditionalInfoRequest struct {
	Payer                              *AdditionalPayerRequest   `json:"payer,omitempty"`
	SubMerchant                        *SubMerchantRequest       `json:"sub_merchant,omitempty"`
	PayerAuthenticationType            string                    `json:"payer.authentication_type,omitempty"`
	PayerRegistrationDate              string                    `json:"payer.registration_date,omitempty"`
	PayerIsPrimeUser                   bool                      `json:"payer.is_prime_user,omitempty"`
	PayerIsFirstPurchaseOnLine         bool                      `json:"payer.is_first_purchase_online,omitempty"`
	PayerLastPurchase                  string                    `json:"payer.last_purchase,omitempty"`
	PayerIPAddress                     string                    `json:"payer.ip_address,omitempty"`
	ShipmentExpress                    bool                      `json:"shipment.express,omitempty"`
	ShipmentLocalPickup                bool                      `json:"shipment.local_pickup,omitempty"`
	PlatFormShipmentDeliveryPromise    string                    `json:"platform.shipment.delivery_promise,omitempty"`
	PlatFormShipmentDropShipping       string                    `json:"platform.shipment.drop_shipping,omitempty"`
	PlatformShipmentSafety             string                    `json:"platform.shipment.safety,omitempty"`
	PlatformShipmentTrackingCode       string                    `json:"platform.shipment.tracking.code,omitempty"`
	PlatformShipmentTrackingStatus     string                    `json:"platform.shipment.tracking.status,omitempty"`
	PlatformShipmentWithdrawn          bool                      `json:"platform.shipment.withdrawn,omitempty"`
	PlatformSellerID                   string                    `json:"platform.seller.id,omitempty"`
	PlatformSellerName                 string                    `json:"platform.seller.name,omitempty"`
	PlatformSellerEmail                string                    `json:"platform.seller.email,omitempty"`
	PlatformSellerStatus               string                    `json:"platform.seller.status,omitempty"`
	PlatformSellerReferralURL          string                    `json:"platform.seller.referral_url,omitempty"`
	PlatformSellerRegistrationDate     string                    `json:"platform.seller.registration_date,omitempty"`
	PlatformSellerHiredPlan            string                    `json:"platform.seller.hired_plan,omitempty"`
	PlatformSellerBusinessType         string                    `json:"platform.seller.business_type,omitempty"`
	PlatformSellerAddressZipCode       string                    `json:"platform.seller.address.zip_code,omitempty"`
	PlatformSellerAddressStreetName    string                    `json:"platform.seller.address.street_name,omitempty"`
	PlatformSellerAddressStreetNumber  string                    `json:"platform.seller.address.street_number,omitempty"`
	PlatformSellerAddressCity          string                    `json:"platform.seller.address.city,omitempty"`
	PlatformSellerAddressState         string                    `json:"platform.seller.address.state,omitempty"`
	PlatformSellerAddressComplement    string                    `json:"platform.seller.address.complement,omitempty"`
	PlatformSellerAddressCountry       string                    `json:"platform.seller.address.country,omitempty"`
	PlatformSellerIdentificationType   string                    `json:"platform.seller.identification.type,omitempty"`
	PlatformSellerIdentificationNumber string                    `json:"platform.seller.identification.number,omitempty"`
	PlatformSellerPhoneAreaCode        string                    `json:"platform.seller.phone.area_code,omitempty"`
	PlatformSellerPhoneNumber          string                    `json:"platform.seller.phone.number,omitempty"`
	PlatformAuthentication             string                    `json:"platform.authentication,omitempty"`
	TravelPassengers                   *[]TravelPassengerRequest `json:"travel.passengers,omitempty"`
	TravelRoutes                       *[]TravelRouterRequest    `json:"travel.routes,omitempty"`
}

// AdditionalPayerRequest contains payer details sent as a nested object.
type AdditionalPayerRequest struct {
	IPAddress string `json:"ip_address,omitempty"`
}

// SubMerchantRequest identifies a Wallet Connect sub-merchant.
type SubMerchantRequest struct {
	ID                string `json:"id"`
	MCC               string `json:"mcc"`
	Country           string `json:"country"`
	AddressDoorNumber int    `json:"address_door_number"`
	ZIP               string `json:"zip"`
	DocumentNumber    string `json:"document_number"`
	City              string `json:"city"`
	AddressStreet     string `json:"address_street"`
	LegalName         string `json:"legal_name"`
	RegionCodeISO     string `json:"region_code_iso"`
	RegionCode        string `json:"region_code"`
	DocumentType      string `json:"document_type"`
	Phone             string `json:"phone"`
	URL               string `json:"url"`
}

// TravelRouterRequest represents a travel route segment used within [AdditionalInfoRequest].
// It captures departure and destination details for travel-related orders.
type TravelRouterRequest struct {
	Departure         string   `json:"departure,omitempty"`
	Destination       string   `json:"destination,omitempty"`
	DepartureDateTime string   `json:"departure_date_time,omitempty"`
	ArrivalDateTime   string   `json:"arrival_date_time,omitempty"`
	Company           string   `json:"company,omitempty"`
	ItemReferences    []string `json:"item_references,omitempty"`
}

// PayerAddressRequest represents the payer's address when creating or updating an order.
// It is used within [PayerRequest] to provide the payer's billing or residential address.
type PayerAddressRequest struct {
	ZipCode      string `json:"zip_code,omitempty"`
	StreetName   string `json:"street_name,omitempty"`
	StreetNumber string `json:"street_number,omitempty"`
	Neighborhood string `json:"neighborhood,omitempty"`
	City         string `json:"city,omitempty"`
	State        string `json:"state,omitempty"`
	Complement   string `json:"complement,omitempty"`
	Country      string `json:"country,omitempty"`
}

// ShipmentRequest represents shipping information for an order, including the delivery address.
type ShipmentRequest struct {
	Mode            string              `json:"mode,omitempty"`
	LocalPickup     *bool               `json:"local_pickup,omitempty"`
	Cost            string              `json:"cost,omitempty"`
	FreeShipping    *bool               `json:"free_shipping,omitempty"`
	FreeMethods     []FreeMethodRequest `json:"free_methods,omitempty"`
	Address         *AddressRequest     `json:"address,omitempty"`
	ReceiverAddress *AddressRequest     `json:"receiver_address,omitempty"`
	Width           *float64            `json:"width,omitempty"`
	Height          *float64            `json:"height,omitempty"`
	ExpressShipment *bool               `json:"express_shipment,omitempty"`
	PickUpOnSeller  *bool               `json:"pick_up_on_seller,omitempty"`
}

// FreeMethodRequest represents a free shipping method offered for an order shipment.
type FreeMethodRequest struct {
	ID int `json:"id,omitempty"`
}

// TransactionRequest represents the collection of payment transactions to associate with an order.
// Each order may contain one or more payments, enabling split-payment scenarios.
type TransactionRequest struct {
	Payments []PaymentRequest `json:"payments,omitempty"`
	CashOuts []CashOutRequest `json:"cash_outs,omitempty"`
}

// CashOutRequest defines a cash withdrawal in a QR CA order.
type CashOutRequest struct {
	Amount         string       `json:"amount"`
	AdditionalInfo *CashOutInfo `json:"additional_info,omitempty"`
}

// CashOutInfo contains agent and cashier details for a QR CA withdrawal.
type CashOutInfo struct {
	FixedAmount       *bool       `json:"fixed_amount,omitempty"`
	AgencyType        string      `json:"agency_type,omitempty"`
	BankServiceCode   string      `json:"bank_service_code,omitempty"`
	ExternalCashierID json.Number `json:"external_cashier_id,omitempty"`
}

// PaymentRequest represents an individual payment transaction within an order.
// It specifies the amount, payment method, and optional configuration for automatic
// payments, stored credentials, and subscription billing.
type PaymentRequest struct {
	Amount            string                    `json:"amount,omitempty"`
	ExpirationTime    string                    `json:"expiration_time,omitempty"`
	DateOfExpiration  string                    `json:"date_of_expiration,omitempty"`
	PaymentMethod     *PaymentMethodRequest     `json:"payment_method,omitempty"`
	AutomaticPayments *AutomaticPaymentsRequest `json:"automatic_payments,omitempty"`
	StoredCredential  *StoredCredentialRequest  `json:"stored_credential,omitempty"`
	SubscriptionData  *SubscriptionDataRequest  `json:"subscription_data,omitempty"`
}

// PaymentMethodRequest represents the payment method details for a transaction.
// It identifies how the payer intends to pay (e.g., credit card, debit card, boleto)
// and includes tokenized card data when applicable.
type PaymentMethodRequest struct {
	ID                   string `json:"id,omitempty"`
	Type                 string `json:"type,omitempty"`
	Token                string `json:"token,omitempty"`
	StatementDescriptor  string `json:"statement_descriptor,omitempty"`
	Installments         int    `json:"installments,omitempty"`
	FinancialInstitution string `json:"financial_institution,omitempty"`
}

// AutomaticPaymentsRequest represents configuration for recurring automatic payment scheduling.
// It is used within [PaymentRequest] to define when and how automatic charges should occur.
type AutomaticPaymentsRequest struct {
	PaymentProfileID string                                `json:"payment_profile_id,omitempty"`
	ScheduleDate     string                                `json:"schedule_date,omitempty"`
	DueDate          string                                `json:"due_date,omitempty"`
	Retries          int                                   `json:"retries,omitempty"`
	Subscription     *AutomaticPaymentsSubscriptionRequest `json:"subscription,omitempty"`
}

type AutomaticPaymentsSubscriptionRequest struct {
	ID       string                           `json:"id,omitempty"`
	Sequence *SubscriptionSequenceRequest     `json:"sequence,omitempty"`
	Invoice  *AutomaticPaymentsInvoiceRequest `json:"invoice,omitempty"`
}

type AutomaticPaymentsInvoiceRequest struct {
	ID          string                          `json:"id,omitempty"`
	BillingDate string                          `json:"billing_date,omitempty"`
	Period      *AutomaticPaymentsPeriodRequest `json:"period,omitempty"`
}

type AutomaticPaymentsPeriodRequest struct {
	Interval int    `json:"interval,omitempty"`
	Type     string `json:"type,omitempty"`
}

// StoredCredentialRequest represents stored credential information for a payment, used
// to indicate whether the payment method should be saved for future use and whether this
// is the initial or subsequent payment in a recurring series.
type StoredCredentialRequest struct {
	PaymentInitiator   string `json:"payment_initiator,omitempty"`
	Reason             string `json:"reason,omitempty"`
	StorePaymentMethod bool   `json:"store_payment_method,omitempty"`
	FirstPayment       bool   `json:"first_payment,omitempty"`
	PrevTransactionRef string `json:"previous_transaction_reference,omitempty"`
}

// SubscriptionDataRequest represents subscription billing details for a payment transaction.
// It links the payment to a specific invoice and billing cycle within a subscription.
type SubscriptionDataRequest struct {
	InvoiceID            string                       `json:"invoice_id,omitempty"`
	BillingDate          string                       `json:"billing_date,omitempty"`
	SubscriptionSequence *SubscriptionSequenceRequest `json:"subscription_sequence,omitempty"`
	InvoicePeriod        *InvoicePeriodRequest        `json:"invoice_period,omitempty"`
}

// SubscriptionSequenceRequest represents the position of a payment within a subscription series.
// Number indicates the current installment, and Total indicates the total number of installments.
type SubscriptionSequenceRequest struct {
	Number int `json:"number,omitempty"`
	Total  int `json:"total,omitempty"`
}

// InvoicePeriodRequest represents the billing period for a subscription invoice.
// Type indicates the period unit (e.g., "monthly", "yearly") and Period indicates
// the number of such units.
type InvoicePeriodRequest struct {
	Type   string `json:"type,omitempty"`
	Period int    `json:"period,omitempty"`
}

// PayerRequest represents the payer associated with an order. It includes personal
// identification, contact information, and address details used for payment processing
// and fraud prevention.
type PayerRequest struct {
	Email          string                 `json:"email,omitempty"`
	FirstName      string                 `json:"first_name,omitempty"`
	LastName       string                 `json:"last_name,omitempty"`
	CustomerID     string                 `json:"customer_id,omitempty"`
	EntityType     string                 `json:"entity_type,omitempty"`
	Identification *IdentificationRequest `json:"identification,omitempty"`
	Phone          *PhoneRequest          `json:"phone,omitempty"`
	Address        *PayerAddressRequest   `json:"address,omitempty"`
}

// PayerAddress represents a payer's address. It is similar to [PayerAddressRequest]
// but may be used in different contexts within the order lifecycle.
type PayerAddress struct {
	ZipCode      string `json:"zip_code,omitempty"`
	StreetName   string `json:"street_name,omitempty"`
	StreetNumber string `json:"street_number,omitempty"`
	City         string `json:"city,omitempty"`
	State        string `json:"state,omitempty"`
	Complement   string `json:"complement,omitempty"`
	Neighborhood string `json:"neighborhood,omitempty"`
}

// IdentificationRequest represents a payer's identification document (e.g., CPF, DNI, CURP).
// Type specifies the document type and Number contains the document value.
type IdentificationRequest struct {
	Type   string `json:"type,omitempty"`
	Number string `json:"number,omitempty"`
}

// PhoneRequest represents a phone number, split into area code and number components.
type PhoneRequest struct {
	AreaCode string `json:"area_code,omitempty"`
	Number   string `json:"number,omitempty"`
}

// AddressRequest represents a generic address used for shipment destinations within an order.
type AddressRequest struct {
	StreetName   string `json:"street_name,omitempty"`
	StreetNumber string `json:"street_number,omitempty"`
	ZipCode      string `json:"zip_code,omitempty"`
	Floor        string `json:"floor,omitempty"`
	Apartment    string `json:"apartment,omitempty"`
	Neighborhood string `json:"neighborhood,omitempty"`
	State        string `json:"state,omitempty"`
	City         string `json:"city,omitempty"`
	Complement   string `json:"complement,omitempty"`
	Country      string `json:"country,omitempty"`
	CityName     string `json:"city_name,omitempty"`
	StateName    string `json:"state_name,omitempty"`
}

// ItemsRequest represents a line item in an order. Each item describes a product or service
// being purchased, including its price, quantity, and descriptive metadata.
type ItemsRequest struct {
	ID                 string                    `json:"id,omitempty"`
	Title              string                    `json:"title,omitempty"`
	Type               string                    `json:"type,omitempty"`
	Warranty           bool                      `json:"warranty,omitempty"`
	EventDate          string                    `json:"event_date,omitempty"`
	UnitPrice          string                    `json:"unit_price,omitempty"`
	CurrencyID         string                    `json:"currency_id,omitempty"`
	ExternalCode       string                    `json:"external_code,omitempty"`
	CategoryID         string                    `json:"category_id,omitempty"`
	Description        string                    `json:"description,omitempty"`
	PictureURL         string                    `json:"picture_url,omitempty"`
	Quantity           int                       `json:"quantity,omitempty"`
	UnitMeasure        string                    `json:"unit_measure,omitempty"`
	ExternalCategories []ExternalCategoryRequest `json:"external_categories,omitempty"`
}

// ExternalCategoryRequest identifies a category in an external catalog.
type ExternalCategoryRequest struct {
	ID string `json:"id,omitempty"`
}

// RefundRequest represents the body sent to the Orders API to initiate a partial refund.
// It specifies which transactions to refund and the corresponding amounts.
// For a full refund, pass nil instead of a [RefundRequest] to [Client.Refund].
type RefundRequest struct {
	Transactions []RefundTransaction  `json:"transactions,omitempty"`
	Splits       []RefundSplitRequest `json:"splits,omitempty"`
}

// RefundSplitRequest allocates a refund to a Split 1:N receiver or Checkout Pro user.
// Set ReceiverID for Split 1:N, or UserID for Checkout Pro.
type RefundSplitRequest struct {
	ReceiverID string `json:"receiver_id,omitempty"`
	UserID     int64  `json:"user_id,omitempty"`
	Amount     string `json:"amount,omitempty"`
}

// RefundTransaction identifies a single transaction to refund and the amount to return.
// ID is the transaction identifier and Amount is the value to refund as a decimal string.
type RefundTransaction struct {
	ID     string `json:"id,omitempty"`
	Amount string `json:"amount,omitempty"`
}

// ConfigRequest represents order-level configuration options, including payment method
// restrictions and online checkout redirect URLs.
type ConfigRequest struct {
	NotificationURL       string                      `json:"notification_url,omitempty"`
	StatementDescriptor   string                      `json:"statement_descriptor,omitempty"`
	DefaultPaymentDueDate string                      `json:"default_payment_due_date,omitempty"`
	PaymentMethod         *PaymentMethodConfigRequest `json:"payment_method,omitempty"`
	Online                *OnlineConfigRequest        `json:"online,omitempty"`
	Location              *LocationConfigRequest      `json:"location,omitempty"`
	Point                 *PointConfig                `json:"point,omitempty"`
	QR                    *QRConfig                   `json:"qr,omitempty"`
	SplitRules            *SplitRulesRequest          `json:"split_rules,omitempty"`
}

// SplitRulesRequest selects fixed monetary amounts or percentages for split allocations.
// Omit SplitRules and Splits entirely when creating an order without split payments.
type SplitRulesRequest struct {
	AmountType string `json:"amount_type,omitempty"`
}

// LocationConfigRequest specifies the state for an order.
type LocationConfigRequest struct {
	StateID string `json:"state_id,omitempty"`
}

// PointConfig holds the terminal configuration for a Point order.
type PointConfig struct {
	TerminalID      string `json:"terminal_id,omitempty"`
	ScreenTime      string `json:"screen_time,omitempty"`
	PrintOnTerminal string `json:"print_on_terminal,omitempty"`
	TicketNumber    string `json:"ticket_number,omitempty"`
}

// QRConfig holds the point of sale and display mode for a QR order.
type QRConfig struct {
	ExternalPOSID string `json:"external_pos_id,omitempty"`
	Mode          string `json:"mode,omitempty"`
}

// PaymentMethodConfigRequest represents constraints and defaults applied to the payment
// methods available for an order. It allows blocking specific methods, setting a default,
// and controlling installment limits.
type PaymentMethodConfigRequest struct {
	NotAllowedIDs       []string                   `json:"not_allowed_ids,omitempty"`
	NotAllowedTypes     []string                   `json:"not_allowed_types,omitempty"`
	DefaultID           string                     `json:"default_id,omitempty"`
	DefaultType         string                     `json:"default_type,omitempty"`
	MaxInstallments     *int                       `json:"max_installments,omitempty"`
	DefaultInstallments *int                       `json:"default_installments,omitempty"`
	Installments        *InstallmentsConfigRequest `json:"installments,omitempty"`
	InstallmentsCost    string                     `json:"installments_cost,omitempty"`
}

// InstallmentsConfigRequest represents installment rules for the payment methods available
// in the order flow.
type InstallmentsConfigRequest struct {
	InterestFree *InstallmentsInterestFreeRequest `json:"interest_free,omitempty"`
	Available    *InstallmentsAvailableRequest    `json:"available,omitempty"`
}

// InstallmentsAvailableRequest selects the available installment plan type.
type InstallmentsAvailableRequest struct {
	Type string `json:"type,omitempty"`
}

// InstallmentsInterestFreeRequest represents interest-free installment configuration.
type InstallmentsInterestFreeRequest struct {
	Type   string `json:"type,omitempty"`
	Values []int  `json:"values,omitempty"`
}

// OnlineConfigRequest represents online checkout configuration for an order, including
// redirect URLs for different payment outcomes and optional differential pricing or
// 3D Secure transaction security settings.
type OnlineConfigRequest struct {
	CallbackURL         string                      `json:"callback_url,omitempty"`
	SuccessURL          string                      `json:"success_url,omitempty"`
	PendingURL          string                      `json:"pending_url,omitempty"`
	FailureURL          string                      `json:"failure_url,omitempty"`
	AutoReturnURL       string                      `json:"auto_return_url,omitempty"`
	AvailableFrom       string                      `json:"available_from,omitempty"`
	AllowedUserType     string                      `json:"allowed_user_type,omitempty"`
	AutoReturn          string                      `json:"auto_return,omitempty"`
	Tracks              []TrackRequest              `json:"tracks,omitempty"`
	DifferentialPricing *DifferentialPricingRequest `json:"differential_pricing,omitempty"`
	TransactionSecurity *TransactionSecurityRequest `json:"transaction_security,omitempty"`
}

// TrackRequest represents a tracking pixel configured for the online order flow.
type TrackRequest struct {
	Type   string            `json:"type,omitempty"`
	Values map[string]string `json:"values,omitempty"`
}

// DifferentialPricingRequest represents a differential pricing configuration identified by its ID.
// Differential pricing allows offering different prices based on the payment method chosen.
type DifferentialPricingRequest struct {
	ID int `json:"id,omitempty"`
}

// TransactionSecurityRequest represents 3D Secure (3DS) configuration for a payment transaction.
// Validation specifies the security validation mode, and LiabilityShift indicates who bears
// liability for chargebacks.
type TransactionSecurityRequest struct {
	Validation     string `json:"validation,omitempty"`
	LiabilityShift string `json:"liability_shift,omitempty"`
}

// SearchRequest contains the parameters for searching orders via the [Client.Search] method.
// Filters is a key-value map of field names to expected values. Limit defaults to 30 if zero.
type SearchRequest struct {
	Limit   int
	Offset  int
	Filters map[string]string
}

// GetParams converts the [SearchRequest] into a flat map of query parameters suitable
// for URL encoding. Filter keys are lowercased automatically. If Limit is zero it
// defaults to 30.
func (sr *SearchRequest) GetParams() map[string]string {
	params := map[string]string{}
	for k, v := range sr.Filters {
		key := strings.ToLower(k)
		params[key] = v
	}

	if sr.Limit == 0 {
		sr.Limit = 30
	}
	params["limit"] = strconv.Itoa(sr.Limit)
	params["offset"] = strconv.Itoa(sr.Offset)

	return params
}

// IntegrationDataRequest contains integration metadata for an order. Identifies the integrator,
// platform, and corporation associated with the integration, as well as any sponsoring
// marketplace owner.
type IntegrationDataRequest struct {
	// IntegratorID is the identifier of the certified integrator. Type: string.
	IntegratorID string `json:"integrator_id,omitempty"`
	// PlatformID is the platform identifier assigned by MercadoPago. Type: string.
	PlatformID string `json:"platform_id,omitempty"`
	// CorporationID is the corporation identifier for multi-account setups. Type: string.
	CorporationID string `json:"corporation_id,omitempty"`
	// Sponsor contains sponsoring marketplace owner information.
	Sponsor *SponsorRequest `json:"sponsor,omitempty"`
}

// SponsorRequest represents the sponsoring marketplace owner associated with an order's
// integration metadata.
type SponsorRequest struct {
	// ID is the MercadoPago user ID of the sponsoring marketplace owner. Type: string.
	ID string `json:"id,omitempty"`
}
