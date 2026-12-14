package hrm_test

import (
	"cmp"
	"context"
	"errors"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"

	"github.com/taoworklabs/mmerp/internal/core/approval"
	"github.com/taoworklabs/mmerp/internal/core/coretest"
	"github.com/taoworklabs/mmerp/internal/core/dataio"
	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/core/notification"
	"github.com/taoworklabs/mmerp/internal/core/numbering"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/platform"
	"github.com/taoworklabs/mmerp/internal/platform/pgtest"
	"github.com/taoworklabs/mmerp/internal/shared/posting"
)

type fixture struct {
	t      *testing.T
	core   *coretest.Core
	system platform.Conn // writable, for the test's own reads and seeding; services get core.Pool
	iam    *iam.Service
	rec    *record.Service
	appr   *approval.Service
	hrm    *hrm.Service
	num    *numbering.Service
	jobs   *river.Client[pgx.Tx]
	admin  context.Context
	c      int64 // company
	a, b   int64 // departments
	ctxFor func(login string, grants ...string) context.Context
}

// version reads employee id's version, for an edit made on what is stored now.
func (f *fixture) version(id int64) int32 {
	f.t.Helper()
	var v int32
	if err := f.system.QueryRow(context.Background(), "SELECT version FROM hrm.employees WHERE id = $1", id).Scan(&v); err != nil {
		f.t.Fatal(err)
	}
	return v
}

// newFixture builds company C with departments A and B. ctxFor creates a user
// with grants like "hr@A" or "viewer@*" and returns a ctx acting as them.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	core := coretest.New(t, "hrm")
	pool, ctx, ids, rec, num := core.Pool, core.Ctx, core.IAM, core.Record, core.Numbering
	h := hrm.NewService(hrm.Deps{IAM: ids, Record: rec, Audit: core.Audit, Setting: core.Setting, DataIO: core.DataIO,
		Printing: core.Printing, Posting: posting.NewService(posting.Hooks{}), Numbering: num})
	// Jobs are queued in ctx's transaction and worked only once work is called.
	workers := river.NewWorkers()
	hrm.Module(h).Workers(workers)
	dataio.Module(core.DataIO).Workers(workers)
	files := platform.Files{Dir: t.TempDir()}
	var jobs *river.Client[pgx.Tx]
	base := func(c context.Context) context.Context {
		c = platform.WithJobNotifier(platform.WithKeyring(platform.WithProducts(platform.WithDB(c, pool), []string{"hrm"}), pgtest.Keyring()), notification.JobEnded)
		return platform.WithFiles(platform.WithJobs(c, jobs), files)
	}
	jobs, err := river.NewClient(riverpgxv5.New(pgtest.System(t, pool)), &river.Config{
		Queues: map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 2}}, Workers: workers,
		Logger:     slog.New(slog.NewTextHandler(io.Discard, nil)),
		Middleware: []rivertype.Middleware{platform.JobMiddleware(base)},
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx = platform.WithFiles(platform.WithJobs(ctx, jobs), files)
	admin := platform.WithJobs(core.Admin, jobs)
	c := must(t)(ids.CreateOrgUnit(admin, iam.OrgUnitInput{Kind: "company", Name: "C"}))
	f := &fixture{t: t, core: core, system: pgtest.System(t, pool), iam: ids, rec: rec, appr: core.Approval, hrm: h, num: num, jobs: jobs, admin: admin, c: c}
	f.a = must(t)(ids.CreateOrgUnit(admin, iam.OrgUnitInput{ParentID: &c, Kind: "department", Name: "A"}))
	f.b = must(t)(ids.CreateOrgUnit(admin, iam.OrgUnitInput{ParentID: &c, Kind: "department", Name: "B"}))
	f.ctxFor = func(login string, grants ...string) context.Context {
		t.Helper()
		id := must(t)(ids.CreateUser(admin, login, login, "long enough"))
		for _, g := range grants {
			role, unit, _ := strings.Cut(g, "@")
			var u *int64
			switch unit {
			case "A":
				u = &f.a
			case "B":
				u = &f.b
			}
			must(t)(ids.GrantRole(admin, id, "hrm", role, u))
		}
		return platform.WithActor(ctx, id)
	}
	return f
}

