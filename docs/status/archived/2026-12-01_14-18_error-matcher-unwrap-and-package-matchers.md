> **Live remainder:** archived 2026-12-26 by the cadence ritual. All open rows were verified
> harvested/routed at archive time (freshness --audit-all + routing +
> annotate green over the corpus); owning sections live in the living
> docs (TODO_LIST.md, ROADMAP.md).

# Status: error-matcher layer (subtype `Unwrap` + package matchers)

**Scope.** This report covers ONE session: the "most superb error management
system" request, answered with subtype `Unwrap` methods and five package-level
matchers in `match.go`. Verified this session: `go vet .` (exit 0), `go test .`
(exit 0, 259 Ginkgo specs + Go tests), `golangci-lint run ./...` (exit 0, 0
issues), `nix run .#anchor-check` (106/106), `nix run .#doc-verify` (pass),
`nix flake check --keep-going` (ONE failing attribute: `checks.pre-commit`,
see d). NOT verified: `go test -race`, `nix run .#apidiff`, `BUILDFLOW_NO_RESULT_CACHE=1 buildflow --fix --build-mode=full`,
`buildflow -s erraudit` after the change, art-dupl, `nix run .#pre-release`,
any consumer repo (bank-sync) audit, coverage of `match.go`. Nothing is
committed; `match.go`, `match_test.go`, `client.go`, `flake.nix` are STAGED,
the rest is unstaged. Pinned commit: `f292eb5`. Report time: 2026-12-01 14:18.

## a) FULLY DONE

| Item                                                                             | Where                   | Evidence                                                                                                                  |
| -------------------------------------------------------------------------------- | ----------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| `Unwrap() error` on all six typed subtypes, returning the embedded `*APIError`   | `match.go:14-19`        | `TestTypedErrorsUnwrapToAPIError` (six types, through two oops layers + one `%w`)                                         |
| `HasCode(err, code)` package matcher                                             | `match.go`              | `TestPackageHasCode` (uncurated code, second entry, non-Wise error, nil)                                                  |
| `Code(err) (WiseErrorCode, bool)`                                                | `match.go`              | `TestPackageCode`                                                                                                         |
| `IsNotFound(err)` (status-driven)                                                | `match.go`              | `TestPackageIsNotFound` (also pins that `ErrResourceNotFound` needs a body code)                                          |
| `IsRetryable(err)` = the client's retry predicate, bound at `client.go:119`      | `match.go`, `client.go` | `TestPackageIsRetryable`; `TestIsRetryableContract` still green                                                           |
| `RetryAfter(err) (time.Duration, bool)`                                          | `match.go`              | `TestPackageRetryAfter`                                                                                                   |
| `isRetryableError` ladder in `client.go` deleted (one truth)                     | `client.go`             | build + lint green                                                                                                        |
| Flake fileset lists `match.go` + `match_test.go`                                 | `flake.nix`             | first `nix flake check` failed with "match.go does not exist" until the file was git-tracked; then that error disappeared |
| README "Shortcuts for the common questions" + decision-tree step 3 rewritten     | `README.md`             | `TestREADMECodeFencesReferenceRealSymbols` green; snippet identifiers vetted in-package                                   |
| `docs/error-codes.md` matching recipes rewritten                                 | `docs/error-codes.md`   | md-go-snippets check green in flake check                                                                                 |
| FEATURES: two new rows, three `client.go` anchors re-pointed by content          | `FEATURES.md`           | anchor-check 106/106                                                                                                      |
| AGENTS: "does NOT descend" contract flipped; retry entry points at `IsRetryable` | `AGENTS.md`             | anchor-check green                                                                                                        |
| CHANGELOG Unreleased "Added"                                                     | `CHANGELOG.md`          | dprint clean                                                                                                              |

## b) PARTIALLY DONE

1. **`docs/error-codes.md` is internally inconsistent now.** The top
   numbered list (lines ~1-20) still names `APIError.HasCode` as the
   "any code" matcher; only the recipes block at the bottom was rewritten.
2. **CHANGELOG placement.** The `Unwrap` change sits under "Added". It is a
   BEHAVIOR change: `errors.AsType[*APIError]` previously matched only bare
   statuses and now matches every subtype. A consumer that tests
   `AsType[*APIError]` BEFORE a subtype in the same if/else chain silently
   changes classification. It belongs under "Changed" with that warning.
3. **README "Error Handling" opener.** The 7-branch `AsType` chain at the
   top still stands; it is correct (tests `*APIError` last) but no longer
   the shortest story. Not simplified.
4. **Tests are plain `go test`.** The repo's behavior contract is Ginkgo
   (`TestErrorSurfaceMappingMatrix` is Go-test, the 429 BDD specs are
   Ginkgo). No `Describe("Package matchers")` spec; no row dimension in the
   mapping matrix for "unwraps to APIError".
5. **No real exhaustion-path test.** `IsRetryable` is pinned through oops
   layers, not through go-retry's actual `ErrExhausted` envelope. The
   existing retry-exhaustion tests still pass, so the path is covered
   indirectly, not directly for the new function name.
