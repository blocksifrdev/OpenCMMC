# Evidence health observation

The universal workbench checks approved local evidence copies when the customer views the workspace. Save an observation and a capture-age review window (1–3650 days; default 90) to compare subsequent integrity states against that baseline. No recorded decisions or evidence bytes are modified by a check.

The dashboard shows integrity failures, review-due files, clock issues, newly observed files, changed integrity states and distinct linked reviews/frameworks affected. Review age is based on the local capture timestamp, not on verified source freshness. Matching bytes do not establish authenticity, relevance or control effectiveness. Existing review decisions remain historical records.

For local scheduled checks, invoke the read-only command from an organization-approved scheduler, directing output only to approved encrypted storage:

```sh
opencmmc cmmc universal-observe --data-dir ./private-assessment --review-days 90 --fail-on-attention
```

The command emits a JSON observation and exits nonzero on integrity, age or clock issues when requested. It does not update the saved baseline. The browser action updates the baseline with explicit approval and normal CSRF/origin enforcement. IDs and topic associations may be sensitive; keep output private. The universal backup includes the recorded observation baseline as part of workspace JSON.

No continuous daemon, automatic external evidence collection, third-party credentials, telemetry, or corrective execution is included. External connectors need separate scope, least privilege, tenant authorization and source-specific freshness verification.
