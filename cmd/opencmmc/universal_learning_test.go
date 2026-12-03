package main

import (
    "strings"
    "testing"
)

func TestUniversalLearningPathCoverage(t *testing.T){
    if len(universalLearningPaths)!=len(sharedControls){t.Fatal("learning topic coverage mismatch")}
    modules:=map[string]bool{"mod-compliance":true,"mod-authority":true,"mod-impact":true,"mod-cortextrace":true,"mod-receipts":true}
    labs:=map[string]bool{"lab-compliance":true,"lab-authority":true,"lab-impact-budget":true,"lab-nhi":true,"lab-cortextrace":true,"lab-execution-request":true}
    for _,c:=range sharedControls{
        p:=learningForTopic(c.ID)
        if !strings.Contains(p.Exercise,"fictional")&&!strings.Contains(p.Exercise,"synthetic"){t.Fatalf("%s lacks practice boundary",c.ID)}
        if p.Output==""||!modules[p.Module]||!labs[p.Lab]{t.Fatalf("%s missing learning path",c.ID)}
    }
}
