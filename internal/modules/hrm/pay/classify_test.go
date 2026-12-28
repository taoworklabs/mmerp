package pay_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// worker is an employee of Xland on 100,000, all of it stated: a contract without an end, with an
// ordinary firm of twenty.
func worker(change func(*pay.Case)) pay.Case {
	c := pay.Case{Jurisdiction: "xx", Amounts: map[string]decimal.Decimal{"xx.wages": dec("100000"), "xx.agreed": dec("100000")},
		Facts:   map[string]decimal.Decimal{"part_time": dec("0"), "insured_elsewhere": dec("0"), "unpaid_days": dec("0"), "insured_count": dec("20")},
		Choices: map[string]string{"relationship": "employment", "contract_term": "indefinite", "xx.residence": "citizen", "xx.founded": "ordinary"}}
	if change != nil {
		change(&c)
	}
	return c
}

func work(t *testing.T, start, end, paid string) *pay.Policy {
	t.Helper()
	p, err := bundle(t, "xland_work.json", pay.Extension{}).Resolve(pay.Extension{}, pay.Period{Start: start, End: end, PayDate: paid}, "xx")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func results(t *testing.T, p *pay.Policy, c pay.Case) map[string]pay.Result {
	t.Helper()
	res, err := p.Compute(platform.RoundLine, []pay.Case{c})
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]pay.Result{}
	for _, r := range res[0] {
		out[r.Element] = r
	}
	return out
}

func short(months string) func(*pay.Case) {
	return func(c *pay.Case) { c.Choices["contract_term"], c.Facts["contract_months"] = "fixed", dec(months) }
}

// What someone is decides which funds they join, how they are taxed and what their firm pays, with
// no Go written for Xland.
func TestClassifications(t *testing.T) {
	p := work(t, "2026-03-01", "2026-03-31", "2026-03-31")
	for _, c := range []struct {
		name string
		in   func(*pay.Case)
		want string // rule and shares: pension, accident, health, tax
	}{
		{"regular", nil, "covered 10000+10000, covered 0+1000, covered 2000+0, resident 4400+0"},
		{"for services", func(c *pay.Case) { c.Choices["relationship"] = "service" }, "worker 0+0, outside 0+0, covered 2000+0, resident 4900+0"},
		{"two months", short("2"), "worker 0+0, covered 0+1000, temporary 0+0, resident 5000+0"},
		{"three months", short("3"), "covered 10000+10000, covered 0+1000, covered 2000+0, resident 4400+0"},
		{"little agreed, part time", func(c *pay.Case) { c.Amounts["xx.agreed"], c.Facts["part_time"] = dec("49999"), dec("1") }, "worker 0+0, covered 0+1000, covered 2000+0, resident 4900+0"},
		{"little agreed, full time", func(c *pay.Case) { c.Amounts["xx.agreed"] = dec("49999") }, "covered 10000+10000, covered 0+1000, covered 2000+0, resident 4400+0"},
		{"a visitor", func(c *pay.Case) { c.Choices["xx.residence"] = "visitor" }, "covered 10000+10000, covered 0+1000, covered 2000+0, visitor 17600+0"},
		{"a small firm from a cooperative", func(c *pay.Case) { c.Choices["xx.founded"], c.Facts["insured_count"] = "cooperative", dec("10") }, "covered 10000+10000, small_firm 0+0, covered 2000+0, resident 4400+0"},
		{"one more", func(c *pay.Case) { c.Choices["xx.founded"], c.Facts["insured_count"] = "cooperative", dec("11") }, "covered 10000+10000, covered 0+1000, covered 2000+0, resident 4400+0"},
		{"insured elsewhere and away", func(c *pay.Case) { c.Facts["insured_elsewhere"], c.Facts["unpaid_days"] = dec("1"), dec("20") }, "elsewhere 0+0, covered 0+1000, covered 2000+0, resident 4900+0"},
	} {
		res := results(t, p, worker(c.in))
		var got []string
		for _, e := range []string{"xx.pension", "xx.accident", "xx.health", "xx.income_tax"} {
			got = append(got, fmt.Sprintf("%s %d+%d", res[e].Rule, res[e].Employee, res[e].Employer))
		}
		if s := strings.Join(got, ", "); s != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, s, c.want)
		}
	}
}

