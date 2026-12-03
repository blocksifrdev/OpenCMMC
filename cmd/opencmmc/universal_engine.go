package main

import (
    "bytes"
    "crypto/sha256"
    "encoding/hex"
    "encoding/csv"
    "encoding/json"
    "errors"
    "html/template"
    "io"
    "net/http"
    "net/url"
    "os"
    "path/filepath"
    "strings"
    "time"

    "github.com/blocksifrdev/OpenCMMC/internal/evidencecollect"
)

const universalSchema="opencmmc.universal.v1"
const universalMaxEvidence=64
const universalMaxRequirements=2000
const universalMaxCatalogBytes=512<<10
const universalMaxFile=5<<20

type sharedControl struct {ID, Title, Action, Examples string}
var sharedControls=[]sharedControl{
    {"scope","Know what you protect","List the systems, services, information and people in scope.","Approved scope and inventory"},
    {"ownership","Know who is responsible","Identify accountable owners, roles and escalation routes.","Role matrix and responsibility record"},
    {"risk","Understand your risks","Identify significant risks, review impact and record decisions.","Risk register and treatment plan"},
    {"access","Control who has access","Compare authorized access with actual permissions.","Access review and authentication settings"},
    {"data","Protect important information","Review classification, storage, transfer and retention safeguards.","Data flow and handling policy"},
    {"change","Make safe changes","Review approved configuration and change authorization.","Change records and configuration baseline"},
    {"monitor","Know when something goes wrong","Review monitoring coverage and how unusual events are handled.","Sanitized monitoring and alert review"},
    {"incident","Be ready to respond","Review incident roles, escalation and response exercises.","Response plan and exercise results"},
    {"recovery","Keep operating after disruption","Review recovery priorities, backups and restoration tests.","Recovery plan and test record"},
    {"suppliers","Understand outside dependencies","Review supplier scope, security expectations and ownership.","Supplier inventory and review"},
    {"training","Help people work safely","Review role-specific training and awareness needs.","Training plan and completion record"},
    {"review","Check that safeguards work","Review documented tests, gaps and corrective actions.","Assessment record and improvement log"},
    {"privacy","Handle personal information carefully","Review purposes, retention, rights and approved processing.","Processing inventory and privacy review"},
    {"quality","Improve process quality","Review process owners, acceptance criteria and improvement records.","Process record and quality review"},
    {"ai","Know what AI can affect","Review intended uses, data, oversight and potential impacts.","AI inventory and risk review"},
    {"finance","Protect financial processes","Review authorized financial transactions and reporting controls.","Control walkthrough and approval record"},
    {"safety","Protect people and the environment","Review relevant hazards, safeguards and improvement actions.","Hazard register and authorized inspection"},
}
func sharedByID(id string)(sharedControl,bool){for _,c:=range sharedControls{if c.ID==id{return c,true}};return sharedControl{},false}
var localObligationTypes = []frameworkEntry{
    {ID:"internal-policy", Name:"Organizational policies", Kind:"Local obligations", Value:"Record the policy name, revision and section."},
    {ID:"contract-obligation", Name:"Contractual obligations", Kind:"Local obligations", Value:"Record the contract identifier, revision and clause."},
}

func workspaceCatalog() []frameworkEntry {
    all := make([]frameworkEntry, 0, len(complianceCatalog)+len(localObligationTypes))
    all = append(all, complianceCatalog...)
    return append(all, localObligationTypes...)
}

func frameworkByID(id string)(frameworkEntry,bool){
    for _,f:=range workspaceCatalog(){if f.ID==id{return f,true}}
    return frameworkEntry{},false
}

type universalEvidence struct {
    ID string `json:"id"`
    Topic string `json:"topic"`
    Label string `json:"label"`
    SHA256 string `json:"sha256"`
    CapturedAt string `json:"captured_at"`
    ProviderSnapshot *evidencecollect.Snapshot `json:"provider_snapshot,omitempty"`
}
type universalRequirement struct {
    ID string `json:"id"`
    Framework string `json:"framework"`
    Edition string `json:"edition"`
    Reference string `json:"reference"`
    Title string `json:"title"`
    Topic string `json:"topic"`
    Origin string `json:"origin"`
    CatalogSHA256 string `json:"catalog_sha256,omitempty"`
    CatalogSource string `json:"catalog_source,omitempty"`
    SourceURL string `json:"source_url,omitempty"`
    TopicReview *universalTopicReview `json:"topic_review,omitempty"`
    Decision string `json:"decision"`
    Reviewer string `json:"reviewer,omitempty"`
    Rationale string `json:"rationale,omitempty"`
    ReviewedAt string `json:"reviewed_at,omitempty"`
    Evidence []string `json:"evidence,omitempty"`
}
type universalWorkspace struct {
    Schema string `json:"schema"`
    Frameworks []string `json:"frameworks"`
    Requirements []universalRequirement `json:"requirements"`
    Evidence []universalEvidence `json:"evidence"`
    Impact map[string]string `json:"business_impact,omitempty"`
    Observation *universalObservationBaseline `json:"evidence_observation,omitempty"`
}
func universalID(s string)bool{
    if len(s)!=32{return false}
    b,e:=hex.DecodeString(s);return e==nil && len(b)==16 && s==strings.ToLower(s)
}
func universalNewID()(string,error){v,e:=localUISecret();if e!=nil{return "",e};return v[:32],nil}
func universalText(s string,max int)bool{return strings.TrimSpace(s)!="" && len(s)<=max}
func universalDecision(s string)bool{switch s{case "NOT_REVIEWED","GAP","NEEDS_EVIDENCE","REVIEWED_SUPPORTING","SCOPE_REVIEW":return true};return false}
func validRequirementSource(source string) bool {
    if source == "" { return true }
    u, err := url.Parse(source)
    return err == nil && len(source) <= 2048 && u.Scheme == "https" &&
        u.Hostname() != "" && u.User == nil && u.RawQuery == "" && !u.ForceQuery
}

