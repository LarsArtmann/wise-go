// Package wise provides a Go client for the Wise (TransferWise) API.
//
// The client handles authentication, rate limiting, retries with exponential backoff,
// and returns strongly-typed Go structs for all API responses.
//
// Basic usage:
//
//	client := wise.New("your-api-key")
//	profiles, err := client.ListProfiles(ctx)
package wise

import (
	"encoding/json/jsontext"
	"fmt"
	"time"

	"github.com/larsartmann/go-composable-business-types/money"
	"github.com/samber/oops"
)

// Version is the released version of this SDK, mirrored from the latest tag.
// Useful in User-Agent strings (see WithUserAgent) and support diagnostics so
// Wise can correlate behavior with a specific client release.
const Version = "0.15.0"

// API Base URLs.
//
// Sandbox URLs were migrated in November 2025 from the V1 environment
// (api.sandbox.transferwise.tech) to the V2 environment (api.wise-sandbox.com).
// V1 was fully deprecated on June 30, 2026.
const (
	ProductionURL = "https://api.wise.com"
	SandboxURL    = "https://api.wise-sandbox.com"
)

const (
	centsPerUnit       = 100
	currencyCodeLength = 3
)

// --- Value objects ---

// Currency is an ISO 4217 currency code (e.g., "EUR", "USD", "GBP").
// Construct via NewCurrency for validation, or use Currency("EUR") directly
// when the value is known to be valid.
type Currency string

// NewCurrency validates and constructs a Currency from a raw string.
// Returns an error if the string is not exactly 3 uppercase ASCII letters.
func NewCurrency(s string) (Currency, error) {
	if len(s) != currencyCodeLength {
		return "", newCoded(
			ErrCurrencyInvalidLength,
			fmt.Sprintf("currency must be exactly 3 letters, got %d", len(s)),
		)
	}

	for _, c := range s {
		if c < 'A' || c > 'Z' {
			return "", newCoded(
				ErrCurrencyInvalidCharacters,
				fmt.Sprintf("currency must be uppercase ASCII letters, got %q", s),
			)
		}
	}

	return Currency(s), nil
}

// Money is a monetary amount in cents paired with its currency.
// The pairing makes mismatched currency/amount combinations unrepresentable.
type Money struct {
	Cents    int64
	Currency Currency
}

// String formats Money as "CUR DD.DD" (e.g., "EUR 12.34", "USD -50.00").
func (m Money) String() string {
	abs := m.Cents
	if abs < 0 {
		abs = -abs
	}

	major := abs / centsPerUnit
	minor := abs % centsPerUnit

	if m.Cents < 0 {
		return fmt.Sprintf("%s -%d.%02d", m.Currency, major, minor)
	}

	return fmt.Sprintf("%s %d.%02d", m.Currency, major, minor)
}

// Amount converts to the fleet-canonical money type
// (github.com/larsartmann/go-composable-business-types/money) — the typed
// bridge at the wire edge (plan P16): Wise's float64 major units never
// leave this package unpaired or untyped, and the conversion validates
// the ISO 4217 code the local constructor cannot.
func (m Money) Amount() (money.Money, error) {
	converted, err := money.NewMoneyFromCents(m.Cents, string(m.Currency))
	if err != nil {
		return money.Money{}, oops.Wrapf(err, "convert %s to the canonical money type", m)
	}

	return converted, nil
}

// --- Parsed result types (strongly typed, int64 cents, time.Time) ---

// Profile is the parsed representation of a Wise profile.
type Profile struct {
	ID ProfileID
	// UserID is the owning user account's ID (GetUser reads it).
	UserID UserID
	// PublicID is Wise's opaque public identifier for the profile (wire
	// "publicId") — a reference string, distinct from the numeric ID.
	PublicID  string
	Type      ProfileType
	Name      string
	Email     string
	CreatedAt time.Time
}

// Balance is the parsed representation of a Wise balance.
type Balance struct {
	ID        BalanceID
	Currency  Currency
	Type      BalanceType
	Name      string
	Amount    Money
	Reserved  Money
	Visible   bool
	CreatedAt time.Time
}

