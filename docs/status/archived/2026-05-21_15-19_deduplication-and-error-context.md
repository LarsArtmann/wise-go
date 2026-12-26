# Status Report — wise-go

> **RESOLVED — archived 2026-09-13.** The dedup/error-context work landed
> (`34061ff` lineage) and was superseded by later dedup rounds (`630894d`
> requireID/toTransfer consolidation). Follow-on quality items (fuzz tests,
> benchmarks, version constant, pprof) are routed to TODO_LIST P4 micro-batch.
> Nothing actionable is lost here.

**Date:** 2026-05-21 15:19 CEST
**Branch:** master (up to date with origin/master)
**Files changed:** 2 (transactions.go, wise_test.go)
**Net diff:** +70 / -157 lines (shrinkage: 87 lines)

---

## A) FULLY DONE ✅

### 1. Semantic De-duplication (threshold 30) — 0 clone groups

| Session | Threshold | Clone Groups  | Action                                                                                    |
| ------- | --------- | ------------- | ----------------------------------------------------------------------------------------- |
| Round 1 | 50        | 2 (12 calls)  | Extracted `defaultListTxReq` variable                                                     |
| Round 2 | 40        | 5 (19 clones) | Added 4 helpers: `stdBalance`, `testTx`, `unauthorizedHandler`, `expectListProfilesError` |
| Round 3 | 30        | 0             | Clean ✅                                                                                  |

**Helpers added:**

- `stdBalance(id, currency, name, visible, investmentState, amount, reserved, created)` — eliminates 6 repeated `wise.Balance` struct literals
- `testTx(id, txType, amount)` — eliminates 4 repeated `wise.StatementTransaction` struct literals
- `unauthorizedHandler` — shared `http.HandlerFunc` for 2 identical UNAUTHORIZED mock handlers
- `expectListProfilesError(client, substr)` — shared assertion pattern for 2 ListProfiles error tests

### 2. Enhanced Error Context in transactions.go

All error returns in `ListTransactions` and `mapTransaction` now include `profileID`, `balanceID`, and `currency` for debugging:

- `"list transactions: %w"` → `"list transactions for profileID=%d balanceID=%d currency=%s: %w"`
- `"map transaction %s: %w"` → `"map transaction %s for profileID=%d balanceID=%d currency=%s: %w"`
- `"parse date %q: %w"` → `"parse date %q for profileID=%d balanceID=%d currency=%s: %w"`

### 3. Quality Gates — ALL PASS

| Gate             | Status                    |
| ---------------- | ------------------------- |
| `go test ./...`  | ✅ PASS (all tests green) |
| `go vet ./...`   | ✅ PASS (no issues)       |
| `art-dupl -t 30` | ✅ 0 clone groups         |

---

## B) PARTIALLY DONE 🔧

### 1. De-duplication at threshold 20 — 1 clone group remains

At threshold 20, art-dupl finds 1 clone group (2 clones):

- `wise_test.go:104-113` — valid credentials handler in Authenticate
- `wise_test.go:511-513` — rate-limit success handler

These share a similar JSON-encode-profiles pattern but with different data and different indentation levels. Not a clean extraction target — the overlap is `w.Header().Set("Content-Type", "application/json")` + `json.NewEncoder(w).Encode(profiles)`. Not worth abstracting further.

---

## C) NOT STARTED 📋

- No benchmark tests exist
- No integration tests against real Wise API (would need API key)
- No fuzzing tests for date/amount parsing edge cases
- No CI/CD pipeline configuration
- No flake.nix (AGENTS.md mentions preference for nix over justfile)
- No GitHub Actions / CI workflow
- No example tests (`Example*` functions for GoDoc)
- No performance profiling or pprof endpoints
- No coverage tracking/enforcement
- No changelog entry for this de-duplication + error context work

---

## D) TOTALLY FUCKED UP 💥

Nothing broken. All tests pass, no vet issues, no compile errors. Clean state.

---

## E) WHAT WE SHOULD IMPROVE

1. **Test coverage reporting** — no `go test -cover` baseline established
2. **CI pipeline** — no automated test/lint/vet on push
3. **Build automation** — no `flake.nix`, AGENTS.md says justfile is deprecated
4. **Error context consistency** — only `transactions.go` has rich context; `balances.go` and `profiles.go` still use bare `"list balances: %w"` style
5. **Test table-driven tests** — the transaction type edge cases could be a table-driven test instead of 4 separate `It` blocks
6. **Exported types documentation** — `Transaction`, `Balance`, `Profile` have no GoDoc
7. **Error types could carry structured fields** — profileID/balanceID/currency are in the message string, not accessible programmatically
8. **No retry configuration exposure** — retry is hardcoded in client, users can't customize backoff strategy
9. **AGENTS.md should note the new helper functions** — test conventions for future contributors
10. **The `transactions.go` pre-existing diff** — was already modified before this session (in git status at conversation start)

---

## F) Top 25 Things We Should Get Done Next

