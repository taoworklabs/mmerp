package hrm_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/approval"
	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/core/record/recordtest"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/platform"
)

func transferRef(id int64) record.Ref { return record.Ref{Type: "hrm.transfer", ID: id} }

func (f *fixture) transferTo(id int64, to record.Status) error {
	f.t.Helper()
	d, err := f.rec.Get(f.admin, transferRef(id))
	f.check(err)
	return errOf(f.rec.Transition(f.ctxHR(), transferRef(id), d.Version, to))
}

// ctxHR acts as the user hr every fixture's tests create.
func (f *fixture) ctxHR() context.Context {
	f.t.Helper()
	id, err := f.iam.UserIDByLogin(f.admin, "hr")
	f.check(err)
	return platform.WithActor(f.admin, id)
}

// postTransfer moves a transfer straight to posted; no approval rule stands in the way.
func (f *fixture) postTransfer(id int64) error   { return f.transferTo(id, record.Posted) }
func (f *fixture) cancelTransfer(id int64) error { return f.transferTo(id, record.Cancelled) }

func moveTo(date string, unit int64, title, manager *int64) hrm.EmployeeTransferFields {
	return hrm.EmployeeTransferFields{EffectiveDate: date, OrgUnitID: unit, JobTitleID: title, ManagerID: manager}
}

func TestTransferRecordContract(t *testing.T) {
	t.Parallel()
	recordtest.Run(t, func(t *testing.T) recordtest.Harness {
		f := newLeaveFixture(t)
		head := f.ctxFor("head", "hr@*")
		// One employee per document: an employee has one open transfer at a time.
		var mu sync.Mutex
		employees, byRequest := map[int64]int64{}, map[string]int64{}
		employeeFor := func(requestID string) (int64, error) {
			mu.Lock()
			defer mu.Unlock()
			if emp, ok := byRequest[requestID]; ok && requestID != "" {
				return emp, nil
			}
			emp, err := f.hrm.CreateEmployee(f.hr, employee(fmt.Sprintf("Q%d", len(byRequest)+len(employees)), f.a))
			byRequest[requestID] = emp
			return emp, err
		}
		return recordtest.Harness{
			Core: f.core, Actor: f.hr, Admin: f.admin, LegalEntity: f.c, Table: "hrm.transfers",
			Create: func(ctx context.Context, date, requestID string) (record.Ref, error) {
				emp, err := employeeFor(requestID)
				if err != nil {
					return record.Ref{}, err
				}
				id, err := f.hrm.CreateTransfer(ctx, hrm.NewEmployeeTransfer{RequestID: requestID, EmployeeID: emp, EmployeeTransferFields: moveTo(date, f.b, nil, nil)})
				mu.Lock()
				employees[id] = emp
				mu.Unlock()
				return transferRef(id), err
			},
			Edit: func(ctx context.Context, r record.Ref, version int32, date string) error {
				return f.hrm.UpdateTransfer(ctx, r.ID, hrm.EmployeeTransferUpdate{Version: version, EmployeeTransferFields: moveTo(date, f.b, nil, nil)})
			},
			Get:    func(ctx context.Context, r record.Ref) (any, error) { return f.hrm.Transfer(ctx, r.ID) },
			Reject: func(instance int64) error { return f.appr.Reject(head, instance, 1, "không") },
			RequireApproval: func(_ *testing.T, action record.Action) {
				f.check(f.appr.SaveRule(f.admin, "hrm.transfer", action, approval.RuleInput{
					Flow: approval.Flow{{Step: &approval.StepDef{Approver: approval.Approver{Kind: "role", Product: "hrm", Role: "hr"}}}}, MaxLevels: 1, FallbackProduct: "hrm", FallbackRole: "hr",
				}))
			},
			Approve:      func(instance int64) error { return f.appr.Approve(head, instance, 1) },
			BreakPosting: func(_ *testing.T, r record.Ref) { f.closePeriod("2026-03-01", "2026-03-31", r.ID) },
			Effects: func(_ *testing.T, r record.Ref) int {
				var n int
				f.check(f.system.QueryRow(f.admin, `SELECT count(*) FROM hrm.work_history WHERE document_id = $1`, r.ID).Scan(&n))
				return n
			},
		}
	})
}

