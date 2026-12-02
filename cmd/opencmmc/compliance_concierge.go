package main

import (
    "html/template"
    "net/http"
    "strings"
)

type complianceGoal struct { ID, Label string }
var complianceGoals=[]complianceGoal{
    {"security","Protect my business and customer information"},
    {"contracts","Win contracts or answer customer security requests"},
    {"defense","Work with the US defense supply chain"},
    {"government","Sell cloud or technology services to government"},
    {"privacy","Handle people's personal information"},
    {"health","Work with health or patient information"},
    {"payments","Accept or process card payments"},
    {"finance","Work in finance, insurance or public-company reporting"},
    {"ai","Build, buy or operate AI systems"},
    {"critical","Operate infrastructure, factories or connected products"},
    {"operations","Improve quality, resilience, safety or environmental performance"},
}
type frameworkEntry struct { ID,Name,Kind,Source,Value,Assessment string; Groups []string }
// Discovery metadata only: this registry does not reproduce proprietary
// standards, decide legal applicability, or authorize a compliance claim.
// Editions and contractual scope must be verified with the source owner.
var complianceCatalog=[]frameworkEntry{
    {ID:"nist-csf", Name:"NIST CSF", Kind:"Guidance", Source:"https://www.nist.gov/cyberframework", Value:"Organize cybersecurity risks and improvement priorities.", Groups:[]string{"security"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"cis", Name:"CIS Controls", Kind:"Guidance", Source:"https://www.cisecurity.org/controls", Value:"Prioritize practical security safeguards.", Groups:[]string{"security"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"iso27001", Name:"ISO/IEC 27001", Kind:"Certifiable standard", Source:"https://www.iso.org/management-system-standards-list.html", Value:"Build an information security management system.", Groups:[]string{"security","contracts"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"nist80053", Name:"NIST SP 800-53", Kind:"Control catalog", Source:"https://csrc.nist.gov/publications", Value:"Select and assess security and privacy controls.", Groups:[]string{"security","government"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"owasp-asvs", Name:"OWASP ASVS", Kind:"Technical standard", Source:"https://owasp.org/www-project-application-security-verification-standard/", Value:"Verify application security requirements.", Groups:[]string{"security"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"csa-ccm", Name:"CSA Cloud Controls Matrix", Kind:"Control catalog", Source:"https://cloudsecurityalliance.org/research/cloud-controls-matrix", Value:"Organize cloud security controls.", Groups:[]string{"security"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"cyber-essentials", Name:"Cyber Essentials", Kind:"Assurance scheme", Source:"https://www.ncsc.gov.uk/cyberessentials/overview", Value:"Review basic UK cyber safeguards.", Groups:[]string{"security"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"essential-eight", Name:"Essential Eight", Kind:"Guidance", Source:"https://www.cyber.gov.au/", Value:"Prioritize Australian cybersecurity mitigation strategies.", Groups:[]string{"security"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"soc2", Name:"SOC 2", Kind:"Attestation", Source:"https://www.aicpa-cima.com/", Value:"Prepare for an independent service organization controls examination.", Groups:[]string{"contracts"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"soc1", Name:"SOC 1", Kind:"Attestation", Source:"https://www.aicpa-cima.com/", Value:"Review controls relevant to customers' financial reporting.", Groups:[]string{"contracts"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"cmmc", Name:"CMMC", Kind:"Government program", Source:"https://business.defense.gov/cmmc/", Value:"Check your contract and organize defense cybersecurity readiness.", Groups:[]string{"defense"}, Assessment:"CMMC_WORKBENCH"},
    {ID:"far", Name:"FAR 52.204-21", Kind:"Contract clause", Source:"https://www.acquisition.gov/far/52.204-21", Value:"Review basic safeguarding for covered contractor systems.", Groups:[]string{"defense"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"nist171", Name:"NIST SP 800-171", Kind:"Standard", Source:"https://csrc.nist.gov/publications", Value:"Review safeguards for controlled information according to the applicable contractual revision.", Groups:[]string{"defense"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"dfars", Name:"DFARS cybersecurity clauses", Kind:"Contract clauses", Source:"https://www.acquisition.gov/dfars", Value:"Review defense contract-specific security and reporting clauses.", Groups:[]string{"defense"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"fedramp", Name:"FedRAMP", Kind:"Government authorization program", Source:"https://www.fedramp.gov/", Value:"Review US federal cloud authorization requirements.", Groups:[]string{"government"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"fisma", Name:"FISMA", Kind:"US law", Source:"https://www.cisa.gov/", Value:"Review federal information security obligations with the agency.", Groups:[]string{"government"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"state-ramp", Name:"GovRAMP", Kind:"Assurance program", Source:"https://govramp.org/", Value:"Review state and local government cloud assurance expectations.", Groups:[]string{"government"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"gdpr", Name:"EU GDPR", Kind:"Law", Source:"https://eur-lex.europa.eu/eli/reg/2016/679/oj", Value:"Review personal information processing and privacy obligations.", Groups:[]string{"privacy"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"ccpa", Name:"CCPA / CPRA", Kind:"Law", Source:"https://cppa.ca.gov/", Value:"Review California privacy applicability and consumer rights.", Groups:[]string{"privacy"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"pipeda", Name:"PIPEDA", Kind:"Law", Source:"https://www.priv.gc.ca/", Value:"Review Canadian private-sector personal information obligations.", Groups:[]string{"privacy"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"ukgdpr", Name:"UK GDPR / Data Protection Act", Kind:"Law", Source:"https://ico.org.uk/", Value:"Review UK data protection obligations.", Groups:[]string{"privacy"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"iso27701", Name:"ISO/IEC 27701", Kind:"Privacy management standard", Source:"https://www.iso.org/management-system-standards-list.html", Value:"Organize a privacy information management program.", Groups:[]string{"privacy"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"lgpd", Name:"Brazil LGPD", Kind:"Law", Source:"https://www.gov.br/anpd/", Value:"Review Brazilian personal information processing obligations.", Groups:[]string{"privacy"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"hipaa", Name:"HIPAA / HITECH", Kind:"US law and rules", Source:"https://www.hhs.gov/hipaa/for-professionals/", Value:"Review covered-entity or business-associate responsibilities.", Groups:[]string{"health"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"hitrust", Name:"HITRUST CSF", Kind:"Assurance framework", Source:"https://hitrustalliance.net/", Value:"Review healthcare and other information risk assurance needs.", Groups:[]string{"health"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"iso13485", Name:"ISO 13485", Kind:"Certifiable standard", Source:"https://www.iso.org/management-system-standards-list.html", Value:"Review quality management for medical devices where relevant.", Groups:[]string{"health"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"pci", Name:"PCI DSS", Kind:"Industry standard", Source:"https://www.pcisecuritystandards.org/standards/pci-dss/", Value:"Identify payment-card data scope and validate applicable security requirements.", Groups:[]string{"payments"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"sox", Name:"Sarbanes-Oxley (SOX)", Kind:"US law", Source:"https://www.sec.gov/", Value:"Review applicable internal control and financial reporting obligations.", Groups:[]string{"finance"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"glba", Name:"GLBA / FTC Safeguards Rule", Kind:"US law and rule", Source:"https://www.ftc.gov/", Value:"Review financial institution information security applicability.", Groups:[]string{"finance"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"nydfs", Name:"NYDFS Part 500", Kind:"Regulation", Source:"https://www.dfs.ny.gov/industry-guidance/cybersecurity", Value:"Review cybersecurity obligations for covered regulated entities.", Groups:[]string{"finance"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"dora", Name:"EU DORA", Kind:"Regulation", Source:"https://eur-lex.europa.eu/eli/reg/2022/2554/oj", Value:"Review digital operational resilience obligations for in-scope financial entities.", Groups:[]string{"finance"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"swift", Name:"SWIFT CSCF", Kind:"Industry assurance program", Source:"https://www.swift.com/", Value:"Review controls applicable to SWIFT customer environments.", Groups:[]string{"finance"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"coso", Name:"COSO Internal Control", Kind:"Framework", Source:"https://www.coso.org/", Value:"Organize internal control over business and financial processes.", Groups:[]string{"finance"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"ai-rmf", Name:"NIST AI RMF", Kind:"Guidance", Source:"https://www.nist.gov/itl/ai-risk-management-framework", Value:"Identify, measure and manage AI risks.", Groups:[]string{"ai"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"iso42001", Name:"ISO/IEC 42001", Kind:"Certifiable standard", Source:"https://www.iso.org/management-system-standards-list.html", Value:"Build an AI management system.", Groups:[]string{"ai"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"euai", Name:"EU AI Act", Kind:"Regulation", Source:"https://eur-lex.europa.eu/eli/reg/2024/1689/oj", Value:"Review applicability based on AI roles, uses and risk classification.", Groups:[]string{"ai"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"owasp-llm", Name:"OWASP GenAI Security", Kind:"Guidance", Source:"https://genai.owasp.org/", Value:"Review AI application security risks.", Groups:[]string{"ai"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"iec62443", Name:"ISA/IEC 62443", Kind:"Industrial security standards", Source:"https://www.isa.org/standards-and-publications/isa-standards/isa-iec-62443-series-of-standards", Value:"Review industrial automation and control system security.", Groups:[]string{"critical"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"nerc-cip", Name:"NERC CIP", Kind:"Reliability standards", Source:"https://www.nerc.com/", Value:"Review applicable bulk electric system cybersecurity requirements.", Groups:[]string{"critical"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"nis2", Name:"EU NIS2", Kind:"Directive", Source:"https://eur-lex.europa.eu/eli/dir/2022/2555/oj", Value:"Review sector and country-specific implementation and applicability.", Groups:[]string{"critical"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"cra", Name:"EU Cyber Resilience Act", Kind:"Regulation", Source:"https://eur-lex.europa.eu/eli/reg/2024/2847/oj", Value:"Review cybersecurity obligations for in-scope products with digital elements.", Groups:[]string{"critical"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"iso9001", Name:"ISO 9001", Kind:"Certifiable standard", Source:"https://www.iso.org/management-system-standards-list.html", Value:"Improve consistency and quality of services or products.", Groups:[]string{"operations"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"iso22301", Name:"ISO 22301", Kind:"Certifiable standard", Source:"https://www.iso.org/management-system-standards-list.html", Value:"Plan for disruptions and business continuity.", Groups:[]string{"operations"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"iso20000", Name:"ISO/IEC 20000-1", Kind:"Certifiable standard", Source:"https://www.iso.org/management-system-standards-list.html", Value:"Improve IT service management.", Groups:[]string{"operations"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"iso14001", Name:"ISO 14001", Kind:"Certifiable standard", Source:"https://www.iso.org/management-system-standards-list.html", Value:"Manage environmental impacts.", Groups:[]string{"operations"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"iso45001", Name:"ISO 45001", Kind:"Certifiable standard", Source:"https://www.iso.org/management-system-standards-list.html", Value:"Manage occupational health and safety.", Groups:[]string{"operations"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"iso50001", Name:"ISO 50001", Kind:"Certifiable standard", Source:"https://www.iso.org/management-system-standards-list.html", Value:"Improve energy management.", Groups:[]string{"operations"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"iso37001", Name:"ISO 37001", Kind:"Certifiable standard", Source:"https://www.iso.org/management-system-standards-list.html", Value:"Manage anti-bribery risks.", Groups:[]string{"operations"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"iso37301", Name:"ISO 37301", Kind:"Certifiable standard", Source:"https://www.iso.org/management-system-standards-list.html", Value:"Build a compliance management system.", Groups:[]string{"operations"}, Assessment:"DISCOVERY_ONLY"},
    {ID:"cobit", Name:"COBIT", Kind:"Governance framework", Source:"https://www.isaca.org/resources/cobit", Value:"Organize enterprise information and technology governance.", Groups:[]string{"operations"}, Assessment:"DISCOVERY_ONLY"},
}
type frameworkCard struct { frameworkEntry; Reason string; Selected bool }
type complianceTask struct { Title, Action, Evidence string }
var complianceTasks=map[string]complianceTask{
    "security": {"Get a clear picture of what you protect", "List business-critical systems, owners, access and backup arrangements. Identify one system without a current access review.", "System inventory, access-review record, backup test notes"},
    "contracts": {"Understand the customer request before buying an audit", "Ask the customer what report, scope, period and delivery date they actually require. Compare against records you already maintain.", "Customer request, service description, existing policy list"},
    "defense": {"Find the exact defense contract obligations", "Identify the applicable clauses, information types, scope and required CMMC level with the contract owner. Do not upload contract or controlled information.", "Contract clause identifiers, approved boundary description, control owner list"},
    "government": {"Confirm the government service boundary", "Identify the agency, authorization pathway, service boundary and required control baseline with your contracting or authorization owner.", "Service inventory, agency request, authorization owner"},
    "privacy": {"Understand the personal information you handle", "List categories of personal information, processing purposes, jurisdictions and retention. Use categories, not personal records.", "Data-flow inventory, retention policy, processing-owner list"},
    "health": {"Establish whether health-information obligations apply", "Confirm your organization's role, relevant health-information systems and partner agreements with an authorized privacy or security owner.", "System inventory, role determination, agreement inventory"},
    "payments": {"Find where payment information travels", "Identify the payment provider and whether your systems store, process or transmit account data. Confirm scope and validation method with your acquirer.", "Payment flow diagram, provider list, scope review"},
    "finance": {"Identify your actual regulatory and reporting scope", "Confirm entity type, regulator, jurisdictions and financial processes with the responsible legal or compliance owner.", "Entity scope statement, reporting calendar, control owner list"},
    "ai": {"Know where AI is used and what it can affect", "List AI systems, intended uses, data categories, responsible owners and potential impacts. Do not enter prompts or private datasets here.", "AI inventory, use-case register, risk-review notes"},
    "critical": {"Identify the systems that must keep operating", "List critical services, industrial assets, dependencies and safety constraints. Review scope with an authorized operations owner; do not run intrusive tests.", "Critical service inventory, dependency map, approved recovery procedure"},
    "operations": {"Find the business outcome worth improving first", "Choose a measurable quality, service, continuity, safety or environmental outcome. Identify its owner and the current documented process.", "Process description, improvement log, approved performance records"},
}
type compliancePage struct {
    Step string
    CSRF string
    Goals []complianceGoal
    Chosen []complianceGoal
    Cards []frameworkCard
    Catalog []frameworkEntry
    HasCMMC bool
    Invalid bool
    AllCount int
    Tasks []complianceTask
}
func complianceSelection(values []string,valid map[string]bool) map[string]bool {
    out:=map[string]bool{}
    for _,v:=range values{if valid[v]{out[v]=true}}
    return out
}
func buildCompliancePage(step string, goals,frameworks []string) compliancePage {
    p:=compliancePage{Step:"start",Goals:complianceGoals,Catalog:complianceCatalog,AllCount:len(complianceCatalog)}
    if step=="catalog"{p.Step="catalog";return p}
    if step!="choose" && step!="plan"{return p}
    valid:=map[string]bool{}
    for _,g:=range complianceGoals{valid[g.ID]=true}
    chosen:=complianceSelection(goals,valid)
    for _,g:=range complianceGoals{if chosen[g.ID]{p.Chosen=append(p.Chosen,g)}}
    if len(p.Chosen)==0{p.Invalid=true;return p}
    candidates:=map[string]bool{}
    for _,f:=range complianceCatalog{
        var reasons []string
        for _,g:=range p.Chosen{for _,id:=range f.Groups{if id==g.ID{reasons=append(reasons,g.Label)}}}
        if len(reasons)>0{
            candidates[f.ID]=true
            p.Cards=append(p.Cards,frameworkCard{frameworkEntry:f,Reason:strings.Join(reasons,"; "),Selected:true})
        }
    }
    p.Step="choose"
    if step!="plan"{return p}
    selected:=complianceSelection(frameworks,candidates)
    if len(selected)==0{p.Invalid=true;return p}
    filtered:=[]frameworkCard{}
    for _,f:=range p.Cards{if selected[f.ID]{filtered=append(filtered,f);if f.ID=="cmmc"{p.HasCMMC=true}}}
    p.Cards=filtered;p.Step="plan"
    // Only suggest tasks related to the frameworks the user kept.
    for _,goal:=range p.Chosen{matched:=false;for _,f:=range filtered{for _,g:=range f.Groups{if g==goal.ID{matched=true}}};if matched{if task,ok:=complianceTasks[goal.ID];ok{p.Tasks=append(p.Tasks,task)}}}
    return p
}
func (u *localUI) complianceWizard(w http.ResponseWriter,r *http.Request) error {
    q:=r.URL.Query()
    // Only fixed catalog IDs are used. No assessment records or evidence are
    // modified; no company details are needed or retained by the wizard.
    p:=buildCompliancePage(q.Get("step"),q["goal"],q["framework"])
    p.CSRF=u.secret
    w.Header().Set("Content-Type","text/html; charset=utf-8")
    w.Header().Set("Cache-Control","no-store")
    return complianceHTML.Execute(w,p)
}
var complianceHTML=template.Must(template.New("compliance-concierge").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>OpenCMMC | Your compliance concierge</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#f6f3eb;color:#20211e;font:16px/1.6 system-ui,sans-serif}header{background:#111210;color:#f6f3eb;padding:24px 20px}header div,main{max-width:850px;margin:auto}header a{color:inherit}main{padding:24px 16px 60px}h1{font-size:clamp(1.8rem,5vw,2.6rem);line-height:1.15;margin:12px 0}h2{line-height:1.25}p{margin:8px 0 14px}.panel{background:#fff;border:1px solid #d8d1c4;border-radius:12px;padding:20px;margin:16px 0}.choice{display:flex;gap:12px;align-items:flex-start;padding:14px;border:1px solid #d8d1c4;border-radius:8px;margin:8px 0;cursor:pointer}.choice input{width:22px;height:22px;flex:none;margin:3px 0}button,.btn{display:inline-block;background:#20211e;color:#fff;padding:12px 20px;min-height:44px;border:0;border-radius:7px;font:inherit;font-weight:650;text-decoration:none;cursor:pointer}a{color:#254d78}a:focus-visible,button:focus-visible,input:focus-visible{outline:3px solid #966b2e;outline-offset:3px}.muted,small{color:#52544d}.tag{font-size:.83rem;font-weight:650;color:#5e5138}fieldset{border:0;padding:0;margin:0}legend{font-weight:650}li{margin:8px 0}summary{cursor:pointer}article{padding:16px 0;border-bottom:1px solid #ddd}article:last-child{border:0}@media print{header,nav,.no-print,form{display:none}body,main,.panel{background:white;padding:0;border:0}article{break-inside:avoid}}
` + openCMMCTheme + `</style></head><body>` + openCMMCBrandHeader + `<div class="recovery-page"><p>One place to understand what matters, and what to do next.</p><a href="/">Return to my CMMC workspace</a></div><main>
<nav class="no-print"><a href="/compliance">Start again</a> · <a href="/compliance?step=catalog">Browse all {{.AllCount}} entries</a></nav>
{{if eq .Step "start"}}
<p class="tag">STEP 1 OF 3</p><h1>What would you like help with?</h1><p>Choose everything that sounds like your business. You don't need to know the names of the rules.</p>
{{if .Invalid}}<p role="alert">Choose at least one area to continue.</p>{{end}}
<form action="/compliance" method="get"><input type="hidden" name="step" value="choose"><fieldset><legend>Tell us what matters to you</legend>{{range .Goals}}<label class="choice"><input type="checkbox" name="goal" value="{{.ID}}"><span>{{.Label}}</span></label>{{end}}</fieldset><button type="submit">Show me what to consider</button></form>
<p class="muted">Not sure? Choose protecting your business and customer information, or browse the catalog. No company name, payment or private documents required.</p>
{{else if eq .Step "choose"}}
<p class="tag">STEP 2 OF 3</p><h1>Here is what may matter to you.</h1><p>We found {{len .Cards}} possible matches. These are leads to investigate, not a determination that a law or standard applies to you. Keep the ones you want to explore.</p>
{{if .Invalid}}<p role="alert">Select at least one framework from your shortlist.</p>{{end}}
<form action="/compliance" method="get"><input type="hidden" name="step" value="plan">{{range .Chosen}}<input type="hidden" name="goal" value="{{.ID}}">{{end}}<fieldset><legend>Your shortlist</legend>{{range .Cards}}<label class="choice"><input type="checkbox" name="framework" value="{{.ID}}" checked><span><strong>{{.Name}}</strong><br><span class="tag">{{.Kind}} · {{if eq .Assessment "CMMC_WORKBENCH"}}Existing readiness workbench{{else}}Discovery and user-entered readiness records{{end}}</span><br>{{.Value}}<br><small>Why shown: {{.Reason}}</small></span></label>{{end}}</fieldset><button type="submit">Make my action plan</button></form>
{{else if eq .Step "plan"}}
<p class="tag">STEP 3 OF 3</p><h1>Your next steps are ready.</h1><p>You have a starting plan for {{len .Cards}} selected entries. Start with work that helps across several goals before spending time on framework-specific tasks.</p><section class="panel"><h2>What you get right now</h2><p><strong>{{len .Cards}}</strong> potential frameworks to investigate · <strong>{{len .Tasks}}</strong> practical starting tasks · <strong>one</strong> printable plan.</p><p>No purchase required. No claim that any selected obligation applies or has been satisfied.</p></section>
<section class="panel"><h2>Start here: your first useful hour</h2><ol><li><strong>Find the actual requirement.</strong> Review the contract, customer request, jurisdiction and relevant version with an authorized owner.</li><li><strong>Know your scope.</strong> Make a simple list of systems, information, services and people involved. Keep it locally.</li><li><strong>Know who is responsible.</strong> Identify an owner and existing policies, access records, risk records and review evidence. Do not upload private information here.</li><li><strong>Choose one gap to investigate.</strong> Record why it matters, who owns it and the next action.</li></ol><p>These are general planning activities, not validated cross-framework control mappings or a compliance score.</p></section>
<section class="panel"><h2>Your practical starting checklist</h2><p>These suggestions are based on the frameworks you kept. They are planning steps, not requirements that have been independently mapped.</p>{{range .Tasks}}<article><h3>{{.Title}}</h3><p>{{.Action}}</p><p><strong>What to look for:</strong> {{.Evidence}}.</p></article>{{end}}</section>
<section class="panel"><h2>Your selected frameworks</h2>{{range .Cards}}<article><h3>{{.Name}}</h3><p class="tag">{{.Kind}} · {{if eq .Assessment "CMMC_WORKBENCH"}}Readiness workbench available{{else}}Discovery only; user-entered reviews available{{end}}</p><p>{{.Value}}</p><p><strong>Next:</strong> Confirm applicability, edition and assessment method with the source owner and your qualified reviewer.</p><p><a href="{{.Source}}" target="_blank" rel="noopener noreferrer">Visit official publisher (opens externally)</a></p></article>{{end}}</section>
{{if .HasCMMC}}<section class="panel"><h2>Ready to work on CMMC?</h2><p>The existing local workbench supports Level 1 and Level 2 readiness records. Verify your contractual baseline; Level 2 objective-level review still requires an independently verified catalog.</p><a class="btn" href="/">Open my CMMC workbench</a></section>{{end}}
<section class="panel"><h2>Turn this plan into your workspace</h2><p>Keep your selected frameworks, record the criteria you need to review and attach evidence once. Review each relationship separately.</p><form method="post" action="/universal/start"><input type="hidden" name="csrf" value="{{.CSRF}}">{{range .Cards}}<input type="hidden" name="framework" value="{{.ID}}">{{end}}<button>Create or update my free workspace</button></form><p><a href="/universal">Open an existing universal workspace</a></p></section><section class="panel"><h2>Keep your plan</h2><p>Print this page or save it as PDF using your browser. Your choices are saved only when you select Create or update my free workspace. Review the plan before sharing.</p><p>The universal workspace supports user-entered source-linked criteria and separate recorded reviews for every catalog entry. Complete verified requirement catalogs and authoritative control crosswalks are not included.</p></section>
{{else}}
<h1>Explore the compliance catalog.</h1><p>{{.AllCount}} entries across security, contracts, government, privacy, healthcare, payments, finance, AI, infrastructure and operations. This is an expandable discovery catalog, not every applicable law worldwide.</p>{{range .Catalog}}<article><h2>{{.Name}}</h2><p class="tag">{{.Kind}} · {{if eq .Assessment "CMMC_WORKBENCH"}}Readiness workbench{{else}}Discovery only; user-entered reviews available{{end}}</p><p>{{.Value}}</p><a href="{{.Source}}" target="_blank" rel="noopener noreferrer">Official publisher (opens externally)</a></article>{{end}}<p><a class="btn" href="/compliance">Help me choose</a></p>
{{end}}
<footer><small>Offline planning assistance. No certification, legal advice, automatic applicability decision or authoritative crosswalk. Sources require an internet connection only if you choose to open them. Verify current editions and local obligations independently.</small></footer>
</main></body></html>`))
