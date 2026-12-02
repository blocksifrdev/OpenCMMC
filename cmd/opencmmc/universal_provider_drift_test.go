package main

import (
    "bytes"
    "net/http"
    "net/http/httptest"
    "net/url"
    "reflect"
    "strings"
    "testing"
    "time"

    "github.com/blocksifrdev/OpenCMMC/internal/evidencecollect"
)

func TestProviderDriftPreservesReviewsAndRoutesPlanning(t *testing.T){
    u:=universalRecoveryFixture(t)
    at:=time.Now().UTC().Truncate(time.Second).Add(-time.Hour)
    appendSnapshot:=func(when time.Time,value,resource string)string{
        t.Helper()
        ws,err:=u.readUniversal();if err!=nil{t.Fatal(err)}
        snap:=evidencecollect.Snapshot{Schema:evidencecollect.Schema,Provider:"entra",Check:"default_user_app_registration",Topic:"access",ResourceSHA256:resource,RetrievedAt:when.Format(time.RFC3339),Freshness:"UNKNOWN",ResponseSHA256:[]string{strings.Repeat("a",64),strings.Repeat("b",64)},Observations:map[string]string{"allowed_to_create_apps":value},Notice:evidencecollect.Notice}
        raw,err:=evidencecollect.Marshal(snap);if err!=nil{t.Fatal(err)}
        if err=u.storeUniversalEvidence(ws,"access","Synthetic provider observation",snap.RetrievedAt,bytes.NewReader(raw),&snap);err!=nil{t.Fatal(err)}
        after,err:=u.readUniversal();if err!=nil{t.Fatal(err)}
        return after.Evidence[len(after.Evidence)-1].ID
    }
    resource:=strings.Repeat("c",64)
    old:=appendSnapshot(at,"false",resource)
    ws,err:=u.readUniversal();if err!=nil{t.Fatal(err)}
    for _,r:=range ws.Requirements{
        if err=u.reviewUniversal(universalPost("/universal/review",url.Values{"framework":{r.Framework},"requirement":{r.ID},"decision":{"REVIEWED_SUPPORTING"},"reviewer":{"Synthetic role"},"rationale":{"Synthetic local review"},"evidence":{old}}));err!=nil{t.Fatal(err)}
    }
    before,err:=u.readUniversal();if err!=nil{t.Fatal(err)}
    appendSnapshot(at.Add(time.Minute),"true",strings.Repeat("d",64))
    appendSnapshot(at.Add(2*time.Minute),"false",resource)
    current,err:=u.readUniversal();if err!=nil{t.Fatal(err)}
    statuses:=map[string]string{}
    for _,e:=range current.Evidence{statuses[e.ID]=u.universalEvidenceStatus(e)}
    flags,summary:=providerDrift(current,statuses)
    if flags[old]!=""||summary.AffectedReviews!=0{t.Fatal("unrelated resource or unchanged config triggered drift")}
    changed:=appendSnapshot(at.Add(3*time.Minute),"true",resource)
    latest:=appendSnapshot(at.Add(4*time.Minute),"false",resource)
    current,err=u.readUniversal();if err!=nil{t.Fatal(err)}
    statuses=map[string]string{}
    for _,e:=range current.Evidence{statuses[e.ID]=u.universalEvidenceStatus(e)}
    flags,summary=providerDrift(current,statuses)
    if flags[old]!=providerChanged||flags[latest]!=""||summary.AffectedReviews!=2||summary.AffectedFrameworks!=2{t.Fatalf("unexpected drift impact: %+v",summary)}
    if !reflect.DeepEqual(before.Requirements,current.Requirements){t.Fatal("drift rewrote historical reviews")}
    _,g,err:=u.loadUniversalGraph();if err!=nil{t.Fatal(err)}
    found:=false
    for _,topic:=range g.Topics{if topic.ID=="access"{found=true;if topic.ProviderReviewNeeded!=2||topic.Pending!=2||topic.Supporting!=0||topic.IntegrityIssues!=0{t.Fatalf("invalid graph: %+v",topic)}}}
    if !found{t.Fatal("missing access topic")}
    p,err:=u.buildUniversalPage(httptest.NewRequest(http.MethodGet,"/universal?framework=pci",nil));if err!=nil{t.Fatal(err)}
    if p.Selected.Supporting!=0||p.ProviderDrift.AffectedReviews!=2||p.Requirements[0].CurrentStatus!=providerChanged{t.Fatal("framework view failed to invalidate current support")}
    out:=httptest.NewRecorder()
    if err=u.universalExecutionDraft(out,universalPost("/universal/execution-request",url.Values{"topic":{"access"},"consent":{"yes"}}));err!=nil{t.Fatal(err)}
    body:=out.Body.String()
    for _,v:=range []string{old,changed,latest,resource,"allowed_to_create_apps"}{if strings.Contains(body,v){t.Fatal("private provider data escaped into draft")}}
    for _,v:=range []string{`"PendingReviews": 2`,`"ExecutionAuthorized": false`,`"PaymentAuthorized": false`,`"Transferred": false`}{if !strings.Contains(body,v){t.Fatal("draft authority boundary or count incorrect")}}
    r:=current.Requirements[0]
    review:=url.Values{"framework":{r.Framework},"requirement":{r.ID},"decision":{"REVIEWED_SUPPORTING"},"reviewer":{"Synthetic role"},"rationale":{"Synthetic reassessment"},"evidence":{old}}
    if err=u.reviewUniversal(universalPost("/universal/review",review));err==nil{t.Fatal("superseded source accepted as support")}
    review.Set("evidence",latest)
    if err=u.reviewUniversal(universalPost("/universal/review",review));err!=nil{t.Fatal(err)}
    statuses[changed]="DIGEST_MISMATCH"
    flags,_=providerDrift(current,statuses)
    if flags[old]!=providerUncertain{t.Fatal("damaged newer snapshot concealed uncertainty")}
    sameTime:=appendSnapshot(at.Add(4*time.Minute),"true",resource)
    current,err=u.readUniversal();if err!=nil{t.Fatal(err)}
    statuses=map[string]string{};for _,e:=range current.Evidence{statuses[e.ID]=u.universalEvidenceStatus(e)}
    flags,_=providerDrift(current,statuses)
    if flags[latest]!=providerUncertain||flags[sameTime]!=providerUncertain{t.Fatal("conflicting same-time snapshots accepted")}
    for _,e:=range current.Evidence{if e.ProviderSnapshot!=nil{e.ProviderSnapshot.Observations["allowed_to_create_apps"]="invented";if validateProviderMetadata(e)==nil{t.Fatal("unbound metadata accepted")};break}}
}