// Not known is not no: a rule passed over must be known not to hold.
func TestUnknownFacts(t *testing.T) {
	p := work(t, "2026-03-01", "2026-03-31", "2026-03-31")
	without := func(ids ...string) func(*pay.Case) {
		return func(c *pay.Case) {
			for _, id := range ids {
				delete(c.Facts, id)
				delete(c.Choices, id)
			}
		}
	}
	for _, c := range []struct {
		name         string
		in           func(*pay.Case)
		code, object string
	}{
		{"nothing asks for it: no end, no months", without("contract_months"), "", ""},
		{"a condition after it that does not hold decides", func(c *pay.Case) { short("12")(c); delete(c.Choices, "contract_term") }, "", ""},
		{"one before it that does not hold decides", without("insured_count"), "", ""},
		{"it alone would decide", func(c *pay.Case) { short("2")(c); delete(c.Choices, "contract_term") }, pay.FactMissing, "contract_term"},
		{"a fixed term of unknown length", func(c *pay.Case) { c.Choices["contract_term"] = "fixed" }, pay.FactMissing, "contract_months"},
		{"a firm nobody asked about", without("xx.founded"), "", ""},
		{"and a small one", func(c *pay.Case) { without("xx.founded")(c); c.Facts["insured_count"] = dec("3") }, pay.FactMissing, "xx.founded"},
		{"none of its options", func(c *pay.Case) { c.Choices["contract_term"] = "forever" }, pay.FactInvalid, "contract_term"},
		{"an amount left out", func(c *pay.Case) { delete(c.Amounts, "xx.agreed") }, pay.AmountMissing, "xx.agreed"},
	} {
		_, err := p.Compute(platform.RoundLine, []pay.Case{worker(nil), worker(c.in)})
		var u *pay.Unsupported
		if c.code == "" && err != nil || c.code != "" && (!errors.As(err, &u) || u.Code != c.code || u.Object != c.object) {
			t.Errorf("%s: got %v, want %s %s", c.name, err, c.code, c.object)
		}
	}
	// No rule for a case, and the classification says so rather than guess.
	raw := strings.Replace(string(file(t, "xland_work.json")), `"in": ["citizen", "settled"]`, `"in": ["settled"]`, 1)
	b, err := pay.Parse([]byte(raw), pay.Extension{})
	if err != nil {
		t.Fatal(err)
	}
	q, err := b.Resolve(pay.Extension{}, pay.Period{Start: "2026-03-01", End: "2026-03-31", PayDate: "2026-03-31"}, "xx")
	if err != nil {
		t.Fatal(err)
	}
	var u *pay.Unsupported
	if _, err := q.Compute(platform.RoundLine, []pay.Case{worker(nil)}); !errors.As(err, &u) || u.Code != pay.ClassUnresolved || u.Object != "xx.taxpayer" {
		t.Errorf("a citizen under no rule: %v", err)
	}
}

func asked(t pay.Trace) string {
	var out []string
	for _, a := range t.Asked {
		s := a.What + "=" + a.Value + " " + string(a.Source)
		if a.Why != nil {
			s += " (" + a.Why.Rule + ": " + asked(*a.Why) + ")"
		}
		out = append(out, s)
	}
	return strings.Join(out, "; ")
}

