package hrm

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

const (
	returnKind = "return"
	pending    = "pending"
)

// Policy is the policy in force, what waits for a decision and what the actor may do.
func (s *Service) Policy(ctx context.Context) (Policy, error) {
	out := Policy{Values: []PolicyValue{}, Waiting: []PolicyChange{}, AllowedActions: []string{}}
	if err := s.requirePolicyView(ctx); err != nil {
		return out, err
	}
	r, err := s.readPolicy(ctx)
	if err != nil {
		return out, err
	}
	out.Publisher, out.Revision = r.bundle.Publisher, r.bundle.Revision
	for _, p := range r.merged.Params {
		out.Values = append(out.Values, r.value(p))
	}
	slices.SortFunc(out.Values, func(a, b PolicyValue) int {
		return cmp.Or(cmp.Compare(a.Key, b.Key), cmp.Compare(a.EffectiveFrom, b.EffectiveFrom))
	})
	may, err := s.policyRights(ctx)
	if err != nil {
		return out, err
	}
	if may.edit {
		out.AllowedActions = append(out.AllowedActions, "propose")
	}
	if may.approve {
		out.AllowedActions = append(out.AllowedActions, "approve")
	}
	rows, err := store.PolicyChangeLog.Run(ctx, store.PolicyChangeLogParams{Statuses: []string{pending}})
	if err != nil {
		return out, err
	}
	for _, c := range rows {
		change, err := r.change(c, may)
		if err != nil {
			return out, err
		}
		out.Waiting = append(out.Waiting, change)
	}
	if r.update != nil {
		loc, err := s.locale(ctx)
		if err != nil {
			return out, err
		}
		out.Update, err = r.updateView(ctx, loc)
		if err != nil {
			return out, err
		}
	}
	return out, nil
}

// PolicyHistory is every change ever decided to one value, newest first.
func (s *Service) PolicyHistory(ctx context.Context, key string) ([]PolicyChange, error) {
	if err := s.requirePolicyView(ctx); err != nil {
		return nil, err
	}
	r, err := s.readPolicy(ctx)
	if err != nil {
		return nil, err
	}
	p := r.find(key)
	if p == nil {
		return nil, platform.ErrNotFound
	}
	rows, err := store.PolicyChangeLog.Run(ctx, store.PolicyChangeLogParams{Statuses: []string{"approved", "rejected", "replaced"},
		ObjectID: pgtype.Text{String: p.ID, Valid: true}, Jurisdiction: p.Jurisdiction})
	out := make([]PolicyChange, len(rows))
	for i, c := range rows {
		if out[i], err = r.change(c, policyRights{}); err != nil {
			return nil, err
		}
		out[i].Current = nil // what was in force then is the entry before it
	}
	return out, err
}

// requirePolicyView: who proposes or decides, at any org unit, may read the policy; the
// changes name people and quote their reasons.
func (s *Service) requirePolicyView(ctx context.Context) error {
	for _, perm := range []string{PermPolicyEdit, PermPolicyApprove} {
		sc, err := s.d.IAM.Scope(ctx, "hrm", perm)
		if err != nil || sc.All || len(sc.Units) > 0 {
			return err
		}
	}
	return platform.ErrForbidden
}

type policyRights struct {
	actor         int64
	edit, approve bool
}

func (s *Service) policyRights(ctx context.Context) (policyRights, error) {
	r := policyRights{}
	r.actor, _ = platform.ActorFrom(ctx)
	if platform.ProductGate(ctx, "hrm", platform.ClassWrite) != nil {
		return r, nil
	}
	edit, err := s.d.IAM.Scope(ctx, "hrm", PermPolicyEdit)
	if err != nil {
		return r, err
	}
	approve, err := s.d.IAM.Scope(ctx, "hrm", PermPolicyApprove)
	r.edit, r.approve = edit.All, approve.All
	return r, err
}

