# Status Report — 2026-08-08 02:53

> **Resolution (2026-09-13 docs-health pass, re-verdicted 2026-09-16):** v0.4.0
> shipped (`4902dc3`), v0.5.0 followed (`59577d4`). Leftover verdicts: items
> 3–6 done (`4902dc3` era), ~~8~~ done 2026-09-13 (`8b54f7c`, cents signature),
> 9 done (v0.5.0 `DetailType`), 10–14 **NOT-DO by design** (AGENTS.md: `Money`
> is a serialization boundary with no arithmetic methods), 15 done (`20810a7`),
> 16–18 done (v0.8.0), 19 **fully done** — verification AND typed events +
> subscription CRUD shipped in v0.11.0 (`5a6448c`), 20 done (v0.9.0, six
> formats), 21–22 gated (ROADMAP), 23 done (`e508572` ctx cancellation), 24
> done (`e508572` `WithLogger`), 25 open (ROADMAP), 26 superseded by
> `X-External-Correlation-Id`, 27 done (README mTLS), 28 done
> (`WithHTTPClient(Doer)`), 29 open (ROADMAP), 32–34 done (ADR 001–003,
> 2026-09-13), 36 done, 37 open, 38 done, 39–40 done (templates, 2026-09-13),
> 41–43 done (43 `internal/raw` tests, 2026-09-13), 44 done, 45 done (90% CI
> gate 2026-09-13; flake parity in TODO_LIST P3), 46 done, 47 done, 48 open,
> 49 open, 50 open (release automation), v1.0.0 tag user-gated (TODO_LIST P2),
> toMoney decision open (P4).

## Session: Pareto Execution Plan Implementation

Executed the full Pareto plan from `docs/planning/2026-08-08_02-13_pareto-execution-plan.md`.
All 16 medium-granularity tasks (M1-M16) across 7 tiers were addressed. The codebase went from
36 broken lint issues to 0, with a major breaking-change release (v0.4.0) implemented.

> **Post-session update (2026-08-08 docs-health pass):** v0.4.0 was tagged.
> FEATURES.md and ROADMAP.md were rebuilt from code. CONTRIBUTING.md remains stale
> (see TODO_LIST.md P4). Open items from section f) were harvested into
> TODO_LIST.md and ROADMAP.md. See inline `done` markers for resolved items.

---

## a) FULLY DONE (working, verified, green)

### Tier 0: Lint Pipeline Fixed (M1 + M2)

- **Depguard config fixed** — added `failsafe-go`, `go-branded-id`, `go-error-family`, `onsi` to allow-list in `.golangci.yml` (14 false positives eliminated)
- **varnamelen** — added `w`, `r`, `p`, `id`, `tx`, `ed`, `rc`, `s`, `to` to ignore-names
- **makezero** — changed `make([]T, len(...))` to `make([]T, 0, len(...))` in errors.go, profiles.go, transactions.go
- **mnd** — extracted `centsPerUnit = 100` and `currencyCodeLength = 3` constants; used `http.StatusInternalServerError` instead of `500`
- **inamedparam** — named `Doer.Do` parameter: `Do(req *http.Request)`
- **err113** — added `//nolint:err113` to generic `parseEnum` and `NewCurrency`
- **Result: 0 lint issues** (was 36)

### Tier 1: Documentation Sync (M3)

- TODO_LIST.md — 3 already-implemented P1 items marked `[x]`
- AGENTS.md — version refs updated to go-branded-id v0.5.1, go-error-family v0.10.0
- .buildflow.yml — comment updated to v0.5.1 + v0.10.0

### Tier 2: Nix CI (M4 + M5)

- `nix flake check` verified locally — **passes** (format + sandboxed test via buildGoModule)
- vendorHash updated to match new dependency tree (`sha256-KW6gSK0c...`)
- `nix:` job added to `.github/workflows/ci.yml` with `cachix/install-nix-action@v27`
- flake.nix fileset updated to include `internal/raw/types.go`

### Tier 3: Quick Wins (M6 + M7)

- `EndOfStatementBalance` exposed as `Money` on `ListTransactionsResponse`
- BDD test added: verifies `EndOfStatementBalance.Cents` and `.Currency`
- README sections added: "Mocking the Client", "Request Middleware", UTC timezone note

### Tier 4: Money + Currency Value Objects (M8 + M9)

- `Currency` type — `type Currency string` with `NewCurrency(s)` ISO 4217 validation (3-letter uppercase ASCII)
- `Money` struct — `{Cents int64, Currency Currency}` with `String()` method (`"EUR 12.34"`, `"USD -50.00"`)
- `toMoney(raw.BalanceAmount) (Money, error)` helper with currency validation
- All structs refactored: `Transaction`, `TransactionExchange`, `Balance`, `ListTransactionsResponse`, `ListTransactionsRequest`
- Paired `XxxCents`/`XxxCurrency` fields collapsed into single `Money` fields
- 10 unit tests for `NewCurrency` validation + 7 tests for `Money.String()` formatting
- All existing tests updated for new field names

