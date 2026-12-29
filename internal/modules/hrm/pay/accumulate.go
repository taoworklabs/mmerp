package pay

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"time"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/platform"
)

// Accumulation computes a rule over everything recognised in a window of time, this payment
// included, less what the earlier ones already withheld. A rule without one goes payment by
// payment. Nothing here has a default: each is a choice of the law.
type Accumulation struct {
	// Pool is the kind of income: only payments of one pool add up, and the rules of an element
	// that share a pool share all of this.
	Pool         string       `json:"pool"`
	Window       Window       `json:"window"`
	OverWithheld OverWithheld `json:"over_withheld"`
	PolicyChange PolicyChange `json:"policy_change"`
}

// Window is a stretch of whole months, the first of them beginning on Start.
type Window struct {
	Every WindowUnit `json:"every"`
	Start string     `json:"start,omitempty"` // MM-DD, up to the 28th; empty: 1 January
}

type WindowUnit string

const (
	EveryMonth   WindowUnit = "month"
	EveryQuarter WindowUnit = "quarter"
	EveryYear    WindowUnit = "year"
)

var windowMonths = map[WindowUnit]int{EveryMonth: 1, EveryQuarter: 3, EveryYear: 12}

// OverWithheld is what becomes of what was withheld beyond what the window owes.
type OverWithheld string

const (
	// Refund hands it back with this payment.
	Refund OverWithheld = "refund"
	// CarryForward leaves it to be used up by later payments of the window.
	CarryForward OverWithheld = "carry_forward"
	// SettleAnnually sets it aside for the settlement of the year: later payments do not use it.
	SettleAnnually OverWithheld = "annual_reconciliation"
	// ManualReview withholds nothing and leaves the choice of the other three to a person.
	ManualReview OverWithheld = "manual_review"
)

// PolicyChange is what happens when the price of a rule changes between two payments of a window.
type PolicyChange string

const (
	// Restate prices the whole window by the law in force now.
	Restate PolicyChange = "restate"
	// Refuse stops the computation.
	Refuse PolicyChange = "refuse"
)

// Account is whose payments add up: what one payer pays one person.
type Account struct {
	Subject string `json:"subject"`
	Payer   string `json:"payer"`
}

// Before is what was recognised before a case. The caller gives every payment it knows of the
// account; which of them count is for the policy to say.
type Before struct {
	Account Account `json:"account"`
	// Seq orders the payments recognised on one day.
	Seq   int     `json:"seq"`
	Prior []Prior `json:"prior,omitempty"`
	// Chosen is what a person decided, by element, where the policy leaves it to one.
	Chosen map[string]Chosen `json:"chosen,omitempty"`
}

// Chosen is what a person decided becomes of an amount withheld beyond the one due, in the window
// that starts on From. It is about that amount: another one is theirs to decide again.
type Chosen struct {
	Way    OverWithheld `json:"way"`
	Amount int64        `json:"amount"`
	From   string       `json:"from"`
}

// Prior is what a payment leaves to the later ones. The engine writes it in a result and reads it
// back; nothing else makes one, not even for a payment made elsewhere: see Opening.
type Prior struct {
	Account Account `json:"account"`
	Element string  `json:"element"`
	// Scope is the jurisdiction the element was declared for: two side by side are apart. Place is
	// the narrowest whose values priced it: within one scope, another place is another law.
	Scope string `json:"scope,omitempty"`
	Place string `json:"place,omitempty"`
	Pool  string `json:"pool"`
	From  string `json:"from"` // the window
	To    string `json:"to"`
	On    string `json:"on"` // the day it was recognised
	Seq   int    `json:"seq"`
	// Shape and Price are digests of what the amount is made of and of what it was priced by.
	Shape    string          `json:"shape"`
	Price    string          `json:"price"`
	Amount   decimal.Decimal `json:"amount"`
	Deducted int64           `json:"deducted"`
	// Taken and Given are this payment's part of the window's allowances and base: see Result.
	Taken    map[string]int64 `json:"taken,omitempty"`
	Given    decimal.Decimal  `json:"given"`
	Employee Paid             `json:"employee"`
	Employer Paid             `json:"employer"`
}

// Opened is a payment made before the policy was computed with, as someone states it: what of it was
// recognised, what was taken off, and what was withheld.
type Opened struct {
	On       string
	Amount   decimal.Decimal
	Deducted int64
	Taken    map[string]int64 // by the fact each allowance is per
	Withheld int64
}