func viewOf(c paramContent) PolicyContent {
	if c.Brackets == nil {
		return PolicyContent{Value: &c.Value}
	}
	out := PolicyContent{Brackets: make([]PolicyBracket, len(c.Brackets))}
	for i, b := range c.Brackets {
		out.Brackets[i].Rate = b.Rate.String()
		if b.Upper != nil {
			out.Brackets[i].Upper = new(b.Upper.String())
		}
	}
	return out
}

func (r policyRules) value(p pay.Param) PolicyValue {
	v := PolicyValue{Key: vn.LegalKey(p.ID, p.Jurisdiction), Kind: string(p.Kind), EffectiveFrom: p.From, Content: viewOf(contentOf(p)), Source: "bundle"}
	if p.Basis != "" {
		v.Basis = &p.Basis
	}
	for _, c := range r.own {
		if c.ObjectID != p.ID || c.Jurisdiction != p.Jurisdiction || *platform.DatePtr(c.EffectiveFrom) != p.From {
			continue
		}
		v.Source, v.Basis = "own", platform.TextPtr(c.Document)
		if c.Origin == "legacy_unknown" {
			v.Source = c.Origin
		}
		for _, q := range versions(r.bundle, p.ID, p.Jurisdiction) {
			if q.From == p.From {
				v.Bundle = new(viewOf(contentOf(q)))
			}
		}
	}
	return v
}

func (r policyRules) change(c store.PolicyChangeLogRow, may policyRights) (PolicyChange, error) {
	key, from := vn.LegalKey(c.ObjectID, c.Jurisdiction), *platform.DatePtr(c.EffectiveFrom)
	out := PolicyChange{ID: c.ID, Key: key, EffectiveFrom: from, Kind: platform.TextPtr(c.Kind), Status: c.Status, Document: platform.TextPtr(c.Document),
		PromulgatedOn: platform.DatePtr(c.PromulgatedOn), Note: platform.TextPtr(c.Note), CreatedBy: platform.TextPtr(c.CreatedByName), CreatedAt: *platform.Instant(c.CreatedAt),
		DecidedBy: platform.TextPtr(c.DecidedByName), DecidedAt: platform.Instant(c.DecidedAt), DecisionNote: platform.TextPtr(c.DecisionNote),
		DeferredUntil: platform.DatePtr(c.DeferredUntil), DeferReason: platform.TextPtr(c.DeferReason), AllowedActions: []string{}}
	if c.Content != nil {
		var v paramContent
		if err := json.Unmarshal(c.Content, &v); err != nil {
			return out, err
		}
		out.Content = new(viewOf(v))
	}
	if now := r.valueAt(key, from); now != nil {
		out.Current = new(viewOf(contentOf(*now)))
	}
	if c.Status != pending {
		return out, nil
	}
	own := c.CreatedBy.Valid && c.CreatedBy.Int64 == may.actor
	if may.approve && !own {
		out.AllowedActions = append(out.AllowedActions, "approve", "reject", "defer")
	}
	if own && may.edit {
		out.AllowedActions = append(out.AllowedActions, "withdraw")
	}
	return out, nil
}

// readContent reads a proposed value in the shape of p, of the right kind and size.
func readContent(p pay.Param, in PolicyContent) (paramContent, error) {
	raw, err := json.Marshal(struct {
		Value    *string         `json:"value,omitempty"`
		Brackets []PolicyBracket `json:"brackets,omitempty"`
	}{in.Value, in.Brackets})
	if err != nil {
		return paramContent{}, err
	}
	var c paramContent
	if err := json.Unmarshal(raw, &c); err != nil || (p.Kind == pay.Brackets) != (c.Value == "") || (p.Kind == pay.Brackets) != (len(c.Brackets) > 0) {
		return c, ErrPolicyValue
	}
	return c, nil
}

