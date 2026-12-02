package main

import (
    "context"
    "errors"
    "flag"
    "fmt"
    "io"
    "os"

    "github.com/blocksifrdev/OpenCMMC/internal/evidencecollect"
)

func collectEvidenceCommand(args []string,out io.Writer)error{
    fs:=flag.NewFlagSet("collect-evidence",flag.ContinueOnError);fs.SetOutput(io.Discard)
    provider:=fs.String("provider","","github, entra, azure, gcp or aws")
    resource:=fs.String("resource","","approved resource identifier")
    region:=fs.String("region","","AWS commercial region")
    awsCLI:=fs.String("aws-cli","","absolute path to trusted AWS CLI v2")
    dest:=fs.String("out","","new JSON file on approved encrypted storage")
    approved:=fs.Bool("approved",false,"confirm authorized read and approved local storage")
    if err:=fs.Parse(args);err!=nil{return err}
    if fs.NArg()!=0||!*approved||*dest==""||*resource==""{return errors.New("explicit --approved, --resource and new --out required")}
    key:=map[string]string{"github":"GITHUB_TOKEN","entra":"OPEN_CMMC_ENTRA_TOKEN","azure":"OPEN_CMMC_AZURE_TOKEN","gcp":"OPEN_CMMC_GCP_TOKEN"}[*provider]
    token:="";if key!=""{token=os.Getenv(key)}
    s,err:=evidencecollect.Collect(context.Background(),evidencecollect.Options{Provider:*provider,Resource:*resource,Token:token,Region:*region,AWSCLI:*awsCLI});if err!=nil{return err}
    b,err:=evidencecollect.Marshal(s);if err!=nil{return err}
    f,err:=os.OpenFile(*dest,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if err!=nil{return errors.New("cannot create new observation file")}
    keep:=false;defer func(){if !keep{_ = os.Remove(*dest)}}()
    _,err=f.Write(b);if err==nil{err=f.Sync()};if e:=f.Close();err==nil{err=e};if err!=nil{return errors.New("cannot persist observation")}
    keep=true
    fmt.Fprintln(out,"Observation saved. Import into the approved local evidence library; no review or compliance decision was changed.")
    return nil
}
