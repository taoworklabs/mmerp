package hrm

import (
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
)

func TestReasonAllowanceTable(t *testing.T) {
	t.Parallel()
	want := map[string]vn.AllowanceKind{
		"contract_expired": vn.AllowanceSeverance, "work_completed": vn.AllowanceSeverance, "mutual_agreement": vn.AllowanceSeverance,
		"imprisonment": vn.AllowanceSeverance, "foreigner_expelled": vn.AllowanceNone, "death": vn.AllowanceSeverance,
		"employer_ceased": vn.AllowanceSeverance, "dismissal": vn.AllowanceNone, "employee_resignation": vn.AllowanceSeverance,
		"employer_unilateral": vn.AllowanceSeverance, "absent_without_reason": vn.AllowanceNone, "restructuring": vn.AllowanceJobLoss,
		"work_permit_expired": vn.AllowanceNone, "probation_failed": vn.AllowanceNone,
	}
	if len(terminationReasons) != len(want) {
		t.Fatalf("%d reasons, want %d", len(terminationReasons), len(want))
	}
	for code, kind := range want {
		if got, ok := reasonAllowance(code); !ok || got != kind {
			t.Errorf("%s: got %q %v, want %q", code, got, ok, kind)
		}
	}
	if _, ok := reasonAllowance("retirement"); ok {
		t.Error("unknown reason accepted")
	}
}

func TestMonthsWorked(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		hire, end string
		want      int
	}{
		{"2007-07-01", "2026-04-15", 225}, {"2024-03-01", "2026-04-30", 26},
		{"2025-04-16", "2026-04-15", 12}, {"2025-04-17", "2026-04-15", 11},
		{"2026-01-31", "2026-02-26", 0}, {"2026-01-31", "2026-02-27", 1},
	} {
		if got := monthsWorked(c.hire, c.end); got != c.want {
			t.Errorf("%s..%s: got %d, want %d", c.hire, c.end, got, c.want)
		}
	}
}

func TestAllowanceYears(t *testing.T) {
	t.Parallel()
	for months, want := range map[int]string{0: "0", 1: "0.5", 6: "0.5", 7: "1", 12: "1", 18: "1.5", 19: "2"} {
		if got := allowanceYears(months); !got.Equal(dec(want)) {
			t.Errorf("%d months: got %s, want %s", months, got, want)
		}
	}
}

func TestAllowanceBasis(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		b     allowanceBasis
		kind  vn.AllowanceKind
		years string
	}{
		{allowanceBasis{Kind: vn.AllowanceSeverance, Worked: 11}, vn.AllowanceNone, "1"},
		{allowanceBasis{Kind: vn.AllowanceSeverance, Worked: 36, Pension: true}, vn.AllowanceNone, "3"},
		{allowanceBasis{Kind: vn.AllowanceJobLoss, Worked: 36, Pension: true}, vn.AllowanceJobLoss, "3"},
		{allowanceBasis{Kind: vn.AllowanceSeverance, Worked: 225, Insured: 207}, vn.AllowanceSeverance, "1.5"},
		// Every month insured: no year left to pay severance for, so none, not a severance of 0.
		{allowanceBasis{Kind: vn.AllowanceSeverance, Worked: 30, Insured: 20, Paid: 20}, vn.AllowanceNone, "0"},
		{allowanceBasis{Kind: vn.AllowanceSeverance, Worked: 120, Insured: 120}, vn.AllowanceNone, "0"},
		// Job loss keeps its two-month floor at zero years.
		{allowanceBasis{Kind: vn.AllowanceJobLoss, Worked: 26, Insured: 26}, vn.AllowanceJobLoss, "0"},
	} {
		if got := c.b.kind(); got != c.kind {
			t.Errorf("%+v: kind %q, want %q", c.b, got, c.kind)
		}
		if got := c.b.years(); !got.Equal(dec(c.years)) {
			t.Errorf("%+v: years %s, want %s", c.b, got, c.years)
		}
	}
}

func TestAllowanceAmount(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		kind           vn.AllowanceKind
		years, average string
		want           string
	}{
		{vn.AllowanceSeverance, "1.5", "22000000", "16500000"},
		{vn.AllowanceJobLoss, "0", "15000000", "30000000"},
		{vn.AllowanceJobLoss, "3", "15000000", "45000000"},
		{vn.AllowanceNone, "3", "15000000", "0"},
	} {
		if got := vn.AllowanceAmount(c.kind, dec(c.years), dec(c.average)); !got.Equal(dec(c.want)) {
			t.Errorf("%s %s × %s: got %s, want %s", c.kind, c.years, c.average, got, c.want)
		}
	}
}