// ProposePolicyChange records a change for a second person to decide; nothing takes effect.
func (s *Service) ProposePolicyChange(ctx context.Context, in NewPolicyChange) (int64, error) {
	if err := s.d.IAM.RequireTenantWide(ctx, "hrm", PermPolicyEdit); err != nil {
		return 0, err
	}
	from := platform.NullDate(&in.EffectiveFrom)
	in.Document, in.Note = strings.TrimSpace(in.Document), strings.TrimSpace(in.Note)
	if in.Kind == "statutory_update" && (in.Document == "" || in.PromulgatedOn == nil) || in.Kind == "bundle_correction" && (in.Document == "" || in.Note == "") {
		return 0, ErrPolicyBasis
	}
	var id int64
	err := platform.InTx(ctx, func(ctx context.Context) error {
		r, err := s.readPolicy(ctx)
		if err != nil {
			return err
		}
		p := r.find(in.Key)
		if p == nil {
			return platform.ErrNotFound
		}
		var raw []byte
		if in.Kind == returnKind {
			if !slices.ContainsFunc(r.own, func(c store.PolicyChangesRow) bool {
				return c.ObjectID == p.ID && c.Jurisdiction == p.Jurisdiction && c.EffectiveFrom.Time.Equal(from.Time)
			}) {
				return ErrPolicyNothingOwn
			}
		} else {
			c, err := readContent(*p, in.Content)
			if err != nil {
				return err
			}
			if raw, err = json.Marshal(c); err != nil {
				return err
			}
		}
		if err := r.fits(ctx, *p, from, raw); err != nil {
			return err
		}
		if err := keepBundle(ctx, r); err != nil {
			return err
		}
		actor, _ := platform.ActorFrom(ctx)
		id, err = store.ProposePolicyChange.Run(ctx, store.ProposePolicyChangeParams{ObjectID: p.ID, Jurisdiction: p.Jurisdiction, EffectiveFrom: from, Content: raw,
			Kind: pgtype.Text{String: in.Kind, Valid: true}, Document: platform.NullText(platform.Optional(in.Document)), PromulgatedOn: platform.NullDate(in.PromulgatedOn), Note: platform.NullText(platform.Optional(in.Note)),
			CreatedBy: pgtype.Int8{Int64: actor, Valid: true}})
		if err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, "hrm.policy_change_proposed", map[string]any{"id": id, "key": in.Key, "effective_from": in.EffectiveFrom, "kind": in.Kind})
	})
	return id, err
}

// fits refuses a change that leaves the rules contradicting themselves, or reaches a closed
// payroll period. Rules that did not fit before are let through, or nothing could mend them.
func (r policyRules) fits(ctx context.Context, p pay.Param, from pgtype.Date, content []byte) error {
	after, err := r.with(p.ID, p.Jurisdiction, from, content)
	if err != nil {
		return err
	}
	if after.merged.Check(vn.Extension) != nil && r.merged.Check(vn.Extension) == nil {
		return ErrPolicyValue
	}
	day := *platform.DatePtr(from)
	var to *string
	for _, v := range versions(r.merged, p.ID, p.Jurisdiction) {
		if v.From > day {
			to = new(dayOf(v.From).AddDate(0, 0, -1).Format(time.DateOnly))
			break
		}
	}
	entities, err := store.LegalEntities.Run(ctx)
	if err != nil {
		return err
	}
	byPeriod, byPayDate := after.merged.ReadBy(p.ID)
	for _, le := range entities {
		if byPeriod {
			if err := checkPayrollPeriods(ctx, le, day, to); err != nil {
				return err
			}
		}
		if byPayDate {
			if err := checkPaidPeriods(ctx, le, day, to); err != nil {
				return err
			}
		}
	}
	return nil
}

// WithdrawPolicyChange takes back one's own proposal while no one has decided it.
func (s *Service) WithdrawPolicyChange(ctx context.Context, id int64) error {
	if err := s.d.IAM.RequireTenantWide(ctx, "hrm", PermPolicyEdit); err != nil {
		return err
	}
	return platform.InTx(ctx, func(ctx context.Context) error {
		c, err := lockPending(ctx, id)
		if err != nil {
			return err
		}
		if actor, _ := platform.ActorFrom(ctx); c.CreatedBy.Int64 != actor {
			return platform.ErrForbidden
		}
		if err := store.DeletePolicyChange.Run(ctx, id); err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, "hrm.policy_change_withdrawn", changeAudit(c, nil))
	})
}