// A result says why: the facts read to get to its rule and where they come from, what else holds,
// and what has to be settled before its amount counts.
func TestTrace(t *testing.T) {
	p := work(t, "2026-03-01", "2026-03-31", "2026-03-31")
	res := results(t, p, worker(func(c *pay.Case) {
		short("2")(c)
		c.Facts["insured_elsewhere"], c.Facts["unpaid_days"] = dec("1"), dec("20")
		c.Amounts["xx.agreed"], c.Facts["part_time"] = dec("40000"), dec("1")
	}))
	pension := res["xx.pension"]
	if got, want := asked(pension.Why), "xx.worker=temporary computed (short: relationship=employment stated; contract_term=fixed stated; contract_months=2 stated)"; got != want {
		t.Errorf("pension asked\n got %s\nwant %s", got, want)
	}
	if pension.Why.Rule != "worker" || !slices.Equal(pension.Why.Others, []string{"elsewhere", "absent"}) {
		t.Errorf("pension %+v", pension.Why)
	}
	if by := results(t, p, worker(func(c *pay.Case) { c.Facts["insured_elsewhere"] = dec("1") }))["xx.pension"]; by.Coverage != pay.CoveredElsewhere || by.By != "xx.other_firm" || by.Employee+by.Employer != 0 {
		t.Errorf("insured by another firm: %+v", by)
	}
	if others := pension.Why.Asked[0].Why.Others; !slices.Equal(others, []string{"low"}) {
		t.Errorf("a temporary worker is also %v", others)
	}
	if open := pension.Why.Open("xx.pension"); open != nil {
		t.Errorf("pension waits for %v", open)
	}
	if open := res["xx.health"].Why.Open("xx.health"); !slices.Equal(open, []string{"xx.health/temporary"}) {
		t.Errorf("health waits for %v", open)
	}

	// Nobody said: a fact on trial computes and stays open, one whose silence is plain does not.
	res = results(t, p, worker(func(c *pay.Case) {
		delete(c.Choices, "relationship")
		delete(c.Choices, "xx.residence")
		delete(c.Facts, "part_time")
	}))
	if got := res["xx.pension"]; got.Employee != 10_000 || !slices.Equal(got.Why.Open("xx.pension"), []string{"relationship"}) || !strings.Contains(asked(got.Why), "relationship=employment trial") {
		t.Errorf("pension on trial: %d, open %v, asked %s", got.Employee, got.Why.Open("xx.pension"), asked(got.Why))
	}
	if got := res["xx.income_tax"]; got.Why.Open("xx.income_tax") != nil || asked(got.Why) != "xx.taxpayer=resident computed (resident: xx.residence=citizen unstated)" {
		t.Errorf("tax open %v, asked %s", got.Why.Open("xx.income_tax"), asked(got.Why))
	}
}

// Silence is an answer to some facts. Someone who did state one, before it came to ask something
// else, was not silent.
func TestLapsedStatement(t *testing.T) {
	p := work(t, "2026-03-01", "2026-03-31", "2026-03-31")
	silent := func(c *pay.Case) { delete(c.Choices, "xx.residence") }
	if open := results(t, p, worker(silent))["xx.income_tax"].Why.Open("xx.income_tax"); open != nil {
		t.Errorf("silence waits for %v", open)
	}
	tax := results(t, p, worker(func(c *pay.Case) { silent(c); c.Lapsed = []string{"xx.residence"} }))["xx.income_tax"]
	if open := tax.Why.Open("xx.income_tax"); !slices.Equal(open, []string{"xx.residence"}) || tax.Employee == 0 {
		t.Errorf("a lapsed statement waits for %v, tax %d", open, tax.Employee)
	}
}

// A classification goes by its own date, like an element: here the limit of a short contract
// rises in July.
func TestClassificationByItsDate(t *testing.T) {
	six := worker(short("5"))
	if got := results(t, work(t, "2026-06-01", "2026-06-30", "2026-07-05"), six)["xx.pension"].Rule; got != "covered" {
		t.Errorf("June by the period: %s", got)
	}
	if got := results(t, work(t, "2026-07-01", "2026-07-31", "2026-08-05"), six)["xx.pension"].Rule; got != "worker" {
		t.Errorf("July: %s", got)
	}
	raw := strings.Replace(string(file(t, "xland_work.json")), `"owner": "employment",
      "from": "2026-01-01",`, `"owner": "employment",
      "recognition": "pay_date",
      "from": "2026-01-01",`, 1)
	b, err := pay.Parse([]byte(raw), pay.Extension{})
	if err != nil {
		t.Fatal(err)
	}
	if byPeriod, byPayDate := b.ReadBy("xx.short_months"); byPeriod || !byPayDate {
		t.Errorf("read by period %v, by pay date %v", byPeriod, byPayDate)
	}
	p, err := b.Resolve(pay.Extension{}, pay.Period{Start: "2026-06-01", End: "2026-06-30", PayDate: "2026-07-05"}, "xx")
	if err != nil {
		t.Fatal(err)
	}
	if got := results(t, p, six)["xx.pension"].Rule; got != "worker" {
		t.Errorf("June by the pay date: %s", got)
	}
	r := p.Resolved()
	if len(r.Classifications) != 3 || len(r.Facts) != 4 {
		t.Errorf("made of %d classifications and %d facts", len(r.Classifications), len(r.Facts))
	}
}

