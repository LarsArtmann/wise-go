package wise

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/wise-go/internal/raw"
)

// --- Structured error types ---

// Error code constants returned by ErrorCode() on each error type.
const (
	errorCodeAPI        = "wise.api_error"
	errorCodeRateLimit  = "wise.rate_limit"
	errorCodeAuth       = "wise.auth"
	errorCodeNotFound   = "wise.not_found"
	errorCodeBadRequest = "wise.bad_request"
	errorCodeServer     = "wise.server"
	errorCodeSCA        = "wise.sca_challenge"
)

// CatalogEntry is the type of every SDK failure catalog entry below: a
// named, coded, classified error. [newCoded] and [wrapCoded] accept only
// it, so a coded SDK error can be derived from a catalog entry and from
// nothing else.
type CatalogEntry interface {
	error
	errorfamily.Coded
	errorfamily.Classified
}

// SDK failure catalog: one named entry per failure mode the SDK itself
// produces, as opposed to the Wise verdicts above. Every entry is a
// go-error-family value, so it classifies (Rejection: the caller's
// request cannot be sent; Corruption: Wise's response could not be
// interpreted) and carries a stable machine code. Runtime errors are
// DERIVED from an entry through [newCoded] or [wrapCoded]: they keep
// the entry's code and family and add the detail message, so
// errors.Is(err, ErrBalanceInvalidRequest) matches through any wrap
// chain whatever the detail says. The two tiers of matching are
// errorfamily.Classify(err) (which family) and errors.Is (which entry).
// An entry is the only way to mint a coded SDK error; there is no string
// code to typo.
var (
	// ErrAccountInvalidRequest is the catalog entry for "wise.account.invalid_request";
	// family Rejection (the request cannot be sent).
	ErrAccountInvalidRequest CatalogEntry = errorfamily.NewRejection(
		"wise.account.invalid_request",
		"account request is invalid",
	)
	// ErrAccountParseCreationTime is the catalog entry for "wise.account.parse_creation_time";
	// family Corruption (the response could not be interpreted).
	ErrAccountParseCreationTime CatalogEntry = errorfamily.NewCorruption(
		"wise.account.parse_creation_time",
		"account creation time could not be parsed",
	)
	// ErrAccountParseModificationTime is the catalog entry for "wise.account.parse_modification_time";
	// family Corruption (the response could not be interpreted).
	ErrAccountParseModificationTime CatalogEntry = errorfamily.NewCorruption(
		"wise.account.parse_modification_time",
		"account modification time could not be parsed",
	)
	// ErrAccountDetailsInvalidRequest is the catalog entry for "wise.account_details.invalid_request";
	// family Rejection (the request cannot be sent).
	ErrAccountDetailsInvalidRequest CatalogEntry = errorfamily.NewRejection(
		"wise.account_details.invalid_request",
		"account details request is invalid",
	)
	// ErrAccountDetailsParseIdentification is the catalog entry for "wise.account_details.parse_identification";
	// family Corruption (the response could not be interpreted).
	ErrAccountDetailsParseIdentification CatalogEntry = errorfamily.NewCorruption(
		"wise.account_details.parse_identification",
		"account details identification could not be parsed",
	)
	// ErrActivityInvalidRequest is the catalog entry for "wise.activity.invalid_request";
	// family Rejection (the request cannot be sent).
	ErrActivityInvalidRequest CatalogEntry = errorfamily.NewRejection(
		"wise.activity.invalid_request",
		"activity request is invalid",
	)
	// ErrActivityMap is the catalog entry for "wise.activity.map";
	// family Corruption (the response could not be interpreted).
	ErrActivityMap CatalogEntry = errorfamily.NewCorruption("wise.activity.map", "activity could not be mapped")
	// ErrBalanceInvalidRequest is the catalog entry for "wise.balance.invalid_request";
	// family Rejection (the request cannot be sent).
	ErrBalanceInvalidRequest CatalogEntry = errorfamily.NewRejection(
		"wise.balance.invalid_request",
		"balance request is invalid",
	)
	// ErrBalanceParseCreationTime is the catalog entry for "wise.balance.parse_creation_time";
	// family Corruption (the response could not be interpreted).
	ErrBalanceParseCreationTime CatalogEntry = errorfamily.NewCorruption(
		"wise.balance.parse_creation_time",
		"balance creation time could not be parsed",
	)
	// ErrBalanceParseCurrency is the catalog entry for "wise.balance.parse_currency";
	// family Corruption (the response could not be interpreted).
	ErrBalanceParseCurrency CatalogEntry = errorfamily.NewCorruption(
		"wise.balance.parse_currency",
		"balance currency could not be parsed",
	)
	// ErrBalanceParseType is the catalog entry for "wise.balance.parse_type";
	// family Corruption (the response could not be interpreted).
	ErrBalanceParseType CatalogEntry = errorfamily.NewCorruption(
		"wise.balance.parse_type",
		"balance type could not be parsed",
	)
	// ErrDeliveryEstimateParseDate is the catalog entry for "wise.delivery_estimate.parse_date";
	// family Corruption (the response could not be interpreted).
	ErrDeliveryEstimateParseDate CatalogEntry = errorfamily.NewCorruption(
		"wise.delivery_estimate.parse_date",
		"delivery estimate date could not be parsed",
	)
	// ErrFundingParseStatus is the catalog entry for "wise.funding.parse_status";
	// family Corruption (the response could not be interpreted).
	ErrFundingParseStatus CatalogEntry = errorfamily.NewCorruption(
		"wise.funding.parse_status",
		"funding status could not be parsed",
	)
	// ErrFundingParseType is the catalog entry for "wise.funding.parse_type";
	// family Corruption (the response could not be interpreted).
	ErrFundingParseType CatalogEntry = errorfamily.NewCorruption(
		"wise.funding.parse_type",
		"funding type could not be parsed",
	)
	// ErrMoneyParse is the catalog entry for "wise.money.parse";
	// family Corruption (the response could not be interpreted).
	ErrMoneyParse CatalogEntry = errorfamily.NewCorruption("wise.money.parse", "money parse")
	// ErrOTTChannelUnsupported is the catalog entry for "wise.ott.channel_unsupported";
	// family Rejection (the request cannot be sent).
	ErrOTTChannelUnsupported CatalogEntry = errorfamily.NewRejection(
		"wise.ott.channel_unsupported",
		"OTT channel is not supported",
	)
	// ErrOTTDecode is the catalog entry for "wise.ott.decode";
	// family Corruption (the response could not be interpreted).
	ErrOTTDecode CatalogEntry = errorfamily.NewCorruption("wise.ott.decode", "OTT could not be decoded")
	// ErrOTTInvalidRequest is the catalog entry for "wise.ott.invalid_request";
	// family Rejection (the request cannot be sent).
	ErrOTTInvalidRequest CatalogEntry = errorfamily.NewRejection(
		"wise.ott.invalid_request",
		"ott request is invalid",
	)
	// ErrOTTUncleared is the catalog entry for "wise.ott.uncleared";
	// family Rejection (the request cannot be sent).
	ErrOTTUncleared CatalogEntry = errorfamily.NewRejection(
		"wise.ott.uncleared",
		"OTT challenge was not cleared",
	)
	// ErrProfileInvalidRequest is the catalog entry for "wise.profile.invalid_request";
	// family Rejection (the request cannot be sent).
	ErrProfileInvalidRequest CatalogEntry = errorfamily.NewRejection(
		"wise.profile.invalid_request",
		"profile request is invalid",
	)
	// ErrProfileParseCreatedAt is the catalog entry for "wise.profile.parse_created_at";
	// family Corruption (the response could not be interpreted).
	ErrProfileParseCreatedAt CatalogEntry = errorfamily.NewCorruption(
		"wise.profile.parse_created_at",
		"profile created at could not be parsed",
	)
	// ErrProfileParseType is the catalog entry for "wise.profile.parse_type";
	// family Corruption (the response could not be interpreted).
	ErrProfileParseType CatalogEntry = errorfamily.NewCorruption(
		"wise.profile.parse_type",
		"profile type could not be parsed",
	)
	// ErrQuoteInvalidRequest is the catalog entry for "wise.quote.invalid_request";
	// family Rejection (the request cannot be sent).
	ErrQuoteInvalidRequest CatalogEntry = errorfamily.NewRejection(
		"wise.quote.invalid_request",
		"quote request is invalid",
	)
	// ErrQuoteParseCreated is the catalog entry for "wise.quote.parse_created";
	// family Corruption (the response could not be interpreted).
	ErrQuoteParseCreated CatalogEntry = errorfamily.NewCorruption(
		"wise.quote.parse_created",
		"quote created could not be parsed",
	)
	// ErrQuoteParseExpiration is the catalog entry for "wise.quote.parse_expiration";
	// family Corruption (the response could not be interpreted).
	ErrQuoteParseExpiration CatalogEntry = errorfamily.NewCorruption(
		"wise.quote.parse_expiration",
		"quote expiration could not be parsed",
	)
	// ErrQuoteParsePaymentOptionDelivery is the catalog entry for "wise.quote.parse_payment_option_delivery";
	// family Corruption (the response could not be interpreted).
	ErrQuoteParsePaymentOptionDelivery CatalogEntry = errorfamily.NewCorruption(
		"wise.quote.parse_payment_option_delivery",
		"quote payment option delivery could not be parsed",
	)
	// ErrQuoteParsePaymentOptionSource is the catalog entry for "wise.quote.parse_payment_option_source";
	// family Corruption (the response could not be interpreted).
	ErrQuoteParsePaymentOptionSource CatalogEntry = errorfamily.NewCorruption(
		"wise.quote.parse_payment_option_source",
		"quote payment option source could not be parsed",
	)
	// ErrQuoteParsePaymentOptionTarget is the catalog entry for "wise.quote.parse_payment_option_target";
	// family Corruption (the response could not be interpreted).
	ErrQuoteParsePaymentOptionTarget CatalogEntry = errorfamily.NewCorruption(
		"wise.quote.parse_payment_option_target",
		"quote payment option target could not be parsed",
	)
	// ErrQuoteParseRateExpiration is the catalog entry for "wise.quote.parse_rate_expiration";
	// family Corruption (the response could not be interpreted).
	ErrQuoteParseRateExpiration CatalogEntry = errorfamily.NewCorruption(
		"wise.quote.parse_rate_expiration",
		"quote rate expiration could not be parsed",
	)
	// ErrQuoteParseSourceCurrency is the catalog entry for "wise.quote.parse_source_currency";
	// family Corruption (the response could not be interpreted).
	ErrQuoteParseSourceCurrency CatalogEntry = errorfamily.NewCorruption(
		"wise.quote.parse_source_currency",
		"quote source currency could not be parsed",
	)
	// ErrQuoteParseTargetCurrency is the catalog entry for "wise.quote.parse_target_currency";
	// family Corruption (the response could not be interpreted).
	ErrQuoteParseTargetCurrency CatalogEntry = errorfamily.NewCorruption(
		"wise.quote.parse_target_currency",
		"quote target currency could not be parsed",
	)
	// ErrRatesEmptyResponse is the catalog entry for "wise.rates.empty_response";
	// family Corruption (the response could not be interpreted).
	ErrRatesEmptyResponse CatalogEntry = errorfamily.NewCorruption(
		"wise.rates.empty_response",
		"rates response is empty",
	)
	// ErrRatesInvalidRequest is the catalog entry for "wise.rates.invalid_request";
	// family Rejection (the request cannot be sent).
	ErrRatesInvalidRequest CatalogEntry = errorfamily.NewRejection(
		"wise.rates.invalid_request",
		"rates request is invalid",
	)
	// ErrRatesParseSource is the catalog entry for "wise.rates.parse_source";
	// family Corruption (the response could not be interpreted).
	ErrRatesParseSource CatalogEntry = errorfamily.NewCorruption(
		"wise.rates.parse_source",
		"rates source could not be parsed",
	)
	// ErrRatesParseTarget is the catalog entry for "wise.rates.parse_target";
	// family Corruption (the response could not be interpreted).
	ErrRatesParseTarget CatalogEntry = errorfamily.NewCorruption(
		"wise.rates.parse_target",
		"rates target could not be parsed",
	)
	// ErrRatesParseTime is the catalog entry for "wise.rates.parse_time";
	// family Corruption (the response could not be interpreted).
	ErrRatesParseTime CatalogEntry = errorfamily.NewCorruption(
		"wise.rates.parse_time",
		"rates time could not be parsed",
	)
	// ErrRecipientInvalidRequest is the catalog entry for "wise.recipient.invalid_request";
	// family Rejection (the request cannot be sent).
	ErrRecipientInvalidRequest CatalogEntry = errorfamily.NewRejection(
		"wise.recipient.invalid_request",
		"recipient request is invalid",
	)
	// ErrRecipientMap is the catalog entry for "wise.recipient.map";
	// family Corruption (the response could not be interpreted).
	ErrRecipientMap CatalogEntry = errorfamily.NewCorruption(
		"wise.recipient.map",
		"recipient could not be mapped",
	)
	// ErrRecipientParseCurrency is the catalog entry for "wise.recipient.parse_currency";
	// family Corruption (the response could not be interpreted).
	ErrRecipientParseCurrency CatalogEntry = errorfamily.NewCorruption(
		"wise.recipient.parse_currency",
		"recipient currency could not be parsed",
	)
	// ErrResponseDecode is the catalog entry for "wise.response.decode";
	// family Corruption (the response could not be interpreted).
	ErrResponseDecode CatalogEntry = errorfamily.NewCorruption(
		"wise.response.decode",
		"response could not be decoded",
	)
	// ErrTotalFundsInvalidRequest is the catalog entry for "wise.total_funds.invalid_request";
	// family Rejection (the request cannot be sent).
	ErrTotalFundsInvalidRequest CatalogEntry = errorfamily.NewRejection(
		"wise.total_funds.invalid_request",
		"total funds request is invalid",
	)
	// ErrTransactionParseDate is the catalog entry for "wise.transaction.parse_date";
	// family Corruption (the response could not be interpreted).
	ErrTransactionParseDate CatalogEntry = errorfamily.NewCorruption(
		"wise.transaction.parse_date",
		"transaction date could not be parsed",
	)
	// ErrTransactionIDMissing is the catalog entry for "wise.transaction.id_missing";
	// family Corruption (the response could not be interpreted).
	ErrTransactionIDMissing CatalogEntry = errorfamily.NewCorruption(
		"wise.transaction.id_missing",
		"transaction has no ID",
	)
	// ErrTransactionsInvalidRequest is the catalog entry for "wise.transactions.invalid_request";
	// family Rejection (the request cannot be sent).
	ErrTransactionsInvalidRequest CatalogEntry = errorfamily.NewRejection(
		"wise.transactions.invalid_request",
		"transactions request is invalid",
	)
	// ErrTransferInvalidRequest is the catalog entry for "wise.transfer.invalid_request";
	// family Rejection (the request cannot be sent).
	ErrTransferInvalidRequest CatalogEntry = errorfamily.NewRejection(
		"wise.transfer.invalid_request",
		"transfer request is invalid",
	)
	// ErrTransferMap is the catalog entry for "wise.transfer.map";
	// family Corruption (the response could not be interpreted).
	ErrTransferMap CatalogEntry = errorfamily.NewCorruption("wise.transfer.map", "transfer could not be mapped")
	// ErrTransferParseCreated is the catalog entry for "wise.transfer.parse_created";
	// family Corruption (the response could not be interpreted).
	ErrTransferParseCreated CatalogEntry = errorfamily.NewCorruption(
		"wise.transfer.parse_created",
		"transfer created could not be parsed",
	)
	// ErrTransferParseCurrency is the catalog entry for "wise.transfer.parse_currency";
	// family Corruption (the response could not be interpreted).
	ErrTransferParseCurrency CatalogEntry = errorfamily.NewCorruption(
		"wise.transfer.parse_currency",
		"transfer currency could not be parsed",
	)
	// ErrTransferParsePaymentCreated is the catalog entry for "wise.transfer.parse_payment_created";
	// family Corruption (the response could not be interpreted).
	ErrTransferParsePaymentCreated CatalogEntry = errorfamily.NewCorruption(
		"wise.transfer.parse_payment_created",
		"transfer payment created could not be parsed",
	)
	// ErrTransferParsePaymentCurrency is the catalog entry for "wise.transfer.parse_payment_currency";
	// family Corruption (the response could not be interpreted).
	ErrTransferParsePaymentCurrency CatalogEntry = errorfamily.NewCorruption(
		"wise.transfer.parse_payment_currency",
		"transfer payment currency could not be parsed",
	)
	// ErrTransferParsePaymentUpdated is the catalog entry for "wise.transfer.parse_payment_updated";
	// family Corruption (the response could not be interpreted).
	ErrTransferParsePaymentUpdated CatalogEntry = errorfamily.NewCorruption(
		"wise.transfer.parse_payment_updated",
		"transfer payment updated could not be parsed",
	)
	// ErrUserInvalidRequest is the catalog entry for "wise.user.invalid_request";
	// family Rejection (the request cannot be sent).
	ErrUserInvalidRequest CatalogEntry = errorfamily.NewRejection(
		"wise.user.invalid_request",
		"user request is invalid",
	)
	// ErrUserParseDateOfBirth is the catalog entry for "wise.user.parse_date_of_birth";
	// family Corruption (the response could not be interpreted).
	ErrUserParseDateOfBirth CatalogEntry = errorfamily.NewCorruption(
		"wise.user.parse_date_of_birth",
		"user date of birth could not be parsed",
	)
	// ErrWebhookDecode is the catalog entry for "wise.webhook.decode";
	// family Corruption (the response could not be interpreted).
	ErrWebhookDecode CatalogEntry = errorfamily.NewCorruption(
		"wise.webhook.decode",
		"webhook could not be decoded",
	)
	// ErrWebhookInvalidRequest is the catalog entry for "wise.webhook.invalid_request";
	// family Rejection (the request cannot be sent).
	ErrWebhookInvalidRequest CatalogEntry = errorfamily.NewRejection(
		"wise.webhook.invalid_request",
		"webhook request is invalid",
	)
	// ErrCurrencyInvalidLength is the catalog entry for "wise.currency.invalid_length";
	// family Rejection (the request cannot be sent).
	ErrCurrencyInvalidLength CatalogEntry = errorfamily.NewRejection(
		"wise.currency.invalid_length",
		"currency must be exactly 3 letters",
	)
	// ErrCurrencyInvalidCharacters is the catalog entry for "wise.currency.invalid_characters";
	// family Rejection (the request cannot be sent).
	ErrCurrencyInvalidCharacters CatalogEntry = errorfamily.NewRejection(
		"wise.currency.invalid_characters",
		"currency must be uppercase ASCII letters",
	)
	// ErrWebhookKeyNoPEMBlock is the catalog entry for "wise.webhook_key.no_pem_block";
	// family Rejection (the request cannot be sent).
	ErrWebhookKeyNoPEMBlock CatalogEntry = errorfamily.NewRejection(
		"wise.webhook_key.no_pem_block",
		"webhook public key has no PEM block",
	)
	// ErrWebhookKeyNotRSA is the catalog entry for "wise.webhook_key.not_rsa";
	// family Rejection (the request cannot be sent).
	ErrWebhookKeyNotRSA CatalogEntry = errorfamily.NewRejection(
		"wise.webhook_key.not_rsa",
		"webhook public key is not RSA",
	)
)