func lockPending(ctx context.Context, id int64) (store.LockPolicyChangeRow, error) {
	c, err := store.LockPolicyChange.Run(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, platform.ErrNotFound
	}
	if err == nil && c.Status != pending {
		err = ErrPolicyDecided
	}
	return c, err
}

func changeAudit(c store.LockPolicyChangeRow, more map[string]any) map[string]any {
	out := map[string]any{"id": c.ID, "key": vn.LegalKey(c.ObjectID, c.Jurisdiction), "effective_from": *platform.DatePtr(c.EffectiveFrom), "kind": c.Kind.String, "proposed_by": c.CreatedBy.Int64}
	for k, v := range more {
		out[k] = v
	}
	return out
}

// DecidePolicyChange approves, rejects or defers a change someone else proposed. An approved
// one is in force from its own date: the period a payroll is for picks it, no job does.
func (s *Service) DecidePolicyChange(ctx context.Context, id int64, in PolicyDecision) error {
	if err := s.d.IAM.RequireTenantWide(ctx, "hrm", PermPolicyApprove); err != nil {
		return err
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if in.Decision != "approve" && in.Reason == "" {
		return ErrPolicyReason
	}
	return platform.InTx(ctx, func(ctx context.Context) error {
		c, err := lockPending(ctx, id)
		if err != nil {
			return err
		}
		actor, _ := platform.ActorFrom(ctx)
		if c.CreatedBy.Int64 == actor {
			return ErrPolicyOwnChange
		}
		by := pgtype.Int8{Int64: actor, Valid: true}
		switch in.Decision {
		case "defer":
			until, err := s.deferral(ctx, in.Until)
			if err != nil {
				return err
			}
			if err := store.DeferPolicyChange.Run(ctx, store.DeferPolicyChangeParams{ID: id, DeferredUntil: until, DeferReason: platform.NullText(platform.Optional(in.Reason))}); err != nil {
				return err
			}
			return s.d.Audit.Record(ctx, "hrm.policy_change_deferred", changeAudit(c, map[string]any{"until": in.Until, "reason": in.Reason}))
		case "reject":
			if err := store.DecidePolicyChange.Run(ctx, store.DecidePolicyChangeParams{ID: id, Status: "rejected", DecidedBy: by, DecisionNote: platform.NullText(platform.Optional(in.Reason))}); err != nil {
				return err
			}
			return s.d.Audit.Record(ctx, "hrm.policy_change_rejected", changeAudit(c, map[string]any{"reason": in.Reason}))
		}
		// Two changes approved at once must fit together too: the second sees the first.
		if err := store.LockPolicyReviews.Run(ctx); err != nil {
			return err
		}
		r, err := s.readPolicy(ctx)
		if err != nil {
			return err
		}
		key := vn.LegalKey(c.ObjectID, c.Jurisdiction)
		p := r.find(key)
		if p == nil {
			return platform.ErrNotFound
		}
		// The rules and the closed periods may have moved since it was proposed.
		if err := r.fits(ctx, *p, c.EffectiveFrom, c.Content); err != nil {
			return err
		}
		var old any
		if v := r.valueAt(key, *platform.DatePtr(c.EffectiveFrom)); v != nil {
			old = viewOf(contentOf(*v))
		}
		if err := store.ReplacePolicyChange.Run(ctx, store.ReplacePolicyChangeParams{ObjectID: c.ObjectID, Jurisdiction: c.Jurisdiction, EffectiveFrom: c.EffectiveFrom}); err != nil {
			return err
		}
		if err := store.DecidePolicyChange.Run(ctx, store.DecidePolicyChangeParams{ID: id, Status: "approved", DecidedBy: by, DecisionNote: platform.NullText(platform.Optional(in.Reason))}); err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, "hrm.policy_change_approved", changeAudit(c, map[string]any{"old": old, "new": json.RawMessage(cmp.Or(string(c.Content), "null"))}))
	})
}

