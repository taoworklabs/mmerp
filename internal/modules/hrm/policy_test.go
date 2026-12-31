package hrm_test

import (
	"bytes"
	"cmp"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5"

	"github.com/taoworklabs/mmerp/internal/modules/hrm"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/platform"
	"github.com/taoworklabs/mmerp/internal/platform/pgtest"
	"github.com/taoworklabs/mmerp/migrations"
)

const policyMigration = "20261223200000_hrm_policy.sql"

// Every kind of row hrm.legal_params can hold before the upgrade: what tells them apart is who
// saved them, never whether they equal the bundle.
func TestMoveLegalParams(t *testing.T) {
	t.Parallel()
	pool := pgtest.Empty(t)
	ctx := t.Context()
	before, stored, all := fstest.MapFS{}, fstest.MapFS{}, fstest.MapFS{}
	entries, err := migrations.FS.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		raw, err := migrations.FS.ReadFile(e.Name())
		if err != nil {
			t.Fatal(err)
		}
		all[e.Name()] = &fstest.MapFile{Data: raw}
		if e.Name() < policyMigration {
			before[e.Name()] = all[e.Name()]
		}
		if e.Name() <= policyMigration {
			stored[e.Name()] = all[e.Name()]
		}
	}
	if err := platform.Migrate(ctx, pool, before); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO iam.users (login, name, password_hash) VALUES ('pay', 'P', 'x');
		-- Saved in the app: another value, the same value on purpose, a later version, a schedule.
		UPDATE hrm.legal_params SET value = '0.09' WHERE key = 'si_employee';
		INSERT INTO hrm.legal_params VALUES ('base_salary', '2027-01-01', '2700000'), ('pit_brackets', '2027-01-01', '[[10000000,0.05],[null,0.1]]');
		INSERT INTO audit.log (actor_id, action, data) SELECT u.id, 'hrm.legal_param_changed', d FROM iam.users u, (VALUES
			('{"key": "si_employee", "effective_from": "2026-01-01", "old": "0.08", "new": "0.09"}'::jsonb),
			('{"key": "personal_deduction", "effective_from": "2026-01-01", "old": "15500000", "new": "15500000"}'),
			('{"key": "base_salary", "effective_from": "2027-01-01", "old": "", "new": "2700000"}'),
			('{"key": "pit_brackets", "effective_from": "2027-01-01", "old": "", "new": "[[10000000,0.05],[null,0.1]]"}')) v (d);
		-- Changed in the database, no one knows by whom.
		UPDATE hrm.legal_params SET value = '5400000' WHERE key = 'min_wage_region_2'`); err != nil {
		t.Fatal(err)
	}
	if err := platform.Migrate(ctx, pool, stored); err != nil {
		t.Fatal(err)
	}
	// The bundle payrolls were computed with last needs no one's approval at the upgrade.
	if _, err := pool.Exec(ctx, `INSERT INTO hrm.policy_bundles (publisher, country, revision, digest, content) VALUES ('mmerp', 'VN', 'a', 'a', '{}'), ('mmerp', 'VN', 'b', 'b', '{}')`); err != nil {
		t.Fatal(err)
	}
	if err := platform.Migrate(ctx, pool, all); err != nil {
		t.Fatal(err)
	}
	var reviewed string
	if err := pool.QueryRow(ctx, `SELECT string_agg(b.revision || ' ' || r.decision, ', ') FROM hrm.policy_reviews r JOIN hrm.policy_bundles b ON b.id = r.bundle_id`).Scan(&reviewed); err != nil || reviewed != "b approved" {
		t.Errorf("reviewed %q (%v)", reviewed, err)
	}
	type row struct {
		ID, Jurisdiction, From, Content, Origin string
		By                                      bool
	}
	rows, _ := pool.Query(ctx, `SELECT object_id, jurisdiction, effective_from::text, content::text, origin, created_by IS NOT NULL FROM hrm.policy_changes WHERE status = 'approved' ORDER BY 1, 2, 3`)
	got, err := pgx.CollectRows(rows, pgx.RowToStructByPos[row])
	if err != nil {
		t.Fatal(err)
	}
	want := []row{
		{"vn.base_salary", "", "2027-01-01", `{"value": "2700000"}`, "user", true},
		{"vn.min_wage", "vn.r2", "2026-01-01", `{"value": "5400000"}`, "legacy_unknown", false},
		// Equal to the bundle and still the customer's: someone saved it.
		{"vn.personal_deduction", "", "2026-01-01", `{"value": "15500000"}`, "user", true},
		{"vn.pit_brackets", "", "2027-01-01", `{"brackets": [{"rate": "0.05", "upper": "10000000"}, {"rate": "0.1"}]}`, "user", true},
		{"vn.si_employee", "", "2026-01-01", `{"value": "0.09"}`, "user", true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("moved\n%v, want\n%v", got, want)
	}
	var told string
	if err := pool.QueryRow(ctx, `SELECT data::text FROM audit.log WHERE action = 'hrm.legal_params_moved'`).Scan(&told); err != nil {
		t.Fatal(err)
	}
	// 23 rows: 21 seeded and the two added.
	if told != `{"user": 4, "inherited": 18, "legacy_unknown": 1}` {
		t.Errorf("audited %s", told)
	}
	// Every value in force before is in force after: nothing of the old table is lost.
	var left int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM hrm.legal_params`).Scan(&left); err != nil || left != 23 {
		t.Errorf("%d rows left in the old table (%v)", left, err)
	}
}