// A statement answers a fact as it was asked; one no rule turns on is not part of a policy.
func TestStatements(t *testing.T) {
	b := bundle(t, "xland_work.json", pay.Extension{})
	home, _ := b.Fact("xx.residence")
	part, _ := b.Fact("part_time")
	if _, ok := b.Fact("age"); ok {
		t.Error("the bundle says nothing of age")
	}
	if part.Kind != pay.NumberFact || !part.Flag() || home.Flag() {
		t.Errorf("part time %+v", part)
	}
	for _, c := range []struct {
		name string
		f    pay.Fact
		s    pay.Statement
		want bool
	}{
		{"an option", home, pay.Statement{Kind: pay.ChoiceFact, Value: "visitor"}, true},
		{"none of them", home, pay.Statement{Kind: pay.ChoiceFact, Value: "tourist"}, false},
		{"asked as a number", home, pay.Statement{Kind: pay.NumberFact, Value: "visitor"}, false},
		{"asked something else", home, pay.Statement{Kind: pay.ChoiceFact, Value: "visitor", Revision: 1}, false},
		{"yes", part, pay.Statement{Kind: pay.NumberFact, Value: "1"}, true},
		{"neither yes nor no", part, pay.Statement{Kind: pay.NumberFact, Value: "2"}, false},
	} {
		if got := c.f.Standing(c.s); got != c.want {
			t.Errorf("%s: stands %v", c.name, got)
		}
	}
	b.Facts = append(slices.Clone(b.Facts), pay.Fact{ID: "xx.hobby", Kind: pay.NumberFact, Owner: pay.OfPerson, Unstated: "0"})
	p, err := b.Resolve(pay.Extension{}, pay.Period{Start: "2026-03-01", End: "2026-03-31", PayDate: "2026-03-31"}, "xx")
	if err != nil {
		t.Fatal(err)
	}
	if f := p.Resolved().Facts; len(f) != 4 || slices.ContainsFunc(f, func(f pay.Fact) bool { return f.ID == "xx.hobby" }) {
		t.Errorf("made of %+v", f)
	}
}