// Opening is what such a payment leaves to the later ones of a window that is open: it counts by the
// rules the window has now, before any payment of its day. It is refused where the price of a rule
// turns on more than was stated.
func (p *Policy) Opening(o Open, by Account, in Opened) (Prior, error) {
	for _, e := range p.elements {
		if e.id != o.Element {
			continue
		}
		for _, r := range e.rules {
			a := r.running
			if a == nil || a.Pool != o.Pool {
				continue
			}
			if r.per != "" || in.On < a.from || in.On > a.to {
				return Prior{}, &Unsupported{Code: AccumulationMissing, Object: e.id}
			}
			given := in.Amount.Sub(decimal.NewFromInt(in.Deducted))
			for _, n := range in.Taken {
				given = given.Sub(decimal.NewFromInt(n))
			}
			return Prior{Account: by, Element: e.id, Scope: a.scope, Place: r.price.place, Pool: a.Pool, From: a.from, To: a.to, On: in.On, Shape: a.shape, Price: r.price.key,
				Amount: in.Amount, Deducted: in.Deducted, Taken: in.Taken, Given: decimal.Max(given, decimal.Zero), Employee: Paid{Withheld: in.Withheld}}, nil
		}
	}
	return Prior{}, &Unsupported{Code: AccumulationMissing, Object: o.Element}
}

// Paid is what one payment did for one side.
type Paid struct {
	Withheld int64 `json:"withheld"`
	Returned int64 `json:"returned,omitempty"`
	SetAside int64 `json:"set_aside,omitempty"`
}

func (p Paid) held() int64 { return p.Withheld - p.Returned - p.SetAside }

// Running is where the window of a rule that accumulates stands after a payment. On each side
// what was withheld, less what was returned and set aside, is Due and Carried.
type Running struct {
	Amount   decimal.Decimal `json:"amount"` // recognised in the window, this payment included
	Employee Standing        `json:"employee"`
	Employer Standing        `json:"employer"`
	// Review: too much was withheld and nobody chose yet what becomes of it.
	Review bool  `json:"review,omitempty"`
	Kept   Prior `json:"kept"`
}

// Standing is what the window owes and what was withheld beyond it.
type Standing struct {
	Due     int64 `json:"due"`
	Carried int64 `json:"carried,omitempty"`
}

const (
	// AccumulationMissing: the case does not say what was recognised before it, not even nothing.
	AccumulationMissing = "accumulation_missing"
	// AccumulationOrder: a payment recognised later in the window is already there, or another one
	// of the account is computed at the same time under the same number.
	AccumulationOrder = "accumulation_order"
	// PolicyChangesWithinWindow: earlier payments of the window were computed by another law.
	PolicyChangesWithinWindow = "policy_changes_within_window"
)

// Span is the first and last day of the window a day falls in.
func (w Window) Span(day string) (from, to string, err error) {
	at, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return "", "", err
	}
	start := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	if w.Start != "" {
		if start, err = time.Parse(time.DateOnly, "2000-"+w.Start); err != nil || start.Day() > 28 {
			return "", "", fmt.Errorf("pay: a window starts on MM-DD, up to the 28th, not %q", w.Start)
		}
	}
	months, ok := windowMonths[w.Every]
	if !ok {
		return "", "", fmt.Errorf("pay: unknown window %q", w.Every)
	}
	first := time.Date(at.Year(), at.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
	if at.Before(first) {
		first = first.AddDate(0, -1, 0)
	}
	first = first.AddDate(0, -(int(first.Month()-start.Month())+12)%months, 0)
	return first.Format(time.DateOnly), first.AddDate(0, months, -1).Format(time.DateOnly), nil
}

var poolID = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func (a Accumulation) check(object, rule string, p *problems) {
	if !poolID.MatchString(a.Pool) {
		p.add(object, "rule %s: accumulates in a pool without a name", rule)
	}
	if _, _, err := a.Window.Span("2000-01-01"); err != nil {
		p.add(object, "rule %s: %v", rule, err)
	}
	if !slices.Contains([]OverWithheld{Refund, CarryForward, SettleAnnually, ManualReview}, a.OverWithheld) {
		p.add(object, "rule %s: does not say what becomes of what was withheld beyond the amount due: %q", rule, a.OverWithheld)
	}
	if a.PolicyChange != Restate && a.PolicyChange != Refuse {
		p.add(object, "rule %s: does not say what a change of the law within the window does: %q", rule, a.PolicyChange)
	}
}

// price is a calculation; key and place tell it from another when payments add up.
type price struct {
	calc       Calc
	key, place string
}

