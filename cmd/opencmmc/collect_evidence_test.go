package main

import (
    "bytes"
    "mime/multipart"
    "net/http"
    "net/http/httptest"
    "net/url"
    "reflect"
    "strings"
    "testing"
    "time"

    "github.com/blocksifrdev/OpenCMMC/internal/evidencecollect"
)

func TestProviderObservationImportBoundary(t *testing.T){
    u:=universalRecoveryFixture(t)
    ws,err:=u.readUniversal();if err!=nil{t.Fatal(err)}
    original:=append([]universalRequirement(nil),ws.Requirements...)
    snapshot:=evidencecollect.Snapshot{Schema:evidencecollect.Schema,Provider:"gcp",Check:"project_lifecycle",Topic:"scope",ResourceSHA256:strings.Repeat("a",64),RetrievedAt:time.Now().UTC().Format(time.RFC3339),Freshness:"UNKNOWN",ResponseSHA256:[]string{strings.Repeat("b",64)},Observations:map[string]string{"state":"ACTIVE"},Notice:evidencecollect.Notice}
    raw,err:=evidencecollect.Marshal(snapshot);if err!=nil{t.Fatal(err)}
    send:=func(data []byte,approval,origin string)*httptest.ResponseRecorder{
        var b bytes.Buffer;w:=multipart.NewWriter(&b)
        for k,v:=range map[string]string{"csrf":u.secret,"approved":approval,"framework":"pci"}{if err:=w.WriteField(k,v);err!=nil{t.Fatal(err)}}
        f,err:=w.CreateFormFile("snapshot","snapshot.json");if err!=nil{t.Fatal(err)}
        if _,err=f.Write(data);err!=nil{t.Fatal(err)}
        if err=w.Close();err!=nil{t.Fatal(err)}
        req:=httptest.NewRequest(http.MethodPost,"http://127.0.0.1:8765/universal/provider-import",&b)
        req.Header.Set("Content-Type",w.FormDataContentType());req.Header.Set("Origin",origin);req.AddCookie(&http.Cookie{Name:u.sessionCookieName(),Value:u.sessionCookieValue()})
        out:=httptest.NewRecorder();u.ServeHTTP(out,req);return out
    }
    // Denied imports must not attach data or change reviews.
    if out:=send(raw,"yes","https://other.invalid");out.Code!=http.StatusForbidden{t.Fatalf("cross-origin accepted: %d",out.Code)}
    if out:=send(raw,"no","http://127.0.0.1:8765");out.Code==http.StatusSeeOther{t.Fatal("consent bypass")}
    if out:=send([]byte(`{"private":"unexpected"}`),"yes","http://127.0.0.1:8765");out.Code==http.StatusSeeOther{t.Fatal("unknown schema accepted")}
    denied,err:=u.readUniversal();if err!=nil||!reflect.DeepEqual(ws,denied){t.Fatal("denied import altered workspace")}
    for i:=0;i<2;i++{if out:=send(raw,"yes","http://127.0.0.1:8765");out.Code!=http.StatusSeeOther{t.Fatalf("import failed: %d",out.Code)}}
    after,err:=u.readUniversal();if err!=nil{t.Fatal(err)}
    if len(after.Evidence)!=len(ws.Evidence)+1||!reflect.DeepEqual(original,after.Requirements){t.Fatal("duplicate copy or automatic review")}
    last:=after.Evidence[len(after.Evidence)-1]
    if last.Topic!="scope"||last.CapturedAt!=snapshot.RetrievedAt||u.universalEvidenceStatus(last)!="INTEGRITY_MATCH"{t.Fatal("incorrect evidence metadata")}
    // The provider snapshot is not automatically linked to a requirement.
    for _,r:=range after.Requirements{for _,id:=range r.Evidence{if id==last.ID{t.Fatal("automatic evidence linkage")}}}
    if out:=uiRequest(t,u,http.MethodGet,"/universal?framework=pci",url.Values{},true,"");out.Code!=http.StatusOK||!strings.Contains(out.Body.String(),"Import a provider observation"){t.Fatal("import form missing")}
}
