# OpenCMMC Engineering Quality Constitution

**Status:** Proposed mandatory engineering and release standard  
**Applies to:** The entire OpenCMMC product, repository, build and release system  
**Effective scope:** All new features, existing capabilities, maintenance changes, migrations and production releases  
**Relationship:** This constitution governs the Guided Requirement-to-Evidence Workbench and every other OpenCMMC capability.

## 1. Governing rule

**Every quality dimension must earn 10/10 independently.**

A 10 is an evidence-backed acceptance result, not an aspiration, subjective rating, average, or marketing claim. A high score in one dimension cannot offset a failure in another. If a dimension is not demonstrated, it is **NOT VERIFIED**, not a 10.

No feature is complete merely because it compiles, looks finished, passes a happy-path demonstration, or has been merged. Completion requires implementation, verification, security review appropriate to risk, documentation, and release evidence.

## 2. The ten mandatory quality dimensions

### Q1. User experience and accessibility — 10/10
- A first-time intended user can complete the primary task without undocumented assistance.
- Language, navigation, errors, and recovery instructions are understandable to the intended audience.
- Keyboard operation, focus behavior, contrast, screen-reader semantics, zoom and responsive behavior are tested against documented accessibility criteria.
- Destructive or consequential actions are clear, deliberate and recoverable where technically possible.
- Acceptance evidence: task-based usability results, accessibility checks, and regression tests for critical flows.

### Q2. Requirement and domain correctness — 10/10
- Requirement catalogs, standards, control mappings and explanatory content are version-pinned and traceable to authoritative sources.
- Authoritative source text is distinguishable from interpretation, examples, generated guidance and user assertions.
- Imports and transformations are reproducible, independently reconciled and checked for omissions, duplicates and identifier drift.
- Unknown, incomplete, conflicting or unsupported source material remains explicitly unresolved.
- Acceptance evidence: source manifest, digests, reconciliation report, schema validation and negative tests.

### Q3. Implementation guidance and technical soundness — 10/10
- Instructions are actionable, scoped, technically reviewed and version-aware.
- Platform examples identify assumptions, prerequisites, limitations and cases where the example is insufficient.
- No instruction is represented as universally adequate without evidence.
- Acceptance evidence: reviewed guidance, reproducible fixtures and tests for documented implementation paths.

### Q4. Evidence integrity, provenance and traceability — 10/10
- Evidence artifacts are distinct from their mappings to requirements and objectives.
- Provenance, scope, collection method, timestamps, ownership, review history, integrity and limitations are represented where applicable.
- One artifact may support multiple requirements without collapsing requirement-specific rationale or findings.
- Hash integrity is never represented as authenticity, relevance or control effectiveness.
- Missing, contradictory, stale under applicable policy, insufficient and unreviewed evidence remains visible.
- Acceptance evidence: data-model tests, migration tests, export reconciliation and adversarial evidence-state tests.

### Q5. Security, privacy and sensitive-data handling — 10/10
- Threat models cover the actual application architecture, local browser boundary, filesystem, imports, exports, dependencies, update path and build/release pipeline.
- Authentication, authorization, session handling, CSRF, origin/host validation, input validation and secrets handling are tested at relevant trust boundaries.
- Sensitive-data collection is minimized; local/offline behavior and any network behavior are explicit.
- Encryption, CUI handling, isolation and security properties are claimed only when implemented and independently verified.
- Vulnerabilities and security findings have documented severity, ownership, remediation and retest.
- Acceptance evidence: threat model, security test results, dependency review, adversarial tests and independent review appropriate to release risk.

### Q6. Readiness accuracy and decision integrity — 10/10
- Status labels distinguish user assertions, attached evidence, reviewed evidence, observed behavior and independently verified effectiveness.
- No artifact, hash, policy statement, automated suggestion or incomplete catalog silently produces a positive compliance conclusion.
- Rollups are explainable, conservative and traceable to underlying requirement-level decisions.
- Reports disclose scope, baseline, source versions, assumptions, unresolved items and limitations.
- Acceptance evidence: truth tables, negative tests, independent review of representative reports and zero false-positive promotion in the defined test corpus.

### Q7. SSP, policy and operational evidence coherence — 10/10
- System boundaries, SSP statements, policies, implementation activities, evidence, reviewer findings and remediation are connected through explicit traceability.
- Policy statements are not treated as proof that a technical or operational safeguard works.
- Conflicts between documented claims and observed evidence are surfaced, not hidden.
- Exports preserve the links and distinctions.
- Acceptance evidence: end-to-end traceability tests, conflict fixtures and export/import validation.

### Q8. Automation quality and human control — 10/10
- Automation removes repetitive work without inventing facts, silently changing user decisions or weakening assurance.
- Every automated action has defined scope, permissions, inputs, outputs, failure behavior and auditability.
- High-impact or irreversible actions require explicit authorization and suitable confirmation.
- Automated conclusions expose their basis and uncertainty; humans retain required decision authority.
- Acceptance evidence: permission-boundary tests, failure injection, audit tests and adversarial prompt/input tests where AI is involved.

