# Domain Language

A **Unified Language** for `wise-go` — shared across Customer, Product Owner, Developer, and AI.
Inspired by Domain-Driven Design (DDD) Ubiquitous Language.

## Glossary

| Term                         | Definition                                                                                                                                                                                                                        | Context                        |
| ---------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------ |
| wise-go                      | The Go SDK for the Wise API                                                                                                                                                                                                       | Project name                   |
| Wise                         | The financial platform (formerly TransferWise)                                                                                                                                                                                    | External service               |
| API Key                      | Bearer token for authenticating with the Wise API                                                                                                                                                                                 | Authentication                 |
| Sandbox                      | Wise test environment at `api.wise-sandbox.com` (V2; V1 `api.sandbox.transferwise.tech` deprecated June 30, 2026)                                                                                                                 | Development                    |
| Quarterly versioned surfaces | The quarterly versioned API bases that host endpoint families absent from the legacy `/v1../v4` paths: webhook subscriptions and SCA one-time-token on `2026Q4`, bank account details on `2027Q1` — each rolls over independently | Webhooks, SCA, Account details |

## Entities

Objects with identity and lifecycle in the Wise domain.

| Term        | Definition                                         | Context                                            |
| ----------- | -------------------------------------------------- | -------------------------------------------------- |
| Profile     | A personal or business account on Wise             | Has one or more balances; identified by `int64` ID |
| Balance     | A currency-denominated account holding funds       | Belongs to a profile; has amount in cents          |
| Transaction | A movement of money (credit, debit, exchange, fee) | Belongs to a balance; has signed total in cents    |

## Value Objects

Immutable objects defined by attributes.

| Term                | Definition                                    | Context                                                                                                                              |
| ------------------- | --------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| Cents               | Monetary amount in minor units (int64)        | `1234.56 EUR` → `123456` cents; avoids float64 precision loss                                                                        |
| BalanceAmount       | Wise API monetary value with currency         | Wire format: `{value: 1234.56, currency: "EUR"}`; converted to cents via `Cents()`                                                   |
| TransactionType     | Classification of a transaction               | Enum: card, credit, debit, exchange, fee, refund, transfer, payment (`unknown` removed in v0.4.0 — never returned by the classifier) |
| ProfileType         | Kind of profile                               | Enum: personal, business                                                                                                             |
| BalanceType         | Kind of balance                               | Enum: standard, savings (lowercase public values; wire uses UPPERCASE)                                                               |
| InvestmentState     | Whether a balance is invested in Wise         | Values: `NOT_INVESTED`, `INVESTED`; only non-invested balances are returned                                                          |
| TransactionExchange | Currency-conversion details on a transaction  | From/to amounts in cents, rate; nil for non-conversion transactions                                                                  |
| Money               | Paired cents + currency value object          | `Money{Cents int64, Currency Currency}`; no arithmetic by design (see AGENTS.md)                                                     |
| WebhookEventType    | Which domain event triggers a delivery        | Open enum (33 documented constants); open by design so unseen event types never break handlers                                       |
| WiseErrorCode       | Wise's granular machine-readable wire code    | Open enum (`not.valid`, `resource_not_found`, ...); unknown wire values pass through `Details`/`HasCode` unmodified (v0.15.0)        |
| WiseErrorDetail     | One entry of Wise's structured error envelope | `{Code WiseErrorCode, Message string}` in wire order; `Message` is Wise's own text, never SDK-authored (v0.15.0)                     |

## Entities (extended)