// Sentinel errors name distinct response-shape failures so consumers can
// match them with errors.Is. The SDK returns them only wrapped (with a
// Corruption classification and a code from the catalog above), never bare,
// and they are declared with the error interface type on purpose: they are
// matched by value, never by type.
var (
	// ErrEmptyRateList reports a rates payload that decoded to zero entries.
	ErrEmptyRateList error = newSentinel("empty rate list")

	// ErrAccountIdentificationCardinality marks a wire accountIdentification
	// that carries zero or several oneOf members; the wrap's detail message
	// holds the count.
	ErrAccountIdentificationCardinality error = newSentinel(
		"accountIdentification member count is not exactly one",
	)

	// ErrOTTAlternativesShape is the sentinel for alternatives payloads that
	// are neither the documented object form nor a bare string array.
	ErrOTTAlternativesShape error = newSentinel("alternatives are neither objects nor strings")

	// ErrTransferRefundAmountMissing marks a transfers#refund payload whose
	// resource block lacks the refund amount/currency pair.
	ErrTransferRefundAmountMissing error = newSentinel(
		"refund amount or currency missing from resource block",
	)
)

// Curated wave-1 code sentinels: the Wise wire codes with a consumer
// branching story, matchable through any wrap chain via errors.Is on an
// *APIError (APIError.Is compares the structured Details codes, never
// message text). Declared with the error interface type like every sentinel
// in this file: they are matched by value, never by type. Codes without a
// sentinel (open-enum passthrough) stay reachable via [APIError.HasCode].
var (
	// ErrNotValid reports Wise rejecting a value as not valid (wire code
	// "not.valid"), typically a malformed amount or field value.
	ErrNotValid error = newSentinel("wise: not valid")

	// ErrInvalidValue reports Wise rejecting a field value (wire code
	// "invalid_value").
	ErrInvalidValue error = newSentinel("wise: invalid value")

	// ErrParameterMissing reports a required request parameter Wise did not
	// receive (wire code "parameter_missing").
	ErrParameterMissing error = newSentinel("wise: parameter missing")

	// ErrParameterInvalid reports a request parameter whose value Wise
	// rejected (wire code "parameter_invalid").
	ErrParameterInvalid error = newSentinel("wise: parameter invalid")

	// ErrInvalidRequest reports a generic malformed request (wire code
	// "invalid_request").
	ErrInvalidRequest error = newSentinel("wise: invalid request")

	// ErrUnauthorized reports missing or invalid credentials (wire code
	// "unauthorized").
	ErrUnauthorized error = newSentinel("wise: unauthorized")

	// ErrForbidden reports credentials without permission for the operation
	// (wire code "forbidden").
	ErrForbidden error = newSentinel("wise: forbidden")

	// ErrResourceNotFound reports that the addressed resource does not exist
	// (wire code "resource_not_found").
	ErrResourceNotFound error = newSentinel("wise: resource not found")

	// ErrOperationNotSupported reports that the API surface does not support
	// the requested operation (wire code "operation_not_supported").
	ErrOperationNotSupported error = newSentinel("wise: operation not supported")

	// ErrRateLimitExceeded reports that Wise throttled the request (wire
	// code "rate_limit_exceeded"); back off and retry.
	ErrRateLimitExceeded error = newSentinel("wise: rate limit exceeded")

	// ErrSystemError reports a Wise-side system failure (wire code
	// "system_error"), typically transient.
	ErrSystemError error = newSentinel("wise: system error")
)

