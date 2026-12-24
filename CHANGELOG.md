# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

## [Unreleased]

### Changed

- The activity-feed amount reader parses comma-grouped whole parts via
  `go-humanize`'s `ParseComma` instead of a hand-rolled comma strip
  (dependency v1.1.0 added). Parsing behavior is unchanged: same accepted
  shapes, same reject table, same exact int64 cents and the same 15-digit
  whole-part bound.

### Fixed

- Nothing yet.

## [0.19.0] - 2026-12-01

### Changed

- The module floor is the patchless `go 1.27` (was `go 1.27.3`): a lower
  floor, so nothing that built against v0.18.0 stops building.
- Every typed error now unwraps to its `APIError`:
  `errors.AsType[*APIError]` reaches the status, headers and `Details` of
  every status class through any wrap chain. In an if/else chain, test
  `*APIError` last.
- `NewCurrency` and `ParseWebhookPublicKey` return classified, coded
  Rejections (`ErrCurrencyInvalidLength`, `ErrCurrencyInvalidCharacters`,
  `ErrWebhookKeyNoPEMBlock`, `ErrWebhookKeyNotRSA`) instead of uncoded
  errors. Message text is unchanged; `Error()` now carries the
  `[rejection:wise.*]` prefix every other SDK error has.
- Error construction moved to `samber/oops` (ADR 004): every contextual wrap
  the SDK adds is an `oops.Wrapf` layer with a stack trace, and new errors are
  built with `oops.Errorf`/`oops.New`. Message text is unchanged and
  `errors.Is`, `errors.AsType` and `APIError.HasCode` match exactly as before;
  `%+v` now prints the stack and `oops.AsOops` exposes the layers. Package
  sentinels stay plain comparable values (built through `newSentinel`). The
  erraudit gate now enforces `--enforce-samber-oops`.

### Added

- SDK failure catalog: 59 named, exported, matchable entries
  (`ErrBalanceInvalidRequest`, `ErrResponseDecode`, ...) of the new
  `CatalogEntry` type replace the private `wise.*` code constants. Consumers
  match by name with `errors.Is` instead of string-comparing
  `errorfamily.Code(err)`.
- Package-level matchers in `match.go`: `HasCode(err, code)` and
  `Code(err)` for any granular Wise code, `IsNotFound(err)` (404 by status,
  so it catches empty bodies the `ErrResourceNotFound` sentinel needs a code
  for), `IsRetryable(err)` (the client's own retry predicate, now public)
  and `RetryAfter(err)`.

## [0.18.0] - 2026-11-26

### Added

- `ListActivities`: a profile's activity feed
  (`GET /v1/profiles/{id}/activities`) with typed open enums
  (`ActivityType`, `ActivityStatus`, `ActivityResourceType`) that preserve
  unknown wire values, cursor paging, `Since`/`Until`, `ResourceType` and
  `Status` filters, and a page size of 1 to 100. `ActivityAmount` treats the
  feed's amounts as the display text they are: one plain amount is parsed
  into `Money` and the raw text is kept; a currency pair or another locale
  stays unparsed rather than being misread. The endpoint is not
  SCA-protected and answers a personal API token on profiles whose
  statements answer 403 (live 2026-11-26 on five profiles). The feed is
  real-time visibility, not the statement ledger.
- `Money.Amount()` converts to the fleet-canonical
  `go-composable-business-types/money` type at the wire edge.
- `TransferStatusFundsRefunded` (`funds_refunded`), seen live on five
  transfers.

### Fixed

- `ListRecipients` decoded a bare array, but `GET /v2/accounts` answers a
  page envelope (`content`, `seekPositionForNext`). It now follows the
  `seekPositionForNext` cursor to the last page, where the field is absent.
- `ListRecipients` filtered with `profile=`, which the live wire ignored
  (two profiles returned the same ids); it now sends `profileId`.
- `Recipient.AccountHolderName` was always empty from the list endpoint:
  the holder name arrives as `name.fullName`. Both spellings map.
- A flat error envelope (top-level `code` and `message` beside an empty
  `errors` list) now decodes to one detail, so `HasCode` and the
  `wise_code` error context see the code.
- The spec-conformance suite no longer exempts the recipient list from
  response validation; the exemption had hidden the envelope mismatch.

### Changed

- `ListRecipients` returns an empty, non-nil slice when a profile has no
  recipients.

## [0.17.0] - 2026-11-11

### Added

- Heading-pointer support in the anchor gate (`scripts/anchor_check.py`): the
  quoted-title registry now also registers `##`-and-deeper markdown headings
  from the living docs (generic headings skipped for prefix safety; emphasis
  and backticks stripped from registry keys), so `"Heading" section` pointers
  resolve and a renamed heading with a dangling pointer fails
  `nix flake check`. Self-test extended with heading-pass and
  renamed-heading-drift classes; census found zero dangling pointers.
- Hermetic `dprint check` gate (`checks.dprint-format` in `nix flake check`):
  the four dprint plugin .wasm files are fetchurl-pinned, the wrapper config
  rewrites `dprint.json`'s plugin URLs to store paths, and plugins compile
  into a throwaway `DPRINT_CACHE_DIR` — markdown/json/yaml formatting is now
  verified in every full check, closing the daemon-commit format gap (the
  auto-git daemon bypasses the pre-commit hook). The derivation carries a
  negative probe and self-fails if the check would accept an unformatted
  file.
- Quarterly surfaces canonicalized 2026Q4 → **2027Q1** (spec refresh
  2026-10-31): `ottAPIVersion` and `webhookSubscriptionsAPIVersion` now build
  `/2027Q1/one-time-token/...` and `/2027Q1/profiles/{id}/subscriptions/...`
  paths, matching the live spec's server URL. Verified before the flip with a
  credentialed sandbox probe (app-level error bodies on 2026Q4 AND 2027Q1;
  router-level 404 on 2027Q2/9999Q1 controls) and pinned by
  `TestQuarterlyAPIVersionsConsistent`. The vendored snapshot
  (`docs/reviews/wise-api-openapi.json`) was re-vendored from the live spec
  (188 paths / 228 operations; `nix run .#spec-drift -- --fail-on-drift` exit
  0, gitleaks clean).
- `VerifyCredentials(ctx)` — the fail-fast credential probe from decision
  memo D2-b: a single authenticated `ListProfiles` round-trip with the
  retry ladder disabled (shallow-copy of the stateless client with
  `MaxAttempts = 1`), returning Health's typed errors after exactly one
  request. `Health` keeps the retried readiness semantics; both godocs
  cross-link which probe to use when. BDD-pinned: 429/401/500 each surface
  the typed error after exactly one server hit, ctx deadlines are honored,
  and `Health` deadline-aborts mid-backoff/mid-Retry-After-wait with no
  post-abort log noise (`wise_test.go`). README DI recipe gained the
  ctx-timeout bounding snippet; `ExampleClient_Health` and
  `ExampleClient_VerifyCredentials` are compile-only godoc examples.
- Quoted-title pointer gate in `scripts/anchor_check.py` (claim shape 3):
  every `"entry title" gotcha`-style cross-reference in the living docs must
  resolve against the registry of `**bold**` titles verbatim or as a unique
  prefix of exactly one title; paraphrases and dangling pointers now fail
  `nix flake check` instead of rotting silently. Born from the 2026-10-23
  split-brain sweep's 5 unguarded paraphrase pointers (all fixed in the same
  change); the `--self-test` fixture covers the pass and drift classes and
  the `checks.anchor-check` derivation now runs it.

### Changed

- SCA doctrine corrected across `SCAChallengeError`, `GetOTTStatus`,
  `TriggerOTT`, `TwoFAApprovalToken`, README, and AGENTS (live-prod
  findings 2026-11-10): balance-statement challenge tokens answer
  `ott_not_found` on the one-time-token endpoints even when fresh and
  unraced, so Wise app approval is the documented working remedy for
  statements; a tokenless verdict is documented as usually the response
  to a STALE token presented on the request (presenting none mints a
  fresh OTT every time).
- Devshell/toolchain pinned to `go_1_27` (`goPkgAttr` in `flake.nix`):
  go.mod requires `>= 1.27.3` since the 2026-11-04 deps bump and the
  nixpkgs default go 1.26.x broke every shell go command.
- Toolchain lock: the nixpkgs flake input moved to `02c087f` (go **1.26.9**
  toolchain; pulled 2026-10-23 by buildflow's nix-flake-update repair). The
  module's `go` directive stays `1.26.0` per the go-mod-normalize policy, so
  govulncheck's stdlib advisories remain warning-class (48 findings across
  10 advisories, keyed on the directive — not the toolchain).
