package main

import (
    "encoding/json"
    "errors"
    "html/template"
    "net/http"
    "os"
    "path/filepath"
    "strings"
    "time"
)

const pqcMaxRecords = 500
const pqcSchema = "opencmmc.crypto-readiness.v1"

type pqcRecord struct {
    ID string `json:"id"`
    Asset string `json:"asset"`
    Algorithm string `json:"algorithm"`
    Purpose string `json:"purpose"`
    Longevity string `json:"longevity"`
    Evidence string `json:"evidence_reference"`
    RecordedAt string `json:"recorded_at"`
}

type pqcWorkspace struct {
    Schema string `json:"schema"`
    Records []pqcRecord `json:"records"`
}

type pqcRow struct {
    pqcRecord
    Priority, Action string
}

func pqcAllowed(v string, values ...string) bool {
    for _, item := range values { if v == item { return true } }
    return false
}

func pqcValidate(r pqcRecord) error {
    if strings.TrimSpace(r.Asset) == "" || len(r.Asset)>120 || len(r.Evidence)>180 {
        return errors.New("enter a short asset label and an optional evidence reference")
    }
    if !pqcAllowed(r.Algorithm, "RSA", "ECC", "DH", "ML-KEM", "ML-DSA", "SLH-DSA", "AES", "Other", "Unknown") ||
        !pqcAllowed(r.Purpose, "key establishment", "signature", "encryption", "unknown") ||
        !pqcAllowed(r.Longevity, "long-lived", "short-lived", "unknown") {
        return errors.New("choose a supported algorithm, purpose and retention category")
    }
    return nil
}

func pqcPlan(r pqcRecord) pqcRow {
    row := pqcRow{pqcRecord:r, Priority:"Review", Action:"Confirm algorithm, implementation, parameters, dependencies and policy with the system owner."}
    switch r.Algorithm {
    case "RSA", "ECC", "DH":
        row.Priority = "High"
        row.Action = "Identify supported migration options and test interoperability before changing production."
        if r.Purpose=="key establishment" && r.Longevity!="short-lived" {
            row.Priority = "First"
            row.Action = "Assess harvest-now-decrypt-later exposure and prioritize approved post-quantum key establishment."
        }
        if r.Purpose=="signature" {
            row.Action = "Plan algorithm-agile signatures and preserve historical verification evidence before retiring keys."
        }
    case "ML-KEM", "ML-DSA", "SLH-DSA":
        row.Action = "Verify approved implementation, parameters, protocol integration, key management and downgrade protection."
    case "AES":
        row.Action = "Verify key length, mode, key establishment and lifecycle; symmetric encryption alone does not establish quantum readiness."
    }
    return row
}

func (u *localUI) pqcRead() (pqcWorkspace,error) {
    p := pqcWorkspace{Schema:pqcSchema, Records:[]pqcRecord{}}
    err := uiReadJSON(filepath.Join(u.root,"crypto-readiness.json"), &p)
    if os.IsNotExist(err) {return pqcWorkspace{Schema:pqcSchema, Records:[]pqcRecord{}},nil}
    if err!=nil {return p,err}
    if p.Schema!=pqcSchema || len(p.Records)>pqcMaxRecords {return p,errors.New("invalid cryptographic workspace")}
    seen:=map[string]bool{}
    for _,r:=range p.Records {
        if err:=pqcValidate(r);err!=nil{return p,err}
        if r.ID=="" || seen[r.ID] {return p,errors.New("invalid cryptographic record identifier")}
        seen[r.ID]=true
    }
    return p,nil
}

