package hrm_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/platform"
)

func dateStr(d pgtype.Date) *string {
	s := d.Time.Format("2006-01-02")
	return &s
}

// Terminated today is still active: the boundary is termination_date < today.
func TestEmployeeListTerminatedTodayIsActive(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	hr := f.ctxFor("hr", "hr@*")
	today, err := f.core.Setting.Today(hr)
	if err != nil {
		t.Fatal(err)
	}
	in := employee("T1", f.a)
	in.TerminationDate = dateStr(today)
	id := must(t)(f.hrm.CreateEmployee(hr, in))
	list := func(status string) hrm.EmployeeList {
		t.Helper()
		l, err := f.hrm.Employees(hr, hrm.EmployeeFilter{Status: status, Sort: "code", Paging: platform.Paging{Page: 1, PageSize: 20}})
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	if l := list(""); len(l.Items) != 1 || l.Items[0].ID != id || l.Items[0].Status != "active" {
		t.Fatalf("all: %+v", l.Items)
	}
	if l := list("active"); l.Total != 1 {
		t.Fatalf("active: %+v", l.Items)
	}
	if l := list("terminated"); l.Total != 0 {
		t.Fatalf("terminated: %+v", l.Items)
	}
}

// A "%" in the search matches a literal percent sign, not everything.
func TestEmployeeListSearchLiteralPercent(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	hr := f.ctxFor("hr", "hr@*")
	must(t)(f.hrm.CreateEmployee(hr, employee("P1", f.a)))
	l, err := f.hrm.Employees(hr, hrm.EmployeeFilter{Q: "%", Sort: "code", Paging: platform.Paging{Page: 1, PageSize: 20}})
	if err != nil {
		t.Fatal(err)
	}
	if l.Total != 0 || len(l.Items) != 0 {
		t.Fatalf("q %% matched %d", l.Total)
	}
}

// The filters combine, and the export holds what the list shows.
func TestEmployeeListFilters(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	hr := f.ctxFor("hr", "hr@*")
	title := must(t)(f.hrm.SaveJobTitle(hr, 0, hrm.JobTitleInput{Name: "Kế toán", Active: true}))
	boss := must(t)(f.hrm.CreateEmployee(hr, employee("M1", f.a)))
	in := employee("R1", f.a)
	in.ManagerID, in.JobTitleID, in.Phone, in.Email = &boss, &title, str("0912345678"), str("ha.tran@example.com")
	report := must(t)(f.hrm.CreateEmployee(hr, in))
	in = employee("R2", f.a)
	in.ManagerID = &report // two levels below M1: not a direct report
	must(t)(f.hrm.CreateEmployee(hr, in))
	for _, c := range []struct {
		name   string
		filter hrm.EmployeeFilter
		want   []string
	}{
		{"phone", hrm.EmployeeFilter{Q: "2345"}, []string{"R1"}},
		{"email", hrm.EmployeeFilter{Q: "HA.TRAN@"}, []string{"R1"}},
		{"job title", hrm.EmployeeFilter{JobTitleID: title}, []string{"R1"}},
		{"direct manager", hrm.EmployeeFilter{ManagerID: boss}, []string{"R1"}},
		{"both", hrm.EmployeeFilter{ManagerID: report, JobTitleID: title}, nil},
	} {
		c.filter.Sort, c.filter.Paging = "code", platform.Paging{Page: 1, PageSize: 20}
		l, err := f.hrm.Employees(hr, c.filter)
		f.check(err)
		var got []string
		for _, e := range l.Items {
			got = append(got, e.Code)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
	if got := codes(f.exportEmployees(hr, fmt.Sprintf(`{"manager_id":%d,"job_title_id":%d,"q":"0912"}`, boss, title))); !slices.Equal(got, []string{"R1"}) {
		t.Errorf("exported %v", got)
	}
}
