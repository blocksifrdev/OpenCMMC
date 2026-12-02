package main

import (
    "encoding/json"
    "errors"
    "flag"
    "fmt"
    "io"
    "net/http"
    "strconv"
    "time"
)

const universalDefaultReviewDays = 90
const universalObservationSchema = "opencmmc.evidence.observation.v1"

type evidenceObservation struct {
    ID string `json:"id"`
    Status string `json:"status"`
}
type universalObservationBaseline struct {
    At string `json:"at"`
    ReviewDays int `json:"review_days"`
    Evidence []evidenceObservation `json:"evidence"`
}
type observationItem struct {
    ID string `json:"id"`
    Topic string `json:"topic"`
    Integrity string `json:"integrity"`
    Freshness string `json:"freshness"`
    Previous string `json:"previous"`
    Change string `json:"change"`
    LinkedReviews int `json:"linked_reviews"`
    Frameworks int `json:"framework_count"`
}
type universalObservation struct {
    Schema string `json:"schema"`
    At string `json:"at"`
    PreviousAt string `json:"previous_at,omitempty"`
    ReviewDays int `json:"review_days"`
    Files int `json:"files"`
    IntegrityIssues int `json:"integrity_issues"`
    ReviewDue int `json:"review_due"`
    ClockIssues int `json:"clock_issues"`
    Changed int `json:"changed_since_baseline"`
    Unobserved int `json:"unobserved_since_baseline"`
    AffectedReviews int `json:"affected_reviews"`
    AffectedFrameworks int `json:"affected_frameworks"`
    Items []observationItem `json:"items"`
    Notice string `json:"notice"`
}
func validObservationDays(days int)bool{return days>=1&&days<=3650}
func validObservedStatus(s string)bool{
    switch s {case "INTEGRITY_MATCH","MISSING_OR_UNSAFE","DIGEST_MISMATCH":return true};return false
}
func validateObservation(ws universalWorkspace)error{
    if ws.Observation==nil{return nil}
    b:=ws.Observation
    if !validObservationDays(b.ReviewDays)||len(b.Evidence)>universalMaxEvidence{return errors.New("invalid observation baseline")}
    if _,err:=time.Parse(time.RFC3339,b.At);err!=nil{return errors.New("invalid observation timestamp")}
    available:=map[string]bool{}
    for _,e:=range ws.Evidence{available[e.ID]=true}
    seen:=map[string]bool{}
    for _,e:=range b.Evidence{
        if !available[e.ID]||seen[e.ID]||!validObservedStatus(e.Status){return errors.New("invalid evidence observation")}
        seen[e.ID]=true
    }
    return nil
}
// This is a read-only observation of approved copies. It never infers that a
// file proves compliance, that its external source is current, or that a
// recorded review should be rewritten. A capture-age threshold is a policy hint.
func buildEvidenceObservation(ws universalWorkspace,status map[string]string,now time.Time,days int)universalObservation{
    o:=universalObservation{Schema:universalObservationSchema,At:now.UTC().Format(time.RFC3339),ReviewDays:days,Files:len(ws.Evidence),Items:[]observationItem{},Notice:"Local copies only. Integrity is not authenticity or effectiveness. Review age is based on capture time, not external source freshness. Recorded decisions are preserved."}
    previous:=map[string]string{}
    if ws.Observation!=nil{o.PreviousAt=ws.Observation.At;for _,e:=range ws.Observation.Evidence{previous[e.ID]=e.Status}}
    linked:=map[string][]universalRequirement{}
    for _,r:=range ws.Requirements{for _,id:=range r.Evidence{linked[id]=append(linked[id],r)}}
    affectedReviews:=map[string]bool{}
    affectedFrameworks:=map[string]bool{}
    for _,e:=range ws.Evidence{
        state:=status[e.ID];if !validObservedStatus(state){state="MISSING_OR_UNSAFE"}
        item:=observationItem{ID:e.ID,Topic:e.Topic,Integrity:state,Previous:previous[e.ID],Change:"UNCHANGED",Freshness:"WITHIN_REVIEW_WINDOW"}
        if item.Previous==""{item.Change="NOT_PREVIOUSLY_OBSERVED";o.Unobserved++}else if item.Previous!=state{item.Change="STATUS_CHANGED";o.Changed++}
        captured,err:=time.Parse(time.RFC3339,e.CapturedAt)
        if err!=nil||captured.After(now){item.Freshness="CLOCK_REVIEW_REQUIRED";o.ClockIssues++}else if !now.Before(captured.AddDate(0,0,days)){item.Freshness="REVIEW_DUE";o.ReviewDue++}
        if state!="INTEGRITY_MATCH"{o.IntegrityIssues++}
        frameworks:=map[string]bool{}
        for _,r:=range linked[e.ID]{
            frameworks[r.Framework]=true
            if state!="INTEGRITY_MATCH"||item.Freshness!="WITHIN_REVIEW_WINDOW"{affectedReviews[r.ID]=true;affectedFrameworks[r.Framework]=true}
        }
        item.LinkedReviews=len(linked[e.ID]);item.Frameworks=len(frameworks);o.Items=append(o.Items,item)
    }
    o.AffectedReviews=len(affectedReviews);o.AffectedFrameworks=len(affectedFrameworks)
    return o
}
func observationDays(ws universalWorkspace)int{
    if ws.Observation!=nil{return ws.Observation.ReviewDays};return universalDefaultReviewDays
}
func (u *localUI) inspectEvidence(days int)(universalWorkspace,universalObservation,error){
    ws,err:=u.readUniversal();if err!=nil{return ws,universalObservation{},err}
    if days==0{days=observationDays(ws)}
    if !validObservationDays(days){return ws,universalObservation{},errors.New("review window must be 1 to 3650 days")}
    status:=map[string]string{}
    for _,e:=range ws.Evidence{status[e.ID]=u.universalEvidenceStatus(e)}
    return ws,buildEvidenceObservation(ws,status,time.Now().UTC(),days),nil
}
func (u *localUI) recordObservation(r *http.Request)error{
    if r.FormValue("approved")!="yes"{return errors.New("confirm local observation policy")}
    days,err:=strconv.Atoi(r.FormValue("review_days"));if err!=nil||!validObservationDays(days){return errors.New("review window must be 1 to 3650 days")}
    ws,obs,err:=u.inspectEvidence(days);if err!=nil{return err}
    baseline:=&universalObservationBaseline{At:obs.At,ReviewDays:days,Evidence:[]evidenceObservation{}}
    for _,e:=range obs.Items{baseline.Evidence=append(baseline.Evidence,evidenceObservation{ID:e.ID,Status:e.Integrity})}
    ws.Observation=baseline
    return u.saveUniversal(ws)
}
func (u *localUI) exportEvidenceObservation(w http.ResponseWriter)error{
    _,o,err:=u.inspectEvidence(0);if err!=nil{return err}
    return universalWriteJSON(w,"evidence-observation.json",o)
}
func universalObserveCommand(args []string,out io.Writer)error{
    fs:=flag.NewFlagSet("universal-observe",flag.ContinueOnError);fs.SetOutput(io.Discard)
    data:=fs.String("data-dir","","local assessment directory")
    days:=fs.Int("review-days",0,"capture-age review window; defaults to recorded policy or 90")
    fail:=fs.Bool("fail-on-attention",false,"nonzero exit on integrity, age or clock issues")
    if err:=fs.Parse(args);err!=nil{return err}
    if *data==""||fs.NArg()!=0||(*days!=0&&!validObservationDays(*days)){return errors.New("valid --data-dir required; review window 1 to 3650 days")}
    _,o,err:=(&localUI{root:*data}).inspectEvidence(*days);if err!=nil{return err}
    enc:=json.NewEncoder(out);enc.SetIndent("","  ");if err=enc.Encode(o);err!=nil{return err}
    if *fail&&(o.IntegrityIssues+o.ReviewDue+o.ClockIssues>0){return fmt.Errorf("evidence requires attention")}
    return nil
}