### Tier 5: Enum + Naming Cleanup (M10-M12)

- `BalanceType` normalized: `"STANDARD"` → `"standard"`, `"SAVINGS"` → `"savings"`
- `TransactionTypeUnknown` constant removed (never returned by `classifyTransactionType`)
- `ProfileResult` → `Profile`, `BalanceResult` → `Balance` (raw types moved to `internal/raw`)

### Tier 6: Lock-in Prep (M14-M16, partial)

- `HasMore` field removed from `ListTransactionsResponse` (was always `false`)
- Raw wire types moved to `internal/raw` package (invisible to consumers)
- CHANGELOG.md updated with full v0.4.0 entry + migration guide table

### Verification (all green)

- `go build ./...` — passes
- `go test -race ./...` — 16 test functions, all pass
- `golangci-lint run` — 0 issues
- `nix flake check` — all checks passed
- `gofmt` / `gofumpt` — no issues

---

## b) PARTIALLY DONE

### Public API Lock (M16)

- All breaking changes are implemented and tested.
- CHANGELOG + migration guide written.
- **NOT tagged v1.0.0** — requires explicit user approval (irreversible).
- API audit not formally performed beyond the refactoring itself.

### README Quick Start Example

- Field references updated (`Amount.Cents` instead of `AmountCents`, etc.)
- `Currency` type usage shown in ListTransactions example
- **BUT**: the Quick Start example still uses `wise.Currency("EUR")` without showing the import or explaining the type. Could be clearer for new users.

---

## c) NOT STARTED

### v1.0.0 Release Tag

- Everything is ready but the tag has not been created. Deliberate — irreversible action.

### ~~FEATURES.md Update~~ — done (2026-08-08 docs-health pass)