// The bundle holds what a new database was seeded with: a customer who changed nothing
// inherits the values they had. What came since is no value of theirs.
func TestBundleMatchesSeeds(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	rows, _ := f.system.Query(f.admin, `SELECT key || ' ' || effective_from, value FROM hrm.legal_params`)
	seeded := map[string]string{}
	var key, value string
	_, err := pgx.ForEachRow(rows, []any{&key, &value}, func() error { seeded[key] = value; return nil })
	f.check(err)
	b, err := vn.Seeded()
	f.check(err)
	f.hrm.Ship(b)
	p, err := f.hrm.Policy(f.admin)
	f.check(err)
	p.Values = slices.DeleteFunc(p.Values, func(v hrm.PolicyValue) bool {
		return v.Key == "personal_deduction_months" || v.Key == "pit_authorisation_contract_months" || v.Key == "si_employer" && v.EffectiveFrom > "2027"
	})
	if len(p.Values) != len(seeded) || len(seeded) == 0 {
		t.Errorf("%d values, %d seeded", len(p.Values), len(seeded))
	}
	for _, v := range p.Values {
		got := ""
		if v.Content.Value != nil {
			got = *v.Content.Value
		} else {
			steps := make([]string, len(v.Content.Brackets))
			for i, b := range v.Content.Brackets {
				steps[i] = "[" + cmp.Or(deref(b.Upper), "null") + "," + b.Rate + "]"
			}
			got = "[" + strings.Join(steps, ",") + "]"
		}
		if want := seeded[v.Key+" "+v.EffectiveFrom]; got != want || v.Source != "bundle" {
			t.Errorf("%s from %s: %s (%s), seeded %s", v.Key, v.EffectiveFrom, got, v.Source, want)
		}
	}
}

type snapshot struct {
	Schema         int
	EngineVersion  int `json:"engine_version"`
	Bundle         struct{ Publisher, Country, Revision, Digest string }
	ResolvedDigest string `json:"resolved_digest"`
	Resolved       struct {
		Jurisdiction string
		Params       []struct{ ID, From, Value string }
		Elements     []struct{ ID string }
	}
	Overrides []struct {
		ID, From, Origin string
		By               *int64
		Bundle           *struct{ Value string }
	}
	Rounding string
}

func (f *payrollFixture) snapshot(payroll int64) (s snapshot, raw []byte) {
	f.t.Helper()
	f.check(f.system.QueryRow(f.admin, `SELECT policy FROM hrm.payrolls WHERE id = $1`, payroll).Scan(&raw))
	f.check(json.Unmarshal(raw, &s))
	return s, raw
}