// newSentinel builds a package sentinel. Sentinels stay plain stdlib
// values on purpose: they are compared by value and key codeSentinels.
func newSentinel(message string) error {
	return errors.New(message) //nolint:erraudit, err113 // OopsError holds maps; cannot key codeSentinels
}

// newCoded derives a fresh error from a catalog entry: the entry's code
// and family with the caller's detail message. It never formats, so detail
// text containing % from the wire is safe.
func newCoded(entry CatalogEntry, message string) error {
	return errorfamily.New(entry.ErrorFamily(), entry.ErrorCode(), message)
}

// wrapCoded is [newCoded] with a cause, for corruption entries.
func wrapCoded(cause error, entry CatalogEntry, message string) error {
	return errorfamily.Wrap(cause, entry.ErrorFamily(), entry.ErrorCode(), message)
}

// catalogEntries lists every SDK failure catalog entry, for tests that pin
// the catalog as a whole (unique codes, every entry matchable).
func catalogEntries() []CatalogEntry {
	return []CatalogEntry{
		ErrAccountInvalidRequest,
		ErrAccountParseCreationTime,
		ErrAccountParseModificationTime,
		ErrAccountDetailsInvalidRequest,
		ErrAccountDetailsParseIdentification,
		ErrActivityInvalidRequest,
		ErrActivityMap,
		ErrBalanceInvalidRequest,
		ErrBalanceParseCreationTime,
		ErrBalanceParseCurrency,
		ErrBalanceParseType,
		ErrDeliveryEstimateParseDate,
		ErrFundingParseStatus,
		ErrFundingParseType,
		ErrMoneyParse,
		ErrOTTChannelUnsupported,
		ErrOTTDecode,
		ErrOTTInvalidRequest,
		ErrOTTUncleared,
		ErrProfileInvalidRequest,
		ErrProfileParseCreatedAt,
		ErrProfileParseType,
		ErrQuoteInvalidRequest,
		ErrQuoteParseCreated,
		ErrQuoteParseExpiration,
		ErrQuoteParsePaymentOptionDelivery,
		ErrQuoteParsePaymentOptionSource,
		ErrQuoteParsePaymentOptionTarget,
		ErrQuoteParseRateExpiration,
		ErrQuoteParseSourceCurrency,
		ErrQuoteParseTargetCurrency,
		ErrRatesEmptyResponse,
		ErrRatesInvalidRequest,
		ErrRatesParseSource,
		ErrRatesParseTarget,
		ErrRatesParseTime,
		ErrRecipientInvalidRequest,
		ErrRecipientMap,
		ErrRecipientParseCurrency,
		ErrResponseDecode,
		ErrTotalFundsInvalidRequest,
		ErrTransactionParseDate,
		ErrTransactionIDMissing,
		ErrTransactionsInvalidRequest,
		ErrTransferInvalidRequest,
		ErrTransferMap,
		ErrTransferParseCreated,
		ErrTransferParseCurrency,
		ErrTransferParsePaymentCreated,
		ErrTransferParsePaymentCurrency,
		ErrTransferParsePaymentUpdated,
		ErrUserInvalidRequest,
		ErrUserParseDateOfBirth,
		ErrWebhookDecode,
		ErrWebhookInvalidRequest,
		ErrCurrencyInvalidLength,
		ErrCurrencyInvalidCharacters,
		ErrWebhookKeyNoPEMBlock,
		ErrWebhookKeyNotRSA,
	}
}