func TestTransfer(t *testing.T) {
	t.Parallel()
	f := newLeaveFixture(t)
	title := must(t)(f.hrm.SaveJobTitle(f.ctxFor("titles", "hr@*"), 0, hrm.JobTitleInput{Name: "Kế toán", Active: true}))
	e, err := f.hrm.Employee(f.hr, f.emp)
	f.check(err)
	boss := e.ManagerID
	create := func(in hrm.EmployeeTransferFields) (int64, error) {
		return f.hrm.CreateTransfer(f.hr, hrm.NewEmployeeTransfer{EmployeeID: f.emp, EmployeeTransferFields: in})
	}
	refused := func(in hrm.EmployeeTransferFields, code string) {
		t.Helper()
		_, err := create(in)
		wantErr(t, err, code)
	}
	refused(moveTo("2026-03-10", f.a, nil, boss), "transfer_unchanged")
	refused(moveTo("2026-01-04", f.b, nil, boss), "transfer_before_hire")
	refused(moveTo("2026-03-10", f.a, nil, &f.emp), "manager_self")
	d := must(t)(f.iam.CreateOrgUnit(f.admin, iam.OrgUnitInput{Kind: "company", Name: "D"}))
	refused(moveTo("2026-03-10", d, nil, boss), "transfer_legal_entity")
	// Only a transfer changes the place, and not to a unit the actor may not move people into.
	e.OrgUnitID = f.b
	wantErr(t, f.hrm.UpdateEmployee(f.hr, f.emp, hrm.EmployeeInput{EmployeeFields: e.EmployeeFields}, e.Version), "place_via_transfer")
	_, err = f.hrm.CreateTransfer(f.ctxFor("hra", "hr@A"), hrm.NewEmployeeTransfer{EmployeeID: f.emp, EmployeeTransferFields: moveTo("2026-03-10", f.b, nil, boss)})
	wantErr(t, err, "forbidden")

	first := must(t)(create(moveTo("2026-03-10", f.b, &title, boss)))
	refused(moveTo("2026-03-11", f.b, nil, boss), "transfer_exists")
	if e, err = f.hrm.Employee(f.hr, f.emp); err != nil || e.OrgUnitID != f.a || e.Transfer == nil || e.Transfer.ID != first || slices.Contains(e.AllowedActions, "create_transfer") {
		t.Fatalf("drafted: %+v %v", e, err)
	}
	f.check(f.postTransfer(first))
	e, err = f.hrm.Employee(f.hr, f.emp)
	f.check(err)
	if e.OrgUnitID != f.b || e.JobTitleID == nil || *e.JobTitleID != title || e.ManagerID == nil || *e.ManagerID != *boss || e.Transfer != nil || !slices.Contains(e.AllowedActions, "create_transfer") {
		t.Fatalf("posted: %+v", e)
	}
	got, err := f.hrm.Transfer(f.hr, first)
	f.check(err)
	if got.Previous.OrgUnitName != "A" || got.Next.OrgUnitName != "B" || got.Previous.JobTitleName != nil || *got.Next.JobTitleName != "Kế toán" {
		t.Fatalf("transfer %+v", got)
	}
	h, err := f.hrm.WorkHistory(f.hr, f.emp)
	f.check(err)
	if len(h) != 2 || h[0].Transfer == nil || h[0].Transfer.ID != first || h[1].Transfer != nil || *h[1].ToDate != "2026-03-09" {
		t.Fatalf("history %+v", h)
	}
	e.HireDate = "2026-03-10"
	wantErr(t, f.hrm.UpdateEmployee(f.hr, f.emp, hrm.EmployeeInput{EmployeeFields: e.EmployeeFields}, e.Version), "hire_after_transfer")

	// Moves follow each other, and are undone last first.
	refused(moveTo("2026-03-10", f.a, nil, boss), "transfer_before_last")
	second := must(t)(create(moveTo("2026-04-01", f.a, &title, nil)))
	f.check(f.postTransfer(second))
	wantErr(t, f.cancelTransfer(first), "transfer_not_last")
	f.check(f.cancelTransfer(second))
	f.check(f.cancelTransfer(first))
	e, err = f.hrm.Employee(f.hr, f.emp)
	f.check(err)
	if e.OrgUnitID != f.a || e.JobTitleID != nil || *e.ManagerID != *boss {
		t.Fatalf("cancelled: %+v", e.EmployeeFields)
	}

	l, err := f.hrm.Transfers(f.hr, hrm.EmployeeTransferFilter{Sort: "-date", Paging: platform.Paging{Page: 1, PageSize: 20}})
	f.check(err)
	if l.Total != 2 || l.Items[1].OrgUnitName != "B" || l.Items[1].PreviousOrgUnitName != "A" {
		t.Fatalf("list %+v", l)
	}
	if l, err := f.hrm.Transfers(f.e, hrm.EmployeeTransferFilter{Sort: "-date", Paging: platform.Paging{Page: 1, PageSize: 20}}); err != nil || l.Total != 0 {
		t.Fatalf("employee sees %+v %v", l, err)
	}
}