// Transaction is the parsed representation of a Wise transaction.
// All monetary amounts are Money values (int64 cents paired with Currency)
// for precision-safe arithmetic.
//
// Date is returned in UTC. Wise statement dates carry no timezone; the SDK
// interprets them as UTC via time.Parse. Convert explicitly before comparing
// against local-time values.
type Transaction struct {
	ID             TransactionID
	ProfileID      ProfileID
	BalanceID      BalanceID
	Amount         Money
	Fees           Money
	Total          Money
	RunningBalance Money
	Exchange       *TransactionExchange
	Type           TransactionType
	Description    string
	Reference      string
	Category       string
	MerchantName   string
	Date           time.Time
}

// TransactionExchange captures the currency-conversion details of an
// exchange transaction. nil when the transaction is not a conversion.
type TransactionExchange struct {
	From Money
	To   Money
	Rate float64
}

// --- Enum types ---

// ProfileType identifies the kind of Wise profile.
type ProfileType string

const (
	ProfileTypePersonal ProfileType = "personal"
	ProfileTypeBusiness ProfileType = "business"
)

// BalanceType identifies the kind of Wise balance.
type BalanceType string

const (
	BalanceTypeStandard BalanceType = "standard"
	BalanceTypeSavings  BalanceType = "savings"
)

// InvestmentState identifies whether a Wise balance is invested.
type InvestmentState string

// InvestmentState values reported by Wise balances (Balance.InvestmentState).
const (
	InvestmentStateNotInvested InvestmentState = "NOT_INVESTED"
	InvestmentStateInvested    InvestmentState = "INVESTED"
)

// TransactionType categorizes the transaction kind.
type TransactionType string

const (
	TransactionTypeCard     TransactionType = "card"
	TransactionTypeCredit   TransactionType = "credit"
	TransactionTypeDebit    TransactionType = "debit"
	TransactionTypeExchange TransactionType = "exchange"
	TransactionTypeFee      TransactionType = "fee"
	TransactionTypeRefund   TransactionType = "refund"
	TransactionTypeTransfer TransactionType = "transfer"
	TransactionTypePayment  TransactionType = "payment"
)

// --- Request types ---

// ListTransactionsRequest parameters for listing transactions.
type ListTransactionsRequest struct {
	ProfileID ProfileID
	BalanceID BalanceID
	Currency  Currency
	From      time.Time
	To        time.Time
	Type      StatementType // Optional statement layout filter; see StatementType* constants.
}

// ListTransactionsResponse from listing transactions.
type ListTransactionsResponse struct {
	Transactions          []Transaction
	EndOfStatementBalance Money
}

// ExchangeRate is the parsed representation of a Wise exchange rate.
// Source and Target are ISO 4217 currency codes; Rate is the amount of
// Target currency per one unit of Source currency.
type ExchangeRate struct {
	Source Currency
	Target Currency
	Rate   float64
	Time   time.Time
}

// Transfer is the parsed representation of a Wise transfer — a payment order
// to a recipient account based on a quote. Unlike statement transactions,
// transfers are retrievable with a personal API token without SCA approval.
//
// SourceAccount is the balance the transfer debits, when Wise reports one;
// nil means the response omitted sourceAccount. Callers attributing
// transfers to balances MUST match on it (currency alone is ambiguous when a
// profile holds several same-currency balances).
//
// Created is parsed via the SDK's tolerant timestamp handling; zoneless
// values are interpreted as UTC.
type Transfer struct {
	ID                    TransferID
	RecipientID           RecipientID
	SourceAccount         *BalanceID
	Status                TransferStatus
	Rate                  float64
	Source                Money
	Target                Money
	Created               time.Time
	Reference             string
	CustomerTransactionID CustomerTransactionID
	HasActiveIssues       bool
}

// TransferStatus is a Wise transfer lifecycle status. Wise may add values;
// unrecognised statuses are preserved as-is, so comparisons should use the
// constants only for the states they handle.
type TransferStatus string

