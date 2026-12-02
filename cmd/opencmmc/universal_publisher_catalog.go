package main

import (
    "encoding/json"
    "errors"
    "net/http"
    "strings"
    "time"
)

// Publisher statements are copied from the pinned NIST OSCAL source.
// Suggested topics are local planning hints, not publisher mappings.
const publisherCSFEdition = "CSF 2.0 (2024)"
const publisherCSFVersion = "OSCAL content 1.2.1 (2026-10-22)"
const publisherCSFSource = "https://github.com/usnistgov/oscal-content/blob/f0de6d8d8c059d374f15e0ae07508d82e370fc1d/nist.gov/CSF/v2.0/json/NIST_CSF_v2.0_catalog.json"
const publisherCSFBlob = "c808a0b30f9d8726e3e5309df7d16ef6e2857b7e"
const publisherCSFCommit = "f0de6d8d8c059d374f15e0ae07508d82e370fc1d"
type publisherCriterion struct { Reference, Category, Statement, SuggestedTopic string }
var publisherCSF = []publisherCriterion{
    {"GV.OC-01", "GV.OC", "The organizational mission is understood and informs cybersecurity risk management", "scope"},
    {"GV.OC-02", "GV.OC", "Internal and external stakeholders are understood, and their needs and expectations regarding cybersecurity risk management are understood and considered", "scope"},
    {"GV.OC-03", "GV.OC", "Legal, regulatory, and contractual requirements regarding cybersecurity - including privacy and civil liberties obligations - are understood and managed", "scope"},
    {"GV.OC-04", "GV.OC", "Critical objectives, capabilities, and services that external stakeholders depend on or expect from the organization are understood and communicated", "scope"},
    {"GV.OC-05", "GV.OC", "Outcomes, capabilities, and services that the organization depends on are understood and communicated", "scope"},
    {"GV.OV-01", "GV.OV", "Cybersecurity risk management strategy outcomes are reviewed to inform and adjust strategy and direction", "review"},
    {"GV.OV-02", "GV.OV", "The cybersecurity risk management strategy is reviewed and adjusted to ensure coverage of organizational requirements and risks", "review"},
    {"GV.OV-03", "GV.OV", "Organizational cybersecurity risk management performance is evaluated and reviewed for adjustments needed", "review"},
    {"GV.PO-01", "GV.PO", "Policy for managing cybersecurity risks is established based on organizational context, cybersecurity strategy, and priorities and is communicated and enforced", "review"},
    {"GV.PO-02", "GV.PO", "Policy for managing cybersecurity risks is reviewed, updated, communicated, and enforced to reflect changes in requirements, threats, technology, and organizational mission", "review"},
    {"GV.RM-01", "GV.RM", "Risk management objectives are established and agreed to by organizational stakeholders", "risk"},
    {"GV.RM-02", "GV.RM", "Risk appetite and risk tolerance statements are established, communicated, and maintained", "risk"},
    {"GV.RM-03", "GV.RM", "Cybersecurity risk management activities and outcomes are included in enterprise risk management processes", "risk"},
    {"GV.RM-04", "GV.RM", "Strategic direction that describes appropriate risk response options is established and communicated", "risk"},
    {"GV.RM-05", "GV.RM", "Lines of communication across the organization are established for cybersecurity risks, including risks from suppliers and other third parties", "risk"},
    {"GV.RM-06", "GV.RM", "A standardized method for calculating, documenting, categorizing, and prioritizing cybersecurity risks is established and communicated", "risk"},
    {"GV.RM-07", "GV.RM", "Strategic opportunities (i.e., positive risks) are characterized and are included in organizational cybersecurity risk discussions", "risk"},
    {"GV.RR-01", "GV.RR", "Organizational leadership is responsible and accountable for cybersecurity risk and fosters a culture that is risk-aware, ethical, and continually improving", "ownership"},
    {"GV.RR-02", "GV.RR", "Roles, responsibilities, and authorities related to cybersecurity risk management are established, communicated, understood, and enforced", "ownership"},
    {"GV.RR-03", "GV.RR", "Adequate resources are allocated commensurate with the cybersecurity risk strategy, roles, responsibilities, and policies", "ownership"},
    {"GV.RR-04", "GV.RR", "Cybersecurity is included in human resources practices", "ownership"},
    {"GV.SC-01", "GV.SC", "A cybersecurity supply chain risk management program, strategy, objectives, policies, and processes are established and agreed to by organizational stakeholders", "suppliers"},
    {"GV.SC-02", "GV.SC", "Cybersecurity roles and responsibilities for suppliers, customers, and partners are established, communicated, and coordinated internally and externally", "suppliers"},
    {"GV.SC-03", "GV.SC", "Cybersecurity supply chain risk management is integrated into cybersecurity and enterprise risk management, risk assessment, and improvement processes", "suppliers"},
    {"GV.SC-04", "GV.SC", "Suppliers are known and prioritized by criticality", "suppliers"},
    {"GV.SC-05", "GV.SC", "Requirements to address cybersecurity risks in supply chains are established, prioritized, and integrated into contracts and other types of agreements with suppliers and other relevant third parties", "suppliers"},
    {"GV.SC-06", "GV.SC", "Planning and due diligence are performed to reduce risks before entering into formal supplier or other third-party relationships", "suppliers"},
    {"GV.SC-07", "GV.SC", "The risks posed by a supplier, their products and services, and other third parties are understood, recorded, prioritized, assessed, responded to, and monitored over the course of the relationship", "suppliers"},
    {"GV.SC-08", "GV.SC", "Relevant suppliers and other third parties are included in incident planning, response, and recovery activities", "suppliers"},
    {"GV.SC-09", "GV.SC", "Supply chain security practices are integrated into cybersecurity and enterprise risk management programs, and their performance is monitored throughout the technology product and service life cycle", "suppliers"},
    {"GV.SC-10", "GV.SC", "Cybersecurity supply chain risk management plans include provisions for activities that occur after the conclusion of a partnership or service agreement", "suppliers"},
    {"ID.AM-01", "ID.AM", "Inventories of hardware managed by the organization are maintained", "scope"},
    {"ID.AM-02", "ID.AM", "Inventories of software, services, and systems managed by the organization are maintained", "scope"},
    {"ID.AM-03", "ID.AM", "Representations of the organization's authorized network communication and internal and external network data flows are maintained", "scope"},
    {"ID.AM-04", "ID.AM", "Inventories of services provided by suppliers are maintained", "scope"},
    {"ID.AM-05", "ID.AM", "Assets are prioritized based on classification, criticality, resources, and impact on the mission", "scope"},
    {"ID.AM-07", "ID.AM", "Inventories of data and corresponding metadata for designated data types are maintained", "scope"},
    {"ID.AM-08", "ID.AM", "Systems, hardware, software, services, and data are managed throughout their life cycles", "scope"},
    {"ID.IM-01", "ID.IM", "Improvements are identified from evaluations", "review"},
    {"ID.IM-02", "ID.IM", "Improvements are identified from security tests and exercises, including those done in coordination with suppliers and relevant third parties", "review"},
    {"ID.IM-03", "ID.IM", "Improvements are identified from execution of operational processes, procedures, and activities", "review"},
    {"ID.IM-04", "ID.IM", "Incident response plans and other cybersecurity plans that affect operations are established, communicated, maintained, and improved", "review"},
    {"ID.RA-01", "ID.RA", "Vulnerabilities in assets are identified, validated, and recorded", "risk"},
    {"ID.RA-02", "ID.RA", "Cyber threat intelligence is received from information sharing forums and sources", "risk"},
    {"ID.RA-03", "ID.RA", "Internal and external threats to the organization are identified and recorded", "risk"},
    {"ID.RA-04", "ID.RA", "Potential impacts and likelihoods of threats exploiting vulnerabilities are identified and recorded", "risk"},
    {"ID.RA-05", "ID.RA", "Threats, vulnerabilities, likelihoods, and impacts are used to understand inherent risk and inform risk response prioritization", "risk"},
    {"ID.RA-06", "ID.RA", "Risk responses are chosen, prioritized, planned, tracked, and communicated", "risk"},
    {"ID.RA-07", "ID.RA", "Changes and exceptions are managed, assessed for risk impact, recorded, and tracked", "risk"},
    {"ID.RA-08", "ID.RA", "Processes for receiving, analyzing, and responding to vulnerability disclosures are established", "risk"},
    {"ID.RA-09", "ID.RA", "The authenticity and integrity of hardware and software are assessed prior to acquisition and use", "risk"},
    {"ID.RA-10", "ID.RA", "Critical suppliers are assessed prior to acquisition", "risk"},
    {"PR.AA-01", "PR.AA", "Identities and credentials for authorized users, services, and hardware are managed by the organization", "access"},
    {"PR.AA-02", "PR.AA", "Identities are proofed and bound to credentials based on the context of interactions", "access"},
    {"PR.AA-03", "PR.AA", "Users, services, and hardware are authenticated", "access"},
    {"PR.AA-04", "PR.AA", "Identity assertions are protected, conveyed, and verified", "access"},
    {"PR.AA-05", "PR.AA", "Access permissions, entitlements, and authorizations are defined in a policy, managed, enforced, and reviewed, and incorporate the principles of least privilege and separation of duties", "access"},
    {"PR.AA-06", "PR.AA", "Physical access to assets is managed, monitored, and enforced commensurate with risk", "access"},
    {"PR.AT-01", "PR.AT", "Personnel are provided with awareness and training so that they possess the knowledge and skills to perform general tasks with cybersecurity risks in mind", "training"},
    {"PR.AT-02", "PR.AT", "Individuals in specialized roles are provided with awareness and training so that they possess the knowledge and skills to perform relevant tasks with cybersecurity risks in mind", "training"},
    {"PR.DS-01", "PR.DS", "The confidentiality, integrity, and availability of data-at-rest are protected", "data"},
    {"PR.DS-02", "PR.DS", "The confidentiality, integrity, and availability of data-in-transit are protected", "data"},
    {"PR.DS-10", "PR.DS", "The confidentiality, integrity, and availability of data-in-use are protected", "data"},
    {"PR.DS-11", "PR.DS", "Backups of data are created, protected, maintained, and tested", "data"},
    {"PR.IR-01", "PR.IR", "Networks and environments are protected from unauthorized logical access and usage", "recovery"},
    {"PR.IR-02", "PR.IR", "The organization's technology assets are protected from environmental threats", "recovery"},
    {"PR.IR-03", "PR.IR", "Mechanisms are implemented to achieve resilience requirements in normal and adverse situations", "recovery"},
    {"PR.IR-04", "PR.IR", "Adequate resource capacity to ensure availability is maintained", "recovery"},
    {"PR.PS-01", "PR.PS", "Configuration management practices are established and applied", "change"},
    {"PR.PS-02", "PR.PS", "Software is maintained, replaced, and removed commensurate with risk", "change"},
    {"PR.PS-03", "PR.PS", "Hardware is maintained, replaced, and removed commensurate with risk", "change"},
    {"PR.PS-04", "PR.PS", "Log records are generated and made available for continuous monitoring", "change"},
    {"PR.PS-05", "PR.PS", "Installation and execution of unauthorized software are prevented", "change"},
    {"PR.PS-06", "PR.PS", "Secure software development practices are integrated, and their performance is monitored throughout the software development life cycle", "change"},
    {"DE.AE-02", "DE.AE", "Potentially adverse events are analyzed to better understand associated activities", "monitor"},
    {"DE.AE-03", "DE.AE", "Information is correlated from multiple sources", "monitor"},
    {"DE.AE-04", "DE.AE", "The estimated impact and scope of adverse events are understood", "monitor"},
    {"DE.AE-06", "DE.AE", "Information on adverse events is provided to authorized staff and tools", "monitor"},
    {"DE.AE-07", "DE.AE", "Cyber threat intelligence and other contextual information are integrated into the analysis", "monitor"},
    {"DE.AE-08", "DE.AE", "Incidents are declared when adverse events meet the defined incident criteria", "monitor"},
    {"DE.CM-01", "DE.CM", "Networks and network services are monitored to find potentially adverse events", "monitor"},
    {"DE.CM-02", "DE.CM", "The physical environment is monitored to find potentially adverse events", "monitor"},
    {"DE.CM-03", "DE.CM", "Personnel activity and technology usage are monitored to find potentially adverse events", "monitor"},
    {"DE.CM-06", "DE.CM", "External service provider activities and services are monitored to find potentially adverse events", "monitor"},
    {"DE.CM-09", "DE.CM", "Computing hardware and software, runtime environments, and their data are monitored to find potentially adverse events", "monitor"},
    {"RS.AN-03", "RS.AN", "Analysis is performed to establish what has taken place during an incident and the root cause of the incident", "incident"},
    {"RS.AN-06", "RS.AN", "Actions performed during an investigation are recorded, and the records' integrity and provenance are preserved", "incident"},
    {"RS.AN-07", "RS.AN", "Incident data and metadata are collected, and their integrity and provenance are preserved", "incident"},
    {"RS.AN-08", "RS.AN", "An incident's magnitude is estimated and validated", "incident"},
    {"RS.CO-02", "RS.CO", "Internal and external stakeholders are notified of incidents", "incident"},
    {"RS.CO-03", "RS.CO", "Information is shared with designated internal and external stakeholders", "incident"},
    {"RS.MA-01", "RS.MA", "The incident response plan is executed in coordination with relevant third parties once an incident is declared", "incident"},
    {"RS.MA-02", "RS.MA", "Incident reports are triaged and validated", "incident"},
    {"RS.MA-03", "RS.MA", "Incidents are categorized and prioritized", "incident"},
    {"RS.MA-04", "RS.MA", "Incidents are escalated or elevated as needed", "incident"},
    {"RS.MA-05", "RS.MA", "The criteria for initiating incident recovery are applied", "incident"},
    {"RS.MI-01", "RS.MI", "Incidents are contained", "incident"},
    {"RS.MI-02", "RS.MI", "Incidents are eradicated", "incident"},
    {"RC.CO-03", "RC.CO", "Recovery activities and progress in restoring operational capabilities are communicated to designated internal and external stakeholders", "recovery"},
    {"RC.CO-04", "RC.CO", "Public updates on incident recovery are shared using approved methods and messaging", "recovery"},
    {"RC.RP-01", "RC.RP", "The recovery portion of the incident response plan is executed once initiated from the incident response process", "recovery"},
    {"RC.RP-02", "RC.RP", "Recovery actions are selected, scoped, prioritized, and performed", "recovery"},
    {"RC.RP-03", "RC.RP", "The integrity of backups and other restoration assets is verified before using them for restoration", "recovery"},
    {"RC.RP-04", "RC.RP", "Critical mission functions and cybersecurity risk management are considered to establish post-incident operational norms", "recovery"},
    {"RC.RP-05", "RC.RP", "The integrity of restored assets is verified, systems and services are restored, and normal operating status is confirmed", "recovery"},
    {"RC.RP-06", "RC.RP", "The end of incident recovery is declared based on criteria, and incident-related documentation is completed", "recovery"},
}
var publisherCSFDigest = func() string {
    // Fingerprint the embedded projection, not the upstream OSCAL file.
    b,err:=json.Marshal(publisherCSF)
    if err!=nil{panic(err)}
    return snapshotDigest(b)
}()
type publisherInventory struct {
    Framework, Edition, Version, Source, SourceCommit, SourceGitBlob, ProjectionSHA256 string
    ActiveSubcategories, LoadedSubcategories, TopicConfirmed, TopicChallenged int
    Notice string
}
func csfInventory(ws universalWorkspace) publisherInventory {
    p:=publisherInventory{Framework:"nist-csf",Edition:publisherCSFEdition,Version:publisherCSFVersion,Source:publisherCSFSource,SourceCommit:publisherCSFCommit,SourceGitBlob:publisherCSFBlob,ProjectionSHA256:publisherCSFDigest,ActiveSubcategories:len(publisherCSF),Notice:"Pinned publisher inventory; withdrawn categories and subcategories excluded. Topic suggestions are OpenCMMC planning hints, not NIST mappings. No legal applicability, independent mapping assurance or compliance score."}
    for _,r:=range ws.Requirements{
        if r.Origin!="PUBLISHER_CATALOG"{continue}
        p.LoadedSubcategories++
        if r.TopicReview!=nil {
            switch r.TopicReview.Decision{case "CONFIRMED":p.TopicConfirmed++;case "CHALLENGED":p.TopicChallenged++}
        }
    }
    return p
}
func csfCriterion(ref string)(publisherCriterion,bool){
    for _,c:=range publisherCSF{if c.Reference==ref{return c,true}}
    return publisherCriterion{},false
}
type universalTopicReview struct {
    Decision string `json:"decision"`
    Role string `json:"role"`
    Rationale string `json:"rationale"`
    At string `json:"at"`
}
func validatePublisherCriterion(r universalRequirement)error{
    if r.Origin!="PUBLISHER_CATALOG"{
        if r.CatalogSource!=""||r.TopicReview!=nil{return errors.New("unexpected publisher source or topic review")}
        return nil
    }
    c,ok:=csfCriterion(r.Reference)
    if !ok||r.Framework!="nist-csf"||r.Edition!=publisherCSFEdition||r.Title!=c.Statement||r.CatalogSource!=publisherCSFSource||r.CatalogSHA256!=publisherCSFDigest{return errors.New("publisher criterion differs from pinned inventory")}
    if r.TopicReview==nil {
        if r.Topic!=c.SuggestedTopic||len(r.Evidence)>0||r.Decision=="REVIEWED_SUPPORTING"{return errors.New("publisher topic review required before evidence linkage")}
        return nil
    }
    tr:=r.TopicReview
    if (tr.Decision!="CONFIRMED"&&tr.Decision!="CHALLENGED")||!universalText(tr.Role,120)||!universalText(tr.Rationale,1000){return errors.New("invalid local topic review")}
    if _,err:=time.Parse(time.RFC3339,tr.At);err!=nil{return errors.New("invalid topic review timestamp")}
    return nil
}
func publisherTopicConfirmed(r universalRequirement)bool {
    return r.Origin!="PUBLISHER_CATALOG" || (r.TopicReview!=nil&&r.TopicReview.Decision=="CONFIRMED")
}
func (u *localUI) importPublisherCSF(r *http.Request)error{
    if r.FormValue("framework")!="nist-csf"||r.FormValue("approved")!="yes"{return errors.New("confirm CSF catalog import")}
    ws,err:=u.readUniversal();if err!=nil{return err}
    selected:=false;for _,f:=range ws.Frameworks{if f=="nist-csf"{selected=true}}
    if !selected{return errors.New("select NIST CSF first")}
    present:=map[string]universalRequirement{}
    for _,item:=range ws.Requirements{if item.Framework=="nist-csf"&&strings.EqualFold(item.Edition,publisherCSFEdition){present[strings.ToUpper(item.Reference)]=item}}
    for _,c:=range publisherCSF{
        if old,ok:=present[c.Reference];ok{
            if old.Origin!="PUBLISHER_CATALOG"{return errors.New("existing customer criterion conflicts with publisher inventory; preserve existing work")}
            continue
        }
        if len(ws.Requirements)>=universalMaxRequirements{return errors.New("requirement count limit")}
        id,err:=universalNewID();if err!=nil{return err}
        ws.Requirements=append(ws.Requirements,universalRequirement{ID:id,Framework:"nist-csf",Edition:publisherCSFEdition,Reference:c.Reference,Title:c.Statement,Topic:c.SuggestedTopic,Origin:"PUBLISHER_CATALOG",CatalogSHA256:publisherCSFDigest,CatalogSource:publisherCSFSource,Decision:"NOT_REVIEWED"})
    }
    return u.saveUniversal(ws)
}
func (u *localUI) reviewPublisherTopic(r *http.Request)error{
    ws,err:=u.readUniversal();if err!=nil{return err}
    for i:=range ws.Requirements{
        item:=&ws.Requirements[i]
        if item.ID!=r.FormValue("requirement")||item.Framework!=r.FormValue("framework"){continue}
        if item.Origin!="PUBLISHER_CATALOG"{return errors.New("not a publisher criterion")}
        topic:=r.FormValue("topic")
        if _,ok:=sharedByID(topic);!ok{return errors.New("unknown topic")}
        if topic!=item.Topic&&(item.Decision!="NOT_REVIEWED"||len(item.Evidence)>0){return errors.New("cannot change the topic of a reviewed criterion; preserve its review")}
        if r.FormValue("approved")!="yes"{return errors.New("confirm local association review; not independent assurance")}
        item.Topic=topic
        item.TopicReview=&universalTopicReview{Decision:r.FormValue("topic_decision"),Role:strings.TrimSpace(r.FormValue("role")),Rationale:strings.TrimSpace(r.FormValue("rationale")),At:time.Now().UTC().Format(time.RFC3339)}
        return u.saveUniversal(ws)
    }
    return errors.New("unknown publisher criterion")
}
