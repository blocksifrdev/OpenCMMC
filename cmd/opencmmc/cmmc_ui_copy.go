package main

import (
	"fmt"
	"strings"
)

// localUIGuide provides plain-English help, not authoritative requirement text.
// Evidence hints are examples, not a prescribed or sufficient evidence list.
type localUIGuide struct {
	Title, Description, EvidenceHint string
}

// Source: FAR 52.204-21(b)(1)(i)-(xv), clause dated November 2021.
// https://www.acquisition.gov/far/52.204-21, reviewed November 30, 2026.
// These summaries explain the existing Level 1 baseline; they do not change it
// or establish whether a requirement is satisfied.
var uiLevel1Guides = map[string]localUIGuide{
	"FAR-52.204-21-b.1.i": {
		Title:        "Limit who can access the system",
		Description:  "Allow only approved users, processes acting for them, and approved devices or connected systems.",
		EvidenceHint: "Example: an approved access list and the settings that enforce it.",
	},
	"FAR-52.204-21-b.1.ii": {
		Title:        "Limit what each user can do",
		Description:  "Give approved users only the actions and functions they are allowed to use.",
		EvidenceHint: "Example: a role or permissions list showing who can do what.",
	},
	"FAR-52.204-21-b.1.iii": {
		Title:        "Control connections to outside systems",
		Description:  "Check and limit connections to outside systems and how those systems are used.",
		EvidenceHint: "Example: approved external connections and the settings that limit them.",
	},
	"FAR-52.204-21-b.1.iv": {
		Title:        "Control information on public systems",
		Description:  "Control information posted to, or handled by, systems anyone can access.",
		EvidenceHint: "Example: a publishing approval process and a record of a content review.",
	},
	"FAR-52.204-21-b.1.v": {
		Title:        "Identify users and devices",
		Description:  "Identify system users, processes acting for users, and devices.",
		EvidenceHint: "Example: records identifying user accounts, service accounts, and devices.",
	},
	"FAR-52.204-21-b.1.vi": {
		Title:        "Verify identity before access",
		Description:  "Verify the identities of users, processes, and devices before allowing system access.",
		EvidenceHint: "Example: authentication settings and a record of an access test.",
	},
	"FAR-52.204-21-b.1.vii": {
		Title:        "Clear or destroy media before reuse",
		Description:  "Securely erase Federal contract information from storage media, or destroy the media, before disposal or reuse.",
		EvidenceHint: "Example: a record of media sanitization or destruction.",
	},
	"FAR-52.204-21-b.1.viii": {
		Title:        "Control physical access",
		Description:  "Allow only approved people to access systems, equipment, and the places where they operate.",
		EvidenceHint: "Example: physical access permissions and entry controls for the relevant areas.",
	},
	"FAR-52.204-21-b.1.ix": {
		Title:        "Manage visitors, keys, and badges",
		Description:  "Escort and monitor visitors, keep physical access logs, and manage keys, badges, and other access devices.",
		EvidenceHint: "Example: visitor procedures, access logs, and records of issued keys or badges.",
	},
	"FAR-52.204-21-b.1.x": {
		Title:        "Protect network boundaries",
		Description:  "Monitor, control, and protect communications at external connections and important internal boundaries.",
		EvidenceHint: "Example: a network boundary diagram, filtering settings, or monitoring records.",
	},
	"FAR-52.204-21-b.1.xi": {
		Title:        "Separate public systems from internal networks",
		Description:  "Place components that the public can access on networks physically or logically separated from internal networks.",
		EvidenceHint: "Example: a network diagram and settings showing the separation.",
	},
	"FAR-52.204-21-b.1.xii": {
		Title:        "Find and fix system flaws",
		Description:  "Identify and report flaws in information and systems, then correct them promptly.",
		EvidenceHint: "Example: a record of a reported flaw and the action taken to fix it.",
	},
	"FAR-52.204-21-b.1.xiii": {
		Title:        "Protect against harmful software",
		Description:  "Use protection against malicious software at appropriate places in your systems.",
		EvidenceHint: "Example: protection settings and records of the systems they cover.",
	},
	"FAR-52.204-21-b.1.xiv": {
		Title:        "Keep protection against harmful software updated",
		Description:  "Update protection against malicious software when new releases are available.",
		EvidenceHint: "Example: update settings and recent update records.",
	},
	"FAR-52.204-21-b.1.xv": {
		Title:        "Scan systems and incoming files",
		Description:  "Scan systems regularly and check files from outside sources in real time when they are downloaded, opened, or run.",
		EvidenceHint: "Example: scheduled scan settings and settings for scanning incoming files.",
	},
}

