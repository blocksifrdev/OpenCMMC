# Guided Requirement-to-Evidence Workbench

**Status:** Product design / implementation specification  
**Origin:** November 30, 2026 feedback from OpenCMMC user Ken Haynes  
**Branch:** `feature/guided-evidence-workbench`

## Product objective

Reduce the cognitive and administrative burden of CMMC readiness for small contractors and non-specialist operators. OpenCMMC should guide a user from an authoritative requirement to practical actions and evidence organization, without making the user navigate source publications unaided or overstating readiness.

This extends the existing offline-first evidence workbench. It does not replace, silently modify, or assert completeness of authoritative requirements or assessment procedures. Objective catalog coverage remains gated by source verification and independent reconciliation.

## Core user journey

1. **Choose a requirement.** Browse/search by requirement ID, domain, plain-language topic, readiness status, or relevant task.
2. **Understand it.** View a source-linked explanation, practical intent, scope notes, and applicability questions. Plain-language content must be identified as explanatory, not authoritative text.
3. **Plan implementation.** View a checklist of actions, implementation examples, platform-specific guidance, and owner assignment. Examples must not be presented as universally sufficient.
4. **Collect evidence.** See suggested evidence types and safe collection instructions. Upload or attach local artifacts; optionally record a locally collected observation. No cloud upload or external collection by default.
5. **Review evidence.** Check provenance metadata, file integrity, relevance, scope, recency according to user-defined policy, and gaps. File presence or hash integrity alone is not proof of effectiveness.
6. **Record determination.** User/reviewer records a decision and rationale, with unresolved evidence clearly surfaced.
7. **Maintain.** Track review date, assigned owner, change triggers, remediation, and evidence reuse across requirements.
8. **Export.** Produce a local report showing source versions, evidence relationships, review decisions, limitations, gaps, and next actions.

## Experience principles

- **Easy button:** one clear action, "Start guided implementation", for users who do not know where to begin.
- **Plain English:** explain acronyms inline; provide the authoritative source text and identifier beside the explanation.
- **Progressive disclosure:** present essentials first; detailed technical guidance and source references are available without overwhelming the user.
- **Evidence reuse:** a single artifact may support multiple requirements; maintain distinct mappings and reviewer rationale for each.
- **Offline-first:** local work remains functional without internet, account, or cloud service.
- **No false assurance:** distinguish user assertions, evidence integrity, evidence review, effectiveness verification, catalog completeness, and formal assessment.
- **Two complementary tracks:** the SSP/policy track and evidence-collection track converge in a shared requirement/evidence map; neither is a substitute for the other.

## Concierge experience: user-first release gate (December 2, 2026)

The customer's confidence, time, dignity and control take priority over feature density. Compliance is the service delivered through the experience. Security, correctness and evidence integrity remain non-negotiable.

### First screen and next action

- Welcome the user with "You don't have to figure out CMMC alone."
- Provide paths for a first-time user, an experienced practitioner, and someone resuming work. Make the first step obvious without forcing users through a tutorial.
- Offer a clearly labeled synthetic practice workspace before asking for real information. Explain what remains on the computer and what must not be entered until approved.
- Every screen answers: What am I doing? Why does this matter? What should I do next? Where can I get help?
- Put a single recommended next step beside secondary actions. Let users skip, resume or change their choice without losing work.
- Give specific, actionable recovery guidance in ordinary language. Say whether an attempted change was saved, rejected or uncertain; never imply saved progress without evidence.
- Use plain-language explanations first, then expandable authoritative IDs, source text, method and technical detail. Experts can go directly to the requirement index and evidence review.
- Show honest progress: reviewed, needs evidence, needs review and unresolved. Never call a workspace compliant solely from a completed checklist.
- Keep optional commercial services below completion of the user's immediate task; never block free workflows or require an account.
- Provide persistent contextual help, keyboard navigation, accessible labels, visible focus, and responsive layout. Never collect private URLs, credentials or actual evidence through public support channels.

### Experience acceptance (not yet implemented or measured)

- First-time adult operator and experienced IT practitioner each complete a synthetic requirement, record an evidence gap, attach approved practice evidence, and export a report without developer assistance.
- Target: first meaningful action within 60 seconds of opening a working app; first synthetic evidence record within five minutes. Measure actual times, completion, error recovery and user feedback; do not publish targets as achieved results.
- Test whether a reader at approximately age-12 reading level can explain what the product does, what it does not prove, and their next step. This is a readability standard, not a claim that the product is intended for children.
- Test expert direct navigation, interruption/resume, accessible keyboard operation and error recovery. Preserve all current session, Origin/CSRF and local-storage handling boundaries.
- Record feedback on whether the user felt guided and in control, not merely whether the workflow completed. Do not mark the customer-experience gate passed without real observations.

## Guided requirement view

Each requirement or verified objective should display, where available:

- Requirement ID and baseline/version.
- Exact source text and source citation/provenance.
- Plain-language explanation, clearly marked explanatory.
- Applicability and boundary questions.
- What the user needs to accomplish (action checklist).
- Implementation examples and platform-specific instructions, versioned and caveated.
- Suggested evidence categories, not guaranteed sufficiency.
- Responsible party and target review date.
- Status, gaps, notes, and POA&M/remediation linkage.
- Related requirements and shared evidence references.

## Evidence object and mapping model

Keep evidence artifacts and requirement mappings separate. One evidence object can be linked to multiple requirement/objective records, each with its own scope, rationale, and review outcome.

