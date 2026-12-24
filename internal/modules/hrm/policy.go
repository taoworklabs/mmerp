package hrm

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// shippedBundle is the bundle of this version of the app, with its digest.
func shippedBundle() (pay.Bundle, string, error) {
	b, err := vn.Bundle()
	if err != nil {
		return b, "", err
	}
	digest, err := shippedDigest()
	return b, digest, err
}

var shippedDigest = sync.OnceValues(func() (string, error) {
	b, err := vn.Bundle()
	if err != nil {
		return "", err
	}
	return pay.Digest(b)
})

// policyRules are the bundle in force with the customer's approved values laid over it.
type policyRules struct {
	bundle, merged pay.Bundle
	digest         string // of bundle
	own            []store.PolicyChangesRow
	// update is the bundle this version of the app brings, while it is not the one in force.
	update       *pay.Bundle
	updateDigest string
}

// paramContent is what a policy change holds: one of the two.
type paramContent struct {
	Value    string        `json:"value,omitempty"`
	Brackets []pay.Bracket `json:"brackets,omitempty"`
}

func (c paramContent) equal(p paramContent) bool {
	return c.Value == p.Value && slices.EqualFunc(c.Brackets, p.Brackets, func(a, b pay.Bracket) bool {
		return a.Rate.Equal(b.Rate) && (a.Upper == nil) == (b.Upper == nil) && (a.Upper == nil || a.Upper.Equal(*b.Upper))
	})
}

func contentOf(p pay.Param) paramContent { return paramContent{Value: p.Value, Brackets: p.Brackets} }

// readPolicy reads the rules in force: the bundle approved last, or before any was the one
// this version ships.
func (s *Service) readPolicy(ctx context.Context) (policyRules, error) {
	var r policyRules
	shipped, digest, err := s.shipped()
	if err != nil {
		return r, err
	}
	r.bundle, r.digest = shipped, digest
	if r.own, err = store.PolicyChanges.Run(ctx); err != nil {
		return r, err
	}
	row, err := store.PolicyInForce.Run(ctx)
	before := len(r.own) > 0
	if errors.Is(err, pgx.ErrNoRows) && !before {
		var failed error
		if before, failed = store.AnyPostedPayroll.Run(ctx); failed != nil {
			return r, failed
		}
	}
	switch {
	case errors.Is(err, pgx.ErrNoRows) && before:
		// Payrolls or values from before there were bundles: they go on with the rules they had.
		if r.bundle, err = vn.Seeded(); err != nil {
			return r, err
		}
		if r.digest, err = pay.Digest(r.bundle); err != nil {
			return r, err
		}
		r.update, r.updateDigest = &shipped, digest
	case errors.Is(err, pgx.ErrNoRows):
	case err != nil:
		return r, err
	case row.Digest != digest:
		r.update, r.updateDigest = &shipped, digest
		if r.bundle, err = pay.Parse(row.Content, vn.Extension); err != nil {
			return r, err
		}
		r.digest = row.Digest
	}
	r.merged, err = layered(r.bundle, r.own)
	return r, err
}

// layered lays the customer's values over a bundle.
func layered(b pay.Bundle, own []store.PolicyChangesRow) (pay.Bundle, error) {
	params := make([]pay.Param, len(own))
	for i, c := range own {
		var v paramContent
		if err := json.Unmarshal(c.Content, &v); err != nil {
			return b, err
		}
		params[i] = pay.Param{ID: c.ObjectID, Jurisdiction: c.Jurisdiction, From: *platform.DatePtr(c.EffectiveFrom), Value: v.Value, Brackets: v.Brackets}
	}
	merged, err := b.With(params)
	if err != nil {
		return b, err
	}
	return startingBy(merged, params), nil
}

// over is the rules with another bundle in force under the same values.
func (r policyRules) over(b pay.Bundle, digest string) (policyRules, error) {
	r.bundle, r.digest, r.update, r.updateDigest = b, digest, nil, ""
	var err error
	r.merged, err = layered(b, r.own)
	return r, err
}