// deferral reads the last day of a deferral, which is after today.
func (s *Service) deferral(ctx context.Context, until *string) (pgtype.Date, error) {
	day := platform.NullDate(until)
	today, err := s.d.Setting.Today(ctx)
	if err == nil && (!day.Valid || !day.Time.After(today.Time)) {
		err = ErrPolicyDeferral
	}
	return day, err
}

// DecidePolicyUpdate puts the bundle of this version of the app in force, or defers it.
func (s *Service) DecidePolicyUpdate(ctx context.Context, in PolicyUpdateDecision) error {
	if err := s.d.IAM.RequireTenantWide(ctx, "hrm", PermPolicyApprove); err != nil {
		return err
	}
	in.Reason = strings.TrimSpace(in.Reason)
	return platform.InTx(ctx, func(ctx context.Context) error {
		if err := store.LockPolicyReviews.Run(ctx); err != nil {
			return err
		}
		r, err := s.readPolicy(ctx)
		if err != nil {
			return err
		}
		if r.update == nil || r.updateDigest != in.Digest {
			return ErrPolicyDecided
		}
		actor, _ := platform.ActorFrom(ctx)
		review := store.ReviewPolicyBundleParams{Decision: "approved", Reason: platform.NullText(platform.Optional(in.Reason)), DecidedBy: pgtype.Int8{Int64: actor, Valid: true}}
		action := "hrm.policy_update_approved"
		if in.Decision == "defer" {
			if in.Reason == "" {
				return ErrPolicyReason
			}
			review.Decision, action = "deferred", "hrm.policy_update_deferred"
			if review.Until, err = s.deferral(ctx, in.Until); err != nil {
				return err
			}
		} else {
			_, conflicts, err := r.compare("")
			if err != nil {
				return err
			}
			if len(conflicts) > 0 {
				return &platform.Error{Status: http.StatusConflict, Code: "policy_update_conflicts", Params: map[string]any{"count": len(conflicts)}}
			}
			after, err := r.over(*r.update, r.updateDigest)
			if err != nil {
				return err
			}
			if err := after.merged.Check(vn.Extension); err != nil {
				return err
			}
			// No payroll closes on the old rules while the new ones come in.
			entities, err := store.LegalEntities.Run(ctx)
			if err != nil {
				return err
			}
			for _, le := range entities {
				if err := sharePayrollLock(ctx, le); err != nil {
					return err
				}
			}
		}
		if review.BundleID, err = installBundle(ctx, *r.update, r.updateDigest); err != nil {
			return err
		}
		if err := store.ReviewPolicyBundle.Run(ctx, review); err != nil {
			return err
		}
		return s.d.Audit.Record(ctx, action, map[string]any{"revision": r.update.Revision, "digest": r.updateDigest, "from": r.bundle.Revision, "until": in.Until, "reason": in.Reason})
	})
}

func (r policyRules) updateView(ctx context.Context, locale string) (*PolicyUpdate, error) {
	out := &PolicyUpdate{Digest: r.updateDigest, Revision: r.update.Revision}
	var err error
	if out.Changes, out.Conflicts, err = r.compare(locale); err != nil {
		return nil, err
	}
	d, err := store.PolicyDeferral.Run(ctx, r.updateDigest)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	out.DeferredUntil, out.DeferReason = platform.DatePtr(d.Until), platform.TextPtr(d.Reason)
	return out, err
}