// price identifies a calculation by what it is and the values of the params it reads: one issued
// again with the same value is no change.
func (p *Policy) price(e Element, b Base, method string, args json.RawMessage, calc Calc) (price, error) {
	type read struct {
		ID       string
		Value    string
		Brackets []Bracket
	}
	out, reads := price{calc: calc, place: e.Jurisdiction}, []read{}
	for _, id := range slices.Sorted(maps.Keys(p.params)) {
		if !b.reads(id) && !names(args, id) {
			continue
		}
		v := p.params[id]
		if len(v.Jurisdiction) > len(out.place) {
			out.place = v.Jurisdiction
		}
		r := read{ID: id, Brackets: v.Brackets}
		if v.Kind != Brackets {
			n, err := plain(v.Value)
			if err != nil {
				return out, err
			}
			r.Value = n.String()
		}
		reads = append(reads, r)
	}
	var err error
	out.key, err = Digest(struct {
		Allowances []Allowance
		Floor, Cap *Limit
		Method     string
		Args       json.RawMessage
		Reads      []read
	}{b.Allowances, b.Floor, b.Cap, method, args, reads})
	return out, err
}

// running is a rule that accumulates, for one policy.
type running struct {
	Accumulation
	scope, from, to string
	shape           string
}

func accumulate(a Accumulation, b Base, scope, on string) (*running, error) {
	out := &running{Accumulation: a, scope: scope}
	var err error
	if out.from, out.to, err = a.Window.Span(on); err != nil {
		return nil, err
	}
	out.shape, err = Digest(struct {
		Include, Deduct []string
		Window          Window
	}{b.Include, b.Deduct, a.Window})
	return out, err
}

// Open is a window that is open on the day an element of a policy goes by, for one pool.
type Open struct {
	Element, Pool string
	By            Recognition
	On, From, To  string
	OverWithheld  OverWithheld
	Allowances    []string // the facts what it takes off is per
}

// Open lists the windows a policy adds payments up in; none when it goes payment by payment.
func (p *Policy) Open() []Open {
	var out []Open
	for _, e := range p.elements {
		for _, r := range e.rules {
			a := r.running
			if a == nil {
				continue
			}
			i := slices.IndexFunc(out, func(o Open) bool { return o.Element == e.id && o.Pool == a.Pool })
			if i < 0 {
				i = len(out)
				out = append(out, Open{Element: e.id, Pool: a.Pool, By: e.by, On: e.on, From: a.from, To: a.to, OverWithheld: a.OverWithheld})
			}
			for _, x := range r.base.allowances {
				if !slices.Contains(out[i].Allowances, x.per) {
					out[i].Allowances = append(out[i].Allowances, x.per)
				}
			}
		}
	}
	return out
}

// Recognition is the date an element in force goes by.
func (p *Policy) Recognition(element string) Recognition {
	for _, e := range p.elements {
		if e.id == element {
			return e.by
		}
	}
	return ByPeriod
}

// Counts tells whether an earlier payment may be added up in the window.
func (o Open) Counts(k Prior) bool {
	return k.Element == o.Element && k.Pool == o.Pool && k.From <= o.To && o.From <= k.To
}

// Forgets tells of an earlier payment that the policy no longer has the pool of, though its window
// is still open: nothing is computed after it.
func (p *Policy) Forgets(k Prior) bool {
	return slices.ContainsFunc(p.elements, func(e element) bool { return e.forgets(p.jurisdiction, k) })
}

func (e *element) forgets(jurisdiction string, k Prior) bool {
	return k.Element == e.id && k.From <= e.on && e.on <= k.To && within(jurisdiction, k.Scope) && !e.pools[k.Pool]
}

// abandons refuses a case with a payment in a window still open, of a pool the element no longer
// has: whether the rule that applies accumulates or not, that payment would be forgotten.
func (e *element) abandons(jurisdiction string, b *Before) error {
	if b == nil {
		return nil
	}
	for _, p := range b.Prior {
		if e.forgets(jurisdiction, p) {
			return &Unsupported{Code: PolicyChangesWithinWindow, Object: e.id, Jurisdiction: p.Scope, From: e.on}
		}
	}
	return nil
}