// Documented transfer lifecycle statuses (see Wise "Tracking transfers").
const (
	TransferStatusIncomingPaymentWaiting TransferStatus = "incoming_payment_waiting"
	TransferStatusWaitingForFunds        TransferStatus = "waiting_for_funds"
	TransferStatusProcessing             TransferStatus = "processing"
	TransferStatusFundsConverted         TransferStatus = "funds_converted"
	TransferStatusOutgoingPaymentSent    TransferStatus = "outgoing_payment_sent"
	TransferStatusBouncesCompleted       TransferStatus = "bounces_completed"
	TransferStatusDelivered              TransferStatus = "delivered"
	TransferStatusRefunded               TransferStatus = "refunded"
	TransferStatusCancelled              TransferStatus = "cancelled"
	TransferStatusUnsuccessful           TransferStatus = "unsuccessful"
	TransferStatusChargedBack            TransferStatus = "charged_back"
	TransferStatusFundsRefunded          TransferStatus = "funds_refunded"
)

// TransferPayoutInfo is the banking-partner payout information for a
// transfer: who processed the payment, how it was delivered, the partner
// bank's tracking reference, and the SWIFT MT103 message when the corridor
// produced one.
//
// MT103 is nil when no SWIFT message exists for the transfer (non-SWIFT
// corridors, or the message is not yet available).
type TransferPayoutInfo struct {
	ProcessorName           string
	DeliveryMode            string
	BankingPartnerReference string
	BankingPartnerName      string
	MT103                   *string
}

// FundTransferResult is the parsed result of funding a transfer with
// FundTransfer.
//
// Wise models the response as a oneOf discriminated by "type": the BALANCE
// variant carries balanceTransactionId, the trusted-pre-fund variants carry
// partnerReference. The SDK deliberately flattens the variants into this one
// struct: the discriminated union has only three members, every member shares
// Type and Status, and the member-specific fields are marked by which one is
// set (nil / empty). A Go sum type here would force a type switch for a
// two-field difference and give nothing back; revisit only if Wise grows the
// union with structurally divergent variants.
//
// Status FundingStatusRejected reports a funding attempt the API refused (for
// example an underfunded balance); the machine-readable reason is in ErrorCode
// and a developer-facing explanation in ErrorMessage. This is a successful API
// call that declined the funding — retry FundTransfer once the underlying
// problem (e.g. balance top-up) is resolved, unless ErrorCode is
// payment.exists, which means the transfer was already funded.
type FundTransferResult struct {
	Type                 FundingType
	Status               FundingStatus
	ErrorCode            FundingErrorCode      // Set only when Status is FundingStatusRejected.
	ErrorMessage         string                // Developer-facing rejection explanation; not for end users.
	BalanceTransactionID *BalanceTransactionID // Set for FundingTypeBalance: the debit applied to the balance.
	PartnerReference     string                // Set for trusted pre-fund types: the echoed partner reference.
}

// FundingType identifies the funding model Wise used to pay for a transfer.
type FundingType string

// Funding types reported by the fund-transfer endpoint.
const (
	FundingTypeBalance            FundingType = "BALANCE"
	FundingTypeTrustedPreFundBulk FundingType = "TRUSTED_PRE_FUND_BULK"
	FundingTypeTrustedPreFundTx   FundingType = "TRUSTED_PRE_FUND_TX"
)

// FundingStatus is the outcome of a funding attempt.
type FundingStatus string

// Funding outcomes reported by the fund-transfer endpoint.
const (
	FundingStatusCreated   FundingStatus = "CREATED"
	FundingStatusCompleted FundingStatus = "COMPLETED"
	FundingStatusRejected  FundingStatus = "REJECTED"
)

// FundingErrorCode is the machine-readable reason for a rejected funding
// attempt. Wise may add codes; unknown values flow through unmodified, so
// switch on the constants for known cases and handle the default explicitly.
type FundingErrorCode string