// A payroll keeps the rules it was computed with, the customer's values told from the
// bundle's, and keeps them when the rules change.
func TestPayrollKeepsItsPolicy(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	// The same value as the bundle's, saved on purpose: the customer's own all the same.
	f.change("si_employee", "2026-01-01", "0.08")
	id := f.payroll("2026-04")
	s, raw := f.snapshot(id)
	if s.Schema != 1 || s.EngineVersion != 1 || s.Bundle.Country != "vn" || s.Bundle.Publisher != "mmerp" || len(s.Bundle.Digest) != 64 || len(s.ResolvedDigest) != 64 ||
		s.Resolved.Jurisdiction != "vn.r1" || len(s.Resolved.Elements) != 6 || s.Rounding != "line" {
		t.Errorf("snapshot %s", raw)
	}
	if len(s.Overrides) != 1 || s.Overrides[0].ID != "vn.si_employee" || s.Overrides[0].Origin != "user" || s.Overrides[0].By == nil ||
		s.Overrides[0].Bundle == nil || s.Overrides[0].Bundle.Value != "0.08" {
		t.Errorf("overrides %+v", s.Overrides)
	}
	// It names no one.
	if strings.Contains(string(raw), "Nhân viên") || strings.Contains(string(raw), "22000000") {
		t.Errorf("a person's pay in %s", raw)
	}
	var bundles int
	f.check(f.system.QueryRow(f.admin, `SELECT count(*) FROM hrm.policy_bundles WHERE digest = $1 AND revision = $2`, s.Bundle.Digest, s.Bundle.Revision).Scan(&bundles))
	if bundles != 1 {
		t.Errorf("%d bundles kept", bundles)
	}

	// A new value marks the draft; computing again takes it; once posted nothing moves it.
	f.change("si_employee", "2026-01-01", "0.09")
	if !f.payrollDoc(id).SourcesChanged {
		t.Fatal("a changed rate left the draft current")
	}
	f.check(f.payrollJob(id))
	if l := f.lines(id)[0]; l.SocialInsurance != 1_980_000 {
		t.Errorf("9%% of 22,000,000: %d", l.SocialInsurance)
	}
	f.check(f.send(id))
	_, posted := f.snapshot(id)
	f.change("si_employee", "2026-05-01", "0.1")
	if _, now := f.snapshot(id); !bytes.Equal(now, posted) {
		t.Error("a later value changed what a posted payroll keeps")
	}
}

// A value that changes inside a month is not picked for the customer: the payroll says so.
func TestPolicyChangesWithinPeriod(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	draft := f.payroll("2026-04")
	f.change("base_salary", "2026-04-15", "2400000")
	_, err := f.hrm.CreatePayroll(f.pay, hrm.NewPayroll{LegalEntityID: f.c, Month: "2026-04", PayDate: "2026-04-30"})
	wantErr(t, err, "policy_changes_within_period")
	// The draft still opens, marked: computing it again gives the reason.
	if !f.payrollDoc(draft).SourcesChanged {
		t.Error("the draft counts as current")
	}
	wantErr(t, f.send(draft), "payroll_sources_changed")
	// From the first of a month it is a change like any other, before and after.
	f.exec(`UPDATE hrm.policy_changes SET effective_from = '2026-04-01'`)
	f.check(f.payrollJob(draft))
	if s, _ := f.snapshot(draft); !slices.ContainsFunc(s.Resolved.Params, func(p struct{ ID, From, Value string }) bool {
		return p.ID == "vn.base_salary" && p.Value == "2400000" && p.From == "2026-04-01"
	}) {
		t.Errorf("params %+v", s.Resolved.Params)
	}
}

