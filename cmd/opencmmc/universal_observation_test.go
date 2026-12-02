package main

import (
    "bytes"
    "net/http"
    "net/url"
    "os"
    "path/filepath"
    "reflect"
    "strings"
    "testing"
    "time"
)

func TestUniversalObservationCrossFrameworkImpact(t *testing.T){
    u:=universalRecoveryFixture(t)
    ws,err:=u.readUniversal();if err!=nil{t.Fatal(err)}
    id:=ws.Evidence[0].ID
    captured,err:=time.Parse(time.RFC3339,ws.Evidence[0].CapturedAt);if err!=nil{t.Fatal(err)}
    now:=captured.AddDate(0,0,90)
    state:=map[string]string{id:"INTEGRITY_MATCH"}
    first:=buildEvidenceObservation(ws,state,now,90)
    if first.ReviewDue!=1||first.AffectedReviews!=2||first.AffectedFrameworks!=2||first.Unobserved!=1||first.IntegrityIssues!=0{t.Fatalf("unexpected age impact: %+v",first)}
    ws.Observation=&universalObservationBaseline{At:captured.Format(time.RFC3339),ReviewDays:90,Evidence:[]evidenceObservation{{ID:id,Status:"INTEGRITY_MATCH"}}}
    state[id]="DIGEST_MISMATCH"
    next:=buildEvidenceObservation(ws,state,now,90)
    if next.Changed!=1||next.IntegrityIssues!=1||next.AffectedReviews!=2||next.AffectedFrameworks!=2||next.Unobserved!=0{t.Fatalf("unexpected change impact: %+v",next)}
    clock:=buildEvidenceObservation(ws,state,captured.Add(-time.Second),90)
    if clock.ClockIssues!=1||clock.ReviewDue!=0{t.Fatal("future capture was treated as current")}
    if err=validateObservation(ws);err!=nil{t.Fatal(err)}
    ws.Observation.Evidence=append(ws.Observation.Evidence,ws.Observation.Evidence[0])
    if err=validateObservation(ws);err==nil{t.Fatal("duplicate baseline entry accepted")}
}
func TestUniversalObservationAuthorizedAndReadOnly(t *testing.T){
    u:=universalRecoveryFixture(t)
    before,err:=u.readUniversal();if err!=nil{t.Fatal(err)}
    path:=filepath.Join(u.root,"universal-compliance","workspace.json")
    raw,err:=os.ReadFile(path);if err!=nil{t.Fatal(err)}
    out:=uiRequest(t,u,http.MethodGet,"/universal/observation",nil,true,"")
    if out.Code!=http.StatusOK||!strings.Contains(out.Body.String(),"opencmmc.evidence.observation.v1"){t.Fatal("observation export failed")}
    again,err:=os.ReadFile(path);if err!=nil||!bytes.Equal(raw,again){t.Fatal("GET changed workspace")}
    form:=url.Values{"csrf":{u.secret},"review_days":{"30"},"approved":{"yes"}}
    if out=uiRequest(t,u,http.MethodPost,"/universal/observation",form,true,"https://other.invalid");out.Code!=http.StatusForbidden{t.Fatal("cross-origin observation allowed")}
    again,err=os.ReadFile(path);if err!=nil||!bytes.Equal(raw,again){t.Fatal("denied request changed workspace")}
    if out=uiRequest(t,u,http.MethodPost,"/universal/observation",form,true,"http://127.0.0.1:8765");out.Code!=http.StatusSeeOther{t.Fatalf("save failed: %d",out.Code)}
    after,err:=u.readUniversal();if err!=nil{t.Fatal(err)}
    if after.Observation==nil||after.Observation.ReviewDays!=30||!reflect.DeepEqual(before.Requirements,after.Requirements)||!reflect.DeepEqual(before.Evidence,after.Evidence){t.Fatal("observation changed recorded reviews or evidence")}
    file:=filepath.Join(u.root,"universal-compliance",filepath.FromSlash(universalBackupName(after.Evidence[0].ID)))
    if err=os.WriteFile(file,[]byte("synthetic changed bytes"),0600);err!=nil{t.Fatal(err)}
    var report bytes.Buffer
    if err=universalObserveCommand([]string{"--data-dir",u.root,"--fail-on-attention"},&report);err==nil{t.Fatal("integrity issue did not fail CI gate")}
    if !strings.Contains(report.String(),"DIGEST_MISMATCH")||!strings.Contains(report.String(),"\"affected_frameworks\": 2"){t.Fatal("missing drift evidence")}
    final,err:=u.readUniversal();if err!=nil||!reflect.DeepEqual(after,final){t.Fatal("CLI changed recorded review or baseline")}
}