// Documented funding error codes ("type" prefixes indicate which funding
// models can produce them).
const (
	FundingErrorCodeTransferNotFound                FundingErrorCode = "transfer.not-found"
	FundingErrorCodeTransferInvalidState            FundingErrorCode = "transfer.invalid-state"
	FundingErrorCodePaymentExists                   FundingErrorCode = "payment.exists"
	FundingErrorCodeTransferNotAccessibleForUser    FundingErrorCode = "transfer.not-accessible-for-user"
	FundingErrorCodeBalanceMissingSecurityRole      FundingErrorCode = "balance.unauthorised.missing-security-role"
	FundingErrorCodePaymentNotFound                 FundingErrorCode = "payment.not-found"
	FundingErrorCodeInvalidRequest                  FundingErrorCode = "invalid.request"
	FundingErrorCodeUnexpectedError                 FundingErrorCode = "unexpected.error"
	FundingErrorCodePaymentOptionUnavailable        FundingErrorCode = "payment.option-unavailable"
	FundingErrorCodeBalancePaymentOptionUnavailable FundingErrorCode = "balance.payment-option-unavailable"
	FundingErrorCodeBalanceAccountNotFound          FundingErrorCode = "balance.account-not-found"
	FundingErrorCodeBalanceAccountInactive          FundingErrorCode = "balance.account-inactive"
	FundingErrorCodeBalanceInsufficientFunds        FundingErrorCode = "balance.insufficient-funds"
	FundingErrorCodeBalanceNoBalanceForCurrency     FundingErrorCode = "balance.no-balance-for-currency"
	FundingErrorCodeBalanceCurrencyUnsupported      FundingErrorCode = "balance.currency-unsupported"
	FundingErrorCodePreFundBulkOptionUnavailable    FundingErrorCode = "trustedprefundbulk.payment-option-unavailable"
	FundingErrorCodePreFundTxOptionUnavailable      FundingErrorCode = "trustedprefundtx.payment-option-unavailable"
)

// Quote is the parsed representation of a Wise quote — a locked exchange rate
// offer used to create a transfer. Authenticated quotes expire after 30 minutes.
//
// ID is empty for unauthenticated quotes, which cannot be used to create a
// transfer. PaymentOptions lists the available pay-in/pay-out combinations
// with their fees and estimated delivery times; Notices carries messages Wise
// requires to be shown to the user (a BLOCKED notice means the quote must not
// be used to create a transfer).
type Quote struct {
	ID                            QuoteID
	Source                        Money
	Target                        Money
	PayIn                         PayIn
	PayOut                        PayOut
	Rate                          float64
	Created                       time.Time
	ExpirationTime                time.Time
	Status                        QuoteStatus
	Profile                       ProfileID // Zero for unauthenticated quotes.
	RateType                      QuoteRateType
	ProvidedAmountType            QuoteProvidedAmountType
	GuaranteedTargetAmountAllowed bool
	GuaranteedTargetAmount        bool
	PreferredPayIn                PayIn
	RateExpirationTime            time.Time
	TargetAmountAllowed           bool
	User                          UserID // Zero when Wise omits the field (unauthenticated quotes).
	PaymentOptions                []QuotePaymentOption
	Notices                       []QuoteNotice
}

// QuotePaymentOption is one pay-in/pay-out combination available for a quote,
// with its fee breakdown and estimated delivery time. Source and Target are
// the amounts payable/receivable when using this option; EstimatedDelivery is
// parsed via the tolerant timestamp parser.
type QuotePaymentOption struct {
	Disabled                   bool
	EstimatedDelivery          time.Time
	FormattedEstimatedDelivery string
	Fee                        QuoteFee
	Source                     Money
	Target                     Money
	PayIn                      PayIn
	PayOut                     PayOut
	PayInProduct               string
	FeePercentage              float64
}

// QuoteFee is the fee breakdown Wise reports for a quote payment option, in
// source-currency major units (Wise's wire format). Total is the value to
// display when showing fees to the user.
type QuoteFee struct {
	TransferWise float64
	PayIn        float64
	Discount     float64
	Partner      float64
	Total        float64
}

// QuoteNotice is a message Wise requires to be shown to the user.
// A notice of type BLOCKED means the quote must not be used to create a
// transfer.
type QuoteNotice struct {
	Text string
	Link *string
	Type QuoteNoticeType
}

// QuoteRateType distinguishes a locked (guaranteed) rate from a floating one.
type QuoteRateType string

const (
	QuoteRateTypeFixed    QuoteRateType = "FIXED"
	QuoteRateTypeFloating QuoteRateType = "FLOATING"
)

