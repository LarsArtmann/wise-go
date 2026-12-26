# Status: SDK failure catalog (named `CatalogEntry` sentinels) on top of the matcher layer

**Scope.** Second report of the 2026-12-01 session; the first
(`2026-12-01_14-18_error-matcher-unwrap-and-package-matchers.md`) covers the
`Unwrap` + package-matcher work, which is COMMITTED as `5e5200a`. This report
covers what came after the owner's direction that `generic_return` flags
hidden, under-structured errors, measured with
`erraudit tree ./... --type-aware --group`: the SDK failure catalog. Verified
this session: `go vet .` (0), `go test .` (0), `go test -race .` (0),
`golangci-lint run ./...` (0 issues), `erraudit lint ./... --type-aware
--enforce-coded-errors --enforce-samber-oops` (exit 0, 0 findings; `--max` =
58 `generic_return` only), `erraudit tree` (74 named errors, 0 node
violations, 95 wrap sites), `nix run .#anchor-check` (106/106 + 5 pointers),
`nix run .#doc-verify` (pass), `BUILDFLOW_NO_RESULT_CACHE=1 buildflow -s art-dupl`
(exit 0), `nix flake check --keep-going` (ONE failing attribute,
`checks.pre-commit`, pre-existing and config-less). NOT verified:
`nix run .#apidiff`, `nix run .#pre-release`, a full `buildflow
--build-mode=full` run, any consumer repo, coverage of `catalog_test.go`,
`nix flake check --all-systems`. **Nothing of this second batch is
committed**: `catalog_test.go` and `flake.nix` are staged (the flake source
is git-tracked), 29 files are unstaged. Pinned commit: `5e5200a`. Report
time: 2026-12-01 16:23.

## a) FULLY DONE

| Item                                                                                                                                                                                         | Where                                      | Evidence                                                                                                                                                                 |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 55 private `errorCode*` string constants replaced by 55 exported catalog entries; 4 new entries for the formerly uncoded sites                                                               | `errors.go` catalog var block (59 entries) | `catalogEntries()` registry; `TestErrorCodesUniqueAndWellFormed` iterates it (typed-error codes + entry codes, `errorCodeBadRequest` added to the list — it was missing) |
| `CatalogEntry` interface (`error` + `Coded` + `Classified`)                                                                                                                                  | `errors.go`                                | erraudit `sentinel_concrete_type`: 59 errors with `*errorfamily.Error` declarations → 0 with the interface                                                               |
| `newCoded(entry, msg)` / `wrapCoded(cause, entry, msg)`, non-formatting                                                                                                                      | `errors.go`                                | all pre-existing message-pinning tests pass unchanged                                                                                                                    |
| 89 call sites rewritten (`NewRejection`/`WrapCorruption`/`NewCorruption` → `newCoded`/`wrapCoded`) across 19 files; unused `errorfamily` imports dropped                                     | 19 resource files                          | vet + lint green                                                                                                                                                         |
| `requireID` / `fetchByID` take a `CatalogEntry`, not a code string                                                                                                                           | `ids.go`, `helpers.go`                     | `internal_test.go` passes entries; its wire-value expectations stay literals                                                                                             |
| `invalidRequestCode` const alias in `transactions.go` removed (9 uses → the entry)                                                                                                           | `transactions.go`                          | vet green                                                                                                                                                                |
| `NewCurrency` returns `ErrCurrencyInvalidLength` / `ErrCurrencyInvalidCharacters`; `ParseWebhookPublicKey` returns `ErrWebhookKeyNoPEMBlock` / `ErrWebhookKeyNotRSA` (classified Rejections) | `types.go`, `webhooks.go`                  | `TestPublicConstructorsReturnCodedErrors`; live text verified: `[rejection:wise.currency.invalid_length] currency must be exactly 3 letters, got 2`                      |
| `rejectionUnsupportedChallenge` returns `error`, not `*errorfamily.Error` (typed-nil trap removed)                                                                                           | `ott.go`                                   | vet green                                                                                                                                                                |
| `TestCatalogEntriesMatchTheirDerivedErrors`: every entry matches `newCoded`/`wrapCoded` output through two oops layers; no cross-entry matches; `Classify` equals the entry family           | `catalog_test.go`                          | green                                                                                                                                                                    |
| CHANGELOG: `Unwrap` moved to "Changed" with the "test `*APIError` last" warning; public-constructor text change recorded; catalog under "Added"                                              | `CHANGELOG.md`                             | dprint clean                                                                                                                                                             |
| README: third sentinel family "SDK failure catalog" with snippet; `docs/error-codes.md`: item 3 → `wise.HasCode`, new "SDK failure catalog" section                                          | `README.md`, `docs/error-codes.md`         | snippet identifiers vetted in-package; md-go-snippets check green                                                                                                        |
| FEATURES: two rows; 52 anchors re-pointed by content after the rewrite shifted lines                                                                                                         | `FEATURES.md`                              | anchor-check 106/106                                                                                                                                                     |
| AGENTS: catalog convention rewritten (entries, `newCoded`/`wrapCoded`, no cosmetic parents), `requireID`/`fetchByID` entry rule, error-handling idiom                                        | `AGENTS.md`                                | anchor-check green                                                                                                                                                       |
| `docs/DOMAIN_LANGUAGE.md`: "Catalog entry" row                                                                                                                                               | `docs/DOMAIN_LANGUAGE.md`                  | dprint clean                                                                                                                                                             |
| TODO_LIST: two harvested items closed (`Unwrap` under "Changed"; erraudit re-run), art-dupl item narrowed                                                                                    | `TODO_LIST.md`                             | anchor-check green                                                                                                                                                       |
| `flake.nix` fileset lists `catalog_test.go`                                                                                                                                                  | `flake.nix`                                | flake check passes that derivation                                                                                                                                       |

