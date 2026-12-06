package main

// Learning suggestions are authored practice guidance, not normative controls,
// assessment decisions, certification credit, or a promise of Academy access.
type universalLearningPath struct {
    Exercise, Output, Module, Lab string
}
var universalLearningPaths = map[string]universalLearningPath{
    "scope":{"Inventory three fictional systems; identify an owner and boundary for each.","A synthetic scope and inventory.","mod-compliance","lab-compliance"},
    "ownership":{"Assign fictional requester, approver and operator roles; identify conflicts.","A responsibility matrix.","mod-authority","lab-authority"},
    "risk":{"Compare two fictional actions by impact and define a safe limit.","A risk treatment decision and impact budget.","mod-impact","lab-impact-budget"},
    "access":{"Compare a fictional approved access list to actual sample permissions; identify one mismatch.","An access review and proposed next step.","mod-authority","lab-nhi"},
    "data":{"Classify three fictional data types and decide which transfers require approval.","A data handling decision.","mod-impact","lab-impact-budget"},
    "change":{"Review a synthetic configuration change; identify impact and required approvals.","A change proposal with verification steps.","mod-cortextrace","lab-cortextrace"},
    "monitor":{"Compare two synthetic configuration snapshots and explain an unexpected change.","A documented observation and reassessment plan.","mod-receipts","lab-compliance"},
    "incident":{"Walk through a fictional alert; decide who may contain it and what approval is needed.","An escalation and containment plan.","mod-authority","lab-execution-request"},
    "recovery":{"Restore a fictional workspace from a test backup; compare the restored bytes.","A recovery test record.","mod-compliance","lab-compliance"},
    "suppliers":{"Compare a fictional supplier's requested permissions with its contracted purpose.","A supplier scope review.","mod-authority","lab-authority"},
    "training":{"Create a fictional role-based exercise and define a way to assess understanding.","A training plan with acceptance criteria.","mod-compliance","lab-compliance"},
    "review":{"Compare a fictional review to its evidence and record uncertainty separately.","An evidence review and improvement plan.","mod-compliance","lab-compliance"},
    "privacy":{"Review a fictional data-processing request; identify purpose and unnecessary data.","A minimized processing proposal.","mod-impact","lab-impact-budget"},
    "quality":{"Define acceptance criteria for a fictional workflow and evaluate a sample result.","A process quality record.","mod-compliance","lab-compliance"},
    "ai":{"Build a fictional agent action request and decide what authority it needs.","A scoped action request and decision.","mod-authority","lab-execution-request"},
    "finance":{"Model a fictional payment request with a limit and independent approval.","An impact budget and approval plan.","mod-impact","lab-impact-budget"},
    "safety":{"Model a fictional proposed action with a safety constraint and escalation route.","A hazard review and escalation record.","mod-impact","lab-impact-budget"},
}
func learningForTopic(id string) universalLearningPath {return universalLearningPaths[id]}