// QuoteProvidedAmountType records whether the quote was created from a
// source or a target amount.
type QuoteProvidedAmountType string

const (
	QuoteProvidedAmountTypeSource QuoteProvidedAmountType = "SOURCE"
	QuoteProvidedAmountTypeTarget QuoteProvidedAmountType = "TARGET"
)

// QuoteNoticeType is the severity class of a quote notice.
type QuoteNoticeType string

const (
	QuoteNoticeTypeWarning QuoteNoticeType = "WARNING"
	QuoteNoticeTypeInfo    QuoteNoticeType = "INFO"
	QuoteNoticeTypeBlocked QuoteNoticeType = "BLOCKED"
)

// QuoteStatus is a Wise quote lifecycle status.
type QuoteStatus string

// Documented quote statuses.
const (
	QuoteStatusPending QuoteStatus = "pending"
	QuoteStatusActive  QuoteStatus = "active"
	QuoteStatusExpired QuoteStatus = "expired"
)

// PayIn identifies how a quote is funded.
type PayIn string

// PayIn values sent to the Wise API.
const (
	PayInBankTransfer PayIn = "BANK_TRANSFER"
	PayInBalance      PayIn = "BALANCE"
	PayInCard         PayIn = "CARD"
)

// PayOut identifies how a quote is paid out.
type PayOut string

// PayOut values sent to the Wise API.
const (
	PayOutBankTransfer PayOut = "BANK_TRANSFER"
	PayOutBalance      PayOut = "BALANCE"
	PayOutSwift        PayOut = "SWIFT"
	PayOutSwiftOur     PayOut = "SWIFT_OUR"
)

// CreateQuoteRequest parameters for creating an authenticated or
// unauthenticated quote. Exactly one of SourceAmount or TargetAmount must be
// set, and its currency must match the corresponding currency field.
type CreateQuoteRequest struct {
	SourceCurrency Currency
	TargetCurrency Currency
	SourceAmount   *Money // Optional; sets sourceAmount on the wire.
	TargetAmount   *Money // Optional; sets targetAmount on the wire.
	PreferredPayIn PayIn  // Optional; defaults to BANK_TRANSFER.
	PayOut         PayOut // Optional; defaults to BANK_TRANSFER for authenticated quotes.
	TargetAccount  RecipientID
}

// Recipient is the parsed representation of a Wise recipient account.
//
// Details contains the currency-specific account fields (e.g. sortCode,
// accountNumber, iban) as string values. Because the required fields differ by
// currency and route, consumers should use the account-requirements endpoints
// to discover the exact fields for their corridor.
type Recipient struct {
	ID                RecipientID
	AccountHolderName string
	Currency          Currency
	Country           string
	Type              string
	Details           map[string]string
	Active            bool
}

// CreateRecipientRequest parameters for creating a recipient account.
type CreateRecipientRequest struct {
	ProfileID         ProfileID
	Currency          Currency
	Type              string
	AccountHolderName string
	Details           map[string]string
	OwnedByCustomer   bool
}

// CreateTransferRequest parameters for creating a standard transfer.
//
// customerTransactionId is required for idempotency. QuoteID comes from an
// authenticated quote; TargetAccount is the recipient account ID returned by
// CreateRecipient or ListRecipients. SourceAccount is the optional refund
// recipient account ID.
type CreateTransferRequest struct {
	QuoteID                           QuoteID
	TargetAccount                     RecipientID
	SourceAccount                     RecipientID // Optional refund recipient account.
	CustomerTransactionID             CustomerTransactionID
	Reference                         string
	SourceOfFunds                     string
	TransferPurpose                   string
	TransferPurposeInvoiceNumber      string
	TransferPurposeSubTransferPurpose string
}

// ValidateTransferRequirementsRequest asks Wise which dynamic transfer
// details are required for a specific quote and recipient combination.
// Requirements vary by currency route, transfer amount, and regulatory
// region; calling this before CreateTransfer avoids delays caused by
// missing details.
//
// targetAccount and quoteUuid are required. customerTransactionId is
// optional; originatorLegalEntityType is required from March 2026 for
// Correspondent Send integrations (PRIVATE or BUSINESS).
type ValidateTransferRequirementsRequest struct {
	TargetAccount             RecipientID
	QuoteID                   QuoteID
	CustomerTransactionID     CustomerTransactionID
	OriginatorLegalEntityType string
	Details                   TransferRequirementsDetails // Optional; populated from the response.
}