- The buildflow `vulnix` step is skip_steps'd: NIST now 404s the
  `nvdcve-2.0-modified.json.gz` archive vulnix 1.12.5 requires and the
  unmaintained tool hard-fails in `nvd.update()` before scanning. Go-side
  advisories stay covered by govulncheck; rationale and re-enable conditions
  live in `.buildflow.yml`.
- `dprint.json` excludes `scripts/testdata/**` and `.config/metadata.yaml`
  (the spec-drift fixtures are minified/broken by design; the metadata file
  is tool-written and owns its style), so a bare `dprint fmt` is tree-safe
  again; scoped paths remain the habit.
- `.gitleaks.toml` / `.codespellrc` allowlists extended with inline
  rationale (the pretty-printed `plus_one.json` fixture in permanent
  history; the `decorder` linter identifier; point-in-time doc dirs).
- AGENTS gotchas: new "Mega-bullet edits need verified boundaries"
  (edit discipline from the 2026-10-23 multiedit splice incident) and
  Build & Dev "Serialize heavy gates" (nix/db contention produces
  SQLITE_BUSY storms, spurious preflight warns, and flaky step failures);
  the anchor gotcha now documents the quoted-pointer coverage boundary
  (heading/backtick pointers are gate-blind) and the fixture-home split.
- The last backtick-form cross-reference (erraudit bullet) converted to the
  gated quoted-title form; the 2026-10-23 pareto plan's §1 T5/T6 rows
  annotated done (§1/§3 annotation state now consistent).

### Fixed

