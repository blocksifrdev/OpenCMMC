package evidencecollect

import (
    "context"
    "encoding/json"
    "io"
    "net/http"
    "strings"
    "testing"
    "time"
)

type roundTrip func(*http.Request)(*http.Response,error)
func (r roundTrip) RoundTrip(q *http.Request)(*http.Response,error){return r(q)}

func TestFiveProviderObservations(t *testing.T){
    now:=time.Date(2026,12,2,20,0,0,0,time.UTC)
    tenant:="11111111-2222-3333-4444-555555555555"
    subscription:="aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
    account:="123456789012"
    fixtures:=map[string]string{
        "https://api.github.com/repos/example/repo":`{"full_name":"example/repo","default_branch":"main","archived":false,"disabled":false,"private_note":"DO_NOT_STORE"}`,
        "https://api.github.com/repos/example/repo/branches/main":`{"name":"main","protected":true}`,
        "https://graph.microsoft.com/v1.0/organization?$select=id":`{"value":[{"id":"`+tenant+`","displayName":"DO_NOT_STORE"}]}`,
        "https://graph.microsoft.com/v1.0/policies/authorizationPolicy?$select=defaultUserRolePermissions":`{"defaultUserRolePermissions":{"allowedToCreateApps":false}}`,
        "https://management.azure.com/subscriptions/"+subscription+"/providers/Microsoft.Security/pricings/VirtualMachines?api-version=2024-01-01":`{"id":"/subscriptions/`+subscription+`/providers/Microsoft.Security/pricings/VirtualMachines","properties":{"pricingTier":"Standard"}}`,
        "https://cloudresourcemanager.googleapis.com/v3/projects/123456789012":`{"name":"projects/123456789012","state":"ACTIVE","displayName":"DO_NOT_STORE"}`,
    }
    hc:=&http.Client{Transport:roundTrip(func(r *http.Request)(*http.Response,error){
        if r.Method!="GET"||r.Header.Get("Authorization")!="Bearer test-credential"{t.Fatal("unexpected method or authorization")}
        body,ok:=fixtures[r.URL.String()];if !ok{t.Fatalf("unexpected endpoint: %s",r.URL.String())}
        return &http.Response{StatusCode:200,Header:http.Header{"Date":{now.Format(http.TimeFormat)}},Body:io.NopCloser(strings.NewReader(body))},nil
    })}
    c:=client{http:hc,now:func()time.Time{return now},runAWS:func(ctx context.Context,path string,args ...string)([]byte,error){
        if args[0]=="sts"&&args[1]=="get-caller-identity"{return []byte(`{"Account":"123456789012","Arn":"DO_NOT_STORE"}`),nil}
        if args[0]=="s3control"&&args[1]=="get-public-access-block"{return []byte(`{"PublicAccessBlockConfiguration":{"BlockPublicAcls":true,"IgnorePublicAcls":true,"BlockPublicPolicy":true,"RestrictPublicBuckets":false}}`),nil}
        t.Fatal("unexpected AWS command");return nil,nil
    }}
    cases:=[]struct{provider,resource,key,value string}{
        {"github","example/repo","protected","true"},
        {"entra",tenant,"allowed_to_create_apps","false"},
        {"azure",subscription,"pricing_tier","Standard"},
        {"gcp","123456789012","state","ACTIVE"},
        {"aws",account,"restrict_public_buckets","false"},
    }
    for _,tc:=range cases{t.Run(tc.provider,func(t *testing.T){
        // filepath.IsAbs is platform dependent; use a native absolute path.
        s,err:=c.collect(context.Background(),Options{Provider:tc.provider,Resource:tc.resource,Token:"test-credential",Region:"us-east-1",AWSCLI:t.TempDir()})
        if err!=nil{t.Fatal(err)}
        if s.Observations[tc.key]!=tc.value{t.Fatalf("wrong observation: %+v",s)}
        if tc.provider=="aws"{if s.Freshness!="UNKNOWN"{t.Fatal("CLI output cannot prove HTTP date")}}else if s.Freshness!="HTTP_DATE_WITHIN_WINDOW"{t.Fatal("fresh response date not recorded")}
        raw,err:=Marshal(s);if err!=nil{t.Fatal(err)}
        if strings.Contains(string(raw),"test-credential")||strings.Contains(string(raw),"DO_NOT_STORE")||strings.Contains(string(raw),tc.resource){t.Fatal("raw identifiers or credentials leaked")}
        if _,err=Parse(raw);err!=nil{t.Fatal(err)}
        // Additional fields and altered claims must not survive import.
        var m map[string]any;_ = json.Unmarshal(raw,&m);m["extra"]="private"
        bad,_:=json.MarshalIndent(m,"","  ");if _,err=Parse(bad);err==nil{t.Fatal("accepted unrecognized field")}
        s.Observations[tc.key]="invented";if _,err=Marshal(s);err==nil{t.Fatal("accepted invented value")}
    })}
}

func TestCollectorRejectsIncompleteAndMismatchedResponses(t *testing.T){
    cases:=[]string{
        `{"name":"projects/999999999999","state":"ACTIVE"}`,
        `{"name":"projects/123456789012"}`,
        `{"name":"projects/123456789012","state":"UNKNOWN"}`,
    }
    for _,body:=range cases{
        c:=client{now:time.Now,http:&http.Client{Transport:roundTrip(func(r *http.Request)(*http.Response,error){
            return &http.Response{StatusCode:200,Header:http.Header{},Body:io.NopCloser(strings.NewReader(body))},nil
        })}}
        if _,err:=c.collect(context.Background(),Options{Provider:"gcp",Resource:"123456789012",Token:"test"});err==nil{t.Fatal("accepted incomplete or mismatched source")}
    }
    c:=client{now:time.Now,http:&http.Client{Transport:roundTrip(func(r *http.Request)(*http.Response,error){return &http.Response{StatusCode:403,Header:http.Header{},Body:io.NopCloser(strings.NewReader("private error body"))},nil})}}
    if _,err:=c.collect(context.Background(),Options{Provider:"gcp",Resource:"123456789012",Token:"test"});err==nil||strings.Contains(err.Error(),"private error body"){t.Fatal("denied response mishandled")}
    if _,err:=c.collect(context.Background(),Options{Provider:"github",Resource:"https://example.com",Token:"test"});err==nil{t.Fatal("accepted caller-controlled endpoint")}
    if _,err:=c.collect(context.Background(),Options{Provider:"gcp",Resource:"123456789012"});err==nil{t.Fatal("accepted missing credential")}
}

func TestHTTPClientDoesNotFollowRedirects(t *testing.T){
    c:=fixedHTTPClient()
    if c.CheckRedirect(nil,nil)!=http.ErrUseLastResponse{t.Fatal("redirect permitted")}
    if c.Transport.(*http.Transport).Proxy!=nil{t.Fatal("environment proxy enabled")}
}
