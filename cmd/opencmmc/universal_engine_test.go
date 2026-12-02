package main

import (
    "bytes"
    "mime/multipart"
    "net/http"
    "net/http/httptest"
    "net/url"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func universalPost(path string,v url.Values)*http.Request{
    r:=httptest.NewRequest(http.MethodPost,path,strings.NewReader(v.Encode()))
    r.Header.Set("Content-Type","application/x-www-form-urlencoded")
    return r
}
func TestUniversalIndependentReviewsAndSharedEvidence(t *testing.T){
    root,err:=initUIRoot(t.TempDir());if err!=nil{t.Fatal(err)}
    u:=&localUI{root:root}
    start:=universalPost("/universal/start",url.Values{"framework":{"nist-csf","pci","hipaa"}})
    if err=u.startUniversal(start);err!=nil{t.Fatal(err)}
    ws,err:=u.readUniversal();if err!=nil{t.Fatal(err)}
    if len(ws.Frameworks)!=3||len(ws.Requirements)!=8{t.Fatalf("unexpected starter scope: %d/%d",len(ws.Frameworks),len(ws.Requirements))}
    if err=u.startUniversal(universalPost("/universal/start",url.Values{"framework":{"nist-csf"}}));err!=nil{t.Fatal(err)}
    for _,f:=range []string{"pci","hipaa"}{
        if err=u.addUniversalRequirement(universalPost("/universal/requirement",url.Values{"framework":{f},"edition":{"Synthetic test edition"},"reference":{"TEST-ACCESS"},"title":{"Synthetic access review"},"topic":{"access"}}));err!=nil{t.Fatal(err)}
    }
    var b bytes.Buffer
    form:=multipart.NewWriter(&b)
    for k,v:=range map[string]string{"topic":"access","label":"Practice access review","approved":"yes"}{if err=form.WriteField(k,v);err!=nil{t.Fatal(err)}}
    file,err:=form.CreateFormFile("file","synthetic.txt");if err!=nil{t.Fatal(err)}
    if _,err=file.Write([]byte("synthetic QA data only"));err!=nil{t.Fatal(err)};if err=form.Close();err!=nil{t.Fatal(err)}
    req:=httptest.NewRequest(http.MethodPost,"/universal/evidence",&b);req.Header.Set("Content-Type",form.FormDataContentType())
    if err=u.attachUniversalEvidence(req);err!=nil{t.Fatal(err)}
    ws,err=u.readUniversal();if err!=nil{t.Fatal(err)};if len(ws.Evidence)!=1{t.Fatal("expected one file")}
    eid:=ws.Evidence[0].ID
    var ids=map[string]string{}
    for _,item:=range ws.Requirements{if item.Reference=="TEST-ACCESS"{ids[item.Framework]=item.ID}}
    review:=func(f,decision string, evidence []string)error{
        return u.reviewUniversal(universalPost("/universal/review",url.Values{"framework":{f},"requirement":{ids[f]},"decision":{decision},"reviewer":{"Synthetic role"},"rationale":{"Synthetic review only"},"evidence":evidence}))
    }
    if err=review("pci","REVIEWED_SUPPORTING",nil);err==nil{t.Fatal("supporting review accepted without evidence")}
    if err=review("pci","REVIEWED_SUPPORTING",[]string{eid});err!=nil{t.Fatal(err)}
    ws,err=u.readUniversal();if err!=nil{t.Fatal(err)}
    for _,r:=range ws.Requirements{if r.ID==ids["hipaa"]&&r.Decision!="NOT_REVIEWED"{t.Fatal("review propagated across frameworks")}}
    if err=review("hipaa","GAP",[]string{eid});err!=nil{t.Fatal(err)}
    p,err:=u.buildUniversalPage(httptest.NewRequest(http.MethodGet,"/universal/report?framework=hipaa",nil));if err!=nil{t.Fatal(err)}
    if p.ReusedCount!=1||p.LinkedCount!=2||p.Selected.Gaps!=1||p.Selected.Supporting!=0||len(p.Requirements)!=1{t.Fatalf("incorrect report: %+v",p.Selected)}
    var out bytes.Buffer;if err=universalHTML.Execute(&out,p);err!=nil{t.Fatal(err)}
    if !strings.Contains(out.String(),"Coverage is unknown")||!strings.Contains(out.String(),"TEST-ACCESS"){t.Fatal("missing conservative report")}
    if err=os.WriteFile(filepath.Join(root,"universal-compliance","evidence","evidence-"+eid+".bin"),[]byte("changed synthetic content"),0600);err!=nil{t.Fatal(err)}
    p,err=u.buildUniversalPage(httptest.NewRequest(http.MethodGet,"/universal/report?framework=hipaa",nil));if err!=nil{t.Fatal(err)}
    if p.Selected.Gaps!=1||p.Selected.NeedsEvidence!=1||p.Requirements[0].CurrentStatus!="EVIDENCE_CHECK_FAILED"{t.Fatal("changed evidence or original gap concealed")}
    if err=review("pci","REVIEWED_SUPPORTING",[]string{eid});err==nil{t.Fatal("changed evidence accepted")}
    if err=os.RemoveAll(filepath.Join(root,"universal-compliance","evidence"));err!=nil{t.Fatal(err)}
    if err=u.startUniversal(universalPost("/universal/start",url.Values{"framework":{"soc2"}}));err==nil{t.Fatal("damaged workspace overwritten")}
}
func TestUniversalAllCatalogEntries(t *testing.T){
    root,err:=initUIRoot(t.TempDir());if err!=nil{t.Fatal(err)}
    u:=&localUI{root:root}
    values:=url.Values{};for _,f:=range complianceCatalog{values.Add("framework",f.ID)}
    if err=u.startUniversal(universalPost("/universal/start",values));err!=nil{t.Fatal(err)}
    ws,err:=u.readUniversal();if err!=nil{t.Fatal(err)}
    if len(ws.Frameworks)!=50{t.Fatal("not all catalog entries supported")}
    for _,f:=range complianceCatalog{
        if err=u.addUniversalRequirement(universalPost("/universal/requirement",url.Values{"framework":{f.ID},"edition":{"Synthetic test edition"},"reference":{"TEST-1"},"title":{"Synthetic review"},"topic":{"review"}}));err!=nil{t.Fatalf("%s: %v",f.ID,err)}
    }
    ws,err=u.readUniversal();if err!=nil{t.Fatal(err)}
    if len(ws.Requirements)!=58{t.Fatal("missing user-entered criteria")}
    if err=u.addUniversalRequirement(universalPost("/universal/requirement",url.Values{"framework":{"pci"},"edition":{"Synthetic test edition"},"reference":{"TEST-1"},"title":{"Duplicate"},"topic":{"review"}}));err==nil{t.Fatal("duplicate criterion accepted")}
}

func TestUniversalCatalogAtomicImportAndReport(t *testing.T){
    root,err:=initUIRoot(t.TempDir());if err!=nil{t.Fatal(err)}
    u:=&localUI{root:root}
    if err=u.startUniversal(universalPost("/universal/start",url.Values{"framework":{"pci","hipaa"}}));err!=nil{t.Fatal(err)}
    imp:=func(body,digest string)error{
        var b bytes.Buffer;form:=multipart.NewWriter(&b)
        for k,v:=range map[string]string{"framework":"pci","edition":"Synthetic test edition","approved":"yes","digest":digest}{if e:=form.WriteField(k,v);e!=nil{return e}}
        f,e:=form.CreateFormFile("catalog","synthetic.csv");if e!=nil{return e};if _,e=f.Write([]byte(body));e!=nil{return e};if e=form.Close();e!=nil{return e}
        r:=httptest.NewRequest(http.MethodPost,"/universal/import",&b);r.Header.Set("Content-Type",form.FormDataContentType())
        return u.importUniversalCatalog(r)
    }
    valid:="reference,title,topic\nTEST-1,Practice access,access\nTEST-2,Practice recovery,recovery\n"
    if err=imp(valid,"bad");err==nil{t.Fatal("bad digest accepted")}
    if err=imp(valid,snapshotDigest([]byte(valid)));err!=nil{t.Fatal(err)}
    before,err:=os.ReadFile(filepath.Join(root,"universal-compliance","workspace.json"));if err!=nil{t.Fatal(err)}
    for _,bad:=range []string{
        "reference,title,topic\nTEST-3,New valid row,access\nTEST-1,Duplicate,access\n",
        "reference,title,topic\nTEST-3,Unknown topic,invalid\n",
        "wrong,title,topic\nTEST-3,Wrong header,access\n",
    }{if err=imp(bad,snapshotDigest([]byte(bad)));err==nil{t.Fatal("invalid batch accepted")}}
    after,err:=os.ReadFile(filepath.Join(root,"universal-compliance","workspace.json"));if err!=nil{t.Fatal(err)}
    if !bytes.Equal(before,after){t.Fatal("rejected batch changed workspace")}
    ws,err:=u.readUniversal();if err!=nil{t.Fatal(err)}
    if len(ws.Requirements)!=2||ws.Requirements[0].CatalogSHA256!=snapshotDigest([]byte(valid)){t.Fatal("source fingerprint missing")}
    if err=u.addUniversalRequirement(universalPost("/universal/requirement",url.Values{"framework":{"hipaa"},"edition":{"Synthetic edition"},"reference":{"OTHER-FRAMEWORK"},"title":{"Other review"},"topic":{"privacy"}}));err!=nil{t.Fatal(err)}
    out:=httptest.NewRecorder()
    if err=u.universalHandler(out,httptest.NewRequest(http.MethodGet,"/universal/report?framework=pci&format=json",nil));err!=nil{t.Fatal(err)}
    if !strings.Contains(out.Body.String(),"TEST-1")||!strings.Contains(out.Body.String(),"UNKNOWN")||strings.Contains(out.Body.String(),"OTHER-FRAMEWORK"){t.Fatal("incorrect or cross-framework JSON")}
}
