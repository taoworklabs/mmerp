package pay

import (
	"maps"
	"slices"
	"strings"

	"github.com/shopspring/decimal"
)

// Fact is something a rule may ask about a case. This package knows a few that mean the same
// everywhere; a bundle declares its own, and may say of either what counts while nobody stated it.
type Fact struct {
	ID    string            `json:"id"`
	Names map[string]string `json:"names,omitempty"` // by language
	Kind  FactKind          `json:"kind,omitempty"`
	Owner FactOwner         `json:"owner,omitempty"`
	// Options are what a choice may be.
	Options []Choice `json:"options,omitempty"`
	// Unstated is the value while nobody stated one, where silence has a plain meaning; Trial is one
	// to compute with meanwhile, whose amounts do not count until someone does. Without either the
	// fact is unknown, and a rule that turns on it stops the computation.
	Unstated string `json:"unstated,omitempty"`
	Trial    string `json:"trial,omitempty"`
	// Revision goes up when the fact comes to ask something else under the same ID: what was stated
	// before no longer answers it.
	Revision int `json:"revision,omitempty"`
	// Lasts is the window a statement ends with, counted from the day it holds from, such as a
	// declaration made for one tax year; nil when it holds until another is made.
	Lasts *Window `json:"lasts,omitempty"`
	// Earlier makes it tell what the payments already made do: 1 when one of the window the day falls
	// in was recognised in the pool, by whoever paid it. What is stated tells of those no payment
	// here does.
	Earlier *Earlier `json:"earlier,omitempty"`

	// by: the only date of a period it says something of; empty for either.
	by Recognition
	// total: added up over the people of a legal entity from what they are, so none of what they
	// are may turn on it.
	total bool
	flag  bool // a number that is 1 or 0
}

// Earlier is the income a fact looks for among what was paid in a window.
type Earlier struct {
	Element string `json:"element"`
	Pool    string `json:"pool"`
	Window  Window `json:"window"`
}

// Statement is what someone said of a fact, as they were asked it: a later bundle may ask
// otherwise. Value is an option's ID or a plain decimal.
type Statement struct {
	Kind     FactKind `json:"kind"`
	Revision int      `json:"revision,omitempty"`
	Value    string   `json:"value"`
}

// Standing tells whether a statement still says something of f.
func (f Fact) Standing(s Statement) bool {
	return s.Kind == f.Kind && s.Revision == f.Revision && f.Allows(s.Value)
}

// Until is the last day a statement made to hold from a day does, empty when nothing ends it.
func (f Fact) Until(from string) string {
	if f.Lasts == nil {
		return ""
	}
	_, to, err := f.Lasts.Span(from)
	if err != nil {
		return from // no bundle has such a window, and a day is no date
	}
	return to
}

// Holds tells whether a statement made to hold from a day still does on another.
func (f Fact) Holds(from, day string) bool {
	to := f.Until(from)
	return from <= day && (to == "" || day <= to)
}

// Allows tells whether value is one f may have.
func (f Fact) Allows(value string) bool {
	if f.Kind == ChoiceFact {
		return f.option(value)
	}
	if f.Flag() {
		return value == "0" || value == "1"
	}
	_, err := plain(value)
	return err == nil
}

// Flag tells that f is a number that says yes, 1, or no, 0.
func (f Fact) Flag() bool { return f.flag || f.Earlier != nil }

// Fact returns a fact the bundle speaks of, with what every country says of it.
func (b Bundle) Fact(id string) (Fact, bool) {
	if !slices.ContainsFunc(b.Facts, func(f Fact) bool { return f.ID == id }) {
		return Fact{}, false
	}
	return b.facts()[id], true
}

// Choice is one value of a fact or a classification. Its ID never comes to mean something else.
type Choice struct {
	ID    string            `json:"id"`
	Names map[string]string `json:"names,omitempty"`
}

type FactKind string

const (
	NumberFact FactKind = "number"
	ChoiceFact FactKind = "choice"
)

// FactOwner is whose a fact is: it says how long it stays true and who else shares it.
type FactOwner string

const (
	OfPerson      FactOwner = "person"     // follows them to every job
	OfEmployment  FactOwner = "employment" // of one contract or period with one employer
	OfLegalEntity FactOwner = "legal_entity"
)