// uiGuide returns an empty guide for IDs without an authored explanation.
func uiGuide(id string) localUIGuide {
	return uiLevel1Guides[id]
}

func uiControlTitle(id, description string) string {
	if guide := uiGuide(id); guide.Title != "" {
		return guide.Title
	}
	title := strings.Join(strings.Fields(description), " ")
	if title == "" {
		return strings.TrimSpace("Requirement " + id)
	}
	const maxTitleRunes = 90
	runes := []rune(title)
	if len(runes) > maxTitleRunes {
		return strings.TrimSpace(string(runes[:maxTitleRunes-1])) + "…"
	}
	return title
}

func uiStatusLabel(code string) string {
	switch code {
	case "UNASSESSED":
		return "Not reviewed"
	case "GAP", "REVIEWER_REPORTED_GAP":
		return "Needs work"
	case "DOCUMENTED":
		return "Evidence recorded"
	case "UNVERIFIABLE":
		return "Check files"
	case "SCOPE_REVIEW_REQUIRED":
		return "Check applicability"
	case "EVIDENCE_REVIEW_READY":
		return "Ready for review"
	case "UNRESOLVED":
		return "Review incomplete"
	case "OBJECTIVE_LIST_MISSING":
		return "Setup needed"
	default:
		return "Needs review"
	}
}

// A ready tone describes evidence readiness, never a compliance result.
func uiStatusTone(code string) string {
	switch code {
	case "UNASSESSED":
		return "neutral"
	case "GAP", "REVIEWER_REPORTED_GAP", "UNVERIFIABLE":
		return "attention"
	case "DOCUMENTED", "EVIDENCE_REVIEW_READY":
		return "ready"
	default:
		return "review"
	}
}

func uiStatusHelp(code string) string {
	switch code {
	case "UNASSESSED":
		return "Review this item and record what you found."
	case "GAP", "REVIEWER_REPORTED_GAP":
		return "Your review reports something that needs work."
	case "DOCUMENTED":
		return "The attached files passed the app's evidence checks. Someone still needs to assess whether they show the requirement is met."
	case "UNVERIFIABLE":
		return "A supporting file is missing, outdated, changed, or could not be checked."
	case "SCOPE_REVIEW_REQUIRED":
		return "Your review says this item may not apply. Confirm that choice for the system you are reviewing."
	case "EVIDENCE_REVIEW_READY":
		return "The recorded decisions and supporting files are ready for independent review."
	case "UNRESOLVED":
		return "More review or evidence is needed, including any decision that this item does not apply."
	case "OBJECTIVE_LIST_MISSING":
		return "Add the Level 2 checklist to see the detailed checks for this requirement."
	default:
		return "Review this item before relying on its result."
	}
}

func uiDecisionLabel(code string) string {
	switch code {
	case "UNASSESSED":
		return "Not reviewed yet"
	case "IMPLEMENTED", "ASSERTED_MET":
		return "Appears in place"
	case "GAP", "ASSERTED_NOT_MET":
		return "Needs work"
	case "NOT_APPLICABLE":
		return "May not apply"
	default:
		return "Needs review"
	}
}

func uiFileCount(n int) string {
	if n <= 0 {
		return "No files attached yet"
	}
	if n == 1 {
		return "1 file attached"
	}
	return fmt.Sprintf("%d files attached", n)
}
