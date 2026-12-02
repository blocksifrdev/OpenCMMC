package main

import (
    "errors"
    "reflect"
    "time"

    "github.com/blocksifrdev/OpenCMMC/internal/evidencecollect"
)

// The normalized snapshot is bound to the stored evidence digest. It remains
// customer-supplied, unsigned evidence, not a provider attestation.
func validateProviderMetadata(e universalEvidence) error {
    if e.ProviderSnapshot == nil {return nil}
    s:=*e.ProviderSnapshot
    b,err:=evidencecollect.Marshal(s)
    if err!=nil||snapshotDigest(b)!=e.SHA256||s.Topic!=e.Topic||s.RetrievedAt!=e.CapturedAt{return errors.New("provider metadata does not match evidence binding")}
    return nil
}

type providerDriftSummary struct {
    ChangedEvidence, UncertainEvidence, AffectedReviews, AffectedFrameworks int
    Notice string
}
const providerChanged="PROVIDER_CHANGE_REVIEW_REQUIRED"
const providerUncertain="PROVIDER_SOURCE_UNCERTAIN"

// Only compare the same provider, check and resource fingerprint. Historical
// changes remain relevant even if a later observation returns to the old value.
// A damaged newer observation or conflicting same-time values cannot be treated
// as evidence of a current configuration.
func providerDrift(ws universalWorkspace, integrity map[string]string)(map[string]string,providerDriftSummary){
    flags:=map[string]string{}
    summary:=providerDriftSummary{Notice:"Compares imported unsigned observations only. Not continuous source verification, proof of enforcement, or authorization to change infrastructure."}
    for _,old:=range ws.Evidence{
        a:=old.ProviderSnapshot
        if a==nil{continue}
        at,err:=time.Parse(time.RFC3339,a.RetrievedAt);if err!=nil{flags[old.ID]=providerUncertain;continue}
        for _,newer:=range ws.Evidence{
            b:=newer.ProviderSnapshot
            if b==nil||old.ID==newer.ID||a.Provider!=b.Provider||a.Check!=b.Check||a.ResourceSHA256!=b.ResourceSHA256{continue}
            bt,err:=time.Parse(time.RFC3339,b.RetrievedAt);if err!=nil{flags[old.ID]=providerUncertain;continue}
            if bt.Before(at){continue}
            different:=!reflect.DeepEqual(a.Observations,b.Observations)
            if integrity[newer.ID]!="INTEGRITY_MATCH"||(bt.Equal(at)&&different){flags[old.ID]=providerUncertain;continue}
            if bt.After(at)&&different&&flags[old.ID]!=providerUncertain{flags[old.ID]=providerChanged}
        }
    }
    for _,f:=range flags{if f==providerChanged{summary.ChangedEvidence++}else{summary.UncertainEvidence++}}
    reviews,frameworks:=map[string]bool{},map[string]bool{}
    for _,r:=range ws.Requirements{for _,id:=range r.Evidence{if flags[id]!=""{reviews[r.ID]=true;frameworks[r.Framework]=true}}}
    summary.AffectedReviews=len(reviews);summary.AffectedFrameworks=len(frameworks)
    return flags,summary
}
func providerReviewStatus(r universalRequirement,flags map[string]string)string{
    result:=""
    for _,id:=range r.Evidence{if flags[id]==providerUncertain{return providerUncertain};if flags[id]==providerChanged{result=providerChanged}}
    return result
}
