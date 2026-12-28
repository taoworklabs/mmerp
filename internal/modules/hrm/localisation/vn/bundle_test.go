package vn_test

import (
	"errors"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

func TestBundle(t *testing.T) {
	b, err := vn.Bundle()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range b.Elements {
		if e.Names["vi"] == "" || e.Names["en"] == "" {
			t.Errorf("%s lacks a name", e.ID)
		}
	}
	// By itself the bundle prices a month, before and after the base salary rises on 1 July.
	for month, want := range map[string]int64{"2026-06": 3_744_000, "2026-07": 4_048_000} {
		p, err := b.Resolve(vn.Extension, pay.Period{Start: month + "-01", End: month + "-28", PayDate: month + "-28"}, "vn.r1")
		if err != nil {
			t.Fatal(err)
		}
		r, err := vn.Calc(p, "line", []vn.PayInput{ordinary(person(60_000_000))})
		if err != nil || r[0].Of(vn.SocialInsurance, pay.ContributionItem) != want {
			t.Errorf("%s: social insurance %d, want %d (%v)", month, r[0].Of(vn.SocialInsurance, pay.ContributionItem), want, err)
		}
	}
	// December's pay handed over in January is taxed by January's law, insured by December's.
	next, err := b.With([]pay.Param{{ID: "vn.personal_deduction", From: "2027-01-01", Value: "20000000"}, {ID: "vn.si_employee", From: "2027-01-01", Value: "0.1"}})
	if err != nil {
		t.Fatal(err)
	}
	for paid, want := range map[string]int64{"2026-12-31": 15_500_000, "2027-01-05": 20_000_000} {
		p, err := next.Resolve(vn.Extension, pay.Period{Start: "2026-12-01", End: "2026-12-31", PayDate: paid}, "vn.r1")
		if err != nil {
			t.Fatal(err)
		}
		r, err := vn.Calc(p, "line", []vn.PayInput{ordinary(person(30_000_000))})
		if err != nil || r[0].Of(vn.PersonalDeduction, pay.TaxBaseItem) != want || r[0].Of(vn.SocialInsurance, pay.ContributionItem) != 2_400_000 {
			t.Errorf("paid %s: %+v (%v)", paid, r, err)
		}
	}
	var u *pay.Unsupported
	if _, err := b.Resolve(vn.Extension, pay.Period{Start: "2026-06-15", End: "2026-07-14", PayDate: "2026-07-14"}, "vn.r1"); !errors.As(err, &u) || u.Code != pay.PolicyChangesWithinPeriod || u.Object != "vn.base_salary" {
		t.Errorf("a period across 1 July: %v", err)
	}
}

// released is the fingerprint of each revision an installation may have in force, whose file is
// kept in released. An installation knows its bundle by it and reads the bundle back with
// whatever version of the app it runs: a field once released stays readable, and neither the
// content of a revision nor how the engine writes it may change. New content is a new revision.
var released = map[string]string{
	"2026-12.3": "371741b7224e1f0661a1beeead1cb0804fd48f88fffa4c5c82f32236d264caa5",
	"2026-12.4": "25ea77dd4fb70c700efec73f2a27f22c32edd1ee8b2870820bac798af32efe4e",
	"2026-12.5": "cb72a0262a340e905e10be9f7e32401038204e531770a4843936f492b5364e22",
	"2026-12.6": "b205823c09992ec71a68624852aa615c4ce3b294c01223d496c2de39b03ab5b2",
	"2026-12.7": "c043bd03003fdced3c40b5b2d9b672dbccf21020b5da3f4e997255202bcf9e56",
	"2026-12.8": "0d8f8f5967395ab0278cb85144d77dfd59da596dfc4098a9dfaf3e85de89e759",
}

func TestReleasedBundles(t *testing.T) {
	for revision, want := range released {
		raw, err := os.ReadFile("released/" + revision + ".json")
		if err != nil {
			t.Fatal(err)
		}
		b, err := pay.Parse(raw, vn.Extension)
		if err != nil {
			t.Errorf("%s cannot be read any more: %v", revision, err)
			continue
		}
		if d, err := pay.Digest(b); err != nil || d != want {
			t.Errorf("%s is %s now (%v), released as %s", revision, d, err, want)
		}
	}
	b, err := vn.Bundle()
	if err != nil {
		t.Fatal(err)
	}
	if d, err := pay.Digest(b); err != nil || d != released[b.Revision] {
		t.Errorf("the bundle says it is %s, with another content: %s (%v)", b.Revision, d, err)
	}
}

// What the tables of rules say that someone should have meant. Which rule comes first where two may
// hold is the law's: an order is written here once someone has read it, "?" on a rule the law leaves
// open. What takes someone out for good comes before what does for the month, and both before what is
// open, so that nobody waits for an answer their case does not turn on.
func TestBundleTables(t *testing.T) {
	b, err := vn.Bundle()
	if err != nil {
		t.Fatal(err)
	}
	notes, err := b.Tables(vn.Extension)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range notes {
		if n.Kind != pay.Overlap {
			t.Errorf("%s (from %s, %s)", n, n.On, n.In)
		}
	}
	got := map[string]string{}
	add := func(id, from, rule string, unsettled map[string]string) {
		if from != "2026-01-01" {
			id += " " + from
		}
		if unsettled != nil {
			rule += "?"
		}
		got[id] = strings.TrimSpace(got[id] + " " + rule)
	}
	for _, e := range b.Elements {
		for _, r := range e.Who {
			add(e.ID, e.From, r.ID, r.Unsettled)
		}
	}
	for _, c := range b.Classifications {
		for _, r := range c.Rules {
			add(c.ID, c.From, r.ID, r.Unsettled)
		}
	}
	want := map[string]string{
		"vn.si":    "contract pension foreign_short foreign_exempt elsewhere absent allowance? changed? mixed? foreign_mixed? foreign_open? insured",
		"vn.oa":    "contract pension foreign_short foreign_exempt absent allowance? changed? mixed? foreign_mixed? foreign_open? insured",
		"vn.hi":    "contract pension foreign_short foreign_exempt elsewhere absent probation? changed? mixed? foreign_mixed? foreign_open? insured",
		"vn.ui":    "contract foreign pension elsewhere absent allowance? changed? mixed? insured",
		"vn.union": "contract pension foreign_short foreign_exempt absent elsewhere? allowance? changed? mixed? foreign_mixed? foreign_open? insured",
		"vn.pit":   "resident",
		// Decree 253/2026. What keeps anything from being withheld comes first, so that nobody waits
		// for an answer their payment does not turn on.
		"vn.tax_class 2026-07-01": "non_resident residence_open? left service_mixed? service lapsed? short_mixed? short last_day? mixed? mixed_short?",
		"vn.pit 2026-07-01":       "committed small small_taxable? flat_leave? flat_insured? flat non_resident_leave? non_resident progressive_leave? progressive",
		"vn.contract_class":       "service short below_floor probation",
		// The Decree 424/2026 rates, then with the decisions that keep 0.3% once the ordinary is 0.5%.
		"vn.oa 2027-02-01":       "contract pension foreign_short foreign_exempt absent allowance? changed? mixed? foreign_mixed? foreign_open? insured",
		"vn.oa_class 2027-02-01": "new over fell? count?",
		"vn.oa_class 2028-01-01": "decided ends? new over fell? count?",
	}
	if !maps.Equal(got, want) {
		t.Errorf("rules in order\n%v, want\n%v", got, want)
	}
}

// A question only collects an answer. What follows from it, how long an exception lasts and what
// its rate is, is the rules' to say, and theirs alone.
func TestQuestionsOnlyAsk(t *testing.T) {
	b, err := vn.Bundle()
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range b.Questions {
		for _, o := range q.Options {
			if o.Months != 0 || o.UnservedFrom != "" {
				t.Errorf("%s, option %s: lasts %d months, unserved from %q", q.ID, o.ID, o.Months, o.UnservedFrom)
			}
		}
	}
}

// The rate of the legal entity in each month it may be in, at the edges of every condition: "?" is
// one the law leaves open, computed on trial.
func TestAccidentRate(t *testing.T) {
	b, err := vn.Bundle()
	if err != nil {
		t.Fatal(err)
	}
	q := b.Questions[0]
	formed := func(date string) pay.Answer {
		return pay.Answer{Option: "small_converted", Kind: pay.Formed, Date: date}
	}
	until := func(date string) pay.Answer {
		return pay.Answer{Option: "reduced_decision", Kind: pay.Until, Date: date}
	}
	existing := pay.Answer{Option: "existing", Kind: pay.Formed, Date: "2020-05-06"}
	for _, c := range []struct {
		name, month                 string
		answer                      pay.Answer
		least, most, peakSure, peak int
		want                        string
	}{
		{"ordinary, 2027", "2027-02", existing, 5, 5, 0, 0, "0.3"},
		{"ordinary, the last of 0.3%", "2027-12", existing, 5, 5, 0, 0, "0.3"},
		{"ordinary, 2028", "2028-01", existing, 5, 5, 0, 0, "0.5"},
		{"small, the month formed", "2027-02", formed("2027-02-28"), 10, 10, 0, 0, "0"},
		{"small, the twelfth month", "2028-01", formed("2027-02-01"), 10, 10, 10, 10, "0"},
		{"small, the thirteenth", "2028-02", formed("2027-02-28"), 10, 10, 10, 10, "0.5"},
		{"the thirteenth, still in 2027's rate", "2027-12", existing, 1, 1, 1, 1, "0.3"},
		{"one person", "2027-02", formed("2027-02-01"), 1, 1, 0, 0, "0"},
		{"eleven", "2027-03", formed("2027-02-01"), 11, 11, 10, 10, "0.3"},
		{"eleven again", "2027-04", formed("2027-02-01"), 11, 11, 11, 11, "0.3"},
		{"ten or eleven, as counted", "2027-03", formed("2027-02-01"), 10, 11, 10, 10, "0.3?"},
		{"nobody for sure", "2027-03", formed("2027-02-01"), 0, 1, 1, 1, "0.3?"},
		{"back to ten", "2027-05", formed("2027-02-01"), 10, 10, 11, 11, "0.3?"},
		{"back to ten, if it was over at all", "2027-05", formed("2027-02-01"), 10, 10, 10, 11, "0.3?"},
		{"back to ten, out of the twelve months", "2028-02", formed("2027-02-01"), 10, 10, 11, 11, "0.5"},
		{"decided, before it matters", "2027-12", until("2028-06-30"), 50, 50, 0, 0, "0.3"},
		{"decided", "2028-01", until("2028-06-30"), 50, 50, 0, 0, "0.3"},
		{"decided, to the last day", "2028-06", until("2028-06-30"), 50, 50, 0, 0, "0.3"},
		{"decided, over", "2028-07", until("2028-06-30"), 50, 50, 0, 0, "0.5"},
		{"decided, ends within the month", "2028-06", until("2028-06-29"), 50, 50, 0, 0, "0.3?"},
	} {
		start := c.month + "-01"
		first, _ := time.Parse(time.DateOnly, start)
		at := pay.Period{Start: start, End: first.AddDate(0, 1, -1).Format(time.DateOnly), PayDate: first.AddDate(0, 1, -1).Format(time.DateOnly)}
		p, err := b.Resolve(vn.Extension, at, "vn.r1")
		if err != nil {
			t.Fatal(err)
		}
		x := ordinary(person(10_000_000))
		said := vn.Stated{Facts: maps.Clone(x.Stated.Facts), Choices: maps.Clone(x.Stated.Choices)}
		choices, numbers := q.Says(c.answer, at)
		maps.Copy(said.Choices, choices)
		for id, n := range numbers {
			said.Facts[id] = whole(int64(n))
		}
		for id, n := range map[string]int{"insured_sure": c.least, "insured_count": c.most, "insured_peak_sure": c.peakSure, "insured_peak": c.peak} {
			said.Facts[id] = whole(int64(n))
		}
		x.Stated = &said
		r, why, err := vn.CalcWhy(p, "line", []vn.PayInput{x})
		if err != nil {
			t.Fatal(err)
		}
		got := whole(r[0].Of(vn.AccidentInsurance, pay.EmployerItem)).Div(dec("100000")).String()
		i := slices.IndexFunc(why[0], func(r pay.Result) bool { return r.Element == vn.AccidentInsurance })
		if len(why[0][i].Why.Open(vn.AccidentInsurance)) > 0 {
			got += "?"
		}
		if got != c.want || why[0][i].Coverage != pay.Covered { // 0% is insured too, and reported
			t.Errorf("%s: %s%% %s, want %s%%", c.name, got, why[0][i].Coverage, c.want)
		}
	}
}

// Who counts among the people of a legal entity: for sure, and at most.
func TestHeadcount(t *testing.T) {
	b, err := vn.Bundle()
	if err != nil {
		t.Fatal(err)
	}
	p, err := b.Resolve(vn.Extension, pay.Period{Start: "2027-03-01", End: "2027-03-31", PayDate: "2027-03-31"}, "vn.r1")
	if err != nil {
		t.Fatal(err)
	}
	with := func(change func(*vn.PayInput)) vn.PayInput {
		x := ordinary(person(10_000_000))
		x.Stated = &vn.Stated{Facts: maps.Clone(x.Stated.Facts), Choices: maps.Clone(x.Stated.Choices)}
		change(&x)
		return x
	}
	plain := with(func(*vn.PayInput) {})
	staff := func(person int64) vn.Worker { return vn.Worker{Person: person, Employed: true, Last: true} }
	for _, c := range []struct {
		name string
		in   []vn.PayInput
		who  []vn.Worker
		want [2]int
	}{
		{"nobody", nil, nil, [2]int{0, 0}},
		{"two people", []vn.PayInput{plain, plain}, []vn.Worker{staff(1), staff(2)}, [2]int{2, 2}},
		{"one person twice", []vn.PayInput{plain, plain}, []vn.Worker{staff(1), staff(1)}, [2]int{1, 1}},
		{"left before the last day", []vn.PayInput{plain}, []vn.Worker{{Person: 1, Employed: true}}, [2]int{0, 1}},
		{"left, and came back by it", []vn.PayInput{plain, plain}, []vn.Worker{{Person: 1, Employed: true}, staff(1)}, [2]int{1, 1}},
		{"no contract, only an adjustment", []vn.PayInput{plain}, []vn.Worker{{Person: 1}}, [2]int{0, 0}},
		{"away all month", []vn.PayInput{with(func(x *vn.PayInput) { x.UnpaidDays = dec("14") })}, []vn.Worker{staff(1)}, [2]int{0, 1}},
		{"insured elsewhere", []vn.PayInput{with(func(x *vn.PayInput) { x.Stated.Facts["insured_elsewhere"] = dec("1") })}, []vn.Worker{staff(1)}, [2]int{0, 1}},
		{"for services", []vn.PayInput{with(func(x *vn.PayInput) { x.Stated.Choices["relationship"] = "service" })}, []vn.Worker{staff(1)}, [2]int{0, 0}},
		{"a pensioner", []vn.PayInput{with(func(x *vn.PayInput) { x.Stated.Choices["vn.pension"] = "receiving" })}, []vn.Worker{staff(1)}, [2]int{0, 0}},
		{"a kind of contract nobody stated", []vn.PayInput{with(func(x *vn.PayInput) { delete(x.Stated.Choices, "relationship") })}, []vn.Worker{staff(1)}, [2]int{0, 1}},
	} {
		least, most, err := vn.Headcount(p, c.in, c.who)
		if err != nil || [2]int{least, most} != c.want {
			t.Errorf("%s: %d for sure, %d at most, want %v (%v)", c.name, least, most, c.want, err)
		}
	}
}