// codeSentinels maps the curated code sentinels to the Wise wire code each
// stands for; [APIError.Is] consults it. Keyed by sentinel identity (each is
// a distinct errors.New value), so lookup is pointer comparison and a
// look-alike error never matches by accident.
//
//nolint:gochecknoglobals // sentinel-code lookup table built from the errors.New sentinels above
var codeSentinels = map[error]WiseErrorCode{
	ErrNotValid:              WiseErrorCodeNotValid,
	ErrInvalidValue:          WiseErrorCodeInvalidValue,
	ErrParameterMissing:      WiseErrorCodeParameterMissing,
	ErrParameterInvalid:      WiseErrorCodeParameterInvalid,
	ErrInvalidRequest:        WiseErrorCodeInvalidRequest,
	ErrUnauthorized:          WiseErrorCodeUnauthorized,
	ErrForbidden:             WiseErrorCodeForbidden,
	ErrResourceNotFound:      WiseErrorCodeResourceNotFound,
	ErrOperationNotSupported: WiseErrorCodeOperationNotSupported,
	ErrRateLimitExceeded:     WiseErrorCodeRateLimitExceeded,
	ErrSystemError:           WiseErrorCodeSystemError,
}

// WiseErrorCode is Wise's own granular, machine-readable error code from the
// errors[].code field of a non-2xx response body (for example
// resource_not_found on a 404 or rate_limit_exceeded on a 429). It is an open
// enum: Wise documents a growing set of codes and may add new ones at any
// time, so values received from the wire pass through unmodified; switch on
// the constants for known cases and handle the default explicitly. Read the
// codes structurally from [APIError.Details], match the curated ones with
// errors.Is against the Err* code sentinels, or branch on any code (curated
// or not) with [APIError.HasCode].
type WiseErrorCode string

