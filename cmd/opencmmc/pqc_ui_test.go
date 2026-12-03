package main

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "net/url"
    "strings"
    "testing"
)

func TestPQCPlan(t *testing.T) {
    for _, tc := range []struct{algorithm,purpose,lifetime,want string}{
        {"ECC","key establishment","long-lived","First"},
        {"RSA","signature","short-lived","High"},
        {"ML-DSA","signature","long-lived","Review"},
        {"Unknown","unknown","unknown","Review"},
    } {
        r:=pqcRecord{Asset:"Synthetic",Algorithm:tc.algorithm,Purpose:tc.purpose,Longevity:tc.lifetime}
        if err:=pqcValidate(r);err!=nil{t.Fatal(err)}
        if got:=pqcPlan(r).Priority;got!=tc.want{t.Fatalf("priority = %s, want %s",got,tc.want)}
    }
}

func TestPQCWorkspaceHTTP(t *testing.T) {
    u:=&localUI{root:t.TempDir(),port:"8765",secret:"test-session"}
    request:=func(method,path string, form url.Values, auth bool, origin string) *httptest.ResponseRecorder {
        req:=httptest.NewRequest(method,"http://127.0.0.1:8765"+path,strings.NewReader(form.Encode()))
        if auth {req.AddCookie(&http.Cookie{Name:u.sessionCookieName(),Value:u.secret})}
        if method=="POST" {req.Header.Set("Content-Type","application/x-www-form-urlencoded")}
        if origin!="" {req.Header.Set("Origin",origin)}
        w:=httptest.NewRecorder()
        u.ServeHTTP(w,req)
        return w
    }
    if w:=request("GET","/crypto",nil,false,"");w.Code!=403{t.Fatalf("unauthorized = %d",w.Code)}
    if w:=request("GET","/crypto",nil,true,"");w.Code!=200||!strings.Contains(w.Body.String(),"Discover"){t.Fatalf("page = %d",w.Code)}
    form:=url.Values{"asset":{"<script>alert(1)</script>"},"algorithm":{"ECC"},"purpose":{"key establishment"},"longevity":{"long-lived"}}
    if w:=request("POST","/crypto/add",form,true,"");w.Code!=409{t.Fatalf("missing CSRF = %d",w.Code)}
    form.Set("csrf",u.secret)
    if w:=request("POST","/crypto/add",form,true,"https://example.invalid");w.Code!=403{t.Fatalf("foreign origin = %d",w.Code)}
    if w:=request("POST","/crypto/add",form,true,"http://127.0.0.1:8765");w.Code!=303{t.Fatalf("add = %d",w.Code)}
    w:=request("GET","/crypto",nil,true,"")
    if strings.Contains(w.Body.String(),"<script>alert(1)</script>")||!strings.Contains(w.Body.String(),"&lt;script&gt;"){t.Fatal("unsafe template output or missing escaped label")}
    w=request("GET","/crypto/report",nil,true,"")
    var result struct{EvidenceState string `json:"evidence_state"`; Records []pqcRow `json:"records"`}
    if w.Code!=200{t.Fatalf("report = %d",w.Code)}
    if err:=json.Unmarshal(w.Body.Bytes(),&result);err!=nil{t.Fatal(err)}
    if result.EvidenceState!="SELF_REPORTED_NOT_VERIFIED"||len(result.Records)!=1{t.Fatalf("unexpected report %+v",result)}
    if s,err:=u.state();err!=nil||s.Mode!=""{t.Fatalf("assessment state changed: %+v %v",s,err)}
}