## b) PARTIALLY DONE

1. **The tree is still flat.** `erraudit tree` now lists 74 named errors with
   0 node violations, but `0 relationships · 95 wrap sites (0 attributed)`.
   Probe result (scratch package, deleted afterwards): erraudit draws edges
   only from `%w` / `family.wrap` at package level. Parent entries
   (`ErrRejected` → 20 children, `ErrCorrupted` → 39) would make the tree
   two-rooted, but a parent chained into an entry is appended to every
   derived error's text (`errorfamily.Error.Error()` renders its cause) and
   the runtime errors still would not match the parent. Recorded in AGENTS
   as "do NOT add cosmetic parents". The family tier is
   `errorfamily.Classify(err)`; that is documented, not enforced.
2. **`generic_return` count is unchanged at 58.** The 58 functions return a
   union (API error types, catalog entries, context wraps); what they
   construct is now fully named and matchable, but the rule still fires
   because the signature is still `error`.
3. **README "Error Handling" opener** still leads with the 7-branch
   `AsType` chain; the catalog section is appended further down.
4. **Tests are plain `go test`.** No Ginkgo `Describe` for the catalog; no
   godoc `Example*` for `errors.Is(err, ErrX)`; the error-surface matrix has
   no catalog dimension.
5. **Snippet verification is in-package only** (a throwaway `_test.go` in
   `package wise`), not the AGENTS-prescribed scratch module compiled
   against the pinned tag and master.
6. **Two internal parse helpers still return uncoded oops errors**
   (`parseWiseTimestamp`, `parseEnum`). Every caller wraps them with an
   entry, so nothing consumer-reachable is uncoded, but the invariant
   "every caller wraps" is enforced by review, not by types.

## c) NOT STARTED

1. **Commit the catalog batch** (31 dirty files).
2. `nix run .#apidiff` vs v0.18.0 — now covers both batches (6 `Unwrap`
   methods, 5 matchers, `CatalogEntry`, 59 entries, 2 public-constructor
   error-text changes).
3. `nix run .#pre-release` and the AGENTS-mandated full buildflow run after
   the `flake.nix` change is committed.
4. bank-sync audit for `AsType[*wise.APIError]` ordered before a subtype
   (carried over from report 1; untouched).
5. HARVEST of section (f) below into `TODO_LIST.md` (the new items; the
   carried-over ones are already there from report 1).
6. `docs/releases/` notes for the next version.
7. `docs/status/` archive ritual (36 unarchived reports; cadence gate red)
   and the archived-planning-doc annotate findings (82) that keep the
   pre-commit hook red.
8. `nix flake check --all-systems`.
9. `checks.pre-commit` decision (delete vs. add a prek config).

## d) TOTALLY FUCKED UP!

Nothing lost, nothing reverted, nothing committed broken. Three self-inflicted
wounds in this batch, each caught by a gate:

1. **Three scripted edits corrupted `errors.go` in a row** (a name-map regex
   that matched zero entries; a godoc rewrite that left doubled quotes
   `""`; `golines` moving the `//nolint` directive off the `errors.New`
   line so the sentinel constructor stopped being suppressed). Each was
   repaired by another regex. Four wasted cycles. Root cause: patching a
   generated block with successive regex passes instead of regenerating it
   from one source of truth.
