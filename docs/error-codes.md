# Wise Error Codes Reference

Every non-2xx Wise response carries Wise's own granular, machine-readable
error codes in the structured envelope (`errors[].code` / `errors[].message`).
The SDK exposes them three ways, so consumers never parse an error message
again:

1. **`APIError.Details`** — the full envelope as
   `[]WiseErrorDetail{Code WiseErrorCode, Message string}`, in wire order.
2. **`errors.Is(err, wise.ErrX)`** — the curated wave-1 sentinels below match
   by value through any wrap chain (the SDK's context wraps are `oops.Wrapf` layers).
3. **`wise.HasCode(err, WiseErrorCode)`** — any code, curated or not, through
   any wrap chain and any status class (`WiseErrorCode` is an open enum:
   unknown wire values pass through). The method form `APIError.HasCode`
   does the same once you hold the type.

The first granular code also lands in `ErrorContext()` as `wise_code` for log
pipelines.

## Granular codes

Codes Wise documents across the API surface (census against the vendored
OpenAPI snapshot, 2026-10-16). HTTP-status context describes where Wise
typically emits the code; the status — not the body code — always drives the
SDK's typed error and its retry family.

| Code                      | Constant                             | Typical status      | Curated sentinel           | Retry?  | Guidance                                                                                                                                      |
| ------------------------- | ------------------------------------ | ------------------- | -------------------------- | ------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| `not.valid`               | `WiseErrorCodeNotValid`              | 400, 422            | `ErrNotValid`              | No      | A value Wise rejects as not valid (often an amount). Fix the request.                                                                         |
| `invalid_value`           | `WiseErrorCodeInvalidValue`          | 400, 422            | `ErrInvalidValue`          | No      | A field value is out of range or malformed. Fix the request.                                                                                  |
| `parameter_missing`       | `WiseErrorCodeParameterMissing`      | 400, 422            | `ErrParameterMissing`      | No      | A required parameter was absent. Fix the request.                                                                                             |
| `parameter_invalid`       | `WiseErrorCodeParameterInvalid`      | 400, 422            | `ErrParameterInvalid`      | No      | A parameter's value failed validation. Fix the request.                                                                                       |
| `missing_value`           | — (open enum)                        | 400                 | —                          | No      | A required value was absent. Fix the request.                                                                                                 |
| `invalid_request`         | `WiseErrorCodeInvalidRequest`        | 400                 | `ErrInvalidRequest`        | No      | Generic malformed request. Fix the request.                                                                                                   |
| `unauthorized`            | `WiseErrorCodeUnauthorized`          | 401                 | `ErrUnauthorized`          | No      | Missing or invalid credentials. Fix the API key.                                                                                              |
| `forbidden`               | `WiseErrorCodeForbidden`             | 403                 | `ErrForbidden`             | No      | Credentials lack permission for the operation.                                                                                                |
| `resource_not_found`      | `WiseErrorCodeResourceNotFound`      | 404                 | `ErrResourceNotFound`      | No      | The addressed resource does not exist (or is not visible to this token).                                                                      |
| `operation_not_supported` | `WiseErrorCodeOperationNotSupported` | 405/422             | `ErrOperationNotSupported` | No      | The API surface does not support the operation for this resource or corridor.                                                                 |
| `rate_limit_exceeded`     | `WiseErrorCodeRateLimitExceeded`     | 429                 | `ErrRateLimitExceeded`     | Yes     | Wise throttled the request. `RateLimitError.RetryAfter` (from the `Retry-After` header) is honored automatically by the SDK's retry executor. |
| `system_error`            | `WiseErrorCodeSystemError`           | 5xx (sometimes 4xx) | `ErrSystemError`           | Usually | Wise-side failure. Inside a 5xx the error is a retryable `*ServerError`; inside a 4xx it is not — check `ErrorFamily()`.                      |
| `invalid_file_extension`  | — (open enum)                        | 400                 | —                          | No      | An upload (e.g. statement of funds) has an unsupported file extension.                                                                        |
| `unexpected.error`        | — (open enum)                        | 5xx/4xx             | —                          | Usually | Wise's generic failure code. Treat like `system_error`: retry only when the typed error says retryable.                                       |

Unknown codes: Wise adds codes over time. They flow through `Details` and
`HasCode` unmodified — switch on the constants for known cases and handle the
default explicitly.

## Envelope variants observed live

Wise also emits two error-body shapes besides the structured envelope (both
first observed in the sandbox, 2026-10-17):

- **Top-level-`code` (flat envelope)**: `{"code":"non.existing.balance"}` — a
  `code` (with or without a `message`) and no `errors[]` entries. The SDK
  synthesizes exactly one `Details` entry from it, so `HasCode` and the
  `wise_code` context work as for the structured envelope and `Message` takes
  the flattened `code: message` form (decode added 2026-11-25, after the
  one-time-token endpoints answered a personal API token with 404
  `{"code":"ott_not_found","message":"...","errors":[],"parameters":{}}` —
  match it with `HasCode(WiseErrorCode("ott_not_found"))`).
- **Router-shaped 404 on quarterly surfaces**: `{"error":"Not Found"}` — the
  gateway's body for an unknown version prefix (no `code`, so `APIError.Details`
  stays empty and `Message` is the raw body), as opposed to the app-level
  `{"code":"ott_not_found"}` a served prefix returns. This discriminates
  quarterly rollovers (see CONTRIBUTING.md) rather than consumer errors.
  Related wire fact: funding-404s arrive as `application/json` — the spec's
  `text/plain` note applies to domain funding errors only.

