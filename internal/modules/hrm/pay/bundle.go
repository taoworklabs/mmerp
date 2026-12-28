// Package pay computes contributions and taxes from policy data. It knows no country and
// reads no database, clock or setting: what the law says comes in a Bundle, what a person
// earned in a Case, and the same two always give the same amounts.
package pay

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	"github.com/shopspring/decimal"
)

// Format is the shape of a bundle this package reads.
const Format = 1

// Bundle is one country's payroll rules as data. It is read strictly: a field this package
// does not know is an error, never a rule left out in silence.
type Bundle struct {
	Format       int                   `json:"format"`
	Publisher    string                `json:"publisher"`
	Country      string                `json:"country"` // ISO 3166-1, lower case: the prefix of every ID
	Revision     string                `json:"revision"`
	Capabilities map[Capability]Extent `json:"capabilities"`
	// Tags name the amounts a base may include; the caller gives each case an amount per tag.
	Tags   []string `json:"tags"`
	Params []Param  `json:"params"`
	// Facts are what rules may ask beside those every country shares.
	Facts           []Fact           `json:"facts,omitempty"`
	Classifications []Classification `json:"classifications,omitempty"`
	Elements        []Element        `json:"elements"`
	// Questions someone answers for each legal entity before its payrolls count.
	Questions []Question `json:"questions,omitempty"`
}

// Param is one version of a value the law sets. Value and Brackets exclude each other.
type Param struct {
	ID           string    `json:"id"`
	Kind         ParamKind `json:"kind"`
	Jurisdiction string    `json:"jurisdiction,omitempty"` // empty: the whole country
	From         string    `json:"from"`
	Value        string    `json:"value,omitempty"` // a plain decimal, kept as text so no float is involved
	Brackets     []Bracket `json:"brackets,omitempty"`
	Basis        string    `json:"basis,omitempty"` // the legal document
	Use          Use       `json:"use,omitempty"`
}

// Use is what reads a param; empty is the computation of a period.
type Use string

// Annual: read when a whole year is settled, as of its last day. No period resolves it, so a
// new one neither changes nor holds up a payroll.
const Annual Use = "annual"

type ParamKind string

const (
	Amount   ParamKind = "amount"
	Rate     ParamKind = "rate" // a fraction, 0 to 1
	Number   ParamKind = "number"
	Brackets ParamKind = "brackets"
)

// Element is one version of a contribution or a tax. Who asks who it applies to and picks the
// calculation; Base says what it is computed on; the method only computes.
type Element struct {
	ID           string            `json:"id"`
	Names        map[string]string `json:"names"` // by language
	Class        Class             `json:"class"`
	Jurisdiction string            `json:"jurisdiction,omitempty"`
	From         string            `json:"from"`
	// Recognition is the date the element goes by: which version of it and of its params applies.
	Recognition Recognition `json:"recognition,omitempty"`
	// Due is which payments the element is owed on; empty goes by its class.
	Due  Due  `json:"due,omitempty"`
	Base Base `json:"base"`
	// Read from the top: the first rule whose conditions all hold applies. The last has none.
	Who []Rule `json:"who"`
}

// Due is which payments of a period an element is owed on. A tax is owed on every one, and a
// contribution once for the period, on its own payroll, unless its country says otherwise.
type Due string

// EveryPayment: a payment apart from the period's payroll owes the contribution too.
const EveryPayment Due = "every_payment"

// dueApart tells whether a payment apart from the period's payroll owes the element.
func (e Element) dueApart() bool { return e.Class != Contribution || e.Due == EveryPayment }

// Recognition is one of the dates of a period; empty is ByPeriod.
type Recognition string

const (
	// ByPeriod: what is in force over the whole period worked.
	ByPeriod Recognition = "period_end"
	// ByPayDate: what is in force on the day the pay is handed over.
	ByPayDate Recognition = "pay_date"
)

// Class orders the computation: taxes come after contributions and may deduct them.
type Class string

const (
	Contribution Class = "contribution"
	Tax          Class = "tax"
)

// Base is everything an element is computed on, never below zero.
type Base struct {
	Include []string `json:"include"` // tags
	// Deduct takes off the employee's shares of these contributions; "contributions" is all of them.
	Deduct     []string    `json:"deduct,omitempty"`
	Allowances []Allowance `json:"allowances,omitempty"`
	Floor      *Limit      `json:"floor,omitempty"` // lifts a base above zero, never an empty one
	Cap        *Limit      `json:"cap,omitempty"`
}

// AllContributions in Base.Deduct is every contribution of the policy. As the amount a tax's
// condition asks, it is what the employee pays of them with this payment.
const AllContributions = "contributions"

// Allowance is an amount taken off the base once per unit of a fact, each rounded on its own.
type Allowance struct {
	Amount Operand `json:"amount"`
	Per    string  `json:"per"`
}

// Limit is an amount, or a number of times one.
type Limit struct {
	Of    Operand `json:"of"`
	Times Operand `json:"times,omitempty"`
}

// Operand is a plain decimal, or "$" and the ID of a param.
type Operand string

