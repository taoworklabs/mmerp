package hrm_test

import (
	"slices"
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// ownTimesheet posts a timesheet of someone alone, with the days given, or those copied when nil.
func (f *payrollFixture) ownTimesheet(emp int64, month string, days []string) int64 {
	f.t.Helper()
	id := must(f.t)(f.hrm.CreateTimesheet(f.hr, hrm.NewTimesheet{EmployeeID: emp, Month: month}))
	version := int32(1)
	if days != nil {
		lines := []hrm.TimesheetLine{}
		for _, d := range days {
			lines = append(lines, hrm.TimesheetLine{EmployeeID: emp, Date: d, Days: "1"})
		}
		f.check(f.hrm.SaveTimesheet(f.hr, id, hrm.TimesheetUpdate{Version: 1, Month: month, Lines: lines}))
		version = 2
	}
	f.post(record.Ref{Type: "hrm.timesheet", ID: id}, version)
	return id
}

func (f *payrollFixture) cancelTimesheet(id int64) error {
	f.t.Helper()
	ref := record.Ref{Type: "hrm.timesheet", ID: id}
	d, err := f.rec.Get(f.admin, ref)
	f.check(err)
	return errOf(f.rec.Transition(f.pay, ref, d.Version, record.Cancelled))
}

func onSheet(ts hrm.Timesheet) (codes []string, days map[int64]int) {
	days = map[int64]int{}
	for _, e := range ts.Employees {
		codes = append(codes, e.Code)
	}
	for _, l := range ts.Lines {
		days[l.EmployeeID]++
	}
	return codes, days
}

// Someone who leaves has a timesheet of their own, with what their unit's draft had of them; the
// unit's leaves them out, and never counts for them again.
func TestOwnTimesheet(t *testing.T) {
	f, staff := staffed(t)
	v := staff[1]
	unit := must(t)(f.hrm.CreateTimesheet(f.hr, hrm.NewTimesheet{OrgUnitID: f.a, Month: "2026-08"}))
	lines := []hrm.TimesheetLine{}
	for _, emp := range staff {
		for _, d := range []string{"2026-08-03", "2026-08-04", "2026-08-20"} {
			lines = append(lines, hrm.TimesheetLine{EmployeeID: emp, Date: d, Days: "1"})
		}
	}
	f.check(f.hrm.SaveTimesheet(f.hr, unit, hrm.TimesheetUpdate{Version: 1, Month: "2026-08", Lines: lines}))
	create := func(emp int64, month string) error {
		return failed(f.hrm.CreateTimesheet(f.hr, hrm.NewTimesheet{EmployeeID: emp, Month: month}))
	}
	wantErr(t, create(v, "2026-08"), "timesheet_not_leaving")
	f.terminate(v, "2026-08-14", "mutual_agreement", 0)
	wantErr(t, create(v, "2026-07"), "timesheet_not_leaving")

	own := must(t)(f.hrm.CreateTimesheet(f.hr, hrm.NewTimesheet{EmployeeID: v, Month: "2026-08"}))
	wantErr(t, create(v, "2026-08"), "timesheet_exists")
	ts, err := f.hrm.Timesheet(f.hr, own)
	f.check(err)
	if codes, days := onSheet(ts); !slices.Equal(codes, []string{"V"}) || days[v] != 2 || ts.Employee == nil || ts.Employee.Code != "V" || ts.OrgUnitID != f.a {
		t.Errorf("own: %v %v, %+v", codes, days, ts.Employee)
	}
	wantErr(t, f.hrm.SaveTimesheet(f.hr, own, hrm.TimesheetUpdate{Version: 1, Month: "2026-09", Lines: []hrm.TimesheetLine{}}), "timesheet_not_leaving")
	ts, err = f.hrm.Timesheet(f.hr, unit)
	f.check(err)
	if codes, days := onSheet(ts); !slices.Equal(codes, []string{"E", "M", "W"}) || days[v] != 0 || days[f.emp] != 3 {
		t.Errorf("unit: %v %v", codes, days)
	}

	// Neither posted sheet pays them while theirs is a draft.
	f.post(record.Ref{Type: "hrm.timesheet", ID: unit}, 2)
	_, err = f.hrm.CreatePayroll(f.pay, hrm.NewPayroll{LegalEntityID: f.c, Month: "2026-08", PayDate: "2026-08-31"})
	wantErr(t, err, "payroll_timesheets_missing")
	f.post(record.Ref{Type: "hrm.timesheet", ID: own}, 1)
	id := f.paidOn("2026-08", "2026-08-31")
	if a, b := f.line(id, v), f.line(id, f.emp); a.PaidDays != "2" || b.PaidDays != "3" {
		t.Errorf("paid %s and %s days", a.PaidDays, b.PaidDays)
	}
	mine, err := f.hrm.Timesheets(f.hr, hrm.TimesheetFilter{Month: "2026-08", Paging: platform.Paging{Page: 1, PageSize: 50}})
	f.check(err)
	if len(mine.Items) != 2 {
		t.Errorf("lists %+v", mine.Items)
	}

	// The unit's went on without them. Theirs cancelled, nothing pays them until there is another, which
	// starts with the days of the last.
	f.check(f.cancelTimesheet(own))
	if !f.payrollDoc(id).SourcesChanged {
		t.Error("the payroll does not miss their days")
	}
	_, err = f.hrm.CreatePayroll(f.pay, hrm.NewPayroll{LegalEntityID: f.c, Month: "2026-08", PayDate: "2026-08-31"})
	wantErr(t, err, "payroll_timesheets_missing")
	ts, err = f.hrm.Timesheet(f.hr, unit)
	f.check(err)
	if len(ts.Apart) != 1 || ts.Apart[0].Employee.Code != "V" || ts.Apart[0].Timesheet != nil {
		t.Errorf("left out: %+v", ts.Apart)
	}
	again := f.ownTimesheet(v, "2026-08", nil)
	f.recompute(id, "completed")
	if a := f.line(id, v); a.PaidDays != "2" {
		t.Errorf("on another of their own: %s days", a.PaidDays)
	}

	// It stops at their last day, so it goes before the termination; a draft of it too; then theirs goes on.
	var term int64
	f.check(f.system.QueryRow(f.admin, `SELECT id FROM hrm.terminations WHERE employee_id = $1`, v).Scan(&term))
	cancelTermination := func() error {
		d, err := f.rec.Get(f.admin, terminationRef(term))
		f.check(err)
		return errOf(f.rec.Transition(f.pay, terminationRef(term), d.Version, record.Cancelled))
	}
	wantErr(t, cancelTermination(), "termination_own_timesheet")
	f.check(f.cancelTimesheet(again))
	f.check(cancelTermination())
	f.ownTimesheet(v, "2026-08", nil) // the days of theirs, and the 20th from the unit's
	f.recompute(id, "completed")
	if a := f.line(id, v); a.PaidDays != "3" {
		t.Errorf("staying: %s days", a.PaidDays)
	}
}