func TestParseRefusesClassifications(t *testing.T) {
	good := string(file(t, "xland_work.json"))
	for _, c := range []struct{ name, old, new, want string }{
		{"a classification asks another", `{"fact": "xx.residence", "in": ["visitor"]}`, `{"class": "xx.firm", "in": ["small"]}`, "one layer"},
		{"what someone is asks how many are", `{"fact": "relationship", "in": ["service"]}`, `{"fact": "insured_count", "op": ">", "value": "10"}`, "added up from what people are"},
		{"a firm asks about a person", `{"fact": "xx.founded", "in": ["cooperative"]}`, `{"fact": "xx.residence", "in": ["visitor"]}`, "which is of the person"},
		{"a person asks about a contract", `{"fact": "xx.residence", "in": ["visitor"]}`, `{"fact": "part_time", "op": "=", "value": "1"}`, "which is of the employment"},
		{"a person asks an amount", `{"fact": "xx.residence", "in": ["visitor"]}`, `{"amount": "xx.wages", "op": ">", "value": "1"}`, "asks an amount"},
		{"two things in one condition", `{"fact": "xx.residence", "in": ["visitor"]}`, `{"fact": "xx.residence", "class": "xx.firm", "in": ["visitor"]}`, "asks one fact"},
		{"nothing in a condition", `{"fact": "xx.residence", "in": ["visitor"]}`, `{"in": ["visitor"]}`, "asks one fact"},
		{"a choice compared", `{"fact": "xx.residence", "in": ["visitor"]}`, `{"fact": "xx.residence", "op": "=", "value": "1"}`, "one of a list"},
		{"a number from a list", `{"fact": "unpaid_days", "op": ">=", "value": "14"}`, `{"fact": "unpaid_days", "in": ["14"]}`, "is a number"},
		{"an option the fact lacks", `"in": ["visitor"]}], "is"`, `"in": ["tourist"]}], "is"`, `no value "tourist"`},
		{"a value the classification lacks", `{"class": "xx.firm", "in": ["small"]}`, `{"class": "xx.firm", "in": ["tiny"]}`, `no value "tiny"`},
		{"unknown classification", `{"class": "xx.firm", "in": ["small"]}`, `{"class": "xx.farm", "in": ["small"]}`, `unknown classification "xx.farm"`},
		{"unknown fact", `"fact": "insured_elsewhere"`, `"fact": "shoe_size"`, "shoe_size"},
		{"undeclared amount", `"amount": "xx.agreed"`, `"amount": "xx.promised"`, "xx.promised"},
		{"unknown param", `"$xx.small_people"`, `"$xx.few_people"`, "xx.few_people"},
		{"a rule for everyone", `[{"fact": "relationship", "in": ["service"]}]`, `[]`, "that is otherwise"},
		{"gives a value it lacks", `"is": "outside"`, `"is": "away"`, `"away"`},
		{"otherwise a value it lacks", `"otherwise": "regular"`, `"otherwise": "normal"`, `"normal"`},
		{"same rule twice", `"id": "short"`, `"id": "service"`, "ID of its own"},
		{"unknown owner", `"owner": "employment"`, `"owner": "team"`, `"team"`},
		{"starts after what asks it", `"owner": "legal_entity",
      "from": "2026-01-01"`, `"owner": "legal_entity",
      "from": "2026-02-01"`, "class_missing: xx.firm"},
		{"changes a shared fact", `{"id": "part_time", "unstated": "0"}`, `{"id": "part_time", "kind": "choice", "unstated": "0"}`, "means the same everywhere"},
		{"says nothing of a shared fact", `{"id": "part_time", "unstated": "0"}`, `{"id": "part_time"}`, "says nothing"},
		{"plain and on trial", `{"id": "part_time", "unstated": "0"}`, `{"id": "part_time", "unstated": "0", "trial": "1"}`, "exclude each other"},
		{"a trial it lacks", `"trial": "employment"`, `"trial": "friendship"`, `no option "friendship"`},
		{"unstated and no number", `"unstated": "0"`, `"unstated": "no"`, "plain number"},
		{"neither yes nor no", `{"id": "part_time", "unstated": "0"}`, `{"id": "part_time", "unstated": "2"}`, "neither 1 nor 0"},
		{"revision below zero", `{"id": "part_time", "unstated": "0"}`, `{"id": "part_time", "unstated": "0", "revision": -1}`, "revision -1"},
		{"a fact without a name", `"names": {"en": "Residence"},`, ``, "needs a name"},
		{"a fact and a tag", `["xx.wages", "xx.agreed"]`, `["xx.wages", "xx.agreed", "xx.founded"]`, "both a fact and a tag"},
		{"a foreign fact", `"id": "xx.founded"`, `"id": "yy.founded"`, "yy.founded"},
		{"elsewhere, not said where", `, "by": {"id": "xx.other_firm", "names": {"en": "the other firm"}}`, ``, "names who covers"},
		{"elsewhere by no name", `"by": {"id": "xx.other_firm", "names": {"en": "the other firm"}}`, `"by": {"id": "xx.other_firm"}`, "a name"},
		{"left open for no reason", `"unsettled": {"en": "whether the health act follows the pension act here"}`, `"unsettled": {}`, "needs its reason"},
		{"unknown field", `"otherwise": "regular"`, `"otherwise": "regular", "else": "regular"`, "else"},
	} {
		if !strings.Contains(good, c.old) {
			t.Errorf("%s: the fixture has no %s", c.name, c.old)
			continue
		}
		if _, err := pay.Parse([]byte(strings.Replace(good, c.old, c.new, 1)), pay.Extension{}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want one about %q", c.name, err, c.want)
		}
	}
}

