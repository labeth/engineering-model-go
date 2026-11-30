// ENGMODEL-OWNER-UNIT: FU-GEMARA-EXPORTER
package gemara

// Gemara L1 Principle/Guidance catalogs and the L3 Policy, derived from the model:
//   - L1 Principle Catalog : a standard set of governance principles
//   - L1 Guidance Catalog  : guidelines derived from control categories
//   - L3 Policy            : scope, imports, risk treatment, and adherence derived
//                            from compliance mappings, risks, and controls

import (
	"fmt"
	"strings"

	gemaraproj "github.com/gemaraproj/go-gemara"

	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/textutil"
	"github.com/labeth/engineering-model-go/internal/validate"
)

const (
	gemaraRefPrincipleCatalog = "ENGMOD-PRINCIPLE-CATALOG"
	gemaraRefGuidanceCatalog  = "ENGMOD-GUIDANCE-CATALOG"
)

// gemaraNotSet marks a value Gemara requires but the model does not state.
const gemaraNotSet = "not set in the model"

// Accepted evaluation methods the policy may declare, chosen from the authored
// control-verification methods. No method is marked required: the model does
// not state which methods a policy owner mandates.
var (
	automatedEvaluationMethod = gemaraproj.AcceptedMethod{Id: "EM-INTENT", Type: gemaraproj.MethodIntent, Mode: gemaraproj.ModeAutomated, Description: "Automated tests recorded as control verifications."}
	manualEvaluationMethod    = gemaraproj.AcceptedMethod{Id: "EM-MANUAL", Type: gemaraproj.MethodIntent, Mode: gemaraproj.ModeManual, Description: "Manual analysis, inspection or review recorded as control verifications."}
)

// -------------------- L1 Principle Catalog --------------------

// buildPrincipleCatalog emits a standard set of governance principles.
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-015
func buildPrincipleCatalog(bundle model.Bundle, cfg gemaraConfig) gemaraproj.PrincipleCatalog {
	const group = "security-principles"
	cat := gemaraproj.PrincipleCatalog{
		Title:    cfg.modelTitle + " - Principles",
		Metadata: cfg.newMetadata(gemaraRefPrincipleCatalog, "Governing principles for "+cfg.modelTitle, gemaraproj.PrincipleCatalogArtifact),
		Groups:   []gemaraproj.Group{{Id: group, Title: "Security Principles", Description: "Foundational values guiding governance, design, and operations."}},
		Principles: []gemaraproj.Principle{
			{Id: "PRIN-LEAST-PRIVILEGE", Title: "Least Privilege", Group: group, Description: "Grant only the access required to perform a function.", Rationale: "Minimizes blast radius of compromise or error."},
			{Id: "PRIN-DEFENSE-IN-DEPTH", Title: "Defense in Depth", Group: group, Description: "Layer independent controls so no single failure is catastrophic.", Rationale: "Redundant controls contain failures of any one layer."},
			{Id: "PRIN-SECURE-BY-DEFAULT", Title: "Secure by Default", Group: group, Description: "Default configurations must be the safe configurations.", Rationale: "Most deployments never change defaults."},
			{Id: "PRIN-TRACEABILITY", Title: "Traceability and Evidence", Group: group, Description: "Every control must be verifiable and produce evidence.", Rationale: "Assurance requires objective, machine-checkable evidence."},
			{Id: "PRIN-DATA-PROTECTION", Title: "Data Protection", Group: group, Description: "Protect data confidentiality, integrity, and availability commensurate with its classification.", Rationale: "Data sensitivity drives required safeguards."},
		},
	}
	return cat
}

// -------------------- L1 Guidance Catalog --------------------

// buildGuidanceCatalog derives a guidance catalog from the distinct control categories.
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-015
func buildGuidanceCatalog(bundle model.Bundle, cfg gemaraConfig) (gemaraproj.GuidanceCatalog, bool) {
	a := bundle.Architecture.AuthoredArchitecture
	if len(a.Controls) == 0 {
		return gemaraproj.GuidanceCatalog{}, false
	}
	const group = "control-guidance"
	cat := gemaraproj.GuidanceCatalog{
		Title:        cfg.modelTitle + " - Guidance",
		Metadata:     cfg.newMetadata(gemaraRefGuidanceCatalog, "Control guidance for "+cfg.modelTitle, gemaraproj.GuidanceCatalogArtifact),
		GuidanceType: gemaraproj.GuidanceFramework,
		FrontMatter:  "Guidance derived from the control families of " + cfg.modelTitle + ".",
		Groups:       []gemaraproj.Group{{Id: group, Title: "Control Guidance", Description: "Guidance organized by control family."}},
	}

	cat.Guidelines = guidanceGuidelines(a.Controls, group)
	cat.Metadata.MappingReferences = []gemaraproj.MappingReference{
		{Id: gemaraRefPrincipleCatalog, Title: "Principle Catalog", Version: Version},
	}
	return cat, true
}

