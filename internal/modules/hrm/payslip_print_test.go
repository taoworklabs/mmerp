package hrm

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// A payslip frozen before items reads as items with their names.
func TestReadFrozenPayslip(t *testing.T) {
	t.Parallel()
	old := `{"number":"BL-1","period_start":"2026-04-01","employer":{"name":"C","tax_code":null,"address":null},"employee_code":"E","employee_name":"N","org_unit":"A",
		"standard_days":22,"paid_days":"22","overtime_hours":"0","adjustments":[],
		"amounts":{"earned":22000000,"gross":22000000,"social_insurance":1760000,"income_tax":205000,"net":20035000,"cost":22000000}}`
	s, err := readPayslip([]byte(old))
	if err != nil {
		t.Fatal(err)
	}
	if s.Number != "BL-1" || s.EmployeeName != "N" || s.Amounts.Net != 20_035_000 || s.Amounts.Of(vn.SocialInsurance, pay.ContributionItem) != 1_760_000 ||
		s.Names[vn.SocialInsurance]["vi"] != "BHXH" {
		t.Errorf("%+v", s)
	}
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := readPayslip(raw); err != nil || again.Amounts.Net != s.Amounts.Net || len(again.Amounts.Items) != len(s.Amounts.Items) {
		t.Errorf("round trip %+v (%v)", again, err)
	}
}

// Values entered for months before the bundle's let those months be computed by its rules.
func TestElementsStartWithTheEarliestValue(t *testing.T) {
	t.Parallel()
	b, err := vn.Bundle()
	if err != nil {
		t.Fatal(err)
	}
	early := slices.Clone(b.Params)
	for i := range early {
		early[i].From = "2025-10-01"
	}
	early = slices.DeleteFunc(early, func(p pay.Param) bool { return p.Value == "2530000" }) // the July base salary
	merged, err := b.With(early)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := merged.Resolve(vn.Extension, pay.Period{Start: "2025-11-01", End: "2025-11-30", PayDate: "2025-11-30"}, vn.Region("1")); err != nil {
		t.Fatal(err)
	}
	r := policyRules{bundle: b, merged: merged}
	r.merged = startingBy(merged, early)
	p, err := r.resolve(pay.Period{Start: "2025-11-01", End: "2025-11-30", PayDate: "2025-11-30"}, "1")
	if err != nil {
		t.Fatal(err)
	}
	if n, c := len(p.Resolved().Elements), len(p.Resolved().Classifications); n != 6 || c != 1 {
		t.Errorf("%d elements, %d classifications in November 2025", n, c)
	}
	// What the law brought in later keeps its day, however early the values start.
	if i := slices.IndexFunc(r.merged.Classifications, func(c pay.Classification) bool { return c.ID == "vn.oa_class" }); r.merged.Classifications[i].From != "2027-02-01" {
		t.Errorf("a class of 2027 starts on %s", r.merged.Classifications[i].From)
	}
	if b.Elements[0].From != "2026-01-01" {
		t.Error("the shipped bundle changed")
	}
	// Without a value for the month it is named, by the key the screen uses.
	r = policyRules{bundle: b, merged: b}
	r.merged = startingBy(b, []pay.Param{{ID: "vn.si_employee", From: "2025-10-01"}})
	var e *platform.Error
	if _, err := r.resolve(pay.Period{Start: "2025-11-01", End: "2025-11-30", PayDate: "2025-11-30"}, "1"); !errors.As(err, &e) || e.Code != errLegalParamMissing || e.Params["date"] != "2025-11-30" {
		t.Errorf("missing values: %v", err)
	}
}

// Funds are named in the reader's language; the app names the rest itself.
func TestPayColumnNames(t *testing.T) {
	t.Parallel()
	names, err := elementNames(nil)
	if err != nil {
		t.Fatal(err)
	}
	a := vn.AmountsV1{}.Amounts()
	for locale, want := range map[string]string{"vi": "BHXH", "en": "Social insurance", "fr": "Social insurance"} {
		c := payColumns(names, locale, a, a)
		if len(c) != len(a.Items) {
			t.Errorf("%d columns for %d items", len(c), len(a.Items))
		}
		for _, x := range c {
			if named := strings.HasPrefix(x.Code, "vn."); named != (x.Name != nil) {
				t.Errorf("%s named: %v", x.Code, x.Name != nil)
			}
			if x.Code == vn.SocialInsurance && *x.Name != want {
				t.Errorf("%s: %s, want %s", locale, *x.Name, want)
			}
		}
	}
}

// What was entered stands with the income, whoever has it.
func TestEntryColumns(t *testing.T) {
	t.Parallel()
	entry := func(id int64) pay.Amounts {
		return vn.AmountsV1{}.Amounts().Plus(pay.NewAmounts([]pay.PayItem{{Code: vn.EntryCode(id), Class: pay.EarningItem, Amount: 1}}))
	}
	c := payColumns(nil, "vi", vn.AmountsV1{}.Amounts(), entry(7), entry(5))
	at := slices.IndexFunc(c, func(c PayColumn) bool { return c.Code == vn.Adjustment })
	if c[at+1].Code != "entry.7" || c[at+2].Code != "entry.5" || c[at+3].Code != vn.Exempt {
		t.Errorf("columns %+v", c)
	}
}