// From the hire date a transfer corrects the first entry; cancelling gives the old one back.
func TestTransferFromHireDate(t *testing.T) {
	t.Parallel()
	f := newLeaveFixture(t)
	fix := must(t)(f.hrm.CreateTransfer(f.hr, hrm.NewEmployeeTransfer{EmployeeID: f.emp, EmployeeTransferFields: moveTo("2026-01-05", f.b, nil, nil)}))
	f.check(f.postTransfer(fix))
	again := must(t)(f.hrm.CreateTransfer(f.hr, hrm.NewEmployeeTransfer{EmployeeID: f.emp, EmployeeTransferFields: moveTo("2026-01-05", f.c, nil, nil)}))
	f.check(f.postTransfer(again))
	unit := func() string {
		t.Helper()
		h, err := f.hrm.WorkHistory(f.hr, f.emp)
		f.check(err)
		if len(h) != 1 || h[0].FromDate != "2026-01-05" {
			t.Fatalf("history %+v", h)
		}
		return h[0].OrgUnitName
	}
	if u := unit(); u != "C" {
		t.Fatalf("in %s", u)
	}
	wantErr(t, f.cancelTransfer(fix), "transfer_not_last")
	f.check(f.cancelTransfer(again))
	if u := unit(); u != "B" {
		t.Fatalf("in %s", u)
	}
	f.check(f.cancelTransfer(fix))
	if u := unit(); u != "A" {
		t.Fatalf("in %s", u)
	}
}

// A transfer approved ahead changes the profile only when its date comes, once.
func TestTransferAheadOfItsDate(t *testing.T) {
	t.Parallel()
	f := newLeaveFixture(t)
	id := must(t)(f.hrm.CreateTransfer(f.hr, hrm.NewEmployeeTransfer{EmployeeID: f.emp, EmployeeTransferFields: moveTo("2099-03-10", f.b, nil, nil)}))
	f.check(f.postTransfer(id))
	unit := func() int64 {
		t.Helper()
		e, err := f.hrm.Employee(f.hr, f.emp)
		f.check(err)
		return e.OrgUnitID
	}
	f.check(f.hrm.PlaceEmployees(f.admin, "2099-03-09"))
	if unit() != f.a {
		t.Fatal("moved a day early")
	}
	version := f.version(f.emp)
	f.check(f.hrm.PlaceEmployees(f.admin, "2099-03-10"))
	f.check(f.hrm.PlaceEmployees(f.admin, "2099-03-11"))
	if unit() != f.b || f.version(f.emp) != version+1 {
		t.Fatalf("unit %d, version %d after %d", unit(), f.version(f.emp), version)
	}
}

func TestTransferManagerCycle(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	hr := f.ctxFor("hr", "hr@*")
	boss := must(t)(f.hrm.CreateEmployee(hr, employee("M", f.a)))
	in := employee("E", f.a)
	in.ManagerID = &boss
	e := must(t)(f.hrm.CreateEmployee(hr, in))
	move := func(emp int64, date string, manager *int64) (int64, error) {
		return f.hrm.CreateTransfer(hr, hrm.NewEmployeeTransfer{EmployeeID: emp, EmployeeTransferFields: moveTo(date, f.a, nil, manager)})
	}
	_, err := move(boss, "2026-03-01", &e)
	wantErr(t, err, "manager_cycle")
	// The two swap: E leaves M on the day M goes under E, but not before it.
	f.check(f.postTransfer(must(t)(move(e, "2099-04-01", nil))))
	_, err = move(boss, "2099-03-31", &e)
	wantErr(t, err, "manager_cycle")
	swap := must(t)(move(boss, "2099-04-01", &e))
	f.check(f.postTransfer(swap))
	// Taking E's move back would close the loop on that day.
	var first int64
	f.check(f.system.QueryRow(f.admin, `SELECT id FROM hrm.transfers WHERE employee_id = $1`, e).Scan(&first))
	wantErr(t, f.cancelTransfer(first), "manager_cycle")
}