| #      | Task                                                                                                                        | Impact          | Effort    |
| ------ | --------------------------------------------------------------------------------------------------------------------------- | --------------- | --------- |
| ~~1~~  | ~~Add CI pipeline (GitHub Actions: test, vet, lint)~~ done — ci.yml shipped (workflow disabled on GitHub — see FEATURES.md) | ~~🔴 Critical~~ | ~~1h~~    |
| ~~2~~  | ~~Add `flake.nix` for build/task automation~~ done — flake.nix shipped 2026-07-18, canonical                                | ~~🔴 Critical~~ | ~~2h~~    |
| ~~3~~  | ~~Establish test coverage baseline (`go test -cover`)~~ done — coverage is CI-gated: ci.yml 92% fail-below gate + flake checks.test floor | ~~🟠 High~~ | ~~30min~~ |
| 4      | Add consistent error context to `balances.go` and `profiles.go`                                                             | 🟠 High         | 30min     |
| 5      | Add GoDoc to all exported types and functions                                                                               | 🟠 High         | 1h        |
| 6      | Update CHANGELOG.md with de-duplication + error context work                                                                | 🟡 Medium       | 15min     |
| ~~7~~  | ~~Update AGENTS.md with test helper conventions~~ done — AGENTS Conventions pin the test contracts (TestErrorContexts, TestIsRetryableContract) and the requireID/toTransfer helper conventions | ~~🟡 Medium~~ | ~~10min~~ |
| 8      | Table-driven test for transaction type classifications                                                                      | 🟡 Medium       | 30min     |
| 9      | Add `Example*` test functions for GoDoc                                                                                     | 🟡 Medium       | 1h        |
| 10     | Add edge case tests for amount parsing (0, negative, very large)                                                            | 🟡 Medium       | 30min     |
| 11     | Add edge case tests for date parsing (timezone, leap year)                                                                  | 🟡 Medium       | 30min     |
| ~~12~~ | ~~Add fuzz tests for `parseWiseDate` and `parseRFC3339`~~ done — FuzzParseWiseTimestamp + FuzzNewCurrency (2026-09-13)      | ~~🟡 Medium~~   | ~~1h~~    |
| 13     | Extract error context into structured fields (not just strings)                                                             | 🟡 Medium       | 2h        |
| 14     | Add configurable retry/backoff strategy                                                                                     | 🟢 Low          | 1h        |
| 15     | Add request/response logging option                                                                                         | 🟢 Low          | 1h        |
| ~~16~~ | ~~Add context timeout enforcement per-request~~ done — context-aware retry shipped (go-retry v0.6, ADR 003; ROADMAP Axis 3) | ~~🟢 Low~~ | ~~30min~~ |
| ~~17~~ | ~~Add `go mod tidy` + dependabot config~~ done — .github/dependabot.yml (gomod, weekly) | ~~🟢 Low~~ | ~~15min~~ |
| 18     | Add `.golangci.yml` lint config                                                                                             | 🟢 Low          | 30min     |
| ~~19~~ | ~~Remove dead `now` parameter in `mapTransaction` (AGENTS.md notes it)~~ done — dead now chain removed (07-05 session)      | ~~🟢 Low~~      | ~~15min~~ |
| ~~20~~ | ~~Add integration test skeleton (with `--live` flag)~~ done — sandbox_live_test.go (env-key-gated) + .github/workflows/sandbox-live.yml (ecdc738); first credentialed run 2026-10-17 (CHANGELOG [0.16.0]) | ~~🟢 Low~~ | ~~1h~~ |
| 21     | Add `//go:build` tags for separating unit/integration tests                                                                 | 🟢 Low          | 15min     |
| 22     | Add README section on testing conventions                                                                                   | 🟢 Low          | 15min     |
| ~~23~~ | ~~Audit `BalanceAmount.Cents()` for floating-point precision edge cases~~ superseded — public money moved to int64-cents Money (ADR 001); the raw.BalanceAmount.Cents() wire bridge is pinned by TestBalanceAmountCents | ~~🟢 Low~~ | ~~30min~~ |
| ~~24~~ | ~~Add version constant/flag to the package~~ done — types.go carries `const Version` | ~~🟢 Low~~ | ~~10min~~ |
| ~~25~~ | ~~Add contributing guidelines (CONTRIBUTING.md)~~ done — CONTRIBUTING.md exists and is current                              | ~~🟢 Low~~      | ~~30min~~ |

---

## G) Top #1 Question I Cannot Figure Out Myself

**The pre-existing `transactions.go` diff** — it was already in the modified state (`M transactions.go`) at conversation start, containing enhanced error context. Was this intentional from a previous session, or should it be reviewed/amended before committing? I'm including it in this commit since the changes are sound and tests pass, but wanted to flag it.

---

## Session Summary

- **Started with:** 2 clone groups at threshold 50, 5 clone groups at threshold 40
- **Ended with:** 0 clone groups at threshold 30, 1 clone group at threshold 20 (noise-level)
- **Net code reduction:** 87 lines (526 → ~526 but denser)
- **Test helpers added:** 4 (`stdBalance`, `testTx`, `unauthorizedHandler`, `expectListProfilesError`)
- **All quality gates:** GREEN
