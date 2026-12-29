package pay

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// built are the capabilities this package serves from data alone, each with the class it needs.
var built = map[Capability]Class{Taxation: Tax, StatutoryContributions: Contribution, PayrollCalculation: ""}

var objectID = regexp.MustCompile(`^[a-z][a-z0-9]*(\.[a-z0-9_]+)+$`)

// problems collects every fault, so an author mends a bundle in one pass.
type problems []error

func (p *problems) add(object, format string, args ...any) {
	*p = append(*p, fmt.Errorf("%s: %s", object, fmt.Sprintf(format, args...)))
}

// check refuses a bundle that is incomplete or contradicts itself on any date it covers.
func (b Bundle) check(ext Extension) error {
	var p problems
	if b.Format != Format {
		p.add("bundle", "format %d, this version reads %d", b.Format, Format)
	}
	if b.Publisher == "" || b.Revision == "" || len(b.Country) != 2 {
		p.add("bundle", "publisher, revision and a two-letter country are required")
	}
	if slices.Contains(b.Tags, AllContributions) {
		p.add(AllContributions, "is no tag: it is what the contributions come to")
	}
	b.checkCapabilities(ext, &p)
	seen := map[version]bool{}
	identity := func(id, jurisdiction, from string) {
		if !objectID.MatchString(id) || !strings.HasPrefix(id, b.Country+".") {
			p.add(id, "an ID is %s. and a name", b.Country)
		}
		if jurisdiction != "" && !within(jurisdiction, b.Country) {
			p.add(id, "jurisdiction %q is outside %s", jurisdiction, b.Country)
		}
		if _, err := time.Parse(time.DateOnly, from); err != nil {
			p.add(id, "from %q is not a date", from)
		}
		if v := (version{id, jurisdiction, from}); seen[v] {
			p.add(id, "two versions from %s", from)
		} else {
			seen[v] = true
		}
	}
	kinds, uses := map[string]ParamKind{}, map[string]Use{}
	for _, v := range b.Params {
		identity(v.ID, v.Jurisdiction, v.From)
		v.check(&p)
		if k, ok := kinds[v.ID]; ok && k != v.Kind {
			p.add(v.ID, "changes kind from %s to %s", k, v.Kind)
		}
		if u, ok := uses[v.ID]; ok && u != v.Use {
			p.add(v.ID, "changes use from %q to %q", u, v.Use)
		}
		kinds[v.ID], uses[v.ID] = v.Kind, v.Use
	}
	b.checkFacts(&p)
	facts := b.facts()
	for _, c := range b.Classifications {
		identity(c.ID, c.Jurisdiction, c.From)
		b.checkClassification(c, facts, &p)
		for id, use := range uses {
			if use == Annual && slices.ContainsFunc(c.Rules, func(r ClassRule) bool { return compares(r.When, id) }) {
				p.add(c.ID, "reads %s, which is only for settling a year", id)
			}
		}
	}
	b.checkIDs(&p)
	for _, e := range b.Elements {
		identity(e.ID, e.Jurisdiction, e.From)
		b.checkElement(e, ext, facts, &p)
		for id, use := range uses {
			if use == Annual && e.reads(id) {
				p.add(e.ID, "reads %s, which is only for settling a year", id)
			}
		}
	}
	for _, q := range b.Questions {
		identity(q.ID, "", q.From)
		q.check(kinds, &p)
	}
	if len(b.Questions) > 1 && slices.ContainsFunc(b.Classifications, func(c Classification) bool {
		return slices.ContainsFunc(c.Rules, func(r ClassRule) bool {
			return slices.ContainsFunc(r.When, func(w Condition) bool { return w.Fact == caseHolds || w.Fact == sinceFormed })
		})
	}) {
		p.add("questions", "%s and %s are of one question: with several nothing says which", caseHolds, sinceFormed)
	}
	if len(p) == 0 {
		b.checkResolved(ext, &p)
	}
	return errors.Join(p...)
}

