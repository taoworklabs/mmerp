package hrm

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/taoworklabs/mmerp/internal/platform"
)

type employeesOutput struct{ Body EmployeeList }

type employeeOutput struct{ Body Employee }

type employeeInput struct{ Body NewEmployee }

type updateEmployeeInput struct {
	ID   int64 `path:"id"`
	Body EmployeeUpdate
}

type patchEmployeeInput struct {
	ID      int64 `path:"id"`
	RawBody []byte
	Body    EmployeePatch
}

type sensitiveInput struct {
	ID    int64  `path:"id"`
	Field string `path:"field" enum:"national_id,social_insurance_no,tax_code,bank_account"`
}

type sensitiveOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         struct {
		Value *string `json:"value"`
	}
}

type employeeFactsOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         EmployeeFacts
}

type employeeFactInput struct {
	platform.IDInput
	Body EmployeeFactInput
}

type dependentsOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         []Dependent
}

type personInput struct {
	platform.IDInput
	Other int64 `path:"other" doc:"The other profile"`
}

type personMatchOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         PersonMatch
}

type sameNationalIDOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         SameNationalID
}

type workHistoryOutput struct {
	Body []WorkHistoryItem
}

type createDependentInput struct {
	ID   int64 `path:"id"`
	Body DependentInput
}

type dependentInput struct {
	ID          int64 `path:"id"`
	DependentID int64 `path:"dependent"`
	Body        DependentInput
}

type dependentRefInput struct {
	ID          int64 `path:"id"`
	DependentID int64 `path:"dependent"`
}