// with is the rules after a change: content is the customer's value from that date, nil goes
// back to the bundle's.
func (r policyRules) with(id, jurisdiction string, from pgtype.Date, content []byte) (policyRules, error) {
	r.own = slices.DeleteFunc(slices.Clone(r.own), func(c store.PolicyChangesRow) bool {
		return c.ObjectID == id && c.Jurisdiction == jurisdiction && c.EffectiveFrom.Time.Equal(from.Time)
	})
	if content != nil {
		r.own = append(r.own, store.PolicyChangesRow{ObjectID: id, Jurisdiction: jurisdiction, EffectiveFrom: from, Content: content})
	}
	var err error
	r.merged, err = layered(r.bundle, r.own)
	return r, err
}

// find is the param of a key, nil without one; versions of it differ only in date and value.
func (r policyRules) find(key string) *pay.Param {
	i := slices.IndexFunc(r.bundle.Params, func(p pay.Param) bool { return vn.LegalKey(p.ID, p.Jurisdiction) == key })
	if i < 0 {
		return nil
	}
	return &r.bundle.Params[i]
}

// versions are every version of a param in b, by date.
func versions(b pay.Bundle, id, jurisdiction string) []pay.Param {
	var out []pay.Param
	for _, p := range b.Params {
		if p.ID == id && p.Jurisdiction == jurisdiction {
			out = append(out, p)
		}
	}
	slices.SortFunc(out, func(a, b pay.Param) int { return cmp.Compare(a.From, b.From) })
	return out
}

// valueAt is a param's version in force on a date, by key; nil without one.
func (r policyRules) valueAt(key, date string) *pay.Param {
	p := r.find(key)
	if p == nil {
		return nil
	}
	var out *pay.Param
	for _, v := range versions(r.merged, p.ID, p.Jurisdiction) {
		if v.From <= date {
			out = &v
		}
	}
	return out
}

// startingBy lets the rules a bundle starts with begin with the customer's earliest value: one who
// entered values for months before the bundle's computes those by the same rules. A rule that came
// into the law later keeps its day.
func startingBy(b pay.Bundle, params []pay.Param) pay.Bundle {
	if len(params) == 0 || len(b.Elements) == 0 {
		return b
	}
	byFrom := func(a, b pay.Param) int { return cmp.Compare(a.From, b.From) }
	first := slices.MinFunc(b.Elements, func(a, b pay.Element) int { return cmp.Compare(a.From, b.From) }).From
	from := min(first, slices.MinFunc(params, byFrom).From)
	b.Elements, b.Classifications = slices.Clone(b.Elements), slices.Clone(b.Classifications)
	for i := range b.Elements {
		if b.Elements[i].From == first {
			b.Elements[i].From = from
		}
	}
	for i := range b.Classifications {
		if b.Classifications[i].From == first {
			b.Classifications[i].From = from
		}
	}
	return b
}

// resolve is the policy of a period in a minimum wage region (1-4).
func (r policyRules) resolve(at pay.Period, region string) (*pay.Policy, error) {
	p, err := r.merged.Resolve(vn.Extension, at, vn.Region(region))
	var u *pay.Unsupported
	if !errors.As(err, &u) {
		return p, err
	}
	jurisdiction := u.Jurisdiction
	if u.Code == pay.ParamMissing && slices.ContainsFunc(r.bundle.Params, func(p pay.Param) bool { return p.ID == u.Object && p.Jurisdiction != "" }) {
		jurisdiction = vn.Region(region)
	}
	key := vn.LegalKey(u.Object, jurisdiction)
	switch u.Code {
	case pay.ParamMissing:
		day := at.End
		if byPeriod, _ := r.merged.ReadBy(u.Object); !byPeriod {
			day = at.PayDate
		}
		return nil, legalParamMissing(key, day)
	case pay.PolicyChangesWithinPeriod:
		return nil, &platform.Error{Status: http.StatusUnprocessableEntity, Code: errPolicyChangesWithinPeriod, Params: map[string]any{"key": key, "date": u.From}}
	}
	return nil, err
}

func legalParamMissing(key, date string) error {
	return &platform.Error{Status: http.StatusUnprocessableEntity, Code: errLegalParamMissing, Params: map[string]any{"key": key, "date": date}}
}

const (
	errLegalParamMissing = "legal_param_missing"
	// A value changes between the first and the last day of a period: which one the whole
	// period takes is the law's to say, so none is picked.
	errPolicyChangesWithinPeriod = "policy_changes_within_period"
)

// policySchema is the shape of policySnapshot; every earlier one stays readable.
const policySchema = 1