- ~~Still references `HasMore` as `PARTIALLY_FUNCTIONAL` (it's now removed).~~ done
- ~~Does not mention `Money`, `Currency`, `internal/raw`, or any v0.4.0 changes.~~ done

### ~~ROADMAP.md Update~~ — done (2026-08-08 docs-health pass)

- ~~Still references `v0.3.0` as "the breaking type release" (should be v0.4.0).~~ done
- ~~Still references `HasMore`, `TransactionTypeUnknown`, `ProfileResult`, `BalanceResult`.~~ done
- ~~Timeline not updated.~~ done

### CONTRIBUTING.md Update

- Still references `AmountCents`, `TotalCents`, `ProfileResult`, `BalanceResult`.
- Two-layer type description is stale (says raw types are in `types.go`, not `internal/raw`).

---

## d) TOTALLY FUCKED UP

### Nothing is fucked up.

All code builds, tests, lints, and passes `nix flake check`. No broken state was left behind.

### However — things I SHOULD have caught but didn't until prompted:

1. ~~**ROADMAP.md has 6 stale references** to the old API~~ done (2026-08-08 docs-health pass) — ROADMAP.md rebuilt to reflect v0.4.0 shipped.

2. **CONTRIBUTING.md has 3 stale references** — still tells contributors "AmountCents is absolute; TotalCents preserves sign" and references `ProfileResult`/`BalanceResult`. This actively misleads new contributors. Still open — TODO_LIST.md P4.

3. ~~**FEATURES.md has 1 stale reference** — lists `HasMore` as `PARTIALLY_FUNCTIONAL` when it's now removed. The entire v0.4.0 feature set (Money, Currency, internal/raw) is missing.~~ done (2026-08-08 docs-health pass)

4. **Coverage dropped from 94.8% to 92.4%** — the new `Money.String()` and `NewCurrency()` code paths have tests, but the error branches in `toMoney` (currency validation failures during balance/transaction mapping) are not covered by BDD tests. The `internal/raw` package shows 0% because it has no test files (expected — it's pure data types).

---

## e) WHAT WE SHOULD IMPROVE

### Process improvements

1. **Update ALL docs in the same pass as code changes** — I updated TODO_LIST, CHANGELOG, and AGENTS.md but forgot ROADMAP, FEATURES, and CONTRIBUTING. A checklist of "every file that references the API" should exist.
2. **The AGENTS.md should list every file that contains API references** — so future sessions know what to update when the public API changes. Right now it's tribal knowledge.
3. **The Pareto plan said "update FEATURES.md and ROADMAP.md" (R4, R5)** but I stopped at CHANGELOG because the plan's fine-grained tasks (R1-R5) were in Tier 7 which I deprioritized. I should have at least done the doc updates even if the v1.0 tag was deferred.

### Code improvements

4. **`internal/raw` has 0% coverage** — it's pure data types so this is expected, but `BalanceAmount.Cents()` has logic (math.Round) that should have a test in the `raw` package or be tested via the internal tests.
5. **`Money.String()` formatting uses `%02d` for cents** — this is correct for positive values but the negative formatting is manually constructed. An `Integer()` + `Fractional()` method pair would be cleaner for consumers who want to format themselves.
6. **`classifyTransactionType` still takes `amount float64`** — now that we have `Money`, this should take `Money` or at least `int64` cents. The float64 leaks the raw API's representation into the clean layer.
7. **`ListTransactionsRequest.Type` is still `string`** — should be a typed enum (`DetailType`) to match the exported `DetailType*` constants.

### Architecture improvements

8. **The `toMoney` function can fail on every monetary field** — this means a single bad currency code in a Wise response fails the entire `ListTransactions` / `ListBalances` call. Consider whether partial results (skip bad transaction, log warning) would be better for consumers. This is a design decision that was not discussed.
9. **`NewCurrency` is a constructor that returns an error** — but `Currency("EUR")` is also valid. This dual-construction pattern is fine but should be documented with guidance on when to use which.

---

## f) Up to 50 Things to Get Done Next

### Immediate (should have been done this session)

1. ~~Update ROADMAP.md — remove stale v0.3.0/HasMore/TransactionTypeUnknown/ProfileResult/BalanceResult references~~ done (2026-08-08 docs-health pass)
2. ~~Update FEATURES.md — remove HasMore, add Money/Currency/internal/raw features, update statuses~~ done (2026-08-08 docs-health pass)
3. ~~Update CONTRIBUTING.md — replace AmountCents/TotalCents/ProfileResult/BalanceResult with new API~~ done (v0.5.0 P4)
4. ~~Add BDD test for `EndOfStatementBalance` when the API returns empty/zero values~~ done (`wise_test.go` zero-balance spec)
5. ~~Add BDD test for `toMoney` currency validation failure path~~ done (`TestToMoneyInvalidCurrency`, internal_test.go)
6. ~~Add test coverage for `internal/raw.BalanceAmount.Cents()` (move or duplicate from internal_test.go)~~ done (`TestBalanceAmountCents`)

### Short-term (next sprint)

7. ~~Tag v0.4.0 — the code is ready, migration guide is written~~ done — tagged `v0.4.0`
8. ~~Make `classifyTransactionType` take `int64` cents instead of `float64` ← still open (TODO_LIST P4, verified 2026-09-13: signature still `float64`)~~ done (done 2026-09-13 — takes totalCents int64 (8b54f7c))
9. ~~Make `ListTransactionsRequest.Type` a typed enum instead of `string`~~ done — v0.5.0 (`59577d4`)
10. ~~Add `Money.Add(Money) (Money, error)` with currency mismatch check~~ NOT-DO by design — `Money` is a serialization boundary, no arithmetic (AGENTS.md convention)
11. ~~Add `Money.Sub(Money) (Money, error)` with currency mismatch check~~ NOT-DO by design (same convention)
12. ~~Add `Money.IsZero() bool` helper~~ NOT-DO by design (same convention)
13. ~~Add `Money.IsNegative() bool` helper~~ NOT-DO by design (same convention)
14. ~~Consider `Money.Equal(Money) bool` for test ergonomics~~ NOT-DO by design (same convention)
15. ~~Add godoc examples for `Money` and `Currency` (testable examples via `ExampleMoney_String()`)~~ done (example_test.go)
16. ~~Write operations (POST/PATCH/DELETE) — the ROADMAP's Axis 1 next priority~~ done — v0.8.0/v0.9.0 (quotes, recipients, transfers, funding)
17. ~~Quotes API (`ListQuotes` / `CreateQuote`) — unblocks transfers workstream~~ done — v0.8.0 (`CreateQuote`/`GetQuote`/`CreateUnauthenticatedQuote`)
18. ~~Recipients API (`ListRecipients` / `CreateRecipient`)~~ done — v0.8.0

### Medium-term (v0.5.0 - v0.6.0)

19. ~~Webhooks — `VerifyWebhookSignature` helper~~ done — v0.9.0 (`e508572`) ~~+ typed webhook event structs~~ still open (TODO_LIST P3)
20. ~~Statements (CSV/PDF) — `GetStatement` with format parameter~~ done — v0.9.0 (all six formats)
21. Service-client sub-structure when resource count crosses 6-8 (ROADMAP Axis 3 trigger) ← still gated (threshold reached; sequencing decision in ROADMAP.md)
22. Extract narrow service interfaces (`ProfileLister`, `BalanceLister`) when a consumer asks
23. ~~Add `context.Context` awareness to retry policy (currently uses `executor.WithContext`)~~ done — context-aware retry shipped via the go-retry v0.6 migration (ADR 003; ROADMAP Axis 3 "Context-aware retry")
24. Add request/response logging hook (`WithLogger` option)
25. Add metrics hook (`WithMetrics` option for Prometheus/OpenTelemetry)
26. ~~Add request ID header for tracing (`X-Request-ID` injection via `WithRequestID`)~~ superseded — shipped as the correlation-ID hooks instead: client-wide `WithCorrelationID` + per-request `WithRequestCorrelationID` on Wise's documented `X-External-Correlation-Id` header (ROADMAP Axis 3, 2026-08-21)
27. Add mTLS support documentation (Transport wrapping is documented but mTLS isn't)
28. ~~Add connection pooling configuration (`WithTransport(http.RoundTriper)`)~~ superseded — transport customization ships via `WithHTTPClient(Doer)`: callers bring their own http.Client/Transport (options.go; ROADMAP Axis 3 mTLS/otelhttp recipe)
29. Consider `BatchListTransactions` for multi-balance fetching **→ routed to ROADMAP, the "Wishlist-era leftovers (Postman collection, currency-conversion helpers, batch APIs, mock server)" row**

### Documentation

30. Write CONTRIBUTING.md section on the Money/Currency type system
31. Write CONTRIBUTING.md section on the `internal/raw` boundary
32. ~~Add architecture decision record (ADR) for Money value object~~ done — docs/adr/001-money-value-object-no-arithmetic.md
33. Add ADR for internal/raw package boundary
34. Add ADR for enum casing normalization rule
35. Update README "Design Decisions" table with Money/Currency rationale
36. Add "Error Handling Deep Dive" README section with retry decision matrix
37. Add "Date Handling" README section (UTC assumption, parseWiseDate vs parseRFC3339)
38. Add godoc package example with end-to-end flow
39. Create `.github/ISSUE_TEMPLATE/bug_report.md` with API version field
40. ~~Create `.github/PULL_REQUEST_TEMPLATE.md` with CHANGELOG checklist~~ done — .github/PULL_REQUEST_TEMPLATE.md carries the CHANGELOG checklist (plus race/lint/fmt/godoc items)

### Infrastructure / CI

41. Add `nix flake check` without `--no-build` to CI (currently `--no-build` to skip the expensive build; should run the full check)
42. Add Cachix cache to Nix CI job for Go module fetch performance
43. ~~Add `paths-ignore` for `internal/raw/**` when only docs change (consistency)~~ done — ci.yml ignores doc-only changes at the workflow level (`**/*.md`, docs/**, LICENSE, badges), which subsumes the raw-layer case
44. Add `gofumpt` to CI lint job (currently only runs locally via Nix)
45. Add coverage threshold check to CI (fail if coverage drops below 90%)
46. ~~Add `govulncheck` for `internal/raw` dependencies~~ done — the CI govulncheck job scans the whole module (`govulncheck ./...`), which covers internal/raw
47. ~~Set up Renovate/Dependabot for Go module updates~~ done — .github/dependabot.yml (gomod + github-actions, weekly, grouped minor/patch)
48. Add `go mod tidy` check to Nix flake check (currently only in GitHub Actions)
49. Add pre-commit hook for `golangci-lint` (currently only `nix fmt`)
50. Add release automation (goreleaser or Nix-based tag → GitHub release)

---

## g) Questions I CANNOT Answer Myself

### 1. Should `toMoney` validation failures be fatal or skippable?

Right now, if a single transaction in a Wise response has a malformed currency code (e.g., `""` or `"EU"`), the entire `ListTransactions` call fails. This is the "fail fast" approach. An alternative is to skip the bad transaction, log a warning, and return the good ones. This is a business decision — should one bad row from Wise break the consumer's entire request?

### ~~2. Should we tag v0.4.0 now, or batch it with the doc updates (ROADMAP/FEATURES/CONTRIBUTING)?~~ — resolved: tagged `v0.4.0`

~~The code is ready and tested. But ROADMAP.md, FEATURES.md, and CONTRIBUTING.md still reference the old API. Should we tag v0.4.0 now and fix docs in a follow-up, or wait until all docs are updated for a clean release?~~ Resolved: v0.4.0 was tagged; ROADMAP/FEATURES updated in a follow-up docs-health pass. CONTRIBUTING.md still pending (TODO_LIST.md P4).

### 3. Should `classifyTransactionType` be refactored to take `Money` instead of `float64` now, or defer?

Currently it leaks the raw API's `float64` representation into the clean layer. Refactoring it to take `int64` cents (or `Money`) is a small change, but it changes the internal API surface and would be a clean follow-up. Should this be part of v0.4.0 or deferred?
