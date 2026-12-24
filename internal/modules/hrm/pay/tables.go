package pay

import (
	"fmt"
	"slices"

	"github.com/shopspring/decimal"
)

// TableNote is something to look at in a table of rules, with the values in force on a day.
type TableNote struct {
	Kind   TableNoteKind
	Object string // the element or classification
	Rules  [2]string
	On     string
	In     string // the jurisdiction
}

type TableNoteKind string

const (
	// Unreachable: the second rule never applies, because the first holds whenever it does.
	Unreachable TableNoteKind = "unreachable"
	// NeverHolds: the first rule's own conditions exclude each other.
	NeverHolds TableNoteKind = "never_holds"
	// NeverGiven: a value of the classification no rule gives, named in the first place.
	NeverGiven TableNoteKind = "never_given"
	// Overlap: a case may meet both, so their order decides. No fault, but someone should have meant it.
	Overlap TableNoteKind = "overlap"
)

func (n TableNote) String() string {
	return fmt.Sprintf("%s %s: %s, %s", n.Object, n.Kind, n.Rules[0], n.Rules[1])
}

// Tables reads every table of rules on each date one changes and notes what its author may not
// have meant, each finding once. It is for whoever publishes a bundle. Parse never refuses one over
// it: a bundle already in force has to stay readable, whatever a later version looks for.
func (b Bundle) Tables(ext Extension) ([]TableNote, error) {
	var out []TableNote
	add := func(n TableNote) {
		if !slices.ContainsFunc(out, func(o TableNote) bool { return o.Kind == n.Kind && o.Object == n.Object && o.Rules == n.Rules }) {
			out = append(out, n)
		}
	}
	for _, at := range b.dates() {
		p, err := b.Resolve(ext, Period{Start: at.day, End: at.day, PayDate: at.day}, at.jurisdiction)
		if err != nil {
			return nil, err
		}
		for _, e := range p.elements {
			for _, n := range notes(e.rows) {
				n.Object, n.On, n.In = e.id, at.day, at.jurisdiction
				add(n)
			}
		}
		for _, c := range p.resolved.Classifications {
			for _, n := range notes(p.classes[c.ID].rows) {
				n.Object, n.On, n.In = c.ID, at.day, at.jurisdiction
				add(n)
			}
			for _, v := range c.Values {
				if v.ID != c.Otherwise && !slices.Contains(p.classes[c.ID].is, v.ID) {
					add(TableNote{Kind: NeverGiven, Object: c.ID, Rules: [2]string{v.ID}, On: at.day, In: at.jurisdiction})
				}
			}
		}
	}
	return out, nil
}

func notes(rows []row) []TableNote {
	var out []TableNote
	var met []row
	for _, r := range rows {
		if len(r.when) == 0 {
			continue
		}
		own := ranges(r.when)
		if own == nil {
			out = append(out, TableNote{Kind: NeverHolds, Rules: [2]string{r.id}})
			continue
		}
		reachable := true
		for _, before := range met {
			if own.within(ranges(before.when)) {
				out = append(out, TableNote{Kind: Unreachable, Rules: [2]string{before.id, r.id}})
				reachable = false
			}
		}
		for _, before := range met {
			if reachable && ranges(slices.Concat(before.when, r.when)) != nil {
				out = append(out, TableNote{Kind: Overlap, Rules: [2]string{before.id, r.id}})
			}
		}
		met = append(met, r)
	}
	return out
}

// space is what the conditions of a row leave of each thing they ask; one not asked is open.
type space map[string]extent

type extent struct {
	choices  []string // of a choice
	from, to *decimal.Decimal
	// Whether from and to themselves are out.
	above, below bool
}

// ranges narrows each thing asked by every condition on it; nil when nothing is left of one.
func ranges(when []test) space {
	out := space{}
	for _, w := range when {
		e, asked := out[w.id]
		if len(w.in) > 0 {
			if !asked {
				e.choices = w.in
			} else {
				e.choices = slices.DeleteFunc(slices.Clone(e.choices), func(c string) bool { return !slices.Contains(w.in, c) })
			}
			if len(e.choices) == 0 {
				return nil
			}
			out[w.id] = e
			continue
		}
		if w.op != "<" && w.op != "<=" { // =, >=, >
			if out := w.op == ">"; e.from == nil || w.value.GreaterThan(*e.from) || w.value.Equal(*e.from) && out {
				e.from, e.above = &w.value, out
			}
		}
		if w.op != ">" && w.op != ">=" { // =, <=, <
			if out := w.op == "<"; e.to == nil || w.value.LessThan(*e.to) || w.value.Equal(*e.to) && out {
				e.to, e.below = &w.value, out
			}
		}
		if e.from != nil && e.to != nil && (e.from.GreaterThan(*e.to) || e.from.Equal(*e.to) && (e.above || e.below)) {
			return nil
		}
		out[w.id] = e
	}
	return out
}

// within tells whether whatever meets s meets o: on each thing o asks, s leaves no more than o.
func (s space) within(o space) bool {
	for id, wide := range o {
		e, asked := s[id]
		if !asked {
			return false
		}
		if slices.ContainsFunc(e.choices, func(c string) bool { return !slices.Contains(wide.choices, c) }) {
			return false
		}
		if wide.from != nil && (e.from == nil || e.from.LessThan(*wide.from) || e.from.Equal(*wide.from) && wide.above && !e.above) {
			return false
		}
		if wide.to != nil && (e.to == nil || e.to.GreaterThan(*wide.to) || e.to.Equal(*wide.to) && wide.below && !e.below) {
			return false
		}
	}
	return true
}