type Rule struct {
	ID string `json:"id"`
	// Names say why the rule applies, by language; one that asks a classification may leave it to
	// the name of its value.
	Names    map[string]string `json:"names,omitempty"`
	When     []Condition       `json:"when,omitempty"`
	Coverage Coverage          `json:"coverage"`
	// By is who covers in the employer's place, only when covered elsewhere.
	By *Choice `json:"by,omitempty"`
	// Method and its arguments, only when covered, like all that follows but Unsettled.
	Method string          `json:"method,omitempty"`
	Args   json.RawMessage `json:"args,omitempty"`
	// Per gives other arguments to some values of a classification, such as a rate that turns on
	// what the employer is. It says how much, never whether: that is for the conditions.
	Per *Per `json:"per,omitempty"`
	// Base takes the place of the element's own, whole, for whom the rule covers.
	Base *Base `json:"base,omitempty"`
	// Accumulate computes over a window of time instead of this payment alone.
	Accumulate *Accumulation `json:"accumulate,omitempty"`
	// Unsettled is what the law leaves open about the rule, by language: its amounts are a trial and
	// do not count until it is settled.
	Unsettled map[string]string `json:"unsettled,omitempty"`
}

// Per is the arguments in place of a rule's own, by value of a classification; a value left out
// keeps the rule's.
type Per struct {
	Class string                     `json:"class"`
	Args  map[string]json.RawMessage `json:"args"`
}

// Condition asks one thing of the case: a fact, a classification or an amount, by its tag. A
// number is compared with Value; a choice is one of In.
type Condition struct {
	Fact   string   `json:"fact,omitempty"`
	Class  string   `json:"class,omitempty"`
	Amount string   `json:"amount,omitempty"` // or AllContributions
	Op     string   `json:"op,omitempty"`     // <, <=, =, >=, >
	Value  Operand  `json:"value,omitempty"`
	In     []string `json:"in,omitempty"`
}

// Coverage says why an element is or is not paid: "covered elsewhere" and "not covered" may
// both be zero and still owe the employee different things.
type Coverage string

const (
	Covered          Coverage = "covered"
	CoveredElsewhere Coverage = "covered_elsewhere"
	NotCovered       Coverage = "not_covered"
	Suspended        Coverage = "suspended"
)

// Capability is a part of payroll a bundle may serve.
type Capability string

const (
	PayrollCalculation     Capability = "payroll_calculation"
	Taxation               Capability = "taxation"
	StatutoryContributions Capability = "statutory_contributions"
	AnnualReconciliation   Capability = "annual_reconciliation"
	StatutoryReporting     Capability = "statutory_reporting"
	Leave                  Capability = "leave"
	TerminationBenefits    Capability = "termination_benefits"
	ElectronicFiling       Capability = "electronic_filing"
)

// Capabilities lists every capability; a bundle declares each of them.
var Capabilities = []Capability{PayrollCalculation, Taxation, StatutoryContributions, AnnualReconciliation,
	StatutoryReporting, Leave, TerminationBenefits, ElectronicFiling}

// Extent is how far a capability goes; a partial one says what is missing.
type Extent struct {
	Support Support `json:"support"`
	Missing string  `json:"missing,omitempty"`
}

type Support string

const (
	SupportFull    Support = "supported"
	SupportPartial Support = "partial"
	SupportNone    Support = "unsupported"
)

// Extension is what a country adds in code to what its bundle says. The zero Extension is
// a country with a bundle only.
type Extension struct {
	Methods map[string]Method
	// Provides are the capabilities its code serves; a bundle cannot claim them by itself.
	Provides []Capability
}

// Parse reads a bundle and checks it.
func Parse(raw []byte, ext Extension) (Bundle, error) {
	var b Bundle
	if err := strict(raw, &b); err != nil {
		return b, err
	}
	return b, b.check(ext)
}

// strict decodes one JSON value, refusing unknown fields and anything after it.
func strict(raw []byte, into any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(into); err != nil {
		return err
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return errors.New("pay: data after the end")
	}
	return nil
}

// Bracket is a step of a progressive schedule: Rate up to Upper (nil: no limit).
type Bracket struct {
	Upper *decimal.Decimal
	Rate  decimal.Decimal
}

type bracketText struct {
	Upper *string `json:"upper,omitempty"`
	Rate  string  `json:"rate"`
}

// UnmarshalJSON reads both numbers as text, like every number of a bundle.
func (b *Bracket) UnmarshalJSON(raw []byte) error {
	var t bracketText
	if err := strict(raw, &t); err != nil {
		return err
	}
	rate, err := plain(t.Rate)
	if err != nil {
		return err
	}
	*b = Bracket{Rate: rate}
	if t.Upper != nil {
		upper, err := plain(*t.Upper)
		if err != nil {
			return err
		}
		b.Upper = &upper
	}
	return nil
}

// MarshalJSON writes both numbers as text, as they are read.
func (b Bracket) MarshalJSON() ([]byte, error) {
	t := bracketText{Rate: b.Rate.String()}
	if b.Upper != nil {
		t.Upper = new(b.Upper.String())
	}
	return json.Marshal(t)
}
