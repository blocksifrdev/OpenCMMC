package main

import (
    "bytes"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
)

func TestComplianceConciergeCatalog(t *testing.T) {
    seen:=map[string]bool{}
    valid:=map[string]bool{}
    for _,g:=range complianceGoals{valid[g.ID]=true}
    if len(complianceTasks)!=len(complianceGoals){t.Fatal("missing goal-specific starter task")}
    if len(complianceCatalog)!=50{t.Fatalf("expected 50 entries, got %d",len(complianceCatalog))}
    for _,f:=range complianceCatalog{
        if seen[f.ID] || f.Name=="" || f.Kind=="" || f.Value=="" || !strings.HasPrefix(f.Source,"https://"){t.Fatalf("invalid catalog entry: %s",f.ID)}
        seen[f.ID]=true
        if len(f.Groups)==0{t.Fatal("missing goal")}
        for _,g:=range f.Groups{if !valid[g]{t.Fatal("unknown goal",g)}}
        if (f.ID=="cmmc")!=(f.Assessment=="CMMC_WORKBENCH"){t.Fatalf("unsupported assessment claim: %s",f.ID)}
        if f.ID!="cmmc" && f.Assessment!="DISCOVERY_ONLY"{t.Fatal("unknown assessment support status")}
    }
}
func TestComplianceConciergePlan(t *testing.T) {
    p:=buildCompliancePage("choose",[]string{"health","payments","defense","defense","unknown"},nil)
    if p.Step!="choose" || len(p.Chosen)!=3 || len(p.Cards)!=8{t.Fatalf("bad shortlist: %+v",p)}
    plan:=buildCompliancePage("plan",[]string{"health","payments","defense"},[]string{"hipaa","pci","cmmc","cmmc","iso42001","unknown"})
    if plan.Step!="plan" || len(plan.Cards)!=3 || len(plan.Tasks)!=3 || !plan.HasCMMC{t.Fatalf("bad plan: %+v",plan)}
    var out bytes.Buffer
    if err:=complianceHTML.Execute(&out,plan);err!=nil{t.Fatal(err)}
    for _,s:=range []string{"Your next steps are ready","HIPAA","PCI DSS","Open my CMMC workbench","not validated cross-framework control mappings","Discovery only"}{if !strings.Contains(out.String(),s){t.Fatalf("missing %s",s)}}
    bad:=buildCompliancePage("plan",[]string{"payments"},[]string{"cmmc"})
    if bad.Step!="choose" || !bad.Invalid{t.Fatal("out-of-scope selection accepted")}
    if p:=buildCompliancePage("choose",[]string{"unknown"},nil);p.Step!="start" || !p.Invalid{t.Fatal("unknown goal accepted")}
}
func TestComplianceConciergeOfflineHandler(t *testing.T) {
    u:=&localUI{}
    r:=httptest.NewRequest(http.MethodGet,"/compliance?step=plan&goal=ai&framework=ai-rmf",nil)
    w:=httptest.NewRecorder()
    if err:=u.complianceWizard(w,r);err!=nil{t.Fatal(err)}
    if w.Code!=200 || w.Header().Get("Cache-Control")!="no-store"{t.Fatal("unexpected response")}
    body:=w.Body.String()
    if !strings.Contains(body,"NIST AI RMF") || strings.Contains(body,"Open my CMMC workbench") || strings.Contains(body,"<script"){t.Fatal("invalid offline discovery page")}
}
