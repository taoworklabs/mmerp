package hrm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// policyRules are the bundle this version ships with the customer's values laid over it.
type policyRules struct {
	shipped, merged pay.Bundle
	changes         []store.PolicyChangesRow
}

// paramContent is what a policy change holds: one of the two.
type paramContent struct {
	Value    string        `json:"value,omitempty"`
	Brackets []pay.Bracket `json:"brackets,omitempty"`
}

func readPolicy(ctx context.Context) (policyRules, error) {
	var r policyRules
	var err error
	if r.shipped, err = vn.Bundle(); err != nil {
		return r, err
	}
	if r.changes, err = store.PolicyChanges.Run(ctx); err != nil {
		return r, err
	}
	params := make([]pay.Param, len(r.changes))
	for i, c := range r.changes {
		var v paramContent
		if err := json.Unmarshal(c.Content, &v); err != nil {
			return r, err
		}
		params[i] = pay.Param{ID: c.ObjectID, Jurisdiction: c.Jurisdiction, From: *platform.DatePtr(c.EffectiveFrom), Value: v.Value, Brackets: v.Brackets}
	}
	if r.merged, err = r.shipped.With(params); err != nil {
		return r, err
	}
	r.merged.Elements = startingBy(r.merged.Elements, params)
	return r, nil
}

// startingBy lets the first version of each element begin with the customer's earliest value:
// one who entered values for months before the bundle's computes those by the same rules.
func startingBy(elements []pay.Element, params []pay.Param) []pay.Element {
	out := slices.Clone(elements)
	for _, p := range params {
		for i, e := range out {
			first := !slices.ContainsFunc(out, func(o pay.Element) bool { return o.ID == e.ID && o.From < e.From })
			if first && p.From < e.From {
				out[i].From = p.From
			}
		}
	}
	return out
}

// resolve is the policy of a period in a minimum wage region (1-4).
func (r policyRules) resolve(start, end, region string) (*pay.Policy, error) {
	p, err := r.merged.Resolve(vn.Extension, start, end, vn.Region(region))
	var u *pay.Unsupported
	if !errors.As(err, &u) {
		return p, err
	}
	jurisdiction := u.Jurisdiction
	if u.Code == pay.ParamMissing && slices.ContainsFunc(r.shipped.Params, func(p pay.Param) bool { return p.ID == u.Object && p.Jurisdiction != "" }) {
		jurisdiction = vn.Region(region)
	}
	key := vn.LegalKey(u.Object, jurisdiction)
	switch u.Code {
	case pay.ParamMissing:
		return nil, &platform.Error{Status: http.StatusUnprocessableEntity, Code: errLegalParamMissing, Params: map[string]any{"key": key, "date": end}}
	case pay.PolicyChangesWithinPeriod:
		return nil, &platform.Error{Status: http.StatusUnprocessableEntity, Code: errPolicyChangesWithinPeriod, Params: map[string]any{"key": key, "date": u.From}}
	}
	return nil, err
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

func (r policyRules) snapshot(b payrollBasis) (policySnapshot, error) {
	digest, err := pay.Digest(r.shipped)
	if err != nil {
		return policySnapshot{}, err
	}
	out := policySnapshot{Schema: policySchema, EngineVersion: b.Engine, ResolvedDigest: b.Policy, Resolved: b.policy.Resolved(), Overrides: []policyOverride{},
		Bundle:   bundleRef{Publisher: r.shipped.Publisher, Country: r.shipped.Country, Revision: r.shipped.Revision, Digest: digest},
		Rounding: string(b.Rounding), Calendar: b.Calendar}
	for _, p := range out.Resolved.Params {
		for _, c := range r.changes {
			if c.ObjectID != p.ID || c.Jurisdiction != p.Jurisdiction || *platform.DatePtr(c.EffectiveFrom) != p.From {
				continue
			}
			o := policyOverride{ID: p.ID, Jurisdiction: p.Jurisdiction, From: p.From, Origin: c.Origin, Change: c.ID}
			if c.ChangedBy.Valid {
				o.By = &c.ChangedBy.Int64
			}
			if i := slices.IndexFunc(r.shipped.Params, func(q pay.Param) bool { return q.ID == p.ID && q.Jurisdiction == p.Jurisdiction && q.From == p.From }); i >= 0 {
				o.Bundle = &paramContent{Value: r.shipped.Params[i].Value, Brackets: r.shipped.Params[i].Brackets}
			}
			out.Overrides = append(out.Overrides, o)
		}
	}
	return out, nil
}

// installBundle keeps the bundle a payroll is computed with, once: a later version of the app
// ships another, and the two must be comparable.
func installBundle(ctx context.Context, b pay.Bundle, digest string) error {
	raw, err := json.Marshal(b)
	if err != nil {
		return err
	}
	return store.InstallPolicyBundle.Run(ctx, store.InstallPolicyBundleParams{Publisher: b.Publisher, Country: b.Country, Revision: b.Revision, Digest: digest, Content: raw})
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