func (v Param) check(p *problems) {
	if v.Use != "" && v.Use != Annual {
		p.add(v.ID, "unknown use %q", v.Use)
	}
	if v.Kind == Brackets {
		if err := ValidBrackets(v.Brackets); err != nil {
			p.add(v.ID, "%v", err)
		}
		if v.Value != "" {
			p.add(v.ID, "a schedule has no value")
		}
		for _, s := range v.Brackets {
			checkRate(v.ID, s.Rate, p)
		}
		return
	}
	if v.Brackets != nil {
		p.add(v.ID, "only a schedule has brackets")
	}
	n, err := plain(v.Value)
	if err != nil {
		p.add(v.ID, "%v", err)
	}
	switch v.Kind {
	case Rate:
		checkRate(v.ID, n, p)
	case Amount, Number:
	default:
		p.add(v.ID, "unknown kind %q", v.Kind)
	}
}

func checkRate(id string, rate decimal.Decimal, p *problems) {
	if rate.GreaterThan(decimal.NewFromInt(1)) {
		p.add(id, "rate %s is above 1", rate)
	}
}

func (b Bundle) checkElement(e Element, ext Extension, facts map[string]Fact, p *problems) {
	if e.Class != Contribution && e.Class != Tax {
		p.add(e.ID, "unknown class %q", e.Class)
	}
	if r := e.Recognition; r != "" && r != ByPeriod && r != ByPayDate {
		p.add(e.ID, "unknown recognition %q", r)
	}
	if e.Due != "" && (e.Due != EveryPayment || e.Class != Contribution) {
		p.add(e.ID, "due %q: only a contribution says so, and only %s", e.Due, EveryPayment)
	}
	if len(e.Names) == 0 || slices.Contains(slices.Collect(maps.Values(e.Names)), "") {
		p.add(e.ID, "needs a name in every language it lists")
	}
	b.checkBase(e.ID, e, e.Base, facts, p)
	pools := map[string]Accumulation{}
	ids := map[string]bool{}
	for i, r := range e.Who {
		if r.ID == "" || ids[r.ID] {
			p.add(e.ID, "rule %d needs an ID of its own", i+1)
		}
		ids[r.ID] = true
		if last := i == len(e.Who)-1; (len(r.When) == 0) != last {
			p.add(e.ID, "rule %s: the last rule, and only it, has no condition", r.ID)
		}
		for _, w := range r.When {
			b.checkCondition(e.ID, r.ID, w, facts, p)
			checkDate(e.ID, "rule "+r.ID, facts[w.Fact], e.Recognition, p)
			if w.Amount == AllContributions && e.Class != Tax {
				p.add(e.ID, "rule %s asks the contributions, which only a tax comes after", r.ID)
			}
		}
		if r.Names != nil && !named(r.Names) || r.Unsettled != nil && !named(r.Unsettled) {
			p.add(e.ID, "rule %s needs its reason in every language it lists", r.ID)
		}
		// Whoever reads that someone else pays has to be told who.
		if (r.Coverage == CoveredElsewhere) != (r.By != nil) {
			p.add(e.ID, "rule %s: covered elsewhere names who covers, and only that", r.ID)
		} else if r.By != nil && (!strings.HasPrefix(r.By.ID, b.Country+".") || !named(r.By.Names)) {
			p.add(e.ID, "rule %s: who covers needs an ID of the country and a name", r.ID)
		}
		if r.Per != nil {
			b.checkCondition(e.ID, r.ID, Condition{Class: r.Per.Class, In: slices.Sorted(maps.Keys(r.Per.Args))}, facts, p)
		}
		switch r.Coverage {
		case Covered:
			if _, ok := ext.method(r.Method); !ok {
				p.add(e.ID, "rule %s: unknown method %q", r.ID, r.Method)
			}
			if r.Base != nil {
				b.checkBase(e.ID+": rule "+r.ID, e, *r.Base, facts, p)
			}
			if a := r.Accumulate; a != nil {
				a.check(e.ID, r.ID, p)
				if other, ok := pools[a.Pool]; ok && other != *a {
					p.add(e.ID, "rule %s: accumulates in pool %s otherwise than the rule before it", r.ID, a.Pool)
				}
				pools[a.Pool] = *a
			}
		case CoveredElsewhere, NotCovered, Suspended:
			if r.Method != "" || r.Args != nil || r.Per != nil || r.Base != nil || r.Accumulate != nil {
				p.add(e.ID, "rule %s: nothing to compute when %s", r.ID, r.Coverage)
			}
		default:
			p.add(e.ID, "rule %s: unknown coverage %q", r.ID, r.Coverage)
		}
	}
	if len(e.Who) == 0 {
		p.add(e.ID, "applies to no one")
	}
}

