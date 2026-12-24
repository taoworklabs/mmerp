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

	// total: added up over the people of a legal entity from what they are, so none of what they
	// are may turn on it.
	total bool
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

// common are the facts that mean the same in every country.
var common = []Fact{
	{ID: "age", Kind: NumberFact, Owner: OfPerson},                     // in full years, on the day the element goes by
	{ID: "dependents", Kind: NumberFact, Owner: OfPerson},              // people deducted for in the period
	{ID: "personal_allowances", Kind: NumberFact, Owner: OfEmployment}, // 1 when this pay takes the person's own allowance, else 0
	{ID: "unpaid_days", Kind: NumberFact, Owner: OfEmployment},         // working days neither worked nor paid
	{ID: "relationship", Kind: ChoiceFact, Owner: OfEmployment, Options: []Choice{{ID: "employment"}, {ID: "probation"}, {ID: "service"}}},
	{ID: "contract_term", Kind: ChoiceFact, Owner: OfEmployment, Options: []Choice{{ID: "fixed"}, {ID: "indefinite"}}},
	{ID: "contract_months", Kind: NumberFact, Owner: OfEmployment},   // full months of a fixed term
	{ID: "part_time", Kind: NumberFact, Owner: OfEmployment},         // 1 or 0
	{ID: "insured_elsewhere", Kind: NumberFact, Owner: OfEmployment}, // 1 when another employer pays the contributions, else 0
	{ID: "insured_count", Kind: NumberFact, Owner: OfLegalEntity, total: true},
}

// facts are those the bundle's rules may ask for, by ID.
func (b Bundle) facts() map[string]Fact {
	out := map[string]Fact{}
	for _, f := range common {
		out[f.ID] = f
	}
	for _, f := range b.Facts {
		if known, ok := out[f.ID]; ok { // it only says what counts meanwhile
			known.Unstated, known.Trial = f.Unstated, f.Trial
			f = known
		}
		out[f.ID] = f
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
			}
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
func (f Fact) of(c Case) (v value, ok bool, err error) {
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
	if v.source = Unstated; f.Trial != "" {
		v.source = OnTrial
	}
	if f.Kind == ChoiceFact {
		v.choice = said
		return v, true, nil
	}
	v.number, err = plain(said)
	return v, err == nil, err
}