// compare lists what the waiting bundle changes, and which of it touches a value of the
// company's own. Such a value stays when the bundle did not move under it or now says the
// same; any other is a conflict, and so is a new version after it, which would end it.
func (r policyRules) compare(locale string) (changes, conflicts []PolicyDiff, err error) {
	changes, conflicts = []PolicyDiff{}, []PolicyDiff{}
	type at struct{ id, jurisdiction, from string }
	index := func(b pay.Bundle) map[at]pay.Param {
		out := map[at]pay.Param{}
		for _, p := range b.Params {
			out[at{p.ID, p.Jurisdiction, p.From}] = p
		}
		return out
	}
	was, now := index(r.bundle), index(*r.update)
	for _, p := range slices.Concat(r.bundle.Params, r.update.Params) {
		k := at{p.ID, p.Jurisdiction, p.From}
		before, had := was[k]
		after, has := now[k]
		d := PolicyDiff{Key: vn.LegalKey(p.ID, p.Jurisdiction), EffectiveFrom: p.From}
		if had && has && contentOf(before).equal(contentOf(after)) || slices.ContainsFunc(changes, func(c PolicyDiff) bool { return c.Key == d.Key && c.EffectiveFrom == d.EffectiveFrom }) {
			continue
		}
		if had {
			d.Old = new(viewOf(contentOf(before)))
		}
		if has {
			d.New = new(viewOf(contentOf(after)))
		}
		changes = append(changes, d)
		// The version in force on that date, when it is the company's.
		v := r.valueAt(d.Key, p.From)
		if v == nil || !slices.ContainsFunc(r.own, func(c store.PolicyChangesRow) bool {
			return c.ObjectID == v.ID && c.Jurisdiction == v.Jurisdiction && *platform.DatePtr(c.EffectiveFrom) == v.From
		}) {
			continue
		}
		if v.From == p.From && (!has || !contentOf(*v).equal(contentOf(after))) || v.From < p.From && !had {
			conflicts = append(conflicts, d)
		}
	}
	// A value set from a day in between replaced what the bundle had in force on that day.
	inForce := func(b pay.Bundle, c store.PolicyChangesRow, from string) *pay.Param {
		var out *pay.Param
		for _, p := range versions(b, c.ObjectID, c.Jurisdiction) {
			if p.From <= from {
				out = &p
			}
		}
		return out
	}
	for _, c := range r.own {
		d := PolicyDiff{Key: vn.LegalKey(c.ObjectID, c.Jurisdiction), EffectiveFrom: *platform.DatePtr(c.EffectiveFrom)}
		before, after, own := inForce(r.bundle, c, d.EffectiveFrom), inForce(*r.update, c, d.EffectiveFrom), r.valueAt(d.Key, d.EffectiveFrom)
		if before == nil || own == nil || after != nil && (contentOf(*before).equal(contentOf(*after)) || contentOf(*own).equal(contentOf(*after))) ||
			slices.ContainsFunc(conflicts, func(x PolicyDiff) bool { return x.Key == d.Key && x.EffectiveFrom == d.EffectiveFrom }) {
			continue
		}
		d.Old = new(viewOf(contentOf(*before)))
		if after != nil {
			d.New = new(viewOf(contentOf(*after)))
		}
		conflicts = append(conflicts, d)
	}
	rules := func(id, from string, names map[string]string, old, new any) error {
		a, err := pay.Digest(old)
		if err != nil {
			return err
		}
		b, err := pay.Digest(new)
		if err != nil || a == b || slices.ContainsFunc(changes, func(c PolicyDiff) bool { return c.Key == id && c.EffectiveFrom == from }) {
			return err
		}
		name := cmp.Or(nameIn(names, locale), id)
		changes = append(changes, PolicyDiff{Key: id, Name: &name, EffectiveFrom: from})
		return nil
	}
	for _, e := range slices.Concat(r.update.Elements, r.bundle.Elements) {
		same := func(o pay.Element) bool { return o.ID == e.ID && o.Jurisdiction == e.Jurisdiction && o.From == e.From }
		if err := rules(e.ID, e.From, e.Names, picked(r.bundle.Elements, same, rulesOnly), picked(r.update.Elements, same, rulesOnly)); err != nil {
			return nil, nil, err
		}
	}
	for _, c := range slices.Concat(r.update.Classifications, r.bundle.Classifications) {
		same := func(o pay.Classification) bool {
			return o.ID == c.ID && o.Jurisdiction == c.Jurisdiction && o.From == c.From
		}
		if err := rules(c.ID, c.From, c.Names, picked(r.bundle.Classifications, same, classOnly), picked(r.update.Classifications, same, classOnly)); err != nil {
			return nil, nil, err
		}
	}
	for _, f := range slices.Concat(r.update.Facts, r.bundle.Facts) {
		same := func(o pay.Fact) bool { return o.ID == f.ID }
		// A fact has no date of its own: it counts from the first rule that asks it.
		first := cmp.Or(r.update.AskedFrom(f.ID), r.bundle.AskedFrom(f.ID))
		if err := rules(f.ID, first, f.Names, picked(r.bundle.Facts, same, factOnly), picked(r.update.Facts, same, factOnly)); err != nil {
			return nil, nil, err
		}
		if i := slices.IndexFunc(changes, func(c PolicyDiff) bool { return c.Key == f.ID }); i >= 0 {
			changes[i].Fact = true
		}
	}
	for _, q := range r.update.Questions {
		if !slices.ContainsFunc(r.bundle.Questions, func(o pay.Question) bool { return reflect.DeepEqual(o, q) }) {
			changes = append(changes, PolicyDiff{Key: vn.LegalKey(q.ID, ""), Question: true, EffectiveFrom: q.From})
		}
	}
	return changes, conflicts, nil
}