func (b Bundle) checkBase(object string, e Element, base Base, facts map[string]Fact, p *problems) {
	if len(base.Include) == 0 {
		p.add(object, "its base includes nothing")
	}
	for _, t := range base.Include {
		if !slices.Contains(b.Tags, t) {
			p.add(object, "undeclared tag %q", t)
		}
	}
	if e.Class != Tax && len(base.Deduct) > 0 {
		p.add(object, "only a tax deducts contributions")
	}
	for _, a := range base.Allowances {
		if f, ok := facts[a.Per]; !ok || f.Kind != NumberFact {
			p.add(object, "allowance per unknown fact %q", a.Per)
		}
		checkDate(object, "its allowance", facts[a.Per], e.Recognition, p)
	}
}

func (b Bundle) checkCapabilities(ext Extension, p *problems) {
	for _, c := range Capabilities {
		x, ok := b.Capabilities[c]
		if !ok {
			p.add("capabilities", "%s is not declared", c)
			continue
		}
		switch x.Support {
		case SupportFull, SupportNone:
		case SupportPartial:
			if x.Missing == "" {
				p.add("capabilities", "%s is partial without saying what is missing", c)
			}
		default:
			p.add("capabilities", "%s: unknown support %q", c, x.Support)
			continue
		}
		claimed := x.Support != SupportNone
		class, data := built[c]
		switch {
		case !data && claimed && !slices.Contains(ext.Provides, c):
			p.add("capabilities", "%s needs code this version does not have", c)
		case data && class != "" && claimed != slices.ContainsFunc(b.Elements, func(e Element) bool { return e.Class == class }):
			p.add("capabilities", "%s does not match the elements declared", c)
		}
	}
	for _, c := range slices.Sorted(maps.Keys(b.Capabilities)) {
		if !slices.Contains(Capabilities, c) {
			p.add("capabilities", "unknown capability %q", c)
		}
	}
}

// checkIDs refuses one ID for two kinds of thing: a trace names each by it alone.
func (b Bundle) checkIDs(p *problems) {
	used := map[string]string{}
	use := func(id, kind string) {
		if k, ok := used[id]; ok && k != kind {
			p.add(id, "is both %s and %s", k, kind)
		}
		used[id] = kind
	}
	for _, v := range b.Params {
		use(v.ID, "a param")
	}
	for _, f := range b.Facts {
		use(f.ID, "a fact")
	}
	for _, c := range b.Classifications {
		use(c.ID, "a classification")
	}
	for _, t := range b.Tags {
		use(t, "a tag")
	}
	for _, e := range b.Elements {
		use(e.ID, "an element")
	}
	for _, q := range b.Questions {
		use(q.ID, "a question")
	}
}

// checkResolved resolves the bundle on every date something changes, in every jurisdiction
// work can be in: versions that are right one by one may still not fit together.
func (b Bundle) checkResolved(ext Extension, p *problems) {
	for _, at := range b.dates() {
		day := Period{Start: at.day, End: at.day, PayDate: at.day}
		if _, err := b.Resolve(ext, day, at.jurisdiction); err != nil {
			p.add(at.jurisdiction+" on "+at.day, "%v", err)
			continue
		}
		day.Apart = true
		if _, err := b.Resolve(ext, day, at.jurisdiction); err != nil {
			p.add(at.jurisdiction+" on "+at.day+", apart from the payroll", "%v", err)
		}
	}
}

type place struct{ day, jurisdiction string }

// dates are every day something changes, in every jurisdiction work can be in.
func (b Bundle) dates() []place {
	var days []string
	for _, v := range b.Params {
		days = append(days, v.From)
	}
	for _, e := range b.Elements {
		days = append(days, e.From)
	}
	for _, c := range b.Classifications {
		days = append(days, c.From)
	}
	slices.Sort(days)
	days = slices.Compact(days)
	var out []place
	all := b.jurisdictions()
	for _, j := range all {
		// One with parts of its own may leave values to them, as a country does to its regions.
		if slices.ContainsFunc(all, func(o string) bool { return o != j && within(o, j) }) {
			continue
		}
		for _, day := range days {
			out = append(out, place{day, j})
		}
	}
	return out
}
