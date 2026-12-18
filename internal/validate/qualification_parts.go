// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The part rules of the qualification document (ADR-EMG-338): the
// operating temperature range of each part against the operating
// temperature of the profiles of a basis, with the derived envelope of the
// parts (the range all of them cover and the parts that limit it), and the
// approval and source channel of each part against the parts policy. The
// parts are those of the electronics document of the model: the boards it
// holds are the boards of the product.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// QualificationEnvelope is the temperature envelope of a basis: the
// operating temperature its profiles ask for (RequiredMinC, RequiredMaxC)
// and the range every part with a range covers (MinC, MaxC), with the parts
// that limit it at each end; nil when no condition or part gives the value.
type QualificationEnvelope struct {
	Basis         string   `json:"basis"`
	Product       string   `json:"product"`
	RequiredMinC  *float64 `json:"requiredMinC,omitempty"`
	RequiredMaxC  *float64 `json:"requiredMaxC,omitempty"`
	MinC          *float64 `json:"minC,omitempty"`
	MaxC          *float64 `json:"maxC,omitempty"`
	LowLimitedBy  []string `json:"lowLimitedBy,omitempty"`
	HighLimitedBy []string `json:"highLimitedBy,omitempty"`
	// LowConditions and HighConditions are the conditions that set each
	// end of the required range, and InternalRiseC the largest internal
	// rise of the boards, which the parts see on top of the hot end.
	LowConditions  []string `json:"lowConditions,omitempty"`
	HighConditions []string `json:"highConditions,omitempty"`
	InternalRiseC  *float64 `json:"internalRiseC,omitempty"`
}

// qualificationEnvelopes are the envelopes of the bases of b.
// TRLC-LINKS: REQ-EMG-392, REQ-EMG-400
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func qualificationEnvelopes(b model.Bundle) []QualificationEnvelope {
	q := b.Qualification.Qualification
	var out []QualificationEnvelope
	for _, basis := range q.Bases {
		env := QualificationEnvelope{Basis: strings.TrimSpace(basis.ID), Product: strings.TrimSpace(basis.Product)}
		requiredRange(&env, q.Profiles)
		for _, bd := range b.Electronics.Electronics.Boards {
			env.InternalRiseC = higher(env.InternalRiseC, bd.InternalRiseC)
		}
		partsRange(&env, b.Electronics.Electronics.Parts)
		out = append(out, env)
	}
	return out
}

// rangeEnd is one end of a range and what sets it.
type rangeEnd struct {
	at *float64
	by []string
}

// take moves the end to v when v is beyond it (by beyond), set by key; a
// value that ties the end adds key to what sets it.
// TRLC-LINKS: REQ-EMG-392
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (e *rangeEnd) take(v *float64, key string, beyond func(a, b float64) bool) {
	switch {
	case v == nil:
	case e.at == nil || beyond(*v, *e.at):
		e.at, e.by = floatPtr(*v), []string{key}
	case *v == *e.at:
		e.by = append(e.by, key)
	}
}

// colder reports whether temperature a is below b.
// TRLC-LINKS: REQ-EMG-392
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func colder(a, b float64) bool { return a < b }

// warmer reports whether temperature a is above b.
// TRLC-LINKS: REQ-EMG-392
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func warmer(a, b float64) bool { return a > b }

// requiredRange sets the operating temperature the applicable conditions
// of the basis's profiles ask for: those of phase operation or without a
// phase.
// TRLC-LINKS: REQ-EMG-392
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func requiredRange(env *QualificationEnvelope, profiles []model.EnvironmentProfile) {
	low, high := rangeEnd{}, rangeEnd{}
	for _, p := range profiles {
		if strings.TrimSpace(p.Basis) == env.Basis {
			profileRange(p, &low, &high)
		}
	}
	env.RequiredMinC, env.LowConditions = low.at, low.by
	env.RequiredMaxC, env.HighConditions = high.at, high.by
}

// profileRange moves the ends of the required range to the operating
// temperatures of a profile.
// TRLC-LINKS: REQ-EMG-392
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func profileRange(p model.EnvironmentProfile, low, high *rangeEnd) {
	for _, cond := range p.Conditions {
		if qty := operatingTemperature(cond); qty != nil {
			low.take(qty.Min, profileConditionKey(p, cond), colder)
			high.take(qty.Max, profileConditionKey(p, cond), warmer)
		}
	}
}

