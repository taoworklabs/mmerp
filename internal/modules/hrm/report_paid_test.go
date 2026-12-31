package hrm

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

// Which payrolls a return by pay date takes, and which periods it cannot do without.
func TestPaidIn(t *testing.T) {
	t.Parallel()
	month := func(s string) time.Time { return dayOf(s + "-01") }
	// "2026-07 2026-08-05" closed its period; "draft" after it is not posted, "apart" is a separate one.
	rows := func(all ...string) []store.PayDatesRow {
		var out []store.PayDatesRow
		for i, s := range all {
			f := strings.Fields(s)
			kind := payrollMonthly
			if strings.Contains(s, "apart") {
				kind = payrollSeparate
			}
			out = append(out, store.PayDatesRow{ID: int64(i), Kind: kind, PeriodStart: pgDate(month(f[0])), PayDate: pgDate(dayOf(f[1])), Posted: f[len(f)-1] != "draft", Locks: len(f) == 2})
		}
		return out
	}
	for _, c := range []struct {
		name          string
		all           []store.PayDatesRow
		first         string
		months        int
		paid, missing string
	}{
		{"nothing at all", nil, "2026-07", 3, "", "2026-07 2026-08 2026-09"},
		{"paid at the end of each month", rows("2026-07 2026-07-31", "2026-08 2026-08-31", "2026-09 2026-09-30"), "2026-07", 3, "2026-07 2026-08 2026-09", ""},
		{"one still to post", rows("2026-07 2026-07-31", "2026-08 2026-08-31"), "2026-07", 3, "2026-07 2026-08", "2026-09"},
		{"paid on the 5th of the next", rows("2026-06 2026-07-05", "2026-07 2026-08-05", "2026-08 2026-09-05"), "2026-07", 3, "2026-06 2026-07 2026-08", ""},
		{"begun in July, paid in August: June's pay is not here", rows("2026-07 2026-08-05", "2026-08 2026-09-05"), "2026-07", 3, "2026-07 2026-08", "2026-06"},
		{"begun in July, paid in July", rows("2026-07 2026-07-31", "2026-08 2026-08-31", "2026-09 2026-09-30"), "2026-07", 3, "2026-07 2026-08 2026-09", ""},
		{"a hole pays as the next one does", rows("2026-06 2026-07-05", "2026-08 2026-09-05"), "2026-07", 3, "2026-06 2026-08", "2026-07"},
		{"a draft says when it pays: later", rows("2026-07 2026-07-31", "2026-08 2026-08-31", "2026-09 2026-10-05 draft"), "2026-07", 3, "2026-07 2026-08", ""},
		{"a draft says when it pays: now", rows("2026-06 2026-07-05", "2026-07 2026-08-05", "2026-08 2026-09-05", "2026-09 2026-09-28 draft"), "2026-07", 3, "2026-06 2026-07 2026-08", "2026-09"},
		{"a second draft of a posted period counts for nothing", rows("2026-07 2026-07-31", "2026-07 2026-08-01 draft", "2026-08 2026-08-31", "2026-09 2026-09-30"), "2026-07", 3, "2026-07 2026-08 2026-09", ""},
		// The month the company moves from paying in the month to paying in the next.
		{"a quarter with two", rows("2026-08 2026-08-31", "2026-09 2026-09-30", "2026-10 2026-11-05", "2026-11 2026-12-05"), "2026-10", 3, "2026-10 2026-11", ""},
		{"two in one month, in the order paid", rows("2026-12 2026-12-31", "2027-01 2027-02-05", "2027-02 2027-02-03", "2027-03 2027-03-31"), "2027-01", 3, "2027-02 2027-01 2027-03", ""},
		{"December paid in January is next year's", rows("2026-11 2026-12-05", "2026-12 2027-01-05"), "2027-01", 1, "2026-12", ""},
		{"one apart is reported too", rows("2026-07 2026-07-31", "2026-08 2026-08-15 apart", "2026-08 2026-08-31", "2026-09 2026-09-30"), "2026-07", 3, "2026-07 2026-08 2026-08 2026-09", ""},
		{"and does not stand in for the period's own", rows("2026-07 2026-07-31", "2026-08 2026-08-15 apart", "2026-09 2026-09-30"), "2026-07", 3, "2026-07 2026-08 2026-09", "2026-08"},
		{"nor tells when that one pays", rows("2026-06 2026-07-05", "2026-07 2026-07-20 apart"), "2026-07", 1, "2026-06 2026-07", ""},
		{"a draft apart tells nothing of when its month's own pays", rows("2026-08 2026-09-05", "2026-09 2026-10-05", "2026-10 2026-11-05", "2026-11 2026-12-05", "2026-12 2026-12-20 apart draft"), "2026-10", 3, "2026-09 2026-10 2026-11", ""},
		{"nine months late", rows("2026-01 2026-10-31", "2026-02 2026-10-31"), "2026-10", 1, "2026-01 2026-02", ""},
	} {
		paid, missing := paidIn(c.all, payDays{}, month(c.first), c.months)
		var p, m []string
		for _, x := range paid {
			p = append(p, x.PeriodStart.Time.Format("2006-01"))
		}
		for _, x := range missing {
			m = append(m, x.Format("2006-01"))
		}
		if strings.Join(p, " ") != c.paid || strings.Join(m, " ") != c.missing {
			t.Errorf("%s: paid %v, missing %v; want %q, %q", c.name, p, m, c.paid, c.missing)
		}
	}
}

// A payroll computed before there were pay dates, now paid on its last day, is not out of date.
func TestHashWithoutPayDate(t *testing.T) {
	t.Parallel()
	b := payrollBasis{Start: "2026-04-01", End: "2026-04-30"}
	raw, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	before := sha256.Sum256(raw)
	for paid, same := range map[string]bool{"2026-04-30": true, "2026-04-29": false, "2026-05-05": false} {
		b.paid = paid
		if got, err := b.hash(); err != nil || bytes.Equal(got, before[:]) != same {
			t.Errorf("paid %s: the hash of before there were pay dates kept %v, want %v (%v)", paid, !same, same, err)
		}
	}
}

// What moves a payroll is the value it reads, not the date that picked it.
func TestEffectOfRecognition(t *testing.T) {
	t.Parallel()
	b, _, err := shippedBundle()
	if err != nil {
		t.Fatal(err)
	}
	plain := b
	plain.Elements = append([]pay.Element(nil), b.Elements...)
	for i := range plain.Elements {
		plain.Elements[i].Recognition = ""
	}
	higher := pay.Param{ID: "vn.personal_deduction", Kind: pay.Amount, From: "2027-01-01", Value: "17000000"}
	fingerprint := func(b pay.Bundle, paid string) string {
		t.Helper()
		b, err := b.With([]pay.Param{higher})
		if err != nil {
			t.Fatal(err)
		}
		p, err := policyRules{bundle: b, merged: b}.resolve(pay.Period{Start: "2026-12-01", End: "2026-12-31", PayDate: paid}, "1")
		if err != nil {
			t.Fatal(err)
		}
		e, err := effect(p)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	if fingerprint(plain, "2026-12-31") != fingerprint(b, "2026-12-31") {
		t.Error("going by the pay date moves a payroll paid within its month")
	}
	if fingerprint(plain, "2027-01-05") == fingerprint(b, "2027-01-05") {
		t.Error("the deduction of the year it is paid in moves nothing")
	}
}
