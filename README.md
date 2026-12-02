# OpenCMMC

## You don't have to figure out CMMC alone.

**Know what you need to do. Know what you can show. Know what still needs attention.**

If you work with the U.S. Department of Defense, you may need to show that your company protects information properly. CMMC stands for Cybersecurity Maturity Model Certification.

OpenCMMC gives you a free, private place to organize that work, one requirement at a time.

**No account. No subscription. No cloud upload required.**

[**Get OpenCMMC free**](#lets-get-you-started) · [**See what you can do**](#your-first-win) · [**I need help**](#were-here-to-help)

> **Available today:** a free customer preview for Windows and Linux (v1.0.0-rc.11). Try it with made-up or approved non-sensitive information first. This is a readiness tool, not an official assessment or certification. [Read the release details](#for-it-and-security-professionals).

## Beyond CMMC: a compliance concierge in development

The new local compliance discovery wizard helps you choose relevant frameworks based on what your business does, not on acronyms you already know. It includes 50 catalog entries, an explainable shortlist and a printable starter plan. **This source feature is not yet in the published download.** CMMC remains the implemented assessment workbench; other entries are discovery and planning only. Confirm applicable legal obligations, editions and assessment methods independently.

## Universal compliance workspace (source preview)

Select any of the 50 catalog entries, record applicable criteria with their edition and reference, and attach reusable local evidence to shared control topics. Review each criterion independently and print framework-specific readiness records. A partial draft NIST CSF 2.0 category-level starter set is included; full authoritative catalogs, verified equivalence mappings and independent methodology acceptance are not included. The existing CMMC assessment and its backups remain separate. This is unreleased source until the exact published binaries are verified.

## Start wherever you are

| What brings you here? | Your next step |
| --- | --- |
| I'm new to CMMC. | [See the simple explanation and first exercise](#your-first-win). |
| I know CMMC and need to organize evidence. | [Download the workbench](#lets-get-you-started). |
| I'm an IT or security professional. | [See technical capabilities and limitations](#for-it-and-security-professionals). |
| I'm stuck or need help installing. | [Find help without sharing private information](#were-here-to-help). |

## Your first win

Imagine your company needs to show that only approved people can use its computers and systems.

1. **Understand the task.** Find the relevant access-control requirement in your workspace.
2. **Find something that helps explain your work.** For practice, create a made-up list of approved users. Do not use real account details.
3. **Record what you found.** Attach the example file locally and write down what it shows and what it does not show.
4. **See what remains.** Export your readiness report. You now have an organized record to discuss with your team.

You do not need to finish every requirement today. A file is a starting point for review, not proof that a safeguard works.

## Let's get you started

### 1. Choose your computer

| Your computer | Download |
| --- | --- |
| Windows 11 ARM64 | [Windows ARM64 ZIP](https://github.com/blocksifrdev/OpenCMMC/releases/download/v1.0.0-rc.11/opencmmc-v1.0.0-rc.11-windows-arm64.zip) |
| Windows x64 (Intel or AMD) | [Windows x64 ZIP](https://github.com/blocksifrdev/OpenCMMC/releases/download/v1.0.0-rc.11/opencmmc-v1.0.0-rc.11-windows-amd64.zip) |
| Linux ARM64 | [Linux ARM64 TAR.GZ](https://github.com/blocksifrdev/OpenCMMC/releases/download/v1.0.0-rc.11/opencmmc-v1.0.0-rc.11-linux-arm64.tar.gz) |
| Linux x64 | [Linux x64 TAR.GZ](https://github.com/blocksifrdev/OpenCMMC/releases/download/v1.0.0-rc.11/opencmmc-v1.0.0-rc.11-linux-amd64.tar.gz) |

Not sure which Windows version you need? Open **Settings → System → About** and look for **System type**. An x64-based processor uses the Windows x64 download; an ARM-based processor uses the ARM64 download. On Linux, `uname -m` shows `x86_64` (x64) or `aarch64` (ARM64).

On a phone right now? Save this page and return on your Windows or Linux computer. The current preview is a desktop workbench.

[Check the download fingerprint before running it](docs/INSTALL_V1.md). Follow your organization's software approval rules.

### 2. Open OpenCMMC

Extract your downloaded file first.

- **Windows:** In **Downloads**, right-click the downloaded ZIP, choose **Extract All**, and click **Extract**. Open the **new extracted folder**, then double-click `START-CMMC-UI.cmd`. **Do not run it from inside the ZIP.**
- **Linux:** In your file manager, right-click the downloaded `.tar.gz` file and choose **Extract Here** (or use the `tar` command in the [installation guide](docs/INSTALL_V1.md)). Open the extracted folder and run `./start-cmmc-ui.sh` there.

Your browser should open. If it does not, open the **private URL shown in the terminal on that same computer**. Keep the terminal open while using the app. Never share that URL.

### 3. Create your first workspace

Choose the CMMC level required by your contract or start with a sample workspace for practice. Level 1 tracks 15 basic safeguarding requirements; Level 2 tracks 110 requirement identifiers. Level 2 objective-level review needs a separately verified official NIST assessment-objective CSV.

Name your system, choose a requirement, record your findings, attach approved local evidence and export your JSON readiness report.

[Follow the browser walkthrough](docs/LOCAL_UI.md) · [Detailed installation help](docs/INSTALL_V1.md)

## We're here to help

**Not sure what to do next?** Start with one requirement and the example above. You can return to the [browser walkthrough](docs/LOCAL_UI.md) at any time.

**Something didn't open or save?** Use the [step-by-step troubleshooting guide](docs/LOCAL_UI.md#if-the-browser-rejects-a-form). Keep your assessment folder intact and never disable browser security protections.

**Need to ask a question?** [Open a GitHub issue](https://github.com/blocksifrdev/OpenCMMC/issues) for non-sensitive product questions or feedback. Tell us what you wanted to accomplish, which operating system you use, and the safe error label if there is one. Never post private URLs, credentials, controlled data or real evidence. Use the [security reporting guidance](SECURITY.md) for security concerns.

**Chromebook Linux:** If ChromeOS Chrome reports `ORIGIN_MISMATCH`, use the [Linux-native Firefox recovery steps](docs/INSTALL_V1.md#chromebook-open-opencmmc-without-chromeos-browser-forwarding) instead of turning off Origin/CSRF protection. The host-Chrome issue remains open in [issue #49](https://github.com/blocksifrdev/OpenCMMC/issues/49).

## Your information belongs to you

Your workspace and attached evidence stay on your computer by default. OpenCMMC does not encrypt evidence at rest itself. Use synthetic information until your organization has approved the software, encrypted storage and handling procedures for any controlled information.

## For IT and security professionals

<details>
<summary><strong>Technical capabilities, release status, and recovery information</strong></summary>

**Release status (November 18, 2026):** The public `v1.0.0-rc.11` binaries predate the latest `main` hardening (Go 1.27.4, verified backup/restore, signed build attestations and four-platform backup smoke tests). Those features are **not** in rc.11 downloads. The current source and verified CI artifacts are not yet an approved v1.0 GA release. [See the production acceptance record](https://github.com/blocksifrdev/OpenCMMC/issues/24).

**Public download:** [OpenCMMC v1.0.0-rc.11](https://github.com/blocksifrdev/OpenCMMC/releases/tag/v1.0.0-rc.11). The latest validated source/CI artifacts are not an approved public v1.0 GA release.

## What it does

- **Level 1:** Track the 15 basic safeguarding requirements.
- **Level 2:** Track 110 NIST SP 800-171 Rev. 2 requirement identifiers; import assessment objectives from an independently verified NIST CSV.
- **Evidence:** Record reviewer decisions, attach local files, and check file integrity.
- **Reports:** Export findings and unresolved gaps for internal review.
- **Additional tools:** Optional command-line repository scans, experimental proof checks, and draft-only scoring. See [advanced assessment commands](docs/CMMC_ASSESSMENT_NEXT.md).

**Running multiple copies?** OpenCMMC v1.0.0-rc.11 isolates browser sessions per listening port. The banner shows the running build. If a previous copy is already using port 8765, stop only that OpenCMMC process before launching the new one. Keep the local `private-assessment` directory; do not delete it.

**Recovering after an interruption?** If a crash happened while creating a workspace, OpenCMMC recognizes a single intact Level 1 or Level 2 workspace instead of silently overwriting it. An ambiguous or damaged workspace remains blocked. Preserve the entire local data directory and follow the [backup and recovery instructions](docs/DATA_RECOVERY.md). This is not a substitute for encrypted, tested backups.

**Chromium browser correction in rc.11:** The authenticated workbench uses a same-origin referrer policy so normal browser POSTs preserve their Origin. The private access-token bootstrap retains no-referrer. Strict session, CSRF and Host checks remain mandatory.

**ChromeOS origin diagnostics in rc.9:** The app recognizes Google's local Linux browser origins `localhost` and `penguin.linux.test` when forwarded to the same loopback port. Verified local HTTP Origins are allowed even when the browser reports `Sec-Fetch-Site: same-site` or `none`; explicit `cross-site` requests remain blocked. A rejected POST shows safe request-header classifications without exposing credentials or evidence. The workbench still stores evidence locally.

**If you see “Reconnect OpenCMMC” or a missing-session error:** Close old OpenCMMC tabs and reopen the **entire new private URL**, including `?access=...`, from the *currently running* terminal. After successful connection, the app removes that code from the browser address bar. Do not share the code or disable browser protections.

## Important before you use it

OpenCMMC is a **readiness and evidence-organizing tool**, not a CMMC certification, official assessment, validated SPRS score, or government submission. A document or passing file hash **does not prove** that a security requirement is met.

Evidence is stored locally **without application-level encryption at rest**. Use an approved encrypted device and obtain your organization's authorization **before** handling controlled unclassified information (CUI). The local browser is designed for one computer, not enterprise multi-user access. Packages are portable downloads, not signed Windows installers.

For current CMMC obligations, consult [official DoD CMMC guidance](https://business.defense.gov/cmmc/) and your contract. See [release limitations](docs/RELEASE_GATES_2026-11-11.md) and [security policy](SECURITY.md).

</details>

## Optional next steps

After a local assessment, OpenCMMC offers three **optional** ways to go further: [CortexTrace](https://exchange.blocksifr.com/solutions/software-delivery-governance) for AI coding-session governance, [BlockSiFr Control](https://www.blocksifr.com/control) for runtime authority and protected actions, and [BLAKE](https://www.blocksifr.com/) for deeper vulnerability discovery. These are separate services, **not required for the free readiness workflow**. Each service also has a **Prepare a private request** option that lets you explicitly download a minimal, non-sensitive local planning file. Nothing is uploaded and no service is activated. [How the private handoff works](docs/SERVICE_HANDOFF.md).

## Project and support

New OpenCMMC releases use the `opencmmc` command and distribution filenames exclusively.

[Contribute](CONTRIBUTING.md) · [Report a security issue](SECURITY.md) · [Air-gapped use](docs/CMMC_AIRGAP.md) · [Previous releases](https://github.com/blocksifrdev/OpenCMMC/releases)

Free and open source under [Apache 2.0](LICENSE). © 2026 BlockSiFr.