// Whoever publishes a bundle sees what its tables say that they may not have meant.
func TestTables(t *testing.T) {
	good := string(file(t, "xland_work.json"))
	notes := func(name, old, with string) map[string]bool {
		t.Helper()
		if !strings.Contains(good, old) {
			t.Fatalf("%s: the fixture has no %s", name, old)
		}
		b, err := pay.Parse([]byte(strings.Replace(good, old, with, 1)), pay.Extension{})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		all, err := b.Tables(pay.Extension{})
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]bool{}
		for _, n := range all {
			out[strings.TrimSuffix(n.String(), ", ")] = true
		}
		return out
	}
	// Meant: which of two that both hold comes first.
	meant := notes("as it is", "xx.worker", "xx.worker")
	if want := []string{"xx.accident overlap: outside, small_firm", "xx.pension overlap: elsewhere, absent", "xx.pension overlap: worker, absent", "xx.pension overlap: worker, elsewhere",
		"xx.worker overlap: service, low", "xx.worker overlap: service, short", "xx.worker overlap: short, low"}; !slices.Equal(slices.Sorted(maps.Keys(meant)), want) {
		t.Errorf("as it is: %q", slices.Sorted(maps.Keys(meant)))
	}
	short := `{"id": "short", "when": [{"fact": "contract_term", "in": ["fixed"]}, {"fact": "contract_months", "op": "<", "value": "$xx.short_months"}], "is": "temporary"}`
	after := func(rule string) string { return short + ",\n" + rule }
	for _, c := range []struct{ name, old, with, want string }{
		{"the same again", short, after(`{"id": "again", "when": [{"fact": "contract_months", "op": "<", "value": "$xx.short_months"}, {"fact": "contract_term", "in": ["fixed"]}], "is": "marginal"}`), "xx.worker unreachable: short, again"},
		{"narrower under wider", short, after(`{"id": "month", "when": [{"fact": "contract_term", "in": ["fixed"]}, {"fact": "contract_months", "op": "<=", "value": "2"}, {"fact": "part_time", "op": "=", "value": "1"}], "is": "marginal"}`), "xx.worker unreachable: short, month"},
		// Three months are short from July only.
		{"wider in part of the year", short, after(`{"id": "quarter", "when": [{"fact": "contract_term", "in": ["fixed"]}, {"fact": "contract_months", "op": "=", "value": "3"}], "is": "marginal"}`), "xx.worker unreachable: short, quarter"},
		{"the bound itself is left", `"value": "$xx.short_months"}], "is": "temporary"}`, `"value": "4"}], "is": "temporary"},
        {"id": "four", "when": [{"fact": "contract_term", "in": ["fixed"]}, {"fact": "contract_months", "op": "<=", "value": "4"}], "is": "marginal"}`, "xx.worker overlap: short, four"},
		{"never both", short, after(`{"id": "none", "when": [{"fact": "contract_months", "op": "<", "value": "3"}, {"fact": "contract_months", "op": ">=", "value": "3"}], "is": "marginal"}`), "xx.worker never_holds: none"},
		{"a value nobody gets", `"in": ["cooperative"]}, {"fact": "insured_count", "op": "<=", "value": "$xx.small_people"}], "is": "small"`, `"in": ["cooperative"]}], "is": "ordinary"`, "xx.firm never_given: small"},
	} {
		if got := notes(c.name, c.old, c.with); !got[c.want] {
			t.Errorf("%s: noted %q, want %s", c.name, slices.Sorted(maps.Keys(got)), c.want)
		} else if strings.HasSuffix(c.want, "four") && got["xx.worker unreachable: short, four"] {
			t.Errorf("%s: noted as unreachable", c.name)
		}
	}
}

