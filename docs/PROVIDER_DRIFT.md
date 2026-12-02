# Provider observation drift

OpenCMMC compares explicitly imported, normalized observations only when the provider, check and resource fingerprint match. A changed newer configuration marks previous linked reviews for reassessment even if a later snapshot reverts the setting. A damaged newer observation or conflicting values at the same timestamp yields source uncertainty. A different resource does not invalidate a review.

The evidence digest binds the normalized snapshot metadata. The original review, rationale and evidence references remain historical records. Current supporting counts exclude affected reviews; the existing priority queue includes them. A new supporting review must not link a superseded or uncertain provider observation. A human must review the current observation and its applicability.

The existing optional implementation request remains a minimal local planning draft, with no provider identifiers, observation values, evidence hashes, credentials, authority or payment approval. It can be validated by Execution Exchange intake; actual tenant binding, approved proposal, runtime authorization, execution and receipt verification are separate gates.

Limitations: only imported observations are compared. These unsigned snapshots are not independently authenticated source evidence; timestamps and identities need source and scope review. No external polling daemon, automated import, inferred compliance, automatic correction or live execution exists here. This feature is pending CI and live customer qualification.