func validateUniversal(ws universalWorkspace)error{
    if err:=validateUniversalImpact(ws.Impact);err!=nil{return err}
    if err:=validateObservation(ws);err!=nil{return err}
    if ws.Schema!=universalSchema || len(ws.Frameworks)<1 || len(ws.Frameworks)>len(complianceCatalog)+len(localObligationTypes) || len(ws.Requirements)>universalMaxRequirements || len(ws.Evidence)>universalMaxEvidence{return errors.New("unsupported universal workspace or size limit")}
    selected:=map[string]bool{}
    for _,id:=range ws.Frameworks{if _,ok:=frameworkByID(id);!ok || selected[id]{return errors.New("unknown or duplicate framework")};selected[id]=true}
    evidence:=map[string]universalEvidence{}
    for _,e:=range ws.Evidence{
        _,topic:=sharedByID(e.Topic);_,dateErr:=time.Parse(time.RFC3339,e.CapturedAt)
        d,digestErr:=hex.DecodeString(e.SHA256)
        if !universalID(e.ID)||!topic||!universalText(e.Label,120)||digestErr!=nil||len(d)!=32||e.SHA256!=strings.ToLower(e.SHA256)||dateErr!=nil||evidence[e.ID].ID!=""{return errors.New("invalid universal evidence metadata")}
        if err:=validateProviderMetadata(e);err!=nil{return err}
        evidence[e.ID]=e
    }
    ids:=map[string]bool{};refs:=map[string]bool{}
    for _,r:=range ws.Requirements{
        _,topic:=sharedByID(r.Topic);key:=r.Framework+"\x00"+strings.ToLower(r.Edition)+"\x00"+strings.ToLower(r.Reference)
        if !universalID(r.ID)||ids[r.ID]||refs[key]||!selected[r.Framework]||!topic||!universalText(r.Edition,100)||!universalText(r.Reference,120)||!universalText(r.Title,240)||!universalDecision(r.Decision)||len(r.Evidence)>8{return errors.New("invalid or duplicate requirement")}
        if r.Origin!="USER_ENTERED" && r.Origin!="DRAFT_STARTER" && r.Origin!="USER_IMPORTED" && r.Origin!="PUBLISHER_CATALOG"{return errors.New("invalid requirement provenance")}
        if r.Origin=="USER_IMPORTED"{d,e:=hex.DecodeString(r.CatalogSHA256);if e!=nil||len(d)!=32||r.CatalogSHA256!=strings.ToLower(r.CatalogSHA256){return errors.New("invalid imported catalog digest")}}else if r.Origin!="PUBLISHER_CATALOG" && r.CatalogSHA256!=""{return errors.New("unexpected catalog digest")}
        if !validRequirementSource(r.SourceURL) || (r.SourceURL!="" && r.Origin!="USER_ENTERED"){return errors.New("enter a plain HTTPS source link without credentials or query parameters")}
        if err:=validatePublisherCriterion(r);err!=nil{return err}
        ids[r.ID]=true;refs[key]=true
        if r.Decision!="NOT_REVIEWED" {
            if !universalText(r.Reviewer,120)||!universalText(r.Rationale,1000){return errors.New("reviewer role and rationale are required")}
            if _,err:=time.Parse(time.RFC3339,r.ReviewedAt);err!=nil{return errors.New("invalid review timestamp")}
        }else if r.Reviewer!=""||r.Rationale!=""||r.ReviewedAt!=""||len(r.Evidence)>0{return errors.New("unreviewed item cannot have a recorded review")}
        if r.Decision=="REVIEWED_SUPPORTING" && len(r.Evidence)==0{return errors.New("choose supporting evidence before recording this decision")}
        seen:=map[string]bool{}
        for _,id:=range r.Evidence{e,ok:=evidence[id];if !ok||seen[id]||e.Topic!=r.Topic{return errors.New("invalid or unrelated evidence selection")};seen[id]=true}
    }
    return nil
}
func (u *localUI) universalRoot(create bool)(string,error){
    root:=filepath.Join(u.root,"universal-compliance")
    if create {
        if err:=os.Mkdir(root,0700);err!=nil&&!os.IsExist(err){return "",err}
    }
    st,err:=os.Lstat(root);if err!=nil{return "",err}
    if !st.IsDir()||st.Mode()&os.ModeSymlink!=0{return "",errors.New("unsafe universal workspace directory")}
    dir:=filepath.Join(root,"evidence")
    if create{if err=os.Mkdir(dir,0700);err!=nil&&!os.IsExist(err){return "",err}}
    st,err=os.Lstat(dir);if err!=nil{return "",err}
    if !st.IsDir()||st.Mode()&os.ModeSymlink!=0{return "",errors.New("unsafe universal evidence directory")}
    return root,nil
}
func (u *localUI) readUniversal()(universalWorkspace,error){
    var ws universalWorkspace
    rootPath:=filepath.Join(u.root,"universal-compliance")
    if _,err:=os.Lstat(rootPath);err!=nil{return ws,err}
    root,err:=u.universalRoot(false);if err!=nil{return ws,errors.New("existing universal workspace directory needs recovery")}
    if err=uiReadJSON(filepath.Join(root,"workspace.json"),&ws);err!=nil{return ws,err}
    return ws,validateUniversal(ws)
}
func (u *localUI) saveUniversal(ws universalWorkspace)error{
    if err:=validateUniversal(ws);err!=nil{return err}
    root,err:=u.universalRoot(false);if err!=nil{return err}
    raw,err:=json.MarshalIndent(ws,"","  ");if err!=nil{return err}
    if int64(len(raw))+1>universalStateLimit{return errors.New("workspace exceeds readable size limit")}
    return uiWriteJSON(filepath.Join(root,"workspace.json"),ws)
}
func (u *localUI) startUniversal(r *http.Request)error{
    if err:=r.ParseForm();err!=nil{return err}
    wanted:=map[string]bool{}
    for _,id:=range r.Form["framework"]{if _,ok:=frameworkByID(id);!ok{return errors.New("unknown framework")};wanted[id]=true}
    if len(wanted)==0{return errors.New("choose at least one framework")}
    ws,err:=u.readUniversal()
    if os.IsNotExist(err){
        // A missing state file in an existing evidence directory may be
        // recovery, not a new workspace. Never overwrite or discard evidence.
        root,e:=u.universalRoot(true);if e!=nil{return e}
        if _,e:=os.Lstat(filepath.Join(root,"workspace.json"));e==nil || !os.IsNotExist(e){return errors.New("existing workspace must not be overwritten")}
        entries,e:=os.ReadDir(filepath.Join(root,"evidence"));if e!=nil{return e}
        if len(entries)>0{return errors.New("existing evidence needs recovery before creating a workspace")}
        ws=universalWorkspace{Schema:universalSchema}
    }else if err!=nil{return err}
    existing:=map[string]bool{}
    for _,id:=range ws.Frameworks{existing[id]=true}
    for _,f:=range workspaceCatalog(){if wanted[f.ID]&&!existing[f.ID]{ws.Frameworks=append(ws.Frameworks,f.ID);existing[f.ID]=true
        // Only a clearly marked, partial NIST CSF category-level starter set.
        // These are topic associations, not normative subcategory mappings.
        if f.ID=="nist-csf"{
            for _,seed:=range []struct{ref,title,topic string}{
                {"GV.RR","Review accountability and roles","ownership"},
                {"ID.AM","Review asset inventory","scope"},
                {"ID.RA","Review risk assessment","risk"},
                {"PR.AA","Review identity and access","access"},
                {"PR.DS","Review data protection","data"},
                {"DE.CM","Review monitoring","monitor"},
                {"RS.MA","Review incident management","incident"},
                {"RC.RP","Review recovery planning and execution","recovery"},
            }{
                id,e:=universalNewID();if e!=nil{return e}
                ws.Requirements=append(ws.Requirements,universalRequirement{ID:id,Framework:f.ID,Edition:"CSF 2.0 (2024)",Reference:seed.ref,Title:seed.title,Topic:seed.topic,Origin:"DRAFT_STARTER",Decision:"NOT_REVIEWED"})
            }
        }
    }}
    return u.saveUniversal(ws)
}
func (u *localUI) addUniversalRequirement(r *http.Request)error{
    ws,err:=u.readUniversal();if err!=nil{return err}
    id,err:=universalNewID();if err!=nil{return err}
    ws.Requirements=append(ws.Requirements,universalRequirement{ID:id,Framework:r.FormValue("framework"),Edition:strings.TrimSpace(r.FormValue("edition")),Reference:strings.TrimSpace(r.FormValue("reference")),Title:strings.TrimSpace(r.FormValue("title")),SourceURL:strings.TrimSpace(r.FormValue("source_url")),Topic:r.FormValue("topic"),Origin:"USER_ENTERED",Decision:"NOT_REVIEWED"})
    return u.saveUniversal(ws)
}
// Import authorized, customer-supplied criteria atomically. A fingerprint
// establishes byte identity only, not publisher identity, mapping accuracy or completeness.
func (u *localUI) importUniversalCatalog(r *http.Request)error{
    ws,err:=u.readUniversal();if err!=nil{return err}
    if r.FormValue("approved")!="yes"{return errors.New("confirm authorized catalog use")}
    framework:=r.FormValue("framework");edition:=strings.TrimSpace(r.FormValue("edition"))
    if !universalText(edition,100){return errors.New("provide the applicable edition")}
    selected:=false;for _,id:=range ws.Frameworks{if id==framework{selected=true}}
    if !selected{return errors.New("select a workspace framework first")}
    f,_,err:=r.FormFile("catalog");if err!=nil{return err};defer f.Close()
    b,err:=io.ReadAll(io.LimitReader(f,universalMaxCatalogBytes+1));if err!=nil{return err}
    if len(b)==0||len(b)>universalMaxCatalogBytes{return errors.New("catalog exceeds 512 KiB or is empty")}
    digest:=snapshotDigest(b)
    if digest!=strings.TrimSpace(r.FormValue("digest")){return errors.New("catalog fingerprint does not match")}
    reader:=csv.NewReader(strings.NewReader(string(b)));reader.FieldsPerRecord=3
    header,err:=reader.Read();if err!=nil||strings.Join(header,",")!="reference,title,topic"{return errors.New("catalog header must be reference,title,topic")}
    added:=0
    for {
        row,e:=reader.Read();if e==io.EOF{break};if e!=nil{return errors.New("invalid CSV row")}
        if len(ws.Requirements)>=universalMaxRequirements{return errors.New("requirement count limit")}
        id,e:=universalNewID();if e!=nil{return e}
        ws.Requirements=append(ws.Requirements,universalRequirement{ID:id,Framework:framework,Edition:edition,Reference:strings.TrimSpace(row[0]),Title:strings.TrimSpace(row[1]),Topic:strings.TrimSpace(row[2]),Origin:"USER_IMPORTED",CatalogSHA256:digest,Decision:"NOT_REVIEWED"})
        added++
    }
    if added==0{return errors.New("catalog contains no criteria")}
    // validateUniversal checks all duplicate keys and topic IDs. No existing
    // record is modified and no partial batch reaches the filesystem.
    return u.saveUniversal(ws)
}
func (u *localUI) universalEvidenceStatus(e universalEvidence)string{
    root,err:=u.universalRoot(false);if err!=nil{return "MISSING_OR_UNSAFE"}
    b,err:=snapshotReadFile(root,"evidence/evidence-"+e.ID+".bin",universalMaxFile);if err!=nil{return "MISSING_OR_UNSAFE"}
    if snapshotDigest(b)!=e.SHA256{return "DIGEST_MISMATCH"}
    return "INTEGRITY_MATCH"
}
func (u *localUI) attachUniversalEvidence(r *http.Request)error{
    ws,err:=u.readUniversal();if err!=nil{return err}
    if len(ws.Evidence)>=universalMaxEvidence{return errors.New("universal evidence limit reached")}
    if r.FormValue("approved")!="yes"{return errors.New("confirm approved local storage and evidence handling")}
    topic:=r.FormValue("topic");if _,ok:=sharedByID(topic);!ok{return errors.New("unknown shared control")}
    label:=strings.TrimSpace(r.FormValue("label"));if !universalText(label,120){return errors.New("provide a short non-sensitive evidence label")}
    f,_,err:=r.FormFile("file");if err!=nil{return err};defer f.Close()
    return u.storeUniversalEvidence(ws,topic,label,time.Now().UTC().Format(time.RFC3339),f,nil)
}
func (u *localUI) storeUniversalEvidence(ws universalWorkspace,topic,label,captured string,f io.Reader,provider *evidencecollect.Snapshot)error{
    if len(ws.Evidence)>=universalMaxEvidence{return errors.New("universal evidence limit reached")}
    root,err:=u.universalRoot(false);if err!=nil{return err}
    id,err:=universalNewID();if err!=nil{return err}
    path:=filepath.Join(root,"evidence","evidence-"+id+".bin")
    out,err:=os.OpenFile(path,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if err!=nil{return err}
    keep:=false;defer func(){if !keep{_ = os.Remove(path)}}()
    hash:=sha256.New();n,err:=io.Copy(io.MultiWriter(out,hash),io.LimitReader(f,universalMaxFile+1))
    if err==nil && n>universalMaxFile{err=errors.New("evidence exceeds 5 MiB")}
    if err==nil && n==0{err=errors.New("evidence file is empty")}
    if err==nil{err=out.Sync()};if closeErr:=out.Close();err==nil{err=closeErr};if err!=nil{return err}
    ws.Evidence=append(ws.Evidence,universalEvidence{ID:id,Topic:topic,Label:label,SHA256:hex.EncodeToString(hash.Sum(nil)),CapturedAt:captured,ProviderSnapshot:provider})
    if err=u.saveUniversal(ws);err!=nil{return err};keep=true;return nil
}
// Imports only a bounded, canonical provider snapshot. This is a user-approved
// evidence attachment, not proof that a caller actually contacted the provider.
func (u *localUI) importProviderObservation(r *http.Request)error{
    if r.FormValue("approved")!="yes"{return errors.New("confirm authorized source and approved encrypted storage")}
    ws,err:=u.readUniversal();if err!=nil{return err}
    f,_,err:=r.FormFile("snapshot");if err!=nil{return err};defer f.Close()
    raw,err:=io.ReadAll(io.LimitReader(f,evidencecollect.MaxSnapshot+1));if err!=nil{return errors.New("cannot read provider observation")}
    snapshot,err:=evidencecollect.Parse(raw);if err!=nil{return err}
    observed,err:=time.Parse(time.RFC3339,snapshot.RetrievedAt);if err!=nil||observed.After(time.Now().UTC().Add(30*time.Second)){return errors.New("observation retrieval time requires review")}
    canonical,err:=evidencecollect.Marshal(snapshot);if err!=nil{return err}
    digest:=snapshotDigest(canonical)
    for _,existing:=range ws.Evidence{
        if existing.Topic==snapshot.Topic&&existing.SHA256==digest&&existing.ProviderSnapshot!=nil{
            if u.universalEvidenceStatus(existing)!="INTEGRITY_MATCH"{return errors.New("existing matching evidence needs integrity recovery")}
            return nil
        }
    }
    return u.storeUniversalEvidence(ws,snapshot.Topic,"Provider observation: "+snapshot.Provider+" / "+snapshot.Check,observed.UTC().Format(time.RFC3339),bytes.NewReader(canonical),&snapshot)
}

func (u *localUI) reviewUniversal(r *http.Request)error{
    ws,err:=u.readUniversal();if err!=nil{return err}
    for i:=range ws.Requirements{
        item:=&ws.Requirements[i]
        if item.ID!=r.FormValue("requirement") || item.Framework!=r.FormValue("framework"){continue}
        item.Decision=r.FormValue("decision")
        item.Reviewer=strings.TrimSpace(r.FormValue("reviewer"))
        item.Rationale=strings.TrimSpace(r.FormValue("rationale"))
        item.ReviewedAt=time.Now().UTC().Format(time.RFC3339)
        item.Evidence=append([]string(nil),r.Form["evidence"]...)
        if !publisherTopicConfirmed(*item)&&(item.Decision=="REVIEWED_SUPPORTING"||len(item.Evidence)>0){return errors.New("confirm the local topic association before linking evidence")}
        if item.Decision=="NOT_REVIEWED"{return errors.New("choose a review outcome")}
        if err=validateUniversal(ws);err!=nil{return err}
        for _,id:=range item.Evidence{for _,e:=range ws.Evidence{if e.ID==id&&u.universalEvidenceStatus(e)!="INTEGRITY_MATCH"{return errors.New("selected evidence is missing or changed; resolve the integrity issue first")}}}
        if item.Decision=="REVIEWED_SUPPORTING"{
            status:=map[string]string{};for _,e:=range ws.Evidence{status[e.ID]=u.universalEvidenceStatus(e)}
            flags,_:=providerDrift(ws,status)
            if providerReviewStatus(*item,flags)!=""{return errors.New("provider observation has changed or is uncertain; review newer evidence before recording support")}
        }
        return u.saveUniversal(ws)
    }
    return errors.New("unknown requirement")
}
type universalEvidenceView struct{universalEvidence; Status string; Checked bool; ProviderStatus string}
type universalRequirementView struct{universalRequirement; TopicName, CurrentStatus string; Choices []universalEvidenceView}
type universalFrameworkView struct{frameworkEntry; Items, Reviewed, Gaps, NeedsEvidence, Supporting int}
type universalTopicView struct{sharedControl; Items, Reviewed, EvidenceCount, Gaps int; FrameworkNames []string}
type universalPage struct{
    CSRF,Flash,Active,Mode string
    Exists bool
    Frameworks []universalFrameworkView
    Available []frameworkEntry
    Topics []sharedControl
    Shared []universalTopicView
    Graph universalGraph
    Publisher publisherInventory
    Observation universalObservation
    ProviderDrift providerDriftSummary
    Next string
    NextTitle string
    Evidence []universalEvidenceView
    Requirements []universalRequirementView
    Selected universalFrameworkView
    LinkedCount int
    ReusedCount int
}
func (u *localUI) buildUniversalPage(r *http.Request)(universalPage,error){
    p:=universalPage{CSRF:u.secret,Topics:sharedControls,Available:workspaceCatalog(),Mode:"workspace"}
    if r.URL.Path=="/universal/report"{
        p.Mode="report"
        if !r.URL.Query().Has("framework") && r.URL.Query().Get("format")!="json"{p.Mode="consolidated"}
    }
    ws,err:=u.readUniversal();if os.IsNotExist(err){return p,nil};if err!=nil{return p,err};p.Exists=true
    if u.flashToken!="" && r.URL.Query().Get("saved")==u.flashToken{p.Flash=u.flashMessage;u.flashToken="";u.flashMessage=""}
    active:=r.URL.Query().Get("framework");if active==""{active=ws.Frameworks[0]}
    statuses:=map[string]string{}
    for _,e:=range ws.Evidence{statuses[e.ID]=u.universalEvidenceStatus(e);p.Evidence=append(p.Evidence,universalEvidenceView{universalEvidence:e,Status:statuses[e.ID]})}
    drift,summary:=providerDrift(ws,statuses);p.ProviderDrift=summary
    for i:=range p.Evidence{p.Evidence[i].ProviderStatus=drift[p.Evidence[i].ID]}
    p.Graph=buildUniversalGraph(ws,statuses)
    p.Publisher=csfInventory(ws)
    p.Observation=buildEvidenceObservation(ws,statuses,time.Now().UTC(),observationDays(ws))
    links:=map[string]int{}
    for _,item:=range ws.Requirements{for _,id:=range item.Evidence{links[id]++;p.LinkedCount++}}
    for _,n:=range links{if n>1{p.ReusedCount++}}
    for _,id:=range ws.Frameworks{
        f,_:=frameworkByID(id);fv:=universalFrameworkView{frameworkEntry:f}
        for _,item:=range ws.Requirements{if item.Framework!=id{continue};fv.Items++
            current:=item.Decision
            if !publisherTopicConfirmed(item){current="TOPIC_REVIEW_REQUIRED"}
            if v:=providerReviewStatus(item,drift);v!=""{current=v}
            for _,eid:=range item.Evidence{if statuses[eid]!="INTEGRITY_MATCH"{current="EVIDENCE_CHECK_FAILED"}}
            if item.Decision!="NOT_REVIEWED"{fv.Reviewed++}
            if item.Decision=="GAP"{fv.Gaps++}
            switch current{case "REVIEWED_SUPPORTING":fv.Supporting++;case "NEEDS_EVIDENCE","EVIDENCE_CHECK_FAILED",providerChanged,providerUncertain:fv.NeedsEvidence++}
            if id==active{
                topic,_:=sharedByID(item.Topic)
                v:=universalRequirementView{universalRequirement:item,TopicName:topic.Title,CurrentStatus:current}
                for _,e:=range p.Evidence{if e.Topic==item.Topic{for _,eid:=range item.Evidence{if eid==e.ID{e.Checked=true}};v.Choices=append(v.Choices,e)}}
                p.Requirements=append(p.Requirements,v)
            }
        }
        p.Frameworks=append(p.Frameworks,fv)
        if id==active{p.Selected=fv;p.Active=id}
    }
    if p.Active==""{return p,errors.New("framework is not in this workspace")}
    for _,c:=range sharedControls{
        v:=universalTopicView{sharedControl:c};seen:=map[string]bool{}
        for _,item:=range ws.Requirements{if item.Topic!=c.ID{continue};v.Items++;if item.Decision!="NOT_REVIEWED"{v.Reviewed++};if item.Decision=="GAP"{v.Gaps++};if !seen[item.Framework]{f,_:=frameworkByID(item.Framework);v.FrameworkNames=append(v.FrameworkNames,f.Name);seen[item.Framework]=true}}
        for _,e:=range p.Evidence{if e.Topic==c.ID&&e.Status=="INTEGRITY_MATCH"{v.EvidenceCount++}}
        p.Shared=append(p.Shared,v)
    }
    for _,r:=range p.Requirements{if r.CurrentStatus!="REVIEWED_SUPPORTING"{p.Next=r.ID;p.NextTitle=r.Title;break}}
    return p,nil
}
func (u *localUI) universalHandler(w http.ResponseWriter,r *http.Request)error{
    if r.Method==http.MethodGet {
        if r.URL.Path=="/universal/graph"{return u.exportUniversalGraph(w)}
        if r.URL.Path=="/universal/observation"{return u.exportEvidenceObservation(w)}
        if r.URL.Path=="/universal/catalog-template"{w.Header().Set("Content-Type","text/csv; charset=utf-8");w.Header().Set("Content-Disposition",`attachment; filename="requirement-template.csv"`);_,_=io.WriteString(w,"reference,title,topic\n");return nil}
        p,err:=u.buildUniversalPage(r);if err!=nil{return err}
        w.Header().Set("Cache-Control","no-store")
        if r.URL.Path=="/universal/report" && r.URL.Query().Get("format")=="json"{
            if r.URL.Query().Get("scope")=="all" {
                if !p.Exists{return errors.New("create a workspace first")}
                return universalWriteJSON(w,"consolidated-readiness.json",struct{
                    Schema string
                    GeneratedAt string
                    Coverage string
                    Obligations []universalFrameworkView
                }{"opencmmc.universal.consolidated.v1",time.Now().UTC().Format(time.RFC3339),"UNKNOWN",p.Frameworks})
            }
            if !p.Exists{return errors.New("create a workspace first")}
            type finding struct {
                Requirement universalRequirement `json:"requirement"`
                CurrentStatus string `json:"current_status"`
                Evidence []universalEvidenceView `json:"linked_evidence"`
            }
            report:=struct{
                Schema,Framework,Name,GeneratedAt,Coverage,Notice string
                Items,Reviewed,Gaps,NeedsEvidence,Supporting int
                Findings []finding
                Publisher *publisherInventory `json:"publisher_inventory,omitempty"`
            }{Schema:"opencmmc.universal.report.v1",Framework:p.Active,Name:p.Selected.Name,GeneratedAt:time.Now().UTC().Format(time.RFC3339),Coverage:"UNKNOWN",Notice:"Recorded reviews only. Catalog completeness, applicability, mapping accuracy and effectiveness are not independently established. Not certification or a compliance score.",Items:p.Selected.Items,Reviewed:p.Selected.Reviewed,Gaps:p.Selected.Gaps,NeedsEvidence:p.Selected.NeedsEvidence,Supporting:p.Selected.Supporting,Findings:[]finding{}}
            if p.Active=="nist-csf"{report.Publisher=&p.Publisher}
            for _,item:=range p.Requirements{f:=finding{Requirement:item.universalRequirement,CurrentStatus:item.CurrentStatus};for _,e:=range item.Choices{if e.Checked{f.Evidence=append(f.Evidence,e)}};report.Findings=append(report.Findings,f)}
            b,err:=json.MarshalIndent(report,"","  ");if err!=nil{return err}
            w.Header().Set("Content-Type","application/json; charset=utf-8")
            w.Header().Set("Content-Disposition",`attachment; filename="framework-readiness.json"`)
            _,_=w.Write(b);return nil
        }
        w.Header().Set("Content-Type","text/html; charset=utf-8")
        return universalHTML.Execute(w,p)
    }
    var err error;message:=""
    switch r.URL.Path{
    case "/universal/start":err=u.startUniversal(r);message="Your selected frameworks are ready."
    case "/universal/requirement":err=u.addUniversalRequirement(r);message="Your requirement was saved."
    case "/universal/publisher-csf":err=u.importPublisherCSF(r);message="Publisher inventory loaded. Review local topic suggestions before linking evidence."
    case "/universal/topic-review":err=u.reviewPublisherTopic(r);message="Local topic association review saved."
    case "/universal/import":err=u.importUniversalCatalog(r);message="Your catalog was imported. Review each criterion before relying on it."
    case "/universal/impact":err=u.setUniversalImpact(r);message="Your business impact preference was saved."
    case "/universal/execution-request":return u.universalExecutionDraft(w,r)
    case "/universal/backup":return u.downloadUniversalBackup(w,r)
    case "/universal/observation":err=u.recordObservation(r);message="Local evidence observation recorded."
    case "/universal/restore":err=u.restoreUniversalUpload(r);message="Your universal workspace was restored."
    case "/universal/provider-import":err=u.importProviderObservation(r);message="Provider observation available in your evidence library."
    case "/universal/evidence":err=u.attachUniversalEvidence(r);message="Your evidence was saved locally and is available for reuse."
    case "/universal/review":err=u.reviewUniversal(r);message="Your framework-specific review was saved."
    default:return errors.New("unknown universal action")
    }
    if err!=nil{return err}
    q:=url.Values{}
    if id:=r.FormValue("framework");id!="" && r.URL.Path!="/universal/start"{q.Set("framework",id)}
    if token,e:=localUISecret();e==nil{u.flashToken=token;u.flashMessage=message;q.Set("saved",token)}
    http.Redirect(w,r,"/universal?"+q.Encode(),http.StatusSeeOther)
    return nil
}

var universalHTML=template.Must(template.New("universal").Parse(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>OpenCMMC | Your compliance workspace</title><style>
*{box-sizing:border-box}body{margin:0;background:#f6f3eb;color:#20211e;font:16px/1.55 system-ui,sans-serif}header{background:#111210;color:#f6f3eb;padding:24px}header a{color:inherit}main,header div{max-width:1060px;margin:auto}main{padding:20px 16px 60px}section,article{background:white;border:1px solid #d8d1c4;border-radius:12px;padding:20px;margin:16px 0}h1,h2,h3{line-height:1.2}h1{font-size:clamp(1.8rem,5vw,2.5rem)}a{color:#254d78}button,.btn{background:#20211e;color:white;border:0;border-radius:7px;padding:12px 18px;min-height:44px;font:inherit;font-weight:650;cursor:pointer;display:inline-block;text-decoration:none}label{display:block;margin:10px 0}input:not([type=checkbox]),textarea,select{display:block;width:100%;max-width:620px;font:inherit;padding:10px;border:1px solid #a8a8a0;border-radius:6px}textarea{min-height:90px}a:focus-visible,input:focus-visible,select:focus-visible,textarea:focus-visible,button:focus-visible{outline:3px solid #966b2e;outline-offset:3px}.muted,small{color:#52544d}.tag{font-size:.85rem;font-weight:650;color:#5e5138}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(210px,1fr));gap:10px}.grid a{padding:12px;border:1px solid #ded7cb;border-radius:8px;background:white;display:block}summary{cursor:pointer}.notice{background:#fff;border:1px solid #c4b18c;padding:16px;border-radius:9px}.wrap{overflow-wrap:anywhere}@media print{header,nav,form,.no-print{display:none}body,main,section,article{background:white;padding:0;border:0}article{break-inside:avoid}}
` + openCMMCTheme + `</style></head><body>` + openCMMCBrandHeader + `<main>
{{if .Flash}}<p role="status" class="notice">{{.Flash}}</p>{{end}}
{{if not .Exists}}<h1>Let's organize your compliance work.</h1><p>Choose a framework, organizational policy or contract to review. <a href="/compliance">Help me decide</a>.</p>{{else if eq .Mode "consolidated"}}
<h1>Consolidated readiness</h1><p>Recorded reviews across your obligations. Coverage and effectiveness require independent review.</p>
<p class="no-print"><a href="/universal/report?scope=all&amp;format=json">Download consolidated findings</a> · <a href="/universal#graph">Open action plan</a></p>
{{range .Frameworks}}<section><h2><a href="/universal/report?framework={{.ID}}">{{.Name}}</a></h2><p>{{.Reviewed}} of {{.Items}} recorded items reviewed · {{.Gaps}} gaps · {{.NeedsEvidence}} evidence issues or needs · {{.Supporting}} supporting-evidence reviews</p></section>{{end}}
{{else if eq .Mode "report"}}
<p class="tag">FRAMEWORK-SPECIFIC READINESS RECORD</p><h1>{{.Selected.Name}}</h1><p>{{.Selected.Kind}} · User-entered, user-imported and draft starter criteria only.</p>
<section><h2>Your recorded progress</h2><p>{{.Selected.Reviewed}} of {{.Selected.Items}} recorded items reviewed. {{.Selected.Gaps}} reported gaps · {{.Selected.NeedsEvidence}} evidence issues or needs · {{.Selected.Supporting}} supporting-evidence reviews.</p><p><strong>Coverage is unknown.</strong> This is not a score or complete assessment. No automatic compliance determination, certification, attestation or legal applicability decision is made.</p></section>
{{range .Requirements}}<article><h2>{{.Title}}</h2><p>{{.Edition}} · {{.Reference}} · {{.Origin}}{{if .SourceURL}} · <a href="{{.SourceURL}}" target="_blank" rel="noopener noreferrer">Requirement source</a>{{end}}</p>{{if .CatalogSHA256}}<p class="wrap">{{if eq .Origin "PUBLISHER_CATALOG"}}Pinned inventory projection SHA-256{{else}}Imported CSV SHA-256{{end}}: {{.CatalogSHA256}}</p>{{end}}{{if .CatalogSource}}<p><a href="{{.CatalogSource}}" rel="noopener noreferrer" target="_blank">Pinned publisher source</a> · Topic review: {{if .TopicReview}}{{.TopicReview.Decision}} · {{.TopicReview.Role}} · {{.TopicReview.At}} · {{.TopicReview.Rationale}}{{else}}PENDING{{end}} (local association only).</p>{{end}}<p>Shared topic: {{.TopicName}} · Recorded decision: {{.Decision}} · Evidence-aware status: {{.CurrentStatus}}</p>{{if .Reviewer}}<p>Reviewer role: {{.Reviewer}} · {{.ReviewedAt}}</p><p>Rationale: {{.Rationale}}</p>{{end}}{{range .Choices}}{{if .Checked}}<p>Selected evidence: {{.Label}} · {{.Status}} · {{.CapturedAt}}<br><small class="wrap">SHA-256: {{.SHA256}}</small></p>{{end}}{{end}}</article>{{else}}<p>No criteria recorded. Add the applicable source-linked requirements before relying on this record.</p>{{end}}
<p>{{if .Selected.Source}}<a href="{{.Selected.Source}}" rel="noopener noreferrer" target="_blank">Official publisher</a>. {{end}}Confirm applicable edition, scope and independent review. Matching bytes do not establish effectiveness, relevance or authenticity. Print to approved storage only; review sensitive information before sharing.</p><p class="no-print"><a href="/universal?framework={{.Active}}">Return to workspace</a></p>
{{else}}
<h1>Your compliance work, together.</h1><p>{{len .Frameworks}} frameworks selected · {{len .Evidence}} local evidence files · {{.LinkedCount}} recorded evidence relationships · {{.ReusedCount}} evidence files reused across reviews.</p>
<p class="notice"><strong>Readiness planning and user-recorded reviews.</strong> You supply or verify applicable requirements. Shared topics are not authoritative crosswalks; each framework decision is recorded separately. </p>
<section><h2>What should I do next?</h2><p><a href="#graph">Open consolidated action plan</a> · <a href="/universal/report">Consolidated readiness report</a> · <a href="#choose-obligations">Add obligations</a></p>{{if .Next}}<p><a href="#review-{{.Next}}">{{.NextTitle}}</a></p><p>Review this item, select relevant evidence and record what remains uncertain.</p>{{else if .Requirements}}<p>All recorded items have supporting-evidence reviews. Check applicability, missing criteria and independent effectiveness before drawing conclusions.</p>{{else}}<p>Add an authorized catalog or a first source-linked criterion below.</p>{{end}}<p><a href="#shared">See common work across frameworks</a> · <a href="#library">Add or reuse evidence</a></p></section><div class="grid">{{range .Frameworks}}<a href="/universal?framework={{.ID}}"><strong>{{.Name}}</strong><br><small>{{.Reviewed}} / {{.Items}} recorded items reviewed</small></a>{{end}}</div>
<section><h2>You're working on {{.Selected.Name}}</h2><p>{{.Selected.Value}}</p><p>{{if .Selected.Source}}<a href="{{.Selected.Source}}" target="_blank" rel="noopener noreferrer">Official publisher</a> · {{end}}<a href="/universal/report?framework={{.Active}}">Read and print this framework's report</a> · <a href="/universal/report?framework={{.Active}}&amp;format=json">Download framework findings</a></p>
{{if not .Requirements}}<p><strong>Your next step:</strong> add the first applicable requirement from the authorized edition. You do not need to enter proprietary text, just a reference and your own short description.</p>{{end}}
{{if eq .Active "nist-csf"}}<section><h3>Publisher inventory</h3><p>{{.Publisher.LoadedSubcategories}} / {{.Publisher.ActiveSubcategories}} active NIST CSF 2.0 subcategories loaded. {{.Publisher.TopicConfirmed}} local topic reviews confirmed; {{.Publisher.TopicChallenged}} challenged. <a href="{{.Publisher.Source}}" target="_blank" rel="noopener noreferrer">Pinned publisher OSCAL source</a> · {{.Publisher.Version}}.</p><p>Topic suggestions require local review before linking evidence. No independent mapping assurance or compliance score.</p><form method="post" action="/universal/publisher-csf"><input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="framework" value="nist-csf"><label><input type="checkbox" name="approved" value="yes" required> Load the publisher inventory; preserve existing work.</label><button>Load NIST CSF 2.0 inventory</button></form></section>{{end}}<details><summary>Import an authorized requirement catalog</summary><p><a href="/universal/catalog-template">Download a blank CSV template</a>. Use a CSV with exactly three columns: <code>reference,title,topic</code>. Enter your own authorized short descriptions and a shared topic ID. Do not include secrets or proprietary text without permission. Blank or duplicate references and unknown topics are rejected without saving the batch.</p><p><a href="#shared">Find the shared topic IDs</a>. The fingerprint verifies the CSV bytes, not publisher authenticity or completeness.</p><form method="post" action="/universal/import" enctype="multipart/form-data"><input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="framework" value="{{.Active}}"><label>Edition or rule version<input name="edition" required maxlength="100"></label><label>Expected SHA-256 fingerprint (from an independently checked copy)<input name="digest" required maxlength="64" pattern="[a-f0-9]{64}"></label><label>Authorized CSV file<input type="file" name="catalog" accept=".csv,text/csv" required></label><label><input type="checkbox" name="approved" value="yes" required> I am authorized to use this catalog and have checked its source.</label><button>Import my criteria</button></form></details><details {{if not .Requirements}}open{{end}}><summary>Add a source-linked requirement</summary><form method="post" action="/universal/requirement"><input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="framework" value="{{.Active}}"><label>Edition or document name and revision<input name="edition" required maxlength="100" placeholder="Example: Access policy, rev. 3"></label><label>Requirement identifier or clause<input name="reference" required maxlength="120" placeholder="Example: applicable clause ID"></label><label>Source link (optional HTTPS URL without query parameters)<input type="url" name="source_url" maxlength="2048"></label><label>In your own words, what needs review?<input name="title" required maxlength="240"></label><label>Which shared topic does it relate to?<select name="topic" required><option value="">Choose a topic</option>{{range .Topics}}<option value="{{.ID}}">{{.Title}}</option>{{end}}</select></label><button>Save requirement</button></form></details></section>
{{range .Requirements}}<article id="review-{{.ID}}"><h3>{{.Title}}</h3><p class="tag">{{.Edition}} · {{.Reference}} · {{.Origin}}{{if .SourceURL}} · <a href="{{.SourceURL}}" target="_blank" rel="noopener noreferrer">Requirement source</a>{{end}}</p>{{if eq .Origin "PUBLISHER_CATALOG"}}<details><summary>Review local topic association {{if .TopicReview}}({{.TopicReview.Decision}}){{else}}(required before linking evidence){{end}}</summary><p>Publisher text is pinned; the topic is a local suggestion, not a NIST mapping. Confirm or challenge it with rationale. This does not verify equivalence or independence.</p><form method="post" action="/universal/topic-review"><input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="framework" value="{{$.Active}}"><input type="hidden" name="requirement" value="{{.ID}}"><label>Topic<select name="topic" required>{{$topic := .Topic}}{{range $.Topics}}<option value="{{.ID}}" {{if eq .ID $topic}}selected{{end}}>{{.Title}}</option>{{end}}</select></label><label>Decision<select name="topic_decision" required><option value="CONFIRMED">Confirm local association</option><option value="CHALLENGED">Challenge local association</option></select></label><label>Reviewer role<input name="role" required maxlength="120" value="{{if .TopicReview}}{{.TopicReview.Role}}{{end}}"></label><label>Rationale<textarea name="rationale" required maxlength="1000">{{if .TopicReview}}{{.TopicReview.Rationale}}{{end}}</textarea></label><label><input type="checkbox" name="approved" value="yes" required> Record this local review; independent assurance is not established.</label><button>Save topic review</button></form></details>{{end}}<p>Shared topic: {{.TopicName}} · Recorded decision: {{.Decision}} · Current status: <strong>{{.CurrentStatus}}</strong></p><details><summary>Record or update your review</summary><form method="post" action="/universal/review"><input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="framework" value="{{$.Active}}"><input type="hidden" name="requirement" value="{{.ID}}"><label>What did your review find?<select name="decision" required><option value="">Choose an outcome</option><option value="NEEDS_EVIDENCE" {{if eq .Decision "NEEDS_EVIDENCE"}}selected{{end}}>More evidence needed</option><option value="GAP" {{if eq .Decision "GAP"}}selected{{end}}>A gap needs attention</option><option value="REVIEWED_SUPPORTING" {{if eq .Decision "REVIEWED_SUPPORTING"}}selected{{end}}>Reviewer found supporting evidence</option><option value="SCOPE_REVIEW" {{if eq .Decision "SCOPE_REVIEW"}}selected{{end}}>Scope requires review</option></select></label><label>Reviewer role (avoid personal details)<input name="reviewer" value="{{.Reviewer}}" maxlength="120" required></label><label>What did you check, and what remains uncertain?<textarea name="rationale" maxlength="1000" required>{{.Rationale}}</textarea></label><fieldset><legend>Choose evidence relevant to this specific requirement</legend>{{range .Choices}}<label><input type="checkbox" name="evidence" value="{{.ID}}" {{if .Checked}}checked{{end}} {{if ne .Status "INTEGRITY_MATCH"}}disabled{{end}}> {{.Label}} · {{.Status}}</label>{{else}}<p>No shared evidence for this topic yet. Add a file in the library below.</p>{{end}}</fieldset><p class="muted">This review does not automatically change any other framework. Supporting evidence is not a verified compliance result.</p><button>Save this review</button></form></details></article>{{end}}
<section id="observation"><h2>Evidence health</h2><p><strong>Provider observations:</strong> {{.ProviderDrift.ChangedEvidence}} changed · {{.ProviderDrift.UncertainEvidence}} uncertain · {{.ProviderDrift.AffectedReviews}} affected reviews across {{.ProviderDrift.AffectedFrameworks}} frameworks.</p><p class="muted">{{.ProviderDrift.Notice}}</p><p>{{.Observation.Files}} files checked · {{.Observation.IntegrityIssues}} integrity issues · {{.Observation.ReviewDue}} due for review · {{.Observation.ClockIssues}} clock issues.</p><p>{{.Observation.AffectedReviews}} linked reviews across {{.Observation.AffectedFrameworks}} frameworks need attention. {{.Observation.Changed}} statuses changed; {{.Observation.Unobserved}} not previously observed.</p><p>{{if .Observation.PreviousAt}}Last saved observation: {{.Observation.PreviousAt}}.{{else}}No observation saved yet.{{end}} <a href="/universal/observation">Download current observation</a>.</p><details><summary>See evidence checks</summary>{{range .Observation.Items}}<p>{{.Topic}} · {{.Integrity}} · {{.Freshness}} · {{.Change}} · {{.LinkedReviews}} linked reviews / {{.Frameworks}} frameworks. <small class="wrap">{{.ID}}</small></p>{{else}}<p>No evidence attached.</p>{{end}}</details><form method="post" action="/universal/observation"><input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="framework" value="{{.Active}}"><label>Review captured files after days<input type="number" name="review_days" min="1" max="3650" value="{{.Observation.ReviewDays}}" required></label><label><input type="checkbox" name="approved" value="yes" required> Record this local observation and review window.</label><button>Save observation</button></form><p class="muted">Checks run when you view this workspace or invoke the offline monitor. No external system access, background service, or change to recorded reviews.</p></section><section id="library"><h2>One shared evidence library</h2><p>Attach an approved file once. When reviewing another requirement linked to the same topic, select the relevant existing file rather than uploading it again.</p>{{range .Evidence}}<p><strong>{{.Label}}</strong> · {{.Topic}} · {{.Status}}<br><small>{{.CapturedAt}}</small></p>{{else}}<p>Nothing attached yet. Start with a made-up practice file.</p>{{end}}
<details><summary>Import a provider observation</summary><p>Use the authorized read-only collector outside this browser. Import its original JSON after reviewing source and scope. No credentials, network call, or automatic compliance decision here.</p><form method="post" action="/universal/provider-import" enctype="multipart/form-data"><input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="framework" value="{{.Active}}"><label>Collector JSON<input type="file" name="snapshot" accept=".json,application/json" required></label><label><input type="checkbox" name="approved" value="yes" required> I reviewed the source and scope and authorize local encrypted storage.</label><button>Import observation</button></form></details><details><summary>Add approved local evidence</summary><form method="post" action="/universal/evidence" enctype="multipart/form-data"><input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="framework" value="{{.Active}}"><label>Short non-sensitive label<input name="label" required maxlength="120" placeholder="Example: Practice access review"></label><label>Shared topic<select name="topic" required><option value="">Choose a topic</option>{{range .Topics}}<option value="{{.ID}}">{{.Title}}</option>{{end}}</select></label><label>File (up to 5 MiB)<input type="file" name="file" required></label><label><input type="checkbox" name="approved" value="yes" required> I have approved the file and local encrypted storage. I will not enter unapproved sensitive or controlled information.</label><button>Attach once, reuse when relevant</button></form></details></section>
<section id="graph"><h2>Consolidated action plan</h2><p><strong>{{.Graph.SharedTopics}}</strong> topics span multiple selected frameworks with recorded criteria. <strong>{{.Graph.CrossFrameworkFiles}}</strong> integrity-matching files are linked across frameworks. <strong>{{.Graph.ExtraMatchingLinks}}</strong> additional recorded links use files already stored in your library.</p><p>These are observed relationships, not verified control equivalence or hours saved. The queue orders evidence-integrity issues first, then reported gaps, unresolved scope or evidence, and unreviewed criteria. Your business impact preference breaks ties before shared reach.</p><p><a href="/universal/graph">Download your local control graph</a> (may contain sensitive criterion titles; keep private).</p>{{range .Graph.Topics}}<article><h3>{{.Title}}</h3><p><strong>{{.Priority}}</strong> · {{.Impact}} business impact · {{len .Frameworks}} frameworks · {{.Pending}} recorded items needing attention</p><p>{{.NextAction}}</p><p>{{.RecordedGaps}} recorded gaps · {{.IntegrityIssues}} integrity issues · {{.ProviderReviewNeeded}} provider reviews · {{.MatchingFiles}} integrity-matching files</p><form method="post" action="/universal/impact"><input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="framework" value="{{$.Active}}"><input type="hidden" name="topic" value="{{.ID}}"><label>How important is this to your business?<select name="impact"><option value="NOT_RATED" {{if eq .Impact "NOT_RATED"}}selected{{end}}>Not rated</option><option value="LOW" {{if eq .Impact "LOW"}}selected{{end}}>Low</option><option value="MEDIUM" {{if eq .Impact "MEDIUM"}}selected{{end}}>Medium</option><option value="HIGH" {{if eq .Impact "HIGH"}}selected{{end}}>High</option></select></label><button>Save priority preference</button></form><details><summary>See framework relationships</summary>{{range .Items}}<p><a href="/universal?framework={{.Framework}}#review-{{.ID}}">{{.FrameworkName}} · {{.Reference}} · {{.Title}}</a><br><small>{{.Decision}} / {{.CurrentStatus}} · user-recorded topic association</small></p>{{end}}</details>{{if .Pending}}<details><summary>Practice this skill</summary><p>{{.Learning.Exercise}}</p><p>Produce: {{.Learning.Output}} Practice with invented data only.</p><p>Optional Academy study: <a href="https://academy.blocksifr.com/modules/{{.Learning.Module}}" target="_blank" rel="noopener noreferrer">Related lesson</a> · <a href="https://academy.blocksifr.com/labs/{{.Learning.Lab}}" target="_blank" rel="noopener noreferrer">Related lab</a> · <a href="https://academy.blocksifr.com/login" target="_blank" rel="noopener noreferrer">Academy sign-in</a>.</p><p>Separate sign-in may be needed. These are related execution-governance learning resources, not complete framework training or automatic certification. No assessment information is included in these links.</p></details><details><summary>Optional: ask for help implementing a change</summary><p>Download a private, minimal request draft for BlockSiFr Control. No data is sent, no quote or charge is created, and no execution is authorized. Review the draft before sharing. It includes topic, framework IDs and aggregate counts only, not evidence or review text.</p><form method="post" action="/universal/execution-request"><input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="topic" value="{{.ID}}"><label><input type="checkbox" name="consent" value="yes" required> Create a local request draft only.</label><button>Download optional implementation request</button></form></details>{{end}}</article>{{else}}<p>Add your first criterion or evidence file to see useful relationships.</p>{{end}}</section><section id="shared"><h2>Do common work once</h2><p>These are suggested shared topics, not verified equivalence. The counts come from your own recorded criteria and files, not from a compliance score.</p>{{range .Shared}}<details><summary>{{.Title}} · {{.Items}} recorded criteria · {{.EvidenceCount}} integrity-matching files</summary><p>Topic ID: <code>{{.ID}}</code></p><p>{{.Action}}</p><p>Evidence ideas: {{.Examples}}</p><p>{{.Reviewed}} recorded reviews · {{.Gaps}} gaps</p><p>Frameworks with recorded criteria in this topic: {{range .FrameworkNames}}{{.}}; {{else}}None yet{{end}}</p></details>{{end}}</section>
<section><h2>Keep your work safe</h2><p>Back up universal records and all attached evidence separately from CMMC. The ZIP is not encrypted. Save only on approved encrypted storage. Browser export supports up to 63 MiB of workspace data; use the offline CLI for larger archives.</p><form method="post" action="/universal/backup"><input type="hidden" name="csrf" value="{{.CSRF}}"><label><input type="checkbox" name="approved" value="yes" required> I have approved encrypted backup storage.</label><button>Download universal backup</button></form></section>
{{end}}
{{if eq .Mode "workspace"}}{{if not .Exists}}<section><h2>Restore a previous universal workspace</h2><p>Restore a verified ZIP into an empty universal workspace. Never overwrite existing work. Browser upload: up to 12 MiB compressed, 64 MiB expanded. Larger archives require offline CLI recovery.</p><form method="post" action="/universal/restore" enctype="multipart/form-data"><input type="hidden" name="csrf" value="{{.CSRF}}"><label>Backup ZIP<input type="file" name="archive" accept=".zip" required></label><label><input type="checkbox" name="approved" value="yes" required> I authorize this restore into approved encrypted storage.</label><button>Restore my workspace</button></form></section>{{end}}<section id="choose-obligations"><h2>{{if .Exists}}Add obligations{{else}}Choose obligations to review{{end}}</h2><form method="post" action="/universal/start"><input type="hidden" name="csrf" value="{{.CSRF}}">{{range .Available}}<label><input type="checkbox" name="framework" value="{{.ID}}"> {{.Name}}</label>{{end}}<button>Save my framework choices</button></form><p class="muted">Adding frameworks preserves existing work.</p></section>{{end}}
<footer><small>Local readiness records only. No automatic legal determination, verified control equivalence, authoritative catalog completeness or certification. No account, cloud upload or telemetry required.</small></footer></main></body></html>`))