## Typed errors by HTTP status

The status line drives the type; see the README's error table for the full
mapping (400 → `*BadRequestError`, 401/403 → `*AuthError`, 403 + 2FA headers
→ `*SCAChallengeError`, 404 → `*NotFoundError`, 429 → `*RateLimitError`,
5xx → `*ServerError`, everything else → `*APIError`). Only `RateLimitError`
and `ServerError` are retryable.

## SDK failure catalog (the SDK's own errors)

Everything above is a Wise verdict. The SDK's own failures — a request it
refuses before sending, a response it cannot interpret — are the 59-entry
catalog in `errors.go`, each entry a `CatalogEntry` (coded + classified):

| Family     | Meaning                                    | Examples                                                                         |
| ---------- | ------------------------------------------ | -------------------------------------------------------------------------------- |
| Rejection  | the request cannot be sent; fix the caller | `ErrBalanceInvalidRequest`, `ErrQuoteInvalidRequest`, `ErrCurrencyInvalidLength` |
| Corruption | Wise's response could not be interpreted   | `ErrBalanceParseCurrency`, `ErrResponseDecode`, `ErrWebhookDecode`               |

Match an entry by name (`errors.Is`); ask the family with
`errorfamily.Classify(err)`. There is no string-typed code to copy: an entry
is the only thing the SDK derives a coded error from (`newCoded`/`wrapCoded`
take a `CatalogEntry`, nothing else).

## Funding errors are a separate surface

Rejected funding attempts (`POST .../transfers/{id}/payments`) carry their own
code vocabulary in `FundingResponse` — typed as `FundingErrorCode`
(`balance.insufficient-funds`, `payment.option-unavailable`, ...), a separate
open enum on the parsed funding result, not part of the HTTP error envelope.

## Matching recipes

```go
// Curated code, wrap-proof:
if errors.Is(err, wise.ErrResourceNotFound) {
    fmt.Println("gone; refresh before retrying")
}

// Any code (open enum), through any wrap chain and any status class, with
// no type extraction first:
if wise.HasCode(err, wise.WiseErrorCodeNotValid) {
    fmt.Println("do not retry; fix the request")
}

// Every typed error unwraps to *wise.APIError, so the structured details
// are one extraction away regardless of the status class:
if apiErr, ok := errors.AsType[*wise.APIError](err); ok {
    for _, detail := range apiErr.Details {
        fmt.Printf("%s: %s\n", detail.Code, detail.Message)
    }
}

// The common questions, without a type switch:
if wise.IsNotFound(err) {
    fmt.Println("gone (404, any body)")
}

if code, ok := wise.Code(err); ok {
    fmt.Printf("wise said %q\n", code)
}

// The type still carries the fields:
if rl, ok := errors.AsType[*wise.RateLimitError](err); ok {
    fmt.Printf("retry after %s\n", rl.RetryAfter)
}
```