// perFirm writes the accident fund's two rows for firms as one, whose rate goes by the kind of firm.
func perFirm(t *testing.T) string {
	t.Helper()
	var raw map[string]any
	if err := json.Unmarshal(file(t, "xland_work.json"), &raw); err != nil {
		t.Fatal(err)
	}
	fund := raw["elements"].([]any)[1].(map[string]any)
	who := fund["who"].([]any)
	who[2].(map[string]any)["per"] = map[string]any{"class": "xx.firm", "args": map[string]any{"small": map[string]any{"employer": "0"}}}
	fund["who"] = []any{who[0], who[2]}
	out, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// Who is insured and at what rate are two questions: a rule gives the rate by what the firm is, and
// says so in its trace.
func TestRatePerClass(t *testing.T) {
	good := perFirm(t)
	b, err := pay.Parse([]byte(good), pay.Extension{})
	if err != nil {
		t.Fatal(err)
	}
	p, err := b.Resolve(pay.Extension{}, pay.Period{Start: "2026-03-01", End: "2026-03-31", PayDate: "2026-03-31"}, "xx")
	if err != nil {
		t.Fatal(err)
	}
	small := func(c *pay.Case) { c.Choices["xx.founded"], c.Facts["insured_count"] = "cooperative", dec("10") }
	for _, c := range []struct {
		name string
		in   func(*pay.Case)
		want string
	}{
		{"an ordinary firm", nil, "covered 1000 asked ordinary"},
		{"a small one", small, "covered 0 asked small"},
		{"for services at a small one", func(c *pay.Case) { small(c); c.Choices["relationship"] = "service" }, "outside 0 asked "},
	} {
		r := results(t, p, worker(c.in))["xx.accident"]
		class := ""
		for _, a := range r.Why.Asked {
			if a.What == "xx.firm" {
				class = a.Value
			}
		}
		if got := fmt.Sprintf("%s %d asked %s", r.Rule, r.Employer, class); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}

	// The same can be asked without computing anyone's pay.
	if c, _, err := p.Judge("xx.accident", worker(small)); err != nil || c != pay.Covered {
		t.Errorf("judged %s (%v)", c, err)
	}
	if v, why, err := p.Classify("xx.firm", worker(small)); err != nil || v != "small" || len(why.Asked) != 2 {
		t.Errorf("classified %s by %+v (%v)", v, why, err)
	}
	var u *pay.Unsupported
	lacking := worker(small)
	delete(lacking.Facts, "insured_count")
	if _, err := p.Compute(platform.RoundLine, []pay.Case{lacking}); !errors.As(err, &u) || u.Object != "insured_count" {
		t.Errorf("a firm nobody counted: %v", err)
	}
	if _, _, err := p.Classify("xx.firm", lacking); !errors.As(err, &u) || u.Object != "insured_count" {
		t.Errorf("a firm nobody counted, classified: %v", err)
	}

	for _, c := range []struct{ name, old, new, want string }{
		{"a value it lacks", `"args":{"small":{`, `"args":{"tiny":{`, `no value "tiny"`},
		{"unknown classification", `"class":"xx.firm"}`, `"class":"xx.farm"}`, "xx.farm"},
		{"arguments it cannot read", `"small":{"employer":"0"}`, `"small":{"employer":"$xx.nothing"}`, "xx.nothing"},
		{"nothing to pay", `"coverage":"not_covered","id":"outside"`, `"coverage":"not_covered","id":"outside","per":{"class":"xx.firm","args":{"small":{}}}`, "nothing to compute"},
	} {
		if !strings.Contains(good, c.old) {
			t.Errorf("%s: the fixture has no %s", c.name, c.old)
		} else if _, err := pay.Parse([]byte(strings.Replace(good, c.old, c.new, 1)), pay.Extension{}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want one about %q", c.name, err, c.want)
		}
	}
}

// Whose a fact is says who is asked when it is open, and from when it matters.
func TestFactsOfAPolicy(t *testing.T) {
	b, err := pay.Parse([]byte(strings.Replace(string(file(t, "xland_work.json")), `"elements": [`, `"questions": [{"id": "xx.scheme", "param": "xx.accident_rate", "from": "2026-01-01",
		"options": [{"id": "none"}, {"id": "joined", "usual": true}]}], "elements": [`, 1)), pay.Extension{})
	if err != nil {
		t.Fatal(err)
	}
	if b.AskedFrom("xx.scheme") != "" || b.AskedFrom("insured_count") != "2026-01-01" {
		t.Errorf("asked from %q and %q", b.AskedFrom("xx.scheme"), b.AskedFrom("insured_count"))
	}
	resolve := func() *pay.Policy {
		t.Helper()
		p, err := b.Resolve(pay.Extension{}, pay.Period{Start: "2026-03-01", End: "2026-03-31", PayDate: "2026-03-31"}, "xx")
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	if p := resolve(); len(p.Questions()) != 0 || p.Resolved().Question("xx.scheme") {
		t.Error("a question no rule turns on")
	}
	i := slices.IndexFunc(b.Classifications, func(c pay.Classification) bool { return c.ID == "xx.firm" })
	b.Classifications = slices.Clone(b.Classifications)
	b.Classifications[i].Rules = []pay.ClassRule{{ID: "small", When: []pay.Condition{{Fact: "xx.scheme", In: []string{"joined"}}}, Is: "small"}}
	p := resolve()
	r := p.Resolved()
	if len(p.Questions()) != 1 || !r.Question("xx.scheme") || r.Question("xx.residence") || r.Question("part_time") {
		t.Error("the question a rule turns on")
	}
	for fact, want := range map[string]pay.FactOwner{"xx.scheme": pay.OfLegalEntity, "insured_count": pay.OfLegalEntity, "part_time": pay.OfEmployment, "xx.residence": pay.OfPerson} {
		if got := r.Owner(fact); got != want {
			t.Errorf("%s is of the %s", fact, got)
		}
	}
	// Until someone answers, the usual option counts on trial.
	if v, why, err := p.Classify("xx.firm", worker(nil)); err != nil || v != "small" || !slices.Equal(why.Open("xx.firm"), []string{"xx.scheme"}) {
		t.Errorf("unanswered: %s, open %v (%v)", v, why.Open("xx.firm"), err)
	}
	if v, why, err := p.Classify("xx.firm", worker(func(c *pay.Case) { c.Choices["xx.scheme"] = "none" })); err != nil || v != "ordinary" || len(why.Open("xx.firm")) != 0 {
		t.Errorf("answered: %s, open %v (%v)", v, why.Open("xx.firm"), err)
	}
}

// A tax comes after the contributions, so its rules may turn on what the employee paid of them.
func TestTaxAsksContributions(t *testing.T) {
	good := string(file(t, "xland_work.json"))
	resident := `{"id": "resident", "coverage": "covered"`
	heavy := `{"id": "heavy", "when": [{"amount": "contributions", "op": ">", "value": "2000"}], "coverage": "not_covered"}, `
	if strings.Count(good, resident) != 1 {
		t.Fatal("the fixture has no resident")
	}
	b, err := pay.Parse([]byte(strings.Replace(good, resident, heavy+resident, 1)), pay.Extension{})
	if err != nil {
		t.Fatal(err)
	}
	p, err := b.Resolve(pay.Extension{}, pay.Period{Start: "2026-03-01", End: "2026-03-31", PayDate: "2026-03-31"}, "xx")
	if err != nil {
		t.Fatal(err)
	}
	elsewhere := worker(func(c *pay.Case) { c.Facts["insured_elsewhere"] = dec("1") })
	// The second pays 2,000 and their firm 1,000, which is not theirs; the first does not count for the second.
	res, err := p.Compute(platform.RoundLine, []pay.Case{worker(nil), elsewhere, worker(nil)})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"heavy", "resident", "heavy"} {
		tax := res[i][slices.IndexFunc(res[i], func(r pay.Result) bool { return r.Element == "xx.income_tax" })]
		if tax.Rule != want {
			t.Errorf("worker %d is taxed as %s, want %s", i, tax.Rule, want)
		}
	}
	if !p.AsksAmount("xx.wages") || !p.AsksAmount("xx.agreed") || !p.AsksAmount("contributions") || p.AsksAmount("xx.bonus") {
		t.Error("the amounts the rules turn on")
	}

	for _, c := range []struct{ name, old, new, want string }{
		{"a contribution asks", `{"class": "xx.worker", "in": ["temporary"]}`, `{"amount": "contributions", "op": ">", "value": "0"}`, "which only a tax comes after"},
		{"a classification asks", `{"fact": "relationship", "in": ["service"]}`, `{"amount": "contributions", "op": ">", "value": "0"}`, "which only a tax comes after"},
		{"a tag of that name", `["xx.wages", "xx.agreed"]`, `["xx.wages", "xx.agreed", "contributions"]`, "is no tag"},
	} {
		if !strings.Contains(good, c.old) {
			t.Errorf("%s: the fixture has no %s", c.name, c.old)
		} else if _, err := pay.Parse([]byte(strings.Replace(good, c.old, c.new, 1)), pay.Extension{}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want one about %q", c.name, err, c.want)
		}
	}
}