// TransferRequirementsDetails mirrors the free-form details block accepted
// by the validation endpoint.
type TransferRequirementsDetails struct {
	Reference                         string
	SourceOfFunds                     string
	SourceOfFundsOther                string
	TransferPurpose                   string
	TransferPurposeSubTransferPurpose string
	TransferPurposeInvoiceNumber      string
	TransferNature                    string
}

// TransferRequirement is the parsed representation of one dynamic form from
// the transfer-requirements response.
//
// art-dupl:accept parsed domain types intentionally mirror the tagged wire types in internal/raw; the tag-free domain layer decouples callers from the JSON shapes
type TransferRequirement struct {
	Type   string
	Fields []TransferRequirementForm
}

// TransferRequirementForm is a labelled group of related form fields.
type TransferRequirementForm struct {
	Name  string
	Group []TransferRequirementField
}

// TransferRequirementField describes a single dynamic form control.
// ValuesAllowed is populated only for select fields.
type TransferRequirementField struct {
	Key                         string
	Name                        string
	Type                        string
	RefreshRequirementsOnChange bool
	Required                    bool
	DisplayFormat               *string
	Example                     *string
	MinLength                   *int32
	MaxLength                   *int32
	ValidationRegexp            *string
	ValuesAllowed               []TransferRequirementValue
}

// TransferRequirementValue is one allowed value of a select field.
type TransferRequirementValue struct {
	Key  string
	Name string
}

// AccountRequirement is the parsed form of one payout route's recipient
// requirements from GetQuoteAccountRequirements. Type identifies the route
// (e.g. "swift_code", "sort_code") and becomes CreateRecipientRequest.Type;
// Title and UsageInfo are Wise's display strings for the route; Fields
// reuses the dynamic-form shape shared with transfer requirements.
type AccountRequirement struct {
	Type      string
	Title     string
	UsageInfo string
	Fields    []TransferRequirementForm
}

// QuoteAccountRequirementsRequest asks Wise which recipient-account fields
// the quote's currency corridor requires. The corridor is fully determined
// by the authenticated quote; OriginatorLegalEntityType is only needed for
// Correspondent Send integrations (PRIVATE or BUSINESS).
type QuoteAccountRequirementsRequest struct {
	QuoteID                   QuoteID
	OriginatorLegalEntityType string
}

// RefreshQuoteAccountRequirementsRequest completes the second pass of the
// recipient requirements flow: when a field returned by
// GetQuoteAccountRequirements is flagged RefreshRequirementsOnChange, submit
// the in-progress recipient form with that field updated and Wise returns the
// revised field set for the chosen route.
type RefreshQuoteAccountRequirementsRequest struct {
	QuoteID QuoteID

	// Recipient is the in-progress create-recipient payload: the same shape
	// CreateRecipient will eventually submit. Currency, Type, and the Details
	// collected so far (at minimum the field that triggered the refresh) are
	// required; AccountHolderName and ProfileID stay optional at this stage
	// because Wise resolves the dependent form, not the recipient itself.
	Recipient CreateRecipientRequest

	// OriginatorLegalEntityType is only needed for Correspondent Send
	// integrations (PRIVATE or BUSINESS); optional.
	OriginatorLegalEntityType string
}

// WebhookEventType names the Wise event a webhook subscription listens for
// (the create request's TriggerOn) or that a delivered event envelope
// carries. The set is open: Wise adds event types over time, so any string
// is representable and unknown values pass through unchanged.
type WebhookEventType string