// operatingTemperature is the temperature of an applicable condition of
// phase operation or without a phase, or nil.
// TRLC-LINKS: REQ-EMG-392
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func operatingTemperature(cond model.Condition) *model.ConditionQuantity {
	qty := cond.Quantity
	if !cond.Applicable() || qty == nil || qty.Kind != "temperature" {
		return nil
	}
	if cond.Phase != "" && cond.Phase != "operation" {
		return nil
	}
	return qty
}

// partsRange sets the range every part with a range covers and the parts
// that limit it.
// TRLC-LINKS: REQ-EMG-392
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func partsRange(env *QualificationEnvelope, parts []model.Part) {
	low, high := rangeEnd{}, rangeEnd{}
	for _, p := range parts {
		if r := p.TempRangeC; r != nil {
			low.take(floatPtr(r.Min), strings.TrimSpace(p.ID), warmer)
			high.take(floatPtr(r.Max), strings.TrimSpace(p.ID), colder)
		}
	}
	sort.Strings(low.by)
	sort.Strings(high.by)
	env.MinC, env.LowLimitedBy = low.at, low.by
	env.MaxC, env.HighLimitedBy = high.at, high.by
}

// higher is the higher of a and b, either of which may be unset.
// TRLC-LINKS: REQ-EMG-392
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func higher(a, b *float64) *float64 {
	if b == nil || (a != nil && *a >= *b) {
		return a
	}
	return floatPtr(*b)
}

// floatPtr is a pointer to a copy of v.
// TRLC-LINKS: REQ-EMG-392
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func floatPtr(v float64) *float64 {
	return &v
}

// checkPartTemperature reports each part whose operating temperature range
// does not cover the operating temperature a basis asks for
// (qualification.part_temperature_outside_environment), with the derived
// envelope of the parts.
// TRLC-LINKS: REQ-EMG-392
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkPartTemperature() {
	for _, env := range c.matrix.Envelopes {
		c.checkEnvelope(env)
	}
}

// checkEnvelope checks each part against the envelope of one basis.
// TRLC-LINKS: REQ-EMG-392
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkEnvelope(env QualificationEnvelope) {
	for i, p := range c.b.Electronics.Electronics.Parts {
		if short := shortfall(p.TempRangeC, env); short != "" {
			c.fail(codeQualPartTemperature, indexedPath("electronics.parts", i)+".tempRangeC",
				fmt.Sprintf("part %s is rated %s and does not cover %s that %s asks for; the derived envelope of %s is %s", strings.TrimSpace(p.ID), rangeText(p.TempRangeC), short, env.Basis, env.Product, envelopeText(env)))
		}
	}
}

// shortfall says which required end a part's range does not reach, or "".
// TRLC-LINKS: REQ-EMG-392
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func shortfall(r *model.PartTempRange, env QualificationEnvelope) string {
	if r == nil {
		return ""
	}
	var ends []string
	if env.RequiredMinC != nil && r.Min > *env.RequiredMinC {
		ends = append(ends, fmt.Sprintf("the low end %s °C (%s)", number(*env.RequiredMinC), strings.Join(env.LowConditions, ", ")))
	}
	if hot, text := hotEnd(env); hot != nil && r.Max < *hot {
		ends = append(ends, text)
	}
	return strings.Join(ends, " and ")
}

// hotEnd is the hot end a part must reach (the profile's plus the internal
// rise) and how a finding names it; nil without a hot end.
// TRLC-LINKS: REQ-EMG-392
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func hotEnd(env QualificationEnvelope) (*float64, string) {
	if env.RequiredMaxC == nil {
		return nil, ""
	}
	hot, rise := *env.RequiredMaxC, ""
	if env.InternalRiseC != nil && *env.InternalRiseC > 0 {
		hot += *env.InternalRiseC
		rise = fmt.Sprintf(" (%s °C and the internal rise of %s °C)", number(*env.RequiredMaxC), number(*env.InternalRiseC))
	}
	return &hot, fmt.Sprintf("the high end %s °C%s (%s)", number(hot), rise, strings.Join(env.HighConditions, ", "))
}

