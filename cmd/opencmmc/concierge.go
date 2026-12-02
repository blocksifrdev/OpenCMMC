package main

import (
    "errors"
    "fmt"
    "html/template"
    "net/http"
    "strings"

    "github.com/blocksifrdev/OpenCMMC/internal/cmmc"
)

// Explanatory content only. Does not amend the baseline or assessment logic.
type localGuide struct { Title, Meaning, Action, Evidence, Source string }
var localGuides = map[string]localGuide{
	"FAR-52.204-21-b.1.i": {"Who is allowed to use your systems?", "Restrict system access to approved people, processes and devices.", "Compare approved identities and devices with actual access.", "Access list and documented permission review.", "FAR 52.204-21(b)(1)(i); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.ii": {"What is each person allowed to do?", "Limit system functions to those approved for the person or process.", "Review roles and permissions against job duties.", "Role matrix and permission test.", "FAR 52.204-21(b)(1)(ii); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.iii": {"Which outside systems can connect?", "Check and limit external system connections and use.", "Identify outside devices and services, then review permitted connections.", "Connection inventory and approved access rules.", "FAR 52.204-21(b)(1)(iii); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.iv": {"What information can be made public?", "Control information posted to public systems.", "Review the process for approving public content.", "Publication procedure and review records.", "FAR 52.204-21(b)(1)(iv); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.v": {"Can you identify who or what is connecting?", "Identify users, processes and devices.", "Review how identities are assigned and tracked.", "Identity inventory and device registration records.", "FAR 52.204-21(b)(1)(v); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.vi": {"How do you confirm an identity?", "Verify identities before allowing access.", "Review authentication configuration and test an approved scenario.", "Authentication settings and test observations.", "FAR 52.204-21(b)(1)(vi); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.vii": {"What happens to old storage devices?", "Protect information when media is discarded or reused.", "Review how approved sanitization or destruction is performed.", "Media disposal procedures and completion records.", "FAR 52.204-21(b)(1)(vii); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.viii": {"Who can enter protected areas?", "Restrict physical access to systems and their operating environments.", "Review access permissions for relevant facilities and equipment.", "Approved access roster and physical security review.", "FAR 52.204-21(b)(1)(viii); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.ix": {"How are visitors and physical access managed?", "Manage visitors, access logs and physical access devices.", "Review visitor escort procedures, entry logs and key or badge controls.", "Visitor procedure and authorized access records.", "FAR 52.204-21(b)(1)(ix); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.x": {"How is network traffic protected?", "Monitor and protect communications at external and key internal boundaries.", "Review boundary controls and authorized traffic flows.", "Network diagram and boundary-rule review.", "FAR 52.204-21(b)(1)(x); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.xi": {"Are public-facing systems separated?", "Separate publicly accessible components from internal networks.", "Review network segmentation and approved traffic paths.", "Network layout and segmentation test observations.", "FAR 52.204-21(b)(1)(xi); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.xii": {"How do you fix security flaws?", "Identify, report and correct system flaws in a timely manner.", "Review vulnerability and patch handling against your approved process.", "Patch records and remediation history.", "FAR 52.204-21(b)(1)(xii); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.xiii": {"How do you protect against malicious code?", "Provide malicious-code protection at appropriate system locations.", "Review coverage and configuration of approved protective tools.", "Protection inventory and configuration review.", "FAR 52.204-21(b)(1)(xiii); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.xiv": {"Is protection kept up to date?", "Keep malicious-code protection current.", "Check how updates are applied and monitored.", "Update settings and recent update records.", "FAR 52.204-21(b)(1)(xiv); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.xv": {"Are scans performed when needed?", "Use periodic scanning and real-time scanning of externally sourced files.", "Review scheduled scans and approved file-scanning behavior.", "Scan configuration and recent test or scan records.", "FAR 52.204-21(b)(1)(xv); acquisition.gov/far/52.204-21"},
    "3.1.1": {"Who is allowed to use your systems?", "Restrict access to authorized users, processes and devices or other systems.", "Compare approved identities and devices with actual access.", "Access inventory and a documented access review.", "NIST SP 800-171 Rev. 2, 3.1.1"},
}
func guideFor(id string) localGuide { return localGuides[id] }

type localEvidenceLink struct {Control, Objective string}
type localEvidenceRecord struct {
    Path, SHA256, CapturedAt, Label, OriginalLabel string
    Links []localEvidenceLink
    Conflict bool
}
// The existing workspace references are the source of truth. No separate
// metadata file or migration is required, so existing snapshots remain valid.
func (u *localUI) collectEvidenceRecords() ([]localEvidenceRecord,error) {
    state,err:=u.state();if err!=nil{return nil,err}
    out:=[]localEvidenceRecord{}
    index:=map[string]int{}
    add:=func(path,digest,at,label,control,objective string){
        i,found:=index[path]
        if !found {
            i=len(out);index[path]=i
            display:=label;if display=="" {display=fmt.Sprintf("Evidence %d",i+1)}
            out=append(out,localEvidenceRecord{Path:path,SHA256:digest,CapturedAt:at,Label:display,OriginalLabel:label})
        }
        if out[i].SHA256!=digest || out[i].CapturedAt!=at {out[i].Conflict=true}
        out[i].Links=append(out[i].Links,localEvidenceLink{control,objective})
    }
    switch state.Mode {
    case "basic":
        ws,e:=u.readBasic();if e!=nil{return nil,e}
        for _,c:=range ws.Controls {for _,v:=range c.Evidence {add(v.Path,v.SHA256,v.CapturedAt,v.Label,c.ID,"")}}
    case "objectives":
        ws,e:=u.readObjectives();if e!=nil{return nil,e}
        for _,c:=range ws.Controls {for _,o:=range c.Objectives {for _,v:=range o.Evidence {add(v.Path,v.SHA256,v.CapturedAt,v.Label,c.ID,o.ID)}}}
    }
    return out,nil
}
// Reuse is an explicit authenticated relationship, not an assessment decision.
// Recheck the referenced local bytes before linking; never accept a new path or
// digest from the browser, and never copy the file or elevate readiness.
func (u *localUI) reuseEvidence(r *http.Request) error {
    path:=r.FormValue("evidence")
    all,err:=u.collectEvidenceRecords();if err!=nil{return err}
    var chosen *localEvidenceRecord
    for i:=range all{if all[i].Path==path{chosen=&all[i];break}}
    if chosen==nil || chosen.Conflict{return errors.New("existing evidence is unavailable or has conflicting metadata")}
    if !snapshotIsFileName("evidence/"+chosen.Path){return errors.New("existing evidence has an unsafe file reference")}
    b,err:=snapshotReadFile(u.root,"evidence/"+chosen.Path,maxUIEvidence);if err!=nil{return err}
    if snapshotDigest(b)!=chosen.SHA256{return errors.New("existing evidence fingerprint does not match")}
    state,err:=u.state();if err!=nil{return err}
    control,objective:=r.FormValue("control"),r.FormValue("objective")
    if state.Mode=="basic" && objective=="" {
        ws,e:=u.readBasic();if e!=nil{return e}
        for i:=range ws.Controls {c:=&ws.Controls[i];if c.ID!=control{continue}
            for _,v:=range c.Evidence{if v.Path==chosen.Path{return errors.New("evidence already linked to this requirement")}}
            c.Evidence=append(c.Evidence,cmmc.Evidence{Label:chosen.OriginalLabel,Path:chosen.Path,SHA256:chosen.SHA256,CapturedAt:chosen.CapturedAt})
            if e=cmmc.ValidatedWorkspace(ws);e!=nil{return e}
            return uiWriteJSON(u.root+"/requirements.json",ws)
        }
    }
    if state.Mode=="objectives" {
        ws,e:=u.readObjectives();if e!=nil{return e}
        for i:=range ws.Controls{c:=&ws.Controls[i];if c.ID!=control{continue}
            for j:=range c.Objectives{o:=&c.Objectives[j];if o.ID!=objective{continue}
                for _,v:=range o.Evidence{if v.Path==chosen.Path{return errors.New("evidence already linked to this objective")}}
                o.Evidence=append(o.Evidence,cmmc.ObjectiveEvidence{Label:chosen.OriginalLabel,Path:chosen.Path,SHA256:chosen.SHA256,CapturedAt:chosen.CapturedAt})
                if e=cmmc.ValidateObjectiveWorkspace(ws);e!=nil{return e}
                return uiWriteJSON(u.root+"/objectives.json",ws)
            }
        }
    }
    return errors.New("unknown evidence destination")
}

func (u *localUI) showWorkError(w http.ResponseWriter,r *http.Request,err error) {
    message:="OpenCMMC could not complete this request. Reopen your workspace to check its current state before trying again."
    reason:=err.Error()
    switch {
    case strings.Contains(reason,"reviewer and rationale required"),strings.Contains(reason,"requires reviewer"),strings.Contains(reason,"requires reviewer identification"):
        message="Please provide the reviewer name and an explanation of the finding, then try again."
    case strings.Contains(reason,"assessment method required"):
        message="Choose how the finding was reviewed: examine, interview or test."
    case strings.Contains(reason,"evidence label exceeds"):
        message="Please shorten the evidence name to 120 bytes or fewer."
    case strings.Contains(reason,"exceeds 10 MiB"):
        message="This file is larger than 10 MiB. Choose a smaller approved evidence file."
    case strings.Contains(reason,"already linked"):
        message="This evidence is already linked here. You do not need to add another copy."
    case strings.Contains(reason,"workspace already exists"):
        message="Your existing workspace is protected. For another assessment, use a separate approved data directory."
    case strings.Contains(reason,"fingerprint does not match"):
        message="This file no longer matches its recorded fingerprint. Review the original evidence before linking it."
    case strings.Contains(reason,"cannot replace a workspace"):
        message="Your recorded reviews are protected. Do not replace the objective catalog over existing decisions."
    }
    w.Header().Set("Content-Type","text/html; charset=utf-8")
    w.WriteHeader(http.StatusBadRequest)
    _=localWorkErrorHTML.Execute(w,message)
}

var localWorkErrorHTML=template.Must(template.New("work-error").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>OpenCMMC | Let's get you back on track</title><style>body{font:16px/1.6 system-ui,sans-serif;background:#f6f3eb;color:#20211e;margin:30px auto;max-width:680px;padding:20px}main{background:white;padding:24px;border-radius:12px}</style><main><h1>Let's get you back on track.</h1><p>{{.}}</p><p><a href="/">Return to your workspace</a></p><p>Keep your local assessment folder. Never share credentials, private access URLs or real evidence in public support requests.</p></main></html>`))

var localReportHTML=template.Must(template.New("readiness-report").Parse(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>OpenCMMC | Your readiness report</title><style>body{font:16px/1.55 system-ui,sans-serif;color:#20211e;background:#f6f3eb;max-width:1000px;margin:auto;padding:24px}main{background:white;padding:24px;border-radius:12px}table{width:100%;border-collapse:collapse;overflow-wrap:anywhere}td,th{border-bottom:1px solid #ddd;padding:10px;text-align:left;vertical-align:top}a{color:#254d78}@media print{body{background:white;padding:0}main{padding:0}nav{display:none}tr{break-inside:avoid}}</style></head><body><main><nav><a href="/">Return to your workspace</a> | <a href="/export">Download JSON</a></nav><h1>Your readiness report</h1><p>System: <strong>{{.Scope}}</strong> | CMMC Level {{.Level}}</p><h2>What you have accomplished</h2><p>{{.Reviewed}} of {{.Total}} requirements have reviewer decisions recorded. This measures review activity, not compliance.</p><p>{{.Summary}}</p><h2>What needs attention</h2>{{if .NextID}}<p>Suggested next review: <a href="/?control={{.NextID}}">{{if .NextTitle}}{{.NextTitle}}{{else}}{{.NextID}}{{end}}</a>.</p>{{else}}<p>Review all findings with an authorized assessor.</p>{{end}}<h2>Your requirement-by-requirement record</h2><table><thead><tr><th>Requirement</th><th>Recorded status</th></tr></thead><tbody>{{range .Controls}}<tr><td>{{if .Description}}{{.Description}}<br>{{end}}<small>{{.ID}}</small></td><td>{{.Status}}</td></tr>{{end}}</tbody></table><h2>Before you share this</h2><p>Use your browser's print option to save a readable copy to an approved location. Reports may include sensitive scope and status information. Review before sharing.</p><p><strong>Readiness, not certification.</strong> Reviewer assertions, linked files and matching hashes do not establish control effectiveness. This is not an official assessment, SPRS score or government submission. Level 2 catalog completeness and applicability require independent review.</p><small>OpenCMMC {{.Version}} | Local report</small></main></body></html>`))