// Documented Wise webhook event types (the trigger_on values), from the
// OpenAPI spec and the live webhook-event reference. The list is a
// convenience, not a constraint — subscriptions accept any event type string.
const (
	WebhookEventTransfersStateChange                    WebhookEventType = "transfers#state-change"
	WebhookEventTransfersPayoutFailure                  WebhookEventType = "transfers#payout-failure"
	WebhookEventTransfersActiveCases                    WebhookEventType = "transfers#active-cases"
	WebhookEventTransfersRefund                         WebhookEventType = "transfers#refund"
	WebhookEventTransfersCaseStateChange                WebhookEventType = "transfers#case-state-change"
	WebhookEventBalancesCredit                          WebhookEventType = "balances#credit"
	WebhookEventBalancesDebit                           WebhookEventType = "balances#debit"
	WebhookEventBalancesThresholdMet                    WebhookEventType = "balances#threshold-met"
	WebhookEventBalancesPendingTransactionStateChange   WebhookEventType = "balances#pending-transaction-state-change"
	WebhookEventBatchPaymentInitiationsStateChange      WebhookEventType = "batch-payment-initiations#state-change"
	WebhookEventBatchTransfersStateChange               WebhookEventType = "batch-transfers#state-change"
	WebhookEventCards3DSChallenge                       WebhookEventType = "cards#3ds-challenge"
	WebhookEventCardsCardProductionStatusChange         WebhookEventType = "cards#card-production-status-change"
	WebhookEventCardsCardStatusChange                   WebhookEventType = "cards#card-status-change"
	WebhookEventCardsTransactionStateChange             WebhookEventType = "cards#transaction-state-change"
	WebhookEventCustomerAgreementsAgreementStatusChange WebhookEventType = "customer-agreements#agreement-status-change"
	WebhookEventDirectDebitsStateChange                 WebhookEventType = "direct-debits#state-change"
	WebhookEventProfilesDocumentStateChange             WebhookEventType = "profiles#document-state-change"
	WebhookEventProfilesVerificationStateChange         WebhookEventType = "profiles#verification-state-change"
	WebhookEventRecipientAccountsStateChange            WebhookEventType = "recipient-accounts#state-change"
	WebhookEventSimulationsCardTransactionCreated       WebhookEventType = "simulations#card-transaction-created"
	WebhookEventSimulationsCardTransactionCleared       WebhookEventType = "simulations#card-transaction-cleared"
	WebhookEventSimulationsCardTransactionReversed      WebhookEventType = "simulations#card-transaction-reversed"
	WebhookEventSpendTransactionStateChange             WebhookEventType = "spend#transaction-state-change"
	WebhookEventSwiftInCredit                           WebhookEventType = "swift-in#credit"
	WebhookEventTrustedPartiesStateChange               WebhookEventType = "trusted-parties#state-change"
	WebhookEventVouchersStateChange                     WebhookEventType = "vouchers#state-change"
	WebhookEventVouchersBatchStateChange                WebhookEventType = "vouchers#batch-state-change"
	WebhookEventVouchersBalanceCheck                    WebhookEventType = "vouchers#balance-check"
	WebhookEventVouchersRedemptionStatusChange          WebhookEventType = "vouchers#redemption-status-change"
	WebhookEventVouchersRedemptionNotification          WebhookEventType = "vouchers#redemption-notification"
	WebhookEventAccountDetailsOrderOrderStateChange     WebhookEventType = "account-details-order#order-state-change"
	WebhookEventAccountDetailsPaymentStateChange        WebhookEventType = "account-details-payment#state-change"
)

// WebhookDelivery is the transport contract of a webhook subscription: the
// HTTPS endpoint Wise POSTs event envelopes to, and the event-schema
// semantic version (e.g. "4.0.0") those payloads use.
type WebhookDelivery struct {
	Version string
	URL     string
}

// WebhookCreatorType identifies what created a webhook subscription. Open
// string: unknown creator types pass through unchanged.
type WebhookCreatorType string

// Documented webhook subscription creator types.
const (
	WebhookCreatorTypeApplication WebhookCreatorType = "application"
	WebhookCreatorTypeUser        WebhookCreatorType = "user"
)

// WebhookCreator identifies what created a webhook subscription.
type WebhookCreator struct {
	ID   string
	Type WebhookCreatorType
}

// WebhookScopeDomain names the owning surface of a webhook subscription.
// Open string: unknown domains pass through unchanged.
type WebhookScopeDomain string

