package hrm

import (
	"net/http"

	"github.com/taoworklabs/mmerp/internal/platform"
)

var (
	ErrPolicyValue = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "invalid_policy_value"}
	// A statutory change says which document it follows; a correction also what is wrong.
	ErrPolicyBasis = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "policy_basis_required"}
	// The value and date have a change waiting already: decide or withdraw that one.
	ErrPolicyChangeWaiting = &platform.Error{Status: http.StatusConflict, Code: "policy_change_waiting"}
	// There is no value of the company's own at that date to go back from.
	ErrPolicyNothingOwn = &platform.Error{Status: http.StatusConflict, Code: "policy_nothing_own"}
	// Whoever proposed a change does not decide on it.
	ErrPolicyOwnChange = &platform.Error{Status: http.StatusForbidden, Code: "policy_own_change"}
	// Decided or withdrawn since it was read.
	ErrPolicyDecided  = &platform.Error{Status: http.StatusConflict, Code: "policy_change_decided"}
	ErrPolicyDeferral = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "invalid_policy_deferral"}
	ErrPolicyReason   = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "policy_reason_required"}
)

// PolicyContent is a param's value: a number, or the steps of a schedule.
type PolicyContent struct {
	Value    *string         `json:"value" doc:"A plain decimal; a rate is a fraction (0.08). Null for a schedule"`
	Brackets []PolicyBracket `json:"brackets" doc:"The steps of a schedule, rising; null for a number"`
}

type PolicyBracket struct {
	Upper *string `json:"upper" doc:"Up to this amount; null on the last step, which has no limit"`
	Rate  string  `json:"rate" doc:"A fraction"`
}

// Policy is the statutory policy payrolls are computed with.
type Policy struct {
	Publisher string        `json:"publisher"`
	Revision  string        `json:"revision" doc:"Of the bundle in force"`
	Values    []PolicyValue `json:"values" nullable:"false" doc:"Every version of every param, by key and date"`
	// Changes waiting for a second person, newest first.
	Waiting []PolicyChange `json:"waiting" nullable:"false"`
	// The bundle this version of the app brings, while it is not in force.
	Update *PolicyUpdate `json:"update,omitempty"`
	// propose, approve.
	AllowedActions []string `json:"allowed_actions" nullable:"false"`
}

type PolicyValue struct {
	Key           string        `json:"key"`
	Kind          string        `json:"kind" enum:"amount,rate,number,brackets"`
	EffectiveFrom string        `json:"effective_from" format:"date"`
	Content       PolicyContent `json:"content"`
	Source        string        `json:"source" enum:"bundle,own,legacy_unknown" doc:"own: the company's, even where it equals the bundle's; legacy_unknown: the company's, found at an upgrade with no trace of who set it"`
	// What the bundle says for the same date, under a value of the company's; left out when it has none then.
	Bundle *PolicyContent `json:"bundle,omitempty"`
	Basis  *string        `json:"basis" doc:"The legal document"`
}

// PolicyChange is a proposal to change a value, or what became of one.
type PolicyChange struct {
	ID            int64   `json:"id"`
	Key           string  `json:"key"`
	EffectiveFrom string  `json:"effective_from" format:"date"`
	Kind          *string `json:"kind" enum:"statutory_update,bundle_correction,return" doc:"Null for a value saved before changes were approved"`
	Status        string  `json:"status" enum:"pending,approved,rejected,replaced"`
	// Left out on a return to the bundle's value.
	Content *PolicyContent `json:"content,omitempty"`
	// The value in force on the date without the change, whatever version it comes from.
	Current       *PolicyContent `json:"current,omitempty"`
	Document      *string        `json:"document"`
	PromulgatedOn *string        `json:"promulgated_on" format:"date"`
	Note          *string        `json:"note"`
	CreatedBy     *string        `json:"created_by"`
	CreatedAt     string         `json:"created_at" format:"date-time"`
	DecidedBy     *string        `json:"decided_by"`
	DecidedAt     *string        `json:"decided_at" format:"date-time"`
	DecisionNote  *string        `json:"decision_note"`
	DeferredUntil *string        `json:"deferred_until" format:"date" doc:"Payrolls may be sent without waiting for it through this day"`
	DeferReason   *string        `json:"defer_reason"`
	// approve, reject, defer, withdraw.
	AllowedActions []string `json:"allowed_actions" nullable:"false"`
}

type NewPolicyChange struct {
	Key           string        `json:"key" maxLength:"100"`
	EffectiveFrom string        `json:"effective_from" format:"date"`
	Kind          string        `json:"kind" enum:"statutory_update,bundle_correction,return" doc:"The law changed; the bundle has it wrong; go back to the bundle's value"`
	Content       PolicyContent `json:"content" doc:"Ignored on a return"`
	Document      string        `json:"document" maxLength:"300" doc:"The legal document; not needed on a return"`
	PromulgatedOn *string       `json:"promulgated_on" format:"date" doc:"Needed on a statutory_update"`
	Note          string        `json:"note" maxLength:"1000" doc:"What the bundle has wrong; needed on a bundle_correction"`
}

type PolicyDecision struct {
	Decision string  `json:"decision" enum:"approve,reject,defer"`
	Reason   string  `json:"reason" maxLength:"1000" doc:"Needed to reject or defer"`
	Until    *string `json:"until" format:"date" doc:"Last day of a deferral, after today"`
}

// PolicyUpdate is a bundle waiting to be approved.
type PolicyUpdate struct {
	Digest   string       `json:"digest" doc:"Sent back with the decision, so it is on what was read"`
	Revision string       `json:"revision"`
	Changes  []PolicyDiff `json:"changes" nullable:"false"`
	// Changes that touch a value of the company's own; approving waits until none is left.
	Conflicts     []PolicyDiff `json:"conflicts" nullable:"false"`
	DeferredUntil *string      `json:"deferred_until" format:"date"`
	DeferReason   *string      `json:"defer_reason"`
}

// PolicyDiff is a version of a param or a rule that differs between two bundles.
type PolicyDiff struct {
	Key           string         `json:"key" doc:"A param's key, or an element's ID"`
	Name          *string        `json:"name" doc:"An element's name; null for a param"`
	EffectiveFrom string         `json:"effective_from" format:"date"`
	Old           *PolicyContent `json:"old,omitempty" doc:"Left out when the version is new, and for an element"`
	New           *PolicyContent `json:"new,omitempty" doc:"Left out when the version is gone, and for an element"`
	Fact          bool           `json:"fact,omitempty" doc:"Something rules may ask of a case, by its key; no value"`
	Question      bool           `json:"question,omitempty" doc:"A question about each legal entity, by its key; no value"`
}

type PolicyUpdateDecision struct {
	Digest   string  `json:"digest" maxLength:"64"`
	Decision string  `json:"decision" enum:"approve,defer"`
	Reason   string  `json:"reason" maxLength:"1000"`
	Until    *string `json:"until" format:"date"`
}

// WaitingUpdate is a statutory change no one has decided that would change a payroll.
type WaitingUpdate struct {
	Key           *string `json:"key" doc:"The value to change; null for a new bundle"`
	EffectiveFrom *string `json:"effective_from" format:"date"`
	Revision      *string `json:"revision" doc:"Of the new bundle"`
}
