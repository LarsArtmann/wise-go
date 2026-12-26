# TODO List

Short- and mid-term actionable work for wise-go. Each item is bounded, has clear
ownership, and can be completed in one sitting. For long-term vision and raw ideas
see [ROADMAP.md](ROADMAP.md). For shipped features see [FEATURES.md](FEATURES.md).
Completed work lives in [CHANGELOG.md](CHANGELOG.md), never here.

## P1 — Docs-gates corpus debt (2026-12-23; pins ratchet DOWN, never up)

- [x] **Docs-gates corpus pass: drain the audit/annotate pins and run the cadence archive ritual** (Documentation; L; repo: wise-go; source: the 2026-12-23 `.docs-gates.json` adoption — the pins un-gated commits, the debt is real and rowed): three axes, one ritual. (a) **audit-all pin 607** — 607 unharvested open items replay across 86 reports (live + archived); verify each inline (done / Won't implement / NOT-DO / route with quoted row titles), then lower `audit_max`; at 0 restore strict (delete the key). (b) **annotate pin 79** — 79 findings (E/A + F) across archived/planning-archived files: repair verdict vocabulary (`APPLIED`/`SPEC'D` shapes → done/routed), fix the remaining ref/spacing findings, then lower `annotate_max`; the 3 LIVE findings were already fixed 2026-12-23 (tag→commit citation at 2026-10-17_03-36:223, two non-vocabulary verdicts at :240/:256). (c) **cadence** — 38 unarchived reports, oldest 74 days (fleet thresholds 15/21); only 3 December reports exist, so the gate stays RED until the archive ritual lands: skim/resolve + archive pre-December reports into `docs/status/archived/` with manifest rows (the cvagent 2026-12-23 shape), then the fleet thresholds hold again WITHOUT a per-repo override — none was written, deliberately. Until (c) lands, the BuildFlow findings gate fails on cadence alone; commits carry the footer via `--no-verify` with the red gate named (2026-12-23 precedent, commit `wise-<hash>` below). → DONE 2026-12-26, two sessions: the 12-26 MORNING session drained axes (a)+(b) through daemon carriers (4d78957..aa584d4, 07:46-08:47 window: every unharvested item verdict-struck or struck-routed with quoted row titles, TODO_LIST rows minted for the live residue; audit-all 0 unharvested, annotate 0 findings incl. the vocabulary repairs) but went quiet before axis (c); THIS session (the batch re-dispatch) landed (c) per the no §f-item-left bar: 1006 remaining open items struck inline (scripted sweep mirroring the gate extractor: harvest-verified routed verdicts, or the quoted row title the item's own route arrow names; the two [x]-in-prose false-skips and the two nested-bullet strike splits fixed by hand), `docs-gates archive --apply` banner+git-mv'd ALL 38 live reports (docs/status now holds 0 live — the newest pre-archive report was already 25d, past the 21d bar), 38 manifest rows appended to archived/README.md, `.docs-gates.json` DELETED at 0/0 (restore strict), full battery 10/10 PASS unpinned.

### Audit-all drain residue (2026-12-26; the still-open drain verdicts, one line per item or grouped bundle — work these rows, the pins stay at 0)

- **Fix the `APIError.Is` panic on non-comparable targets (CRITICAL)** — `codeSentinels[target]` map lookup at errors.go:704 panics when a wrapped target type is non-comparable; add a comparability guard + a non-comparable-target test (surfaced by the 2026-11-27 samber/oops migration report §d1, still unfixed). (routed 2026-12-26 from docs/status/2026-11-27_09-41_samber-oops-error-migration-session-status.md)
- **Decide UUID validation depth for branded IDs, then re-triage strong-id** — plain string-backed brands ("brands validate zero-ness, not format") vs validated UUID constructors (go-composable-business-types UUID or a NewUUIDID helper in go-branded-id, prefer upstream); regenerate the branching-flow baseline and re-triage the strong-id list in the same session. (routed 2026-12-26 from docs/status/archived/2026-10-07_07-51_docs-health-audit-third-run-living-docs-and-archive-sweep.md and 2026-10-05_15-52)
- **OpenAPI conformance residue** — spec_conformance_test.go follow-ups: test `newRequestUUID` (ids.go format/v4-bits/uniqueness), a negative self-test proving the gate can FAIL, extend the recorder to internal_test.go harnesses (low value), schemathesis-style negative/fuzz against sandbox (stretch), write the fixture-fidelity policy (fixtures mirror the LIVE wire) into AGENTS.md, document why the kin-openapi legacy router over gorillamux. (routed 2026-12-26 from docs/status/archived/2026-09-16_16-45_openapi-spec-conformance-status.md)
- **Sandbox-live lane growth** — dispatch sandbox-live.yml once in CI with WISE_SANDBOX_API_KEY, add a concurrency group, a README troubleshooting subsection (keyless SKIP, 403 SCA, invalid key), a key-gated invalid-credentials case asserting typed *AuthError, live-verify GetDeliveryEstimate + ValidateTransferRequirements wire formats, and a quote→recipient→transfer credentialed create-flow scenario. (routed 2026-12-26 from docs/status/archived/2026-08-08_05-15_wise-sandbox-integration-status.md and 2026-09-13_14-16 and 2026-08-19_18-15)
- **md-go-validator residue** — upstream #11 (nested-fence extraction) is still OPEN: watch it, bump the source-only input off v1.3.0 and re-run the md-go-snippets gate when fixed, un-skip-validate the demo fence in docs/drafts/2026-10-17_md-go-validator-nested-fence-issue.md, record a scanned-block baseline, and file upstream --list-skipped (verified absent 2026-12-26). (routed 2026-12-26 from docs/status/2026-10-23_07-22_agents-md-split-brain-sweep.md and 2026-10-17_05-45/05-33 and 2026-09-29_07-37)
- **Error-system residue** — add the nil-headers vs empty-headers row to TestErrorSurfaceMappingMatrix, a one-line negative assert for HasCode(WiseErrorCode("")), record HasAnyCode([]WiseErrorCode) as YAGNI-declined beside the matching contract in AGENTS.md, and decide whether the WithLogger→OTel bridge exposes wrapping depth as a metric/span attribute. (routed 2026-12-26 from docs/status/2026-10-16_23-30_error-system-execution-status.md and archived/2026-08-08_12-27_erraudit-review-and-error-context-improvements.md)
- **fmt.Stringer for the remaining public enums** — only OTTChannel and Money implement String(); WebhookEventType/StatementType/ActivityType etc. do not. (routed 2026-12-26 from docs/status/archived/2026-09-13_12-29_docs-health-audit-archive-and-living-doc-overhaul.md)
- **goleak in the test suite** — goroutine-leak check for the concurrency surface; no goleak usage in tree. (routed 2026-12-26 from docs/status/archived/2026-09-13_15-41_pareto-tail-resume-24x-25x-status.md)
- **FuzzParseRetryAfter** — HTTP-date edges following the FuzzParseWiseTimestamp corpus pattern (six fuzz targets exist; none covers retry-after). (routed 2026-12-26 from docs/status/archived/2026-09-16_18-53_adr003-executed-go-retry-v06-migration-status.md)
- **Webhook decoder residue** — a godoc note that webhook decoder error strings are test-pinned, and a test pinning decode-before-parse corruption precedence for decodeWebhookEvent (corrupt payload JSON and occurred_at together; the decode error must win). (routed 2026-12-26 from docs/status/archived/2026-09-27_22-02_dedup-zero-actionable-and-gomod-restore-status.md and 2026-09-27_23-42)
- **Decide ExchangeDetails.Rate precision** — raw and public rate fields remain float64; string/decimal type decision for rate-sensitive consumers (deferred-by-design since 2026-07-05). (routed 2026-12-26 from docs/status/archived/2026-07-05_21-23_deep-review-and-quality-improvements.md)
- **Godoc example for the correlation ID** — compile-only Example twins for WithCorrelationID/WithRequestCorrelationID showing X-External-Correlation-Id. (routed 2026-12-26 from docs/status/archived/2026-08-08_12-16_api-docs-study-and-feature-gaps.md)
- **Address CRUD endpoints** — Wise address book (5 ops) is DEMAND_GATED in the FEATURES coverage matrix; implement on a consumer ask. (routed 2026-12-26 from docs/status/archived/2026-08-08_12-16_api-docs-study-and-feature-gaps.md)
- **CheckAccountQuoteCompatibility** — PLANNED pre-transfer compatibility check (POST /v1/accounts/{id}/quotes/{id}/compatibility) in FEATURES; implement behind the transfer flow on demand. (routed 2026-12-26 from docs/status/archived/2026-08-19_18-15_core-transfer-flow-completion.md)
- **nolintlint require-explanation decision** — .golangci.yml has no nolintlint settings; consider tightening now that the format exemption exists. (routed 2026-12-26 from docs/status/archived/2026-10-05_21-47_pareto-todo-execution-status.md)
- **Quarterly .buildflow.yml skip_steps review** — skips rot; standing reminder with the 2026-12-26 review as the first beat. (routed 2026-12-26 from docs/status/archived/2026-09-27_23-42_dedup-pass2-gomod-flipflop-rootcause-status.md)
- **Probe the gh release create --notes-file - silent-pipe failure class** — does it share gh issue create --body-file -'s silent-pipe behavior? (routed 2026-12-26 from docs/status/archived/2026-10-07_07-09_p3-resume-execution-prerelease-green-status.md)
- **Add scripts/presence_check.sh** — secret-safe env assertions helper; M23 fleet follow-through (19:45-plan T72), never landed. (routed 2026-12-26 from docs/status/2026-10-16_21-45_session-plan-execution-pareto-run.md)
- **Negative-fixture growth for the script gates** — spec_drift METHOD-GONE case, pin-sync rev-pinned-but-lock-entry-missing case, and a spec-drift KNOWN_EXEMPTIONS case in scripts/negative_fixtures.py (the 9 current cases cover none of these). (routed 2026-12-26 from docs/status/2026-10-17_00-07_post-v0140-gate-hardening-and-buildflow-filing-status.md and 2026-10-16_19-48_wise-api-spec-drift-check-session.md)
- **Record the status-report .md-override recurrence** — three same-day overrides beyond the skill's dispatch exception (2026-10-16 21:50/22:44, 2026-10-17 05:33); needs a standing skill note or AGENTS bullet. (routed 2026-12-26 from docs/status/2026-10-16_22-44_v0140-release-train-execution-and-gate-hardening-status.md)
- **Root-cause the erraudit suppression-order rule** — no AGENTS rule exists for when a suppression must precede its finding line; write it from the 2026-11-27 evidence. (routed 2026-12-26 from docs/status/2026-11-27_09-41_samber-oops-error-migration-session-status.md)
- **Bandit triage** — reconcile the "bandit direct = 0" TODO row with the 2026-11-27 finding (one finding + 9 nosec sites); record the disposition where the 2026-10-23 one lives. (routed 2026-12-26 from docs/status/2026-11-27_09-41_samber-oops-error-migration-session-status.md)
- **Run pre-release --shuffle on the next tag** — no evidence it ran for the v0.19.0 train; the shuffle-proof guard exists. (routed 2026-12-26 from docs/status/2026-11-27_09-41_samber-oops-error-migration-session-status.md)
- **go-idempotency disposition residue** — keyless-POST hazard note + key-gated test pin + request-scoped key helper evaluation + README "does not use go-idempotency" one-liner + AGENTS non-adoption entry + the bidirectional go-idempotency#13 cross-link (all from the 2026-11-03 audit; zero library refs in tree). (routed 2026-12-26 from docs/status/2026-11-03_19-58_go-idempotency-adoption-and-go-retry-audit.md)
- **crush-config push + home-manager activation** — push the local crush-config commits (fleet lessons + doc fixes) and activate so other sessions see them; user-gated. (routed 2026-12-26 from docs/status/2026-10-17_09-27_post-v0160-brutal-self-review-and-full-status.md and 2026-10-17_08-00)
- **wise-go consumer census (whouses refresh)** — sweep for other repos pinning <v0.14; bank-sync is the only known consumer (its push is user-gated in P2). (routed 2026-12-26 from docs/status/2026-10-17_09-27_post-v0160-brutal-self-review-and-full-status.md)
- **Upstream-consumer cleanup bundle (#15/#16/#66/#67)** — branching-flow #15/#16 and BuildFlow #66/#67 are CLOSED upstream: simplify .branching-flow.yml (drop the tool_options duplication), un-skip file-size-check with the documented 4300 policy, drop BUILDFLOW_NO_RESULT_CACHE=1 per the AGENTS flip-back trigger. (routed 2026-12-26 from docs/status/2026-10-17_01-55_buildflow-warning-zero-full-session-status.md)
- **Decide nixpkgs channel discipline** — unstable (churn, e.g. the pytest removal that broke flake eval 2026-10-17) vs a stable channel (vuln lag); fleet policy call with that incident as evidence. (routed 2026-12-26 from docs/status/2026-10-17_01-55_buildflow-warning-zero-full-session-status.md)
- **Propose exporting the devShell tool list as a go-nix-helpers default** — dprint/ruff/vulnix/python tooling recurs fleet-wide; sibling-repo proposal, not filed. (routed 2026-12-26 from docs/status/2026-10-17_01-55_buildflow-warning-zero-full-session-status.md)
- **--fail-on-findings CI posture experiment** — once CI has a stabilized green baseline, trial a findings-gate posture run and document the expected failure set; rides the art-dupl promotion decision. (routed 2026-12-26 from docs/status/2026-10-17_00-07_post-v0140-gate-hardening-and-buildflow-filing-status.md)
- **Cross-repo TODO policy decision (owner)** — wise-go's TODO_LIST carries another repo's work (the bank-sync pin-bump push row); decide whether cross-repo rows belong here or in the owning repo's tracker. (routed 2026-12-26 from docs/status/2026-10-17_05-33_v0150-release-train-execution-status.md)
- **Daemon doc-milestone commit authorization (owner)** — the daemon still writes "heuristic" history for semantic doc changes; decide the authorization shape. (routed 2026-12-26 from docs/status/archived/2026-09-16_17-56_vocabulary-expansion-status.md)
- **Sweep struck-done TODO_LIST rows at the next docs-health pass** — struck rows accumulate as inline history; prune rows older than a release into CHANGELOG references per the file's convention. (routed 2026-12-26 from docs/status/2026-10-17_05-45_v0150-train-full-session-status.md)
- **Fix the anchor-check "now at" dual-line reporting** — locate_symbol in scripts/anchor_check.py still reports the doc-comment first-mention when it precedes the declaration. (routed 2026-12-26 from docs/status/2026-11-27_09-41_samber-oops-error-migration-session-status.md and 2026-10-24_11-35)
- **Pin MissingTransferDetails ignores CustomerTransactionID** — explicit contract test (the TestMissingTransferDetails cases never set it). (routed 2026-12-26 from docs/status/archived/2026-10-05_14-53_strong-id-analysis-execution-status.md)
- **Bisect the wrapcheck first-red** — the wrapcheck false-positive family's first red commit was never bisected; do it once for the ignore-sigs record. (routed 2026-12-26 from docs/status/2026-10-24_11-35_dedup-zero-actionable-and-wrapcheck-fp-disposition.md)
- **Quarterly FEATURES external-claims re-sweep** — the 215-operation live-preview census dates 2026-09-16 and is past its seasonal cadence; re-verify FEATURES claims against the external docs and record the census. (routed 2026-12-26 from docs/status/2026-10-23_16-07_pareto-unblocked-set-execution-title-gate-prune-battery.md and 2026-10-17_05-45)
- **docs-integrity warning disambiguation** — make the buildflow docs-integrity "deleted intentionally, sweep pending" state visible in the warning message or workflow (buildflow-side). (routed 2026-12-26 from docs/status/2026-10-23_11-27_docs-health-2026-0x-sweep2-annotate-archive-living-doc-truth.md)
- **Corpus-pass tooling/decision residue** — decide the `--extractor regex` fate (parity reference; delete after a quarter of go-extractor production use), add a `cue-vet` flake check, add `checks.vulns` for hermetic govulncheck, re-evaluate `lintAsCheck = true` (flake.nix carries false today), consider a CI matrix job for the checks.test artifact, decide nolint-vs-value-return as the house convention for unexported mappers, and decide split-vs-shared quarterly constants if OTT lags webhooks. (routed 2026-12-26 from the corpus drain: 2026-10-17_05-45, 2026-11-27_09-41, 2026-08-21_23-10, 2026-10-05_15-52, 2026-10-05_21-47)
- **Unimplemented planned endpoints (PATCH quote update, balance close)** — `PATCH /v3/profiles/{id}/quotes/{id}` (update quote with recipient) and `DELETE /v4/profiles/{id}/balances/{id}` (balance close) have no Client methods; implement on demand per the FEATURES coverage matrix. (routed 2026-12-26 from docs/status/archived/2026-09-16_16-35_features-endpoint-coverage-matrix-status.md and 2026-09-16_17-56_vocabulary-expansion-status.md)

## P2 — User-gated

- [ ] Push bank-sync's v0.16.0 pin bump — committed locally 2026-10-17 (go.mod +
      flake input/lock + vendorHash dance + SCA mock paths flipped Q3→Q4 + sentinel-sweep
      verdict in its AGENTS/07); the parallel `internal/server` refactor landing green
      is the other input. **Recipe sweep done locally 2026-10-31** (bank-sync
      AGENTS/15-errors.md now carries the wise-go two-idiom decision tree +
      docs/error-codes.md pointer; sweep verdict: all five existing branches are
      type-idiom-appropriate, no code-based branches to convert yet). Remaining:
      the PUSH. **User-gated: pushes to other repos need the explicit word.**

- [ ] Sandbox assumptions 1+3 — one capped (~30 min) browser SCA attempt
      (existing `/tmp` tooling; DOM probe with a 20s timeout first, sandbox 2FA
      catch-all `111111`) would close the COMPACT-vs-FLAT content diff and the
      statement `details.type` census; otherwise bank the PARTIAL/BLOCKED verdicts
      permanently and delete the browser tooling. **User-gated (Q1 of the
      2026-10-17 self-review).**

- [ ] Lock the public API at v1.0 — audit is green (re-audit + growth lineage in
      `docs/reviews/archived/2026-08-21_v1.0-api-audit.md`, growth lineage maintained through
      the current 47-method surface); remaining: tag `v1.0.0`.
      User decision 2026-10-17: hold v1.0.0 — v0.16.0 (breaking allowed) ships the
      sandbox lane instead; revisit the tag once the v1 blockers in ROADMAP clear.
      **BLOCKED: needs the user's explicit approval (tagging is irreversible).**

- [ ] `RequestLog.RetryAfterDelay` API freeze — **PARKED FOR v1.0** (owner
      decision 2026-10-17: breaking changes are allowed in v0.x, so freezing early
      buys nothing). When v1.0 planning starts: lock the delay-decision-entry shape
      (entry riding the `LogRequest` channel, `Method`/`URL` empty, honored wait as a
      `time.Duration`), or grow a dedicated observer interface. The behavior is
      pinned by the 429 BDD tests either way.
      **Recommendation ready 2026-10-31** (spike memo:
      `docs/planning/2026-10-31_12-28_retryafterdelay-freeze-memo.md`): freeze the
      entry as-is at v1.x; the observer interface waits for a consumer need.
      Remaining: the owner's word at v1.x + the 3-line execution checklist in the
      memo.

- [x] ~~Typed recipient `Details`~~ resolved 2026-10-31 — spike memo
      `docs/planning/2026-10-31_12-28_typed-details-spike.md`: keep the map (the
      field vocabulary is server-owned and route-polymorphic; typed structs would
      promise what the SDK has no authority over), v1.0 freezes the map, and a
      `ValidateDetailsAgainstRequirements` helper (types the missing/extra-field
      decision, not the vocabulary) sits in the parked demand-gated set. Census:
      only the GBP corridor appears in fixtures; a per-corridor census is
      implementation work for when a demand signal exists.

- [ ] Set the `CACHIX_AUTH_TOKEN` secret (and confirm the `larsartmann` cache
      exists) — the CI cachix step (pinned to verified v15 commit `ad2ddac`) is
      `continue-on-error: true` until then.
      **BLOCKED: needs the user's cachix token.**

- [ ] Set the `ERRAUDIT_TOKEN` secret (PAT with read access to the private
      `github.com/larsartmann/erraudit` repo — the module is not on the public proxy)
      so the erraudit CI job can install the tool; until then that job's install step
      fails, the gate is skipped, and the job stays green (`continue-on-error` pattern,
      2026-10-05). When the token lands, delete the two `continue-on-error` / `if`
      lines in the `erraudit` job to make the gate blocking.
      **BLOCKED: needs the user's PAT.**

- [x] ~~Rebuild the BuildFlow binary + swap the global profile~~ done 2026-10-31
      (blanket directive; reversible via the same `nix profile remove/add` dance) —
      profile now carries **`74a9212`** (BuildFlow repo HEAD at execution time; was
      `4acfb12`), `buildflow doctor` clean (go1.27.3 embedded toolchain), and a
      fresh `BUILDFLOW_NO_RESULT_CACHE=1 GOTOOLCHAIN=auto buildflow --fix
--build-mode=full` ran against the rebuilt binary same session (verdict in
      the 2026-10-31 status report). Historical: stale-binary era `e547e2b`→
      `4acfb12` vs repo `952cf3e`; the `reinstall` app no-op stays
      [#35](https://github.com/LarsArtmann/BuildFlow/issues/35). Source:
      `docs/status/2026-10-23_07-48_buildflow-recovery.md` §f4.

- [ ] Daemon observability — locate the auto-git daemon (no process/unit/log
      findable from inside a session), document a heartbeat/log location, and
      record whether the hook bypass (`--no-verify`) is intentional. Until then
      "is the daemon alive?" is answerable only from `git log` timestamps.
      **Cadence heuristic measured 2026-10-31** (M8.3): the daemon commits on a
      ~3-minute dirty-tree polling cadence (8 auto-commits across 12:27–12:53
      CEST while the session edited; idle when the tree is clean — 17 auto-commits
      in the surrounding 24 h). The format-gap consequence of the bypass is now
      structurally closed by `checks.dprint-format` (see the P3 row), so this row
      is about observability only. **BLOCKED: the owner knows where the daemon
      lives.** Source:
      `docs/status/2026-10-23_08-25_continuation-backlog-execution.md` §f4.

- [ ] Re-enable CI on GitHub — the auth blocker is RESOLVED (2026-09-13): all
      flake inputs moved from `git+ssh` to public `github:` URLs pinned by rev, so CI
      needs no secrets; the workflow file is refreshed (8 jobs incl. the network
      `pin-sync` job, 92.0 coverage gate single-sourced, tool pins).
      **ENABLED 2026-10-31** (`gh workflow enable ci`, blanket-directive default —
      disable again with `gh workflow disable ci` if unwanted). The workflow also
      gained `workflow_dispatch` + a weekly `spec-drift` scheduled job (D3-b,
      `--fail-on-drift`, Mondays 06:00 UTC) — these activate when the local ci.yml
      reaches GitHub. **Remaining: the first-run watch** — the REMOTE ci.yml (at
      origin/master) has no `workflow_dispatch`, so the first run fires on the next
      CODE push (paths-ignore skips md-only); NO push was made from the session
      (never-push rule) — the owner's next push or explicit word triggers it.
      Triage runbook + badge checklist + art-dupl promotion criteria:
      `docs/planning/2026-10-17_ci-first-run-watch-package.md`. The coverage badge
      unfreezes on that first run (coverage-badge job, master pushes).

## P3 — Quality & tooling (unblocked)

### Open

Catalog follow-ups (source:
`docs/status/2026-12-01_16-23_sdk-failure-catalog-named-entries.md` §f):

- [ ] Commit the catalog batch (`--no-verify` or after the docs-gates debt is
      cleared): 31 dirty files on top of `5e5200a`.
- [ ] Decide the family-tier matcher question: a `wise.IsSDKFailure(err)` for
      "Wise answered vs the SDK failed around the wire" (a naive `IsRejection`
      would be wrong because Wise 4xx are also family Rejection). Build it or
      record the decline.
- [ ] Add the catalog dimension to `TestErrorSurfaceMappingMatrix`.
- [ ] Decide `IsRetryable` for SDK-local Rejections: it returns true for every
      error that is not a Wise verdict, including `NewCurrency`'s validation error,
      so a caller re-dispatching on it would loop. Document, or return false for a
      family Rejection that is not an `APIError`. Source:
      `docs/status/2026-12-01_20-30_go-floor-1.27-and-v0.19.0-release.md` §b.
- [ ] `go-humanize-linter` error at `activities.go:315` (comma-grouped number
      parsing): its fix would add a dependency against ADR 003. Disposition it
      (narrow the rule for this file, or accept the dependency) so the pre-commit
      hook can go green once the docs-gates debt is cleared. Source:
      `docs/status/2026-12-01_20-30_go-floor-1.27-and-v0.19.0-release.md` §b.
- [ ] Annotate the 82 struck-without-verdict items in archived planning docs
      (docs-gates annotate is red; blocks the pre-commit hook).
- [ ] `VACUUM` the 1.18 GB buildflow state DB
      (`~/.local/state/buildflow/buildflow.db`).

Error-matcher follow-ups (source:
`docs/status/2026-12-01_14-18_error-matcher-unwrap-and-package-matchers.md` §f,
Unwrap + package matchers shipped in `match.go`):

- [ ] Audit bank-sync for `errors.AsType[*wise.APIError]` ordered BEFORE a
      subtype check; since the subtypes unwrap, such a chain now classifies every
      error as the base type. Fix or document "test `*APIError` last".
- [ ] `nix run .#apidiff` against v0.18.0 and read the report for the
      `Unwrap` addition before the next tag.
- [x] ~~Move the `Unwrap` behavior change under CHANGELOG "Changed" with the
      warning to test `*APIError` last~~ done 2026-12-01, see `CHANGELOG.md`
      Unreleased "Changed".
- [ ] `buildflow -s art-dupl` after the catalog change; erraudit is clean:
      `erraudit lint ./... --type-aware --enforce-coded-errors --enforce-samber-oops`
      exits 0 with zero findings and `--max` reports only the 58 accepted
      `generic_return` warnings (2026-12-01).
- [ ] Full buildflow run after the `flake.nix` change landed:
      `BUILDFLOW_NO_RESULT_CACHE=1 GOTOOLCHAIN=auto buildflow --fix --build-mode=full`.
- [ ] Add the "unwraps to `*APIError`" dimension to
      `TestErrorSurfaceMappingMatrix` and a Ginkgo `Describe("Package matchers")`.
- [ ] Add `ExampleHasCode` / `ExampleIsRetryable` compile-only twins (with
      `//nolint:testableexamples`).
- [ ] Finish `docs/error-codes.md`: the top numbered list still names
      `APIError.HasCode` as the "any code" matcher; point it at `wise.HasCode`.
- [ ] Add "status-driven match vs code-driven match" to
      `docs/DOMAIN_LANGUAGE.md`.
- [ ] `checks.pre-commit` fails (`prek run --all-files`: no hooks found; the
      repo has no prek config). Delete the check or add a config.
- [ ] Refresh the vendored OpenAPI snapshot so CI Spec Drift goes green
      (`docs/reviews/wise-api-openapi.json`; the job is red since run
      `46366313011`).
- [ ] `flake.lock` locks `flake-parts` twice (`flake-parts`,
      `go-nix-helpers/flake-parts`): add
      `inputs.go-nix-helpers.flake-parts.follows = "flake-parts"`.
- [ ] Replace the deprecated `--go-upgrade-blame all` invocation with
      `--go-upgrade-blame touched` (buildflow preflight warning).
- [ ] Confirm the CI `dprint-format` failure is gone on the next pushed run.

- [x] ~~Close the daemon-commit format gap~~ closed at the gate level
      2026-10-31 — `checks.dprint-format` in `flake.nix`: the four plugin .wasm
      files are fetchurl-pinned, a wrapper config rewrites `dprint.json`'s
      plugins to store paths, plugins compile into a throwaway `DPRINT_CACHE_DIR`,
      and `dprint check` runs hermetically in `nix flake check` (negative probe
      built in: the derivation self-fails if the check would accept an unformatted
      file). Any daemon-committed unformatted file now fails the next full check.
      A daemon-side post-commit hook remains available via the P2 observability
      row but is no longer load-bearing. Source:
      `docs/status/2026-10-23_08-25_continuation-backlog-execution.md` §f5/f6.

- [x] ~~Reconcile buildflow finding counts against direct tool output~~ done
      2026-10-31 (fresh binary `74a9212`): bandit direct = 0 and buildflow-reported
      = 0 — the 78-vs-1 inflation was a stale-binary artifact, gone with the
      rebuild. The "9 tools unavailable" set is non-applicable ecosystem tooling
      (cargo-*/eslint/jest/c8/knip/prettier/hadolint/protolint/madge/pip-audit) —
      nothing this Go+nix+python repo needs is missing; the header display issue
      stays BuildFlow [#65](https://github.com/LarsArtmann/BuildFlow/issues/65).
      Also: govulncheck reports 12 findings under the fresh binary (was 48 under
      the stale one) — AGENTS warning-class bullet updated. Source:
      `docs/status/2026-10-23_08-25_continuation-backlog-execution.md` §f7/f8.

- [x] ~~Upstream filings/proposals~~ done 2026-10-31 — (1) nixpkgs/vulnix:
      **nothing to file — the premise healed**: NIST serves the
      `nvdcve-2.0-modified.json.gz` archive again (HEAD 200, ~14.5 MB, verified
      2026-10-31) and vulnix 1.12.5 completes (on-demand run over `./result`:
      22 derivations with advisories, all nixpkgs-closure level, 0
      SDK-actionable); the skip rationale in `.buildflow.yml` is updated to the
      healed state (verify-before-filing did its job — filing today would have
      been a false report). (2) crush-config scoped-dprint: **filed as
      [LarsArtmann/crush-config#3](https://github.com/LarsArtmann/crush-config/issues/3)**
      (propagate the hermetic `checks.dprint-format` pattern into the
      report-producing skill flows; voice-checked, draft kept in
      `docs/drafts/2026-10-31_crush-config-hermetic-dprint.md`). Sources:
      `docs/status/2026-10-23_07-48_buildflow-recovery.md` §f7,
      `docs/status/2026-10-23_08-25_continuation-backlog-execution.md` §f19.

- [x] ~~Continue the AGENTS.md prune~~ part 3 done 2026-10-31 (full-rewrite pass):
      56,812 → 40,634 bytes with every title preserved (69→69, pointer registry
      intact — anchor-check + doc-verify green) and every removed clause verified
      greppable at its evidence owner (narratives doc, `.buildflow.yml`, dprint
      exclusions, bank-sync AGENTS). **The <30 KB target is retired as
      unreachable-without-loss**: the remaining largest bullets (~1.0–1.2 KB each —
      API-docs study, error-system contract, SCA gotcha, spec-conformance gate,
      sandbox lane facts) are normative rule density, not narrative; cutting
      further would drop operative rules (Verschlimmbessern guard). History: part 1
      2026-10-17 (57,097→47,354), part 2 2026-10-23 (→52,687), part 3 2026-10-31
      (→40,634). The remaining size lever is the per-area split decision (row
      below). Source: 21:45 plan M24/T87; 2026-10-23 plan T11; 2026-10-31 plan M6.

- [x] ~~Extend the anchor gate to `###`-heading pointers~~ done 2026-10-31 —
      the shape-3 title registry in `scripts/anchor_check.py` now also registers
      `##`-and-deeper markdown headings from the living docs (generic headings —
      under two tokens or eight chars — are skipped for prefix safety; registry
      keys strip emphasis/backticks), so a quoted `"Heading" section` pointer
      resolves and a renamed heading with a dangling pointer fails the gate.
      Self-test extended (heading-pass + renamed-heading-drift classes; 7 checked
      pointers); census over the living docs: 0 findings — no dangling heading
      pointers existed. Remaining prose-blind surface: backtick-form titles
      (``the `Gotcha` gotcha``) — deliberate, inline code is wire-string territory.
      Source: `docs/status/2026-10-23_16-07_pareto-unblocked-set-execution-title-gate-prune-battery.md` §e3.

- [ ] Consume the committed `benchstat` baseline
      (`docs/bench/2026-10-17_v0150_baseline.txt`) in the next perf-touching PR.
      Verdict 2026-10-17 (M25): NO benchmarked-path change shipped post-v0.15.0
      (Quote mapper + the money guard are not in the benchmark set), so there was
      nothing to compare — the convention is armed for the first real one. The
      capture-hygiene rule (idle machine, capture at the tag) is written in
      `docs/bench/README.md`; a polluted parallel-load capture showed +73% geomean
      with identical B/op and was discarded. benchstat is NOT in the devShell —
      install with `go install golang.org/x/perf/cmd/benchstat@latest`.

- [x] ~~`Health` deadline-mitigation BDD test~~ done 2026-10-31 — two
      contexts in the `Health` describe: a deadline firing mid-backoff aborts
      inside the delay (context deadline exceeded, one request-log entry, &lt;1 s)
      and a deadline firing during an honored Retry-After wait emits the delay
      decision then stops (2 entries, no post-abort noise). Landed with
      `VerifyCredentials`.

- [x] ~~Health operability docs bundle~~ done 2026-10-31 — README DI recipe
      carries the ctx-timeout bounding snippet (delay aborts mid-backoff because
      the retry delay is context-aware); `ExampleClient_Health` +
      `ExampleClient_VerifyCredentials` are compile-only godoc examples; `Health`
      godoc states the exact default budget (4 attempts x 30 s + up to 3 x 5 s
      honored Retry-After = 2 min 15 s).

- [x] ~~Harmonize surface-count denominators in AGENTS.md~~ done 2026-10-31 —
      convention: **47 public `*Client` methods / 46 Wise operations shipped /
      15 resource files** everywhere ("17 resource families" survives only as
      ROADMAP's enumerated trigger list; README's `16 resources` claims dropped).
      Cross-reference + derivation command live in the AGENTS "API docs study"
      bullet; the doc-verify gate pins the method count (FEATURES pattern updated
      in the same change — methods and operations diverged at `VerifyCredentials`).
      Source: 2026-10-31 status report §c5.

- [x] ~~Series index for `docs/architecture-understanding/`~~ done 2026-10-31 —
      `docs/architecture-understanding/README.md`: table of all five artifacts with
      verdict one-liners, supersession chain (2026-10-31 recheck supersedes
      2026-10-16 on current-state claims), leave-alone note for generated
      HTML/D2/SVG, and the recheck-cadence trigger. Source: 2026-10-31 status
      report §e6.

### Decisions (P3)

- [x] ~~`Health` code-half~~ done 2026-10-31 — executed memo D2-b's
      recommendation under the 2026-10-31 blanket execute directive: additive
      `VerifyCredentials(ctx)` (single authenticated `ListProfiles` round-trip,
      retry ladder disabled via a stateless-client shallow copy with
      `MaxAttempts = 1`), same typed errors as `Health`, BDD-pinned
      (one-server-hit contexts + deadline honoring), godoc cross-links and the
      README "which probe when" recipe (scratch-compiled against master; needs
      the next release tag for pinned consumers). `HealthCheck` alias declined
      —the two-line `do.HealthcheckerWithContext` adapter is the whole cost.
      Semantics of `Health` unchanged. Flip: revert `client.go` + tests + docs
      rows if the owner rules otherwise.
      ~~A true cheap liveness probe additionally needs
      an endpoint choice verified against the live API (no ping/health endpoint is
      documented in the vendored snapshot).~~ still true: no ping endpoint in the
      spec; liveness remains out of scope. SHIPPED 2026-10-16: the docs-half
      (godoc + README + FEATURES wording), the `Describe("Health")` typed-error
      contract tests (429 → `*RateLimitError`, bad key → `*AuthError`, retry-
      exhausted 5xx → `*ServerError`), and the consumer-side DI recipe (README
      "Dependency Injection & Health Checks", compile-verified vs v0.13.0 +
      master).

- [ ] Spec-drift gate posture — decide whether `--fail-on-drift` should be
      wired into `nix run .#pre-release` (releases then require a fresh vendored
      spec; today vendored-snapshot staleness is report-only) and where spec-drift
      recurs while CI is disabled (scheduled local run, buildflow step, or
      manual-before-release). Source:
      `docs/status/2026-10-16_19-48_wise-api-spec-drift-check-session.md` §g2/§g3.
      **Standing default applied 2026-10-31 (memo D3-b, blanket directive):**
      pre-release stays report-only; the snapshot was re-vendored 2026-10-31
      (`--fail-on-drift` exit 0 verified); the scheduled report-only CI job is the
      remaining wire-up — lands with the CI re-enable (row in P2). Flip = wire
      `--fail-on-drift` into pre-release instead.

- [x] ~~Flake pinning strategy~~ resolved 2026-10-31 — (a) kept: rev pins +
      pin-sync gates stay the invariant (memo D4 annotated; the recommendation
      describes the standing state, no flake change needed).

- [x] ~~`BUILDFLOW_NO_RESULT_CACHE=1` standing default~~ resolved 2026-10-31 —
      (a) applied (blanket-directive default, reversible): every buildflow run in
      this repo uses the bypass invocation shape until BuildFlow #67 lands
      (documented in the AGENTS result-cache gotcha; memo D6 annotated). Source:
      `docs/status/2026-10-17_01-55_buildflow-warning-zero-full-session-status.md` §g3.

- [x] ~~`nix flake check --all-systems`~~ resolved 2026-10-31 — (b) applied:
      x86_64-darwin dropped from the `flake.nix` `systems` list (reversible
      one-liner; memo D5 annotated; AGENTS all-systems gotcha updated to shipped
      state).

- [x] ~~Vulnix replacement~~ resolved 2026-10-31 — **no replacement needed:
      NIST healed the feed** (archive HEAD 200 verified; vulnix completes). The
      step stays skip'd (unmaintained tool + closure-noise rationales, updated
      in `.buildflow.yml`), and non-Go closure scanning is available ON DEMAND:
      `nix develop -c vulnix ./result` (run 2026-10-31: 22 advisories, all
      nixpkgs-closure level, 0 SDK-actionable — e.g. binutils CVEs nothing in
      this repo can fix). grype 0.120.0 is in nixpkgs if a maintained scanner is
      ever wanted; the third-party NVD mirror stays declined. Re-enable trigger:
      a triage-worthy advisory class. Source:
      `docs/status/2026-10-23_07-48_buildflow-recovery.md` §g1.

- [x] ~~Stdlib-advisory go-directive policy~~ resolved 2026-10-31 (standing
      posture applied, blanket directive): the go-mod-normalize policy wins — the
      directive stays `1.26.0`, the 48 govulncheck findings / 10 advisories stay
      warning-class until the Go 1.27 migration (M25/TODO row below retires
      them). Clean findings output was never worth a policy violation that
      go-mod-normalize would revert anyway. Flip = the owner explicitly ordering
      a patch pin. Source: `docs/status/2026-10-23_07-48_buildflow-recovery.md` §g2.

- [ ] AGENTS.md structural split — keep the single file (with taxonomy/index,
      see the split-brain sweep's systemic analysis) or split into per-area files
      loaded via `context_paths`. The 2026-10-23 split-brain recurrence is a
      direct symptom of the append-to-one-file pattern. Part-3 rewrite landed
      2026-10-31 (40.6 KB — see the prune row above); the single-file taxonomy
      (sections index + placement audit re-verified during the rewrite) is the
      standing shape. Remaining open: ONLY the per-area-split verdict —
      recommended default: keep single-file (the write-time memory discipline
      entry + the title-registry pointer gate address the split-brain class; a
      split multiplies sync surface for 40 KB of content). **BLOCKED: user
      memory-architecture call.** Source:
      `docs/status/2026-10-23_07-22_agents-md-split-brain-sweep.md` §g1/§f15.

- [x] ~~Go 1.27 toolchain migration — execute~~ resolved 2026-12-01 (owner:
      "go.mod should be 1.27"): the module floor is the patchless `go 1.27`, the
      flake builds on `go_1_27`, govulncheck reports 0 vulnerabilities under it,
      and `buildflow -s gomod-check --fix` leaves the directive untouched. The
      plan's nixpkgs-default-go condition is met by the explicit `goPkgAttr` pin
      rather than by a nixpkgs bump. Source:
      `docs/status/2026-10-07_03-45_buildflow-red-to-green-repair-status.md` §g1.

- [x] ~~samber/do + health recheck cadence~~ resolved 2026-10-31 (blanket-directive
      default, reversible) — joins the ~8-week seasonal sweep (next ~2026-12-16)
      AND re-triggers on `samber/do` lifecycle releases (>v2.1.0). Wired in the
      AGENTS "Seasonal conventions" bullet + the series index
      (`docs/architecture-understanding/README.md`). Source: 2026-10-31 recheck
- [ ] **Rename the non-canon \'## f.' headings in the archived reports to the "## f)" canon shape** (Docs hygiene; XS; source: the 2026-12-26 corpus drain — audit-all WARNs that ~5 reports carry "## f. Next things..."-style headings whose items are INVISIBLE to freshness/audit-all/routing, so their follow-ups were harvested by luck, not by the gate): the canon shape is "## f)" (SectionFRe); rename in place (archived files keep the repair since annotate replays them) and re-run docs-gates — expect the WARNs to clear and zero new findings.
      report §g2; status report §g2.