// A payroll posted before items and policies were kept: it opens, exports, prints and reports
// what it always did.
func TestPayrollOfTheOldFormat(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	before, err := vn.Seeded()
	f.check(err)
	f.hrm.Ship(before)
	id := f.payroll("2026-04")
	f.check(f.send(id))
	want := f.lines(id)[0]
	names := columnNames(f.payrollDoc(id))
	sheet := f.exportedPayroll(id)

	// As the version before stored it: a field per fund, no policy; its payslip frozen the same way.
	type oldLine struct {
		Input  json.RawMessage `json:"input"`
		Result struct {
			vn.AmountsV1
			PaidDays      string   `json:"paid_days"`
			OvertimeHours string   `json:"overtime_hours"`
			Warnings      []string `json:"warnings"`
		} `json:"result"`
	}
	var data []byte
	f.check(f.system.QueryRow(f.admin, `SELECT data FROM hrm.payroll_lines WHERE payroll_id = $1`, id).Scan(&data))
	now, err := platform.Decrypt(f.admin, "hrm.payroll_lines.data", data)
	f.check(err)
	var old oldLine
	f.check(json.Unmarshal(now, &old))
	old.Result.AmountsV1 = want.AmountsV1
	raw, err := json.Marshal(old)
	f.check(err)
	if strings.Contains(string(raw), `"items"`) || !strings.Contains(string(raw), `"social_insurance":1760000`) {
		t.Fatalf("not the old format: %s", raw)
	}
	f.exec(`UPDATE hrm.payroll_lines SET data = $2 WHERE payroll_id = $1`, id, platform.Encrypt(f.admin, "hrm.payroll_lines.data", raw))
	f.exec(`UPDATE hrm.payrolls SET policy = NULL WHERE id = $1`, id)
	// Nothing tells how it came about, only what it came to.
	if p := f.steps(f.pay, id, f.emp); p.Known || p.Tax != nil || len(p.Segments)+len(p.Funds) > 0 || p.Amounts.Net != f.lines(id)[0].Net {
		t.Errorf("explains a line from before the rules were kept: %+v", p)
	}
	f.opaque = true

	if got := f.lines(id)[0]; got.AmountsV1 != want.AmountsV1 || got.PaidDays != want.PaidDays {
		t.Errorf("line %+v, want %+v", got.AmountsV1, want.AmountsV1)
	}
	if got := columnNames(f.payrollDoc(id)); !slices.Equal(got, names) {
		t.Errorf("columns %v, want %v", got, names)
	}
	if got := f.exportedPayroll(id); !slices.EqualFunc(got, sheet, slices.Equal) {
		t.Errorf("export\n%v, want\n%v", got, sheet)
	}
	mine, err := f.hrm.MyPayslip(f.e, id, 0)
	f.check(err)
	if hrm.Flat(mine.Amounts) != want.AmountsV1 {
		t.Errorf("payslip %+v", mine.Amounts)
	}
	if b := f.printPayslip(f.e, id, f.emp, "completed"); !bytes.HasPrefix(b, []byte("%PDF")) {
		t.Error("the payslip does not print")
	}
	// Cancelling reopens the period and voids its postings, whatever the format.
	f.check(errOf(f.rec.Transition(f.pay, payrollRef(id), f.payrollDoc(id).Version, "cancelled")))
}

func columnNames(p hrm.Payroll) []string {
	var out []string
	for _, c := range p.Columns {
		name := ""
		if c.Name != nil {
			name = *c.Name
		}
		out = append(out, string(c.Class)+":"+c.Code+":"+name)
	}
	return out
}

// The export has the columns it always had, in the same order, and one for each fund.
func TestPayrollExportColumns(t *testing.T) {
	t.Parallel()
	f := payrollAprilFixture(t)
	head := f.exportedPayroll(f.payroll("2026-04"))[0]
	want := []string{"Mã NV", "Họ tên", "Phòng ban", "Công chuẩn", "Công hưởng lương", "Giờ tăng ca",
		"Lương theo công", "Tiền tăng ca", "Phép chưa nghỉ được trả", "Truy lĩnh (+) / truy thu (−)", "Tổng thu nhập", "Thu nhập miễn thuế", "Lương đóng BH",
		"BHXH", "BHYT", "BHTN", "Giảm trừ bản thân", "Giảm trừ NPT", "Thu nhập tính thuế", "Thuế TNCN", "Thực lĩnh",
		"DN: BHXH", "DN: TNLĐ-BNN", "DN: BHYT", "DN: BHTN", "DN: KPCĐ", "Tổng chi phí lương", "Trợ cấp thôi việc/mất việc"}
	if !slices.Equal(head, want) {
		t.Errorf("columns\n%q, want\n%q", head, want)
	}
}

func (f *payrollFixture) exec(sql string, args ...any) {
	f.t.Helper()
	_, err := f.system.Exec(f.admin, sql, args...)
	f.check(err)
}

func (f *payrollFixture) exportedPayroll(id int64) [][]string {
	f.t.Helper()
	rows, _ := f.exportReport(f.pay, "hrm.payroll", `{"payroll_id":`+itoa(id)+`}`)
	return rows
}
