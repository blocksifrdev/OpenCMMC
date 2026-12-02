# OpenCMMC v1.0.0-rc.12 | Guided Customer Workbench

**Preview only.** Free, open-source local readiness workbench for Windows and Linux.
Not an official assessment, certification, SPRS score, government submission,
independent methodology approval, or permission to handle controlled data.

## Designed around you

- Clear welcome and next actions, with a practice-first option using made-up data.
- Explanatory guidance, suggested actions and evidence ideas for all 15 Level 1
  and 110 Level 2 requirement identifiers. This is draft assistance, not normative
  requirement wording or an independently reconciled assessment-objective catalog.
- Search by topic, requirement ID or recorded status.
- Review-activity progress, save confirmation and a readable local report.
- A local evidence library with optional non-sensitive names and explicit reuse
  of existing verified file references. Linking evidence does not change findings.
- A browser backup option for approved encrypted download destinations, bounded
  to 64 MiB of source data. The archive itself is not encrypted.

The preview retains the requirement/objective baseline and conservative rollups,
local-only binding, per-port sessions, exact form authentication, Origin/CSRF
checks and no mandatory external services. The official Level 2 objective list
still requires independently verified import; no claims of completeness are made.

## Install and try safely

Select the correct portable archive and independently verify checksums and the
GitHub/Sigstore provenance and SBOM. Extract on approved storage. Use the bundled
launcher and confirm the displayed version. Do not delete the existing local
assessment directory during upgrades. Practice with synthetic data first.

## Release gates

Publication requires the exact release branch and all existing package,
four-platform native smoke, Chromium, vulnerability scanning and provenance
checks to pass. Previously published RC.11 artifacts remain unchanged.
Independent security, content, assessor-methodology and physical Chromebook
acceptance remain outstanding. No general availability claim is authorized.

App-level encryption, signed native installation, multi-workspace switching
and integrated restore UI remain outstanding. Follow organization-specific
approval and data handling policies.

## Prepublication validation

The source candidate at `e205cce1c35f764c6aafde15872fcce4de1aa026` passed [CI including Chromium](https://github.com/blocksifrdev/OpenCMMC/actions/runs/46916843882), [native package and provenance checks](https://github.com/blocksifrdev/OpenCMMC/actions/runs/46916843319), and [CodeQL](https://github.com/blocksifrdev/OpenCMMC/actions/runs/46916843418). The release branch reruns the publication gates before creating the public prerelease. These automated checks do not constitute independent acceptance or GA approval.
