package main

import (
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "encoding/csv"
    "errors"
    "fmt"
    "io"
    "net/http"
    "os"
    "path/filepath"
    "regexp"
    "strings"
    "time"
)

const universalSchema="opencmmc.universal.v1"
const universalLibraryVersion="2026-12-02.v1"
const universalMaxFile=2<<20
const universalMaxEvidence=6<<20
const universalMaxJSON=11<<20
const universalMaxRequirements=1000

type universalControl struct { ID,Title,Action,Examples string; Groups []string }
var universalControls=[]universalControl{
    {"UC01","Know what is in scope","List systems, processes, locations and information categories.","Scope statement, asset inventory",[]string{"security","contracts","defense","government","privacy","health","payments","finance","ai","critical","operations"}},
    {"UC02","Assign responsibility","Identify accountable owners and review responsibilities.","Owner register, approved responsibilities",[]string{"security","contracts","defense","government","privacy","health","payments","finance","ai","critical","operations"}},
    {"UC03","Understand obligations","Record applicable contracts, laws, versions and customer expectations.","Obligation register, authorized scope review",[]string{"security","contracts","defense","government","privacy","health","payments","finance","ai","critical","operations"}},
    {"UC04","Review risks","Identify plausible adverse outcomes and document decisions about treatment.","Risk register, approved risk review",[]string{"security","contracts","defense","government","privacy","health","payments","finance","ai","critical","operations"}},
    {"UC05","Control access","Compare authorized access to actual permissions and review privileged roles.","Access review, role matrix",[]string{"security","contracts","defense","government","privacy","health","payments","finance","ai","critical"}},
    {"UC06","Verify identities","Review authentication methods and approved account lifecycle.","Authentication settings, test record",[]string{"security","contracts","defense","government","privacy","health","payments","finance","critical"}},
    {"UC07","Protect information","Identify storage and transfer protections appropriate to the boundary.","Data flow diagram, encryption review",[]string{"security","contracts","defense","government","privacy","health","payments","finance","ai","critical"}},
    {"UC08","Manage changes","Review approval, impact, testing and recovery of consequential changes.","Change records, test notes",[]string{"security","contracts","defense","government","payments","finance","ai","critical","operations"}},
    {"UC09","Find and correct weaknesses","Review authorized vulnerability and defect management.","Remediation record, approved test",[]string{"security","contracts","defense","government","health","payments","finance","ai","critical","operations"}},
    {"UC10","Monitor important events","Review monitoring coverage, retention and escalation.","Monitoring plan, alert test",[]string{"security","contracts","defense","government","privacy","health","payments","finance","ai","critical"}},
    {"UC11","Respond to incidents","Document escalation, reporting, recovery and lessons learned.","Response plan, exercise notes",[]string{"security","contracts","defense","government","privacy","health","payments","finance","ai","critical","operations"}},
    {"UC12","Keep services available","Review continuity, backup and restoration arrangements.","Recovery plan, restore test",[]string{"security","contracts","defense","government","health","payments","finance","critical","operations"}},
    {"UC13","Manage suppliers","Identify dependencies and review supplier obligations and risks.","Supplier inventory, risk review",[]string{"security","contracts","defense","government","privacy","health","payments","finance","ai","critical","operations"}},
    {"UC14","Prepare your people","Review role-specific training and reporting expectations.","Training plan, completion record",[]string{"security","contracts","defense","government","privacy","health","payments","finance","ai","critical","operations"}},
    {"UC15","Manage information lifecycle","Review collection, purpose, retention, disposal and rights processes as applicable.","Data inventory, retention schedule",[]string{"security","defense","government","privacy","health","payments","finance","ai"}},
    {"UC16","Review AI impacts","Record intended use, human oversight, evaluations and escalation.","AI inventory, risk assessment, evaluation record",[]string{"ai"}},
    {"UC17","Protect physical operations","Review physical access, equipment and safety constraints.","Site review, access procedure",[]string{"defense","government","critical","health","operations"}},
    {"UC18","Review financial controls","Identify reporting processes, approvals and incompatible duties.","Process map, approval and reconciliation records",[]string{"finance","contracts"}},
    {"UC19","Improve business processes","Define outcomes, monitor performance, and address deficiencies.","Process metrics, corrective action record",[]string{"operations"}},
    {"UC20","Review effectiveness","Plan independent reviews and record findings and corrective actions.","Review plan, findings, closure record",[]string{"security","contracts","defense","government","privacy","health","payments","finance","ai","critical","operations"}},
    {"UC21","Protect patient information","Review relevant information roles, permitted handling and health-system scope.","Role review, agreement inventory",[]string{"health"}},
    {"UC22","Understand payment boundaries","Review payment account data paths and provider responsibilities.","Payment flow, acquirer scope review",[]string{"payments"}},
    {"UC23","Manage environmental and safety impacts","Identify hazards, impacts, legal duties and responsible owners.","Hazard register, impact review",[]string{"operations","critical"}},
    {"UC24","Manage regulatory and ethics reporting","Review reporting routes, escalation, conduct and applicable deadlines.","Reporting calendar, escalation procedure",[]string{"finance","privacy","health","ai","operations","critical"}},
}