func must(t *testing.T) func(int64, error) int64 {
	return func(v int64, err error) int64 {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func str(s string) *string { return &s }

func employee(code string, unit int64) hrm.NewEmployee {
	return hrm.NewEmployee{Code: code, EmployeeInput: hrm.EmployeeInput{EmployeeFields: hrm.EmployeeFields{FullName: "Nhân viên " + code, OrgUnitID: unit, HireDate: "2026-01-05"}}}
}

// An edit made on an older version of the employee is refused and changes nothing, whether it
// comes from the profile or the attendance card; each saved edit moves the version on.
func TestEmployeeVersionConflict(t *testing.T) {
	f := newFixture(t)
	hr := f.ctxFor("hr", "hr@A")
	id := must(t)(f.hrm.CreateEmployee(hr, employee("V1", f.a)))
	read := func() hrm.Employee {
		e, err := f.hrm.Employee(hr, id)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	opened := read()
	// Two cards opened on the same version: the first save wins, the second is refused.
	personal := hrm.EmployeeInput{EmployeeFields: opened.EmployeeFields}
	personal.Phone = str("0912 345 678")
	if err := f.hrm.UpdateEmployee(hr, id, personal, opened.Version); err != nil {
		t.Fatal(err)
	}
	main := hrm.EmployeeInput{EmployeeFields: opened.EmployeeFields}
	main.FullName = "Nhân viên V1 mới"
	wantErr(t, f.hrm.UpdateEmployee(hr, id, main, opened.Version), "version_conflict")
	saved := read()
	if saved.Phone == nil || *saved.Phone != "0912 345 678" || saved.FullName != "Nhân viên V1" {
		t.Fatalf("after the refused save: phone %v, name %q", saved.Phone, saved.FullName)
	}
	if saved.Version != opened.Version+1 {
		t.Fatalf("version %d after one save on %d", saved.Version, opened.Version)
	}
	wantErr(t, f.hrm.SetEmployeeAttendance(hr, id, hrm.EmployeeAttendance{AttendanceCode: str("77"), Version: opened.Version}), "version_conflict")
	if err := f.hrm.SetEmployeeAttendance(hr, id, hrm.EmployeeAttendance{AttendanceCode: str("77"), Version: saved.Version}); err != nil {
		t.Fatal(err)
	}
	if after := read(); after.Version != saved.Version+1 || after.AttendanceCode == nil || *after.AttendanceCode != "77" {
		t.Fatalf("after the attendance save: version %d, code %v", after.Version, after.AttendanceCode)
	}
}

// A patch changes only the fields it names: a value sets one, null clears it, a left-out one
// keeps what is stored, even when another edit saved it after the patch was opened.
func TestPatchEmployee(t *testing.T) {
	f := newFixture(t)
	hr := f.ctxFor("hr", "hr@A", "hr@B")
	sens := f.ctxFor("sens", "hr@A", "sensitive_viewer@A")
	in := employee("P1", f.a)
	in.Phone, in.Email = str("0901"), str("p1@example.com")
	id := must(t)(f.hrm.CreateEmployee(hr, in))
	all := func(keys ...string) map[string]bool {
		m := map[string]bool{}
		for _, k := range keys {
			m[k] = true
		}
		return m
	}

	opened := f.version(id)
	e, err := f.hrm.PatchEmployee(hr, id, hrm.EmployeePatch{Version: opened, Phone: str("0912"), Email: nil}, all("phone", "email"))
	if err != nil {
		t.Fatal(err)
	}
	if e.Phone == nil || *e.Phone != "0912" || e.Email != nil || e.FullName != "Nhân viên P1" || e.Version != opened+1 {
		t.Fatalf("after the patch: %+v", e)
	}
	// The same patch on the old version is refused and saves nothing.
	_, err = f.hrm.PatchEmployee(hr, id, hrm.EmployeePatch{Version: opened, FullName: str("Đổi tên")}, all("full_name"))
	wantErr(t, err, "version_conflict")

	// A field set in the struct but not sent is not written.
	e, err = f.hrm.PatchEmployee(hr, id, hrm.EmployeePatch{Version: e.Version, FullName: str("Tên mới"), Phone: nil}, all("full_name"))
	if err != nil || e.FullName != "Tên mới" || e.Phone == nil || *e.Phone != "0912" {
		t.Fatalf("name patch: %+v %v", e, err)
	}
	var data string
	f.check(f.system.QueryRow(f.admin, `SELECT data::text FROM audit.log WHERE action = 'hrm.employee_updated' AND doc_id = $1 ORDER BY id DESC LIMIT 1`, id).Scan(&data))
	if !strings.Contains(data, "full_name") || strings.Contains(data, "phone") {
		t.Fatalf("audit of the name patch = %s", data)
	}

	// Moving to B needs edit rights there; the move keeps the other fields.
	viewer := f.ctxFor("hr_a_only", "hr@A")
	_, err = f.hrm.PatchEmployee(viewer, id, hrm.EmployeePatch{Version: e.Version, OrgUnitID: &f.b}, all("org_unit_id"))
	if !errors.Is(err, platform.ErrForbidden) {
		t.Fatalf("move by hr of A only: %v", err)
	}
	e, err = f.hrm.PatchEmployee(hr, id, hrm.EmployeePatch{Version: e.Version, OrgUnitID: &f.b}, all("org_unit_id"))
	if err != nil || e.OrgUnitID != f.b || e.FullName != "Tên mới" {
		t.Fatalf("move: %+v %v", e, err)
	}
	e, err = f.hrm.PatchEmployee(hr, id, hrm.EmployeePatch{Version: e.Version, OrgUnitID: &f.a}, all("org_unit_id"))
	if err != nil {
		t.Fatal(err)
	}

	// Sensitive values need their own permission and change only the fields listed.
	_, err = f.hrm.PatchEmployee(hr, id, hrm.EmployeePatch{Version: e.Version, Sensitive: &hrm.SensitiveValues{TaxCode: str("8001")}}, all("sensitive"))
	if !errors.Is(err, platform.ErrForbidden) {
		t.Fatalf("hr without the sensitive role: %v", err)
	}
	e, err = f.hrm.PatchEmployee(sens, id, hrm.EmployeePatch{Version: e.Version, Sensitive: &hrm.SensitiveValues{TaxCode: str("8001"), NationalID: str("079123456789")}}, all("sensitive"))
	if err != nil {
		t.Fatal(err)
	}
	e, err = f.hrm.PatchEmployee(sens, id, hrm.EmployeePatch{Version: e.Version, Sensitive: &hrm.SensitiveValues{TaxCode: str("")}}, all("sensitive"))
	if err != nil || e.Sensitive.TaxCode || !e.Sensitive.NationalID {
		t.Fatalf("clearing the tax code: %+v %v", e.Sensitive, err)
	}

	// The manager and the account link may be cleared again.
	mgr := must(t)(f.hrm.CreateEmployee(hr, employee("P2", f.a)))
	e, err = f.hrm.PatchEmployee(hr, id, hrm.EmployeePatch{Version: e.Version, ManagerID: &mgr}, all("manager_id"))
	if err != nil || e.ManagerID == nil || *e.ManagerID != mgr {
		t.Fatalf("set manager: %+v %v", e.ManagerID, err)
	}
	e, err = f.hrm.PatchEmployee(hr, id, hrm.EmployeePatch{Version: e.Version}, all("manager_id"))
	if err != nil || e.ManagerID != nil {
		t.Fatalf("clear manager: %+v %v", e.ManagerID, err)
	}
}

// An employee saved without a code gets the next one of the series, past typed codes;
// the code then never changes.
func TestIssuedEmployeeCodes(t *testing.T) {
	f := newFixture(t)
	hr := f.ctxFor("hr", "hr@A")
	code := func(id int64) string {
		e, err := f.hrm.Employee(hr, id)
		if err != nil {
			t.Fatal(err)
		}
		return e.Code
	}
	first := must(t)(f.hrm.CreateEmployee(hr, employee("", f.a)))
	if c := code(first); c != "NV00001" {
		t.Fatalf("issued %q", c)
	}
	must(t)(f.hrm.CreateEmployee(hr, employee("nv00002", f.a)))
	if c := code(must(t)(f.hrm.CreateEmployee(hr, employee(" ", f.a)))); c != "NV00003" {
		t.Fatalf("issued past a typed code: %q", c)
	}
	if err := f.hrm.UpdateEmployee(hr, first, employee("", f.a).EmployeeInput, f.version(first)); err != nil {
		t.Fatal(err)
	}
	if c := code(first); c != "NV00001" {
		t.Fatalf("code after edit: %q", c)
	}
	if err := f.num.SetPrefix(f.admin, "hrm.employee", "E-"); err != nil {
		t.Fatal(err)
	}
	if c := code(must(t)(f.hrm.CreateEmployee(hr, employee("", f.a)))); c != "E-00004" {
		t.Fatalf("after a prefix change: %q", c)
	}
}

func TestScopeLimitsEmployees(t *testing.T) {
	f := newFixture(t)
	hrA := f.ctxFor("hr_a", "hr@A")
	viewer := f.ctxFor("viewer_all", "viewer@*")
	nobody := f.ctxFor("nobody")

	ea := must(t)(f.hrm.CreateEmployee(hrA, employee("A1", f.a)))
	if _, err := f.hrm.CreateEmployee(hrA, employee("B1", f.b)); !errors.Is(err, platform.ErrForbidden) {
		t.Fatalf("create outside scope: %v", err)
	}
	eb := must(t)(f.hrm.CreateEmployee(f.ctxFor("hr_b", "hr@B"), employee("B1", f.b)))
	if _, err := f.hrm.CreateEmployee(hrA, employee("a1", f.a)); !errors.Is(err, hrm.ErrCodeTaken) {
		t.Fatalf("duplicate code: %v", err)
	}

	list, err := f.hrm.Employees(hrA, hrm.EmployeeFilter{Sort: "code", Paging: platform.Paging{Page: 1, PageSize: 50}})
	if err != nil || list.Total != 1 || list.Items[0].ID != ea {
		t.Fatalf("hr_a list = %+v %v", list, err)
	}
	if _, err := f.hrm.Employee(hrA, eb); !errors.Is(err, platform.ErrNotFound) {
		t.Fatalf("hr_a reads B: %v", err)
	}
	if list, _ := f.hrm.Employees(viewer, hrm.EmployeeFilter{Sort: "-code", Paging: platform.Paging{Page: 1, PageSize: 50}}); list.Total != 2 || list.Items[0].Code != "B1" {
		t.Fatalf("viewer list = %+v", list)
	}
	if list, _ := f.hrm.Employees(nobody, hrm.EmployeeFilter{Sort: "code", Paging: platform.Paging{Page: 1, PageSize: 50}}); list.Total != 0 {
		t.Fatalf("nobody list = %+v", list)
	}

	e, err := f.hrm.Employee(viewer, ea)
	if err != nil || !slices.Equal(e.AllowedActions, []string{}) {
		t.Fatalf("viewer actions = %v %v", e.AllowedActions, err)
	}
	if err := f.hrm.UpdateEmployee(viewer, ea, employee("A1", f.a).EmployeeInput, f.version(ea)); !errors.Is(err, platform.ErrForbidden) {
		t.Fatalf("viewer edits: %v", err)
	}
	moved := employee("A1", f.b)
	if err := f.hrm.UpdateEmployee(hrA, ea, moved.EmployeeInput, f.version(ea)); !errors.Is(err, platform.ErrForbidden) {
		t.Fatalf("hr_a moves employee out of scope: %v", err)
	}

	e, _ = f.hrm.Employee(hrA, ea)
	if !slices.Equal(e.AllowedActions, []string{"edit", "view_contracts", "edit_attendance", "create_termination"}) {
		t.Fatalf("hr_a actions = %v", e.AllowedActions)
	}
	disabled := platform.WithProducts(hrA, nil)
	if e, _ := f.hrm.Employee(disabled, ea); !slices.Equal(e.AllowedActions, []string{"view_contracts"}) {
		t.Fatalf("product disabled: actions = %v", e.AllowedActions)
	}
}

func TestListFiltersSortAndPages(t *testing.T) {
	f := newFixture(t)
	hr := f.ctxFor("hr", "hr@*")
	for _, c := range []struct {
		code, name, term string
		unit             int64
	}{{"E3", "Cường", "", f.a}, {"E1", "An", "2026-02-01", f.a}, {"E2", "Bình", "", f.b}} {
		in := employee(c.code, c.unit)
		in.FullName = c.name
		if c.term != "" {
			in.TerminationDate = str(c.term)
		}
		must(t)(f.hrm.CreateEmployee(hr, in))
	}
	codes := func(fl hrm.EmployeeFilter) string {
		t.Helper()
		if fl.Sort == "" {
			fl.Sort = "code"
		}
		fl.Page, fl.PageSize = max(fl.Page, 1), cmp.Or(fl.PageSize, 50)
		list, err := f.hrm.Employees(hr, fl)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, it := range list.Items {
			if want := map[string]string{"E1": "terminated"}[it.Code]; it.Status != cmp.Or(want, "active") {
				t.Errorf("%s status = %s", it.Code, it.Status)
			}
			out = append(out, it.Code)
		}
		return strings.Join(out, ",") + "/" + string(rune('0'+list.Total))
	}
	for _, c := range []struct {
		f    hrm.EmployeeFilter
		want string
	}{
		{hrm.EmployeeFilter{}, "E1,E2,E3/3"},
		{hrm.EmployeeFilter{Sort: "-full_name"}, "E3,E2,E1/3"},
		{hrm.EmployeeFilter{Status: "active"}, "E2,E3/2"},
		{hrm.EmployeeFilter{Status: "terminated"}, "E1/1"},
		{hrm.EmployeeFilter{OrgUnitID: f.b}, "E2/1"},
		{hrm.EmployeeFilter{Q: "bìn"}, "E2/1"},
		{hrm.EmployeeFilter{Paging: platform.Paging{PageSize: 20, Page: 2}}, "/3"},
	} {
		if got := codes(c.f); got != c.want {
			t.Errorf("%+v: got %s, want %s", c.f, got, c.want)
		}
	}
}

func TestSensitiveFields(t *testing.T) {
	f := newFixture(t)
	hrA := f.ctxFor("hr_a", "hr@A")
	sens := f.ctxFor("sens_a", "hr@A", "sensitive_viewer@A")

	in := employee("A1", f.a)
	in.Sensitive = &hrm.SensitiveValues{NationalID: str("079123456789")}
	if _, err := f.hrm.CreateEmployee(hrA, in); !errors.Is(err, platform.ErrForbidden) {
		t.Fatalf("hr without sensitive role writes CCCD: %v", err)
	}
	id := must(t)(f.hrm.CreateEmployee(sens, in))
	var createdFor int64
	if err := f.system.QueryRow(t.Context(), `SELECT doc_id FROM audit.log WHERE action = 'hrm.employee_created'`).Scan(&createdFor); err != nil || createdFor != id {
		t.Fatalf("creation audited for %d, want %d (%v)", createdFor, id, err)
	}

	var raw []byte
	if err := f.system.QueryRow(t.Context(), `SELECT national_id FROM hrm.employees WHERE id = $1`, id).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 || strings.Contains(string(raw), "079123456789") {
		t.Fatalf("national_id stored as %q", raw)
	}
	var auditText string
	if err := f.system.QueryRow(t.Context(), `SELECT string_agg(data::text, ' ') FROM audit.log WHERE doc_type = 'hrm.employee'`).Scan(&auditText); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(auditText, "079123456789") || !strings.Contains(auditText, "national_id") {
		t.Fatalf("audit = %s", auditText)
	}

	e, _ := f.hrm.Employee(hrA, id)
	if !e.Sensitive.NationalID || e.Sensitive.TaxCode || slices.Contains(e.AllowedActions, "view_sensitive") || e.SensitiveTail.NationalID != nil {
		t.Fatalf("hr_a sees %+v %+v %v", e.Sensitive, e.SensitiveTail, e.AllowedActions)
	}
	if _, err := f.hrm.RevealSensitive(hrA, id, "national_id"); !errors.Is(err, platform.ErrForbidden) {
		t.Fatalf("hr_a reveals: %v", err)
	}
	// The last four digits come with the detail, unaudited: the view count below stays at the two reveals.
	if e, _ := f.hrm.Employee(sens, id); !slices.Contains(e.AllowedActions, "view_sensitive") || e.SensitiveTail.NationalID == nil || *e.SensitiveTail.NationalID != "6789" || e.SensitiveTail.TaxCode != nil {
		t.Fatalf("sens actions = %v, tails = %+v", e.AllowedActions, e.SensitiveTail)
	}
	v, err := f.hrm.RevealSensitive(sens, id, "national_id")
	if err != nil || v == nil || *v != "079123456789" {
		t.Fatalf("reveal = %v %v", v, err)
	}
	if v, err := f.hrm.RevealSensitive(sens, id, "tax_code"); err != nil || v != nil {
		t.Fatalf("reveal empty = %v %v", v, err)
	}
	var views int
	if err := f.system.QueryRow(t.Context(), `SELECT count(*) FROM audit.log WHERE action = 'hrm.employee_sensitive_viewed' AND doc_id = $1`, id).Scan(&views); err != nil || views != 2 {
		t.Fatalf("view audits = %d %v", views, err)
	}

	// Plain fields edited without touching sensitive ones keep them.
	upd := employee("A1", f.a)
	upd.FullName = "Tên mới"
	if err := f.hrm.UpdateEmployee(hrA, id, upd.EmployeeInput, f.version(id)); err != nil {
		t.Fatal(err)
	}
	if v, _ := f.hrm.RevealSensitive(sens, id, "national_id"); v == nil || *v != "079123456789" {
		t.Fatalf("after plain update: %v", v)
	}
	upd.Sensitive = &hrm.SensitiveValues{NationalID: str("")}
	if err := f.hrm.UpdateEmployee(sens, id, upd.EmployeeInput, f.version(id)); err != nil {
		t.Fatal(err)
	}
	if e, _ := f.hrm.Employee(sens, id); e.Sensitive.NationalID || e.FullName != "Tên mới" {
		t.Fatalf("after clearing: %+v", e)
	}
}

func TestMoveCannotGrantSensitiveAccess(t *testing.T) {
	f := newFixture(t)
	mover := f.ctxFor("mover", "hr@A", "hr@B", "sensitive_viewer@B")
	id := must(t)(f.hrm.CreateEmployee(mover, employee("A1", f.a)))
	if err := f.hrm.UpdateEmployee(mover, id, employee("A1", f.b).EmployeeInput, f.version(id)); !errors.Is(err, platform.ErrForbidden) {
		t.Fatalf("move into own sensitive scope: %v", err)
	}
	both := f.ctxFor("both", "hr@A", "hr@B", "sensitive_viewer@A", "sensitive_viewer@B")
	if err := f.hrm.UpdateEmployee(both, id, employee("A1", f.b).EmployeeInput, f.version(id)); err != nil {
		t.Fatalf("move with sensitive access on both sides: %v", err)
	}
}

func TestManagerAndAccountLinks(t *testing.T) {
	f := newFixture(t)
	hr := f.ctxFor("hr", "hr@*")
	f.ctxFor("an")
	boss := must(t)(f.hrm.CreateEmployee(hr, employee("M", f.a)))
	in := employee("E", f.a)
	in.ManagerID, in.UserLogin = &boss, str("AN")
	e := must(t)(f.hrm.CreateEmployee(hr, in))
	got, _ := f.hrm.Employee(hr, e)
	if got.ManagerName == nil || *got.ManagerName != "Nhân viên M" || got.UserLogin == nil || *got.UserLogin != "an" {
		t.Fatalf("links = %+v", got)
	}
	other := employee("F", f.a)
	other.UserLogin = str("an")
	if _, err := f.hrm.CreateEmployee(hr, other); !errors.Is(err, hrm.ErrUserAlreadyLinked) {
		t.Fatalf("second link: %v", err)
	}
	other.UserLogin = str("ghost")
	if _, err := f.hrm.CreateEmployee(hr, other); !errors.Is(err, hrm.ErrUserNotFound) {
		t.Fatalf("unknown login: %v", err)
	}
	outside := must(t)(f.hrm.CreateEmployee(hr, employee("B", f.b)))
	sub := employee("H", f.a)
	sub.ManagerID = &e
	h := must(t)(f.hrm.CreateEmployee(hr, sub))
	hrA := f.ctxFor("hr_a", "hr@A")
	probe := employee("G", f.a)
	probe.ManagerID = &outside
	if _, err := f.hrm.CreateEmployee(hrA, probe); !errors.Is(err, hrm.ErrManagerNotFound) {
		t.Fatalf("manager outside scope: %v", err)
	}
	cyc := employee("M", f.a)
	cyc.ManagerID = &e
	var perr *platform.Error
	if err := f.hrm.UpdateEmployee(hr, boss, cyc.EmployeeInput, f.version(boss)); !errors.Is(err, hrm.ErrManagerCycle) || !errors.As(err, &perr) || perr.Params["name"] != "E · Nhân viên E" {
		t.Fatalf("manager cycle: %v %+v", err, perr)
	}
	cyc.ManagerID = &boss
	if err := f.hrm.UpdateEmployee(hr, boss, cyc.EmployeeInput, f.version(boss)); !errors.Is(err, hrm.ErrManagerSelf) {
		t.Fatalf("own manager: %v", err)
	}
	// The manager picker for the boss offers neither the boss nor anyone under them.
	list, err := f.hrm.Employees(hr, hrm.EmployeeFilter{ManagerOf: boss, Sort: "code", Paging: platform.Paging{Page: 1, PageSize: 50}})
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range list.Items {
		if it.ID == boss || it.ID == e {
			t.Fatalf("manager_of offers %s", it.Code)
		}
	}
	if list.Total != 1 || list.Items[0].ID != outside {
		t.Fatalf("manager_of = %+v", list.Items)
	}
	// A middle manager: manager_of=e excludes e and everyone under e (h), but
	// boss and outside, which are not under e, are still offered.
	midList, err := f.hrm.Employees(hr, hrm.EmployeeFilter{ManagerOf: e, Sort: "code", Paging: platform.Paging{Page: 1, PageSize: 50}})
	if err != nil {
		t.Fatal(err)
	}
	offered := map[int64]bool{}
	for _, it := range midList.Items {
		offered[it.ID] = true
	}
	if midList.Total != 2 || !offered[boss] || !offered[outside] || offered[e] || offered[h] {
		t.Fatalf("manager_of(middle) = %+v", midList.Items)
	}
}

func TestDependents(t *testing.T) {
	f := newFixture(t)
	hr := f.ctxFor("hr", "hr@A")
	sens := f.ctxFor("sens", "hr@A", "sensitive_viewer@A")
	id := must(t)(f.hrm.CreateEmployee(hr, employee("A1", f.a)))

	d := hrm.DependentInput{FullName: "Con", Relationship: "child", DeductionFrom: str("2026-01")}
	if _, err := f.hrm.SaveDependent(hr, id, 0, d); !errors.Is(err, platform.ErrForbidden) {
		t.Fatalf("hr without sensitive: %v", err)
	}
	did := must(t)(f.hrm.SaveDependent(sens, id, 0, d))
	d.FullName = "Con út"
	must(t)(f.hrm.SaveDependent(sens, id, did, d))
	ds, err := f.hrm.Dependents(sens, id)
	if err != nil || len(ds) != 1 || ds[0].FullName != "Con út" || ds[0].ID != did {
		t.Fatalf("dependents = %+v %v", ds, err)
	}
	if _, err := f.hrm.Dependents(hr, id); !errors.Is(err, platform.ErrForbidden) {
		t.Fatalf("hr reads dependents: %v", err)
	}
	if err := f.hrm.DeleteDependent(sens, id, did); err != nil {
		t.Fatal(err)
	}
	if err := f.hrm.DeleteDependent(sens, id, did); !errors.Is(err, platform.ErrNotFound) {
		t.Fatalf("delete twice: %v", err)
	}
	var stored string
	_ = f.system.QueryRow(t.Context(), `SELECT string_agg(data::text, ' ') FROM audit.log WHERE doc_type = 'hrm.employee'`).Scan(&stored)
	if strings.Contains(stored, "Con") {
		t.Fatalf("dependent in clear in audit: %s", stored)
	}
}

func TestEmployeeActions(t *testing.T) {
	f := newFixture(t)
	for _, c := range []struct {
		ctx  context.Context
		want []string
	}{
		{f.ctxFor("viewer", "viewer@*"), []string{}},
		{f.ctxFor("hr_a", "hr@A"), []string{"create", "import_employees"}},
		{f.ctxFor("sens_a", "hr@A", "sensitive_viewer@B"), []string{"create", "view_sensitive", "import_employees"}},
	} {
		got, err := f.hrm.EmployeeActions(c.ctx)
		if err != nil || !slices.Equal(got, c.want) {
			t.Errorf("actions = %v %v, want %v", got, err, c.want)
		}
	}
	got, _ := f.hrm.EmployeeActions(platform.WithProducts(f.ctxFor("hr_off", "hr@A", "sensitive_viewer@A"), nil))
	if !slices.Equal(got, []string{"view_sensitive"}) {
		t.Errorf("product disabled: %v", got)
	}
}

func TestRevealFailsWhenItsAuditFails(t *testing.T) {
	f := newFixture(t)
	sens := f.ctxFor("sens", "hr@A", "sensitive_viewer@A")
	in := employee("A1", f.a)
	in.Sensitive = &hrm.SensitiveValues{NationalID: str("079123456789")}
	id := must(t)(f.hrm.CreateEmployee(sens, in))

	if _, err := f.system.Exec(t.Context(), `
		CREATE FUNCTION audit.refuse() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'audit down'; END $$;
		CREATE TRIGGER refuse BEFORE INSERT ON audit.log FOR EACH ROW EXECUTE FUNCTION audit.refuse();`); err != nil {
		t.Fatal(err)
	}
	if v, err := f.hrm.RevealSensitive(sens, id, "national_id"); err == nil || !strings.Contains(err.Error(), "audit down") || v != nil {
		t.Fatalf("reveal without audit = %v, %v; want an error and no value", v, err)
	}
	if _, err := f.hrm.Dependents(sens, id); err == nil || !strings.Contains(err.Error(), "audit down") {
		t.Fatal("dependents listed without audit")
	}
}

// With B under C and D under A, setting A under B while C goes under D closes A→B→C→D→A.
// The two touch four different rows, so only the manager tree lock makes the second wait
// for the first to commit and see the cycle.
func TestManagerCycleFormedAtOnce(t *testing.T) {
	f := newFixture(t)
	hr := f.ctxFor("hr", "hr@*")
	managed := func(code string, manager *int64) hrm.NewEmployee {
		in := employee(code, f.a)
		in.ManagerID = manager
		return in
	}
	c := must(t)(f.hrm.CreateEmployee(hr, managed("C", nil)))
	b := must(t)(f.hrm.CreateEmployee(hr, managed("B", &c)))
	a := must(t)(f.hrm.CreateEmployee(hr, managed("A", nil)))
	d := must(t)(f.hrm.CreateEmployee(hr, managed("D", &a)))
	var second error
	var wg sync.WaitGroup
	if err := platform.InTx(hr, func(ctx context.Context) error {
		if err := f.hrm.UpdateEmployee(ctx, a, managed("A", &b).EmployeeInput, f.version(a)); err != nil {
			return err
		}
		wg.Go(func() { second = f.hrm.UpdateEmployee(hr, c, managed("C", &d).EmployeeInput, f.version(c)) })
		pgtest.AwaitLockWait(t, f.system)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	if !errors.Is(second, hrm.ErrManagerCycle) {
		t.Fatalf("second: %v, want manager_cycle", second)
	}
}