func TestTransferClosedPeriodAndTermination(t *testing.T) {
	t.Parallel()
	f := newLeaveFixture(t)
	draft := func(emp int64, date string) (int64, error) {
		return f.hrm.CreateTransfer(f.hr, hrm.NewEmployeeTransfer{EmployeeID: emp, EmployeeTransferFields: moveTo(date, f.b, nil, nil)})
	}
	id := must(t)(draft(f.emp, "2026-03-10"))
	f.closePeriod("2026-03-01", "2026-03-31", id)
	wantErr(t, f.postTransfer(id), "payroll_period_closed")
	leaver := employee("L", f.a)
	leaver.TerminationDate = str("2099-05-31")
	emp := must(t)(f.hrm.CreateEmployee(f.hr, leaver))
	_, err := draft(emp, "2099-06-01")
	wantErr(t, err, "transfer_after_termination")
	f.check(f.postTransfer(must(t)(draft(emp, "2099-05-31"))))
}

// Sending and cancelling move the employee as much as drafting does, so each asks the same
// rights of whoever does it.
func TestTransferRightsOfEveryActor(t *testing.T) {
	t.Parallel()
	f := newLeaveFixture(t)
	draft := func(date string, unit int64) int64 {
		return must(t)(f.hrm.CreateTransfer(f.hr, hrm.NewEmployeeTransfer{EmployeeID: f.emp, EmployeeTransferFields: moveTo(date, unit, nil, nil)}))
	}
	refused := func(ctx context.Context, id int64, to record.Status) {
		t.Helper()
		d, err := f.rec.Get(f.admin, transferRef(id))
		f.check(err)
		wantErr(t, errOf(f.rec.Transition(ctx, transferRef(id), d.Version, to)), "forbidden")
		action := string(record.Post)
		if to == record.Cancelled {
			action = string(record.Cancel)
		}
		if got, err := f.hrm.Transfer(ctx, id); err != nil || slices.Contains(got.AllowedActions, action) {
			t.Fatalf("offers %s: %v %v", action, got.AllowedActions, err)
		}
	}
	onlyA := f.ctxFor("only_a", "hr@A")
	sensA := f.ctxFor("sens_a", "hr@*", "sensitive_viewer@A")
	sensB := f.ctxFor("sens_b", "hr@*", "sensitive_viewer@B")

	id := draft("2026-03-10", f.b)
	refused(onlyA, id, record.Posted)
	refused(sensB, id, record.Posted)
	f.check(f.postTransfer(id))

	refused(onlyA, id, record.Cancelled)
	refused(sensA, id, record.Cancelled)
	// What the next transfer moves the employee from stays put while it is open.
	next := draft("2026-04-01", f.a)
	wantErr(t, f.cancelTransfer(id), "transfer_exists")
	f.check(f.rec.Delete(f.hr, transferRef(next), 1))
	f.check(f.cancelTransfer(id))
}

// The decision prints both places, and keeps those it was posted with.
func TestTransferPrint(t *testing.T) {
	t.Parallel()
	f := newLeaveFixture(t)
	title := must(t)(f.hrm.SaveJobTitle(f.hr, 0, hrm.JobTitleInput{Name: "Kế toán", Active: true}))
	in := moveTo("2026-03-10", f.b, &title, nil)
	in.Reason = str("Mở phòng mới")
	id := must(t)(f.hrm.CreateTransfer(f.hr, hrm.NewEmployeeTransfer{EmployeeID: f.emp, EmployeeTransferFields: in}))
	f.check(f.postTransfer(id))
	parts, err := f.hrm.TransferPrint(f.hr, id)
	f.check(err)
	var got struct {
		Number        string        `json:"number"`
		EmployeeName  string        `json:"employee_name"`
		EffectiveDate string        `json:"effective_date"`
		Previous      hrm.WorkPlace `json:"previous"`
		Next          hrm.WorkPlace `json:"next"`
		Reason        string        `json:"reason"`
	}
	f.check(json.Unmarshal(parts[0].Data, &got))
	if got.Number != "LC-2026-00001" || got.EmployeeName != "Nhân viên E" || got.EffectiveDate != "2026-03-10" || got.Reason != "Mở phòng mới" ||
		got.Previous.OrgUnitName != "A" || got.Previous.JobTitleName != nil || got.Previous.ManagerName == nil ||
		got.Next.OrgUnitName != "B" || got.Next.JobTitleName == nil || *got.Next.JobTitleName != "Kế toán" || got.Next.ManagerName != nil {
		t.Fatalf("print data %+v", got)
	}
	job, err := f.core.DataIO.StartExport(f.hr, "printing.hrm.transfer", fmt.Appendf(nil, `{"id":%d}`, id))
	f.check(err)
	f.wantJob(job, "completed")
}
