// Package evidencecollect implements bounded, read-only provider observations.
// No control effectiveness or organization-wide compliance claims are made.
package evidencecollect

import (
    "bytes"
    "context"
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "errors"
    "fmt"
    "io"
    "net/http"
    "net/url"
    "os"
    "os/exec"
    "path/filepath"
    "regexp"
    "strconv"
    "strings"
    "time"
)

const Schema = "opencmmc.provider-observation.v1"
const MaxResponse = 2 << 20
const MaxSnapshot = 16 << 10
const Notice = "Narrow configuration observation, not signed provider attestation, enforcement proof, or compliance determination. Resource fingerprint is not anonymization. Import requires independent source and scope review."
var uuid = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
var repoName = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}/[A-Za-z0-9_.-]{1,100}$`)
var projectNumber = regexp.MustCompile(`^[0-9]{6,20}$`)
var accountNumber = regexp.MustCompile(`^[0-9]{12}$`)
var commercialRegion = regexp.MustCompile(`^(us|eu|ap|ca|sa|me|af|il|mx)-[a-z]+-[0-9]$`)
var digestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

type Snapshot struct {
    Schema string `json:"schema"`
    Provider string `json:"provider"`
    Check string `json:"check"`
    Topic string `json:"topic"`
    ResourceSHA256 string `json:"resource_sha256"`
    RetrievedAt string `json:"retrieved_at"`
    SourceDate string `json:"source_date,omitempty"`
    Freshness string `json:"freshness"`
    ResponseSHA256 []string `json:"response_sha256"`
    Observations map[string]string `json:"observations"`
    Notice string `json:"notice"`
}
type spec struct { Check, Topic string; Fields map[string][]string; Responses int }
var specs=map[string]spec{
    "github":{"default_branch_metadata","change",map[string][]string{"protected":{"true","false"},"archived":{"true","false"},"disabled":{"true","false"}},2},
    "entra":{"default_user_app_registration","access",map[string][]string{"allowed_to_create_apps":{"true","false"}},2},
    "azure":{"defender_vm_pricing","monitor",map[string][]string{"pricing_tier":{"Free","Standard"}},1},
    "gcp":{"project_lifecycle","scope",map[string][]string{"state":{"ACTIVE","DELETE_REQUESTED"}},1},
    "aws":{"account_s3_public_access_block","data",map[string][]string{"block_public_acls":{"true","false"},"ignore_public_acls":{"true","false"},"block_public_policy":{"true","false"},"restrict_public_buckets":{"true","false"}},2},
}
func hash(b []byte)string{v:=sha256.Sum256(b);return hex.EncodeToString(v[:])}
func Validate(s Snapshot)error{
    p,ok:=specs[s.Provider]
    if !ok||s.Schema!=Schema||s.Check!=p.Check||s.Topic!=p.Topic||s.Notice!=Notice||!digestPattern.MatchString(s.ResourceSHA256)||len(s.ResponseSHA256)!=p.Responses||len(s.Observations)!=len(p.Fields){return errors.New("invalid observation envelope")}
    at,err:=time.Parse(time.RFC3339,s.RetrievedAt);if err!=nil{return errors.New("invalid retrieval time")}
    for _,d:=range s.ResponseSHA256{if !digestPattern.MatchString(d){return errors.New("invalid response fingerprint")}}
    for k,allowed:=range p.Fields{
        good:=false;for _,v:=range allowed{if s.Observations[k]==v{good=true}}
        if !good{return errors.New("unexpected observation field or value")}
    }
    switch s.Freshness{
    case "HTTP_DATE_WITHIN_WINDOW":
        d,e:=time.Parse(time.RFC3339,s.SourceDate);if e!=nil||at.Sub(d)>5*time.Minute||at.Sub(d)< -30*time.Second||s.Provider=="aws"{return errors.New("invalid HTTP source date")}
    case "UNKNOWN":
        if s.SourceDate!=""{return errors.New("unknown freshness must not assert a source date")}
    default:return errors.New("invalid freshness state")
    }
    return nil
}
// Parse accepts only the canonical collector output, rejecting extra fields,
// duplicate keys, arbitrary strings, and noncanonical documents.
func Parse(raw []byte)(Snapshot,error){
    var s Snapshot
    if len(raw)==0||len(raw)>MaxSnapshot{return s,errors.New("invalid observation size")}
    if err:=json.Unmarshal(raw,&s);err!=nil{return s,errors.New("invalid observation JSON")}
    if err:=Validate(s);err!=nil{return s,err}
    expected,err:=Marshal(s);if err!=nil{return s,err}
    if !bytes.Equal(bytes.TrimSpace(raw),bytes.TrimSpace(expected)){return s,errors.New("noncanonical observation; use original collector output")}
    return s,nil
}
func Marshal(s Snapshot)([]byte,error){
    if err:=Validate(s);err!=nil{return nil,err}
    b,err:=json.MarshalIndent(s,"","  ");if err!=nil{return nil,err};return append(b,'\n'),nil
}

type Options struct { Provider, Resource, Token, Region, AWSCLI string }
type client struct {
    http *http.Client
    now func()time.Time
    runAWS func(context.Context,string,...string)([]byte,error)
}
type provenance struct{ hash string; date time.Time; fresh bool }
func fixedHTTPClient()*http.Client{
    // Do not inherit environment proxies or follow redirects with credentials.
    t:=http.DefaultTransport.(*http.Transport).Clone()
    t.Proxy=nil
    return &http.Client{Transport:t,Timeout:15*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
}
func (c client)get(ctx context.Context,endpoint,token string,dest any)(provenance,error){
    req,err:=http.NewRequestWithContext(ctx,http.MethodGet,endpoint,nil);if err!=nil{return provenance{},errors.New("invalid provider request")}
    req.Header.Set("Authorization","Bearer "+token)
    req.Header.Set("Accept","application/json")
    req.Header.Set("Cache-Control","no-cache")
    req.Header.Set("User-Agent","OpenCMMC-evidence-collector/1")
    if strings.HasPrefix(endpoint,"https://api.github.com/"){req.Header.Set("X-GitHub-Api-Version","2022-11-28")}
    resp,err:=c.http.Do(req);if err!=nil{return provenance{},errors.New("provider request failed")}
    defer resp.Body.Close()
    if resp.StatusCode!=200{return provenance{},fmt.Errorf("provider GET unavailable: HTTP %d",resp.StatusCode)}
    b,err:=io.ReadAll(io.LimitReader(resp.Body,MaxResponse+1));if err!=nil||len(b)>MaxResponse{return provenance{},errors.New("provider response unreadable or too large")}
    if json.Unmarshal(b,dest)!=nil{return provenance{},errors.New("provider response malformed")}
    p:=provenance{hash:hash(b)}
    date,e:=http.ParseTime(resp.Header.Get("Date"))
    if e!=nil{return p,nil}
    age:=int64(0)
    if a:=resp.Header.Get("Age");a!=""{age,e=strconv.ParseInt(a,10,64);if e!=nil||age<0||age>300{return p,nil}}
    delta:=c.now().Sub(date)
    if delta>=-30*time.Second&&delta<=5*time.Minute&&age<=300{p.date=date;p.fresh=true}
    return p,nil
}
func truth(b *bool)(string,error){if b==nil{return "",errors.New("provider omitted required boolean")};return strconv.FormatBool(*b),nil}
func (c client)collect(ctx context.Context,o Options)(Snapshot,error){
    p,ok:=specs[o.Provider];if !ok{return Snapshot{},errors.New("unsupported provider")}
    if o.Provider!="aws"&&(strings.TrimSpace(o.Token)==""||strings.ContainsAny(o.Token,"\r\n")){return Snapshot{},errors.New("provider access token required via environment")}
    s:=Snapshot{Schema:Schema,Provider:o.Provider,Check:p.Check,Topic:p.Topic,ResourceSHA256:hash([]byte(o.Provider+":"+strings.ToLower(o.Resource))),Freshness:"UNKNOWN",Observations:map[string]string{},Notice:Notice}
    prov:=[]provenance{}
    get:=func(endpoint string,dest any)error{v,e:=c.get(ctx,endpoint,o.Token,dest);if e==nil{prov=append(prov,v)};return e}
    set:=func(k string,v *bool)error{value,e:=truth(v);if e==nil{s.Observations[k]=value};return e}
    switch o.Provider{
    case "github":
        if !repoName.MatchString(o.Resource){return Snapshot{},errors.New("resource must be owner/repository")}
        for _,part:=range strings.Split(o.Resource,"/"){if part=="."||part==".."{return Snapshot{},errors.New("invalid repository")}}
        prefix:="https://api.github.com/repos/"+o.Resource
        var m struct{ FullName string `json:"full_name"`; DefaultBranch string `json:"default_branch"`; Archived *bool `json:"archived"`; Disabled *bool `json:"disabled"` }
        if e:=get(prefix,&m);e!=nil{return Snapshot{},e}
        if !strings.EqualFold(m.FullName,o.Resource)||m.DefaultBranch==""||len(m.DefaultBranch)>255||m.DefaultBranch=="."||m.DefaultBranch==".."{return Snapshot{},errors.New("repository identity or branch mismatch")}
        var b struct{Name string `json:"name"`; Protected *bool `json:"protected"`}
        if e:=get(prefix+"/branches/"+url.PathEscape(m.DefaultBranch),&b);e!=nil{return Snapshot{},e}
        if b.Name!=m.DefaultBranch{return Snapshot{},errors.New("branch identity mismatch")}
        for k,v:=range map[string]*bool{"protected":b.Protected,"archived":m.Archived,"disabled":m.Disabled}{if e:=set(k,v);e!=nil{return Snapshot{},e}}
    case "entra":
        if !uuid.MatchString(o.Resource){return Snapshot{},errors.New("resource must be tenant UUID")}
        var org struct{Value []struct{ID string `json:"id"`} `json:"value"`; Next string `json:"@odata.nextLink"`}
        if e:=get("https://graph.microsoft.com/v1.0/organization?$select=id",&org);e!=nil{return Snapshot{},e}
        if len(org.Value)!=1||org.Next!=""||!strings.EqualFold(org.Value[0].ID,o.Resource){return Snapshot{},errors.New("tenant identity mismatch or incomplete response")}
        var auth struct{Default struct{Allowed *bool `json:"allowedToCreateApps"`} `json:"defaultUserRolePermissions"`}
        if e:=get("https://graph.microsoft.com/v1.0/policies/authorizationPolicy?$select=defaultUserRolePermissions",&auth);e!=nil{return Snapshot{},e}
        if e:=set("allowed_to_create_apps",auth.Default.Allowed);e!=nil{return Snapshot{},e}
    case "azure":
        if !uuid.MatchString(o.Resource){return Snapshot{},errors.New("resource must be subscription UUID")}
        id:="/subscriptions/"+o.Resource+"/providers/Microsoft.Security/pricings/VirtualMachines"
        var a struct{ID string `json:"id"`; Properties struct{Tier string `json:"pricingTier"`} `json:"properties"`}
        if e:=get("https://management.azure.com"+id+"?api-version=2024-01-01",&a);e!=nil{return Snapshot{},e}
        if !strings.EqualFold(a.ID,id){return Snapshot{},errors.New("subscription or pricing identity mismatch")}
        s.Observations["pricing_tier"]=a.Properties.Tier
    case "gcp":
        if !projectNumber.MatchString(o.Resource){return Snapshot{},errors.New("resource must be project number")}
        var g struct{Name string `json:"name"`; State string `json:"state"`}
        if e:=get("https://cloudresourcemanager.googleapis.com/v3/projects/"+o.Resource,&g);e!=nil{return Snapshot{},e}
        if g.Name!="projects/"+o.Resource{return Snapshot{},errors.New("project identity mismatch")}
        s.Observations["state"]=g.State
    case "aws":
        if !accountNumber.MatchString(o.Resource)||!commercialRegion.MatchString(o.Region)||strings.HasPrefix(o.Region,"us-gov-")||!filepath.IsAbs(o.AWSCLI){return Snapshot{},errors.New("AWS requires account number, commercial region and absolute trusted AWS CLI path")}
        // AWS CLI supplies SigV4 and its own approved credential provider.
        // No shell, arbitrary command, resource URL or token argument.
        common:=[]string{"--region",o.Region,"--output","json","--no-cli-pager","--no-cli-auto-prompt"}
        run:=func(service,operation,endpoint string,args ...string)([]byte,error){
            all:=append([]string{service,operation,"--endpoint-url",endpoint},common...)
            all=append(all,args...)
            return c.runAWS(ctx,o.AWSCLI,all...)
        }
        b,e:=run("sts","get-caller-identity","https://sts."+o.Region+".amazonaws.com");if e!=nil{return Snapshot{},e}
        var ident struct{Account string `json:"Account"`}
        if json.Unmarshal(b,&ident)!=nil||ident.Account!=o.Resource{return Snapshot{},errors.New("AWS account identity mismatch")}
        prov=append(prov,provenance{hash:hash(b)})
        b,e=run("s3control","get-public-access-block","https://s3-control."+o.Region+".amazonaws.com","--account-id",o.Resource);if e!=nil{return Snapshot{},e}
        var a struct{Config struct{BlockACL *bool `json:"BlockPublicAcls"`; IgnoreACL *bool `json:"IgnorePublicAcls"`; BlockPolicy *bool `json:"BlockPublicPolicy"`; Restrict *bool `json:"RestrictPublicBuckets"`} `json:"PublicAccessBlockConfiguration"`}
        if json.Unmarshal(b,&a)!=nil{return Snapshot{},errors.New("AWS response malformed")}
        prov=append(prov,provenance{hash:hash(b)})
        for k,v:=range map[string]*bool{"block_public_acls":a.Config.BlockACL,"ignore_public_acls":a.Config.IgnoreACL,"block_public_policy":a.Config.BlockPolicy,"restrict_public_buckets":a.Config.Restrict}{if e=set(k,v);e!=nil{return Snapshot{},e}}
    }
    at:=c.now().UTC();s.RetrievedAt=at.Format(time.RFC3339)
    allFresh:=len(prov)>0;var earliest time.Time
    for _,v:=range prov{s.ResponseSHA256=append(s.ResponseSHA256,v.hash);if !v.fresh||at.Sub(v.date)>5*time.Minute||at.Sub(v.date)< -30*time.Second{allFresh=false};if earliest.IsZero()||v.date.Before(earliest){earliest=v.date}}
    if allFresh{s.Freshness="HTTP_DATE_WITHIN_WINDOW";s.SourceDate=earliest.UTC().Format(time.RFC3339)}
    if err:=Validate(s);err!=nil{return Snapshot{},err}
    return s,nil
}

type boundedBuffer struct{ bytes.Buffer }
func (b *boundedBuffer)Write(p []byte)(int,error){if len(p)>MaxResponse-b.Len(){return 0,errors.New("AWS output exceeds limit")};return b.Buffer.Write(p)}
func runAWS(ctx context.Context,path string,args ...string)([]byte,error){
    cmd:=exec.CommandContext(ctx,path,args...)
    var out boundedBuffer
    cmd.Stdout=&out;cmd.Stderr=io.Discard
    env:=[]string{}
    for _,v:=range os.Environ(){k:=strings.ToUpper(strings.SplitN(v,"=",2)[0]);if k=="AWS_IGNORE_CONFIGURED_ENDPOINT_URLS"||strings.HasPrefix(k,"AWS_ENDPOINT_URL")||k=="AWS_PAGER"||k=="AWS_CLI_AUTO_PROMPT"{continue};env=append(env,v)}
    cmd.Env=append(env,"AWS_IGNORE_CONFIGURED_ENDPOINT_URLS=true","AWS_PAGER=","AWS_CLI_AUTO_PROMPT=off")
    if err:=cmd.Run();err!=nil{return nil,errors.New("AWS read failed; verify approved CLI, permissions and account")}
    return out.Bytes(),nil
}
func Collect(ctx context.Context,o Options)(Snapshot,error){
    ctx,cancel:=context.WithTimeout(ctx,45*time.Second);defer cancel()
    c:=client{http:fixedHTTPClient(),now:time.Now,runAWS:runAWS}
    return c.collect(ctx,o)
}