func registerEmployeeHandlers(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{OperationID: "list-employees", Method: http.MethodGet, Path: "/hrm/employees"},
		func(ctx context.Context, in *EmployeeFilter) (*employeesOutput, error) {
			list, err := s.Employees(ctx, *in)
			return &employeesOutput{Body: list}, err
		})
	huma.Register(api, huma.Operation{OperationID: "get-employee-actions", Method: http.MethodGet, Path: "/hrm/employees/actions",
		Description: "What the actor may do before picking an employee: create, view_sensitive, import_leave_balances, import_employees."},
		func(ctx context.Context, _ *struct{}) (*platform.ActionsOutput, error) {
			actions, err := s.EmployeeActions(ctx)
			out := &platform.ActionsOutput{}
			out.Body.AllowedActions = actions
			return out, err
		})
	huma.Register(api, huma.Operation{OperationID: "create-employee", Method: http.MethodPost, Path: "/hrm/employees", DefaultStatus: http.StatusCreated},
		func(ctx context.Context, in *employeeInput) (*platform.CreatedOutput, error) {
			return platform.Created(s.CreateEmployee(ctx, in.Body))
		})
	huma.Register(api, huma.Operation{OperationID: "get-employee", Method: http.MethodGet, Path: "/hrm/employees/{id}"},
		func(ctx context.Context, in *platform.IDInput) (*employeeOutput, error) {
			e, err := s.Employee(ctx, in.ID)
			return &employeeOutput{Body: e}, err
		})
	huma.Register(api, huma.Operation{OperationID: "update-employee", Method: http.MethodPut, Path: "/hrm/employees/{id}", DefaultStatus: http.StatusNoContent},
		func(ctx context.Context, in *updateEmployeeInput) (*struct{}, error) {
			return nil, s.UpdateEmployee(ctx, in.ID, in.Body.EmployeeInput, in.Body.Version)
		})
	huma.Register(api, huma.Operation{OperationID: "patch-employee", Method: http.MethodPatch, Path: "/hrm/employees/{id}",
		Summary: "Change some fields of an employee",
		Description: "Changes the fields sent and returns the employee as saved; a field left out is unchanged, null clears it. " +
			"null for full_name or hire_date is invalid_request; a version other than the stored one is version_conflict."},
		func(ctx context.Context, in *patchEmployeeInput) (*employeeOutput, error) {
			sent, err := platform.Present(in.RawBody, "full_name", "hire_date")
			if err != nil {
				return nil, err
			}
			e, err := s.PatchEmployee(ctx, in.ID, in.Body, sent)
			return &employeeOutput{Body: e}, err
		})
	huma.Register(api, huma.Operation{OperationID: "reveal-employee-sensitive", Method: http.MethodGet, Path: "/hrm/employees/{id}/sensitive/{field}",
		Description: "Each call is audited."},
		func(ctx context.Context, in *sensitiveInput) (*sensitiveOutput, error) {
			v, err := s.RevealSensitive(ctx, in.ID, in.Field)
			out := &sensitiveOutput{CacheControl: "no-store"}
			out.Body.Value = v
			return out, err
		})
	huma.Register(api, huma.Operation{OperationID: "find-same-national-id", Method: http.MethodGet, Path: "/hrm/employees/{id}/same-national-id",
		Description: "The profiles with the employee's national ID that are not joined to them. Needs hrm.employee.sensitive at the employee's unit."},
		func(ctx context.Context, in *platform.IDInput) (*sameNationalIDOutput, error) {
			out, err := s.SameNationalID(ctx, in.ID)
			return &sameNationalIDOutput{CacheControl: "no-store", Body: out}, err
		})
	huma.Register(api, huma.Operation{OperationID: "match-person", Method: http.MethodGet, Path: "/hrm/employees/{id}/person/{other}",
		Description: "Compares the papers of two profiles before they are joined. Needs hrm.employee.edit and hrm.employee.sensitive at both units. Errors: person_joined."},
		func(ctx context.Context, in *personInput) (*personMatchOutput, error) {
			out, err := s.MatchPerson(ctx, in.ID, in.Other)
			return &personMatchOutput{CacheControl: "no-store", Body: out}, err
		})
	huma.Register(api, huma.Operation{OperationID: "join-person", Method: http.MethodPut, Path: "/hrm/employees/{id}/person/{other}", DefaultStatus: http.StatusNoContent,
		Summary:     "State that two profiles are jobs of one person",
		Description: "Closed payrolls stay as they are. Needs the same rights as comparing them. Errors: person_joined, person_differs, person_unproven when no number of theirs is the same, person_employed when both are at one legal entity in the same days."},
		func(ctx context.Context, in *personInput) (*struct{}, error) {
			return nil, s.JoinPerson(ctx, in.ID, in.Other)
		})
	huma.Register(api, huma.Operation{OperationID: "split-person", Method: http.MethodDelete, Path: "/hrm/employees/{id}/person", DefaultStatus: http.StatusNoContent,
		Summary:     "Take a job joined by mistake apart from the person's others",
		Description: "Errors: person_alone, person_paid when a payroll closed since may stand on their being one."},
		func(ctx context.Context, in *platform.IDInput) (*struct{}, error) {
			return nil, s.SplitPerson(ctx, in.ID)
		})
	huma.Register(api, huma.Operation{OperationID: "list-work-history", Method: http.MethodGet, Path: "/hrm/employees/{id}/work-history"},
		func(ctx context.Context, in *platform.IDInput) (*workHistoryOutput, error) {
			items, err := s.WorkHistory(ctx, in.ID)
			return &workHistoryOutput{Body: items}, err
		})
	huma.Register(api, huma.Operation{OperationID: "list-employee-facts", Method: http.MethodGet, Path: "/hrm/employees/{id}/facts",
		Description: "What the policy has the employee state for insurance and tax, such as nationality or a pension, with every statement made. Needs hrm.employee.sensitive at the employee's unit; each call is audited."},
		func(ctx context.Context, in *platform.IDInput) (*employeeFactsOutput, error) {
			f, err := s.EmployeeFacts(ctx, in.ID)
			return &employeeFactsOutput{CacheControl: "no-store", Body: f}, err
		})
	huma.Register(api, huma.Operation{OperationID: "state-employee-fact", Method: http.MethodPost, Path: "/hrm/employees/{id}/facts", DefaultStatus: http.StatusNoContent,
		Description: "A statement is never edited: a new one holds from its month on, never from a closed payroll period. Needs hrm.employee.edit and hrm.employee.sensitive. Errors: invalid_request, employee_fact_changed when one was made since it was read."},
		func(ctx context.Context, in *employeeFactInput) (*struct{}, error) {
			return nil, s.StateEmployeeFact(ctx, in.ID, in.Body)
		})
	huma.Register(api, huma.Operation{OperationID: "list-dependents", Method: http.MethodGet, Path: "/hrm/employees/{id}/dependents",
		Description: "Each call is audited."},
		func(ctx context.Context, in *platform.IDInput) (*dependentsOutput, error) {
			ds, err := s.Dependents(ctx, in.ID)
			return &dependentsOutput{CacheControl: "no-store", Body: ds}, err
		})
	huma.Register(api, huma.Operation{OperationID: "create-dependent", Method: http.MethodPost, Path: "/hrm/employees/{id}/dependents", DefaultStatus: http.StatusCreated},
		func(ctx context.Context, in *createDependentInput) (*platform.CreatedOutput, error) {
			return platform.Created(s.SaveDependent(ctx, in.ID, 0, in.Body))
		})
	huma.Register(api, huma.Operation{OperationID: "update-dependent", Method: http.MethodPut, Path: "/hrm/employees/{id}/dependents/{dependent}", DefaultStatus: http.StatusNoContent},
		func(ctx context.Context, in *dependentInput) (*struct{}, error) {
			_, err := s.SaveDependent(ctx, in.ID, in.DependentID, in.Body)
			return nil, err
		})
	huma.Register(api, huma.Operation{OperationID: "delete-dependent", Method: http.MethodDelete, Path: "/hrm/employees/{id}/dependents/{dependent}", DefaultStatus: http.StatusNoContent},
		func(ctx context.Context, in *dependentRefInput) (*struct{}, error) {
			return nil, s.DeleteDependent(ctx, in.ID, in.DependentID)
		})
}