2. **The 4 new entries were written with the wrong family** (Corruption
   instead of Rejection) because the family-derivation loop skipped them;
   caught only by reading the generated output. `TestCatalogEntries…` and
   `TestPublicConstructorsReturnCodedErrors` now pin the family, so it
   cannot recur silently.
3. **Two test fixtures were wrong on first write** (`NewCurrency("EURO")`
   trips the length check, not the character check; `errors.New` in a test
   trips err113).

Carried over, pre-existing, NOT caused by this session: `checks.pre-commit`
fails (`prek run --all-files`: no hooks found; no prek config in the repo);
docs-gates annotate/audit-all/cadence red on archived docs; CI red on Spec
Drift (stale OpenAPI snapshot); `go.mod` reads `go 1.27.3` against a
documented steady state of `1.26`.

Also noticed, unexplained: `.github/badges/coverage.json` and `flake.lock`
were dirty at session start, I unstaged them before commit `5e5200a`, and
they have since disappeared from `git status` without a commit of mine.
Either the auto-git daemon handled them or something reverted them; not
investigated.

## e) WHAT WE SHOULD IMPROVE!

1. **Decide whether the family tier needs a matcher.** `errorfamily.Classify`
   is the documented parent tier, but `APIError.ErrorFamily()` is also
   Rejection, so a `wise.IsRejection(err)` would be true for every Wise 4xx
   and mislead. The honest question a consumer asks is "did Wise answer, or
   did the SDK fail before/after the wire?" — that is
   `errors.AsType[*wise.APIError]` (Wise answered) vs `CatalogEntry` match
   (SDK failed). Consider one named matcher for that split, and nothing
   more.
2. **Make "every caller wraps the uncoded parse helpers" a type-level
   fact** — e.g. the helpers return a private struct type that cannot be
   returned as `error` without going through `wrapCoded`. Small, removes a
   review-only invariant.
3. **Regenerate, do not patch.** The catalog block is generated from a
   table (code, family, message); keep that generator in `scripts/` so the
   next 20 entries do not repeat the regex wounds.
4. **Error-surface matrix gets a catalog dimension** so a future entry
   added without `newCoded`/`wrapCoded` coverage fails the matrix.
5. **README order**: matchers → catalog → typed-error table. The three
   tiers are now all real; the page should read in the order a consumer
   reaches for them.
6. **AGENTS dependency section is stale** against the module cache:
   `go-retry v0.9.0` and `go-error-family v0.12.0` are what `go list`
   resolves, while AGENTS documents `v0.7.1` and `v0.11.0`. Either the doc
   or the pin-sync gate is wrong; not checked which.
7. **Tooling debt (same list as report 1)**: `checks.pre-commit` with no
   config; `go 1.27.3`; buildflow preflight warnings (flake-parts locked
   twice, 1.18 GB state DB, deprecated `all` blame alias, 4 network-fetched
   dprint plugins, `go-auto-upgrade` in `skip_steps`).

## f) Up to 50 things to get done next (25 real ones; padding to 50 would be noise)