// picked is what matters of the one object same finds, nil without one.
func picked[T any](all []T, same func(T) bool, matters func(T) T) *T {
	i := slices.IndexFunc(all, same)
	if i < 0 {
		return nil
	}
	return new(matters(all[i]))
}

// rulesOnly is an element without what touches neither an amount nor whether it counts.
func rulesOnly(e pay.Element) pay.Element {
	e.Names, e.Who = nil, slices.Clone(e.Who)
	for i := range e.Who {
		e.Who[i].Names, e.Who[i].Unsettled = nil, openOnly(e.Who[i].Unsettled)
		if by := e.Who[i].By; by != nil {
			e.Who[i].By = &pay.Choice{ID: by.ID}
		}
	}
	return e
}

// classOnly and factOnly are the same of what elements ask.
func classOnly(c pay.Classification) pay.Classification {
	c.Names, c.Values, c.Rules = nil, unnamed(c.Values), slices.Clone(c.Rules)
	for i := range c.Rules {
		c.Rules[i].Unsettled = openOnly(c.Rules[i].Unsettled)
	}
	return c
}

func factOnly(f pay.Fact) pay.Fact {
	f.Names, f.Options = nil, unnamed(f.Options)
	return f
}

func unnamed(all []pay.Choice) []pay.Choice {
	out := slices.Clone(all)
	for i := range out {
		out[i].Names = nil
	}
	return out
}

// openOnly keeps that a rule is left open, not how the reason is worded.
func openOnly(unsettled map[string]string) map[string]string {
	if unsettled == nil {
		return nil
	}
	return map[string]string{"": "open"}
}