type universalEvidence struct { ID,Label,CapturedAt string; Data []byte }
type universalReview struct { Status,Owner,Note string; Evidence []string }
type universalRequirement struct { ID,Title,Source string; Controls []string; Review universalReview }
type universalFramework struct { ID,Edition,SourceSHA256,ImportedAt string; Requirements []universalRequirement }
type universalWorkspace struct {
    Schema,LibraryVersion,Scope string
    Frameworks []universalFramework
    Shared map[string]universalReview
    Evidence []universalEvidence
}
var universalID=regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_.:/() -]{0,99}$")
func universalDigest(b []byte) string { h:=sha256.Sum256(b);return hex.EncodeToString(h[:]) }
func universalFindFramework(id string) (frameworkEntry,bool) {for _,f:=range complianceCatalog{if f.ID==id{return f,true}};return frameworkEntry{},false}
func universalFindControl(id string) (universalControl,bool) {for _,c:=range universalControls{if c.ID==id{return c,true}};return universalControl{},false}
func universalThemes(f frameworkEntry) []universalControl {
    out:=[]universalControl{}
    for _,c:=range universalControls{matched:=false;for _,g:=range f.Groups{for _,cg:=range c.Groups{if g==cg{matched=true}}};if matched{out=append(out,c)}}
    return out
}
func universalNew(scope string,ids []string) (universalWorkspace,error) {
    w:=universalWorkspace{Schema:universalSchema,LibraryVersion:universalLibraryVersion,Scope:strings.TrimSpace(scope),Shared:map[string]universalReview{}}
    seen:=map[string]bool{}
    for _,id:=range ids {if _,ok:=universalFindFramework(id);!ok{return w,errors.New("unknown framework")};if !seen[id]{seen[id]=true;w.Frameworks=append(w.Frameworks,universalFramework{ID:id})}}
    return w,universalValidate(w)
}
func universalReviewValid(r universalReview, evidence map[string]bool) error {
    switch r.Status{case "", "NOT_STARTED","IN_PROGRESS","GAP","REVIEW_RECORDED":default:return errors.New("invalid review state")}
    if len(r.Owner)>120 || len(r.Note)>2000 || len(r.Evidence)>64{return errors.New("review exceeds limits")}
    if (r.Status=="GAP" || r.Status=="REVIEW_RECORDED") && (strings.TrimSpace(r.Owner)=="" || strings.TrimSpace(r.Note)==""){return errors.New("reviewer and rationale required")}
    if r.Status=="REVIEW_RECORDED" && len(r.Evidence)==0{return errors.New("recorded review requires evidence")}
    seen:=map[string]bool{}
    for _,id:=range r.Evidence{if !evidence[id]||seen[id]{return errors.New("unknown or duplicate evidence reference")};seen[id]=true}
    return nil
}
func universalValidate(w universalWorkspace) error {
    if w.Schema!=universalSchema || w.LibraryVersion!=universalLibraryVersion || len(w.Scope)==0 || len(w.Scope)>160 || len(w.Frameworks)==0 || len(w.Frameworks)>50 || w.Shared==nil{return errors.New("invalid universal workspace")}
    ids:=map[string]bool{};total:=0
    if len(w.Evidence)>128{return errors.New("evidence library count limit")}
    for _,e:=range w.Evidence {total+=len(e.Data);if len(e.Data)==0||len(e.Data)>universalMaxFile||len(e.Label)==0||len(e.Label)>120||e.ID!=universalDigest(e.Data)||ids[e.ID]{return errors.New("invalid or conflicting evidence")};if _,err:=time.Parse(time.RFC3339,e.CapturedAt);err!=nil{return errors.New("invalid evidence timestamp")};ids[e.ID]=true}
    if total>universalMaxEvidence{return errors.New("evidence library size limit")}
    seen:=map[string]bool{};reqCount:=0
    for _,f:=range w.Frameworks{
        if _,ok:=universalFindFramework(f.ID);!ok||seen[f.ID]{return errors.New("unknown or duplicate framework")};seen[f.ID]=true
        if len(f.Requirements)==0{if f.Edition!=""||f.SourceSHA256!=""||f.ImportedAt!=""{return errors.New("empty catalog metadata")};continue}
        if len(f.Edition)==0||len(f.Edition)>120||!regexp.MustCompile("^[a-f0-9]{64}$").MatchString(f.SourceSHA256){return errors.New("catalog source or edition missing")}
        if _,err:=time.Parse(time.RFC3339,f.ImportedAt);err!=nil{return errors.New("invalid catalog timestamp")}
        rs:=map[string]bool{};reqCount+=len(f.Requirements)
        for _,r:=range f.Requirements{
            if !universalID.MatchString(r.ID)||rs[r.ID]||len(r.Title)==0||len(r.Title)>500||len(r.Source)==0||len(r.Source)>500||len(r.Controls)>24{return errors.New("invalid requirement metadata")};rs[r.ID]=true
            cs:=map[string]bool{};for _,id:=range r.Controls{if _,ok:=universalFindControl(id);!ok||cs[id]{return errors.New("invalid or duplicate mapping")};cs[id]=true}
            if err:=universalReviewValid(r.Review,ids);err!=nil{return err}
        }
    }
    if reqCount>universalMaxRequirements{return errors.New("requirement count limit")}
    for id,r:=range w.Shared{if _,ok:=universalFindControl(id);!ok{return errors.New("unknown shared control")};if err:=universalReviewValid(r,ids);err!=nil{return err}}
    return nil
}
func (u *localUI) universalPath() string {return filepath.Join(u.root,"universal-workspace.json")}
func (u *localUI) universalLoad() (universalWorkspace,error) {var w universalWorkspace;err:=uiReadJSON(u.universalPath(),&w);if err==nil{err=universalValidate(w)};return w,err}
func (u *localUI) universalSave(w universalWorkspace) error {
    if err:=universalValidate(w);err!=nil{return err}
    data,err:=json.MarshalIndent(w,"","  ");if err!=nil{return err};if len(data)+1>universalMaxJSON{return errors.New("workspace size limit")}
    return uiWriteJSON(u.universalPath(),w)
}
func universalImport(f *universalFramework,edition,digest string,data []byte) error {
    if len(f.Requirements)>0{return errors.New("existing catalog is protected; use a separate workspace for another edition")}
    if len(data)==0||len(data)>universalMaxFile||universalDigest(data)!=strings.TrimSpace(digest){return errors.New("catalog fingerprint does not match")}
    reader:=csv.NewReader(strings.NewReader(string(data)));reader.FieldsPerRecord=4
    header,err:=reader.Read();if err!=nil{return err}
    if strings.Join(header,",")!="id,title,source,shared_controls"{return errors.New("CSV columns must be id,title,source,shared_controls")}
    rows:=[]universalRequirement{}
    for {row,err:=reader.Read();if err==io.EOF{break};if err!=nil{return err};if len(rows)>=universalMaxRequirements{return errors.New("requirement count limit")}
        r:=universalRequirement{ID:strings.TrimSpace(row[0]),Title:strings.TrimSpace(row[1]),Source:strings.TrimSpace(row[2])}
        if strings.TrimSpace(row[3])!=""{for _,id:=range strings.Split(row[3],";"){r.Controls=append(r.Controls,strings.TrimSpace(id))}}
        rows=append(rows,r)
    }
    if len(rows)==0{return errors.New("catalog has no requirements")}
    f.Edition=strings.TrimSpace(edition);f.SourceSHA256=universalDigest(data);f.ImportedAt=time.Now().UTC().Format(time.RFC3339);f.Requirements=rows
    return nil
}
func universalReviewFrom(r *http.Request) universalReview {
    return universalReview{Status:r.FormValue("status"),Owner:strings.TrimSpace(r.FormValue("owner")),Note:strings.TrimSpace(r.FormValue("note")),Evidence:r.Form["evidence"]}
}
func universalEvidenceAdd(w *universalWorkspace,label string,data []byte) (bool,error) {
    if len(data)==0||len(data)>universalMaxFile{return false,errors.New("evidence exceeds size limit or is empty")}
    id:=universalDigest(data);for _,e:=range w.Evidence{if e.ID==id{return false,nil}}
    w.Evidence=append(w.Evidence,universalEvidence{ID:id,Label:strings.TrimSpace(label),CapturedAt:time.Now().UTC().Format(time.RFC3339),Data:data})
    return true,nil
}
func (u *localUI) universalAction(w http.ResponseWriter,r *http.Request) error {
    op:=r.FormValue("op")
    ws,err:=u.universalLoad()
    if op=="create"{
        if err==nil{return errors.New("workspace already exists")}
        if !os.IsNotExist(err){return err}
        if r.FormValue("approved")!="yes"{return errors.New("approved encrypted storage confirmation required")}
        ws,err=universalNew(r.FormValue("scope"),r.Form["framework"]);if err!=nil{return err}
    }else{
        if err!=nil{return err}
        switch op {
        case "add-framework":
            id:=r.FormValue("framework");if _,ok:=universalFindFramework(id);!ok{return errors.New("unknown framework")}
            for _,f:=range ws.Frameworks{if f.ID==id{return errors.New("framework already added")}}
            ws.Frameworks=append(ws.Frameworks,universalFramework{ID:id})
        case "evidence":
            if r.FormValue("approved")!="yes"{return errors.New("approved encrypted storage confirmation required")}
            file,_,e:=r.FormFile("file");if e!=nil{return e};defer file.Close()
            b,e:=io.ReadAll(io.LimitReader(file,universalMaxFile+1));if e!=nil{return e}
            if _,e=universalEvidenceAdd(&ws,r.FormValue("label"),b);e!=nil{return e}
        case "shared":
            id:=r.FormValue("control");if _,ok:=universalFindControl(id);!ok{return errors.New("unknown shared control")}
            ws.Shared[id]=universalReviewFrom(r)
        case "import","review":
            var f *universalFramework
            for i:=range ws.Frameworks{if ws.Frameworks[i].ID==r.FormValue("framework"){f=&ws.Frameworks[i];break}}
            if f==nil{return errors.New("unknown workspace framework")}
            if op=="import"{
                if r.FormValue("approved")!="yes"{return errors.New("catalog authorization confirmation required")}
                file,_,e:=r.FormFile("catalog");if e!=nil{return e};defer file.Close()
                b,e:=io.ReadAll(io.LimitReader(file,universalMaxFile+1));if e!=nil{return e}
                if e=universalImport(f,r.FormValue("edition"),r.FormValue("digest"),b);e!=nil{return e}
            }else{
                found:=false
                for i:=range f.Requirements{if f.Requirements[i].ID==r.FormValue("requirement"){f.Requirements[i].Review=universalReviewFrom(r);found=true;break}}
                if !found{return errors.New("unknown requirement")}
            }
        case "backup":
            if r.FormValue("approved")!="yes"{return errors.New("approved encrypted storage confirmation required")}
            b,e:=json.MarshalIndent(ws,"","  ");if e!=nil{return e}
            w.Header().Set("Content-Type","application/json");w.Header().Set("Content-Disposition",`attachment; filename="universal-workspace-backup.json"`)
            _,_=w.Write(b);return nil
        default:return errors.New("unknown action")
        }
    }
    if err=u.universalSave(ws);err!=nil{return err}
    // Redirect only after durable save. No query-supplied success message.
    token,e:=localUISecret();dest:="/universal";if e==nil{u.flashToken=token;u.flashMessage="Your universal workspace was saved.";dest+="?saved="+token}
    http.Redirect(w,r,dest,http.StatusSeeOther);return nil
}
type universalFinding struct { ID,Title,Source,Status,Owner,Note string; Controls,Evidence []string; SuggestedEvidence []string }
type universalReport struct {
    Framework,Name,Edition,SourceSHA256,Scope,LibraryVersion,Notice string
    CatalogStatus string
    Imported,Unmapped,Reviewed,Gaps,Open int
    Findings []universalFinding
}
// Suggestions are derived from user-supplied shared-control links, never applied
// as evidence or a finding without explicit review.
func universalSuggestedEvidence(w universalWorkspace,item universalRequirement) []string {
    wanted:=map[string]bool{}
    for _,control:=range item.Controls{for _,id:=range w.Shared[control].Evidence{wanted[id]=true}}
    out:=[]string{}
    for _,e:=range w.Evidence{if wanted[e.ID]{out=append(out,e.ID)}}
    return out
}
func universalReportFor(w universalWorkspace,f universalFramework) universalReport {
    entry,_:=universalFindFramework(f.ID)
    r:=universalReport{Framework:f.ID,Name:entry.Name,Edition:f.Edition,SourceSHA256:f.SourceSHA256,Scope:w.Scope,LibraryVersion:w.LibraryVersion,CatalogStatus:"NOT_IMPORTED",Notice:"Local readiness record only. Catalog completeness, applicability, mappings and evidence effectiveness are not independently verified. No certification or compliance score."}
    if len(f.Requirements)>0{r.CatalogStatus="USER_IMPORTED_NOT_INDEPENDENTLY_VERIFIED"}
    for _,item:=range f.Requirements{
        s:=item.Review.Status;if s==""{s="NOT_STARTED"}
        r.Imported++;if len(item.Controls)==0{r.Unmapped++}
        if s=="GAP"{r.Gaps++}else if s=="REVIEW_RECORDED"{r.Reviewed++}else{r.Open++}
        r.Findings=append(r.Findings,universalFinding{ID:item.ID,Title:item.Title,Source:item.Source,Status:s,Owner:item.Review.Owner,Note:item.Review.Note,Controls:item.Controls,Evidence:item.Review.Evidence,SuggestedEvidence:universalSuggestedEvidence(w,item)})
    }
    return r
}
func universalReportResponse(w http.ResponseWriter,r *http.Request,ws universalWorkspace) error {
    for _,f:=range ws.Frameworks{if f.ID==r.URL.Query().Get("framework"){
        result:=universalReportFor(ws,f)
        if r.URL.Query().Get("format")=="json"{b,e:=json.MarshalIndent(result,"","  ");if e!=nil{return e};w.Header().Set("Content-Type","application/json");w.Header().Set("Content-Disposition",fmt.Sprintf("attachment; filename=%q",f.ID+"-readiness.json"));_,_=w.Write(b);return nil}
        w.Header().Set("Content-Type","text/html; charset=utf-8");return universalReportHTML.Execute(w,result)
    }}
    return errors.New("framework not selected")
}