6. **No godoc `Example*` twin.** Repo convention pairs README snippets with
   compile-only `Example*` funcs (39 exist). None added for the matchers.
7. **`DOMAIN_LANGUAGE.md` untouched.** The distinction "status-driven match
   (`IsNotFound`) vs code-driven match (`ErrResourceNotFound`)" is a new
   domain phrase and is not in the glossary.

## c) NOT STARTED

1. `go test -race` / `nix run .#pre-release` (the one-command release gate).
2. `nix run .#apidiff` vs v0.18.0 (the `Unwrap` change is exactly the kind
   of thing apidiff exists for).
3. **Consumer audit in bank-sync** for `AsType[*wise.APIError]` checked
   ahead of a subtype. AGENTS names bank-sync as the consumer that paid for
   past error-system mistakes. Not looked at.
4. `buildflow -s erraudit` after the change (`Unwrap` returns bare `error`;
   the skill says stdlib-interface implementations are exempt, not re-run
   here). art-dupl on the six one-liner methods (below threshold per the
   gate's `-t 2 --type-aware` config, not re-run).
5. Full buildflow run (required after `flake.nix` touches, per AGENTS, once
   committed).
6. HARVEST of section (f) into `TODO_LIST.md` / `ROADMAP.md`.
7. `docs/releases/` notes for the next version.
8. Scratch-module compile of the new README snippet against the local tree
   (done in-package with a throwaway `_test.go`, which is weaker than the
   AGENTS-prescribed scratch module).
9. `nix fmt` (ran `gofumpt`/`golines` directly inside `nix develop`; the
   flake check's format checks passed, so equivalent, but not the canonical
   command).

## d) TOTALLY FUCKED UP!

Nothing destroyed, nothing reverted, no data loss. Three things went wrong
inside the session and were caught:

1. **A scripted test-file restructure produced a syntax error**
   (`match_test.go:119: expected declaration`): I split one test into five
   with a regex script instead of rewriting the file. Cost one cycle; fixed
   by rewriting the file whole. Should have written it whole the first time.
2. **First test run masked the exit code** (`go test | tail; echo $?`,
   printed `exit=0` next to a FAIL). This is literally the "Pipes mask gate
   exit codes" AGENTS gotcha. Caught because the FAIL line was visible;
   later runs capture the code un-piped.
3. **Over-strict assertion** on `Error()` equality after unwrap failed for
   `SCAChallengeError`, which overrides `Error()`. The assertion tested
   nothing about the change; removed.

Pre-existing, NOT caused by this session, but it makes
**`nix flake check` exit 1 on master right now**:

- `checks.pre-commit` fails: `prek run --all-files` → `No hooks found after
  filtering with the given selectors`. The repo has no prek/pre-commit
  config; `.git/hooks/pre-commit` is the BuildFlow hook. The check cannot
  pass in its current shape.
- CI run `46366313011` (scheduled, 2026-11-30): Spec Drift red (vendored
  OpenAPI snapshot stale), Nix Flake Check red on `dprint-format` (an
  unformatted file from a daemon commit; this session's `dprint fmt` runs
  incidentally repaired the local tree).

## e) WHAT WE SHOULD IMPROVE!

1. **Decide the compat story for `Unwrap` before release.** Either ship it
   as a minor with a loud "Changed" note and the "test `*APIError` last"
   rule, or hold it. Do not ship it silently under "Added".
2. **Collapse the README opener.** Lead with the five matchers; keep the
   full `AsType` chain as the "need the fields" reference.
3. **Finish the `error-codes.md` top list** so the doc teaches one shape.
4. **Add the matrix dimension.** `errorMatrixRow` should assert every typed
   row also unwraps to `*APIError`, so a future subtype added without
   `Unwrap` fails the matrix rather than a dedicated test.
5. **Consider `AsAPIError`-style sugar is NOT needed** (the unwrap makes
   `errors.AsType[*APIError]` the sugar). Resist adding a sixth matcher
   until a consumer asks.
6. **`IsRetryable` on an exhausted chain** returns `true` for an error the
   SDK already retried. The godoc says "like the client's built-in retry
   loop"; a caller re-dispatching on it loops again with a fresh budget.
   That is defensible, but it deserves an explicit sentence in the README,
   not only godoc.
7. **Tooling debt surfaced by this session:** `checks.pre-commit` with no
   config; `go.mod` says `go 1.27.3` while AGENTS documents steady state
   `1.26` (the "1.27 bump RECURRED" signature); `flake.lock` dirty at
   session start; buildflow preflight 5 warnings (flake-parts locked twice,
   state DB 1.18 GB, deprecated `all` alias, 4 network-fetched dprint
   plugins, `go-auto-upgrade` in `skip_steps`).

## f) Up to 50 things to get done next (25 real ones; padding to 50 would be noise)

| #  | Task                                                                                                                                                                                                                                                                                                        | Impact | Size |
| -- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ | ---- |
| 1  | ~~Move the `Unwrap` change under CHANGELOG "Changed" with the "test `*APIError` last" warning~~ done 2026-12-01 — the CHANGELOG Unreleased "Changed" section carries the Unwrap entry with the "In an if/else chain, test `*APIError` last" warning (the P3 error-matcher row was struck done the same day) | High   | S    |
| 2  | ~~ Audit bank-sync for `AsType[*wise.APIError]` ordered before a subtype; fix or document ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                                         | High   | S    |
| 3  | ~~ `nix run .#apidiff` vs v0.18.0; read the report for the `Unwrap` addition ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                                                      | High   | S    |
| 4  | ~~ Run `nix run .#pre-release` (race + shuffle + lint + flake + apidiff) ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                                                          | High   | M    |
| 5  | ~~ Finish `docs/error-codes.md` top list (item 3 → `wise.HasCode`) ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                                                                | Medium | S    |
| 6  | ~~ Add "unwraps to `*APIError`" to `TestErrorSurfaceMappingMatrix` rows ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                                                           | Medium | S    |
| 7  | ~~ Ginkgo `Describe("Package matchers")` spec for the five functions ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                                                              | Medium | S    |
| 8  | ~~ Rewrite README "Error Handling" opener around the matchers ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                                                                     | Medium | S    |
| 9  | ~~ Add `ExampleHasCode` / `ExampleIsRetryable` compile-only twins (with `//nolint:testableexamples`) ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                              | Medium | S    |
| 10 | ~~ Add "status-driven vs code-driven match" to `docs/DOMAIN_LANGUAGE.md` ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                                                          | Low    | S    |
| 11 | ~~ `buildflow -s erraudit` and art-dupl after the change; confirm 58 `generic_return` and nothing new ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                             | Medium | S    |
| 12 | ~~ Fix or remove `checks.pre-commit` (no prek config in repo) ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                                                                     | High   | M    |
| 13 | ~~ Resolve `go 1.27.3` in `go.mod`: intentional or revert to the documented steady state ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                                          | High   | S    |
| 14 | ~~ Refresh the vendored OpenAPI snapshot so CI Spec Drift goes green ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                                                              | Medium | M    |
| 15 | ~~ Commit; then the AGENTS-mandated `buildflow --fix --build-mode=full` run (touches `flake.nix`) ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                                 | High   | M    |
| 16 | ~~HARVEST this table into `TODO_LIST.md` (items 5-11) and `ROADMAP.md` (e)~~ done 2026-12-01, harvested into `TODO_LIST.md` P3 Open                                                                                                                                                                         | Medium | S    |
| 17 | ~~ Write `docs/releases/v0.19.0-release-notes.md` once the version is decided ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                                                     | Medium | S    |
| 18 | ~~ `flake.lock`: `inputs.go-nix-helpers.flake-parts.follows = "flake-parts"` (buildflow preflight duplicate) ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                      | Low    | S    |
| 19 | ~~ `sqlite3 ~/.local/state/buildflow/buildflow.db VACUUM` (1.18 GB, preflight warning) ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                                            | Low    | S    |
| 20 | ~~ Replace deprecated `--go-upgrade-blame all` with `--go-upgrade-blame touched` wherever it is invoked ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                           | Low    | S    |
| 21 | ~~ Point `dprint.json` at store-path plugins (4 network fetches on cold runs) ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                                                     | Low    | M    |
| 22 | ~~ Remove `go-auto-upgrade` from `skip_steps` or scope the skip to a build mode ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                                                   | Low    | S    |
| 23 | ~~ Re-verify the CI `dprint-format` failure is gone after the next push (watch the next run) ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                                      | Medium | S    |
| 24 | ~~ Decide whether `wise.Code` reads well at call sites vs `wise.FirstCode` (naming-review, one-off) ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                               | Low    | S    |
| 25 | ~~ Re-run `nix flake check --all-systems` before the release tag ~~ routed — tracked in the living docs (harvest-verified)                                                                                                                                                                                  | Medium | M    |

## g) Questions I can NOT figure out myself

1. **Compat appetite:** is "every subtype now unwraps to `*APIError`"
   acceptable as a MINOR release with a "Changed" callout, or do you want it
   held / staged (e.g. shipped only with the next major)? The change is
   correct Go and removes a real wart, but it reorders classification for
   any consumer that checks `*APIError` before a subtype, and that trade is
   yours.
2. **`go.mod` `go 1.27.3`:** AGENTS documents steady state `go 1.26` and
   names the 1.27 bump as a recurring daemon accident, yet erraudit needs
   1.27 and this line was committed inside the oops migration commit. Is
   1.27 the new intended floor, or an accident to revert?
3. **`checks.pre-commit`:** the repo has no prek/pre-commit config and the
   real hook is BuildFlow's. Should that flake check be deleted, or do you
   want a prek config created so the check has something to run?

_Waiting for instructions._