// effect is a fingerprint of what a policy computes, whatever its values are called, cite or
// started on, and whichever date picked them.
func effect(p *pay.Policy) (string, error) {
	r := p.Resolved()
	r.Params, r.Elements = slices.Clone(r.Params), slices.Clone(r.Elements)
	slices.SortFunc(r.Params, func(a, b pay.Param) int { return cmp.Or(cmp.Compare(a.ID, b.ID), cmp.Compare(a.From, b.From)) })
	for i := range r.Params {
		r.Params[i].Basis, r.Params[i].From = "", ""
	}
	// Two versions of one param, by the period and by the pay date, may hold the same value.
	r.Params = slices.CompactFunc(r.Params, func(a, b pay.Param) bool {
		return a.ID == b.ID && a.Jurisdiction == b.Jurisdiction && contentOf(a).equal(contentOf(b))
	})
	for i := range r.Elements {
		r.Elements[i] = rulesOnly(r.Elements[i])
		r.Elements[i].From, r.Elements[i].Recognition = "", ""
		r.Elements[i].Due = "" // those not due are not in it
	}
	r.Classifications, r.Facts = slices.Clone(r.Classifications), slices.Clone(r.Facts)
	for i := range r.Classifications {
		r.Classifications[i] = classOnly(r.Classifications[i])
		r.Classifications[i].From, r.Classifications[i].Recognition = "", ""
	}
	for i := range r.Facts {
		r.Facts[i] = factOnly(r.Facts[i])
	}
	return pay.Digest(r)
}

// asked is what the rules ask about a legal entity in a period, whatever they cite. It decides
// whether a payroll may be sent, so a bundle that asks otherwise moves the payroll too. A separate
// payroll is asked only what the elements it owes turn on.
func (r policyRules) asked(at pay.Period, region string) ([]pay.Question, error) {
	questions := r.bundle.Questions
	if at.Apart {
		p, err := r.resolve(at, region)
		if err != nil {
			_, err := problemOf(err)
			return nil, err
		}
		questions = p.Questions()
	}
	var out []pay.Question
	for _, q := range questions {
		if q.From <= at.End {
			q.Basis = ""
			out = append(out, q)
		}
	}
	return out, nil
}

// waitingUpdates are the statutory changes no one has decided or deferred that would change
// what this payroll is computed with. One that would leave the period without a clear rule
// counts too.
func (s *Service) waitingUpdates(ctx context.Context, p store.GetPayrollRow) ([]WaitingUpdate, error) {
	out := []WaitingUpdate{}
	b, err := s.readBasis(ctx, p)
	if err != nil {
		return nil, err
	}
	now, err := effect(b.policy)
	if err != nil {
		return nil, err
	}
	moves := func(r policyRules, err error) (bool, error) {
		if err != nil {
			return false, err
		}
		after, err := r.resolve(b.period(), b.region)
		if err != nil {
			if _, ok := errors.AsType[*platform.Error](err); ok {
				return true, nil
			}
			return false, err
		}
		then, err := effect(after)
		return then != now, err
	}
	today, err := s.d.Setting.Today(ctx)
	if err != nil {
		return nil, err
	}
	deferred := func(until pgtype.Date) bool { return until.Valid && !until.Time.Before(today.Time) }
	rows, err := store.PolicyChangeLog.Run(ctx, store.PolicyChangeLogParams{Statuses: []string{pending}})
	if err != nil {
		return nil, err
	}
	for _, c := range rows {
		if deferred(c.DeferredUntil) {
			continue
		}
		moved, err := moves(b.rules.with(c.ObjectID, c.Jurisdiction, c.EffectiveFrom, c.Content))
		if err != nil {
			return nil, err
		}
		if moved {
			out = append(out, WaitingUpdate{Key: new(vn.LegalKey(c.ObjectID, c.Jurisdiction)), EffectiveFrom: platform.DatePtr(c.EffectiveFrom)})
		}
	}
	if b.rules.update == nil {
		return out, nil
	}
	d, err := store.PolicyDeferral.Run(ctx, b.rules.updateDigest)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if deferred(d.Until) {
		return out, nil
	}
	next, err := b.rules.over(*b.rules.update, b.rules.updateDigest)
	moved, err := moves(next, err)
	if err != nil {
		return nil, err
	}
	if !moved {
		had, err := b.rules.asked(b.period(), b.region)
		if err != nil {
			return nil, err
		}
		has, err := next.asked(b.period(), b.region)
		if err != nil {
			return nil, err
		}
		moved = !reflect.DeepEqual(had, has)
	}
	if moved {
		out = append(out, WaitingUpdate{Revision: &b.rules.update.Revision})
	}
	return out, nil
}