| #  | Task                                                                                                                                                                      | Impact | Size |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ | ---- |
| 1  |~~ Commit the catalog batch (`--no-verify` or after the docs-gates debt is cleared)                                                                                          ~~ routed — tracked in the living docs (harvest-verified) | High   | S    |
| 2  |~~ `nix run .#apidiff` vs v0.18.0; read it for both batches                                                                                                                  ~~ routed — tracked in the living docs (harvest-verified) | High   | S    |
| 3  |~~ Audit bank-sync for `AsType[*wise.APIError]` ordered before a subtype                                                                                                     ~~ routed — tracked in the living docs (harvest-verified) | High   | S    |
| 4  |~~ Decide the family-tier matcher question in (e)1; build it or record the decline                                                                                           ~~ routed — tracked in the living docs (harvest-verified) | High   | S    |
| 5  |~~ `nix run .#pre-release` (race + shuffle + lint + flake + apidiff)                                                                                                         ~~ routed — tracked in the living docs (harvest-verified) | High   | M    |
| 6  |~~ Full `buildflow --fix --build-mode=full` after the `flake.nix` commit                                                                                                     ~~ routed — tracked in the living docs (harvest-verified) | High   | M    |
| 7  |~~ Fix or remove `checks.pre-commit` (no prek config)                                                                                                                        ~~ routed — tracked in the living docs (harvest-verified) | High   | M    |
| 8  |~~ Resolve `go 1.27.3` in `go.mod`                                                                                                                                           ~~ routed — tracked in the living docs (harvest-verified) | High   | S    |
| 9  |~~ Reconcile AGENTS dependency versions with `go.mod` (go-retry, go-error-family)                                                                                            ~~ routed — tracked in the living docs (harvest-verified) | Medium | S    |
| 10 |~~ Save the catalog generator in `scripts/` (table → `errors.go` block)                                                                                                      ~~ routed — tracked in the living docs (harvest-verified) | Medium | S    |
| 11 |~~ Type-level "uncoded parse helpers cannot escape unwrapped" (e)2                                                                                                           ~~ routed — tracked in the living docs (harvest-verified) | Medium | S    |
| 12 |~~ Add the catalog dimension to `TestErrorSurfaceMappingMatrix`                                                                                                              ~~ routed — tracked in the living docs (harvest-verified) | Medium | S    |
| 13 |~~ Ginkgo `Describe("SDK failure catalog")` spec                                                                                                                             ~~ routed — tracked in the living docs (harvest-verified) | Medium | S    |
| 14 |~~ `ExampleHasCode` / `ExampleIsRetryable` / `ExampleCatalogEntry` compile-only twins                                                                                        ~~ routed — tracked in the living docs (harvest-verified) | Medium | S    |
| 15 |~~ Reorder README "Error Handling": matchers → catalog → typed-error table                                                                                                   ~~ routed — tracked in the living docs (harvest-verified) | Medium | S    |
| 16 |~~ Scratch-module compile of the README snippets against the pinned tag and master                                                                                           ~~ routed — tracked in the living docs (harvest-verified) | Medium | S    |
| 17 | ~~HARVEST this table's new rows (9-16) into `TODO_LIST.md`~~ done 2026-12-01, harvested into `TODO_LIST.md` P3 Open                                                       | Medium | S    |
| 18 |~~ Write `docs/releases/v0.19.0-release-notes.md` once the version is decided                                                                                                ~~ routed — tracked in the living docs (harvest-verified) | Medium | S    |
| 19 | ~~Refresh the vendored OpenAPI snapshot so CI Spec Drift is green~~ done 2026-12-01: already tracked as the Spec Drift row harvested from the 14-18 report (TODO_LIST P3) | Medium | M    |
| 20 |~~ Archive ritual for `docs/status/` (36 unarchived, cadence gate red)                                                                                                       ~~ routed — tracked in the living docs (harvest-verified) | Medium | M    |
| 21 |~~ Annotate the 82 struck-without-verdict items in archived planning docs                                                                                                    ~~ routed — tracked in the living docs (harvest-verified) | Medium | M    |
| 22 |~~ `flake.lock`: `go-nix-helpers.flake-parts.follows = "flake-parts"`                                                                                                        ~~ routed — tracked in the living docs (harvest-verified) | Low    | S    |
| 23 |~~ `VACUUM` the 1.18 GB buildflow state DB                                                                                                                                   ~~ routed — tracked in the living docs (harvest-verified) | Low    | S    |
| 24 |~~ Point `dprint.json` at store-path plugins (4 network fetches)                                                                                                             ~~ routed — tracked in the living docs (harvest-verified) | Low    | M    |
| 25 |~~ `nix flake check --all-systems` before the release tag                                                                                                                    ~~ routed — tracked in the living docs (harvest-verified) | Medium | M    |

## g) Questions I can NOT figure out myself

1. **Family-tier matcher:** do you want a `wise.IsSDKFailure(err)`-style
   matcher for the split "Wise answered vs. the SDK failed around the wire"?
   It is the one remaining question the catalog does not answer by name, and
   a naive `IsRejection` would be wrong (Wise 4xx are also family Rejection).
   I can build it or record the decline; which is the product decision.
2. **Commit discipline for the remaining batch:** the pre-commit hook is red
   on pre-existing docs-gates debt (archive ritual over ~36 reports and 82
   annotate findings). Do you want me to clear that debt so hooks pass
   normally, or keep committing with `--no-verify` and route the debt to
   TODO_LIST?
3. **`go.mod` `go 1.27.3` and the stale AGENTS dependency versions**
   (`go-retry`, `go-error-family`): is 1.27 the intended floor and the docs
   simply lag, or are the pins the accident? The pin-sync gate is green, so
   I cannot tell from the tree which side is authoritative.

_Waiting for instructions._
