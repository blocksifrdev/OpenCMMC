package main

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "net/url"
    "os"
    "path/filepath"
    "strings"
    "testing"
)
func TestUniversalGraphIndependentPriority(t *testing.T){
    ws:=universalWorkspace{Frameworks:[]string{"pci","hipaa"},Impact:map[string]string{"access":"HIGH","risk":"LOW"},Evidence:[]universalEvidence{{ID:"shared",Topic:"access"},{ID:"changed",Topic:"risk"}},Requirements:[]universalRequirement{
        {ID:"a",Framework:"pci",Topic:"access",Decision:"REVIEWED_SUPPORTING",Evidence:[]string{"shared"}},
        {ID:"b",Framework:"hipaa",Topic:"access",Decision:"GAP",Evidence:[]string{"shared"}},
        {ID:"c",Framework:"hipaa",Topic:"risk",Decision:"GAP",Evidence:[]string{"changed"}},
        {ID:"d",Framework:"pci",Topic:"ownership",Decision:"NOT_REVIEWED"},
    }}
    g:=buildUniversalGraph(ws,map[string]string{"shared":"INTEGRITY_MATCH","changed":"DIGEST_MISMATCH"})
    if len(g.Topics)!=3||g.Topics[0].ID!="risk"||g.Topics[1].ID!="access"{t.Fatalf("bad priority: %+v",g.Topics)}
    if g.Topics[0].RecordedGaps!=1||g.Topics[0].IntegrityIssues!=1{t.Fatal("gap or integrity issue concealed")}
    if g.CrossFrameworkFiles!=1||g.ExtraMatchingLinks!=1||g.MatchingLinks!=2||g.RecordedLinks!=3||g.SharedTopics!=1{t.Fatalf("incorrect reuse: %+v",g)}
    if ws.Requirements[1].Decision!="GAP"||g.Topics[1].Supporting!=1{t.Fatal("independent reviews changed")}
    if err:=validateUniversalImpact(map[string]string{"access":"HIGH"});err!=nil{t.Fatal(err)}
    if validateUniversalImpact(map[string]string{"unknown":"HIGH"})==nil||validateUniversalImpact(map[string]string{"access":"CRITICAL"})==nil{t.Fatal("invalid priority accepted")}
}
func TestUniversalGraphDraftBoundary(t *testing.T){
    root,err:=initUIRoot(t.TempDir());if err!=nil{t.Fatal(err)}
    u:=&localUI{root:root}
    if err=u.startUniversal(universalPost("/universal/start",url.Values{"framework":{"pci"}}));err!=nil{t.Fatal(err)}
    if err=u.addUniversalRequirement(universalPost("/universal/requirement",url.Values{"framework":{"pci"},"edition":{"Synthetic edition"},"reference":{"PRIVATE-REF"},"title":{"PRIVATE-TITLE"},"topic":{"access"}}));err!=nil{t.Fatal(err)}
    if err=u.setUniversalImpact(universalPost("/universal/impact",url.Values{"topic":{"access"},"impact":{"HIGH"}}));err!=nil{t.Fatal(err)}
    ws,err:=u.readUniversal();if err!=nil{t.Fatal(err)}
    if ws.Impact["access"]!="HIGH"{t.Fatal("priority not saved")}
    path:=filepath.Join(root,"universal-compliance","workspace.json")
    before,err:=os.ReadFile(path);if err!=nil{t.Fatal(err)}
    denied:=httptest.NewRecorder()
    if err=u.universalExecutionDraft(denied,universalPost("/universal/execution-request",url.Values{"topic":{"access"}}));err==nil{t.Fatal("draft allowed without consent")}
    if denied.Body.Len()!=0{t.Fatal("data emitted before consent")}
    out:=httptest.NewRecorder()
    if err=u.universalExecutionDraft(out,universalPost("/universal/execution-request",url.Values{"topic":{"access"},"consent":{"yes"}}));err!=nil{t.Fatal(err)}
    var draft map[string]any
    if err=json.Unmarshal(out.Body.Bytes(),&draft);err!=nil{t.Fatal(err)}
    if draft["ExecutionAuthorized"]!=false||draft["PaymentAuthorized"]!=false||draft["Transferred"]!=false||draft["State"]!="LOCAL_DRAFT_NOT_SUBMITTED"{t.Fatal("authority boundary violated")}
    if strings.Contains(out.Body.String(),"PRIVATE-")||strings.Contains(out.Body.String(),ws.Requirements[0].ID){t.Fatal("private record leaked")}
    after,err:=os.ReadFile(path);if err!=nil{t.Fatal(err)}
    if !bytes.Equal(before,after){t.Fatal("draft changed workspace")}
    page:=httptest.NewRecorder()
    if err=u.universalHandler(page,httptest.NewRequest(http.MethodGet,"/universal?framework=pci",nil));err!=nil{t.Fatal(err)}
    if !strings.Contains(page.Body.String(),"Consolidated action plan")||!strings.Contains(page.Body.String(),"Download optional implementation request"){t.Fatal("missing graph UI")}
}
