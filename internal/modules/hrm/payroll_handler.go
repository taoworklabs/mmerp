package hrm

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/taoworklabs/mmerp/internal/platform"
)

type payrollsOutput struct{ Body PayrollList }

type payrollOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         Payroll
}

type payStepsOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         PaySteps
}

type payStepsInput struct {
	platform.IDInput
	EmployeeID int64 `path:"employee_id"`
}

type newPayrollInput struct{ Body NewPayroll }

type payrollJobOutput struct{ Body PayrollJob }

type jobOutput struct {
	Body struct {
		JobID int64 `json:"job_id" doc:"0 when a separate payroll has nothing entered to compute"`
	}
}

type computeInput struct {
	ID   int64 `path:"id"`
	Body struct {
		Version int32 `json:"version"`
	}
}

type payDateInput struct {
	ID   int64 `path:"id"`
	Body PayDateUpdate
}

type adjustmentsInput struct {
	ID   int64 `path:"id"`
	Body PayrollAdjustments
}

type entriesInput struct {
	ID   int64 `path:"id"`
	Body PayrollEntries
}

type payComponentsOutput struct{ Body []PayComponent }

type payComponentInput struct{ Body PayComponentInput }

type updatePayComponentInput struct {
	ID   int64 `path:"id"`
	Body PayComponentInput
}

type overWithheldInput struct {
	ID   int64 `path:"id"`
	Body OverWithheldChoice
}

func queued(id int64, err error) (*jobOutput, error) {
	out := &jobOutput{}
	out.Body.JobID = id
	return out, err
}

func registerPayrollHandlers(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{OperationID: "list-payrolls", Method: http.MethodGet, Path: "/hrm/payrolls"},
		func(ctx context.Context, in *PayrollFilter) (*payrollsOutput, error) {
			l, err := s.Payrolls(ctx, *in)
			return &payrollsOutput{Body: l}, err
		})
	huma.Register(api, huma.Operation{OperationID: "get-payroll-actions", Method: http.MethodGet, Path: "/hrm/payrolls/actions",
		Description: "What the actor may do before picking a payroll: create."},
		func(ctx context.Context, _ *struct{}) (*platform.ActionsOutput, error) {
			actions, err := s.PayrollActions(ctx)
			out := &platform.ActionsOutput{}
			out.Body.AllowedActions = actions
			return out, err
		})
	huma.Register(api, huma.Operation{OperationID: "create-payroll", Method: http.MethodPost, Path: "/hrm/payrolls", DefaultStatus: http.StatusCreated,
		Description: "Creates a draft and queues its computation; follow job_id. A separate payroll is computed once something is entered on it. Errors: invalid_pay_date, payroll_timesheets_missing, legal_param_missing, policy_changes_within_period, separate_payroll_unsupported when the rules in force on the pay date do not add payments up."},
		func(ctx context.Context, in *newPayrollInput) (*payrollJobOutput, error) {
			p, err := s.CreatePayroll(ctx, in.Body)
			return &payrollJobOutput{Body: p}, err
		})
	huma.Register(api, huma.Operation{OperationID: "get-payroll", Method: http.MethodGet, Path: "/hrm/payrolls/{id}",
		Description: "Each employee's pay comes with hrm.salary.view; each such read is audited."},
		func(ctx context.Context, in *platform.IDInput) (*payrollOutput, error) {
			p, err := s.Payroll(ctx, in.ID)
			return &payrollOutput{CacheControl: "no-store", Body: p}, err
		})
	huma.Register(api, huma.Operation{OperationID: "get-payroll-steps", Method: http.MethodGet, Path: "/hrm/payrolls/{id}/lines/{employee_id}/steps",
		Description: "How one employee's pay came about, step by step. Needs hrm.salary.view; each read is audited. Errors: payroll_not_computed."},
		func(ctx context.Context, in *payStepsInput) (*payStepsOutput, error) {
			p, err := s.PayrollSteps(ctx, in.ID, in.EmployeeID)
			return &payStepsOutput{CacheControl: "no-store", Body: p}, err
		})
	huma.Register(api, huma.Operation{OperationID: "compute-payroll", Method: http.MethodPost, Path: "/hrm/payrolls/{id}/compute", DefaultStatus: http.StatusAccepted,
		Description: "Queues a computation of a draft from the current sources."},
		func(ctx context.Context, in *computeInput) (*jobOutput, error) {
			return queued(s.RecomputePayroll(ctx, in.ID, in.Body.Version))
		})
	huma.Register(api, huma.Operation{OperationID: "set-payroll-pay-date", Method: http.MethodPut, Path: "/hrm/payrolls/{id}/pay-date", DefaultStatus: http.StatusAccepted,
		Description: "Moves the pay date of a draft and queues a computation. Errors: invalid_pay_date."},
		func(ctx context.Context, in *payDateInput) (*jobOutput, error) {
			return queued(s.SetPayDate(ctx, in.ID, in.Body))
		})
	huma.Register(api, huma.Operation{OperationID: "save-payroll-adjustments", Method: http.MethodPut, Path: "/hrm/payrolls/{id}/adjustments", DefaultStatus: http.StatusAccepted,
		Description: "Replaces every adjustment of a draft and queues a computation."},
		func(ctx context.Context, in *adjustmentsInput) (*jobOutput, error) {
			return queued(s.SavePayrollAdjustments(ctx, in.ID, in.Body))
		})
	huma.Register(api, huma.Operation{OperationID: "save-payroll-entries", Method: http.MethodPut, Path: "/hrm/payrolls/{id}/entries", DefaultStatus: http.StatusAccepted,
		Description: "Replaces every entry of a draft (what is paid beside the contract and the attendance) and queues a computation. Errors: invalid_payroll_entry, payroll_entry_twice, pay_component_inactive."},
		func(ctx context.Context, in *entriesInput) (*jobOutput, error) {
			return queued(s.SavePayrollEntries(ctx, in.ID, in.Body))
		})
	huma.Register(api, huma.Operation{OperationID: "list-pay-components", Method: http.MethodGet, Path: "/hrm/pay-components"},
		func(ctx context.Context, _ *struct{}) (*payComponentsOutput, error) {
			cs, err := s.PayComponents(ctx)
			return &payComponentsOutput{Body: cs}, err
		})
	huma.Register(api, huma.Operation{OperationID: "create-pay-component", Method: http.MethodPost, Path: "/hrm/pay-components", DefaultStatus: http.StatusCreated},
		func(ctx context.Context, in *payComponentInput) (*platform.CreatedOutput, error) {
			return platform.Created(s.SavePayComponent(ctx, 0, in.Body))
		})
	huma.Register(api, huma.Operation{OperationID: "update-pay-component", Method: http.MethodPut, Path: "/hrm/pay-components/{id}", DefaultStatus: http.StatusNoContent,
		Description: "Errors: pay_component_used when a payroll has it and taxable would change."},
		func(ctx context.Context, in *updatePayComponentInput) (*struct{}, error) {
			_, err := s.SavePayComponent(ctx, in.ID, in.Body)
			return nil, err
		})
	huma.Register(api, huma.Operation{OperationID: "settle-over-withheld", Method: http.MethodPut, Path: "/hrm/payrolls/{id}/over-withheld", DefaultStatus: http.StatusAccepted,
		Description: "Chooses what becomes of what was withheld from one employee beyond what is due, and queues a computation."},
		func(ctx context.Context, in *overWithheldInput) (*jobOutput, error) {
			return queued(s.SettleOverWithheld(ctx, in.ID, in.Body))
		})
}
