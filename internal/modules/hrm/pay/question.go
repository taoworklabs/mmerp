package pay

import (
	"slices"
	"time"
)

// Question is what a param turns on for an employer and no data tells, such as a rate an
// authority assigns to each: someone answers it, once for each legal entity. The param holds the
// value of the usual answers; an option may be one it is not right for.
type Question struct {
	ID      string   `json:"id"`
	Param   string   `json:"param"`
	From    string   `json:"from"` // the first day it matters
	Basis   string   `json:"basis,omitempty"`
	Options []Option `json:"options"`
}

// Option is an answer, with the date that goes with it, if any.
type Option struct {
	ID string `json:"id"`
	// Revision goes up when the option comes to mean something else under the same ID: answers
	// given to an earlier one no longer stand.
	Revision int        `json:"revision,omitempty"`
	Date     AnswerDate `json:"date,omitempty"`
	// The first and last day the employer may have been formed on; empty for no bound.
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
	// Months it lasts, from the month the employer was formed in; 0 for good.
	Months int `json:"months,omitempty"`
	// UnservedFrom is the first day the param's value is not the one this answer calls for, while
	// it lasts; empty when it always is.
	UnservedFrom string `json:"unserved_from,omitempty"`
	// Usual: most employers' answer, which may be given for several at once.
	Usual bool `json:"usual,omitempty"`
}

type AnswerDate string

const (
	Formed AnswerDate = "formed" // the day the employer was formed or converted
	Until  AnswerDate = "until"  // the last day the answer holds
)

// Answer is what someone chose, as they were asked it: a later bundle may ask otherwise.
type Answer struct {
	Option   string     `json:"option"`
	Revision int        `json:"revision,omitempty"`
	Kind     AnswerDate `json:"kind,omitempty"` // what Date is
	Date     string     `json:"date,omitempty"`
	// ThereBy is a day the employer is known to have been there, in place of the day it was formed.
	ThereBy string `json:"there_by,omitempty"`
}

// Standing returns the option an answer still gives to q, nil when it has to be given again: the
// option is gone, means something else, or takes another date than the one kept. What follows
// from the option, how long it lasts and from when it is not served, is q's to say.
func (q Question) Standing(a Answer) *Option {
	o := q.Option(a.Option)
	if o == nil || o.Revision != a.Revision || o.Date != a.Kind {
		return nil
	}
	if a.ThereBy != "" && !o.Proven(a.ThereBy) || a.ThereBy == "" && !o.Allows(a.Date) {
		return nil
	}
	return o
}

// fact is what an answer is to the rules: which option was chosen. Until someone answers, the usual
// one counts on trial, or the first where none is.
func (q Question) fact() Fact {
	f := Fact{ID: q.ID, Kind: ChoiceFact, Owner: OfLegalEntity}
	for _, o := range q.Options {
		f.Options = append(f.Options, Choice{ID: o.ID})
		if o.Usual && f.Trial == "" {
			f.Trial = o.ID
		}
	}
	if f.Trial == "" && len(q.Options) > 0 {
		f.Trial = q.Options[0].ID
	}
	return f
}

// Says is what an answer that stands tells the rules of a period, by fact.
func (q Question) Says(a Answer, at Period) (choices map[string]string, numbers map[string]int) {
	choices, numbers = map[string]string{q.ID: a.Option, caseHolds: "throughout"}, map[string]int{}
	switch {
	case a.Kind == Until && a.Date < at.Start:
		choices[caseHolds] = "over"
	case a.Kind == Until && a.Date < at.End:
		choices[caseHolds] = "partly"
	case a.Kind == Formed && a.Date != "":
		formed, start := day(a.Date), day(at.Start)
		if n := (start.Year()-formed.Year())*12 + int(start.Month()) - int(formed.Month()); n >= 0 {
			numbers[sinceFormed] = n
		}
	}
	return choices, numbers
}

func day(s string) time.Time {
	t, _ := time.Parse(time.DateOnly, s)
	return t
}

// Proven tells whether an employer there on day needs no date to give the option: the day it was
// formed cannot be later, so only a last day is met by it.
func (o Option) Proven(day string) bool {
	return o.Usual && o.Date == Formed && o.From == "" && isDate(day) && (o.To == "" || day <= o.To)
}

// Option returns the option of an ID, nil without one.
func (q Question) Option(id string) *Option {
	i := slices.IndexFunc(q.Options, func(o Option) bool { return o.ID == id })
	if i < 0 {
		return nil
	}
	return &q.Options[i]
}

// Allows tells whether date goes with the option.
func (o Option) Allows(date string) bool {
	if o.Date == "" {
		return date == ""
	}
	return isDate(date) && (o.From == "" || date >= o.From) && (o.To == "" || date <= o.To)
}

// Lasts is the last day the option holds with its date, empty for good.
func (o Option) Lasts(date string) string {
	switch {
	case o.Date == Until:
		return date
	case o.Months > 0:
		t, _ := time.Parse(time.DateOnly, date)
		return time.Date(t.Year(), t.Month()+time.Month(o.Months), 0, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
	}
	return ""
}

// Serves tells whether the param's value is right all through at for an employer who gave this
// option with date.
func (o Option) Serves(date string, at Period) bool {
	last := o.Lasts(date)
	return o.UnservedFrom == "" || at.End < o.UnservedFrom || last != "" && at.Start > last
}

func isDate(s string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil
}

func (q Question) check(params map[string]ParamKind, p *problems) {
	if _, ok := params[q.Param]; !ok {
		p.add(q.ID, "is about unknown param %q", q.Param)
	}
	if len(q.Options) < 2 {
		p.add(q.ID, "needs a choice of options")
	}
	ids := map[string]bool{}
	for i, o := range q.Options {
		if o.ID == "" || ids[o.ID] {
			p.add(q.ID, "option %d needs an ID of its own", i+1)
		}
		ids[o.ID] = true
		if o.Date != "" && o.Date != Formed && o.Date != Until {
			p.add(q.ID, "option %s: unknown date %q", o.ID, o.Date)
		}
		for _, d := range []string{o.From, o.To, o.UnservedFrom} {
			if d != "" && !isDate(d) {
				p.add(q.ID, "option %s: %q is not a date", o.ID, d)
			}
		}
		if o.Date != Formed && (o.From != "" || o.To != "" || o.Months != 0) {
			p.add(q.ID, "option %s: only a day of forming has bounds and months", o.ID)
		}
		if o.Revision < 0 {
			p.add(q.ID, "option %s: revision %d", o.ID, o.Revision)
		}
		if o.Months < 0 || o.From != "" && o.To != "" && o.From > o.To {
			p.add(q.ID, "option %s: its bounds or months fall", o.ID)
		}
		if o.Usual && o.UnservedFrom != "" {
			p.add(q.ID, "option %s: a usual answer is one the param is right for", o.ID)
		}
	}
}
