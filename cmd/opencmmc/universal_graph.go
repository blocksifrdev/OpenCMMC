package main

import (
    "encoding/json"
    "errors"
    "net/http"
    "sort"
    "strings"
    "time"
)

// Relationships are user-recorded planning associations, not an authoritative
// crosswalk. The graph never writes a review or infers a compliance result.
type universalGraphItem struct {
    ID, Framework, FrameworkName, Reference, Title, Decision, CurrentStatus string
}
type universalGraphTopic struct {
    ID, Title, Action, Impact, Priority, NextAction string
    Frameworks []string
    Learning universalLearningPath `json:"-"`
    Items []universalGraphItem
    RecordedGaps, IntegrityIssues, EvidenceNeeded, ScopeReview, NotReviewed, TopicReviewNeeded, ProviderReviewNeeded int
    Supporting, MatchingFiles, Pending int
}
type universalGraph struct {
    Schema, Notice string
    Topics []universalGraphTopic
    Criteria, ActiveTopics, SharedTopics, EvidenceFiles, MatchingFiles int
    RecordedLinks, MatchingLinks, ReusedFiles, ExtraMatchingLinks, CrossFrameworkFiles int
}
func universalImpactRank(s string)int{
    switch s{case "HIGH":return 3;case "MEDIUM":return 2;case "LOW":return 1};return 0
}
func universalTopicPriority(t universalGraphTopic)int{
    if t.IntegrityIssues>0{return 4}
    if t.RecordedGaps>0{return 3}
    if t.ScopeReview>0||t.EvidenceNeeded>0||t.TopicReviewNeeded>0||t.ProviderReviewNeeded>0{return 2}
    if t.NotReviewed>0{return 1}
    return 0
}
func buildUniversalGraph(ws universalWorkspace,status map[string]string)universalGraph{
    g:=universalGraph{Schema:"opencmmc.universal.graph.v1",Notice:"User-recorded topic associations and selected evidence links, not verified crosswalks, risk scores, measured time savings or compliance determinations.",Criteria:len(ws.Requirements),EvidenceFiles:len(ws.Evidence)}
    drift,_:=providerDrift(ws,status)
    links:=map[string]int{}
    frameworksByEvidence:=map[string]map[string]bool{}
    byTopic:=map[string][]universalRequirement{}
    for _,r:=range ws.Requirements{
        byTopic[r.Topic]=append(byTopic[r.Topic],r)
        for _,id:=range r.Evidence{
            g.RecordedLinks++
            if status[id]!="INTEGRITY_MATCH"{continue}
            g.MatchingLinks++;links[id]++
            if frameworksByEvidence[id]==nil{frameworksByEvidence[id]=map[string]bool{}}
            frameworksByEvidence[id][r.Framework]=true
        }
    }
    for _,e:=range ws.Evidence{
        if status[e.ID]=="INTEGRITY_MATCH"{g.MatchingFiles++}
        if links[e.ID]>1{g.ReusedFiles++;g.ExtraMatchingLinks+=links[e.ID]-1}
        if len(frameworksByEvidence[e.ID])>1{g.CrossFrameworkFiles++}
    }
    for _,control:=range sharedControls{
        t:=universalGraphTopic{ID:control.ID,Title:control.Title,Action:control.Action,Impact:ws.Impact[control.ID],Learning:learningForTopic(control.ID)}
        if t.Impact==""{t.Impact="NOT_RATED"}
        seen:=map[string]bool{}
        for _,r:=range byTopic[control.ID]{
            f,_:=frameworkByID(r.Framework)
            if !seen[r.Framework]{seen[r.Framework]=true;t.Frameworks=append(t.Frameworks,f.Name)}
            current:=r.Decision
            if !publisherTopicConfirmed(r){current="TOPIC_REVIEW_REQUIRED";t.TopicReviewNeeded++}
            if v:=providerReviewStatus(r,drift);v!=""{current=v;t.ProviderReviewNeeded++}
            for _,id:=range r.Evidence{if status[id]!="INTEGRITY_MATCH"{current="EVIDENCE_CHECK_FAILED";break}}
            if r.Decision=="GAP"{t.RecordedGaps++}
            if current=="EVIDENCE_CHECK_FAILED"{t.IntegrityIssues++}
            switch r.Decision{case "NEEDS_EVIDENCE":t.EvidenceNeeded++;case "SCOPE_REVIEW":t.ScopeReview++;case "NOT_REVIEWED":t.NotReviewed++}
            if current=="REVIEWED_SUPPORTING"{t.Supporting++}else{t.Pending++}
            t.Items=append(t.Items,universalGraphItem{ID:r.ID,Framework:r.Framework,FrameworkName:f.Name,Reference:r.Reference,Title:r.Title,Decision:r.Decision,CurrentStatus:current})
        }
        for _,e:=range ws.Evidence{if e.Topic==control.ID&&status[e.ID]=="INTEGRITY_MATCH"{t.MatchingFiles++}}
        if len(t.Items)==0 && t.MatchingFiles==0{continue}
        if len(t.Items)>0{g.ActiveTopics++}
        if len(t.Frameworks)>1{g.SharedTopics++}
        switch universalTopicPriority(t){
        case 4:t.Priority="Check evidence first";t.NextAction="Investigate the missing or changed evidence; preserve the recorded review and reassess its relevance."
        case 3:t.Priority="Address recorded gaps";t.NextAction=control.Action
        case 2:t.Priority="Resolve uncertainty";t.NextAction="Confirm scope and local topic associations, investigate provider changes or uncertainty, collect relevant evidence, then review each criterion separately."
        case 1:t.Priority="Start reviewing";t.NextAction=control.Action
        default:t.Priority="Monitor and reassess";t.NextAction="Confirm applicability, completeness and independent effectiveness before drawing conclusions."
        }
        g.Topics=append(g.Topics,t)
    }
    sort.SliceStable(g.Topics,func(i,j int)bool{
        a,b:=g.Topics[i],g.Topics[j]
        if universalTopicPriority(a)!=universalTopicPriority(b){return universalTopicPriority(a)>universalTopicPriority(b)}
        if universalImpactRank(a.Impact)!=universalImpactRank(b.Impact){return universalImpactRank(a.Impact)>universalImpactRank(b.Impact)}
        if len(a.Frameworks)!=len(b.Frameworks){return len(a.Frameworks)>len(b.Frameworks)}
        if a.Pending!=b.Pending{return a.Pending>b.Pending}
        return a.ID<b.ID
    })
    return g
}
func (u *localUI) setUniversalImpact(r *http.Request)error{
    ws,err:=u.readUniversal();if err!=nil{return err}
    id:=r.FormValue("topic");if _,ok:=sharedByID(id);!ok{return errors.New("unknown shared topic")}
    impact:=r.FormValue("impact")
    if impact!="NOT_RATED"&&universalImpactRank(impact)==0{return errors.New("invalid business impact")}
    if ws.Impact==nil{ws.Impact=map[string]string{}}
    if impact=="NOT_RATED"{delete(ws.Impact,id)}else{ws.Impact[id]=impact}
    return u.saveUniversal(ws)
}
func (u *localUI) loadUniversalGraph()(universalWorkspace,universalGraph,error){
    ws,err:=u.readUniversal();if err!=nil{return ws,universalGraph{},err}
    statuses:=map[string]string{}
    for _,e:=range ws.Evidence{statuses[e.ID]=u.universalEvidenceStatus(e)}
    return ws,buildUniversalGraph(ws,statuses),nil
}
func universalWriteJSON(w http.ResponseWriter,name string,v any)error{
    b,err:=json.MarshalIndent(v,"","  ");if err!=nil{return err}
    w.Header().Set("Content-Type","application/json; charset=utf-8")
    w.Header().Set("Cache-Control","no-store")
    w.Header().Set("Content-Disposition",`attachment; filename="`+name+`"`)
    _,_=w.Write(b);return nil
}
func (u *localUI) exportUniversalGraph(w http.ResponseWriter)error{
    _,g,err:=u.loadUniversalGraph();if err!=nil{return err}
    return universalWriteJSON(w,"control-graph.json",g)
}
// The handoff is a local draft only. No network operation, evidence disclosure,
// payment, authorization, or execution occurs. Exclude free-text fields,
// requirement identifiers, hashes, evidence paths, owner and scope.
func (u *localUI) universalExecutionDraft(w http.ResponseWriter,r *http.Request)error{
    if r.FormValue("consent")!="yes"{return errors.New("confirm creation of a local implementation request")}
    ws,g,err:=u.loadUniversalGraph();if err!=nil{return err}
    id:=r.FormValue("topic")
    var chosen *universalGraphTopic
    for i:=range g.Topics{if g.Topics[i].ID==id{chosen=&g.Topics[i];break}}
    if chosen==nil||chosen.Pending==0{return errors.New("choose a topic with recorded work remaining")}
    set:=map[string]bool{}
    for _,item:=range ws.Requirements{if item.Topic==id{set[item.Framework]=true}}
    frameworks:=[]string{}
    for _,f:=range complianceCatalog{if set[f.ID]{frameworks=append(frameworks,f.ID)}}
    draft:=struct{
        Schema,CreatedAt,Provider,Topic,RequestedAction,State,Notice string
        Frameworks []string
        RecordedGaps,IntegrityIssues,PendingReviews int
        ExecutionAuthorized,PaymentAuthorized,Transferred bool
    }{Schema:"opencmmc.execution-request.v1",CreatedAt:time.Now().UTC().Format(time.RFC3339),Provider:"BlockSiFr Control",Topic:id,RequestedAction:"review_scope_and_propose_corrective_work",State:"LOCAL_DRAFT_NOT_SUBMITTED",Notice:"No execution, payment, commercial commitment or transfer authorized. Review scope and approve a separate implementation proposal before any action.",Frameworks:frameworks,RecordedGaps:chosen.RecordedGaps,IntegrityIssues:chosen.IntegrityIssues,PendingReviews:chosen.Pending}
    return universalWriteJSON(w,"implementation-request.json",draft)
}
func validateUniversalImpact(m map[string]string)error{
    if len(m)>len(sharedControls){return errors.New("invalid impact records")}
    for id,v:=range m{if _,ok:=sharedByID(id);!ok||universalImpactRank(strings.TrimSpace(v))==0||v!=strings.TrimSpace(v){return errors.New("invalid impact record")}}
    return nil
}