// guidanceGuidelines builds one guideline per distinct control category.
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-015
func guidanceGuidelines(controls []model.Control, group string) []gemaraproj.Guideline {
	seen := map[string]bool{}
	var out []gemaraproj.Guideline
	for _, ctrl := range controls {
		category := strings.TrimSpace(ctrl.Category)
		if category == "" {
			category = "general"
		}
		gid := guidelineIDForCategory(category)
		if seen[gid] {
			continue
		}
		seen[gid] = true
		out = append(out, gemaraproj.Guideline{
			Id:        gid,
			Title:     strings.Title(category) + " Guidance",
			Objective: "Design, implement, and verify " + category + " controls so their objectives are demonstrably met.",
			Group:     group,
			Recommendations: []string{
				"Define a verifiable assessment requirement for each control objective.",
				"Capture objective evidence for every assessment.",
			},
			Principles: []gemaraproj.MultiEntryMapping{{
				ReferenceId: gemaraRefPrincipleCatalog,
				Entries:     []gemaraproj.ArtifactMapping{{ReferenceId: "PRIN-TRACEABILITY"}, {ReferenceId: "PRIN-DEFENSE-IN-DEPTH"}},
			}},
			State: gemaraproj.LifecycleActive,
		})
	}
	return out
}

// guidelineIDForCategory returns the stable guideline id for a control category.
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-015
func guidelineIDForCategory(category string) string {
	c := strings.TrimSpace(category)
	if c == "" {
		c = "general"
	}
	return "GL-" + slug(c)
}

// -------------------- L3 Policy --------------------

// buildPolicy derives an organizational policy from compliance, risks, and controls.
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-015
func buildPolicy(bundle model.Bundle, cfg gemaraConfig, date string) (gemaraproj.Policy, bool) {
	a := bundle.Architecture.AuthoredArchitecture
	if len(a.Controls) == 0 {
		return gemaraproj.Policy{}, false
	}
	start := normalizeDatetime(date)
	if start == "" {
		start = gemaraDefaultTimestamp
	}
	contact, contactsSet := policyContacts(bundle)

	pol := newPolicyBase(a, cfg, policyHeader{start: start, contacts: contact})
	if len(a.POAMItems) > 0 {
		pol.Adherence.NonCompliance = "Non-compliant findings are tracked as POA&M items in the model."
	}
	if !contactsSet {
		cfg.addDiagnostic(validate.Diagnostic{
			Code:     "gemara.policy_contacts_not_set",
			Severity: validate.SeverityWarning,
			Message:  "no risk or control-verification owner resolves to an actor; policy contacts are rendered as \"not set\"",
			Path:     "policy.contacts",
		})
	}

	var untreated []string
	pol.Risks, untreated = policyRisks(a, validate.NewAcceptanceRefs(bundle))
	if len(untreated) > 0 {
		cfg.addDiagnostic(validate.Diagnostic{
			Code:     "gemara.policy_risks_untreated",
			Severity: validate.SeverityWarning,
			Message:  fmt.Sprintf("risks %s are neither closed nor accepted; the policy lists them as neither mitigated nor accepted", strings.Join(untreated, ", ")),
			Path:     "policy.risks",
		})
	}

	pol.Metadata.MappingReferences = []gemaraproj.MappingReference{
		{Id: gemaraRefControlCatalog, Title: "Control Catalog", Version: Version},
		{Id: gemaraRefGuidanceCatalog, Title: "Guidance Catalog", Version: Version},
		{Id: gemaraRefRiskCatalog, Title: "Risk Catalog", Version: Version},
	}
	return pol, true
}

// policyHeader is the start timestamp and the contacts of a policy.
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
type policyHeader struct {
	start    string
	contacts []gemaraproj.Contact
}

