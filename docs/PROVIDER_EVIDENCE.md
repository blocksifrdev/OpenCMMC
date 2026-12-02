# Authorized provider observations

OpenCMMC can collect selected configuration metadata with bounded read-only requests. The collector is separate from the loopback browser UI. It accepts explicit resource scope and consent. Tokens are read from the process environment, not command arguments or workspace records. It does not persist raw provider responses, identity names, credentials, or API error bodies. Output is a canonical JSON snapshot with fixed observation fields, response fingerprints, retrieval time and a hashed resource identifier. Hashing a resource ID is not anonymization.

## Current adapters

| Provider | Scope | Observation | Required access |
|---|---|---|---|
| GitHub | owner/repo | default branch protection flag, archived/disabled status | fine-grained repository metadata read |
| Entra ID | tenant UUID | default user app registration setting | Microsoft Graph Organization.Read.All and Policy.Read.All (or supported delegated equivalent) |
| Azure | subscription UUID | Defender for Cloud VirtualMachines pricing tier | Microsoft.Security/pricings/read |
| Google Cloud | project number | project lifecycle state | resourcemanager.projects.get |
| AWS | account number and commercial region | four S3 account public-access-block flags | s3:GetAccountPublicAccessBlock, STS caller identity; approved AWS CLI v2 |

Official endpoint references: [GitHub branches](https://docs.github.com/en/rest/branches/branches), [Graph organization](https://learn.microsoft.com/en-us/graph/api/organization-list), [Graph authorization policy](https://learn.microsoft.com/en-us/graph/api/authorizationpolicy-get), [Azure Defender pricing](https://learn.microsoft.com/en-us/rest/api/defenderforcloud/pricings/get), [Google project](https://docs.cloud.google.com/resource-manager/reference/rest/v3/projects/get), [S3 account public access block](https://docs.aws.amazon.com/cli/latest/reference/s3control/get-public-access-block.html).

## Collect and import

Use a short-lived, least-privilege token already issued through your approved credential workflow. Environment variables: GITHUB_TOKEN, OPEN_CMMC_ENTRA_TOKEN, OPEN_CMMC_AZURE_TOKEN, OPEN_CMMC_GCP_TOKEN. Never paste tokens into OpenCMMC, chat, repository issues or documentation. AWS uses a trusted, explicitly selected absolute AWS CLI v2 executable and its configured credential provider. Use only approved CLI configuration and trust stores; the CLI is an external trusted dependency. No shell is invoked.

```sh
opencmmc collect-evidence --provider github --resource owner/repo --out ./approved-encrypted/observation.json --approved
```

For AWS specify --provider aws, --resource ACCOUNT_NUMBER, --region us-east-1 and --aws-cli ABSOLUTE_PATH. For other providers substitute the documented resource ID and provider. Each output path must be new. The command does not update the workspace, create a quote or authorize execution.

In the Universal workspace evidence library choose **Import a provider observation**, review source and scope, and confirm authorized local encrypted storage. The importer validates the canonical schema, retains retrieval time as capture time, and deduplicates identical snapshots. Evidence is stored in its fixed shared topic; linking it to any criterion requires a separate human review. Imports are unsigned and can be fabricated by a caller: the original source and scope must be independently reviewed. Hashes bind bytes, not authenticity. The HTTP Date/Age window is only a response-date check, not proof of configuration freshness; AWS CLI output has unknown HTTP freshness. The app does not automatically establish compliance, completeness, enforceability or authority.

Run the collection command from an approved scheduler with controlled credentials and unique output names. Automatic ingestion, persistent external polling, cloud-wide coverage, signed provider provenance, source drift invalidation and governed corrective execution are not implemented in this slice. No live tenant qualification has been performed; deterministic fixtures are used for tests.