// common are the facts that mean the same in every country. Those of a contract are of the one the
// case goes by on the date that what asks goes by: the longest of the period, or the one in force on
// the day of payment, the last one when it is over.
var common = []Fact{
	{ID: "age", Kind: NumberFact, Owner: OfPerson},                     // in full years, on the day the element goes by
	{ID: "dependents", Kind: NumberFact, Owner: OfPerson},              // people deducted for in the period
	{ID: "personal_allowances", Kind: NumberFact, Owner: OfEmployment}, // 1 when this pay takes the person's own allowance, else 0
	{ID: "unpaid_days", Kind: NumberFact, Owner: OfEmployment},         // working days neither worked nor paid
	// Working days not paid under contracts of the relationship the case goes by: absences, and days
	// under another kind of contract.
	{ID: "days_outside", Kind: NumberFact, Owner: OfEmployment, by: ByPeriod},
	// The same, not paid under the longest of those contracts: days under a shorter one count too.
	{ID: "days_off_longest", Kind: NumberFact, Owner: OfEmployment, by: ByPeriod},
	// Full months of the shortest contract of that relationship worked under in the period, or in
	// force on the day of payment when it goes by that; 1200 without an end.
	{ID: "shortest_months", Kind: NumberFact, Owner: OfEmployment},
	// Full months of the longest contract other than for services, among those worked under in the
	// period and the one of the day of payment; 0 when all are for services.
	{ID: "longest_months", Kind: NumberFact, Owner: OfEmployment, by: ByPayDate},
	// Where the day of payment stands to the employment with whoever pays: under a contract; on its
	// last day; past the end of the last contract while still employed; or after the employment ended.
	{ID: "contract_standing", Kind: ChoiceFact, Owner: OfEmployment, by: ByPayDate,
		Options: []Choice{{ID: "in_force"}, {ID: "last_day"}, {ID: "lapsed"}, {ID: "ended"}}},
	// Work of the period was done under a contract of another relationship than the one of that day.
	{ID: "mixed_relationships", Kind: NumberFact, Owner: OfEmployment, flag: true, by: ByPayDate},
	{ID: "relationship", Kind: ChoiceFact, Owner: OfEmployment, Options: []Choice{{ID: "employment"}, {ID: "probation"}, {ID: "service"}}},
	{ID: "contract_term", Kind: ChoiceFact, Owner: OfEmployment, Options: []Choice{{ID: "fixed"}, {ID: "indefinite"}}},
	{ID: "contract_months", Kind: NumberFact, Owner: OfEmployment}, // full months of a fixed term
	{ID: "part_time", Kind: NumberFact, Owner: OfEmployment, flag: true},
	{ID: "insured_elsewhere", Kind: NumberFact, Owner: OfEmployment, flag: true}, // another employer pays the contributions
	// What a legal entity answered to the question the bundle asks of it: whether it still holds in
	// the period, and the months since it was formed, 0 in the month it was.
	{ID: caseHolds, Kind: ChoiceFact, Owner: OfLegalEntity, Options: []Choice{{ID: "throughout"}, {ID: "partly"}, {ID: "over"}}},
	{ID: sinceFormed, Kind: NumberFact, Owner: OfLegalEntity},
	// People insured through it in the period, everyone who may count, and those who count however
	// a law may be read; then the most of either in a month before, since it was formed.
	{ID: "insured_count", Kind: NumberFact, Owner: OfLegalEntity, total: true},
	{ID: "insured_sure", Kind: NumberFact, Owner: OfLegalEntity, total: true},
	{ID: "insured_peak", Kind: NumberFact, Owner: OfLegalEntity, total: true},
	{ID: "insured_peak_sure", Kind: NumberFact, Owner: OfLegalEntity, total: true},
}

const (
	caseHolds   = "case_holds"
	sinceFormed = "months_since_formed"
)

// facts are those the bundle's rules may ask for, by ID.
func (b Bundle) facts() map[string]Fact {
	out := map[string]Fact{}
	for _, f := range common {
		out[f.ID] = f
	}
	for _, f := range b.Facts {
		if known, ok := out[f.ID]; ok { // it only says what counts meanwhile
			known.Unstated, known.Trial, known.Revision = f.Unstated, f.Trial, f.Revision
			f = known
		}
		out[f.ID] = f
	}
	for _, q := range b.Questions {
		out[q.ID] = q.fact()
	}
	return out
}

func (f Fact) option(id string) bool {
	return slices.ContainsFunc(f.Options, func(c Choice) bool { return c.ID == id })
}