// newPolicyBase is the policy without risks, mapping references and the
// diagnostics-dependent parts.
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-015
func newPolicyBase(a model.AuthoredArchitecture, cfg gemaraConfig, header policyHeader) gemaraproj.Policy {
	start, contact := header.start, header.contacts
	return gemaraproj.Policy{
		Title:    cfg.modelTitle + " - Security Policy",
		Metadata: cfg.newMetadata(cfg.policyID(), "Security policy for "+cfg.modelTitle, gemaraproj.PolicyArtifact),
		Contacts: gemaraproj.RACI{Responsible: contact, Accountable: contact},
		Scope: gemaraproj.Scope{In: gemaraproj.Dimensions{
			Technologies: policyTechnologies(a),
			Sensitivity:  policySensitivities(a),
			Users:        policyUsers(a),
		}},
		Imports: gemaraproj.Imports{
			Catalogs: []gemaraproj.CatalogImport{{ReferenceId: gemaraRefControlCatalog}},
			Guidance: []gemaraproj.GuidanceImport{{ReferenceId: gemaraRefGuidanceCatalog}},
		},
		// The model records no evaluation cadence or change gate, so the
		// timelines say so instead of claiming continuous evaluation.
		ImplementationPlan: gemaraproj.ImplementationPlan{
			EvaluationTimeline:  gemaraproj.ImplementationDetails{Start: gemaraproj.Datetime(start), Notes: gemaraNotSet},
			EnforcementTimeline: gemaraproj.ImplementationDetails{Start: gemaraproj.Datetime(start), Notes: gemaraNotSet},
		},
		Adherence: gemaraproj.Adherence{
			EvaluationMethods:  policyEvaluationMethods(a),
			EnforcementMethods: policyEnforcementMethods(a),
			AssessmentPlans:    policyAssessmentPlans(a),
		},
	}
}

// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-015
func policyTechnologies(a model.AuthoredArchitecture) []string {
	var out []string
	for _, i := range a.Interfaces {
		if p := strings.TrimSpace(i.Protocol); p != "" {
			out = textutil.AppendUnique(out, p)
		}
	}
	if len(out) == 0 {
		out = []string{"software"}
	}
	return out
}

// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-015
func policySensitivities(a model.AuthoredArchitecture) []string {
	var out []string
	for _, d := range a.DataObjects {
		if c := strings.TrimSpace(d.Classification); c != "" {
			out = textutil.AppendUnique(out, c)
		} else if s := strings.TrimSpace(d.Sensitivity); s != "" {
			out = textutil.AppendUnique(out, s)
		}
	}
	if len(out) == 0 {
		out = []string{"internal"}
	}
	return out
}

// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-015
func policyUsers(a model.AuthoredArchitecture) []string {
	var out []string
	for _, ac := range a.Actors {
		out = textutil.AppendUnique(out, textutil.Fallback(ac.Name, ac.ID))
	}
	if len(out) == 0 {
		out = []string{"system operators"}
	}
	return out
}

// policyAssessmentPlans maps each control verification to an assessment plan
// whose method mirrors the verification's authored method.
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-015
func policyAssessmentPlans(a model.AuthoredArchitecture) []gemaraproj.AssessmentPlan {
	var out []gemaraproj.AssessmentPlan
	for _, cv := range a.ControlVerifications {
		method := manualEvaluationMethod
		if isAutomatedVerificationMethod(cv.Method) {
			method = automatedEvaluationMethod
		}
		out = append(out, gemaraproj.AssessmentPlan{
			Id:                   "AP-" + cv.ID,
			RequirementId:        cv.ID,
			Frequency:            gemaraNotSet,
			EvaluationMethods:    []gemaraproj.AcceptedMethod{{Id: method.Id, Type: method.Type, Mode: method.Mode}},
			EvidenceRequirements: "Evidence recorded on control verification " + cv.ID + ".",
		})
	}
	return out
}

// policyRisks lists model risks by their treatment state: mitigated only when
// the risk status is closed, accepted when riskAccepted holds (a resolving
// owner acceptance record and status accepted, or response accept while not
// open).
// Open and mitigating risks are still being treated;
// Gemara Risks has no bucket or notes field for them, so they are left out and
// returned as untreated for a diagnostic.
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-015, REQ-EMG-062, REQ-EMG-085
func policyRisks(a model.AuthoredArchitecture, refs validate.AcceptanceRefs) (gemaraproj.Risks, []string) {
	var risks gemaraproj.Risks
	var untreated []string
	for _, r := range a.Risks {
		ref := gemaraproj.EntryMapping{ReferenceId: gemaraRefRiskCatalog, EntryId: r.ID}
		switch {
		case riskAccepted(r, refs):
			risks.Accepted = append(risks.Accepted, gemaraproj.AcceptedRisk{
				Id:            "ACC-" + r.ID,
				Risk:          ref,
				Justification: textutil.Fallback(r.Rationale, textutil.Fallback(r.ResidualRisk, "Justification "+gemaraNotSet+".")),
			})
		case riskMitigated(r):
			risks.Mitigated = append(risks.Mitigated, gemaraproj.MitigatedRisk{Id: "MIT-" + r.ID, Risk: ref})
		default:
			untreated = append(untreated, r.ID)
		}
	}
	return risks, untreated
}

