# OpenCMMC

**Free, open-source CMMC readiness.** Organize requirements, collect evidence, and see what still needs review, even on a computer without internet access.

Built by BlockSiFr for defense contractors and security teams. No subscription, account, or cloud service required for the local workbench.

**Release status (November 18, 2026):** The public `v1.0.0-rc.11` binaries predate the latest `main` hardening (Go 1.27.4, verified backup/restore, signed build attestations and four-platform backup smoke tests). Those features are **not** in rc.11 downloads. The current source and verified CI artifacts are not yet an approved v1.0 GA release. [See the production acceptance record](https://github.com/blocksifrdev/OpenCMMC/issues/24).

**Latest download:** [OpenCMMC v1.0.0-rc.11](https://github.com/blocksifrdev/OpenCMMC/releases/tag/v1.0.0-rc.11), an OpenCMMC release candidate. This is a **release candidate**, not a finished or certified CMMC assessment product.

**Chromebook Linux:** If ChromeOS Chrome reports `ORIGIN_MISMATCH`, use the [Linux-native Firefox recovery steps](docs/INSTALL_V1.md#chromebook-open-opencmmc-without-chromeos-browser-forwarding) instead of turning off Origin/CSRF protection. The host-Chrome issue remains open in [issue #49](https://github.com/blocksifrdev/OpenCMMC/issues/49).

## Get started

**1. Download the ZIP or TAR.GZ for your computer.**

| Your computer | Download |
| --- | --- |
| Windows 11 ARM64 | [Windows ARM64 ZIP](https://github.com/blocksifrdev/OpenCMMC/releases/download/v1.0.0-rc.11/opencmmc-v1.0.0-rc.11-windows-arm64.zip) |
| Windows x64 (Intel or AMD) | [Windows x64 ZIP](https://github.com/blocksifrdev/OpenCMMC/releases/download/v1.0.0-rc.11/opencmmc-v1.0.0-rc.11-windows-amd64.zip) |
| Linux ARM64 | [Linux ARM64 TAR.GZ](https://github.com/blocksifrdev/OpenCMMC/releases/download/v1.0.0-rc.11/opencmmc-v1.0.0-rc.11-linux-arm64.tar.gz) |
| Linux x64 | [Linux x64 TAR.GZ](https://github.com/blocksifrdev/OpenCMMC/releases/download/v1.0.0-rc.11/opencmmc-v1.0.0-rc.11-linux-amd64.tar.gz) |

[Check your download's SHA-256 fingerprint](docs/INSTALL_V1.md) before running it. Your organization's software-approval rules still apply.

**2. Unzip (extract) the download, then start OpenCMMC.**

- **Windows:** In **Downloads**, right-click the downloaded ZIP, choose **Extract All**, and click **Extract**. Open the **new extracted folder**, then double-click `START-CMMC-UI.cmd`. **Do not run it from inside the ZIP.**
- **Linux:** In your file manager, right-click the downloaded `.tar.gz` file and choose **Extract Here** (or use the `tar` command in the [installation guide](docs/INSTALL_V1.md)). Open the extracted folder and run `./start-cmmc-ui.sh` there.

Your browser should open. If it does not, open the **private URL shown in the terminal on that same computer**. Keep the terminal open while using the app. Never share that URL.

**Running multiple copies?** OpenCMMC v1.0.0-rc.11 isolates browser sessions per listening port. The banner shows the running build. If a previous copy is already using port 8765, stop only that OpenCMMC process before launching the new one. Keep the local `private-assessment` directory; do not delete it.

**Recovering after an interruption?** If a crash happened while creating a workspace, OpenCMMC recognizes a single intact Level 1 or Level 2 workspace instead of silently overwriting it. An ambiguous or damaged workspace remains blocked. Preserve the entire local data directory and follow the [backup and recovery instructions](docs/DATA_RECOVERY.md). This is not a substitute for encrypted, tested backups.

**Chromium browser correction in rc.11:** The authenticated workbench uses a same-origin referrer policy so normal browser POSTs preserve their Origin. The private access-token bootstrap retains no-referrer. Strict session, CSRF and Host checks remain mandatory.

**ChromeOS origin diagnostics in rc.9:** The app recognizes Google's local Linux browser origins `localhost` and `penguin.linux.test` when forwarded to the same loopback port. Verified local HTTP Origins are allowed even when the browser reports `Sec-Fetch-Site: same-site` or `none`; explicit `cross-site` requests remain blocked. A rejected POST shows safe request-header classifications without exposing credentials or evidence. The workbench still stores evidence locally.

**If you see “Reconnect OpenCMMC” or a missing-session error:** Close old OpenCMMC tabs and reopen the **entire new private URL**, including `?access=...`, from the *currently running* terminal. After successful connection, the app removes that code from the browser address bar. Do not share the code or disable browser protections.

**3. Create a workspace and review your evidence.**

Choose CMMC Level 1 or Level 2, name the system being reviewed, record findings, add approved local evidence, and **export a JSON readiness report**. Level 2 objective-level review requires a separately verified official NIST assessment-objective CSV. New controls do not automatically pass.

[Detailed installation](docs/INSTALL_V1.md) · [Browser walkthrough](docs/LOCAL_UI.md)

## What it does

- **Level 1:** Track the 15 basic safeguarding requirements.
- **Level 2:** Track 110 NIST SP 800-171 Rev. 2 requirement identifiers; import assessment objectives from an independently verified NIST CSV.
- **Evidence:** Record reviewer decisions, attach local files, and check file integrity.
- **Reports:** Export findings and unresolved gaps for internal review.
- **Additional tools:** Optional command-line repository scans, experimental proof checks, and draft-only scoring. See [advanced assessment commands](docs/CMMC_ASSESSMENT_NEXT.md).

## Important before you use it

OpenCMMC is a **readiness and evidence-organizing tool**, not a CMMC certification, official assessment, validated SPRS score, or government submission. A document or passing file hash **does not prove** that a security requirement is met.

Evidence is stored locally **without application-level encryption at rest**. Use an approved encrypted device and obtain your organization's authorization **before** handling controlled unclassified information (CUI). The local browser is designed for one computer, not enterprise multi-user access. Packages are portable downloads, not signed Windows installers.

For current CMMC obligations, consult [official DoD CMMC guidance](https://business.defense.gov/cmmc/) and your contract. See [release limitations](docs/RELEASE_GATES_2026-11-11.md) and [security policy](SECURITY.md).

## Optional next steps

After a local assessment, OpenCMMC offers three **optional** ways to go further: [CortexTrace](https://exchange.blocksifr.com/solutions/software-delivery-governance) for AI coding-session governance, [BlockSiFr Control](https://www.blocksifr.com/control) for runtime authority and protected actions, and [BLAKE](https://www.blocksifr.com/) for deeper vulnerability discovery. These are separate services, **not required for the free readiness workflow**. Each service also has a **Prepare a private request** option that lets you explicitly download a minimal, non-sensitive local planning file. Nothing is uploaded and no service is activated. [How the private handoff works](docs/SERVICE_HANDOFF.md).

## Project and support

New OpenCMMC releases use the `opencmmc` command and distribution filenames exclusively.

[Contribute](CONTRIBUTING.md) · [Report a security issue](SECURITY.md) · [Air-gapped use](docs/CMMC_AIRGAP.md) · [Previous releases](https://github.com/blocksifrdev/OpenCMMC/releases)

Free and open source under [Apache 2.0](LICENSE). © 2026 BlockSiFr.


## Product evolution: guided requirement-to-evidence workflow

User feedback is shaping a guided workflow that connects authoritative requirements, plain-English explanations, implementation steps, evidence suggestions, evidence records, and review findings. The proposed design also connects SSP/policy statements and evidence collection through shared traceability, without treating policy text or file integrity as proof of effectiveness. This is a product specification, not a shipped feature. See [Guided Requirement-to-Evidence Workbench](docs/GUIDED_REQUIREMENT_EVIDENCE_WORKBENCH.md).

## Engineering quality standard

OpenCMMC engineering is governed by the [Engineering Quality Constitution](docs/ENGINEERING_QUALITY_CONSTITUTION.md). It defines ten independent, evidence-backed quality gates for the entire platform. A dimension that has not been demonstrated is **NOT VERIFIED**; quality is not averaged, and no feature is production-ready until applicable gates and protected release approvals are satisfied.
