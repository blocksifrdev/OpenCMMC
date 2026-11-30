# Use OpenCMMC

OpenCMMC helps you review security requirements, keep supporting files together, and see what needs attention. It runs on your computer and works offline. You do not need an account, and your assessment is not sent to BlockSiFr.

This guide describes the updated interface in the current source revision. Older downloads may show different labels. Check **OpenCMMC build** at the bottom of your screen and use the installation instructions supplied with your verified package.

## Open your workbench

- **Windows:** Extract the downloaded ZIP, open the extracted folder, and double-click `START-CMMC-UI.cmd`. Do not run it inside the ZIP.
- **Linux:** Extract the matching `.tar.gz`, open a terminal in the extracted folder, and run `./start-cmmc-ui.sh`.

Keep the command window open. If the browser does not open automatically, use the **complete private URL printed by the running app** in a browser on the same computer. The address and access code belong to that running session; do not share or bookmark them.

Starting the app in a different assessment folder opens different work. Preserve your existing folder when testing another build or starting a separate assessment.

## Start an assessment

1. Choose **Level 1** or **Level 2**. Neither is selected for you.
2. In **What are you reviewing?**, name the system or part of your organization covered by the assessment. For example: `Office laptops and shared files`.
3. Select **Start assessment**.

| Choice | What you start with |
| --- | --- |
| **Level 1** | 15 safeguarding items from the app's FAR baseline, with short explanations to help you review them. |
| **Level 2** | 110 requirement identifiers from the app's NIST SP 800-171 Revision 2 baseline. Add the assessment checklist to review their detailed objectives. |

Use the level required for your work. If you are unsure, confirm it with your reviewer. The assessment name, level, and requirement count stay visible at the top of the workbench.

## Review a requirement

1. Choose an item in **Your checklist**. Level 1 items have readable titles and a **What this means** explanation; the original requirement reference remains visible.
2. Under **Your assessment**, record what you found:

   | Choice | Meaning |
   | --- | --- |
   | **Not reviewed yet** | You have not reached a conclusion. |
   | **Appears in place** | Your review indicates the safeguard is implemented. |
   | **Needs work** | Your review identifies a gap. |
   | **May not apply** | You believe the item may be outside the assessment's scope; that choice still needs review. |

3. Fill in **Reviewed by** and **What did you find?**, then select **Save review**. For Level 2 objectives, also choose **How did you check?** to record whether you examined documents or settings, interviewed someone, or tested how it works.
4. Under **Add supporting files**, choose a relevant local file and select **Attach file**. The limit is **10 MiB per file**. Save your review first: attaching a file is a separate action.
5. Use **Next requirement** to continue, or **Download report** to save the current JSON report.

The Level 1 evidence suggestions are examples. They are not a required document list or a guarantee that the requirement is satisfied. You do not need to write code or edit JSON to use these screens.

## Understand the review status

Your chosen assessment and the app's review status serve different purposes. Your assessment records your conclusion. The status also reflects the available reviews and evidence checks.

| Status | What it tells you |
| --- | --- |
| **Not reviewed** | Record your review to get started. |
| **Needs work** | Your review identifies something that needs work. |
| **Evidence recorded** | Attached files passed the app's evidence checks. Someone still needs to assess whether they demonstrate the requirement. |
| **Check files** | A file is missing, outdated, changed, or could not be checked. |
| **Check applicability** | Confirm whether the requirement applies to this assessment. |
| **Ready for review** | Recorded decisions and supporting files are ready for someone to examine. |
| **Review incomplete** | More review, evidence, or an applicability decision is needed. |
| **Setup needed** | Add the Level 2 assessment checklist. |

The overview counts describe recorded reviews and evidence. They are not a compliance score. Downloaded reports retain detailed status codes and the same evidence and review semantics; friendlier screen labels do not change the result.

## Add the Level 2 checklist

A new Level 2 assessment displays **Add the Level 2 checklist**. Your assessment has been saved, but its detailed checks, called objectives, have not been imported. You can download the unfinished report and return to setup later.

Use the **Assessment Procedures CSV** linked from the [NIST June 2018 SP 800-171A publication page](https://csrc.nist.gov/pubs/sp/800/171/a/final). This is the historical file for the workspace's 110-requirement baseline. The newer Revision 3 checklist is different.

Choose the CSV, enter its separately checked **File verification code (SHA-256)**, and select **Add checklist**. The code must match the expected copy of the file. A hash calculated only from the same download is a fingerprint, not independent verification of its source or content. The NIST PDF remains the official reference; importing a CSV does not validate it against the PDF.

Expand **Where do I get the checklist?** for source guidance. Once reviews or supporting files have been saved, the checklist cannot be replaced. After setup, source and import options are under **Checklist source and import**.

## Optional details and services

The workbench keeps extra information collapsed so you can focus on the assessment:

- **About your data and this review** explains local storage and the limits of the results.
- **Optional BlockSiFr services** introduces CortexTrace, BlockSiFr Control, and BLAKE. These services are separate from the free local workflow.

**Prepare a request** opens a local review screen. A planning file is downloaded only after you confirm. Preparing it does not send your assessment or files, start a coding session, enforce a policy, or run a scan. **Learn more** opens an external website when you choose it and requires internet access.

[Service request details](SERVICE_HANDOFF.md) · [Optional services](OPTIONAL_SERVICES.md)

## If a form does not save

1. Close older OpenCMMC tabs.
2. Open the complete private URL from the currently running command window. Use its printed port, which may differ between assessments.
3. If a session refresh page appears, use its reload option and retry. A rejected form was not saved.

If the problem continues, report the build version, browser, diagnostic label, and **Safe request classification**, if displayed. Do not share the private URL, access code, cookies, assessment files, or a browser network recording. Keep your assessment folder intact and leave session, Origin, and CSRF protections enabled.

**Chromebook:** If host Chrome rejects a form, the [Linux-native Firefox workaround](INSTALL_V1.md#chromebook-open-opencmmc-without-chromeos-browser-forwarding) avoids ChromeOS browser forwarding. Record which browser you tested; a successful Firefox test does not establish that the host Chrome issue is resolved. See [issue #49](https://github.com/blocksifrdev/OpenCMMC/issues/49) for the hardware acceptance record.

## Keep your information safe

Assessment files, attachments, reports, and backups are **not encrypted by OpenCMMC**. Use approved storage, including for downloads and backups. Use synthetic information for a trial until your organization approves sensitive data handling.

OpenCMMC organizes a readiness review. It does not certify compliance, submit an official assessment, or establish control effectiveness from file checks. Have findings independently reviewed before using them externally.

[Offline backups](OFFLINE_BACKUPS.md) · [Air-gapped/CUI guidance](CMMC_AIRGAP.md) · [Technical threat model](THREAT_MODEL.md)
