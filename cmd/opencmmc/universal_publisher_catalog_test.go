package main

import (
    "bytes"
    "net/http"
    "net/http/httptest"
    "net/url"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestPinnedCSFInventoryAndReviewBoundary(t *testing.T){
    u:=testUI(t)
    if err:=u.startUniversal(universalPost("/universal/start",url.Values{"framework":{"nist-csf","pci"}}));err!=nil{t.Fatal(err)}
    before,err:=u.readUniversal();if err!=nil{t.Fatal(err)}
    counts:=map[string]int{}
    for _,c:=range publisherCSF{counts[strings.Split(c.Reference,".")[0]]++}
    for key,n:=range map[string]int{"GV":31,"ID":21,"PR":22,"DE":11,"RS":13,"RC":8}{if counts[key]!=n{t.Fatalf("%s: %d",key,counts[key])}}
    if len(publisherCSF)!=106||len(publisherCSFDigest)!=64{t.Fatal("unexpected publisher inventory")}
    if _,ok:=csfCriterion("ID.BE-01");ok{t.Fatal("withdrawn category included")}
    if _,ok:=csfCriterion("DE.AE-01");ok{t.Fatal("withdrawn subcategory included")}
    values:=url.Values{"framework":{"nist-csf"},"approved":{"yes"}}
    if err=u.importPublisherCSF(universalPost("/universal/publisher-csf",values));err!=nil{t.Fatal(err)}
    ws,err:=u.readUniversal();if err!=nil{t.Fatal(err)}
    if len(ws.Requirements)!=len(before.Requirements)+106{t.Fatal("starter records replaced or inventory incomplete")}
    var item universalRequirement
    for _,r:=range ws.Requirements{if r.Reference=="PR.AA-01"{item=r}}
    if item.ID==""||item.Origin!="PUBLISHER_CATALOG"||item.Decision!="NOT_REVIEWED"||publisherTopicConfirmed(item){t.Fatal("publisher criteria must remain unreviewed")}
    bad:=item;bad.Title="modified publisher statement"
    if validatePublisherCriterion(bad)==nil{t.Fatal("modified publisher statement accepted")}
    bad=item;bad.CatalogSHA256=strings.Repeat("0",64)
    if validatePublisherCriterion(bad)==nil{t.Fatal("unbound publisher digest accepted")}
    bad=item;bad.Topic="safety"
    if validatePublisherCriterion(bad)==nil{t.Fatal("unreviewed topic change accepted")}
    path:=filepath.Join(u.root,"universal-compliance","workspace.json")
    raw,err:=os.ReadFile(path);if err!=nil{t.Fatal(err)}
    if err=u.importPublisherCSF(universalPost("/universal/publisher-csf",values));err!=nil{t.Fatal(err)}
    again,err:=os.ReadFile(path);if err!=nil||!bytes.Equal(raw,again){t.Fatal("reimport changed existing inventory")}
    topic:=url.Values{"framework":{"nist-csf"},"requirement":{item.ID},"topic":{"access"},"topic_decision":{"CONFIRMED"},"role":{"Synthetic reviewer"},"rationale":{"Synthetic local association review"},"approved":{"yes"}}
    review:=url.Values{"framework":{"nist-csf"},"requirement":{item.ID},"decision":{"REVIEWED_SUPPORTING"},"reviewer":{"Synthetic reviewer"},"rationale":{"Synthetic requirement review"}}
    if err=u.reviewUniversal(universalPost("/universal/review",review));err==nil{t.Fatal("unconfirmed topic accepted")}
    if err=u.reviewPublisherTopic(universalPost("/universal/topic-review",topic));err!=nil{t.Fatal(err)}
    ws,err=u.readUniversal();if err!=nil{t.Fatal(err)}
    if inv:=csfInventory(ws);inv.LoadedSubcategories!=106||inv.TopicConfirmed!=1||inv.TopicChallenged!=0{t.Fatalf("unexpected inventory: %+v",inv)}
    if err=u.reviewUniversal(universalPost("/universal/review",review));err==nil{t.Fatal("topic confirmation substituted for evidence")}
    review.Set("decision","GAP")
    if err=u.reviewUniversal(universalPost("/universal/review",review));err!=nil{t.Fatal(err)}
    topic.Set("topic","safety")
    if err=u.reviewPublisherTopic(universalPost("/universal/topic-review",topic));err==nil{t.Fatal("reviewed criterion topic reassigned")}
    topic.Set("topic","access");topic.Set("topic_decision","CHALLENGED")
    if err=u.reviewPublisherTopic(universalPost("/universal/topic-review",topic));err!=nil{t.Fatal(err)}
    p,err:=u.buildUniversalPage(httptest.NewRequest(http.MethodGet,"/universal/report?framework=nist-csf",nil));if err!=nil{t.Fatal(err)}
    for _,v:=range p.Requirements{if v.ID==item.ID&&(v.Decision!="GAP"||v.CurrentStatus!="TOPIC_REVIEW_REQUIRED"){t.Fatal("challenge concealed prior gap or current uncertainty")}}
    for _,f:=range []string{"nist-csf","pci"}{
        out:=httptest.NewRecorder()
        if err=u.universalHandler(out,httptest.NewRequest(http.MethodGet,"/universal/report?framework="+f+"&format=json",nil));err!=nil{t.Fatal(err)}
        has:=strings.Contains(out.Body.String(),"publisher_inventory")
        if has!=(f=="nist-csf"){t.Fatal("publisher report isolation failed")}
    }
    out:=httptest.NewRecorder()
    if err=u.universalHandler(out,httptest.NewRequest(http.MethodGet,"/universal?framework=nist-csf",nil));err!=nil{t.Fatal(err)}
    if !strings.Contains(out.Body.String(),"106 / 106")||!strings.Contains(out.Body.String(),"Save topic review"){t.Fatal("catalog or topic UI absent")}
}
func TestPublisherCatalogCollisionAtomic(t *testing.T){
    u:=testUI(t)
    if err:=u.startUniversal(universalPost("/universal/start",url.Values{"framework":{"nist-csf"}}));err!=nil{t.Fatal(err)}
    if err:=u.addUniversalRequirement(universalPost("/universal/requirement",url.Values{"framework":{"nist-csf"},"edition":{publisherCSFEdition},"reference":{"PR.AA-01"},"title":{"Customer record"},"topic":{"access"}}));err!=nil{t.Fatal(err)}
    path:=filepath.Join(u.root,"universal-compliance","workspace.json")
    raw,err:=os.ReadFile(path);if err!=nil{t.Fatal(err)}
    if err=u.importPublisherCSF(universalPost("/universal/publisher-csf",url.Values{"framework":{"nist-csf"},"approved":{"yes"}}));err==nil{t.Fatal("customer record overwritten")}
    again,err:=os.ReadFile(path);if err!=nil||!bytes.Equal(raw,again){t.Fatal("partial inventory saved")}
}