// Granular Wise error codes from the documented API surface (census against
// the vendored OpenAPI snapshot, 2026-10-16). This list is deliberately NOT
// exhaustive: it names the codes with a consumer branching story. Unknown
// wire values are valid WiseErrorCodes.
const (
	WiseErrorCodeNotValid              WiseErrorCode = "not.valid"
	WiseErrorCodeInvalidValue          WiseErrorCode = "invalid_value"
	WiseErrorCodeParameterMissing      WiseErrorCode = "parameter_missing"
	WiseErrorCodeParameterInvalid      WiseErrorCode = "parameter_invalid"
	WiseErrorCodeMissingValue          WiseErrorCode = "missing_value"
	WiseErrorCodeInvalidRequest        WiseErrorCode = "invalid_request"
	WiseErrorCodeUnauthorized          WiseErrorCode = "unauthorized"
	WiseErrorCodeForbidden             WiseErrorCode = "forbidden"
	WiseErrorCodeResourceNotFound      WiseErrorCode = "resource_not_found"
	WiseErrorCodeOperationNotSupported WiseErrorCode = "operation_not_supported"
	WiseErrorCodeRateLimitExceeded     WiseErrorCode = "rate_limit_exceeded"
	WiseErrorCodeSystemError           WiseErrorCode = "system_error"
	WiseErrorCodeInvalidFileExtension  WiseErrorCode = "invalid_file_extension"
	WiseErrorCodeUnexpectedError       WiseErrorCode = "unexpected.error"
)

