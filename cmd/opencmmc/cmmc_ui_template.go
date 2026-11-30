package main

import (
	"html/template"

	"github.com/blocksifrdev/OpenCMMC/internal/cmmc"
)

// Presentation counts describe recorded reviews and evidence, never compliance.
type localUIMetric struct {
	ID, Label, Hint string
	Value           int
}

func uiMetrics(report any) ([]localUIMetric, int) {
	switch r := report.(type) {
	case cmmc.Report:
		metrics := []localUIMetric{
			{ID: "not-reviewed", Label: "Not reviewed", Hint: "Choose a requirement to get started.", Value: r.Summary.Unassessed},
			{ID: "needs-work", Label: "Needs work", Hint: "Your reviews identify a gap.", Value: r.Summary.Gaps},
			{ID: "evidence-recorded", Label: "Evidence recorded", Hint: "File checks passed. The requirement still needs an independent review.", Value: r.Summary.Documented},
		}
		if r.Summary.Unverifiable > 0 {
			metrics = append(metrics, localUIMetric{ID: "check-files", Label: "Check supporting files", Hint: "A file is missing, changed, outdated, or could not be checked.", Value: r.Summary.Unverifiable})
		}
		if r.Summary.ScopeReview > 0 {
			metrics = append(metrics, localUIMetric{ID: "check-applicability", Label: "Check applicability", Hint: "Confirm whether these requirements apply.", Value: r.Summary.ScopeReview})
		}
		return metrics, 0
	case cmmc.ObjectiveReport:
		return []localUIMetric{
			{ID: "to-review", Label: "To review", Hint: "These requirements need a checklist, a review, or supporting files.", Value: r.Summary.Unresolved},
			{ID: "needs-work", Label: "Needs work", Hint: "Your reviews identify a gap.", Value: r.Summary.GapsReported},
			{ID: "ready-for-review", Label: "Ready for review", Hint: "Recorded reviews and files are ready for someone to examine.", Value: r.Summary.ReviewReady},
		}, r.Summary.MissingObjectiveLists
	default:
		return nil, 0
	}
}