// before adds up the earlier payments of the window. It refuses what it cannot put in order.
func (e *element) before(a *running, by price, b *Before) (sum Prior, err error) {
	element := e.id
	if b == nil {
		return sum, &Unsupported{Code: AccumulationMissing, Object: element}
	}
	if b.Account.Subject == "" || b.Account.Payer == "" {
		return sum, fmt.Errorf("pay: %s accumulates for no account", element)
	}
	type moment struct {
		on  string
		seq int
	}
	seen := map[moment]bool{}
	for _, p := range b.Prior {
		if p.Account != b.Account {
			return sum, fmt.Errorf("pay: %s: a payment of another account", element)
		}
		// By their windows and not by the day: one that was longer reaches into this one.
		overlap := p.From <= a.to && a.from <= p.To
		nested := within(p.Scope, a.scope) || within(a.scope, p.Scope)
		if p.Element != element || p.Pool != a.Pool || !overlap || !nested {
			continue
		}
		at := moment{p.On, p.Seq}
		if seen[at] {
			return sum, fmt.Errorf("pay: %s: two payments of %s are number %d", element, p.On, p.Seq)
		}
		seen[at] = true
		if p.On > e.on || p.On == e.on && p.Seq >= b.Seq {
			return sum, &Unsupported{Code: AccumulationOrder, Object: element, From: p.On}
		}
		if p.Shape != a.shape || p.Scope != a.scope || p.Place != by.place || p.Price != by.key && a.PolicyChange != Restate {
			return sum, &Unsupported{Code: PolicyChangesWithinWindow, Object: element, Jurisdiction: by.place, From: e.on}
		}
		sum.Amount, sum.Deducted, sum.Given = sum.Amount.Add(p.Amount), sum.Deducted+p.Deducted, sum.Given.Add(p.Given)
		for per, n := range p.Taken {
			if sum.Taken == nil {
				sum.Taken = map[string]int64{}
			}
			sum.Taken[per] += n
		}
		sum.Employee, sum.Employer = sum.Employee.plus(p.Employee), sum.Employer.plus(p.Employer)
	}
	return sum, nil
}

func (p Paid) plus(o Paid) Paid {
	return Paid{Withheld: p.Withheld + o.Withheld, Returned: p.Returned + o.Returned, SetAside: p.SetAside + o.SetAside}
}

// way is what becomes of what was withheld beyond the amount due: the policy's word, or a
// person's where it leaves it to one, which is good for only that amount.
func (a *running) way(element string, b *Before) (way OverWithheld, only *int64, err error) {
	c, ok := b.Chosen[element]
	switch chosen := c.Way; {
	case !ok:
		return a.OverWithheld, nil, nil
	case a.OverWithheld != ManualReview:
		return "", nil, fmt.Errorf("pay: %s: the law already says what becomes of what was withheld beyond the amount due", element)
	case chosen != Refund && chosen != CarryForward && chosen != SettleAnnually:
		return "", nil, fmt.Errorf("pay: %s: %q settles nothing", element, chosen)
	case c.From != a.from:
		return ManualReview, nil, nil
	}
	return c.Way, &c.Amount, nil
}

// settle turns what the window owes on one side into what this payment does, given what the
// earlier ones hold.
func settle(mode platform.Rounding, way OverWithheld, raw decimal.Decimal, due, held int64) (paid Paid, carried int64, review bool) {
	if due >= held {
		return Paid{Withheld: due - held}, 0, false
	}
	over := held - due
	// Allocating a total moves a unit from one person to another between payments: that is no
	// money withheld in excess, and the next payment uses it.
	if mode == platform.RoundTotal && decimal.NewFromInt(held).Sub(raw).LessThan(decimal.NewFromInt(1)) {
		return Paid{}, over, false
	}
	switch way {
	case Refund:
		return Paid{Returned: over}, 0, false
	case SettleAnnually:
		return Paid{SetAside: over}, 0, false
	case CarryForward:
		return Paid{}, over, false
	default:
		return Paid{}, over, true
	}
}

// owing is what a case owes of an element, unrounded: for the payment alone, or for its whole
// window with what the earlier payments hold.
type owing struct {
	Shares
	held Prior
	way  OverWithheld
	only *int64 // the amount a person chose the way for
}

// close turns what the window owes, once rounded, into what this payment withholds.
func (o owing) close(mode platform.Rounding, r *Result) {
	if r.Running == nil {
		return
	}
	k := &r.Running.Kept
	held, heldToo := o.held.Employee.held(), o.held.Employer.held()
	if o.only != nil && *o.only != max(held-r.Employee, 0)+max(heldToo-r.Employer, 0) {
		o.way = ManualReview
	}
	side := func(paid *Paid, raw decimal.Decimal, due, held int64) (Standing, int64) {
		var carried int64
		var review bool
		*paid, carried, review = settle(mode, o.way, raw, due, held)
		r.Running.Review = r.Running.Review || review
		return Standing{Due: due, Carried: carried}, paid.Withheld - paid.Returned
	}
	r.Running.Employee, r.Employee = side(&k.Employee, o.Employee, r.Employee, held)
	r.Running.Employer, r.Employer = side(&k.Employer, o.Employer, r.Employer, heldToo)
}
