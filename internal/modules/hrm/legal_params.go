package hrm

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// bracketsKey is the one parameter that is a schedule, not a number.
const bracketsKey = "pit_brackets"

// parseBrackets reads the stored schedule: JSON [[upper bound or null, rate], …].
func parseBrackets(v string) ([]pay.Bracket, bool) {
	var raw [][2]*json.Number
	if err := json.Unmarshal([]byte(v), &raw); err != nil {
		return nil, false
	}
	out := make([]pay.Bracket, len(raw))
	for i, r := range raw {
		rate, ok := parseRaw(r[1])
		if !ok {
			return nil, false
		}
		out[i].Rate = rate
		if r[0] != nil {
			upper, ok := parseRaw(r[0])
			if !ok {
				return nil, false
			}
			out[i].Upper = &upper
		}
	}
	return out, pay.ValidBrackets(out) == nil
}

// parseRaw reads a number kept as text, so no float is involved.
func parseRaw[T ~string](s *T) (decimal.Decimal, bool) {
	if s == nil {
		return decimal.Decimal{}, false
	}
	d, ok := record.ParseNumber(string(*s))
	return d, ok && !d.IsNegative()
}

// legalContent reads a value in the API's shape; ok is false for one of the wrong shape.
func legalContent(key, value string) (c paramContent, ok bool) {
	if key == bracketsKey {
		b, ok := parseBrackets(value)
		return paramContent{Brackets: b}, ok
	}
	_, ok = parseRaw(&value)
	return paramContent{Value: value}, ok
}

// legalParam is a param in the API's shape: a schedule as JSON [[upper bound or null, rate], …].
func legalParam(p pay.Param) (LegalParam, error) {
	out := LegalParam{Key: vn.LegalKey(p.ID, p.Jurisdiction), EffectiveFrom: p.From, Value: p.Value}
	if p.Brackets == nil {
		return out, nil
	}
	steps := make([][2]*json.Number, len(p.Brackets))
	for i, b := range p.Brackets {
		steps[i][1] = new(json.Number(b.Rate.String()))
		if b.Upper != nil {
			steps[i][0] = new(json.Number(b.Upper.String()))
		}
	}
	raw, err := json.Marshal(steps)
	out.Value = string(raw)
	return out, err
}

// legalParams are every version in force of every param, the customer's over the bundle's, by
// key and date.
func (r policyRules) legalParams() ([]LegalParam, error) {
	out := make([]LegalParam, len(r.merged.Params))
	for i, p := range r.merged.Params {
		var err error
		if out[i], err = legalParam(p); err != nil {
			return nil, err
		}
	}
	slices.SortFunc(out, func(a, b LegalParam) int {
		return cmp.Or(cmp.Compare(a.Key, b.Key), cmp.Compare(a.EffectiveFrom, b.EffectiveFrom))
	})
	return out, nil
}

// legalParamsAt is each key's version in force at date.
func legalParamsAt(ctx context.Context, date string) (map[string]LegalParam, error) {
	r, err := readPolicy(ctx)
	if err != nil {
		return nil, err
	}
	all, err := r.legalParams()
	out := map[string]LegalParam{}
	for _, p := range all {
		if p.EffectiveFrom <= date {
			out[p.Key] = p
		}
	}
	return out, err
}

// LegalParams lists every version of every legal parameter.
func (s *Service) LegalParams(ctx context.Context) (LegalParams, error) {
	out := LegalParams{Items: []LegalParam{}, AllowedActions: []string{}}
	r, err := readPolicy(ctx)
	if err != nil {
		return out, err
	}
	if out.Items, err = r.legalParams(); err != nil {
		return out, err
	}
	sc, err := s.d.IAM.Scope(ctx, "hrm", PermLegalParamManage)
	if sc.All && platform.ProductGate(ctx, "hrm", platform.ClassWrite) == nil {
		out.AllowedActions = append(out.AllowedActions, "manage")
	}
	return out, err
}

// SaveLegalParam adds a version of a legal parameter or changes one. What is saved is the
// customer's own from then on, even where it equals the bundle's. It is a payroll source from
// its date to the next version, for every legal entity, so it is refused over any closed
// payroll period.
func (s *Service) SaveLegalParam(ctx context.Context, p LegalParam) error {
	shipped, err := vn.Bundle()
	if err != nil {
		return err
	}
	i := slices.IndexFunc(shipped.Params, func(q pay.Param) bool { return vn.LegalKey(q.ID, q.Jurisdiction) == p.Key })
	if i < 0 {
		return platform.ErrNotFound
	}
	of := shipped.Params[i]
	content, ok := legalContent(p.Key, p.Value)
	from := platform.NullDate(&p.EffectiveFrom)
	if !ok || !from.Valid {
		return ErrLegalParam
	}
	if err := s.d.IAM.RequireTenantWide(ctx, "hrm", PermLegalParamManage); err != nil {
		return err
	}
	return platform.InTx(ctx, func(ctx context.Context) error {
		rules, err := readPolicy(ctx)
		if err != nil {
			return err
		}
		all, err := rules.legalParams()
		if err != nil {
			return err
		}
		old := ""
		var to *string
		for _, r := range all {
			if r.Key == p.Key && r.EffectiveFrom == p.EffectiveFrom {
				old = r.Value
			}
			if r.Key == p.Key && r.EffectiveFrom > p.EffectiveFrom {
				to = new(dayOf(r.EffectiveFrom).AddDate(0, 0, -1).Format(time.DateOnly))
				break
			}
		}
		// The rules must still fit together with it. Ones that did not before are let through,
		// or there would be no way to mend them.
		with, err := rules.merged.With([]pay.Param{{ID: of.ID, Jurisdiction: of.Jurisdiction, From: p.EffectiveFrom, Value: content.Value, Brackets: content.Brackets}})
		if err != nil {
			return err
		}
		if with.Check(vn.Extension) != nil && rules.merged.Check(vn.Extension) == nil {
			return ErrLegalParam
		}
		entities, err := store.LegalEntities.Run(ctx)
		if err != nil {
			return err
		}
		for _, le := range entities {
			if err := checkPayrollPeriods(ctx, le, p.EffectiveFrom, to); err != nil {
				return err
			}
		}
		raw, err := json.Marshal(content)
		if err != nil {
			return err
		}
		change := store.SavePolicyChangeParams{ObjectID: of.ID, Jurisdiction: of.Jurisdiction, EffectiveFrom: from, Content: raw}
		if actor, ok := platform.ActorFrom(ctx); ok {
			change.ChangedBy = pgtype.Int8{Int64: actor, Valid: true}
		}
		if err := store.SavePolicyChange.Run(ctx, change); err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, "hrm.legal_param_changed", map[string]any{"key": p.Key, "effective_from": p.EffectiveFrom, "old": old, "new": p.Value})
	})
}

// LegalParam is one version of a legal parameter. The value is a decimal, or for
// pit_brackets JSON [[upper bound or null, rate], …].
type LegalParam struct {
	Key           string `json:"key"`
	EffectiveFrom string `json:"effective_from" format:"date"`
	Value         string `json:"value"`
}

type LegalParams struct {
	Items []LegalParam `json:"items" nullable:"false"`
	// manage.
	AllowedActions []string `json:"allowed_actions" nullable:"false"`
}
