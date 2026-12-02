package main

import (
    "bytes"
    "time"
    "errors"
    "fmt"
    "html/template"
    "net/http"
    "strings"

    "github.com/blocksifrdev/OpenCMMC/internal/cmmc"
)

// Explanatory content only. Does not amend the baseline or assessment logic.
type localGuide struct { Title, Meaning, Action, Evidence, Source string }
var localGuides = map[string]localGuide{
	"FAR-52.204-21-b.1.i": {"Who is allowed to use your systems?", "Restrict system access to approved people, processes and devices.", "Compare approved identities and devices with actual access.", "Access list and documented permission review.", "FAR 52.204-21(b)(1)(i); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.ii": {"What is each person allowed to do?", "Limit system functions to those approved for the person or process.", "Review roles and permissions against job duties.", "Role matrix and permission test.", "FAR 52.204-21(b)(1)(ii); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.iii": {"Which outside systems can connect?", "Check and limit external system connections and use.", "Identify outside devices and services, then review permitted connections.", "Connection inventory and approved access rules.", "FAR 52.204-21(b)(1)(iii); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.iv": {"What information can be made public?", "Control information posted to public systems.", "Review the process for approving public content.", "Publication procedure and review records.", "FAR 52.204-21(b)(1)(iv); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.v": {"Can you identify who or what is connecting?", "Identify users, processes and devices.", "Review how identities are assigned and tracked.", "Identity inventory and device registration records.", "FAR 52.204-21(b)(1)(v); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.vi": {"How do you confirm an identity?", "Verify identities before allowing access.", "Review authentication configuration and test an approved scenario.", "Authentication settings and test observations.", "FAR 52.204-21(b)(1)(vi); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.vii": {"What happens to old storage devices?", "Protect information when media is discarded or reused.", "Review how approved sanitization or destruction is performed.", "Media disposal procedures and completion records.", "FAR 52.204-21(b)(1)(vii); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.viii": {"Who can enter protected areas?", "Restrict physical access to systems and their operating environments.", "Review access permissions for relevant facilities and equipment.", "Approved access roster and physical security review.", "FAR 52.204-21(b)(1)(viii); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.ix": {"How are visitors and physical access managed?", "Manage visitors, access logs and physical access devices.", "Review visitor escort procedures, entry logs and key or badge controls.", "Visitor procedure and authorized access records.", "FAR 52.204-21(b)(1)(ix); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.x": {"How is network traffic protected?", "Monitor and protect communications at external and key internal boundaries.", "Review boundary controls and authorized traffic flows.", "Network diagram and boundary-rule review.", "FAR 52.204-21(b)(1)(x); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.xi": {"Are public-facing systems separated?", "Separate publicly accessible components from internal networks.", "Review network segmentation and approved traffic paths.", "Network layout and segmentation test observations.", "FAR 52.204-21(b)(1)(xi); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.xii": {"How do you fix security flaws?", "Identify, report and correct system flaws in a timely manner.", "Review vulnerability and patch handling against your approved process.", "Patch records and remediation history.", "FAR 52.204-21(b)(1)(xii); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.xiii": {"How do you protect against malicious code?", "Provide malicious-code protection at appropriate system locations.", "Review coverage and configuration of approved protective tools.", "Protection inventory and configuration review.", "FAR 52.204-21(b)(1)(xiii); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.xiv": {"Is protection kept up to date?", "Keep malicious-code protection current.", "Check how updates are applied and monitored.", "Update settings and recent update records.", "FAR 52.204-21(b)(1)(xiv); acquisition.gov/far/52.204-21"},
	"FAR-52.204-21-b.1.xv": {"Are scans performed when needed?", "Use periodic scanning and real-time scanning of externally sourced files.", "Review scheduled scans and approved file-scanning behavior.", "Scan configuration and recent test or scan records.", "FAR 52.204-21(b)(1)(xv); acquisition.gov/far/52.204-21"},
    "3.1.1": {"Who is allowed to use your systems?", "Restrict access to authorized users, processes and devices or other systems.", "Compare approved identities and devices with actual access.", "Access inventory and a documented access review.", "NIST SP 800-171 Rev. 2, 3.1.1"},
}
// Draft explanatory guidance, keyed to the pinned Rev. 2 requirement index.
// This is not the normative requirement or the assessment-objective catalog.
// Independent content review remains required.
var level2Guides = map[string]localGuide{
	"3.1.2": {"Who can use each function?", "", "Compare permitted tasks with actual user roles.", "Role matrix and access test.", "NIST SP 800-171 Rev. 2, 3.1.2 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.3": {"Where may controlled information travel?", "", "Identify approved information paths and review transfer controls.", "Data-flow diagram and transfer authorization records.", "NIST SP 800-171 Rev. 2, 3.1.3 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.4": {"Are sensitive duties separated?", "", "Check that one person cannot perform incompatible duties without oversight.", "Role assignments and separation-of-duties review.", "NIST SP 800-171 Rev. 2, 3.1.4 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.5": {"Does everyone have only the permissions they need?", "", "Review privileged accounts and security-function access.", "Account inventory and privilege review.", "NIST SP 800-171 Rev. 2, 3.1.5 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.6": {"Do staff use ordinary accounts for ordinary work?", "", "Check that routine activity uses non-administrative roles.", "Account configuration and role-use review.", "NIST SP 800-171 Rev. 2, 3.1.6 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.7": {"Are privileged actions restricted and recorded?", "", "Test that ordinary accounts cannot perform approved administrative functions, and review administrative logs.", "Privilege test and sanitized audit record.", "NIST SP 800-171 Rev. 2, 3.1.7 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.8": {"What happens after repeated failed sign-ins?", "", "Review failed-login restrictions and authorized test results.", "Authentication policy and lockout test.", "NIST SP 800-171 Rev. 2, 3.1.8 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.9": {"Are users told about security and privacy rules?", "", "Review notices against the applicable controlled-information rules.", "Sign-in notice and approved policy.", "NIST SP 800-171 Rev. 2, 3.1.9 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.10": {"Does an idle screen hide and protect information?", "", "Check session locking and screen masking.", "Idle-session settings and observed test.", "NIST SP 800-171 Rev. 2, 3.1.10 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.11": {"When does an unused session end?", "", "Review defined termination conditions and test them.", "Session policy and termination observation.", "NIST SP 800-171 Rev. 2, 3.1.11 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.12": {"How are remote connections supervised?", "", "Review authorized remote sessions and monitoring controls.", "Remote-access inventory and sanitized session logs.", "NIST SP 800-171 Rev. 2, 3.1.12 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.13": {"Are remote conversations encrypted?", "", "Review confidentiality protections for authorized remote sessions.", "Remote-access configuration and encryption review.", "NIST SP 800-171 Rev. 2, 3.1.13 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.14": {"Do remote users enter through approved gateways?", "", "Map remote access paths and verify they use managed control points.", "Gateway inventory and connection-flow review.", "NIST SP 800-171 Rev. 2, 3.1.14 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.15": {"Who may perform sensitive actions remotely?", "", "Review explicit authorization for remote privileged commands and security information.", "Approval records and remote-administration settings.", "NIST SP 800-171 Rev. 2, 3.1.15 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.16": {"Who approves wireless connections?", "", "Review wireless access approval before connection.", "Wireless approval record and access settings.", "NIST SP 800-171 Rev. 2, 3.1.16 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.17": {"Are wireless connections protected?", "", "Review wireless authentication and encryption configuration.", "Wireless security settings and approved test.", "NIST SP 800-171 Rev. 2, 3.1.17 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.18": {"Which mobile devices may connect?", "", "Review mobile connection rules and enforcement.", "Device inventory and access policy.", "NIST SP 800-171 Rev. 2, 3.1.18 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.19": {"Is controlled information protected on mobile devices?", "", "Review encryption coverage on applicable portable computing platforms.", "Encryption inventory and verification records.", "NIST SP 800-171 Rev. 2, 3.1.19 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.20": {"Which outside systems may connect or be used?", "", "Identify and review authorized external system use and connection limits.", "External-system inventory and connection controls.", "NIST SP 800-171 Rev. 2, 3.1.20 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.21": {"Can portable storage be used on outside systems?", "", "Review restrictions on portable media used with external systems.", "Media policy and enforcement observations.", "NIST SP 800-171 Rev. 2, 3.1.21 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.1.22": {"Can controlled information appear on public systems?", "", "Review approvals and controls for public-facing information.", "Publication workflow and content review.", "NIST SP 800-171 Rev. 2, 3.1.22 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.2.1": {"Do people understand the security risks of their work?", "", "Review awareness content for managers, administrators and users.", "Training materials and participation records.", "NIST SP 800-171 Rev. 2, 3.2.1 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.2.2": {"Can staff perform their assigned security duties?", "", "Review role-specific security training and completion.", "Role training matrix and completion records.", "NIST SP 800-171 Rev. 2, 3.2.2 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.2.3": {"Can staff recognize and report insider threats?", "", "Review training on warning signs and safe reporting routes.", "Awareness material and training records.", "NIST SP 800-171 Rev. 2, 3.2.3 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.3.1": {"Are important security events recorded and retained?", "", "Review audit coverage and retention against investigation needs.", "Logging settings and approved sample records.", "NIST SP 800-171 Rev. 2, 3.3.1 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.3.2": {"Can actions be traced to the right person?", "", "Review individual identity attribution in audit records.", "Unique account policy and sample audit trace.", "NIST SP 800-171 Rev. 2, 3.3.2 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.3.3": {"Are logged events kept relevant?", "", "Review the process for updating what is logged.", "Logging review records and event configuration.", "NIST SP 800-171 Rev. 2, 3.3.3 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.3.4": {"Will someone know if logging stops?", "", "Review and test alerts for audit-process failures.", "Alert configuration and test record.", "NIST SP 800-171 Rev. 2, 3.3.4 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.3.5": {"Can records from different systems support investigations?", "", "Review event correlation and investigation workflow.", "Correlation procedure and synthetic investigation record.", "NIST SP 800-171 Rev. 2, 3.3.5 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.3.6": {"Can staff produce useful audit reports when needed?", "", "Test filtering, summarization and reporting on approved logs.", "Sample generated report and test notes.", "NIST SP 800-171 Rev. 2, 3.3.6 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.3.7": {"Do system clocks agree?", "", "Review synchronization against an authoritative time source.", "Time settings and synchronization check.", "NIST SP 800-171 Rev. 2, 3.3.7 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.3.8": {"Are audit records and tools protected?", "", "Review who can view, alter or delete logging data and tools.", "Audit access controls and permission review.", "NIST SP 800-171 Rev. 2, 3.3.8 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.3.9": {"Who can manage audit logging?", "", "Review the limited set of privileged log administrators.", "Logging administrator roster and role settings.", "NIST SP 800-171 Rev. 2, 3.3.9 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.4.1": {"Do you know what is installed and configured?", "", "Maintain approved configuration baselines and inventories across system life cycles.", "Asset inventory and baseline records.", "NIST SP 800-171 Rev. 2, 3.4.1 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.4.2": {"Are secure settings defined and enforced?", "", "Review approved product settings and actual configurations.", "Hardening baseline and configuration review.", "NIST SP 800-171 Rev. 2, 3.4.2 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.4.3": {"Are changes tracked and approved?", "", "Review change history and approval records.", "Change tickets and approval trail.", "NIST SP 800-171 Rev. 2, 3.4.3 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.4.4": {"Do changes receive security review before implementation?", "", "Review documented impact analysis before changes.", "Change risk review and implementation record.", "NIST SP 800-171 Rev. 2, 3.4.4 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.4.5": {"Who is allowed to change systems?", "", "Review approved physical and logical access restrictions for changes.", "Change-access policy and permissions.", "NIST SP 800-171 Rev. 2, 3.4.5 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.4.6": {"Are only essential features enabled?", "", "Compare enabled functions against necessary system capabilities.", "Configuration baseline and service inventory.", "NIST SP 800-171 Rev. 2, 3.4.6 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.4.7": {"Are unnecessary programs and services restricted?", "", "Review unused ports, protocols, programs and functions.", "Service inventory and approved restrictions.", "NIST SP 800-171 Rev. 2, 3.4.7 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.4.8": {"Can unauthorized software run?", "", "Review an approved application deny-list or allow-list approach and its enforcement.", "Application-control policy and test.", "NIST SP 800-171 Rev. 2, 3.4.8 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.4.9": {"Can users install software without oversight?", "", "Review user installation restrictions and monitoring.", "Installation policy and approved activity records.", "NIST SP 800-171 Rev. 2, 3.4.9 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.5.1": {"Can you identify who or what connects?", "", "Review identifiers for users, processes and devices.", "Identity and device inventory.", "NIST SP 800-171 Rev. 2, 3.5.1 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.5.2": {"Are identities verified before access?", "", "Review authentication of users, processes and devices.", "Authentication configuration and test notes.", "NIST SP 800-171 Rev. 2, 3.5.2 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.5.3": {"Where is multifactor authentication required?", "", "Review coverage for local and network privileged access and network ordinary-account access.", "MFA coverage inventory and approved test.", "NIST SP 800-171 Rev. 2, 3.5.3 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.5.4": {"Can captured login information be reused?", "", "Review protections against replay on network authentication.", "Authentication architecture and approved review.", "NIST SP 800-171 Rev. 2, 3.5.4 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.5.5": {"Can old identifiers be reassigned too soon?", "", "Review the required non-reuse period for identifiers.", "Identity lifecycle policy and history.", "NIST SP 800-171 Rev. 2, 3.5.5 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.5.6": {"Are inactive identities disabled?", "", "Review inactivity limits and deactivation records.", "Account lifecycle settings and audit record.", "NIST SP 800-171 Rev. 2, 3.5.6 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.5.7": {"Are new passwords sufficiently different and complex?", "", "Review the applicable complexity and character-change rules.", "Password policy and approved test.", "NIST SP 800-171 Rev. 2, 3.5.7 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.5.8": {"Can users reuse recent passwords?", "", "Review the configured password history rule.", "Password history settings and test notes.", "NIST SP 800-171 Rev. 2, 3.5.8 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.5.9": {"Must temporary passwords be changed immediately?", "", "Review first-login password replacement.", "Temporary-account procedure and test.", "NIST SP 800-171 Rev. 2, 3.5.9 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.5.10": {"Are passwords protected when stored and sent?", "", "Review cryptographic protection without exposing credentials.", "Authentication architecture and protected-storage review.", "NIST SP 800-171 Rev. 2, 3.5.10 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.5.11": {"Are login secrets hidden on screen?", "", "Check that authentication feedback does not expose secrets.", "Approved observation of login behavior.", "NIST SP 800-171 Rev. 2, 3.5.11 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.6.1": {"Can the organization respond when something goes wrong?", "", "Review preparation, detection, analysis, containment, recovery and user response.", "Incident response plan and exercise record.", "NIST SP 800-171 Rev. 2, 3.6.1 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.6.2": {"Are incidents recorded and reported to the right people?", "", "Review incident tracking and designated reporting routes.", "Incident register and reporting procedure.", "NIST SP 800-171 Rev. 2, 3.6.2 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.6.3": {"Has the response process been tested?", "", "Review exercises and lessons learned.", "Exercise report and corrective actions.", "NIST SP 800-171 Rev. 2, 3.6.3 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.7.1": {"Is system maintenance performed?", "", "Review scheduled and completed maintenance.", "Maintenance schedule and completion records.", "NIST SP 800-171 Rev. 2, 3.7.1 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.7.2": {"Are maintenance tools and personnel controlled?", "", "Review approved tools, methods and authorized staff.", "Maintenance authorization and tool inventory.", "NIST SP 800-171 Rev. 2, 3.7.2 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.7.3": {"Is controlled information removed before offsite maintenance?", "", "Review sanitization before affected equipment leaves approved boundaries.", "Offsite maintenance procedure and sanitization record.", "NIST SP 800-171 Rev. 2, 3.7.3 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.7.4": {"Are maintenance tools checked for malware?", "", "Review screening of diagnostic and test media before use.", "Media-check procedure and approved scan record.", "NIST SP 800-171 Rev. 2, 3.7.4 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.7.5": {"Are remote maintenance sessions protected and ended?", "", "Review MFA for external remote maintenance and termination after work.", "Remote-maintenance settings and session record.", "NIST SP 800-171 Rev. 2, 3.7.5 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.7.6": {"Are unauthorized maintenance workers supervised?", "", "Review supervision arrangements for staff without required authorization.", "Supervision record and maintenance approval.", "NIST SP 800-171 Rev. 2, 3.7.6 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.8.1": {"Is sensitive paper and digital media stored safely?", "", "Review physical custody and secure storage for controlled-information media.", "Storage procedure and access inventory.", "NIST SP 800-171 Rev. 2, 3.8.1 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.8.2": {"Who may access controlled information on media?", "", "Review authorized access to affected paper and digital media.", "Custody policy and permission records.", "NIST SP 800-171 Rev. 2, 3.8.2 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.8.3": {"Is media cleaned or destroyed before disposal?", "", "Review approved sanitization or destruction of affected media.", "Disposal procedure and completion records.", "NIST SP 800-171 Rev. 2, 3.8.3 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.8.4": {"Are required markings applied to media?", "", "Review markings and distribution restrictions for controlled information.", "Marking procedure and synthetic examples.", "NIST SP 800-171 Rev. 2, 3.8.4 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.8.5": {"Is media tracked during transport?", "", "Review custody and access protection outside controlled areas.", "Transport procedure and custody logs.", "NIST SP 800-171 Rev. 2, 3.8.5 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.8.6": {"Is transported digital media protected?", "", "Review cryptographic or alternative physical protection for transported media.", "Transport safeguards and verification notes.", "NIST SP 800-171 Rev. 2, 3.8.6 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.8.7": {"Is removable media use controlled?", "", "Review restrictions and enforcement on removable devices.", "Media policy and approved device settings.", "NIST SP 800-171 Rev. 2, 3.8.7 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.8.8": {"Can unidentified portable devices be used?", "", "Check that storage without an identifiable owner is prohibited.", "Device ownership inventory and enforcement review.", "NIST SP 800-171 Rev. 2, 3.8.8 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.8.9": {"Are stored backups kept confidential?", "", "Review access and confidentiality controls at backup storage locations.", "Backup security settings and access review.", "NIST SP 800-171 Rev. 2, 3.8.9 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.9.1": {"Are people screened before access is authorized?", "", "Review screening before access to systems containing controlled information.", "Approved screening procedure and completion record without personal details.", "NIST SP 800-171 Rev. 2, 3.9.1 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.9.2": {"Is access protected when people leave or change roles?", "", "Review timely account, device and access changes during transfers and departures.", "Offboarding procedure and sanitized access removal record.", "NIST SP 800-171 Rev. 2, 3.9.2 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.10.1": {"Who can physically reach the equipment?", "", "Review authorized physical access to facilities, systems and operating areas.", "Access roster and physical security review.", "NIST SP 800-171 Rev. 2, 3.10.1 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.10.2": {"Are facilities and supporting equipment protected and monitored?", "", "Review facility monitoring and protection arrangements.", "Facility security procedure and test record.", "NIST SP 800-171 Rev. 2, 3.10.2 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.10.3": {"Are visitors escorted and monitored?", "", "Review visitor supervision rules and evidence of operation.", "Visitor policy and sanitized logs.", "NIST SP 800-171 Rev. 2, 3.10.3 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.10.4": {"Is physical access recorded?", "", "Review physical-entry logging and retention.", "Access log procedure and approved sample record.", "NIST SP 800-171 Rev. 2, 3.10.4 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.10.5": {"Who controls keys, badges and access devices?", "", "Review issuance, return and revocation of physical access devices.", "Access-device inventory and lifecycle records.", "NIST SP 800-171 Rev. 2, 3.10.5 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.10.6": {"Are alternate work locations protected?", "", "Review safeguards for controlled information at approved remote workplaces.", "Alternate-site policy and authorized review.", "NIST SP 800-171 Rev. 2, 3.10.6 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.11.1": {"Are risks reviewed regularly?", "", "Review risks to people, assets and operations from affected systems and information.", "Risk assessment and review schedule.", "NIST SP 800-171 Rev. 2, 3.11.1 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.11.2": {"Are vulnerabilities checked when needed?", "", "Review periodic scans and scans triggered by relevant new vulnerabilities.", "Authorized scan schedule and sanitized results.", "NIST SP 800-171 Rev. 2, 3.11.2 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.11.3": {"Are vulnerabilities fixed according to risk?", "", "Review prioritization and remediation based on risk findings.", "Remediation register and closure evidence.", "NIST SP 800-171 Rev. 2, 3.11.3 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.12.1": {"Are security controls periodically assessed for effectiveness?", "", "Review planned and completed assessments and their conclusions.", "Assessment plan and approved results.", "NIST SP 800-171 Rev. 2, 3.12.1 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.12.2": {"Is there a plan to correct identified gaps?", "", "Review corrective-action ownership, plans and implementation.", "Action plan and remediation records.", "NIST SP 800-171 Rev. 2, 3.12.2 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.12.3": {"Are controls monitored between assessments?", "", "Review ongoing monitoring and response to changes.", "Monitoring plan and review records.", "NIST SP 800-171 Rev. 2, 3.12.3 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.12.4": {"Is there an accurate system security plan?", "", "Review system boundaries, environments, implementation and interconnections, and update periodically.", "Approved system security plan and revision history.", "NIST SP 800-171 Rev. 2, 3.12.4 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.13.1": {"How are network boundaries protected?", "", "Review traffic monitoring, control and protection at external and key internal boundaries.", "Network diagram and approved rule review.", "NIST SP 800-171 Rev. 2, 3.13.1 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.13.2": {"Is security part of system design and development?", "", "Review security engineering and design practices.", "Design reviews and secure development records.", "NIST SP 800-171 Rev. 2, 3.13.2 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.13.3": {"Are ordinary user and management functions separated?", "", "Review management interfaces and access separation.", "Architecture and administrative-access review.", "NIST SP 800-171 Rev. 2, 3.13.3 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.13.4": {"Can shared resources leak information?", "", "Review protections against unintended or unauthorized transfers through shared resources.", "Isolation design and authorized test observations.", "NIST SP 800-171 Rev. 2, 3.13.4 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.13.5": {"Are public-facing systems separated from internal networks?", "", "Review subnetworks and segregation of publicly accessible components.", "Network diagram and segmentation review.", "NIST SP 800-171 Rev. 2, 3.13.5 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.13.6": {"Is network traffic blocked unless approved?", "", "Review default-deny rules and explicitly permitted exceptions.", "Firewall rule set and approved test.", "NIST SP 800-171 Rev. 2, 3.13.6 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.13.7": {"Can a remote device bypass the approved connection?", "", "Review controls preventing simultaneous external network connections during remote access.", "Remote-access configuration and authorized test.", "NIST SP 800-171 Rev. 2, 3.13.7 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.13.8": {"Is controlled information protected in transit?", "", "Review confidentiality safeguards for transmitted data, including applicable physical alternatives.", "Transmission design and protection review.", "NIST SP 800-171 Rev. 2, 3.13.8 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.13.9": {"Are network sessions ended appropriately?", "", "Review connection termination when sessions end or exceed inactivity limits.", "Session timeout settings and test.", "NIST SP 800-171 Rev. 2, 3.13.9 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.13.10": {"How are encryption keys managed?", "", "Review key creation, storage, use, rotation and retirement as applicable.", "Key management policy and nonsecret lifecycle records.", "NIST SP 800-171 Rev. 2, 3.13.10 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.13.11": {"Is required cryptography FIPS-validated?", "", "Review validated cryptographic modules used for confidentiality protection.", "Module certificate references and configuration review.", "NIST SP 800-171 Rev. 2, 3.13.11 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.13.12": {"Can collaboration devices activate remotely without notice?", "", "Review restrictions on remote activation and visible in-use indications.", "Device settings and approved test observation.", "NIST SP 800-171 Rev. 2, 3.13.12 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.13.13": {"Is mobile code use controlled?", "", "Review policies and monitoring for code delivered to systems.", "Mobile-code policy and execution controls.", "NIST SP 800-171 Rev. 2, 3.13.13 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.13.14": {"Are internet voice technologies controlled?", "", "Review approved VoIP systems and monitoring.", "Voice-system inventory and security settings.", "NIST SP 800-171 Rev. 2, 3.13.14 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.13.15": {"Can communication sessions be trusted?", "", "Review protections that establish session authenticity.", "Protocol configuration and approved test.", "NIST SP 800-171 Rev. 2, 3.13.15 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.13.16": {"Is stored controlled information kept confidential?", "", "Review storage confidentiality protections across the authorized boundary.", "Storage protection inventory and configuration review.", "NIST SP 800-171 Rev. 2, 3.13.16 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.14.1": {"Are flaws identified and fixed promptly?", "", "Review flaw reporting and timely remediation.", "Patch records and remediation history.", "NIST SP 800-171 Rev. 2, 3.14.1 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.14.2": {"Are systems protected from malicious code?", "", "Review protection at designated locations.", "Protection inventory and configuration review.", "NIST SP 800-171 Rev. 2, 3.14.2 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.14.3": {"Does someone monitor security alerts and advisories?", "", "Review alert sources and the process for acting on relevant advisories.", "Advisory tracking and action records.", "NIST SP 800-171 Rev. 2, 3.14.3 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.14.4": {"Are malware protections kept current?", "", "Review update handling when new releases are available.", "Update settings and update history.", "NIST SP 800-171 Rev. 2, 3.14.4 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.14.5": {"Are systems and incoming files scanned?", "", "Review periodic scans and real-time scans of externally sourced files.", "Scan settings and approved test records.", "NIST SP 800-171 Rev. 2, 3.14.5 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.14.6": {"Can the organization detect attacks?", "", "Review monitoring of systems and incoming and outgoing traffic.", "Monitoring design and synthetic alert test.", "NIST SP 800-171 Rev. 2, 3.14.6 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
	"3.14.7": {"Can unauthorized system use be identified?", "", "Review how prohibited activity is detected and investigated.", "Usage policy and approved detection records.", "NIST SP 800-171 Rev. 2, 3.14.7 (January 2021 update); doi.org/10.6028/NIST.SP.800-171r2"},
}
func guideFor(id string) localGuide {
    if g,ok:=localGuides[id];ok{return g}
    return level2Guides[id]
}

type localEvidenceLink struct {Control, Objective string}
type localEvidenceRecord struct {
    Path, SHA256, CapturedAt, Label, OriginalLabel string
    Links []localEvidenceLink
    Conflict bool
}
// The existing workspace references are the source of truth. No separate
// metadata file or migration is required, so existing snapshots remain valid.
func (u *localUI) collectEvidenceRecords() ([]localEvidenceRecord,error) {
    state,err:=u.state();if err!=nil{return nil,err}
    out:=[]localEvidenceRecord{}
    index:=map[string]int{}
    add:=func(path,digest,at,label,control,objective string){
        i,found:=index[path]
        if !found {
            i=len(out);index[path]=i
            display:=label;if display=="" {display=fmt.Sprintf("Evidence %d",i+1)}
            out=append(out,localEvidenceRecord{Path:path,SHA256:digest,CapturedAt:at,Label:display,OriginalLabel:label})
        }
        if out[i].SHA256!=digest || out[i].CapturedAt!=at {out[i].Conflict=true}
        out[i].Links=append(out[i].Links,localEvidenceLink{control,objective})
    }
    switch state.Mode {
    case "basic":
        ws,e:=u.readBasic();if e!=nil{return nil,e}
        for _,c:=range ws.Controls {for _,v:=range c.Evidence {add(v.Path,v.SHA256,v.CapturedAt,v.Label,c.ID,"")}}
    case "objectives":
        ws,e:=u.readObjectives();if e!=nil{return nil,e}
        for _,c:=range ws.Controls {for _,o:=range c.Objectives {for _,v:=range o.Evidence {add(v.Path,v.SHA256,v.CapturedAt,v.Label,c.ID,o.ID)}}}
    }
    return out,nil
}
// Reuse is an explicit authenticated relationship, not an assessment decision.
// Recheck the referenced local bytes before linking; never accept a new path or
// digest from the browser, and never copy the file or elevate readiness.
func (u *localUI) reuseEvidence(r *http.Request) error {
    path:=r.FormValue("evidence")
    all,err:=u.collectEvidenceRecords();if err!=nil{return err}
    var chosen *localEvidenceRecord
    for i:=range all{if all[i].Path==path{chosen=&all[i];break}}
    if chosen==nil || chosen.Conflict{return errors.New("existing evidence is unavailable or has conflicting metadata")}
    if !snapshotIsFileName("evidence/"+chosen.Path){return errors.New("existing evidence has an unsafe file reference")}
    b,err:=snapshotReadFile(u.root,"evidence/"+chosen.Path,maxUIEvidence);if err!=nil{return err}
    if snapshotDigest(b)!=chosen.SHA256{return errors.New("existing evidence fingerprint does not match")}
    state,err:=u.state();if err!=nil{return err}
    control,objective:=r.FormValue("control"),r.FormValue("objective")
    if state.Mode=="basic" && objective=="" {
        ws,e:=u.readBasic();if e!=nil{return e}
        for i:=range ws.Controls {c:=&ws.Controls[i];if c.ID!=control{continue}
            for _,v:=range c.Evidence{if v.Path==chosen.Path{return errors.New("evidence already linked to this requirement")}}
            c.Evidence=append(c.Evidence,cmmc.Evidence{Label:chosen.OriginalLabel,Path:chosen.Path,SHA256:chosen.SHA256,CapturedAt:chosen.CapturedAt})
            if e=cmmc.ValidatedWorkspace(ws);e!=nil{return e}
            return uiWriteJSON(u.root+"/requirements.json",ws)
        }
    }
    if state.Mode=="objectives" {
        ws,e:=u.readObjectives();if e!=nil{return e}
        for i:=range ws.Controls{c:=&ws.Controls[i];if c.ID!=control{continue}
            for j:=range c.Objectives{o:=&c.Objectives[j];if o.ID!=objective{continue}
                for _,v:=range o.Evidence{if v.Path==chosen.Path{return errors.New("evidence already linked to this objective")}}
                o.Evidence=append(o.Evidence,cmmc.ObjectiveEvidence{Label:chosen.OriginalLabel,Path:chosen.Path,SHA256:chosen.SHA256,CapturedAt:chosen.CapturedAt})
                if e=cmmc.ValidateObjectiveWorkspace(ws);e!=nil{return e}
                return uiWriteJSON(u.root+"/objectives.json",ws)
            }
        }
    }
    return errors.New("unknown evidence destination")
}

func (u *localUI) showWorkError(w http.ResponseWriter,r *http.Request,err error) {
    message:="OpenCMMC could not complete this request. Reopen your workspace to check its current state before trying again."
    reason:=err.Error()
    switch {
    case strings.Contains(reason,"reviewer and rationale required"),strings.Contains(reason,"requires reviewer"),strings.Contains(reason,"requires reviewer identification"):
        message="Please provide the reviewer name and an explanation of the finding, then try again."
    case strings.Contains(reason,"assessment method required"):
        message="Choose how the finding was reviewed: examine, interview or test."
    case strings.Contains(reason,"approved encrypted storage"):
        message="Choose an approved encrypted download location and confirm it before creating a backup."
    case strings.Contains(reason,"snapshot total size exceeds"),strings.Contains(reason,"snapshot file is unsafe or too large"):
        message="This workspace cannot be backed up in the browser within its safe size and file limits. Stop OpenCMMC and follow the packaged backup instructions."
    case strings.Contains(reason,"evidence label exceeds"):
        message="Please shorten the evidence name to 120 bytes or fewer."
    case strings.Contains(reason,"exceeds 10 MiB"):
        message="This file is larger than 10 MiB. Choose a smaller approved evidence file."
    case strings.Contains(reason,"already linked"):
        message="This evidence is already linked here. You do not need to add another copy."
    case strings.Contains(reason,"workspace already exists"):
        message="Your existing workspace is protected. For another assessment, use a separate approved data directory."
    case strings.Contains(reason,"fingerprint does not match"):
        message="This file no longer matches its recorded fingerprint. Review the original evidence before linking it."
    case strings.Contains(reason,"cannot replace a workspace"):
        message="Your recorded reviews are protected. Do not replace the objective catalog over existing decisions."
    }
    w.Header().Set("Content-Type","text/html; charset=utf-8")
    w.WriteHeader(http.StatusBadRequest)
    _=localWorkErrorHTML.Execute(w,message)
}

var localWorkErrorHTML=template.Must(template.New("work-error").Parse(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>OpenCMMC | Let's get you back on track</title><style>body{font:16px/1.6 system-ui,sans-serif;background:#f6f3eb;color:#20211e;margin:30px auto;max-width:680px;padding:20px}main{background:white;padding:24px;border-radius:12px}` + openCMMCTheme + `</style></head><body>` + openCMMCRecoveryHeader + `<main class="recovery-page"><h1>Let's get you back on track.</h1><p>{{.}}</p><p><a href="/">Return to your workspace</a></p><p>Keep your local assessment folder. Never share credentials, private access URLs or real evidence in public support requests.</p></main></body></html>`))

var localReportHTML=template.Must(template.New("readiness-report").Parse(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>OpenCMMC | Your readiness report</title><style>body{font:16px/1.55 system-ui,sans-serif;color:#20211e;background:#f6f3eb;max-width:1000px;margin:auto;padding:24px}main{background:white;padding:24px;border-radius:12px}table{width:100%;border-collapse:collapse;overflow-wrap:anywhere}td,th{border-bottom:1px solid #ddd;padding:10px;text-align:left;vertical-align:top}a{color:#254d78}@media print{body{background:white;padding:0}main{padding:0}nav{display:none}tr{break-inside:avoid}}` + openCMMCTheme + `</style></head><body>` + openCMMCBrandHeader + `<main><nav><a href="/">Return to your workspace</a> | <a href="/export">Download JSON</a></nav><h1>Your readiness report</h1><p>System: <strong>{{.Scope}}</strong> | CMMC Level {{.Level}}</p><h2>What you have accomplished</h2><p>{{.Reviewed}} of {{.Total}} requirements have reviewer decisions recorded. This measures review activity, not compliance.</p><p>{{.Summary}}</p><h2>What needs attention</h2>{{if .NextID}}<p>Suggested next review: <a href="/?control={{.NextID}}">{{if .NextTitle}}{{.NextTitle}}{{else}}{{.NextID}}{{end}}</a>.</p>{{else}}<p>Review all findings with an authorized assessor.</p>{{end}}<h2>Your requirement-by-requirement record</h2><table><thead><tr><th>Requirement</th><th>Recorded status</th></tr></thead><tbody>{{range .Controls}}<tr><td>{{if .Description}}{{.Description}}<br>{{end}}<small>{{.ID}}</small></td><td>{{.Status}}</td></tr>{{end}}</tbody></table><h2>Before you share this</h2><p>Use your browser's print option to save a readable copy to an approved location. Reports may include sensitive scope and status information. Review before sharing.</p><p><strong>Readiness, not certification.</strong> Reviewer assertions, linked files and matching hashes do not establish control effectiveness. This is not an official assessment, SPRS score or government submission. Level 2 catalog completeness and applicability require independent review.</p><small>OpenCMMC {{.Version}} | Local report</small></main></body></html>`))

// The request handler holds u.mu. Do not create a plaintext temporary file on
// an unapproved filesystem; bound the source size, verify referenced content,
// build the archive in memory and only then send it to the local browser.
func (u *localUI) downloadBackup(w http.ResponseWriter,r *http.Request) error {
    if r.FormValue("approved")!="yes" {return errors.New("approved encrypted storage confirmation required")}
    files,err:=snapshotCollectLimited(u.root,64<<20);if err!=nil{return err}
    var out bytes.Buffer
    if err=snapshotWriteArchive(&out,files);err!=nil{return err}
    w.Header().Set("Content-Type","application/zip")
    w.Header().Set("Cache-Control","no-store")
    w.Header().Set("Content-Disposition",fmt.Sprintf("attachment; filename=\"opencmmc-backup-%s.zip\"",time.Now().UTC().Format("20060102-150405")))
    w.Header().Set("Content-Length",fmt.Sprint(out.Len()))
    // A failed transfer cannot be repaired by an HTML error after ZIP headers.
    _,_=w.Write(out.Bytes())
    return nil
}