### Q9. Interoperability and portability — 10/10
- Supported operating systems, architectures, formats and integration boundaries are explicitly documented and tested.
- Imports and exports are versioned, validated, deterministic where required, and fail safely on unsupported or malformed data.
- Backward compatibility and migration behavior are tested against representative prior workspaces.
- Offline and air-gapped workflows are tested as distinct deployment conditions, not inferred from a local demo.
- Acceptance evidence: platform matrix, compatibility fixtures, migration tests and verified offline/air-gap procedures.

### Q10. Reliability, recoverability and operability — 10/10
- Critical workflows have defined failure modes, safe recovery behavior and observable diagnostics.
- Backups and restores are tested, not merely documented; recovery preserves integrity and avoids silent overwrite.
- Performance, resource use, concurrency and data-volume limits are measured against published targets.
- CI, release artifacts, attestations and deployment procedures are reproducible and independently verifiable.
- Acceptance evidence: reliability tests, fault injection, backup/restore drills, platform CI results and release verification records.

## 3. Non-negotiable invariants

The following are release blockers:

1. **Zero false assurance:** no unsupported positive readiness or effectiveness conclusion.
2. **Zero silent data loss:** failures and migrations cannot silently discard or overwrite user data.
3. **Zero undocumented assumptions:** material assumptions, scope limits and dependencies are recorded.
4. **Zero unverified security claims:** claims match tested implementation and the actual deployment boundary.
5. **Zero hidden network behavior:** network access and external data transfer are disclosed and controlled.
6. **Zero unresolved critical defects:** critical security, integrity, correctness or data-loss defects block release.
7. **Zero fabricated provenance:** sources, evidence, test results, approvals and attestations must be real and verifiable.
8. **Zero bypassed release gates:** protected approvals and independent reviews cannot be waived by an implementation shortcut.
9. **Zero misleading certification language:** readiness tooling is not represented as certification, accreditation or an official assessment.
10. **Zero quality averaging:** a failed dimension cannot be offset by another dimension.

## 4. Required verification record

Every feature and release candidate must have a quality record containing:

- Change summary, owner and affected components.
- Requirements, threat boundaries and explicit non-goals.
- Acceptance criteria mapped to Q1–Q10 where applicable.
- Test inventory and actual command/results, including failures.
- Static analysis, dependency and security review results appropriate to risk.
- Data migration, compatibility, backup and recovery results where applicable.
- Known limitations, unresolved risks and explicit NOT VERIFIED items.
- Reviewer identity, review scope, date and disposition.
- Build provenance, artifact digest and release approval references when producing a release.

A test that was not run must be marked **NOT RUN**. A test that failed must remain visible until resolved or formally dispositioned within the applicable non-release scope. Do not report a test as passing based on source inspection or an intended command.

## 5. Scoring and release decision

Each dimension receives one of these evidence states:

- **10/10 VERIFIED:** all applicable acceptance criteria pass and evidence is attached to the quality record.
- **BELOW 10:** one or more applicable criteria fail.
- **NOT VERIFIED:** evidence is missing, incomplete, stale or not independently reviewable.
- **NOT APPLICABLE:** only with a written rationale approved by the designated reviewer; it cannot be used to conceal an unassessed risk.

A release candidate is eligible for approval only when:
- all ten dimensions are 10/10 VERIFIED or have a narrowly justified NOT APPLICABLE disposition;
- all non-negotiable invariants pass;
- required independent reviews and protected approvals are complete;
- release artifacts and attestations verify;
- no critical blocker remains.

This is a non-compensatory gate. No average score is calculated. A feature may be merged for further development under repository policy while still being explicitly NOT RELEASE-READY.

## 6. Apply the constitution to the existing platform

This standard applies retrospectively as an assessment framework to:
- requirement catalogs and source imports;
- workspaces, evidence records, findings and readiness rollups;
- SSP/policy workflows and exports;
- CLI and local browser UI;
- authentication, session security and local data handling;
- backup, restore and migration;
- platform packaging, installers and release artifacts;
- optional scanners, proof engines, integrations and AI-assisted capabilities;
- documentation, support procedures and release claims.

Applying the constitution does not mean existing capabilities have already passed it. Each area must be assessed and its evidence recorded. Findings become tracked remediation work with severity, owner, acceptance criteria and release impact.

## 7. Engineering workflow

For every change:

1. Define user outcome, authoritative requirements, scope and non-goals.
2. Identify affected quality dimensions and trust boundaries.
3. Design for failure, misuse, recovery and backward compatibility.
4. Implement the smallest complete change.
5. Add positive, negative, boundary, regression and adversarial tests.
6. Run the documented verification commands and preserve actual results.
7. Review security, data integrity, accessibility and operational impact.
8. Update user documentation, limitations and quality records.
9. Obtain required independent review.
10. Release only through the protected production process.

## 8. Authority and change control

This constitution is the governing quality baseline for OpenCMMC engineering. Changes to the constitution require a documented rationale, review and explicit version history. A product deadline, customer request, demo, investor discussion or release target does not waive a quality gate.

**Definition of done:** implemented, tested, reviewed, traceable, recoverable, documented and verified. Anything less is work in progress.