// Called only after ServeHTTP's existing session, origin, CSRF and locking checks.
func (u *localUI) pqcHandler(w http.ResponseWriter,r *http.Request) error {
    p,err:=u.pqcRead()
    if err!=nil{return err}
    if r.Method=="POST" && r.URL.Path=="/crypto/add" {
        rec:=pqcRecord{Asset:strings.TrimSpace(r.PostFormValue("asset")),Algorithm:r.PostFormValue("algorithm"),Purpose:r.PostFormValue("purpose"),Longevity:r.PostFormValue("longevity"),Evidence:strings.TrimSpace(r.PostFormValue("evidence")),RecordedAt:time.Now().UTC().Format(time.RFC3339)}
        if err=pqcValidate(rec);err!=nil{return err}
        if len(p.Records)>=pqcMaxRecords{return errors.New("inventory record limit reached; export your inventory")}
        rec.ID,err=localUISecret()
        if err!=nil{return err}
        p.Records=append(p.Records,rec)
        if err=uiWriteJSON(filepath.Join(u.root,"crypto-readiness.json"),p);err!=nil{return err}
        http.Redirect(w,r,"/crypto",http.StatusSeeOther)
        return nil
    }
    rows:=make([]pqcRow,0,len(p.Records))
    for _,record:=range p.Records {rows=append(rows,pqcPlan(record))}
    if r.URL.Path=="/crypto/report" {
        b,e:=json.MarshalIndent(struct{
            Schema string `json:"schema"`
            EvidenceState string `json:"evidence_state"`
            Records []pqcRow `json:"records"`
        }{pqcSchema,"SELF_REPORTED_NOT_VERIFIED",rows},"","  ")
        if e!=nil{return e}
        w.Header().Set("Content-Type","application/json")
        w.Header().Set("Content-Disposition",`attachment; filename="crypto-readiness.json"`)
        _,e=w.Write(append(b,'\n'))
        return e
    }
    w.Header().Set("Content-Type","text/html; charset=utf-8")
    return pqcHTML.Execute(w,struct{CSRF string; Rows []pqcRow}{u.secret,rows})
}

var pqcHTML=template.Must(template.New("crypto-readiness").Parse(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>OpenCMMC | Cryptographic readiness</title><style>`+openCMMCTheme+`</style></head><body><main>
<p><a href="/">Back to your workbench</a></p>
<h1>Will your security stand the test of time?</h1>
<p>Find what protects your business, then plan what needs to change.</p>
<section class="panel"><h2>Discover</h2><p>Add one system or cryptographic dependency. Use an approved label, not credentials, keys, private documents or sensitive system details.</p>
<form method="post" action="/crypto/add"><input type="hidden" name="csrf" value="{{.CSRF}}">
<label>System or dependency <input name="asset" maxlength="120" required></label>
<label>Algorithm <select name="algorithm"><option>Unknown</option><option>RSA</option><option>ECC</option><option>DH</option><option>ML-KEM</option><option>ML-DSA</option><option>SLH-DSA</option><option>AES</option><option>Other</option></select></label>
<label>Purpose <select name="purpose"><option>unknown</option><option>key establishment</option><option>signature</option><option>encryption</option></select></label>
<label>Protection lifetime <select name="longevity"><option>unknown</option><option>long-lived</option><option>short-lived</option></select></label>
<label>Approved evidence reference (optional) <input name="evidence" maxlength="180"></label>
<button>Add to inventory</button></form></section>
<section class="panel"><h2>Understand and prepare</h2><p>{{len .Rows}} dependencies recorded. Priorities are screening suggestions, not a risk assessment or proof of exposure.</p>
{{range .Rows}}<article><h3>{{.Asset}}: {{.Algorithm}}</h3><p>{{.Purpose}} · {{.Longevity}} · <strong>{{.Priority}}</strong></p><p>{{.Action}}</p><p>Evidence reference: {{if .Evidence}}{{.Evidence}}{{else}}Not supplied{{end}}</p></article>{{else}}<p>Start with a certificate, secure connection, signing key or application dependency.</p>{{end}}</section>
<section class="panel"><h2>Verify</h2><p>All entries are self-reported and unverified. An evidence reference is not independent verification. Confirm actual runtime use and migration results with an approved reviewer.</p><p><a href="/crypto/report">Export local readiness record</a></p><p>This separate inventory is not included in existing assessment backup exports. Keep an approved protected copy of the workspace.</p></section>
</main></body></html>`))