func (b Bundle) checkFacts(p *problems) {
	seen := map[string]bool{}
	for _, f := range b.Facts {
		if seen[f.ID] {
			p.add(f.ID, "declared twice")
		}
		seen[f.ID] = true
		i := slices.IndexFunc(common, func(c Fact) bool { return c.ID == f.ID })
		if i >= 0 {
			if f.Names != nil || f.Kind != "" || f.Owner != "" || f.Options != nil {
				p.add(f.ID, "means the same everywhere: a bundle only says what counts while it is unstated")
			}
			if f.Unstated == "" && f.Trial == "" {
				p.add(f.ID, "says nothing")
			}
			f.Kind, f.Options = common[i].Kind, common[i].Options
		} else {
			if !objectID.MatchString(f.ID) || !strings.HasPrefix(f.ID, b.Country+".") {
				p.add(f.ID, "an ID is %s. and a name", b.Country)
			}
			if !named(f.Names) {
				p.add(f.ID, "needs a name in every language it lists")
			}
			if f.Owner != OfPerson && f.Owner != OfEmployment && f.Owner != OfLegalEntity {
				p.add(f.ID, "unknown owner %q", f.Owner)
			}
			switch f.Kind {
			case NumberFact:
				if f.Options != nil {
					p.add(f.ID, "a number has no options")
				}
			case ChoiceFact:
				checkChoices(f.ID, f.Options, p)
			default:
				p.add(f.ID, "unknown kind %q", f.Kind)
			}
		}
		if f.Unstated != "" && f.Trial != "" {
			p.add(f.ID, "unstated and trial exclude each other")
		}
		if v := f.Unstated + f.Trial; v != "" && f.Kind == ChoiceFact && !f.option(v) {
			p.add(f.ID, "has no option %q", v)
		} else if v != "" && f.Kind == NumberFact {
			if _, err := plain(v); err != nil {
				p.add(f.ID, "%v", err)
			} else if i >= 0 && !(Fact{Kind: NumberFact, flag: common[i].flag}).Allows(v) {
				p.add(f.ID, "%q is neither 1 nor 0", v)
			}
		}
		if f.Lasts != nil {
			if _, _, err := f.Lasts.Span("2000-01-01"); err != nil {
				p.add(f.ID, "%v", err)
			}
			if i >= 0 {
				p.add(f.ID, "how long it lasts is not a bundle's to say")
			}
		}
		if a := f.Earlier; a != nil {
			if _, _, err := a.Window.Span("2000-01-01"); err != nil {
				p.add(f.ID, "%v", err)
			}
			if i >= 0 || f.Kind != NumberFact || f.Owner != OfPerson {
				p.add(f.ID, "what was paid before is a number of a person's own")
			}
			// A payment from before anything was added up tells nothing.
			if f.Trial == "" {
				p.add(f.ID, "needs a trial value for payments that do not tell")
			}
			if !(Resolved{Elements: b.Elements}).Adds(a.Element, a.Pool) {
				p.add(f.ID, "%s has no pool %q", a.Element, a.Pool)
			}
		}
		if f.Revision < 0 {
			p.add(f.ID, "revision %d", f.Revision)
		}
	}
}

func checkChoices(id string, all []Choice, p *problems) {
	if len(all) < 2 {
		p.add(id, "needs values to choose from")
	}
	seen := map[string]bool{}
	for i, c := range all {
		if c.ID == "" || seen[c.ID] {
			p.add(id, "value %d needs an ID of its own", i+1)
		}
		seen[c.ID] = true
		if !named(c.Names) {
			p.add(id, "value %s needs a name in every language it lists", c.ID)
		}
	}
}

func named(names map[string]string) bool {
	return len(names) > 0 && !slices.Contains(slices.Collect(maps.Values(names)), "")
}

// Source is where the value a rule asked for comes from.
type Source string

const (
	Stated   Source = "stated"
	Unstated Source = "unstated" // nobody said, and silence means this
	OnTrial  Source = "trial"    // nobody said: the amounts do not count until someone does
	Computed Source = "computed" // a classification, or an amount of the case
)

// value is what a case says of a fact.
type value struct {
	number decimal.Decimal
	choice string
	source Source
}

func (v value) String() string {
	if v.choice != "" {
		return v.choice
	}
	return v.number.String()
}

// of reads a fact from a case; ok is false when it is unknown.
func (f Fact) of(c Said) (v value, ok bool, err error) {
	if f.Kind == ChoiceFact {
		if v.choice, ok = c.Choices[f.ID]; ok && !f.option(v.choice) {
			return v, false, &Unsupported{Code: FactInvalid, Object: f.ID}
		}
	} else {
		v.number, ok = c.Facts[f.ID]
	}
	if ok {
		v.source = Stated
		return v, true, nil
	}
	said := f.Unstated + f.Trial // one of them at most
	if said == "" {
		return v, false, nil
	}
	if v.source = Unstated; f.Trial != "" || slices.Contains(c.Lapsed, f.ID) {
		v.source = OnTrial
	}
	if f.Kind == ChoiceFact {
		v.choice = said
		return v, true, nil
	}
	v.number, err = plain(said)
	return v, err == nil, err
}