### Evidence object metadata

- Stable evidence ID.
- Local artifact reference/path and original filename.
- SHA-256 integrity digest (integrity, not proof of authenticity or control effectiveness).
- Capture/receipt timestamp and, where known, source-system and collection method.
- Artifact owner/submitter and reviewer.
- Scope/system/boundary, with minimal metadata and user-controlled disclosure.
- Artifact type and optional description.
- Review status, version/history, and policy-defined review/expiry date.
- Sensitive-content warning and approved handling confirmation.

### Requirement-to-evidence mapping metadata

- Requirement and objective IDs, plus catalog/baseline version.
- Evidence ID.
- How the evidence relates to the requirement and what it does/does not demonstrate.
- Applicable scope.
- Collection method (documented artifact, examine, interview record, test observation; method labels do not imply that OpenCMMC performed the method).
- Reviewer and review timestamp.
- Finding: supportive, insufficient, contradictory, stale per local policy, or not reviewed.
- Decision/rationale and follow-up action.

### Suggested states (not certification verdicts)

- `NOT_STARTED`
- `IN_PROGRESS`
- `EVIDENCE_ATTACHED`
- `REVIEW_NEEDED`
- `EVIDENCE_INSUFFICIENT`
- `USER_REPORTED_MET`
- `USER_REPORTED_GAP`
- `UNRESOLVED`

Existing conservative rollups and report labels must be preserved or carefully migrated. Avoid collapsing distinct evidence/reviewer states into a simple green "compliant" badge.

## Evidence collection assistant

For each requirement, the assistant should provide:

1. **What this means:** brief, non-authoritative explanation.
2. **What to do:** ordered actions and owner.
3. **Where to look:** safe, version-aware navigation instructions for common platforms where verified.
4. **What to save:** concrete evidence suggestions and scope caveats.
5. **What to avoid:** sensitive information, unsafe exports, overcollection, or evidence outside the authorized boundary.
6. **How to review:** checklist of relevance, scope, authenticity/provenance where verifiable, recency, completeness, and contradictions.
7. **Next action:** attach, request evidence, record gap, or set a review date.

## SSP and evidence track integration

- SSP/policy content describes the system boundary, implementation, roles, and organizational narrative.
- Evidence collection records artifacts and observations tied to each requirement.
- Provide a shared requirement index and status, with links between SSP statements and evidence mappings.
- Identify unsupported SSP claims as evidence gaps; do not treat policy language as evidence that technical safeguards operate.
- Reuse artifacts and mappings, but preserve separate conclusions per requirement.
- Export a traceability view: requirement → SSP statement → implementation activity → evidence → review/finding → remediation.

## Security and handling constraints

- Existing local storage is not application-encrypted at rest; do not represent the evidence store as encrypted. Users must use approved encrypted devices and authorized handling procedures before storing CUI.
- Do not upload, sync, transmit, or submit artifacts to third-party services by default.
- Do not collect credentials, secret keys, personal data, CUI, or sensitive system details beyond what the user's approved process requires.
- Any future integrations or collectors must be opt-in, narrowly scoped, read-only where possible, independently reviewed, and separately excluded from air-gapped builds when appropriate.
- Evidence export must warn about scope, paths, identifiers, hashes and sensitive contents.
- Preserve the existing local-session security protections and secure browser handling.

## Proposed incremental implementation

### Phase 1: requirement guide content and UX
- Add a structured, versioned guide format, separate from authoritative catalog data.
- Start with Access Control examples and clearly mark synthetic examples.
- Create a guided view with explanation, action checklist, evidence suggestions, and links to current workspace records.
- Keep the current CLI and JSON workspace format backward compatible.

### Phase 2: evidence mappings
- Add stable evidence object IDs and requirement mapping records.
- Enable reuse of one local artifact across requirements.
- Add mapping-specific review notes, scope, and findings.
- Migrate existing evidence references conservatively; no positive status is inferred.

### Phase 3: evidence store usability
- Search/filter artifacts and mappings.
- Show provenance, review date, file integrity and mapped requirements.
- Provide locally controlled export and backup/recovery coverage.
- Add test coverage for missing, duplicated, moved, stale-policy and contradictory evidence cases.

### Phase 4: track convergence and traceability
- Link SSP/policy statements, action plans, evidence and reviewer outcomes.
- Provide a traceability export.
- Add independent tests for report consistency and conservative rollups.

## Acceptance tests

- A first-time user can open a requirement and understand it without navigating external NIST/DISA publications.
- The interface separates source text from explanatory content and retains source/version provenance.
- Suggested evidence is explicitly guidance, not an assurance claim.
- The same artifact can be mapped to more than one requirement without duplicating the file.
- Evidence integrity checks do not automatically mark requirements met.
- An incomplete objective catalog or missing objective remains unresolved, never silently passed.
- Evidence gaps, contradictions and user-reported status are visible in exports.
- Existing workspaces remain readable; migrations preserve original decisions and evidence references.
- All work remains local and offline in the core workbench.
- Tests verify that neither evidence attachment nor policy text alone can elevate readiness to a validated effectiveness claim.

## Feedback acknowledgement

Ken Haynes's November 30, 2026 feedback independently identified the need for (a) a centralized evidence store, (b) an approachable plain-English implementation path for nontechnical owners, (c) requirement-specific evidence guidance, and (d) convergence between the SSP path and evidence collection. This specification captures those product inputs; it does not claim that these capabilities have shipped.
