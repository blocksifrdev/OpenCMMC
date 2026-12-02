package main

import (
    "bytes"
    "net/http"
    "net/http/httptest"
    "net/url"
    "os"
    "strings"
    "testing"
)

func TestUniversalAllFrameworksAndSharedThemes(t *testing.T) {
    var ids []string
    for _,f:=range complianceCatalog{ids=append(ids,f.ID);if len(universalThemes(f))==0{t.Fatal("missing themes",f.ID)}}
    w,e:=universalNew("Synthetic universal workspace",ids);if e!=nil{t.Fatal(e)}
    if len(w.Frameworks)!=50||len(universalControls)!=24{t.Fatal("coverage mismatch")}
    for _,f:=range w.Frameworks{r:=universalReportFor(w,f);if r.CatalogStatus!="NOT_IMPORTED"||r.Imported!=0||r.Reviewed!=0{t.Fatal("invented coverage")}}
}
func TestUniversalEvidenceReuseAndIsolatedDecisions(t *testing.T) {
    w,e:=universalNew("Synthetic workspace",[]string{"hipaa","pci"});if e!=nil{t.Fatal(e)}
    b:=[]byte("synthetic access review")
    if added,e:=universalEvidenceAdd(&w,"Access review",b);!added||e!=nil{t.Fatal(added,e)}
    if added,e:=universalEvidenceAdd(&w,"Second name",b);added||e!=nil{t.Fatal("duplicated bytes")}
    csv:=[]byte("id,title,source,shared_controls\nSYN-1,Synthetic access exercise,Synthetic test catalog,UC05\n")
    for i:=range w.Frameworks{if e=universalImport(&w.Frameworks[i],"synthetic",universalDigest(csv),csv);e!=nil{t.Fatal(e)}}
    evidence:=[]string{universalDigest(b)}
    review:=universalReview{Status:"REVIEW_RECORDED",Owner:"QA",Note:"Synthetic review only",Evidence:evidence}
    w.Shared["UC05"]=review
    if r:=universalReportFor(w,w.Frameworks[0]);r.Reviewed!=0||r.Open!=1||len(r.Findings[0].SuggestedEvidence)!=1||len(r.Findings[0].Evidence)!=0{t.Fatal("shared evidence should be suggested, not inherited")}
    w.Frameworks[0].Requirements[0].Review=review
    if e=universalValidate(w);e!=nil{t.Fatal(e)}
    if r:=universalReportFor(w,w.Frameworks[1]);r.Reviewed!=0||r.Open!=1{t.Fatal("cross-framework review inherited")}
    w.Frameworks[1].Requirements[0].Review=universalReview{Status:"GAP",Owner:"QA",Note:"Additional evidence needed",Evidence:evidence}
    if e=universalValidate(w);e!=nil{t.Fatal(e)}
    if r:=universalReportFor(w,w.Frameworks[1]);r.Gaps!=1||r.Reviewed!=0{t.Fatal("independent outcome lost")}
    u:=&localUI{root:t.TempDir(),secret:"synthetic"}
    if e=u.universalSave(w);e!=nil{t.Fatal(e)}
    recovered,e:=u.universalLoad();if e!=nil||len(recovered.Evidence)!=1{t.Fatal("persistence failed",e)}
    page:=httptest.NewRecorder();if e=u.universalView(page,httptest.NewRequest("GET","/universal",nil));e!=nil{t.Fatal(e)}
    if !strings.Contains(page.Body.String(),"3</strong> evidence links")||!strings.Contains(page.Body.String(),"2</strong> links reusing"){t.Fatal("incorrect reuse display")}
    for _,id:=range []string{"hipaa","pci"}{out:=httptest.NewRecorder();if e=u.universalView(out,httptest.NewRequest("GET","/universal/report?framework="+id,nil));e!=nil{t.Fatal(e)};if !strings.Contains(out.Body.String(),"SYN-1")||strings.Contains(out.Body.String(),"synthetic access review"){t.Fatal("bad report or evidence byte leak")}}
    recovered.Evidence[0].Data=[]byte("tampered");if e=universalValidate(recovered);e==nil{t.Fatal("tampered evidence accepted")}
}
func TestUniversalRejectsInvalidCatalogAndReviews(t *testing.T) {
    w,_:=universalNew("Synthetic",[]string{"pci"})
    b:=[]byte("id,title,source,shared_controls\nR1,Example,Test,UC99\n")
    if e:=universalImport(&w.Frameworks[0],"v1","wrong",b);e==nil{t.Fatal("invalid digest accepted")}
    if e:=universalImport(&w.Frameworks[0],"v1",universalDigest(b),b);e!=nil{t.Fatal(e)}
    if e:=universalValidate(w);e==nil{t.Fatal("unknown mapping accepted")}
    w.Frameworks[0].Requirements[0].Controls=[]string{"UC05"}
    w.Frameworks[0].Requirements[0].Review=universalReview{Status:"REVIEW_RECORDED",Owner:"QA",Note:"No evidence"}
    if e:=universalValidate(w);e==nil{t.Fatal("review without evidence accepted")}
    if e:=universalImport(&w.Frameworks[0],"v2",universalDigest(b),b);e==nil{t.Fatal("existing catalog overwritten")}
}
func TestUniversalHTTPAuthorizationAndBackup(t *testing.T) {
    u:=&localUI{root:t.TempDir(),port:"18765",secret:strings.Repeat("a",64)}
    req:=httptest.NewRequest("POST","http://127.0.0.1:18765/universal/action",strings.NewReader("op=create&scope=Test&framework=pci&approved=yes"))
    req.Header.Set("Content-Type","application/x-www-form-urlencoded")
    out:=httptest.NewRecorder();u.ServeHTTP(out,req)
    if out.Code!=403{t.Fatal("unauthenticated mutation accepted")}
    if _,e:=os.Stat(u.universalPath());!os.IsNotExist(e){t.Fatal("unauthenticated write")}
    values:=url.Values{"op":{"create"},"scope":{"Synthetic"},"framework":{"pci"},"approved":{"yes"},"csrf":{u.secret}}
    post:=func(v url.Values,origin string)*httptest.ResponseRecorder{
        req:=httptest.NewRequest("POST","http://127.0.0.1:18765/universal/action",strings.NewReader(v.Encode()))
        req.Header.Set("Content-Type","application/x-www-form-urlencoded");req.Header.Set("Origin",origin);req.AddCookie(&http.Cookie{Name:u.sessionCookieName(),Value:u.secret})
        out:=httptest.NewRecorder();u.ServeHTTP(out,req);return out
    }
    if o:=post(values,"https://untrusted.invalid");o.Code!=403{t.Fatal("cross-origin mutation accepted")}
    if o:=post(values,"http://127.0.0.1:18765");o.Code!=303{t.Fatal("valid create failed",o.Code,o.Body.String())}
    if o:=post(values,"http://127.0.0.1:18765");o.Code!=400{t.Fatal("overwrite accepted")}
    backup:=url.Values{"op":{"backup"},"csrf":{u.secret},"approved":{"yes"}}
    o:=post(backup,"http://127.0.0.1:18765")
    if o.Code!=200||!bytes.Contains(o.Body.Bytes(),[]byte(universalSchema)){t.Fatal("backup failed",o.Code)}
}