// policySnapshot is what a payroll keeps of the rules it was computed with: enough to explain
// it with no other table, whatever the bundle or the customer's values say by then.
type policySnapshot struct {
	Schema         int              `json:"schema"`
	EngineVersion  int              `json:"engine_version"`
	Bundle         bundleRef        `json:"bundle"`
	ResolvedDigest string           `json:"resolved_digest"`
	Resolved       pay.Resolved     `json:"resolved"`
	Overrides      []policyOverride `json:"overrides"`
	Rounding       string           `json:"rounding"`
	Calendar       calendar         `json:"calendar"`
}

type bundleRef struct {
	Publisher string `json:"publisher"`
	Country   string `json:"country"`
	Revision  string `json:"revision"`
	Digest    string `json:"digest"`
}

// policyOverride is a resolved value that is the customer's; every other one is the bundle's.
type policyOverride struct {
	ID           string `json:"id"`
	Jurisdiction string `json:"jurisdiction,omitempty"`
	From         string `json:"from"`
	Origin       string `json:"origin"`
	Change       int64  `json:"change"`
	By           *int64 `json:"by"`
	// What the bundle says for the same date; null when it has no version then.
	Bundle *paramContent `json:"bundle"`
}

func (r policyRules) snapshot(b payrollBasis) policySnapshot {
	out := policySnapshot{Schema: policySchema, EngineVersion: b.Engine, ResolvedDigest: b.Policy, Resolved: b.policy.Resolved(), Overrides: []policyOverride{},
		Bundle:   bundleRef{Publisher: r.bundle.Publisher, Country: r.bundle.Country, Revision: r.bundle.Revision, Digest: r.digest},
		Rounding: string(b.Rounding), Calendar: b.Calendar}
	for _, p := range out.Resolved.Params {
		for _, c := range r.own {
			if c.ObjectID != p.ID || c.Jurisdiction != p.Jurisdiction || *platform.DatePtr(c.EffectiveFrom) != p.From {
				continue
			}
			o := policyOverride{ID: p.ID, Jurisdiction: p.Jurisdiction, From: p.From, Origin: c.Origin, Change: c.ID}
			if c.CreatedBy.Valid {
				o.By = &c.CreatedBy.Int64
			}
			if i := slices.IndexFunc(r.bundle.Params, func(q pay.Param) bool { return q.ID == p.ID && q.Jurisdiction == p.Jurisdiction && q.From == p.From }); i >= 0 {
				o.Bundle = new(contentOf(r.bundle.Params[i]))
			}
			out.Overrides = append(out.Overrides, o)
		}
	}
	return out
}

// installBundle keeps a bundle, once, and returns its id.
func installBundle(ctx context.Context, b pay.Bundle, digest string) (int64, error) {
	raw, err := json.Marshal(b)
	if err != nil {
		return 0, err
	}
	return store.InstallPolicyBundle.Run(ctx, store.InstallPolicyBundleParams{Publisher: b.Publisher, Country: b.Country, Revision: b.Revision, Digest: digest, Content: raw})
}

// keepBundle records the bundle in force the first time it matters: a payroll is computed or a
// value changed. From then on a bundle of a later version of the app waits for a decision.
func keepBundle(ctx context.Context, r policyRules) error {
	some := func() (bool, error) {
		_, err := store.PolicyInForce.Run(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return err == nil, err
	}
	if ok, err := some(); err != nil || ok {
		return err
	}
	if err := store.LockPolicyReviews.Run(ctx); err != nil {
		return err
	}
	if ok, err := some(); err != nil || ok {
		return err
	}
	id, err := installBundle(ctx, r.bundle, r.digest)
	if err != nil {
		return err
	}
	return store.ReviewPolicyBundle.Run(ctx, store.ReviewPolicyBundleParams{BundleID: id, Decision: "approved"})
}

// elementNames are the names of a payroll's elements by language, as when it was computed;
// one computed before snapshots takes today's.
func elementNames(snapshot []byte) (map[string]map[string]string, error) {
	var kept policySnapshot
	if snapshot != nil {
		if err := json.Unmarshal(snapshot, &kept); err != nil {
			return nil, err
		}
	}
	elements := kept.Resolved.Elements
	if elements == nil {
		b, err := vn.Bundle()
		if err != nil {
			return nil, err
		}
		elements = b.Elements
	}
	out := make(map[string]map[string]string, len(elements))
	for _, e := range elements {
		out[e.ID] = e.Names
	}
	return out, nil
}
