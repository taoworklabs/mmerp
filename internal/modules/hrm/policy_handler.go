package hrm

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/taoworklabs/mmerp/internal/platform"
)

type policyOutput struct{ Body Policy }

type policyHistoryOutput struct {
	Body struct {
		Items []PolicyChange `json:"items" nullable:"false"`
	}
}

type newPolicyChangeInput struct{ Body NewPolicyChange }

type policyDecisionInput struct {
	ID   int64 `path:"id"`
	Body PolicyDecision
}

type legalEntityQuestionsOutput struct{ Body LegalEntityQuestions }

type policyImpactOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         PolicyImpact
}

type policyImpactInput struct {
	Change int64 `query:"change_id" doc:"A change waiting for a decision; left out: the waiting bundle"`
}

type policyImpactPeopleInput struct {
	Change      int64  `query:"change_id" doc:"As for the simulation itself"`
	LegalEntity int64  `path:"legal_entity"`
	Month       string `path:"month" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$"`
}

type policyImpactPeopleOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         ImpactPeople
}

type policyUpdateDecisionInput struct{ Body PolicyUpdateDecision }

func registerPolicyHandlers(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{OperationID: "get-policy", Method: http.MethodGet, Path: "/hrm/policy",
		Summary:     "Read the statutory policy",
		Description: "Insurance rates, caps, deductions, tax brackets and the other values payrolls are computed with, by effective date, each with where it comes from; the changes waiting for a second person; and a new bundle not in force yet. allowed_actions has propose and approve. Needs hrm.policy.edit or hrm.policy.approve, at any org unit."},
		func(ctx context.Context, _ *struct{}) (*policyOutput, error) {
			p, err := s.Policy(ctx)
			return &policyOutput{Body: p}, err
		})
	huma.Register(api, huma.Operation{OperationID: "get-policy-history", Method: http.MethodGet, Path: "/hrm/policy/values/{key}/history",
		Summary:     "Read the history of a statutory value",
		Description: "Every change decided to one value, newest first, with who proposed and who decided it. Needs hrm.policy.edit or hrm.policy.approve, at any org unit. Errors: not_found."},
		func(ctx context.Context, in *struct {
			Key string `path:"key"`
		}) (*policyHistoryOutput, error) {
			items, err := s.PolicyHistory(ctx, in.Key)
			out := &policyHistoryOutput{}
			out.Body.Items = items
			return out, err
		})
	huma.Register(api, huma.Operation{OperationID: "propose-policy-change", Method: http.MethodPost, Path: "/hrm/policy/changes", DefaultStatus: http.StatusCreated,
		Summary:     "Propose a change to a statutory value",
		Description: "Takes effect once another person approves it. Needs hrm.policy.edit tenant-wide. Errors: invalid_policy_value, policy_basis_required, policy_nothing_own, policy_change_waiting, payroll_period_closed."},
		func(ctx context.Context, in *newPolicyChangeInput) (*platform.CreatedOutput, error) {
			return platform.Created(s.ProposePolicyChange(ctx, in.Body))
		})
	huma.Register(api, huma.Operation{OperationID: "withdraw-policy-change", Method: http.MethodDelete, Path: "/hrm/policy/changes/{id}", DefaultStatus: http.StatusNoContent,
		Summary:     "Withdraw a proposed change",
		Description: "Only by who proposed it, while it is pending. Errors: policy_change_decided."},
		func(ctx context.Context, in *platform.IDInput) (*struct{}, error) {
			return nil, s.WithdrawPolicyChange(ctx, in.ID)
		})
	huma.Register(api, huma.Operation{OperationID: "decide-policy-change", Method: http.MethodPost, Path: "/hrm/policy/changes/{id}/decision", DefaultStatus: http.StatusNoContent,
		Summary:     "Approve, reject or defer a proposed change",
		Description: "Never by who proposed it. An approved change applies from its effective date; a deferred one lets payrolls be sent without it through a day. Needs hrm.policy.approve tenant-wide. Errors: policy_own_change, policy_change_decided, policy_reason_required, invalid_policy_deferral, invalid_policy_value, payroll_period_closed."},
		func(ctx context.Context, in *policyDecisionInput) (*struct{}, error) {
			return nil, s.DecidePolicyChange(ctx, in.ID, in.Body)
		})
	huma.Register(api, huma.Operation{OperationID: "decide-policy-update", Method: http.MethodPost, Path: "/hrm/policy/update/decision", DefaultStatus: http.StatusNoContent,
		Summary:     "Approve or defer a new policy bundle",
		Description: "The bundle this version of the app brings is in force once approved. Needs hrm.policy.approve tenant-wide. Errors: policy_change_decided when another was read, policy_update_conflicts, policy_reason_required, invalid_policy_deferral."},
		func(ctx context.Context, in *policyUpdateDecisionInput) (*struct{}, error) {
			return nil, s.DecidePolicyUpdate(ctx, in.Body)
		})
	huma.Register(api, huma.Operation{OperationID: "get-policy-impact", Method: http.MethodGet, Path: "/hrm/policy/impact",
		Summary:     "Simulate a waiting policy change on the latest payrolls",
		Description: "Computes the latest closed payroll of each legal entity again from the inputs it kept, under the rules in force and under a waiting change or the waiting bundle, for its own month and each later one something takes effect in. A simulation on the past, no forecast; saves nothing. Amounts need hrm.salary.view at the legal entity; without it a count of one or two people is not told either. Needs hrm.policy.edit or hrm.policy.approve; lists the legal entities where the actor holds either. Errors: not_found when nothing waits."},
		func(ctx context.Context, in *policyImpactInput) (*policyImpactOutput, error) {
			v, err := s.PolicyImpact(ctx, in.Change)
			return &policyImpactOutput{CacheControl: "no-store", Body: v}, err
		})
	huma.Register(api, huma.Operation{OperationID: "get-policy-impact-people", Method: http.MethodGet, Path: "/hrm/policy/impact/{legal_entity}/{month}",
		Summary:     "List whom a waiting policy change would have changed",
		Description: "One month of a legal entity's simulation, person by person. Also needs hrm.salary.view at the legal entity; audited like reading the payroll. Errors: not_found when nothing waits, without a closed payroll or that month."},
		func(ctx context.Context, in *policyImpactPeopleInput) (*policyImpactPeopleOutput, error) {
			v, err := s.PolicyImpactPeople(ctx, in.Change, in.LegalEntity, in.Month)
			return &policyImpactPeopleOutput{CacheControl: "no-store", Body: v}, err
		})
	huma.Register(api, huma.Operation{OperationID: "get-legal-entity-questions", Method: http.MethodGet, Path: "/hrm/policy/legal-entities",
		Summary:     "Read what the policy asks about each legal entity",
		Description: "The questions no data answers, such as which case of a decree a legal entity falls under, with every answer given, by whom and on what basis. Those of a new bundle show before it is in force. allowed_actions has answer. Needs hrm.policy.edit or hrm.policy.approve; lists the legal entities where the actor holds either."},
		func(ctx context.Context, _ *struct{}) (*legalEntityQuestionsOutput, error) {
			q, err := s.LegalEntityQuestions(ctx)
			return &legalEntityQuestionsOutput{Body: q}, err
		})
	huma.Register(api, huma.Operation{OperationID: "answer-legal-entity-question", Method: http.MethodPost, Path: "/hrm/policy/legal-entities/answers", DefaultStatus: http.StatusNoContent,
		Summary:     "Confirm an answer for one or several legal entities",
		Description: "Several at once take a usual answer only, and never replace one that stands. An answer is never edited: a new one holds from its period on, never from a closed one. Needs hrm.policy.edit tenant-wide. Errors: invalid_request, legal_entity_answered when one was given since it was read, legal_entity_history_unknown."},
		func(ctx context.Context, in *struct{ Body LegalEntityAnswerInput }) (*struct{}, error) {
			return nil, s.AnswerLegalEntities(ctx, in.Body)
		})
	huma.Register(api, huma.Operation{OperationID: "state-legal-entity-month", Method: http.MethodPost, Path: "/hrm/policy/legal-entities/months", DefaultStatus: http.StatusNoContent,
		Summary:     "State how many people a legal entity insured in a month, or that a closed month was put right",
		Description: "With least and most: the count of a month no closed payroll tells. Without them: a closed payroll that has come to another rate was put right outside. Never edited: the latest statement of a month holds. Needs hrm.policy.edit tenant-wide. Errors: invalid_request, headcount_counted when a closed payroll tells the count."},
		func(ctx context.Context, in *struct{ Body LegalEntityMonthInput }) (*struct{}, error) {
			return nil, s.StateLegalEntityMonth(ctx, in.Body)
		})
}