// rangeText is a part's range with its parameter and sources.
// TRLC-LINKS: REQ-EMG-392
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func rangeText(r *model.PartTempRange) string {
	src := orText(strings.TrimSpace(r.BoundSource(false)), "no source")
	if hi := strings.TrimSpace(r.BoundSource(true)); hi != src && hi != "" {
		src += "; " + hi
	}
	return fmt.Sprintf("%s to %s °C (%s, %s)", number(r.Min), number(r.Max), orText(strings.TrimSpace(r.Param), "tamb"), src)
}

// envelopeText is the derived envelope and the parts that limit it.
// TRLC-LINKS: REQ-EMG-392
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func envelopeText(env QualificationEnvelope) string {
	if env.MinC == nil {
		return "unknown (no part has a range)"
	}
	return fmt.Sprintf("%s to %s °C, limited by %s (low) and %s (high)", number(*env.MinC), number(*env.MaxC),
		strings.Join(env.LowLimitedBy, ", "), strings.Join(env.HighLimitedBy, ", "))
}

// number is a temperature without trailing zeros.
// TRLC-LINKS: REQ-EMG-392
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func number(v float64) string {
	return fmt.Sprintf("%g", v)
}

// checkPartApproval reports, for each basis, a part that is not approved
// (qualification.part_not_approved: prohibited, pending, nonstandard
// without a decision, or without an approval when the basis has a parts
// policy) and a part from a broker that the policy does not allow or whose
// approval names no decision (qualification.part_source_unauthorised).
// TRLC-LINKS: REQ-EMG-396
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkPartApproval() {
	for _, basis := range c.q.Bases {
		for i, p := range c.b.Electronics.Electronics.Parts {
			c.checkOnePartApproval(basis, indexedPath("electronics.parts", i)+".qualification", p)
		}
	}
}

// checkOnePartApproval checks the approval and channel of one part.
// TRLC-LINKS: REQ-EMG-396
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkOnePartApproval(basis model.CertificationBasis, at string, p model.Part) {
	if why := notApproved(p, basis.PartsPolicy); why != "" {
		c.fail(codeQualPartNotApproved, at+".approval", fmt.Sprintf("part %s %s (%s)", strings.TrimSpace(p.ID), why, strings.TrimSpace(basis.ID)))
	}
	if why := unauthorisedSource(p, basis.PartsPolicy); why != "" {
		c.fail(codeQualPartSourceUnauthorised, at+".channel", fmt.Sprintf("part %s %s (%s)", strings.TrimSpace(p.ID), why, strings.TrimSpace(basis.ID)))
	}
}

// approvalOf is the approval of a part, or nil.
// TRLC-LINKS: REQ-EMG-396
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func approvalOf(p model.Part) *model.PartApproval {
	if p.Qualification == nil {
		return nil
	}
	return p.Qualification.Approval
}

// notApproved says why a part is not approved, or "".
// TRLC-LINKS: REQ-EMG-396
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func notApproved(p model.Part, policy *model.PartsPolicy) string {
	a := approvalOf(p)
	if a == nil {
		if policy != nil {
			return "has no approval status against the approved parts list of the parts policy"
		}
		return ""
	}
	switch {
	case a.Status == "prohibited" || a.Status == "pending":
		return "is " + a.Status + " on the approved parts list"
	case a.Status == "nonstandard" && strings.TrimSpace(a.Decision) == "":
		return "is nonstandard without the decision that approves it"
	}
	return ""
}

// unauthorisedSource says why a part's source channel is not authorised,
// or "": a broker part needs a policy that allows brokers and a decision on
// the part's approval.
// TRLC-LINKS: REQ-EMG-396
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func unauthorisedSource(p model.Part, policy *model.PartsPolicy) string {
	if p.Qualification == nil || p.Qualification.Channel != "broker" {
		return ""
	}
	if policy == nil || !policy.BrokerAllowed {
		return "comes from a broker, which the parts policy does not allow"
	}
	if a := approvalOf(p); a == nil || strings.TrimSpace(a.Decision) == "" {
		return "comes from a broker without the decision that approves it (with its counterfeit-avoidance evidence)"
	}
	return ""
}
