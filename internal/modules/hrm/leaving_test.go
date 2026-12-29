package hrm_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// Seeing an employee is not knowing they are about to leave: every read of the last day still to
// come needs hrm.termination.view at their unit. One already past is what the status says.
func TestLeavingDateNeedsTerminationView(t *testing.T) {
	t.Parallel()
	f := newLeaveFixture(t)
	today, err := f.core.Setting.Today(f.hr)
	f.check(err)
	day := func(n int) string { return today.Time.AddDate(0, 0, n).Format("2006-01-02") }
	add := func(code string, unit int64, last string) int64 {
		in := employee(code, unit)
		in.TerminationDate = &last
		return must(t)(f.hrm.CreateEmployee(f.hr, in))
	}
	soonA, soonB, last, gone := add("SA", f.a, day(10)), add("SB", f.b, day(10)), add("TD", f.a, day(0)), add("GO", f.a, day(-10))
	// A date a termination set and its cancelling took back is news too.
	back := must(t)(f.hrm.CreateEmployee(f.hr, employee("BK", f.a)))
	doc := must(t)(f.hrm.CreateTermination(f.hr, hrm.NewTermination{EmployeeID: back, TerminationFields: quit(day(20), "mutual_agreement")}))
	f.check(f.postTermination(doc))
	f.check(f.cancelTermination(doc))

	type reader struct {
		name string
		ctx  context.Context
		sees map[int64]bool
	}
	for _, r := range []reader{
		{"hr", f.hr, map[int64]bool{soonA: true, soonB: true, last: true, gone: true, back: true}},
		{"viewer", f.ctxFor("viewer", "viewer@*"), map[int64]bool{gone: true}},
		{"viewer, hr at A", f.ctxFor("mixed", "viewer@*", "hr@A"), map[int64]bool{soonA: true, last: true, gone: true, back: true}},
	} {
		list, err := f.hrm.Employees(r.ctx, hrm.EmployeeFilter{Sort: "code", Paging: platform.Paging{Page: 1, PageSize: 50}})
		f.check(err)
		listed := map[int64]bool{}
		for _, e := range list.Items {
			listed[e.ID] = e.TerminationDate != nil
		}
		sheet := map[string]string{}
		for _, row := range f.exportEmployees(r.ctx, `{}`)[1:] {
			if len(row) > 10 {
				sheet[row[0]] = row[10]
			}
		}
		for id, code := range map[int64]string{soonA: "SA", soonB: "SB", last: "TD", gone: "GO", back: "BK"} {
			name := r.name + " " + code
			sees, dated := r.sees[id], r.sees[id] && id != back
			if listed[id] != dated {
				t.Errorf("%s: list shows the date: %v", name, listed[id])
			}
			e, err := f.hrm.Employee(r.ctx, id)
			f.check(err)
			if (e.TerminationDate != nil) != dated {
				t.Errorf("%s: profile date %v", name, e.TerminationDate)
			}
			if want := map[bool]string{true: "terminated", false: "active"}[id == gone]; e.Status != want {
				t.Errorf("%s: status %s", name, e.Status)
			}
			if (sheet[code] != "") != dated {
				t.Errorf("%s: export has %q", name, sheet[code])
			}
			w, err := f.hrm.WorkHistory(r.ctx, id)
			f.check(err)
			if (w[0].ToDate != nil) != dated {
				t.Errorf("%s: work history ends %v", name, w[0].ToDate)
			}
			h, err := f.rec.History(r.ctx, record.Ref{Type: "hrm.employee", ID: id})
			f.check(err)
			if got := strings.Contains(fmt.Sprint(h), "termination_date"); got != sees {
				t.Errorf("%s: history names the date: %v", name, got)
			}
			// What else happened still shows, and nothing is left as an empty change.
			if len(h) == 0 || h[0].Action != "hrm.employee_created" {
				t.Errorf("%s: history %v", name, h)
			}
			for _, x := range h {
				if c, ok := x.Data["changes"].(map[string]any); ok && len(c) == 0 {
					t.Errorf("%s: empty entry %s", name, x.Action)
				}
			}
		}
	}
}

// A file made while the actor could know who is leaving stops downloading once they no longer may;
// one without such a date keeps downloading.
func TestLeavingDateInKeptExport(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	hr := f.ctxFor("hr", "hr@*", "viewer@*")
	today, err := f.core.Setting.Today(hr)
	f.check(err)
	for code, days := range map[string]int{"SOON": 10, "GONE": -10} {
		in := employee(code, f.a)
		in.TerminationDate = str(today.Time.AddDate(0, 0, days).Format("2006-01-02"))
		must(t)(f.hrm.CreateEmployee(hr, in))
	}
	files := map[string]string{}
	for _, code := range []string{"SOON", "GONE"} {
		job, err := f.core.DataIO.StartExport(hr, "hrm.employees", []byte(`{"q":"`+code+`"}`))
		f.check(err)
		f.wantJob(job, "completed")
		j, err := f.core.DataIO.Job(hr, job)
		f.check(err)
		files[code] = *j.FileID
	}
	download := func(code string) error {
		_, file, err := f.core.DataIO.File(hr, files[code])
		if err == nil {
			f.check(file.Close())
		}
		return err
	}
	f.check(download("SOON"))
	user, _ := platform.ActorFrom(hr)
	grants, err := f.iam.UserRoles(f.admin, user)
	f.check(err)
	for _, g := range grants {
		if g.Role == "hr" {
			f.check(f.iam.RevokeRole(f.admin, user, g.ID))
		}
	}
	if download("SOON") == nil {
		t.Error("the file with a coming last day still downloads")
	}
	f.check(download("GONE"))
}

// Timesheets and attendance name each employee's last day, and saving a profile compares it, without
// asking for hrm.termination.view: whoever may do either may know. A role that breaks this must
// first guard those reads (see leaving).
func TestRolesThatMeetLastDaysMayKnowThem(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	for _, r := range f.iam.Roles() {
		if r.Product != "hrm" || slices.Contains(r.Permissions, hrm.PermTerminationView) {
			continue
		}
		for _, p := range []string{hrm.PermEdit, hrm.PermTimesheetView, hrm.PermTimesheetEdit} {
			if slices.Contains(r.Permissions, p) {
				t.Errorf("role %s has %s without %s", r.Role, p, hrm.PermTerminationView)
			}
		}
	}
}