// Wise's Strong Customer Authentication (SCA) response headers. Wise answers
// SCA-protected endpoints (balance statements for UK/EEA profiles among them)
// with HTTP 403 and an EMPTY body: the verdict lives in
// x-2fa-approval-result and the one-time token (OTT) to clear the challenge
// in x-2fa-approval. Retrying the same request with that token in the
// x-2fa-approval header completes the flow once the user approved the
// challenge (e.g. in the Wise app). Values are in canonical MIME form (what
// net/http's Header.Get/Set use as map keys; on the wire HTTP header names
// are case-insensitive).
const (
	HeaderTwoFAApproval       = "X-2fa-Approval"
	HeaderTwoFAApprovalResult = "X-2fa-Approval-Result"
)

// WiseErrorDetail is one entry of Wise's structured error envelope: the
// granular wire code plus Wise's own human-readable message for that entry.
// A single response can carry several entries (the envelope is an array).
type WiseErrorDetail struct {
	Code    WiseErrorCode
	Message string
}

// APIError is the base error returned for non-2xx Wise API responses.
type APIError struct {
	StatusCode int
	Message    string
	Body       string
	// Headers carries the response headers when available. Wise puts
	// diagnostics that never appear in the body here (SCA challenge tokens,
	// rate-limit owner), so dropping them hides the actual verdict.
	Headers http.Header
	// Details carries Wise's structured error envelope (errors[].code /
	// errors[].message) or the flat envelope's top-level code as one entry,
	// so consumers can branch on Wise's granular codes without parsing
	// Message. Empty when the body was neither (empty body, plain text, non-JSON).
	// Message stays the flattened join of the same entries for backward
	// compatibility; prefer Details for matching.
	Details []WiseErrorDetail
}

