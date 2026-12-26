# Archived status reports

Closed history. A report lands here only when every item is resolved — marked
inline as `~~item~~ done at <hash>`, `Won't implement`, `NOT-DO`, or routed to
TODO_LIST/ROADMAP. Do not open an archived file unless you need the original
wording for provenance.

## 2026-10-17 docs-health archive sweep

- `2026-09-16_15-30_docs-health-audit-v0110-docs-overhaul-and-archive-sweep.md` —
  RESOLVED + ARCHIVE: the last live 2026-0x-era status report. Every numbered
  item in §b/§c/§e/§f/§g carries an inline verdict (50/50 f-items verified
  against code or routed); §d is the deliberate unstruck process-failure
  record. Its follow-up queue (CI pins, SECURITY.md, coverage floor, erraudit
  gate, doc-verify hardening, CONTRIBUTING, the micro-batch) all shipped by
  v0.14.0; the user-gated set lives in TODO_LIST P2.

## 2026-10-16 docs-health archive sweep

- `2026-10-07_03-45_buildflow-red-to-green-repair-status.md` — RESOLVED +
  ARCHIVE: the red-to-green repair held (go 1.26 steady through v0.14.0); the
  erraudit divergence was filed (BuildFlow #34, closed) and the skip removed
  on verified evidence; the toolchain question is answered by the
  condition-gated migration plan.
- `2026-10-07_04-20_dual-phase-repair-and-tool-reevaluation-status.md` —
  RESOLVED + ARCHIVE: the re-verified verdicts (samber/lo census, binary
  freshness, max_file_size data) are the recorded truth; the three defects
  were filed the same day; residuals routed.
- `2026-10-07_05-14_docs-health-audit-v0120-living-docs-and-archive-sweep.md` —
  RESOLVED + ARCHIVE: every tooling ask shipped (md-go-snippets,
  release-notes-check, pre-release, shuffle-proof guard, CAMT test,
  baselines); the 2026-10-16 pass closed its banner-granularity gap.
- `2026-10-07_07-51_docs-health-audit-third-run-living-docs-and-archive-sweep.md` —
  RESOLVED + ARCHIVE: the maximalist per-item pass this report asked for is
  the 2026-10-16 sweep itself; its §f queue shipped or is routed; the AGENTS
  prune rides plan task M24.
- `2026-10-07_04-57_v0120-release-session-status.md` — RESOLVED + ARCHIVE:
  v0.12.0 shipped and verified end-to-end; every §b–§g follow-up carries an
  inline verdict from the 2026-10-16 maximalist pass (pre-release app,
  release-notes-check, shuffle-proof guard, RetryAfterDelay, fuzz/bench all
  shipped; credential-gated and user-gated residuals routed).
- `2026-10-07_06-07_p3-quality-tooling-sweep-status.md` — RESOLVED + ARCHIVE:
  the P3 tooling sweep landed (CAMT test, webhook fuzz/bench, conformance
  guard, coverage batch, md-go-snippets, release-notes-check, pre-release);
  the 2026-10-16 pass struck the remaining §b–§g items inline.
- `2026-10-07_06-34_p3-sweep-resume-defect-filing-lsp-rootcause-status.md` —
  RESOLVED + ARCHIVE: four tool-repo defects filed (#34 closed and absorbed,
  #35/#36 + md-go-validator #8 watch-gated), LSP phantom root-caused and
  fixed; the 2026-10-16 pass itemized the previously banner-granular §f.
- `2026-10-07_07-09_p3-resume-execution-prerelease-green-status.md` — RESOLVED +
  ARCHIVE: first end-to-end pre-release green + `--shuffle` verified; CI
  wiring and meta.description shipped since; user-gated residuals routed to
  the consolidated ask.
- `2026-10-07_07-35_go-retry-pin-drift-fix-status.md` — RESOLVED + ARCHIVE:
  the pin drift was fixed in-session (`3ed4fb4`); the class was closed
  structurally by `checks.pin-sync` + the peeled-commit realignment in v0.13.0
  (`7368a21`); the cross-project lesson landed in crush-config (`0607ed3`).
  Residuals (tag-pin strategy, fleet sweep, upstream proposals) routed to
  TODO_LIST/ROADMAP.
- `2026-10-07_08-22_v0.13.0-release-pin-sync-drift-discovery-status.md` —
  RESOLVED + ARCHIVE: v0.13.0 shipped; the 2026-10-11 session landed the
  fuzz/bench/typing tail; the `.buildflow.yml` erraudit-skip question was
  answered (BuildFlow #34 closed — the removal was correct, verified
  2026-10-16). The one open seed (hermetic tag-pin strategy) is routed to
  TODO_LIST as a user decision.

## 2026-10-07 docs-health archive sweep (v0.12.0 era)

- `2026-09-16_16-45_openapi-spec-conformance-status.md` — ANNOTATE + ARCHIVE: the
  OpenAPI conformance gate shipped in v0.12.0; suite reached 202/202.
- `2026-09-16_18-53_adr003-executed-go-retry-v06-migration-status.md` — ANNOTATE +
  ARCHIVE: the failsafe-go -> go-retry v0.6.0 migration executed; recorded in
  CHANGELOG `[0.12.0]`.
- `2026-09-16_17-56_vocabulary-expansion-status.md` — ANNOTATE + ARCHIVE: the
  8-label status vocabulary is live and gate-checked in FEATURES.md.
- `2026-09-16_16-35_features-endpoint-coverage-matrix-status.md` — ANNOTATE +
  ARCHIVE: the per-endpoint coverage matrix is live and gate-checked in FEATURES.md.

## 2026-10-07 docs-health archive sweep (second run — P3 build-out)

- `2026-09-27_22-02_dedup-zero-actionable-and-gomod-restore-status.md` — RESOLVED +
  ARCHIVE: the dedup extractions and the `go 1.26` restore held through v0.12.0
  (its "0 actionable" snapshot was superseded same-night by the 23-42 report).
  Residuals (webhook label typing, art-dupl gate, erraudit policy) routed to
  TODO_LIST/ROADMAP/AGENTS.
- `2026-09-27_23-42_dedup-pass2-gomod-flipflop-rootcause-status.md` — RESOLVED +
  ARCHIVE: the pass-2 extractions (`quoteAccountRequirements`,
  `decodeWebhookEvent[T]`) and the in-body directive placement are stable; the
  go.mod flipflop is settled at `go 1.26`. Residual decisions routed.
- `2026-09-29_07-37_README-webhook-snippet-validation-fix.md` — RESOLVED +
  ARCHIVE: the README webhook block passes `md-go-validator` and the check is
  wired as `checks.md-go-snippets`. Residual (Example alignment, upstream
  feedback, archived-doc scan policy) routed.
- `2026-10-05_14-53_strong-id-analysis-execution-status.md` — SHIPPED + ARCHIVE:
  the `CustomerTransactionID` / `OTTStatus.UserID` / `WebhookResource.ProfileID`
  brands landed in v0.12.0; the 30 declines are pinned in AGENTS.md. Residual
  (UUID validation depth, OTT `userId` ID-space check, `AccountID` naming)
  routed to TODO_LIST/ROADMAP.
- `2026-10-05_15-52_branching-flow-triage-panic-suppression-status.md` — SHIPPED +
  ARCHIVE: the two `//nolint:branching-flow:panic` suppressions are live and
  verified. Residual (SARIF baseline, generic-nolint test, `IdempotencyKey`
  brand) routed.
- `2026-10-05_21-47_pareto-todo-execution-status.md` — SHIPPED + ARCHIVE: all §a
  items reached v0.12.0 and the rollover questions resolved 2026-10-06; the
  residual quality items landed in the P3 sweep. Routed.
- `2026-10-06_14-16_q4-flip-execution-and-gates-status.md` — SHIPPED + ARCHIVE:
  the 2026Q4 webhook flip and the two never-run gates landed in v0.12.0; all §g
  questions resolved. Routed.
- `2026-10-07_03-57_session-status-unblocked-prep-release-readiness.md` — SHIPPED +
  ARCHIVE: the release prep landed (v0.12.0 tagged; Release objects published);
  superseded by the release session. Residual user-gated items routed to
  TODO_LIST.

## 2026-12-26 docs-gates corpus drain + archive sweep

The tq batch 000001a2b06fddc4794634252bea00000000 item-2 closeout: the 607-item
audit debt and the 79 annotate findings were already drained by the 12-26 morning
session (audit-all 0 unharvested, annotate 0 findings - its drain work rode the
daemon carriers); this sweep landed axis (c), the cadence archive ritual: 1006
remaining open section-f items struck inline with harvest-verified routed verdicts
(or the row title their existing route arrow names), then all 38 live reports
banner + git-mv here. The fleet thresholds (max 15 live reports, oldest max 21d)
now hold UNPINNED: both .docs-gates.json pins reached 0 and the config was deleted
(restore strict). Battery green with no override.

- `archived/2026-10-11_18-34_p3-unblocked-sweep-typing-fuzz-coverage-floor-status.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-11_19-20_p3-sweep-benchstat-coverage-attribution-gitleaks-status.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-16_08-52_todo-execution-cross-repo-lessons-and-buildflow-incident.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-16_19-41_session-debug-bank-sync-gettransfer-snippet.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-16_19-48_wise-api-spec-drift-check-session.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-16_20-41_samber-do-premise-review-and-health-findings.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-16_21-09_cross-repo-wise-go-audit-sca-typing-session.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-16_21-43_docs-health-full-audit-harvest-annotate-archive-sweep.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-16_21-45_session-plan-execution-pareto-run.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-16_22-16_erraudit-enforcement-triage.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-16_22-33_v0140-release-train-and-consumer-migration.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-16_22-35_superb-pareto-execution-health-anchor-gates-status.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-16_22-44_v0140-release-train-execution-and-gate-hardening-status.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-16_23-30_error-system-execution-status.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-17_00-07_post-v0140-gate-hardening-and-buildflow-filing-status.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-17_01-43_buildflow-warning-surface-zero-and-gate-repair-status.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-17_01-55_buildflow-warning-zero-full-session-status.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-17_03-36_docs-health-2026-0x-sweep-annotate-archive-living-doc-truth.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-17_05-33_v0150-release-train-execution-status.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-17_05-45_v0150-train-full-session-status.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-17_08-00_sandbox-lane-first-live-pass-ott-q4-flip-and-sca-automation.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-17_09-15_v0160-release-assumption2-correction-and-banksync-bump.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-17_09-27_post-v0160-brutal-self-review-and-full-status.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-23_07-22_agents-md-split-brain-sweep.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-23_07-48_buildflow-recovery.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-23_08-25_continuation-backlog-execution.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-23_11-27_docs-health-2026-0x-sweep2-annotate-archive-living-doc-truth.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-23_16-07_pareto-unblocked-set-execution-title-gate-prune-battery.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-23_17-14_unblocked-followups-agents-gotchas-anchor-boundary-status.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-24_11-35_dedup-zero-actionable-and-wrapcheck-fp-disposition.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-31_11-38_samber-do-health-recheck-self-review-status.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-31_12-57_superb-plan-round2-execution-full-backlog-sweep.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-10-31_14-35_verification-audit-self-review.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-11-03_19-58_go-idempotency-adoption-and-go-retry-audit.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-11-27_09-41_samber-oops-error-migration-session-status.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-12-01_14-18_error-matcher-unwrap-and-package-matchers.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-12-01_16-23_sdk-failure-catalog-named-entries.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
- `archived/2026-12-01_20-30_go-floor-1.27-and-v0.19.0-release.md` - all section-f items struck (harvest-verified routed verdicts); battery-verified before the move.
