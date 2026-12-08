# Project status and next steps

This is a maintained, evidence-linked snapshot of the public project as of
2026-12-08. A passing PR check is not a merged change, and the source-built
team hub preview is not a managed SaaS launch.

| Area | Available or verified | Next evidence needed |
| --- | --- | --- |
| Product and causal contract | [Proof boundary](proof-boundary.md) defines what `PROVEN` means and what remains an observation. | Collect a sanitized, repeatable check from a real user and record whether the diagnosis reproduces. |
| Engine, CLI and API | [Architecture](architecture.md), [API](api.md) and [first diagnosis](first-diagnosis.md) describe the released Linux 1.2.1 workflow. The CLI argument-validation fix in [PR #96](https://github.com/ClusterPilot-System/worldbisect/pull/96) and side-effect-free daemon help in [PR #101](https://github.com/ClusterPilot-System/worldbisect/pull/101), plus stray positional-argument rejection for `worldbisectd init` and `run` in [PR #103](https://github.com/ClusterPilot-System/worldbisect/pull/103), are merged with passing hosted checks; none is in a tagged release. | Validate first-use friction with someone outside the demo; turn a reproducible obstacle into a scoped issue. |
| CI integration | [CI baseline guide](ci-baselines.md) covers selected inputs, retention and failure-to-reproduce outcomes. [PR #95](https://github.com/ClusterPilot-System/worldbisect/pull/95) merged fail-fast `fail-on` validation on main; the published Action tag is unchanged. [PR #113](https://github.com/ClusterPilot-System/worldbisect/pull/113) merged multiline compare-command parsing with a regression test; this source change is not in the immutable Action tag. [PR #89](https://github.com/ClusterPilot-System/worldbisect/pull/89) proposes a stricter temporal baseline boundary. [PR #91](https://github.com/ClusterPilot-System/worldbisect/pull/91) proposes fail-closed handling of malformed, ambiguous and non-standard JSON baselines. Neither is merged. | Obtain independent review for both PRs, then verify merged behavior on completed default-branch runs. |
| Team hub and data | The [self-hosted preview](team-hub.md) has a separate trust boundary. [PR #99](https://github.com/ClusterPilot-System/worldbisect/pull/99) merged successful `-h`/`--help` exits for all hub subcommands with regression tests (all required checks passed); this source change is not a tagged release. [PR #83](https://github.com/ClusterPilot-System/worldbisect/pull/83) documents data lifecycle and offboarding for [issue #80](https://github.com/ClusterPilot-System/worldbisect/issues/80); it is not merged. | Review the data boundaries and gather operational evidence for the [SaaS launch gates](https://github.com/ClusterPilot-System/worldbisect/issues/63). Do not call the preview a hosted product. |
| Tests and integrations | [Integration validation](integration-validation.md) documents real-workload checks; [CI](https://github.com/ClusterPilot-System/worldbisect/actions/workflows/ci.yml) and CodeQL run on PRs. | Keep testing on supported AMD64 and native ARM64 runners, including failure and non-reproduction cases. |
| Packaging and release | The [release checklist](release-checklist.md) requires reproducible artifacts and immutable tags. [Release PR #78](https://github.com/ClusterPilot-System/worldbisect/pull/78) proposes 1.2.2 but remains unmerged. | Independent approval and all required gates before merging; then inspect published assets and update the Action installer digest in a follow-up PR. |
| Documentation and community | [First diagnosis](first-diagnosis.md), [feedback channels](../README.md#try-it-improve-it-share-a-useful-failure) and the [reviewdog integration](integrations/reviewdog.md) are public. | Ask for a concrete, sanitized CI reproduction; answer actual questions without repeating promotion in unrelated threads. |

## Community check (2026-12-07)

GitHub reports 3 stars (unchanged from the last recorded 3); this is not attributed to any single contribution. A [technical CI-bisect response](https://github.com/MaheshKok/IntelliGit/issues/453#issuecomment-7474693216) was published with WorldBisect affiliation and concrete ambiguity tests; no reply or adoption is claimed. [reviewdog #2821](https://github.com/reviewdog/reviewdog/issues/2821) was closed by its maintainer in favor of [PR #2881](https://github.com/reviewdog/reviewdog/pull/2881); no new reply since then. A [Dagda performance-budget discussion](https://github.com/dagda-framework/dagda/issues/172#issuecomment-7477187578) received a technical response disclosing WorldBisect affiliation, distinguishing budget alarms from first-bad-commit claims, and proposing same-runner endpoint confirmation plus an inconclusive outcome for noisy midpoints. No reply or adoption is claimed. A [GitHub Actions runner-fingerprint discussion](https://github.com/orgs/community/discussions/214139#discussioncomment-20211166) received a technical response from a disclosed WorldBisect maintainer on replay provenance and why mismatched runners remain inconclusive. No reply or adoption is claimed. Next outreach should answer a new, directly relevant question rather than repeat a project pitch.

## Run update (2026-12-08)

- Product: [PR #108](https://github.com/ClusterPilot-System/worldbisect/pull/108) merged after all required checks passed. The Hub CLI now rejects surplus operands after global `--help`/`-h`, with regression coverage.
- GitHub publication: [Discussion #109](https://github.com/ClusterPilot-System/worldbisect/discussions/109) explains three non-reproduction outcomes and their practical next checks. No adoption or star impact is inferred.
- Community: [c8y-ui-agent issue #31](https://github.com/Cumulocity-IoT/c8y-ui-agent/issues/31#issuecomment-7499032633) has our technical flakiness note; no maintainer response yet. [reviewdog issue #2821](https://github.com/reviewdog/reviewdog/issues/2821) remains closed without a new reply.
- Stars: 3, unchanged from the last recorded check. [PR #107](https://github.com/ClusterPilot-System/worldbisect/pull/107) was closed without merge because earlier commits failed the verified-signature gate; this verified replacement is [PR #110](https://github.com/ClusterPilot-System/worldbisect/pull/110).
- Next product step: review outstanding functional PRs and their checks; next community step: answer substantive feedback or find a new, relevant GitHub discussion without repeating previous outreach.

## Run update (2026-12-08, later)

- Product: [PR #111](https://github.com/ClusterPilot-System/worldbisect/pull/111) merged after CI, CodeQL, baseline demo and real-workload integrations passed. Hub subcommands now reject trailing operands after `-h` or `--help`; eight regression cases cover both forms across four commands. This is source on `main`, not a tagged release.
- Status: [PR #110](https://github.com/ClusterPilot-System/worldbisect/pull/110) merged with verified commits and passing checks. Stars remain at 3; no observed adoption or causal star attribution.
- Community: no new replies on [reviewdog #2821](https://github.com/reviewdog/reviewdog/issues/2821) or [c8y-ui-agent #31](https://github.com/Cumulocity-IoT/c8y-ui-agent/issues/31#issuecomment-7499032633). A relevant reply to [mobile-control #99](https://github.com/jkzh40/mobile-control/issues/99) was not published because the connected GitHub integration returned HTTP 403 for the write. The recent [CLI announcement #97](https://github.com/ClusterPilot-System/worldbisect/discussions/97) was not repeated. The verified public technical contribution this run is PR #111.
- Next: independently review the outstanding functional PRs and their protection gates; seek a new, directly relevant GitHub conversation where posting is permitted.

## Run update (2026-12-08, Action integration)

- Product: [PR #113](https://github.com/ClusterPilot-System/worldbisect/pull/113) merged. Compare mode now preserves arguments after newlines in the whitespace-separated `command` input; a Go-backed integration test requires the second-line argument. Four hosted workflows passed, including CI release gate, CodeQL, baseline demo and real-workload integrations. Local shell syntax, diff check and four action-mode Python tests passed; the local Go integration test could not run without a Go compiler. This is merged source, not a tagged Action release or observed user adoption.
- GitHub publication: [Discussion #114](https://github.com/ClusterPilot-System/worldbisect/discussions/114) gives a pinned-source YAML example, input-format boundaries and a request for sanitized feedback. No external reply or effect is claimed.
- Community and stars: 3 stars, unchanged from the last recorded 3. No new reply on [reviewdog #2821](https://github.com/reviewdog/reviewdog/issues/2821) or [c8y-ui-agent #31](https://github.com/Cumulocity-IoT/c8y-ui-agent/issues/31). No causal star attribution.
- Next: independently review the open baseline-safety PRs (#89 and #91); seek a directly relevant new GitHub question or feedback on the Action example. The separate release PR #78 and hub gates remain open.

## Working rule

Treat `planned`, `proposed in a PR`, `merged`, `released`, and `observed in a
user workflow` as different states. The linked issues and PRs are the live
source of truth for reviews and CI; this page tracks priorities, not a claim
of completed SaaS operations or user adoption.