func (e *APIError) Error() string {
	return fmt.Sprintf("wise: api error (%d): %s", e.StatusCode, e.Message)
}

func (e *APIError) ErrorCode() string {
	return errorCodeAPI
}

func (e *APIError) ErrorFamily() errorfamily.Family {
	return errorfamily.Rejection
}

func (e *APIError) ErrorContext() map[string]string {
	ctx := map[string]string{
		"status_code": strconv.Itoa(e.StatusCode),
	}

	if len(e.Details) > 0 {
		ctx["wise_code"] = string(e.Details[0].Code)
	}

	return ctx
}

// HasCode reports whether any structured error detail carries the given Wise
// wire code. This is the matcher for codes without a curated sentinel (and a
// convenience for the curated ones); unknown codes work because WiseErrorCode
// is an open enum.
func (e *APIError) HasCode(code WiseErrorCode) bool {
	if e == nil {
		return false
	}

	for _, detail := range e.Details {
		if detail.Code == code {
			return true
		}
	}

	return false
}

// Is reports whether the error carries the Wise wire code represented by a
// curated code sentinel (see codeSentinels), so errors.Is matches through
// arbitrary fmt.Errorf("%w") wrap chains and through every typed subtype
// that embeds APIError. It compares structured Details codes only (never
// message text) and deliberately returns false for everything else: type
// extraction stays the job of errors.AsType.
func (e *APIError) Is(target error) bool {
	if e == nil {
		return false
	}

	want, ok := codeSentinels[target]
	if !ok {
		return false
	}

	return e.HasCode(want)
}

// RateLimitError is returned when the Wise API returns HTTP 429.
type RateLimitError struct {
	APIError

	RetryAfter    time.Duration
	RateLimitedBy string
}

func (e *RateLimitError) ErrorFamily() errorfamily.Family {
	return errorfamily.Transient
}

func (e *RateLimitError) IsRetryable() bool {
	return true
}

func (e *RateLimitError) ErrorContext() map[string]string {
	ctx := e.APIError.ErrorContext()
	ctx["retry_after"] = e.RetryAfter.String()

	if e.RateLimitedBy != "" {
		ctx["rate_limited_by"] = e.RateLimitedBy
	}

	return ctx
}

func (e *RateLimitError) ErrorCode() string {
	return errorCodeRateLimit
}

// AuthError is returned when the Wise API returns HTTP 401 or 403.
type AuthError struct {
	APIError
}

func (e *AuthError) ErrorCode() string {
	return errorCodeAuth
}

// SCAChallengeError is returned when the Wise API answers 403 with Wise's
// two-factor headers instead of a body: Strong Customer Authentication is
// required for the request. This is not a token permission problem — the same
// token works on non-SCA endpoints. For balance-statement challenges the
// WORKING remedy is the account holder approving in the Wise app or on
// wise.com (view or export a statement): live-verified 2026-11-10, the
// one-time-token endpoints answer not-found for statement-challenge tokens
// even when the token is fresh and unraced, so [Client.ClearSCAChallenge]
// cannot clear that surface with a personal API token — documented, not
// intermittent (wire-proven 2026-11-25): the spec scopes those endpoints
// to security: [{"UserToken": []}] (OAuth user tokens only), and the guide
// "Personal API tokens" does not support statement retrieval for accounts
// outside US/CA/AU/NZ/SG/MY. A challenge that carries
// NO token in [HeaderTwoFAApproval] is, in production, usually the response to
// a STALE token presented on the request — presenting no token mints a fresh
// one every time (live-verified 2026-11-10) — so audit the caller's token
// source before blaming Wise. The token value deliberately never appears in
// the error message — fetch it with [SCAChallengeError.TwoFAApprovalToken].
type SCAChallengeError struct {
	APIError
}

func (e *SCAChallengeError) ErrorCode() string {
	return errorCodeSCA
}

func (e *SCAChallengeError) ErrorContext() map[string]string {
	return map[string]string{
		"status_code":           strconv.Itoa(e.StatusCode),
		"approval_result":       e.Headers.Get(HeaderTwoFAApprovalResult),
		"approval_token_issued": strconv.FormatBool(e.TwoFAApprovalToken() != ""),
	}
}

func (e *SCAChallengeError) Error() string {
	return fmt.Sprintf(
		"wise: sca challenge (%d): strong customer authentication required "+
			"(x-2fa-approval-result=%q, one-time token issued: %t); clear the challenge "+
			"(view a statement in the Wise app to approve, or try the one-time-token endpoints), "+
			"then retry with the token from TwoFAApprovalToken() in the x-2fa-approval header",
		e.StatusCode,
		e.Headers.Get(HeaderTwoFAApprovalResult),
		e.TwoFAApprovalToken() != "",
	)
}