// Documented webhook subscription scope domains.
const (
	WebhookScopeDomainApplication WebhookScopeDomain = "application"
	WebhookScopeDomainProfile     WebhookScopeDomain = "profile"
)

// WebhookScope names the owning surface of a webhook subscription: the
// client key (application scope) or the profile ID (profile scope).
type WebhookScope struct {
	Domain WebhookScopeDomain
	ID     string
}

// WebhookSubscription is a registered webhook: the standing instruction for
// Wise to POST an event envelope to Delivery.URL whenever the TriggerOn
// event occurs. Subscriptions have no update operation — they are created,
// listed, fetched, and deleted, never edited.
type WebhookSubscription struct {
	ID        WebhookSubscriptionID
	Name      string
	TriggerOn WebhookEventType
	Delivery  WebhookDelivery
	CreatedAt time.Time
	CreatedBy WebhookCreator
	Scope     WebhookScope
}

// CreateWebhookSubscriptionRequest registers a new webhook subscription.
// Name, TriggerOn, and Delivery (version + URL) are required by Wise; they
// are validated client-side so a malformed request never reaches the API.
type CreateWebhookSubscriptionRequest struct {
	Name      string
	TriggerOn WebhookEventType
	Delivery  WebhookDelivery
}

// WebhookEvent is the envelope Wise POSTs to a subscription's delivery URL
// whenever a subscribed event occurs. Data stays raw (jsontext.Value): the
// typed payload is decoded per event type via the accessor methods
// (TransferStateChange, TransferPayoutFailure, BalanceCredit), so unknown
// future event types parse without breaking. Compose with
// VerifyWebhookSignature — verify the raw request bytes first, then parse
// the same bytes; no combined helper is provided because a failed
// verification is a transport-level rejection (answer 401/403), not a parse
// error.
type WebhookEvent struct {
	SchemaVersion  string
	SubscriptionID WebhookSubscriptionID
	EventType      WebhookEventType
	SentAt         time.Time
	Data           jsontext.Value
}

// WebhookResource identifies the entity an event payload is about
// (e.g. the transfer that changed state, or the balance account that was
// credited). AccountID is only present for transfer events.
type WebhookResource struct {
	Type      string
	ID        int64 // ID space varies by event type: a transfer ID on transfer events, a balance ID on account-details events.
	ProfileID ProfileID
	AccountID *int64 // ID space varies by event type: a recipient account ID on transfer events, a balance ID on swift-in credit events.
}

// TransferStateChangeData is the typed payload of transfers#state-change
// events: the transfer's new and previous states. Wise recommends also
// subscribing to transfers#payout-failure — a payout can fail without the
// transfer state changing.
type TransferStateChangeData struct {
	Resource      WebhookResource
	CurrentState  TransferStatus
	PreviousState TransferStatus
	OccurredAt    time.Time
}

// TransferPayoutFailureData is the typed payload of transfers#payout-failure
// events (schema version 5.0.0). FailureReasonCode is an open set — Wise
// adds new codes over time, so handle unrecognized codes defensively.
type TransferPayoutFailureData struct {
	TransferID         TransferID
	ProfileID          ProfileID
	FailureReasonCode  string
	FailureDescription string
	OccurredAt         time.Time
}

// BalanceCreditData is the typed payload of balances#credit events: the
// credited amount and the resulting balance, as Money.
type BalanceCreditData struct {
	Resource               WebhookResource
	Amount                 Money
	PostTransactionBalance Money
	OccurredAt             time.Time
}

// TransferActiveCasesData is the typed payload of transfers#active-cases
// events: the transfer's currently open compliance/case flags. The payload
// carries no occurred_at (unlike the other transfer events), so there is
// nothing to order by — process it as a snapshot of the current case set.
type TransferActiveCasesData struct {
	Resource    WebhookResource
	ActiveCases []string
}

// TransferRefundData is the typed payload of transfers#refund events, raised
// when a transfer's status becomes funds_refunded. Amount is the refunded
// sum as Money (the wire amount rides on the resource block in major units).
type TransferRefundData struct {
	Resource   WebhookResource
	Amount     Money
	OccurredAt time.Time
}