// The entire workbench stays offline: no JavaScript, remote fonts, or CDN assets.
var uiHTML = template.Must(template.New("ui").Funcs(template.FuncMap{
	"statusLabel":  uiStatusLabel,
	"statusTone":   uiStatusTone,
	"statusHelp":   uiStatusHelp,
	"controlTitle": uiControlTitle,
	"guide":        uiGuide,
	"decision":     uiDecisionLabel,
	"fileCount":    uiFileCount,
}).Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>OpenCMMC | Your security review</title>
<style>
:root{font:16px/1.55 system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;color:#213330;background:#f4f4ef;--ink:#213330;--muted:#576761;--line:#d9dfd9;--green:#205d4b;--paper:#fffefa;--amber:#875120}
*{box-sizing:border-box}body{margin:0}a{color:var(--green);text-underline-offset:3px}a:hover{color:#153f33}button,input,select,textarea{font:inherit}button,.button{display:inline-flex;align-items:center;justify-content:center;min-height:44px;padding:10px 18px;border:1px solid var(--green);border-radius:8px;background:var(--green);color:white;text-decoration:none;font-weight:650;cursor:pointer}button:hover,.button:hover{background:#174b3b;color:white}.button.secondary{background:transparent;color:var(--green)}
:focus-visible{outline:3px solid #b87520;outline-offset:4px}h1,h2,h3,p{margin-top:0}h1,h2,h3{line-height:1.25;letter-spacing:-.02em}h1{font-size:24px;margin:0}h2{font-size:26px;margin-bottom:12px}h3{font-size:18px;margin-bottom:10px}p{margin-bottom:14px}small,.hint,.muted{font-size:14px;color:var(--muted)}.eyebrow{font-size:12px;font-weight:700;letter-spacing:.09em;text-transform:uppercase;color:var(--muted)}
.skip{position:absolute;left:16px;top:-80px;background:white;padding:12px;z-index:10}.skip:focus{top:8px}.top{background:#173c32;color:white}.top-inner{max-width:1240px;margin:auto;padding:23px 28px;display:flex;justify-content:space-between;align-items:center;gap:16px}.top p{margin:4px 0 0;color:#d5e4dc;font-size:14px}.local-badge{border:1px solid #5a796c;border-radius:99px;padding:7px 13px;font-size:13px;white-space:nowrap;color:#e2eee6}
main{max-width:1240px;margin:auto;padding:28px}.panel{background:var(--paper);border:1px solid var(--line);border-radius:14px;padding:24px;margin-bottom:22px}.start-panel{max-width:830px;margin:8px auto 24px;padding:32px}.lead{font-size:17px;color:var(--muted);max-width:68ch}.level-choices{display:grid;grid-template-columns:1fr 1fr;gap:14px;margin:16px 0 8px}.choice{position:relative}.choice input{position:absolute;top:19px;left:16px;width:18px;height:18px;accent-color:var(--green)}.choice label{display:block;min-height:136px;border:1px solid #b7c7ba;border-radius:10px;padding:16px 16px 16px 46px;cursor:pointer}.choice label strong{display:block;font-size:20px;margin-bottom:4px}.choice label span{display:block;font-size:14px;color:var(--muted)}.choice input:checked+label{border:2px solid var(--green);padding:15px 15px 15px 45px;background:#edf4ed}.choice input:focus-visible+label{outline:3px solid #b87520;outline-offset:3px}fieldset{border:0;padding:0;margin:0 0 24px;min-width:0}legend,.field-label{font-weight:650;margin-bottom:7px}.field-label{display:block;margin-top:16px}input:not([type=radio]):not([type=hidden]),select,textarea{width:100%;min-width:0;max-width:100%;border:1px solid #a6b7ab;border-radius:7px;background:white;color:var(--ink);padding:10px 12px;min-height:44px}input[type=file]{font-size:14px;overflow:hidden}input::file-selector-button{font:inherit;padding:7px 10px;border:1px solid var(--line);border-radius:4px;background:#f2f4ee;color:var(--ink);margin-right:10px}textarea{min-height:100px;resize:vertical}.field-help{margin:5px 0 16px;font-size:13px;color:var(--muted)}.form-actions{margin:20px 0 0;display:flex;gap:12px;align-items:center;flex-wrap:wrap}
.assessment-header{display:flex;justify-content:space-between;align-items:flex-start;gap:24px;margin-bottom:22px}.assessment-header h2{font-size:30px;overflow-wrap:anywhere;margin:8px 0}.assessment-level{display:inline-block;font-size:13px;font-weight:650;background:#e9eee6;color:#345144;padding:4px 10px;border-radius:5px}.report-action{text-align:right;flex-shrink:0}.report-action p{font-size:12px;margin:6px 0 0;color:var(--muted)}.metrics{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px;margin-bottom:24px}.metric{border:1px solid var(--line);background:var(--paper);border-radius:10px;padding:15px 18px}.metric-value{display:block;font-size:29px;line-height:1.15;font-weight:650;font-variant-numeric:tabular-nums}.metric-label{display:block;font-size:13px;margin-top:6px;color:var(--muted)}.workflow{display:flex;gap:24px;flex-wrap:wrap;margin:0 0 22px;color:var(--muted);font-size:14px}.workflow b{display:inline-flex;align-items:center;justify-content:center;width:24px;height:24px;border:1px solid #b6c7b9;border-radius:50%;font-size:12px;margin-right:7px;color:var(--green)}
.work-grid{display:grid;grid-template-columns:290px minmax(0,1fr);gap:22px;align-items:start}.checklist{padding:18px 12px}.checklist h3{padding:0 10px;font-size:16px}.checklist nav{max-height:74vh;overflow:auto;padding:2px}.control{display:block;padding:12px 10px;margin-bottom:5px;border:1px solid transparent;border-radius:8px;text-decoration:none;color:var(--ink);overflow-wrap:anywhere}.control:hover{background:#f0f3ec}.control[aria-current=page]{border-color:#aac2ad;background:#eaf2e8}.control-title{display:block;font-size:14px;font-weight:650;line-height:1.4}.control .reference{display:block;color:var(--muted);font:11px/1.5 ui-monospace,SFMono-Regular,monospace;margin:5px 0}.status{display:inline-block;border:1px solid #d4ddd4;border-radius:99px;font-size:12px;font-weight:600;padding:3px 9px;line-height:1.45;color:#4d5e53;background:#f0f3ef}.status.attention{color:#7a441b;background:#fff1dc;border-color:#e9d1ae}.status.review{color:#3a526c;background:#edf2f8;border-color:#c8d5e2}.status.ready{color:#2b5a43;background:#e9f3e7;border-color:#c1d7bc}.requirement-header{border-bottom:1px solid var(--line);padding-bottom:20px;margin-bottom:22px}.requirement-header h2{font-size:25px;max-width:32ch;margin-top:10px}.requirement-header .reference{font:12px/1.5 ui-monospace,SFMono-Regular,monospace;color:var(--muted);overflow-wrap:anywhere}.status-help{font-size:13px;color:var(--muted);margin:8px 0 0}.guidance{background:#f3f5ed;border-left:3px solid #99b29d;padding:16px 18px;border-radius:0 8px 8px 0;margin:18px 0}.guidance p:last-child{margin-bottom:0}.guidance .caption{font-size:12px;color:var(--muted)}.review-form{margin-top:20px}.review-form h3,.evidence-form h3{font-size:18px}.form-grid{display:grid;grid-template-columns:1fr 1fr;gap:18px}.evidence-form{border-top:1px solid var(--line);margin-top:26px;padding-top:22px}.file-count{font-size:13px;color:#405847;margin:10px 0 0}.next-link{border-top:1px solid var(--line);margin:24px 0 0;padding-top:18px;text-align:right;font-size:14px}.objective{border-top:1px solid var(--line);margin-top:22px;padding-top:22px}.objective h3{font-size:18px}.objective .objective-id{font-size:12px;font-family:ui-monospace,SFMono-Regular,monospace;color:var(--muted)}
details summary{cursor:pointer;font-weight:650;min-height:32px}details[open]>summary{margin-bottom:16px}.setup{border-color:#c5d5be;background:#f5f8ef}.setup h2{font-size:24px}.setup-intro{max-width:66ch}.source-help{font-size:13px;max-width:70ch;margin-top:18px}.source-help summary{font-size:13px}.source-help p{margin-bottom:8px}.import-form{max-width:650px;margin-top:18px}.catalog-replace{margin-bottom:22px}.pending-checklist{display:grid;grid-template-columns:repeat(auto-fit,minmax(90px,1fr));gap:8px;list-style:none;padding:0;margin:18px 0 0}.pending-checklist li{border:1px solid var(--line);border-radius:6px;padding:8px;text-align:center;font:13px/1.5 ui-monospace,SFMono-Regular,monospace;color:var(--muted)}.optional-services{padding:18px 24px}.optional-services summary{font-size:14px}.service-grid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:16px;margin-top:20px}.service-card{padding:16px;background:#f5f6f0;border-radius:9px}.service-card h3{font-size:16px}.service-card p{font-size:14px}.service-card a{font-size:13px}.service-card .request{display:block;margin-bottom:8px}.footer{display:flex;justify-content:space-between;gap:20px;flex-wrap:wrap;padding:2px 2px 28px;font-size:12px;color:var(--muted)}.footer p{margin-bottom:8px}.data-details{max-width:700px}.data-details summary{font-size:12px}.data-details p{font-size:13px}.data-details dt{font-size:13px;font-weight:650}.data-details dd{font-size:13px;margin:0 0 12px}.source-reference{margin:16px 0 0;font-size:12px;color:var(--muted)}
@media(max-width:900px){.work-grid{grid-template-columns:240px minmax(0,1fr)}.service-grid{grid-template-columns:1fr}.form-grid{grid-template-columns:1fr;gap:0}}
@media(max-width:700px){.top-inner{padding:18px 16px;align-items:flex-start}.top p{max-width:25ch}.local-badge{font-size:11px;padding:5px 8px}main{padding:18px 14px}.panel,.start-panel{padding:20px}.start-panel{margin-top:0}.assessment-header{display:block}.assessment-header h2{font-size:26px}.report-action{text-align:left;margin-top:16px}.metrics{grid-template-columns:repeat(3,minmax(0,1fr));gap:7px}.metric{padding:12px 10px}.metric-value{font-size:25px}.metric-label{font-size:12px}.work-grid{grid-template-columns:1fr;gap:0}.checklist{padding:14px 10px}.checklist nav{max-height:235px}.level-choices{grid-template-columns:1fr}.choice label{min-height:106px}.workflow{gap:10px;font-size:12px}.workflow b{width:20px;height:20px;margin-right:4px}.requirement-header h2{font-size:23px}.footer{display:block}.top h1{font-size:22px}}
@media(prefers-reduced-motion:reduce){*{scroll-behavior:auto}}
</style>
</head>
<body>
<a class="skip" href="#main">Skip to assessment</a>
<header class="top"><div class="top-inner"><div><h1>OpenCMMC</h1><p>Your requirements. Your supporting files. One place.</p></div><span class="local-badge">Stays on this device</span></div></header>
<main id="main">
{{if not .HasWorkspace}}
<section class="panel start-panel">
<div class="eyebrow">Get started</div>
<h2>Start an assessment</h2>
<p class="lead">Review your security requirements, keep supporting files together, and see what needs work.</p>
<form method="post" action="/create">
<input type="hidden" name="csrf" value="{{.CSRF}}">
<fieldset><legend>Which level are you reviewing?</legend>
<div class="level-choices">
<div class="choice"><input id="level-1" type="radio" name="level" value="1" required><label for="level-1"><strong>Level 1</strong><span>15 safeguarding requirements</span><span>Ready to start reviewing.</span></label></div>
<div class="choice"><input id="level-2" type="radio" name="level" value="2" required><label for="level-2"><strong>Level 2</strong><span>110 security requirements</span><span>Add the NIST assessment checklist before reviewing.</span></label></div>
</div><p class="field-help">Choose the level required for your work. If you are unsure, confirm it with your reviewer.</p>
</fieldset>
<label class="field-label" for="scope">What are you reviewing?</label>
<input id="scope" name="scope" maxlength="256" required placeholder="Example: Office laptops and shared files" aria-describedby="scope-help">
<p class="field-help" id="scope-help">Name the system or part of your organization covered by this assessment.</p>
<div class="form-actions"><button type="submit">Start assessment</button><span class="hint">No account or internet connection needed.</span></div>
</form>
</section>
{{else}}
<section class="assessment-header" data-assessment-level="{{.Level}}">
<div><span class="assessment-level">Level {{.Level}} · {{.RequirementCount}} requirements</span><h2>{{.Scope}}</h2><p class="muted">Keep track of what you found and what still needs attention.</p></div>
<div class="report-action"><a class="button secondary" href="/export">Download report</a><p>Saves a JSON file to your computer.</p></div>
</section>
<div class="metrics" aria-label="Assessment overview">
{{range .Metrics}}<div class="metric" data-testid="summary-{{.ID}}" title="{{.Hint}}"><span class="metric-value">{{.Value}}</span><span class="metric-label">{{.Label}}</span></div>{{end}}
</div>
{{if .IsObjective}}
{{if .MissingCatalogCount}}
<section class="panel setup" id="catalog-setup"><div class="eyebrow">Your next step</div><h2>Add the Level 2 checklist</h2><p class="setup-intro">Your assessment is saved. Add the NIST checklist to see the detailed checks, called objectives, for each requirement. You can download your report now and finish setup later.</p>{{template "catalog-import" .}}</section>
{{else}}
<details class="panel catalog-replace"><summary>Checklist source and import</summary><p class="hint">The checklist cannot be replaced after reviews or supporting files have been saved.</p>{{template "catalog-import" .}}</details>
{{end}}
{{end}}
{{if and .IsObjective (eq .MissingCatalogCount .RequirementCount)}}
<details class="panel"><summary>Browse the {{.RequirementCount}} requirements</summary><p class="hint">These references are included in your assessment. Add the checklist above to review their detailed checks.</p><ul class="pending-checklist">{{range .Controls}}<li>{{.ID}}</li>{{end}}</ul></details>
{{else}}
<div class="workflow" aria-label="Review steps"><span><b>1</b> Choose a requirement</span><span><b>2</b> Save your review</span><span><b>3</b> Add supporting files</span></div>
<div class="work-grid">
<aside class="panel checklist"><h3>Your checklist</h3>{{template "checklist" .}}</aside>
<section class="panel requirement" aria-labelledby="requirement-title">
<header class="requirement-header"><div class="eyebrow">Requirement {{.SelectedIndex}} of {{.RequirementCount}}</div><h2 id="requirement-title">{{controlTitle .Selected .SelectedText}}</h2><p class="reference">{{.Selected}}</p><span class="status {{statusTone .SelectedStatus}}">{{statusLabel .SelectedStatus}}</span><p class="status-help">{{statusHelp .SelectedStatus}}</p></header>
{{if .IsObjective}}
{{if .MissingCatalog}}<p>This requirement needs its assessment checklist. <a href="#catalog-setup">Add the checklist above</a> to begin.</p>{{end}}
{{if .SelectedText}}<p>{{.SelectedText}}</p>{{end}}
{{range .Objectives}}
<section class="objective"><span class="objective-id">{{.ID}}</span><h3>What to check</h3><p>{{.Statement}}</p><p class="hint">Your current review: {{decision .Decision}}</p>
<form class="review-form" method="post" action="/decide">
<input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="control" value="{{$.Selected}}"><input type="hidden" name="objective" value="{{.ID}}">
<label class="field-label" for="decision-{{.ID}}">Your assessment</label><select id="decision-{{.ID}}" name="decision"><option value="UNASSESSED" {{if eq .Decision "UNASSESSED"}}selected{{end}}>Not reviewed yet</option><option value="ASSERTED_MET" {{if eq .Decision "ASSERTED_MET"}}selected{{end}}>Appears in place</option><option value="ASSERTED_NOT_MET" {{if eq .Decision "ASSERTED_NOT_MET"}}selected{{end}}>Needs work</option><option value="NOT_APPLICABLE" {{if eq .Decision "NOT_APPLICABLE"}}selected{{end}}>May not apply</option></select>
<div class="form-grid"><div><label class="field-label" for="method-{{.ID}}">How did you check?</label><select id="method-{{.ID}}" name="method"><option value="">Choose a method</option><option value="EXAMINE" {{if eq .Method "EXAMINE"}}selected{{end}}>Reviewed documents or settings</option><option value="INTERVIEW" {{if eq .Method "INTERVIEW"}}selected{{end}}>Interviewed someone</option><option value="TEST" {{if eq .Method "TEST"}}selected{{end}}>Tested how it works</option></select></div><div><label class="field-label" for="reviewer-{{.ID}}">Reviewed by</label><input id="reviewer-{{.ID}}" name="reviewer" value="{{.Reviewer}}" maxlength="256" placeholder="Your name"></div></div>
<label class="field-label" for="rationale-{{.ID}}">What did you find?</label><textarea id="rationale-{{.ID}}" name="rationale" maxlength="2048" placeholder="Describe what you checked, any gaps, and what should happen next.">{{.Rationale}}</textarea>
<div class="form-actions"><button type="submit">Save review</button></div>
</form>
<form class="evidence-form" method="post" action="/evidence" enctype="multipart/form-data">
<input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="control" value="{{$.Selected}}"><input type="hidden" name="objective" value="{{.ID}}">
<h3>Add supporting files</h3><p class="hint">Save your review first, then add files that help someone understand your findings.</p><label class="field-label" for="file-{{.ID}}">Choose a supporting file</label><input id="file-{{.ID}}" type="file" name="file" required><p class="field-help">Up to 10 MiB per file. Files stay with this assessment.</p><button type="submit">Attach file</button><p class="file-count">{{fileCount (len .Evidence)}}</p>
</form>
</section>
{{end}}
{{else}}
{{$guidance := guide .Selected}}
{{if $guidance.Description}}<div class="guidance"><h3>What this means</h3><p>{{$guidance.Description}}</p><p class="caption">Plain-language guide to the reference above.</p></div>{{end}}
{{with .Basic}}
<form class="review-form" method="post" action="/decide">
<input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="control" value="{{$.Selected}}">
<h3>Record what you found</h3><p class="hint">Choose the description that fits, then explain your review.</p>
<div class="form-grid"><div><label class="field-label" for="decision">Your assessment</label><select id="decision" name="decision"><option value="UNASSESSED" {{if eq .Claim "UNASSESSED"}}selected{{end}}>Not reviewed yet</option><option value="IMPLEMENTED" {{if eq .Claim "IMPLEMENTED"}}selected{{end}}>Appears in place</option><option value="GAP" {{if eq .Claim "GAP"}}selected{{end}}>Needs work</option><option value="NOT_APPLICABLE" {{if eq .Claim "NOT_APPLICABLE"}}selected{{end}}>May not apply</option></select></div><div><label class="field-label" for="reviewer">Reviewed by</label><input id="reviewer" name="reviewer" value="{{.Reviewer}}" maxlength="256" placeholder="Your name"></div></div>
<label class="field-label" for="rationale">What did you find?</label><textarea id="rationale" name="rationale" maxlength="2048" placeholder="Describe what you checked, any gaps, and what should happen next.">{{.Rationale}}</textarea>
<div class="form-actions"><button type="submit">Save review</button><span class="hint">Your review is a recorded observation.</span></div>
</form>
<form class="evidence-form" method="post" action="/evidence" enctype="multipart/form-data">
<input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="control" value="{{$.Selected}}">
<h3>Add supporting files</h3><p class="hint">Save your review first, then add files that help someone understand your findings.</p>
{{if $guidance.EvidenceHint}}<p class="hint">{{$guidance.EvidenceHint}}</p>{{end}}
<label class="field-label" for="evidence-file">Choose a supporting file</label><input id="evidence-file" type="file" name="file" required><p class="field-help">Up to 10 MiB per file. Files stay with this assessment.</p><button type="submit">Attach file</button><p class="file-count">{{fileCount (len .Evidence)}}</p>
</form>
{{end}}
<p class="source-reference">Source: FAR 52.204-21(b)(1), November 2021. These explanations help you review the requirements; they do not replace the official text.</p>
{{end}}
{{if .NextControl}}<p class="next-link"><a href="/?control={{.NextControl}}">Next requirement →</a></p>{{else}}<p class="next-link"><a href="/export">Download your report</a></p>{{end}}
</section>
</div>
{{end}}
<details class="panel optional-services" id="optional-services"><summary>Optional BlockSiFr services</summary><p class="hint">Explore additional services. They are separate from this local assessment.</p>
<div class="service-grid">
<article class="service-card"><h3>CortexTrace</h3><p>Review work done with AI coding assistants.</p><a class="request" href="/handoff?service=cortextrace">Prepare a request</a><a href="https://exchange.blocksifr.com/solutions/software-delivery-governance" target="_blank" rel="noopener noreferrer">Learn more (opens website)</a></article>
<article class="service-card"><h3>BlockSiFr Control</h3><p>Set boundaries for actions taken by AI agents.</p><a class="request" href="/handoff?service=control">Prepare a request</a><a href="https://www.blocksifr.com/control" target="_blank" rel="noopener noreferrer">Learn more (opens website)</a></article>
<article class="service-card"><h3>BLAKE</h3><p>Investigate potential security vulnerabilities.</p><a class="request" href="/handoff?service=blake">Prepare a request</a><a href="https://www.blocksifr.com/" target="_blank" rel="noopener noreferrer">Learn more (opens website)</a></article>
</div><p class="hint">Your assessment and files are not sent to these services. A request is prepared locally for you to review. Website links need an internet connection.</p>
</details>
{{end}}
<footer class="footer">
<div><p>OpenCMMC by BlockSiFr · Free and open source</p><p>OpenCMMC build: {{.Version}} · Works offline</p></div>
<details class="data-details" id="data-details"><summary>About your data and this review</summary>{{if .HasWorkspace}}<dl>{{range .Metrics}}<dt>{{.Label}}</dt><dd>{{.Hint}}</dd>{{end}}</dl>{{end}}<p>Your assessment and supporting files stay on this device. OpenCMMC organizes a readiness review; it does not certify compliance or submit an official assessment.</p><p>File checks confirm integrity, not whether a security requirement is met. Have your findings independently reviewed before using them externally.</p><p>OpenCMMC does not encrypt assessment files or backups. Use approved storage and obtain your organization's permission before handling sensitive government information.</p></details>
</footer>
</main>
</body>
</html>
{{define "checklist"}}
{{$page := .}}<nav aria-label="Requirements">{{range .Controls}}<a class="control" href="/?control={{.ID}}" {{if eq .ID $page.Selected}}aria-current="page"{{end}}><span class="control-title">{{controlTitle .ID .Description}}</span><small class="reference">{{.ID}}</small><span class="status {{statusTone .Status}}">{{statusLabel .Status}}</span></a>{{end}}</nav>
{{end}}
{{define "catalog-import"}}
<form class="import-form" method="post" action="/import" enctype="multipart/form-data">
<input type="hidden" name="csrf" value="{{.CSRF}}">
<label class="field-label" for="catalog">NIST assessment CSV</label><input id="catalog" type="file" name="catalog" accept=".csv,text/csv" required>
<label class="field-label" for="expected-sha256">File verification code (SHA-256)</label><input id="expected-sha256" name="expected_sha256" required pattern="[0-9a-f]{64}" maxlength="64" spellcheck="false" autocapitalize="off" aria-describedby="fingerprint-help" placeholder="64-character code from a separately checked copy">
<p class="field-help" id="fingerprint-help">Use a code checked separately from this download. It confirms the file matches the expected copy.</p>
<button type="submit">Add checklist</button>
</form>
<details class="source-help"><summary>Where do I get the checklist?</summary><p>Use the Assessment Procedures CSV on the <a href="https://csrc.nist.gov/pubs/sp/800/171/a/final" target="_blank" rel="noopener noreferrer">NIST June 2018 publication page (opens website)</a>. This workspace uses the 110-requirement Rev. 2 baseline, not the newer Rev. 3 checklist.</p><p>Have the source file and its verification code checked before import. The NIST PDF is the official reference; importing a CSV does not confirm that every objective matches it.</p><p>Once reviews or supporting files are saved, the checklist cannot be replaced.</p></details>
{{end}}
`))