// TwoFAApprovalToken returns the one-time token (OTT) this challenge was
// issued with, for the retry request's x-2fa-approval header. The zero
// value means the response carried no OTT header — the request is still
// SCA-blocked. Live-verified 2026-11-10: a tokenless verdict is usually
// the response to a STALE token presented on the request (presenting no
// token mints a fresh OTT every time), not a Wise-side flavor — audit the
// caller's token source before treating it as unprogrammable.
func (e *SCAChallengeError) TwoFAApprovalToken() OneTimeToken {
	return OneTimeToken(e.Headers.Get(HeaderTwoFAApproval))
}

// NotFoundError is returned when the Wise API returns HTTP 404.
type NotFoundError struct {
	APIError
}

func (e *NotFoundError) ErrorCode() string {
	return errorCodeNotFound
}

// BadRequestError is returned when the Wise API returns HTTP 400: the
// request was malformed or failed Wise-side validation. Wise's granular
// reason codes (parameter_missing, not.valid, and friends) arrive in the
// structured details; match them with errors.Is on the curated code
// sentinels or with [APIError.HasCode].
type BadRequestError struct {
	APIError
}

func (e *BadRequestError) ErrorCode() string {
	return errorCodeBadRequest
}

// ServerError is returned when the Wise API returns HTTP 5xx.
type ServerError struct {
	APIError
}

func (e *ServerError) ErrorFamily() errorfamily.Family {
	return errorfamily.Transient
}

func (e *ServerError) IsRetryable() bool {
	return true
}

func (e *ServerError) ErrorCode() string {
	return errorCodeServer
}

func newAPIError(
	statusCode int,
	body string,
	headers http.Header,
	retryAfter time.Duration,
	rateLimitedBy string,
) error {
	errResp := parseErrorResponse(body)

	msg := body

	var details []WiseErrorDetail

	if errResp != nil && len(errResp.Errors) > 0 {
		msgs := make([]string, 0, len(errResp.Errors))
		details = make([]WiseErrorDetail, 0, len(errResp.Errors))

		for _, e := range errResp.Errors {
			msgs = append(msgs, fmt.Sprintf("%s: %s", e.Code, e.Message))
			details = append(
				details,
				WiseErrorDetail{Code: WiseErrorCode(e.Code), Message: e.Message},
			)
		}

		msg = strings.Join(msgs, "; ")
	}

	if headers == nil {
		headers = http.Header{}
	}

	base := APIError{
		StatusCode: statusCode,
		Message:    msg,
		Body:       body,
		Headers:    headers,
		Details:    details,
	}

	return classifyAPIError(statusCode, base, headers, retryAfter, rateLimitedBy)
}

// classifyAPIError maps the response status (and, for SCA, the two-factor
// headers) onto the typed error surface. Status drives the type; the body's
// granular codes never flip it (a 5xx carrying system_error stays a
// retryable *ServerError, a 400 carrying system_error stays a
// *BadRequestError).
func classifyAPIError(
	statusCode int,
	base APIError,
	headers http.Header,
	retryAfter time.Duration,
	rateLimitedBy string,
) error {
	switch {
	case statusCode == http.StatusTooManyRequests:
		return &RateLimitError{
			APIError:      base,
			RetryAfter:    retryAfter,
			RateLimitedBy: rateLimitedBy,
		}
	case isSCAChallenge(statusCode, headers):
		return &SCAChallengeError{APIError: base}
	case statusCode == http.StatusUnauthorized || statusCode == http.StatusForbidden:
		return &AuthError{APIError: base}
	case statusCode == http.StatusBadRequest:
		return &BadRequestError{APIError: base}
	case statusCode == http.StatusNotFound:
		return &NotFoundError{APIError: base}
	case statusCode >= http.StatusInternalServerError:
		return &ServerError{APIError: base}
	default:
		return &base
	}
}

// isSCAChallenge detects Wise's header-only SCA rejection: a 403 whose body
// is empty (or unhelpful) while the two-factor headers carry the verdict.
// Wise does not consistently send both headers, so either one triggers.
func isSCAChallenge(statusCode int, headers http.Header) bool {
	if statusCode != http.StatusForbidden {
		return false
	}

	return headers.Get(HeaderTwoFAApprovalResult) != "" || headers.Get(HeaderTwoFAApproval) != ""
}

// parseErrorResponse decodes the two JSON error envelopes Wise answers a
// non-2xx with. The structured one wins: a non-empty errors[] list is
// returned verbatim. Otherwise a flat envelope — a top-level code/message
// pair beside an empty or absent errors[] (live 2026-11-25: the one-time-token
// endpoints answer a personal API token with 404
// {"code":"ott_not_found","message":"...","errors":[]}) — has the shape of a
// single errors[] entry and is returned as exactly one, so Details, HasCode,
// and the curated code sentinels see its code. Bodies carrying neither
// (non-JSON, empty, no code) yield nil.
func parseErrorResponse(body string) *raw.ErrorResponse {
	var errResp raw.ErrorResponse
	if json.Unmarshal([]byte(body), &errResp) == nil && len(errResp.Errors) > 0 {
		return &errResp
	}

	var flat raw.ErrorDetail
	if json.Unmarshal([]byte(body), &flat) == nil && flat.Code != "" {
		return &raw.ErrorResponse{Errors: []raw.ErrorDetail{flat}}
	}

	return nil
}
