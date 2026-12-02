package main

import (
    "testing"
    "strings"
    "github.com/blocksifrdev/OpenCMMC/internal/cmmc"
)

func TestConciergeGuideCoverage(t *testing.T) {
    for _,level:=range []int{1,2} {
        w,err:=cmmc.NewWorkspace(level,"Synthetic guide coverage")
        if err!=nil {t.Fatal(err)}
        for _,c:=range w.Controls {
            g:=guideFor(c.ID)
            if g.Title=="" || g.Action=="" || g.Evidence=="" || !strings.Contains(g.Source,func()string{if level==2{return c.ID};return "("+strings.TrimPrefix(c.ID,"FAR-52.204-21-b.1.")+")"}()) {
                t.Errorf("missing guide or source for %s",c.ID)
            }
        }
    }
    if g:=guideFor("unknown");g.Title!=""{t.Fatal("unknown requirement must not receive invented guidance")}
}