- **Statement rows mint their identity from `referenceNumber` when the
  wire omits `transactionId`** (the real FLAT-statement shape — a live
  130-row capture decoded an empty ID on EVERY row, collapsing whole
  statement windows onto one identity in consumers' dedup). Rows with
  neither field surface `wise.transaction.id_missing` Corruption instead
  of a silent empty ID. Consumer IDs for reference-only rows are now the
  referenceNumber — matching bank-sync's adapter-side fallback, so no
  dedup keys shift for rows that already stored reference-based IDs.
- `scripts/spec_drift.py`: the endpoint extractor resolves `go` via
  `shutil.which` with an explicit not-found guard (bandit B607
  partial-path finding; direct bandit run is now clean).

## [0.16.0] - 2026-10-17

### Added

- `Quote` now surfaces the four residual wire fields from the spec's quote
  schema: `PreferredPayIn` (typed `PayIn`), `RateExpirationTime`
  (`time.Time`, optional — absent stays the zero time, present-but-garbage
  is corruption via the new `wise.quote.parse_rate_expiration` catalog
  code), `TargetAmountAllowed` (`bool`), and `User` (typed `UserID`, zero
  for unauthenticated quotes). `pricingConfiguration` stays unparsed
  (complex object, no consumer demand yet).
- **First credentialed sandbox-live run recorded** (2026-10-17):
  `TestSandboxLive` green against `api.wise-sandbox.com` — `GetMe`
  (personal profile 200157260, "Franco Orozco"), `ListTransfers` (0
  transfers), and the `GetTransfer` skip path. Credentialed runs are
  key-gated (`WISE_SANDBOX_API_KEY`); keyless runs SKIP cleanly.
- **Five spec-vs-live assumptions settled** by the same probe session
  (evidence + procedure:
  `docs/status/2026-10-17_08-00_sandbox-lane-first-live-pass-ott-q4-flip-and-sca-automation.md`):
  `/v1/rates` array shape VERIFIED (current + historical pairs decode,
  `Time` non-zero); funding-error handling VERIFIED SDK-side
  (`FundTransfer` on a nonexistent transfer surfaces a typed 404); the
  statement `type` COMPACT/FLAT contract PARTIAL (both values accepted by
  the server; statement CONTENT is SCA-gated behind a SIGNATURE challenge
  in sandbox); `X-idempotence-uuid` on balance creation VERIFIED — the
  initially recorded sandbox lock (403 `non.existing.balance`) stopped
  reproducing within hours: creation round-trips for standard AND savings
  balances, and an identical `X-idempotence-uuid` replay returns the
  already-created balance; the
  statement `details.type` enum BLOCKED (same SCA gate). Residuals for
  the two SCA-gated assumptions are parked behind the sandbox web login.
- **Two live-only wire shapes recorded** in `docs/error-codes.md`: Wise
  also answers with a top-level-`code`-only error envelope
  (`{"code":"non.existing.balance"}`, no `errors[]` array) —
  `APIError.Message` renders the raw body there — and funding-404s arrive
  as `application/json` (the spec's `text/plain` contract applies to
  domain funding errors, not router 404s).
- **Permanent key-gated sandbox live tests** (`sandbox_live_test.go`):
  `TestSandboxLiveGetExchangeRate` (current + historical, timestamps
  decode), `TestSandboxLiveFundTransferNotFound` (typed 404),
  `TestSandboxLiveSCAChallengeShape` (403 + OTT headers + no token
  leak), `TestSandboxLiveGetOTTStatus` (2026Q4 surface: statement
  action, bounded validity, pending SIGNATURE challenge), and
  `TestSandboxLiveCreateBalanceIdempotent` (creation round-trip +
  idempotent replay). Credentialed runs are gated on
  `WISE_SANDBOX_API_KEY`; keyless runs skip cleanly.

### Changed

- **OTT surface rolled 2026Q3 → 2026Q4** (`ottAPIVersion` in `client.go`):
  the SCA one-time-token endpoints now call `/2026Q4/one-time-token/...`.
  Verified live 2026-10-16 with the first credentialed sandbox probe: the
  handler answers app-level `ott_not_found` on every served prefix
  (2026Q2..2027Q1) while unknown prefixes (`9999Q1`, `2027Q2`) get the
  router-level `Not Found` body — Q4 behaves identically to the known-good
  Q3. No wire-shape change; mock tests and doc references updated in
  lockstep. The 2027Q1 canonicalization (per the live spec's server URL)
  stays with the tracked spec-refresh item.

## [0.15.0] - 2026-10-17

### Added

- **Structured error surface** (`errors.go`): non-2xx responses no longer
  discard Wise's structured error envelope. `APIError.Details` carries every
  `errors[].code` / `errors[].message` entry in wire order, typed as
  `WiseErrorDetail{Code WiseErrorCode, Message string}`; `Message` keeps its
  historical flattened join byte-for-byte. `WiseErrorCode` is an open enum
  (14 documented codes from the spec census; unknown wire values pass
  through), matchable three ways: `errors.AsType` for the typed error's
  fields, `errors.Is(err, wise.ErrX)` for the 11 curated wave-1 code
  sentinels (`ErrNotValid`, `ErrInvalidValue`, `ErrParameterMissing`,
  `ErrParameterInvalid`, `ErrInvalidRequest`, `ErrUnauthorized`,
  `ErrForbidden`, `ErrResourceNotFound`, `ErrOperationNotSupported`,
  `ErrRateLimitExceeded`, `ErrSystemError`) — wrap-proof through any
  `fmt.Errorf("%w")` chain — and `APIError.HasCode` for everything else.
  `ErrorContext()` now includes the first granular code as `wise_code`.
- **`BadRequestError`** (`wise.bad_request`): HTTP 400 responses are now a
  first-class typed error (promoted Rejection family, non-retryable) instead
  of a bare `*APIError`; Wise's granular reason codes arrive in `Details`.
- **`docs/error-codes.md`**: reference for every granular code — sentinel,
  typical HTTP status, retry guidance, and matching recipes.
- **Central, named error catalog** (`errors.go`): every error code the SDK
  emits is a named constant (51 domain codes alongside the seven typed-error
  codes) — call sites reference the constant, tests pin the wire value. The
  four response-shape sentinels are exported (`ErrEmptyRateList`,
  `ErrAccountIdentificationCardinality`, `ErrOTTAlternativesShape`,
  `ErrTransferRefundAmountMissing`), declared centrally with the `error`
  interface type, and always returned wrapped so consumers can match them
  with `errors.Is`. `fetchByID` now takes the named invalid-request code
  instead of assembling `"wise."+resource+".invalid_request"` at runtime —
  the runtime assembly had left `wise.user.invalid_request` invisible to
  every literal grep and absent from any catalog. Pinned by
  `TestErrorCodesUniqueAndWellFormed`, `TestSentinelsStayInterfaceTyped`,
  and `TestSentinelsMatchThroughProductionWraps`.
- `checks.anchor-check` flake check and `nix run .#anchor-check`
  (`scripts/anchor_check.py`): the living-docs line-anchor gate. Every
  `` `Symbol` (`file.go:NN`) `` reference in README/FEATURES/TODO_LIST/
  ROADMAP/AGENTS/CONTRIBUTING + top-level `docs/*.md` must still land —
  the symbol on the cited line (the error reports where it moved, preferring
  the `func` declaration), bare refs need file + range + non-blank. The
  first sweep found and fixed 16 drifted FEATURES.md anchors (4 blank-line,
  12 symbol-moved). Scope is deliberately living docs only: everything under
  docs/status, docs/planning, docs/reviews and the archived trees is a
  point-in-time record. Wired into the pre-release chain after doc-verify;
  `--self-test` covers the four drift classes.
- `checks.linter-allowlist` flake check: the enabled set in `.golangci.yml`
  must equal the curated 108-linter allowlist pinned in the check (buildflow's
  auto-configure re-added `lll` twice on 2026-10-16 alone; the curated-list
  policy is now a gate instead of memory). Negative-tested with a deliberate
  `lll` re-add.
- README "Dependency Injection & Health Checks" section: a compile-verified
  samber/do v2 composition root with the two-line `healthAdapter` bridging
  the SDK's `Health` readiness probe into `do.HealthcheckerWithContext`
  (snippet built against v0.13.0 and master; a first draft that parsed
  nowhere is exactly why the compile rule exists).
- `.markdownlint.json` (MD013 off) so on-demand markdownlint runs surface
  real issues (broken references, duplicate headings) without fighting the
  repo's long-line style; dprint stays the formatter.
- `checks.script-fixtures` flake check: `scripts/negative_fixtures.py` runs
  9 negative scenarios against the two Python gates — pin-sync (ok /
  stale-lock / tag-mismatch / missing-input / unpinned) and spec-drift
  (broken-JSON / missing-endpoint / `--fail-on-drift` / warn-only) — each
  asserted on exit code AND an output substring. Hermetic: every case passes
  `--offline` or `--spec-file`; fixture go.mod files are generated into a
  tempdir because committed ones trip buildflow's go-mod-tidy detection.
- `docs/bench/2026-10-16_v0140_baseline.txt` — benchstat baseline cut at the
  v0.14.0 tag (six `-count 1` captures); the new comparison target per
  `docs/bench/README.md`.
- A `pin-sync` CI job running `nix run .#pin-sync` — the network half of the
  dependency-pin gate (the hermetic `checks.pin-sync` inside
  `nix flake check` verifies pin shape only; the job resolves each `go.mod`
  version tag on GitHub and asserts it points at the flake `rev`).

### Changed

- Coverage floor single-sourced: ci.yml carries THE floor (92.0) and the
  flake test check reads it from there at check time;
  `checks.coverage-floor-parity` now enforces the shape (exactly one floor
  in ci.yml, zero hardcoded in flake.nix) instead of comparing two copies.
- `Describe("Health")` pins the typed-error contract: a 429 surfaces
  `*RateLimitError` (reachability proven under throttling), a bad key
  surfaces `*AuthError`, and a retry-exhausted 5xx surfaces the typed
  `*ServerError` through the `ErrExhausted` chain.
- `scripts/spec_drift.py` hardening: an extraction-floor guard fails the
  check when fewer than 40 resolved endpoints are extracted (the silent
  call-shape/regex-rot class), and the flake app sets
  `PYTHONDONTWRITEBYTECODE=1`.

### Breaking changes and migration

The breaking surface is the error hierarchy only — no endpoint, method
signature, or type anywhere else changed. All three rows have mechanical
migrations:

| v0.14.0                      | v0.15.0                                                                                                                                              | Migration                                                                                                                                                                                                                                     |
| ---------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| HTTP 400s surfaced as bare `*APIError` | 400s surface as `*BadRequestError` (`wise.bad_request`, Rejection family, non-retryable)                                                   | Change `errors.AsType[*wise.APIError]` to `errors.AsType[*wise.BadRequestError]`. The promoted surface is identical (`StatusCode`, `Message`, `Body`, `Headers`, `Details`, `HasCode`, `ErrorContext`), so the handler body does not change.   |
| Granular 400 reason codes were only visible by parsing the raw body    | Wise's structured envelope is retained in `APIError.Details` (`[]WiseErrorDetail{Code WiseErrorCode, Message string}`, wire order; `Message` byte-identical to before) | Delete manual body-JSON parsing; read `Details` (or the unchanged `Message`). The first granular code also lands in `ErrorContext()` as `wise_code` for log pipelines.                                                                        |
| Branching on a wire code meant extracting a type first                 | 11 curated wave-1 codes match by value: `errors.Is(err, wise.ErrX)` works through any `fmt.Errorf("%w")` wrap chain and through every typed subtype    | Replace message/substring matching with the sentinels (`ErrNotValid`, `ErrInvalidValue`, `ErrParameterMissing`, `ErrParameterInvalid`, `ErrInvalidRequest`, `ErrUnauthorized`, `ErrForbidden`, `ErrResourceNotFound`, `ErrOperationNotSupported`, `ErrRateLimitExceeded`, `ErrSystemError`); codes without a sentinel go through `HasCode` on the extracted type. |

```go
// Before (v0.14.0): a 400 arrived here.
if apiErr, ok := errors.AsType[*wise.APIError](err); ok {
    fmt.Println(apiErr.StatusCode)
}

// After (v0.15.0): 400s are a distinct type; the promoted surface is the same.
if br, ok := errors.AsType[*wise.BadRequestError](err); ok {
    fmt.Println(br.StatusCode, br.Details)
}

// Curated wire codes match by value, wrap-proof — preferred where one exists:
if errors.Is(err, wise.ErrNotValid) {
    fmt.Println("wise rejected a value; fix the request, do not retry")
}
```

Unchanged: every other status's type (`AuthError`, `NotFoundError`,
`RateLimitError`, `ServerError`, `SCAChallengeError`, bare `*APIError` for
the remaining statuses), all endpoint signatures, and the flattened
`Message` byte-for-byte. Reference: `docs/error-codes.md` and the README
error-handling decision tree.

## [0.14.0] - 2026-10-16

### Added

- `OneTimeToken` — the SCA one-time token (OTT) is now a distinct type.
  `wise.NewOneTimeToken` validates (rejects blank, never trims),
  `IsZero()` reports absence, and every OTT-taking surface is typed:
  `GetOTTStatus`, `TriggerOTT`, `VerifyOTT`, `ClearSCAChallenge`,
  `WithSCAApprovalToken`, and `SCAChallengeError.TwoFAApprovalToken`.
  An OTT can no longer be accidentally passed where an OTP code, an API
  key, or any other string is expected (breaking — see migration note).
- `OTTStatus.ActionType` is now the open-enum type `OTTAction`
  (was a bare `string`).
- Tokenless-SCA contract pinned: a 403 with the verdict header but no
  `x-2fa-approval` OTT (Wise's PSD2 flavor, live 2026-10-16) yields an
  `*SCAChallengeError` whose `TwoFAApprovalToken()` is zero and whose
  context reports `approval_token_issued=false` (new test).
- Fuzz corpus seeds checked in under `testdata/fuzz/` for the webhook-key,
  webhook-signature, and exchange-rates fuzz targets, plus a new
  `FuzzParseWiseDate` target pinning the date parser's contract.
- `docs/bench/README.md` — benchmark conventions, how to rerun and compare
  against the committed benchstat baseline.
- `checks.coverage-floor-parity` flake check: fails `nix flake check` when the
  coverage floor differs between the flake test gate and the CI coverage gate
  (negative-tested with a deliberate mismatch).
- Gitleaks and codespell configs (`.gitleaks.toml`, `.codespellrc`): the
  vendored Wise OpenAPI snapshot's documentation fixtures (example tokens,
  keys, JWTs — 30 false positives) are allowlisted, `unparseable` is pinned as
  the repo spelling, and historical/vendored doc trees are skipped. Both tools
  plus markdownlint-cli joined the dev shell and verify clean.
- `nix run .#spec-drift` (`scripts/spec_drift.py`): extracts every
  `(method, path)` the SDK calls from the Go sources and structurally matches
  them against the live Wise spec bundle; wired into the pre-release chain
  before apidiff. Its first run caught a live spec roll (2026Q3 → 2027Q1,
  188 vs 173 vendored paths) and the removed profile-keyed account-details
  read (see the breaking change below) on the day it was written.
- `ExampleClient_GetTransfer` and `ExampleClient_ListTransfers` godoc
  examples (compile-only, repo convention) — the single most-used read
  method previously had no example, the vacuum behind a months-long broken
  consumer snippet (2026-10-16 incident; AGENTS.md now carries the
  compile-snippets-against-the-pinned-tag rule).
- Transfer-category live re-audit recorded at
  `docs/reviews/2026-10-16_transfer-category-reaudit.md` (true category
  ~15 operations; originator transfers are a dedicated
  `third-party-transfers` family, not a `POST /transfers` variant).
- `ListTransferPayments` — the completed funding payments of a transfer
  (`GET /v1/transfers/{id}/payments`), completing the transfer category's
  payment-side reads.
- `GetUSCombinedReceipt` (`GET /v1/transfers/{id}/us-combined-receipt.pdf`)
  and `GetTransferNOC` (`GET /v1/transfers/{id}/documents/noc`, the Indian
  FIRC no-objection certificate) — raw-bytes downloads alongside the existing
  receipt and payout-info endpoints.
- `CreateThirdPartyTransfer` / `GetThirdPartyTransfer` — originator transfers
  (`POST|GET /v1/profiles/{id}/third-party-transfers`): money moved on behalf
  of a named third party, funded through your own quote. The originator block
  is a typed PRIVATE/BUSINESS oneOf (`Originator`, `OriginatorLegalEntityType`,
  `OriginatorName`, `OriginatorAddress`), `OriginalTransferID` is the
  idempotency key, and response amounts parse as `Money`.
- Typed webhook payloads for the transfer events: `transfers#active-cases`
  (`TransferActiveCases`, case list normalized to nil when absent) and
  `transfers#refund` (`TransferRefund`, refund amount as `Money`; a missing
  amount is surfaced as corruption instead of a silent zero).

### Changed

- **Breaking / migration:** `GetBankAccountDetails` migrated to Wise's 2027Q1
  surface — `GET /balances/account-details/{id}`, keyed by the new
  `AccountDetailsID` brand (`NewAccountDetailsID`), replacing the removed
  `GET /v1/profiles/{profileId}/account-details` (live 404 since the roll,
  probed 2026-10-16). The response `identification` is now a typed oneOf
  (BE IBAN / GB sort-code pair / US routing pair) with the
  exactly-one-member invariant enforced as a corruption error. The vendored
  OpenAPI snapshot was re-vendored (173 → 188 paths) and the spec-conformance
  floors re-baselined; `nix run .#spec-drift` is exit 0 again.
- **Breaking / migration:** wrap OTT strings in `wise.OneTimeToken(...)` (or
  validate with `wise.NewOneTimeToken`) at the five typed surfaces above;
  `ActionType` comparisons against string literals still compile via untyped
  constants, but typed variables need `wise.OTTAction(...)`. Unaffected:
  constructing an OTT from `SCAChallengeError.TwoFAApprovalToken()` and
  passing it straight to the OTT endpoints or `WithSCAApprovalToken` — that
  flow compiles unchanged. Review companion:
  `docs/reviews/2026-10-16_sca-auth-data-model.html`.
- README error-handling example no longer prints the raw OTT (reports only
  whether one was issued), matching the SDK's own secrecy contract.
- README gained an SCA endpoint matrix (statements + `FundTransfer` are the
  SCA set; protection follows the profile's registered region, not the token
  type), a transfer `TransferStatus` lifecycle section, and a Dependency
  Injection & Health Checks section with a compile-verified samber/do v2
  recipe.
- `lll` removed from the curated linter list AGAIN: a post-d8e28b5
  auto-configure sweep re-added it (14 findings, all pre-existing lines).
- Coverage floor raised from 90% to 92% (measured 92.8%), enforced identically
  by the flake check and the CI coverage gate.
- CI's nix job now runs the release-notes check (`nix run .#release-notes-check`)
  alongside `nix flake check` (which already covers the markdown Go-snippet
  gate).
- Internal type tightening: the webhook event decoder and its helpers take
  `WebhookEventType` instead of a bare string, and the account-requirements
  get/refresh error-label verbs are typed constants. No public API change;
  error messages are byte-identical (pinned by tests).
- README fenced Go blocks verified identifier-by-identifier against
  `types.go` (33 blocks, 2026-10-16 sweep): fixed the quick-start's
  loop-scoped `balances` bug and a never-introduced `profile` identifier.
  The parse-shape gate (`checks.md-go-snippets`) does not catch wrong
  identifiers — this was the identifier-level pass.
- `docs/bench/README.md` rerun instructions verified by execution: the old
  single `go test -count 6` command fails against the Ginkgo `-count>1` ban,
  so the documented capture is now six separate `-count 1` invocations
  (benchstat comparison re-run end to end, exit 0).

### Fixed

- The "93.1%" coverage figure recorded 2026-10-07 never existed in any
  committed tree: measurement across the day's commits shows the white-box
  test batch (`5e7430b`) took coverage 90.5% → 92.8%, where it has stayed
  through HEAD under both plain and race/atomic modes. No coverage was lost;
  docs now carry the real number.
- Eight drifted `file.go:NN` evidence anchors in the FEATURES.md client-core
  table re-verified against the actual declarations (the anchor-drift class
  is now an AGENTS.md gotcha: doc-verify gates counts, not line anchors).
- One real typo in AGENTS.md ("re-declares" → "redeclares"), caught by the
  newly installed codespell.

## [0.13.0] - 2026-10-07

### Added

- `RequestLog.RetryAfterDelay`: when the retry loop delays because Wise answered
  a 429 with a `Retry-After` hint, the client emits one extra `LogRequest` entry
  describing that decision — `Status` 429, the honored wait in both `Duration`
  and `RetryAfterDelay`, and empty `Method`/`URL` (no exchange happened). Purely
  additive: a request without a usable hint (including `Retry-After: 0`) emits no
  delay entry, and existing entries are unchanged.
- `checks.pin-sync` (hermetic) and `nix run .#pin-sync` (network): assert every
  in-house dependency is pinned in `flake.nix` to the exact commit of the
  version `go.mod` requires, resolving the tags remotely to catch a stale pin.
- Repository quality gates, no public API changes beyond the field above: a
  one-command `nix run .#pre-release` release gate (dirty-tree check, build,
  vet, race tests, lint, `nix flake check`, `doc-verify`, `release-notes-check`,
  `pin-sync`, `apidiff`, with an optional `--shuffle` loop);
  `nix run .#release-notes-check` for split code spans and repo-relative links
  in `docs/releases/*.md`; a `checks.md-go-snippets` flake check that
  parse-checks every fenced Go block in README and `docs/**`; and a
  `meta.description` on each flake app.

### Changed

- Dependency flake pins realigned to `go.mod` and switched to commit SHAs
  (`go-branded-id` v0.7.0, `go-error-family` v0.11.0, `go-retry` v0.7.1). The
  inputs previously pointed at annotated *tag-object* IDs, and
  `go-branded-id`/`go-error-family` had slipped two and one minor versions
  behind `go.mod`, so `nix flake check` vendored older dependencies than
  `go test` used — the split-brain the new `pin-sync` gate now makes visible.
- `doc-verify` now also gates the latest release-notes client-method count; the
  OpenAPI spec-conformance coverage guard asserts its floors in `TestMain` after
  the suite completes, making it shuffle-proof; test coverage rose to 93.1%
  (floor 90.0).

### Fixed

- Retry-After delay-entry coverage: a regression now pins that two consecutive
  429s carrying a `Retry-After` hint emit exactly two delay-decision entries
  (the `Retry-After: 0` no-entry case was already pinned).
- CONTRIBUTING documents `--shuffle` on tag day and the flake-pin invariant
  (a `go.mod` version bump must update the matching input `rev` in the same
  change).

## [0.12.0] - 2026-10-07

### Added

- `StatementType` (COMPACT / FLAT) with `StatementTypeCompact` and
  `StatementTypeFlat` constants for the balance-statement `type` query
  parameter, plus spec-native `DetailType` constants (CARD, DEPOSIT,
  MONEY_ADDED, DIRECT_DEBIT, ACQUIRING_PAYMENT, CARD_CASHBACK).
- `CreateBalanceRequest.IdempotencyKey`: optional caller-supplied
  `X-idempotence-uuid` value. The header is required by Wise on balance
  creation; when the field is empty the SDK generates a fresh v4 UUID
  per call.
- An automated OpenAPI spec-conformance gate: every mock exchange in the
  test suite is validated against the vendored Wise OpenAPI 3.1 snapshot
  (`docs/reviews/wise-api-openapi.json`) for route, parameter, header,
  and response-schema conformance.
- `wise.Version` constant (`"0.12.0"`): lets consumers identify
  and report the SDK version they run (e.g. inside a User-Agent string
  via `WithUserAgent`).
- Webhook-signature verification is pinned to Wise's published test
  vector (byte-exact sandbox signing key, payload, and signature from
  `transferwise/digital-signatures-examples`), covering both the verify
  and tamper paths.
- A private vulnerability-reporting policy (`.github/SECURITY.md`):
  GitHub security advisories, scope, and a 7-day triage commitment.

### Changed

- **Breaking:** `ListTransactionsRequest.Type` and
  `GetStatementRequest.Type` are now `StatementType` instead of
  `DetailType`. The wire contract accepts only COMPACT/FLAT on the
  statement endpoints; transaction-type values (CARD_PAYMENT etc.)
  belong to response classification and were rejected by the API.
  Replace `Type: wise.DetailTypeX` with `Type: wise.StatementTypeFlat`
  (or `StatementTypeCompact`).
- **Breaking:** transfer idempotency keys and remaining webhook/profile
  identifiers are branded. `CreateTransferRequest.CustomerTransactionID`,
  `ValidateTransferRequirementsRequest.CustomerTransactionID`, and
  `Transfer.CustomerTransactionID` are now `CustomerTransactionID`
  (construct with `wise.NewCustomerTransactionID`); `OTTStatus.UserID` is
  now `UserID` and `WebhookResource.ProfileID` is now `ProfileID`. Unwrap
  values with `.Get()` as with the other branded IDs. CreateTransfer now
  validates the idempotency key through the shared require-ID guard.
- The retry executor is now [go-retry](https://github.com/larsartmann/go-retry)
  v0.6.0 (in-house, zero-dependency) instead of `failsafe-go`. Retry
  classification is unchanged (429/5xx/network retry; auth, not-found, SCA,
  and other client errors fail immediately), and exhausted retries still
  surface the final typed error — `errors.AsType` reaches `*RateLimitError` /
  `*ServerError` through go-retry's `ErrExhausted` chain. New: Wise's
  `Retry-After` hint (delta-seconds or HTTP-date) is honored as the retry
  delay, capped at the `WithRetry` max delay. `WithRetry(maxRetries, min, max)`
  keeps its semantics.
- Test and CI hardening, no public API changes: statement download tests
  assert content types exactly (PDF byte-for-byte; XLSX via the canonical
  OOXML MIME type); gofumpt and govulncheck are version-pinned in CI (no
  `@latest`); a warn-not-fail `erraudit` job checks coded-error hygiene;
  the flake check now enforces the same 90% coverage floor as CI; the
  apidiff app pins gorelease instead of floating `@latest`; doc-verify
  fails on empty count-claim extraction; and the `//nolint:branching-flow:`
  structure-linter directives are exempted from nolintlint (they are
  load-bearing).
- The webhook subscription endpoints now call the `2026Q4` surface
  (`/2026Q4/profiles/{profileId}/subscriptions`), live-verified on
  2026-10-05. The SCA one-time-token endpoints stay on `2026Q3` because
  their Q4 surface could not be verified (probe-blind: 404 on every
  prefix, including the known-good Q3). The two version constants
  (`webhookSubscriptionsAPIVersion`, `ottAPIVersion`) roll over
  independently.

### Fixed

- `GetExchangeRate` now parses the documented array response shape.
  The legacy single-object shape is still tolerated without a second
  request, and the entry matching the requested currency pair wins.
  Empty rate lists surface as corruption instead of a zero-valued rate.
- Timestamp parsing accepts Wise's no-millis numeric-zone shape
  (`2026-10-07T00:17:01+0000`, live `/v1/rates` `time` field), which
  RFC3339 parsers reject and which broke exchange-rate mapping in
  production on 2026-10-07.
- `CreateBalance` sends the required `X-idempotence-uuid` header; calls
  without an explicit key previously failed against the live API with a
  missing-parameter error.

## [0.11.0] - 2026-09-14

### Added

- Strong Customer Authentication one-time-token (OTT) endpoints on the
  quarterly versioned surface (`/2026Q3/one-time-token/...`, personal API
  token): `GetOTTStatus` (challenge list, validity, action type), `TriggerOTT`
  and `VerifyOTT` per phone channel (sms/whatsapp/voice), and the
  `ClearSCAChallenge` convenience that triggers, asks a code provider for the
  OTP, verifies, and repeats until every required challenge is passed.
  Typed `OTTStatus`/`OTTChallenge`/`OTTChallengeView`/`OTTChannel` results;
  challenge alternatives decode leniently (object or string form) because the
  OpenAPI spec leaves their item shape untyped. PIN-over-JWE verification is
  out of scope; a challenge no phone channel can clear surfaces as a
  Rejection naming the available types.
- Profile-level webhook subscription management: `CreateProfileWebhookSubscription`,
  `ListProfileWebhookSubscriptions`, `GetProfileWebhookSubscription`, and
  `DeleteProfileWebhookSubscription` (204 delete) against the quarterly
  versioned surface (`/2026Q3/profiles/{profileId}/subscriptions`). Typed
  `WebhookSubscription` result (UUID-branded `WebhookSubscriptionID`,
  `WebhookDelivery`, `WebhookCreator`, `WebhookScope`), validated
  `CreateWebhookSubscriptionRequest` (HTTPS-only delivery URL), and the
  `WebhookEventType` open enum with the 33 documented event constants.
  Application-level subscriptions stay deferred (client-credentials token
  story — see ROADMAP).
- Typed webhook event decoding: `ParseWebhookEvent` decodes the delivery
  envelope (tolerant `sent_at` parsing; unknown event types pass through with
  the payload left raw) and typed accessors decode the high-value payloads —
  `WebhookEvent.TransferStateChange`, `WebhookEvent.TransferPayoutFailure`,
  and `WebhookEvent.BalanceCredit` (with `Money` conversion). Malformed
  envelopes/payloads are corruption-classified (`wise.webhook.decode`).
- `WithUserAgent` client option: sets a custom `User-Agent` header on every
  outgoing request (Wise asks integrations to identify themselves); defaults
  to the SDK's own agent string.
- `Profile.UserID` and `Profile.PublicID`: the user ID and public ID fields
  returned by the profiles endpoints, now surfaced on the parsed `Profile`.
- Client concurrency pinned by test: a shared `*Client` serves parallel
  requests (headers, correlation IDs, response decoding) safely under
  `-race`.

### Changed

- `SCAChallengeError.Error()` no longer embeds the raw one-time token: error
  strings are the surface most likely to end up in logs, and the OTT
  authorizes the challenge. It still reports `approval_result` and whether a
  token was issued; the value is available via `TwoFAApprovalToken()`. The
  "approve the challenge in the Wise app" wording (no such screen exists —
  verified live 2026-09-14) now points at the one-time-token endpoints and
  viewing a statement on wise.com.
- Internal, no public API or error-message changes: the shared fetch-by-ID
  helper takes branded IDs directly and routes through `requireID`
  (callers no longer unwrap `.Get()` themselves); mapper errors carry the raw
  offending values; `SCAChallengeError` gained an error context; benchmarks
  for the hot mappers and parsers (`bench_test.go`) and raw wire-format
  round-trip tests (`internal/raw`) lock the serialization contract.

## [0.10.0] - 2026-09-13

### Added

- `GetTransferReceipt(transferID)` (`GET /v1/transfers/{transferId}/receipt.pdf`):
  download the branded confirmation receipt for a paid-out transfer as raw
  PDF bytes. Wise answers 404 until the transfer reached the
  `outgoing_payment_sent` state, so `*NotFoundError` means "no receipt
  (yet)", not a hard failure. Not SCA-protected.
- `GetTransferPayoutInfo(transferID)`
  (`GET /v1/transfers/{transferId}/invoices/bankingpartner`): banking-partner
  payout information — processor, delivery mode, partner reference, and the
  SWIFT MT103 message (`*string`, nil for non-SWIFT corridors) as
  `*TransferPayoutInfo`. Accounting-grade proof-of-payment retrieval.

### Changed

- Go toolchain requirement bumped to **1.26.7** (`go.mod` `go` directive,
  commit `14523ae`); nix flake inputs pinned and CI workflow file refreshed
  (the workflow itself remains disabled on GitHub).

## [0.9.0] - 2026-08-21

> **Behavior changes** — review before upgrading:
>
> - **Retry exhaustion returns the final attempt's typed error** instead of an
>   opaque "retries exceeded" wrapper. Code that string-matched the wrapper
>   must switch to `errors.As`/`errors.Is` on `*RateLimitError` /
>   `*ServerError` (details under Fixed).
> - **`GetBalance` reads the direct per-balance endpoint** instead of scanning
>   `ListBalances`. Hidden and invested balances — filtered out by the old
>   list-based path — are now retrievable individually (details under Changed).

### Added

- `FundTransfer` (`POST /v1/profiles/{profileId}/transfers/{transferId}/payments`):
  fund a created transfer from the profile's Wise balance, the final step of
  the core transfer flow. Returns `*FundTransferResult` with typed
  `FundingType`, `FundingStatus`, and `FundingErrorCode` (open enum, all 17
  documented codes as constants). A declined funding (e.g. insufficient
  balance) is a rejected *result*, not an error; `BalanceTransactionID`
  identifies the debit applied to the balance. SCA-protected for UK/EEA
  profiles.
- `MissingTransferDetails(requirements, req)`: cross-reference a
  transfer-requirements response against a prepared `CreateTransferRequest` to
  learn which required fields are still unsatisfied before spending a
  `customerTransactionId`. Select fields are checked against their allowed
  values; keys outside the typed request surface are reported explicitly.
- `GetQuoteAccountRequirements` (`GET /v1/quotes/{quoteId}/account-requirements`):
  the recipient fields required for an authenticated quote's currency corridor,
  one dynamic form per payout route (`AccountRequirement`). Bridges quotes to
  `CreateRecipientRequest` (route Type + Details keys). Sends
  `Accept-Minor-Version: 1` per Wise's recommendation for new integrations.
- `RefreshQuoteAccountRequirements` (`POST /v1/quotes/{quoteId}/account-requirements`):
  the second pass of the recipient requirements flow. When a returned field is
  flagged `RefreshRequirementsOnChange`, submit the in-progress recipient form
  with that field updated and Wise returns the revised field set for the route
  (e.g. selecting `legalEntityType` reveals entity-type-specific fields). The
  partial form is validated client-side (quote ID, currency, route type, at
  least one Details key) and unset fields are omitted from the wire body.
- `GetMe` / `GetUser` (`GET /v1/me`, `GET /v1/users/{userId}`): identity
  reads for the token owner, with typed `UserID` and full personal-details
  mapping (DOB parsed as UTC date; nullable details/address preserved).
- `GetStatement` file download (statement files): download a balance statement as raw bytes
  in CSV, PDF, XLSX, CAMT.053 XML, MT940, or QIF via a new binary-response
  path (`getRaw`). Unknown formats and intervals beyond Wise's 469-day
  statement limit are rejected client-side (split longer periods into
  multiple requests); the interval and currency rules otherwise mirror
  `ListTransactions`. `Locale` (optional 2-character language code)
  localizes the statement.
- `CreateBalance` (`POST /v4/profiles/{id}/balances`): open a new STANDARD or
  SAVINGS balance (savings name enforced client-side).
- `GetTotalFunds` (`GET /v4/profiles/{id}/total-funds/{currency}`): the
  profile's Worth and Available Money per currency.
- MCA and bank details: `GetMultiCurrencyAccount` (with the account's own
  RecipientID for top-ups via transfer) and `GetBankAccountDetails` (every
  receiving details set with LOCAL/INTERNATIONAL receive options and their
  display text).
- `AccountID` branded type: `MultiCurrencyAccount.ID` is now strongly typed
  (construct with `NewAccountID`, unwrap with `.Get()`), keeping the
  multi-currency-account ID space distinct from `RecipientID` and other
  int64 IDs at compile time.
- `wise.HeaderDeliveryID`: the `X-Delivery-Id` webhook header name as a
  constant, for idempotent webhook processing alongside
  `wise.HeaderWebhookSignature`.
- `ListCurrencies` (`GET /v1/currencies`): public reference data for
  currency pickers (code, symbol, name, country keywords, decimal support).
- Webhook signature verification: `ParseWebhookPublicKey` (parse the
  per-subscription PEM key once at startup) + `VerifyWebhookSignature`
  (accept/reject per delivery) for Wise's `X-Signature-SHA256` RSA-SHA256
  scheme, with README security guidance.
- Observability: `WithLogger` (per-attempt RequestLog with method, URL,
  status, duration, 1-based attempt number — retries visible) and per-request
  correlation IDs via `WithRequestCorrelationID(ctx, id)` (derives a context
  whose requests carry their own `X-External-Correlation-Id`, overriding the
  client-wide `WithCorrelationID` value — one traceable ID per logical
  operation on a shared client). README documents the observability patterns.
- mTLS documentation: README section showing the `WithBaseURL` +
  `WithHTTPClient` transport pattern for Wise's client-certificate endpoints
  (`api-mtls.wise.com`) — no new API surface needed, the existing options
  compose cleanly.
- Error-path BDD coverage for every write endpoint plus `GetTransfer` and
  `ListRecipients`: 400 validation, 401, 404, 409 conflict,
  SCA-403 (`*SCAChallengeError` with one-time token), and
  429-with-`Retry-After`/`X-Rate-Limited-By` exhaustion. Plus table-driven
  unit tests for all three `validate()` functions (transfer, quote,
  transfer-requirements) covering the missing-field and amount/currency
  mismatch matrices, asserting Rejection classification.

### Changed

- Internal deduplication, no public API or error-message changes: all 22
  branded-ID guards now go through one `requireID` helper (replacing the
  per-endpoint `x.Get() == 0` rejection blocks and the one-off
  `errTransferIDRequired`), the transfer endpoints map responses through one
  `toTransfer` wrapper, and `CreateTransferRequest.detailsWire` renders via
  `TransferRequirementsDetails.toWire` so the details wire keys have a single
  spelling.

- `GetBalance` (`GET /v4/profiles/{id}/balances/{id}`) now queries the direct
  per-balance endpoint instead of scanning `ListBalances`. Consequence:
  balances with `Visible: false` or a non-`NOT_INVESTED` investment state —
  which the list endpoint filters out and the old scan therefore never
  returned — are retrievable individually. `ListBalances` keeps its
  visible/non-invested filtering; only the single-balance read changed.

### Fixed

- Exhausted retries now surface the typed error of the final attempt. When
  the retry policy gave up on 429/5xx responses, failsafe-go's opaque
  `retries exceeded` wrapper replaced the classification — consumers never
  saw `*RateLimitError` (with `Retry-After`) or `*ServerError`, losing
  `IsRetryable`/`ErrorFamily` semantics. `doRequest` now classifies the last
  response carried by the exceeded-retries error.

## [0.8.1] - 2026-08-21

### Fixed

- Outgoing query timestamps are normalized to UTC `Z` format. `ListTransfers`
  (`createdDateStart`/`createdDateEnd`), `ListTransactions`
  (`intervalStart`/`intervalEnd`), and exchange-rate lookups (`time`) previously
  formatted caller-local `time.Time` values with their zone offset (e.g.
  `+02:00`), which Wise rejects with HTTP 422 `wrong.date.format`. Live
  regression 2026-08-19..21: every bank-sync Wise transfers call failed for
  ~2.5 days because `To: time.Now()` carried CEST. New `formatWiseTimestamp`
  mirrors `parseWiseTimestamp` for the wire-out side.

## [0.8.0] - 2026-08-20

### Added

- `Transfer.SourceAccount` (`*BalanceID`): the balance a transfer debits, when
  Wise reports `sourceAccount`. `mapTransfer` previously parsed the wire field
  and discarded it, leaving consumers to attribute transfers by source
  currency — ambiguous whenever a profile holds multiple same-currency
  balances. Nil preserves an omitted wire value.
- `CancelTransfer` (`PUT /v1/transfers/{id}/cancel`): cancel a transfer before it
  is processed. Cancellation is final; the API rejects cancellations of
  transfers in `funds_converted` or later states with 409.
- `GetDeliveryEstimate` (`GET /v1/delivery-estimates/{id}`): live expected
  delivery time for a transfer, with an optional IANA `timezone` query
  parameter for the formatted estimate text.
- `ValidateTransferRequirements` (`POST /v1/transfer-requirements`): discover
  the dynamic transfer-detail fields required for a quote + recipient
  combination before creating the transfer. Introduces
  `ValidateTransferRequirementsRequest`, `TransferRequirement` (dynamic form),
  `TransferRequirementForm`, `TransferRequirementField`, and
  `TransferRequirementValue`. Fields flagged `RefreshRequirementsOnChange` mean
  the validation must be repeated once populated.
- `Quote` expansion: `paymentOptions` (per pay-in/pay-out combination fee
  breakdown, source/target amounts, estimated delivery, `PayInProduct`,
  `FeePercentage`), `notices` (user-facing messages; a BLOCKED notice means the
  quote must not be used), `RateType` (FIXED/FLOATING), `ProvidedAmountType`,
  `GuaranteedTargetAmountAllowed`, `GuaranteedTargetAmount`.
- `parseWiseTimestamp` now also accepts Wise's delivery-estimate layout
  (`2006-01-02T15:04:05.000+0000`).
- `GetProfile` (`GET /v2/profiles/{id}`): retrieve a single profile by ID.
- `GetExchangeRate` (`GET /v1/rates`): current and historical exchange rates between two currencies.
- `GetTransfer` (`GET /v1/transfers/{id}`): retrieve a single transfer by ID.
- Quotes API: `CreateUnauthenticatedQuote`, `CreateQuote`, and `GetQuote` (`/v3/quotes`).
  Introduces `QuoteID` (UUID string), `Quote`, `CreateQuoteRequest`, `PayIn`/`PayOut` enums,
  and `QuoteStatus`.
- Recipients API: `ListRecipients`, `GetRecipient`, and `CreateRecipient`
  (`/v1/accounts`, `/v2/accounts`). Introduces `Recipient`, `CreateRecipientRequest`,
  and `ListRecipientsRequest`.
- Transfers API: `CreateTransfer` (`POST /v1/transfers`). Introduces
  `CreateTransferRequest` with idempotency key and optional transfer details.
- Generic HTTP request helper (`Client.request`/`Client.doRequest`) supporting POST bodies,
  enabling all write operations while preserving retry, header, and error handling behaviour.
- `fetchByID` helper to eliminate duplicated get-by-ID boilerplate.
- Comprehensive API implementation plan at `docs/planning/2026-08-19_wise-api-full-implementation-plan.md`
  with Pareto prioritisation and dependency graph derived from the full Wise Platform API reference.

## [0.7.0] - 2026-08-19

### Added

- `ListTransfers` (`GET /v1/transfers`): transfer history with automatic pagination (100/page until a short page), `createdDateStart`/`createdDateEnd` and status filters. Not SCA-protected and available to personal API tokens in all regions — the reliable source for outgoing transfer history, unlike balance statements.
- `Transfer` result type with branded `TransferID`/`RecipientID` identifiers, `TransferStatus` open string enum with documented lifecycle constants, source/target `Money` amounts, exchange `Rate`, `Reference`, `CustomerTransactionID`, and `HasActiveIssues`.
- Tolerant `Created` timestamp parsing (RFC3339 and Wise's space-separated format; zoneless values interpreted as UTC).

## [0.6.1] - 2026-08-19

### Fixed

- **Retracted v0.6.0.** It was tagged on a pre-merge lineage missing the v0.5.2/v0.5.3 fixes (balances `types` parameter, Corruption classification); v0.6.1 is the same SCA feature on the integrated lineage.

## [0.6.0] - 2026-08-19

### Added

- **SCA (Strong Customer Authentication) support.** Wise answers SCA-protected endpoints (balance statements for UK/EEA profiles among them) with HTTP 403 and an EMPTY body — the verdict and the one-time token live in the `x-2fa-approval-result` / `x-2fa-approval` response headers, which the client previously discarded. Now:
  - `APIError.Headers` carries the response headers on every API error.
  - A 403 carrying Wise's two-factor headers is classified as the new `*SCAChallengeError` (error code `wise.sca_challenge`, family Rejection) instead of a bare `*AuthError`. Its `Error()` names the header values so logs finally show WHY the request was denied; `TwoFAApprovalToken()` returns the one-time token (OTT).
  - `WithSCAApprovalToken(token)` option sends the cleared OTT as `x-2fa-approval` on every request, completing the challenge flow after user approval.
  - Header name constants `HeaderTwoFAApproval` / `HeaderTwoFAApprovalResult`.

## [0.5.3] - 2026-08-18

### Fixed

- **`ListBalances` sends the required `types` query parameter.** The live v4 endpoint rejects a bare `/v4/profiles/{id}/balances` with `400 query.types: NotNull`, which made every balance listing fail after authentication succeeded. The SDK now always requests all mappable balance types (`types=STANDARD,SAVINGS`, kept in sync with the `parseBalanceType` table); visibility and investment-state filtering remain client-side, so returned data is unchanged.

## [0.5.2] - 2026-08-18

### Fixed

- **Response-shape parse failures are now classified as `Corruption`.** Mapper errors (unparseable timestamps, unknown enum types, invalid currency codes) were plain errors, so consumers that blanket-wrap SDK failures as `Transient` retried permanent failures with exponential backoff — a bad `createdAt` once silenced a sync for hours. All mapper and money-parse errors now carry `errorfamily` Corruption classification with dot-notation codes (`wise.profile.parse_created_at`, `wise.balance.parse_creation_time`, `wise.transaction.parse_date`, `wise.money.parse`) so consumers can fail fast.

## [0.5.1] - 2026-08-18

### Fixed

- **Zoneless timestamps from the live Wise API now parse.** The `/v2/profiles` endpoint returns `createdAt` without a zone designator (e.g. `"2020-05-27T10:27:22"`), which made `ListProfiles` (and therefore `Authenticate`) fail with `parsing time ... cannot parse "" as "Z07:00"`. All timestamps now go through one tolerant parser (`parseWiseTimestamp`) that accepts RFC3339 (with `Z` or offset), zoneless `T`-separated, and space-separated statement dates; zoneless values are interpreted as UTC. Replaces the two strict parsers (`parseRFC3339`, `parseWiseDate`).

## [0.5.0] - 2026-08-08

### Changed

- **BREAKING: `ListTransactionsRequest.Type` is now `DetailType`** (was `string`). The `DetailType*` constants (`DetailTypeCardPayment`, `DetailTypeCardRefund`, etc.) are now typed values of `DetailType` instead of untyped string constants. This prevents sending an invalid type filter to the Wise API at compile time. Use `req.Type = wise.DetailTypeCardPayment` instead of `req.Type = "CARD_PAYMENT"`.

### Added

- `DetailType` typed string enum for Wise `details.type` wire values, replacing untyped `DetailType*` constants.
- Testable godoc examples (`ExampleNewCurrency`, `ExampleMoney_String`, `ExampleMoney_String_negative`) so `go doc` shows usage.
- Tests for `toMoney` currency validation failure path (invalid currency codes in API responses).
- BDD test for zero end-of-statement balance edge case.

### Fixed

- CONTRIBUTING.md stale references updated for v0.4.0+ API: `AmountCents`/`TotalCents` → `Amount.Cents`/`Total.Cents`, `ProfileResult`/`BalanceResult` → `Profile`/`Balance`, raw types location corrected to `internal/raw`, `internal/` removed from "no subpackages" claim.

### CI

- Nix flake check in CI no longer uses `--no-build` — the full sandboxed test now runs.
- gofumpt format check added to the CI lint job.

## [0.4.0] - 2026-08-08

### Changed

- **BREAKING: `Money` + `Currency` value objects.** All paired `XxxCents int64` / `XxxCurrency string` fields are collapsed into single `Money` fields (`Amount`, `Fees`, `Total`, `RunningBalance` on `Transaction`; `From`/`To` on `TransactionExchange`; `Amount`/`Reserved` on `Balance`). `ListTransactionsRequest.Currency` is now `wise.Currency` (not `string`). Mismatched currency/amount is now unrepresentable. Use `wise.Currency("EUR")` for direct construction or `wise.NewCurrency("EUR")` for validated construction.
- **BREAKING: `ProfileResult` renamed to `Profile`; `BalanceResult` renamed to `Balance`.** Raw wire types moved to `internal/raw`, freeing the clean names. The old `wise.Profile` (raw) and `wise.Balance` (raw) types are no longer exported.
- **BREAKING: `BalanceType` enum values normalized to lowercase.** `BalanceTypeStandard` changed from `"STANDARD"` to `"standard"`; `BalanceTypeSavings` from `"SAVINGS"` to `"savings"`. `ProfileType` and `TransactionType` were already lowercase. The parser still accepts Wise's uppercase wire format.
- **BREAKING: `ListTransactionsResponse.HasMore` removed.** The field was always `false`; Wise returns all transactions in a single response.
- **BREAKING: `TransactionTypeUnknown` constant removed.** `classifyTransactionType` never returned it (default falls back to credit/debit based on amount sign).
- **BREAKING: `EndOfStatementBalance` exposed as `Money`** on `ListTransactionsResponse`. Previously decoded from the Wise API then discarded.
- Bump [go-branded-id](https://github.com/larsartmann/go-branded-id) from v0.3.2 to **v0.5.1**.
- Bump [go-error-family](https://github.com/larsartmann/go-error-family) from v0.7.0 to **v0.10.0**.

### Added

- `Money` struct with `Cents int64` + `Currency Currency` and a `String()` method (`"EUR 12.34"`).
- `Currency` type with `NewCurrency(s string) (Currency, error)` ISO 4217 validation (3-letter uppercase ASCII).
- `toMoney(raw.BalanceAmount) (Money, error)` internal helper for raw-to-clean conversion with currency validation.
- `internal/raw` package containing all Wise wire-format types (previously in the public `wise` package).
- `nix:` CI job in `.github/workflows/ci.yml` using `cachix/install-nix-action`.
- README sections: "Mocking the Client", "Request Middleware", UTC timezone note on `Transaction.Date`.
- Unit tests for `NewCurrency` validation and `Money.String()` formatting.
- `currencyCodeLength` constant to replace magic number in currency validation.

### Fixed

- **Depguard configuration** — 14 false-positive errors blocking all third-party imports. Added `failsafe-go`, `go-branded-id`, `go-error-family`, and `onsi` to the allow-list.
- **36 golangci-lint issues resolved** — varnamelen (ignore common short names), makezero (use `make([]T, 0, len(...))`), mnd (extract constants), inamedparam (name `Doer.Do` parameter), err113 (nolint on generic enum parser).
- Updated stale version references in AGENTS.md and `.buildflow.yml` to match go.mod.

### Migration Guide

| Old (v0.3.0)                           | New (v0.4.0)                             |
| -------------------------------------- | ---------------------------------------- |
| `tx.AmountCents`                       | `tx.Amount.Cents`                        |
| `tx.AmountCurrency`                    | `tx.Amount.Currency`                     |
| `tx.TotalCents`                        | `tx.Total.Cents`                         |
| `tx.FeesCents`                         | `tx.Fees.Cents`                          |
| `tx.RunningBalanceCents`               | `tx.RunningBalance.Cents`                |
| `exch.FromCents` / `exch.FromCurrency` | `exch.From.Cents` / `exch.From.Currency` |
| `balance.AmountCents`                  | `balance.Amount.Cents`                   |
| `balance.ReservedCents`                | `balance.Reserved.Cents`                 |
| `wise.ProfileResult`                   | `wise.Profile`                           |
| `wise.BalanceResult`                   | `wise.Balance`                           |
| `req.Currency = "EUR"`                 | `req.Currency = wise.Currency("EUR")`    |
| `resp.HasMore`                         | _(removed — always false)_               |
| `wise.TransactionTypeUnknown`          | _(removed — never returned)_             |
| `BalanceTypeStandard == "STANDARD"`    | `BalanceTypeStandard == "standard"`      |

## [0.3.0] - 2026-07-18

### Changed

- **BREAKING: `GOEXPERIMENT=jsonv2` is now a hard, end-to-end requirement.** `go-branded-id v0.3.2` and `go-error-family v0.7.0` import `encoding/json/v2`, which only builds when the `jsonv2` experiment is enabled. Every consumer must `export GOEXPERIMENT=jsonv2` before any `go build` / `go test` / `go mod tidy`, or the build fails with `build constraints exclude all Go files in encoding/json/v2`. Wired into every build surface: the top-level `env` of `.github/workflows/ci.yml` (inherited by all jobs), both `flake.nix` devShells, the `buildGoModule` checkPhase, and the `.golangci.yml` `run.build-tags`. Documented in README (Installation + Testing), CONTRIBUTING.md (dedicated section), and AGENTS.md. On NixOS, `nix develop` sets it automatically.
- Bump [go-branded-id](https://github.com/larsartmann/go-branded-id) from v0.3.1 to **v0.3.2**.
- Bump [go-error-family](https://github.com/larsartmann/go-error-family) from v0.6.1 to **v0.7.0**.
- Rewrote `CONTRIBUTING.md` to match the actual project (single `package wise`, `flake.nix` workflow, GOEXPERIMENT requirement, real conventions); the previous version described a fictional clean-architecture layout with `just`, `pkg/errors/`, and `cmd/` directories that do not exist.
- Documented UTC timezone assumption on `parseWiseDate` and `Transaction.Date` (Wise sends no timezone; `time.Parse` interprets as UTC).
- README: added coverage/lint/Go badges, sharpened value proposition, moved project status above the fold, linked to FEATURES.md and ROADMAP.md.

### Added

- `flake.nix` — reproducible devShells (default + CI), treefmt (gofumpt + goimports + nixfmt), and a sandboxed test check via `buildGoModule`. Use `nix develop`, `nix fmt`, `nix flake check`.
- `FEATURES.md` — honest feature inventory by status (FULLY_FUNCTIONAL / PARTIALLY_FUNCTIONAL / BROKEN / PLANNED) with code evidence.
- `TODO_LIST.md` — short-term actionable tasks sorted by priority.
- `ROADMAP.md` — long-term direction across completeness, type-safety, and scale axes.
- BDD tests for `ListTransactionsRequest.Type` filter forwarding (previously untested code path).
- Unit tests for positive-amount `CARD_PAYMENT` classification (regression guard).

### Fixed

- **BREAKING: `CARD_PAYMENT` classification corrected.** `classifyTransactionType` grouped `CARD_PAYMENT` and `CARD_REFUND` into a single amount-based case, causing positive-amount card payments (e.g. reversed charges) to be silently classified as `TransactionTypeRefund`. Split into two cases: `CARD_PAYMENT` always returns `TransactionTypeCard`; `CARD_REFUND` retains the amount-dependent dispatch. Consumers switching on `tx.Type` for `CARD_PAYMENT` details will see corrected values.
- **Branded-ID formatting in error messages** — `ListTransactions` passed `req.ProfileID` and `req.BalanceID` directly to `%d` in two `fmt.Errorf` sites, inconsistent with the `.Get()` pattern used everywhere else. Normalized to `.Get()`.

## [0.2.0] - 2026-07-05

### Changed

- **BREAKING:** `ListBalances` and `GetBalance` now take branded `ProfileID`/`BalanceID` parameters instead of raw `int64`, matching the existing `ListTransactions` API. Use `wise.NewProfileID(id)` / `wise.NewBalanceID(id)` to construct them. This makes mixing different entity IDs a compile-time error.
- **BREAKING:** Removed `WithNow` option and the entire `now func() time.Time` chain — `mapTransaction` never used it. If you passed `WithNow(...)`, simply drop the option.
- Bump [go-error-family](https://github.com/larsartmann/go-error-family) from v0.4.0 to **v0.6.0**.
- Bump Go toolchain requirement to **1.26.4**.
- Replace custom `joinStrings` helper with stdlib `strings.Join`.
- Strengthen linter configuration.

### Added

- `Transaction.RunningBalanceCents` and `Transaction.RunningBalanceCurrency` — Wise returns `runningBalance` on every transaction; previously silently dropped.
- `Transaction.Exchange` (`*TransactionExchange`) — Wise returns `exchangeDetails` on conversion transactions; previously never mapped.
- `InvestmentStateNotInvested` / `InvestmentStateInvested` constants — replaces the magic string `"NOT_INVESTED"` in balance filtering.
- Named wire constants for Wise `detail.type` values (`wiseDetailCardPayment`, `wiseDetailCardRefund`, etc.) — replaces repeated string literals in `classifyTransactionType`.
- `ListTransactionsRequest.validate()` — empty currency or inverted date range now fails fast with `wise.transactions.invalid_request` (no network round-trip).
- New `internal_test.go` with table-driven unit tests covering `Cents()`, ID constructors, error type assertions, `RetryAfter` threading, and parser error paths.
- Cross-currency transaction mapping test and `Retry-After` header retry test in `wise_test.go`.
- Test coverage 86.1% → **94.8%**; test count ~30 → 41.
- Code of Conduct.

### Fixed

- **Currency source in `mapTransaction`** — Used the request-level `Currency` parameter instead of each transaction's own `t.Amount.Currency`. For cross-currency statements this silently carried the wrong ISO 4217 code across `AmountCurrency`, `TotalCurrency`, and `RunningBalanceCurrency`.
- **`RetryAfter` hardcoded to 1 second** — `RateLimitError` always reported `time.Second` regardless of the HTTP `Retry-After` header. Added `parseRetryAfter` (delta-seconds + RFC 1123 HTTP-date), and `checkError` now reads and threads the header through.
- **False `WithHiddenBalances()` doc** — `ListBalances` documented an option that never existed. Rewrote to accurately describe the visible/non-invested filtering behavior.
- Remove unused `UserID` / `UserBrand` / `NewUserID` types (no Wise endpoint returns a standalone user ID).
- Inline trivial `jsonUnmarshal` wrapper into `parseErrorResponse`.
- Avoid an intermediate string allocation when joining API error messages.

## [0.1.0] - 2026-06-03

### Added

- Client with Bearer token authentication
- `ListProfiles` — list all profiles for the authenticated user
- `ListBalances` — list visible, non-investment balances for a profile
- `GetBalance` — get a specific balance by ID
- `ListTransactions` — list transactions for a balance within a date range
- `Authenticate` / `Health` — validate API key connectivity
- Automatic retries with exponential backoff (429, 5xx, network errors)
- Typed error hierarchy: `APIError`, `RateLimitError`, `AuthError`, `NotFoundError`, `ServerError`
- Strongly-typed result types with `int64` cents and `time.Time` dates
- Transaction type classification (card, credit, debit, exchange, fee, refund, transfer, payment)
- Sandbox environment support via `WithSandbox()`
- Functional options: `WithBaseURL`, `WithTimeout`, `WithRetry`, `WithHTTPClient`, `WithNow`