// riskAccepted reports whether the policy may list the risk as accepted: it
// has an owner acceptance record (acceptedBy) that is complete and resolves
// (validate.AcceptanceRefs.Resolves: the actor is a person and the owner when
// the risk has one, the date is a calendar date, a decisionRef names an
// accepted decision with its own resolving record, a risk with
// acceptsFindings has a revision) and its status is accepted,
// or its response is accept and its status is not open. Validation reports
// the other accepted risks (risk.acceptance_unrecorded,
// model.invalid_acceptance, risk.accept_while_open).
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-015, REQ-EMG-062, REQ-EMG-085
func riskAccepted(r model.Risk, refs validate.AcceptanceRefs) bool {
	if !refs.Resolves(r) {
		return false
	}
	status := strings.TrimSpace(r.Status)
	return strings.EqualFold(status, "accepted") || (strings.EqualFold(strings.TrimSpace(r.Response), "accept") && !strings.EqualFold(status, "open"))
}

// riskMitigated reports whether the model records the risk as mitigated (closed).
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-015, REQ-EMG-062
func riskMitigated(r model.Risk) bool {
	return strings.EqualFold(strings.TrimSpace(r.Status), "closed")
}

// policyContacts resolves the distinct risk and control-verification owners to
// actor names. Without owners it returns a single "not set" contact and false.
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-015
func policyContacts(bundle model.Bundle) ([]gemaraproj.Contact, bool) {
	a := bundle.Architecture.AuthoredArchitecture
	names := map[string]string{}
	for _, e := range bundle.Catalog.Catalog.Actors {
		addActorName(names, e.ID, e.Name)
	}
	for _, ac := range a.Actors {
		addActorName(names, ac.ID, ac.Name)
	}
	var owners []string
	for _, r := range a.Risks {
		owners = textutil.AppendUnique(owners, strings.TrimSpace(r.Owner))
	}
	for _, cv := range a.ControlVerifications {
		owners = textutil.AppendUnique(owners, strings.TrimSpace(cv.Owner))
	}
	out := ownerContacts(owners, names)
	if len(out) == 0 {
		return []gemaraproj.Contact{{Name: "not set"}}, false
	}
	return out, true
}

// addActorName records the trimmed name of an actor that has an id and a name.
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-015
func addActorName(names map[string]string, id, name string) {
	id, name = strings.TrimSpace(id), strings.TrimSpace(name)
	if id != "" && name != "" {
		names[id] = name
	}
}

// ownerContacts maps owners to distinct contacts, named by actor name when known.
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-015
func ownerContacts(owners []string, names map[string]string) []gemaraproj.Contact {
	var out []gemaraproj.Contact
	seen := map[string]bool{}
	for _, o := range owners {
		name := textutil.Fallback(names[o], o)
		if o == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, gemaraproj.Contact{Name: name})
	}
	return out
}

// isAutomatedVerificationMethod reports whether an authored verification
// method is an automated test.
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-015
func isAutomatedVerificationMethod(method string) bool {
	m := strings.ToLower(strings.TrimSpace(method))
	switch m {
	case "test", "tests", "automated", "automated-test", "automation":
		return true
	}
	return strings.HasSuffix(m, "-test")
}

// policyEvaluationMethods declares only the evaluation modes the authored
// control verifications use.
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-015
func policyEvaluationMethods(a model.AuthoredArchitecture) []gemaraproj.AcceptedMethod {
	automated, manual := false, false
	for _, cv := range a.ControlVerifications {
		if isAutomatedVerificationMethod(cv.Method) {
			automated = true
		} else {
			manual = true
		}
	}
	var out []gemaraproj.AcceptedMethod
	if automated {
		out = append(out, automatedEvaluationMethod)
	}
	if manual {
		out = append(out, manualEvaluationMethod)
	}
	return out
}

// policyEnforcementMethods declares manual POA&M remediation when the model has
// POA&M items. No automated change gate is claimed: the model does not state one.
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
// TRLC-LINKS: REQ-EMG-015
func policyEnforcementMethods(a model.AuthoredArchitecture) []gemaraproj.AcceptedMethod {
	if len(a.POAMItems) == 0 {
		return nil
	}
	return []gemaraproj.AcceptedMethod{{Id: policyRemediationMethodID, Type: gemaraproj.MethodRemediation, Mode: gemaraproj.ModeManual, Description: "Remediation tracked as POA&M items in the model."}}
}

// policyRemediationMethodID is the policy enforcement-method id the enforcement log cites.
const policyRemediationMethodID = "ENM-REMEDIATION"
