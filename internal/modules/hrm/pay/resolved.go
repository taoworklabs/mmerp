package pay

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
)

// EngineVersion goes up when the same input may give another result, which a test catches. A
// payroll keeps the version that computed it: with the same one it can be computed again to
// the same amounts, with another it can still be explained, not repeated.
// Before it goes up, keep the engine it replaces or the steps of every line: they are worked out again to be
// shown.
//
//	1  the first engine
const EngineVersion = 1

// Resolved is what a policy was made of, in the bundle's order: one version of each element,
// and of each param, or two when it differs between the period and the pay date and is read by both.
type Resolved struct {
	Jurisdiction string    `json:"jurisdiction"`
	Params       []Param   `json:"params"`
	Elements     []Element `json:"elements"`
	// What is in force of what the elements ask, and only that: a fact no rule turns on yet moves
	// no payroll.
	Facts           []Fact           `json:"facts,omitempty"`
	Classifications []Classification `json:"classifications,omitempty"`
}

// asks tells whether a rule in force turns on a fact.
func (r Resolved) asks(fact string) bool {
	in := func(when []Condition) bool {
		return slices.ContainsFunc(when, func(c Condition) bool { return c.Fact == fact })
	}
	return slices.ContainsFunc(r.Classifications, func(c Classification) bool {
		return slices.ContainsFunc(c.Rules, func(r ClassRule) bool { return in(r.When) })
	}) || slices.ContainsFunc(r.Elements, func(e Element) bool {
		per := func(b Base) bool {
			return slices.ContainsFunc(b.Allowances, func(a Allowance) bool { return a.Per == fact })
		}
		return per(e.Base) || slices.ContainsFunc(e.Who, func(r Rule) bool { return in(r.When) || r.Base != nil && per(*r.Base) })
	})
}

// AsksAmount tells whether a rule in force turns on an amount, by its tag, or is computed on it.
func (p *Policy) AsksAmount(tag string) bool {
	in := func(when []Condition) bool {
		return slices.ContainsFunc(when, func(c Condition) bool { return c.Amount == tag })
	}
	return slices.ContainsFunc(p.resolved.Classifications, func(c Classification) bool {
		return slices.ContainsFunc(c.Rules, func(r ClassRule) bool { return in(r.When) })
	}) || slices.ContainsFunc(p.resolved.Elements, func(e Element) bool {
		return slices.Contains(e.Base.Include, tag) || slices.ContainsFunc(e.Who, func(r Rule) bool {
			return in(r.When) || r.Base != nil && slices.Contains(r.Base.Include, tag)
		})
	})
}

// Adds tells whether an element adds payments up in a pool: what it kept of one then says whether
// that one belonged to it.
func (r Resolved) Adds(element, pool string) bool {
	return slices.ContainsFunc(r.Elements, func(e Element) bool {
		return e.ID == element && slices.ContainsFunc(e.Who, func(w Rule) bool { return w.Accumulate != nil && w.Accumulate.Pool == pool })
	})
}

// Owner is whose a fact is, by ID; one no bundle declares is what a legal entity answered.
func (r Resolved) Owner(fact string) FactOwner {
	for _, f := range slices.Concat(common, r.Facts) {
		if f.ID == fact && f.Owner != "" {
			return f.Owner
		}
	}
	return OfLegalEntity
}

// Question tells that a fact is what a legal entity answered.
func (r Resolved) Question(fact string) bool {
	return r.asks(fact) && !slices.ContainsFunc(slices.Concat(common, r.Facts), func(f Fact) bool { return f.ID == fact })
}

// AskedFrom is the first day a rule of the bundle turns on a fact, empty when none does.
func (b Bundle) AskedFrom(fact string) string {
	out := ""
	ask := func(r Resolved, from string) {
		if r.asks(fact) && (out == "" || from < out) {
			out = from
		}
	}
	for _, e := range b.Elements {
		ask(Resolved{Elements: []Element{e}}, e.From)
	}
	for _, c := range b.Classifications {
		ask(Resolved{Classifications: []Classification{c}}, c.From)
	}
	return out
}

// Asks tells whether a rule in force turns on a fact.
func (p *Policy) Asks(fact string) bool { return p.resolved.asks(fact) }

// AsksBy tells whether a rule in force turns on what a fact is on one of the dates of a period.
func (p *Policy) AsksBy(fact string, by Recognition) bool {
	other := func(r Recognition) bool { return (r == ByPayDate) != (by == ByPayDate) }
	r := p.resolved
	r.Elements = slices.DeleteFunc(slices.Clone(r.Elements), func(e Element) bool { return other(e.Recognition) })
	r.Classifications = slices.DeleteFunc(slices.Clone(r.Classifications), func(c Classification) bool { return other(c.Recognition) })
	return r.asks(fact)
}

// Questions are those a rule in force turns on the answer to.
func (p *Policy) Questions() []Question { return p.questions }

// Fact returns a fact a rule in force turns on.
func (p *Policy) Fact(id string) (Fact, bool) { return p.facts[id], p.Asks(id) }

// Resolved returns what the policy was made of.
func (p *Policy) Resolved() Resolved { return p.resolved }

// Digest is a fingerprint of v's content as JSON: neither the order of keys nor spacing
// counts, so it survives a trip through a jsonb column.
func Digest(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var plain any
	if err := d.Decode(&plain); err != nil {
		return "", err
	}
	// Maps are written with their keys sorted.
	if raw, err = json.Marshal(plain); err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// With lays a customer's params over the bundle's: one of the same object, jurisdiction and
// date takes its place, any other is a version of its own. The bundle itself does not change.
func (b Bundle) With(changes []Param) (Bundle, error) {
	params := slices.Clone(b.Params)
	for _, c := range changes {
		i := slices.IndexFunc(b.Params, func(p Param) bool { return p.ID == c.ID })
		if i < 0 {
			return b, fmt.Errorf("pay: %s is no param of the bundle", c.ID)
		}
		c.Kind, c.Use = b.Params[i].Kind, b.Params[i].Use
		j := slices.IndexFunc(params, func(p Param) bool {
			return p.ID == c.ID && p.Jurisdiction == c.Jurisdiction && p.From == c.From
		})
		if j < 0 {
			params = append(params, c)
			continue
		}
		params[j] = c
	}
	b.Params = params
	return b, nil
}

// Check refuses a bundle that is incomplete or contradicts itself on any date it covers.
func (b Bundle) Check(ext Extension) error { return b.check(ext) }