| Term                    | Definition                                                                                                             | Context                                                                                                                                                                                                               |
| ----------------------- | ---------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Activity                | One entry of a profile's activity feed: a snapshot of a performed action (transfer, card payment, deposit, conversion) | Profile-scoped display visibility, not the statement ledger; `ListActivities` returns pages newest first                                                                                                              |
| Activity leg            | One of an activity's one or two money legs (`PrimaryAmount`, `SecondaryAmount`)                                        | Display text from Wise; `Present` says whether one plain amount was parsed into `Money`, `Credit` marks money in                                                                                                      |
| Transfer                | An outgoing money movement between a quote and a recipient                                                             | Has lifecycle status (`TransferStatus` open enum)                                                                                                                                                                     |
| Quote                   | A locked exchange-rate offer that can back a transfer                                                                  | UUID-string ID (`QuoteID`), unlike int64 entity IDs                                                                                                                                                                   |
| Recipient               | A payout destination (bank account, etc.)                                                                              | `details` is polymorphic per currency/corridor                                                                                                                                                                        |
| Subscription            | A registration telling Wise to POST events for a profile to an HTTPS URL                                               | UUID-string ID (`WebhookSubscriptionID`); profile-level CRUD on the 2026Q4 surface                                                                                                                                    |
| Delivery                | A single webhook POST from Wise to the subscription's URL                                                              | Signed (`X-Signature-SHA256`); dedup on `X-Delivery-Id` (unique per attempt)                                                                                                                                          |
| Envelope                | The JSON wrapper of every delivery (`data`, `event_type`, `schema_version`, `sent_at`)                                 | Parsed by `ParseWebhookEvent`; unknown event types pass through with the payload raw                                                                                                                                  |
| SCA                     | Strong Customer Authentication (3-D Secure-like challenge)                                                             | HTTP 403 with empty body; one-time token in response headers                                                                                                                                                          |
| OTT                     | One-Time Token authorizing an SCA challenge                                                                            | Carried in the `x-2fa-approval` header; cleared programmatically via the `/2026Q4/one-time-token` endpoints; never logged or embedded in error strings                                                                |
| Challenge channel       | The phone channel that delivers the OTP (sms, whatsapp, voice)                                                         | `OTTChannel` enum; wire paths are lowercase, Wise's challenge types are UPPERCASE                                                                                                                                     |
| One-time token record   | The typed SCA challenge state the OTT endpoints return                                                                 | `OneTimeToken` type (status, channels, expiry); consumed via `wisesdk.OneTimeToken` in the v0.14.0 consumer migration                                                                                                 |
| Account details         | A receiving-bank-details set (per-currency account identification block) keyed by its own ID, not by profile           | `GetBankAccountDetails` on the relocated 2027Q1 path; `AccountIdentification` is a spec oneOf (BE/GB/US), exactly one member present                                                                                  |
| Transfer originator     | The ultimate party originating transferred funds (amount, address, legal identity)                                     | `CreateTransferOriginator`/`GetTransferOriginator` (v0.14.0); `OriginatorName`/`OriginatorAddress` wire values are toWire-mapped                                                                                      |
| Typed webhook payload   | The event-specific struct decoded from a delivery envelope's payload                                                   | `TransferActiveCasesData`/`TransferRefundData` (v0.14.0) alongside the generic `WebhookResource`; unknown event types keep the raw payload                                                                            |
| Code sentinel           | A package-level error standing for one Wise wire code                                                                  | 11 curated wave-1 sentinels (`ErrNotValid`, ...); `errors.Is` matches them through any wrap chain via `APIError.Is` comparing `Details` (v0.15.0)                                                                     |
| Typed error (by status) | The concrete error type the HTTP status selects                                                                        | 400 → `*BadRequestError` (v0.15.0), 401/403 → `*AuthError`, 403+2FA → `*SCAChallengeError`, 404 → `*NotFoundError`, 429 → `*RateLimitError`, 5xx → `*ServerError`; the status — never the body code — drives the type |
| Catalog entry           | One named failure mode the SDK itself produces (a refused request or an unreadable response)                           | `CatalogEntry` value such as `ErrBalanceInvalidRequest`; coded + classified; runtime errors derive from it and match it via `errors.Is`                                                                               |
| Context wrap            | The layer the SDK adds around an error to say what it was doing ("list balances for profile 123: ...")                 | A `samber/oops` layer with a stack trace; message text unchanged, `errors.Is`/`errors.AsType` see through it (ADR 004)                                                                                                |

## Raw vs Result Types

The SDK uses a two-layer type system:

| Layer        | Purpose                                 | Example                                                     |
| ------------ | --------------------------------------- | ----------------------------------------------------------- |
| Raw types    | Mirror Wise JSON wire format exactly    | `raw.Profile` with `CreatedAt string` and `Type string`     |
| Result types | Strongly-typed public API for consumers | `Profile` with `CreatedAt time.Time` and `Type ProfileType` |

Mapping functions (`mapProfile`, `mapBalance`, `mapTransaction`, `toWebhookSubscription`, `toWebhookResource`) convert between layers.

---

> **How to use this file:**
>
> - Keep terms concise — one clear sentence per definition
> - Update when new domain concepts emerge
> - Use these terms consistently in code, docs, and conversations
> - When in doubt about a word's meaning, check here first
