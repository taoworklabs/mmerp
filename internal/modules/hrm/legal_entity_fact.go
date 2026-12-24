package hrm

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

var (
	// A question about the legal entity has no answer yet; params: key.
	ErrLegalEntityUnconfirmed = &platform.Error{Status: http.StatusConflict, Code: "legal_entity_unconfirmed"}
	// Its answer calls for a value the policy does not hold; params: key, option.
	ErrLegalEntityUnserved = &platform.Error{Status: http.StatusConflict, Code: "legal_entity_unserved"}
	// It was answered, and the policy has come to ask otherwise; params: key, option.
	ErrLegalEntityOutdated = &platform.Error{Status: http.StatusConflict, Code: "legal_entity_outdated"}
	// Answered by someone else since it was read, or already, when several are answered at once;
	// params: names.
	ErrLegalEntityAnswered = &platform.Error{Status: http.StatusConflict, Code: "legal_entity_answered"}
	// Nothing shows the legal entities were there early enough for the answer: each needs its own
	// date; params: names.
	ErrLegalEntityHistory = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "legal_entity_history_unknown"}
)

// openQuestions are those the policy in force asks about a payroll's legal entity in its period
// and that no answer settles: not answered, or answered with what the policy has no value for.
func (s *Service) openQuestions(ctx context.Context, p store.GetPayrollRow) ([]OpenQuestion, error) {
	out := []OpenQuestion{}
	r, err := s.readPolicy(ctx)
	if err != nil {
		return nil, err
	}
	at := pay.Period{Start: *platform.DatePtr(p.PeriodStart), End: *platform.DatePtr(p.PeriodEnd), PayDate: *platform.DatePtr(p.PayDate)}
	for _, q := range r.bundle.Questions {
		if at.End < q.From {
			continue
		}
		open := OpenQuestion{Key: vn.LegalKey(q.ID, ""), Status: "unconfirmed"}
		a, o, err := answerOn(ctx, p.LegalEntityID, q, at.Start)
		if err != nil {
			return nil, err
		}
		if a == nil {
			out = append(out, open)
			continue
		}
		if o != nil && o.Serves(a.Date, at) {
			continue
		}
		open.Status, open.Option = "unserved", &a.Option
		if o == nil {
			open.Status = "outdated"
		}
		out = append(out, open)
	}
	return out, nil
}

// requireAnswers refuses a payroll while a question about its legal entity is open.
func (s *Service) requireAnswers(ctx context.Context, p store.GetPayrollRow) error {
	open, err := s.openQuestions(ctx, p)
	if err != nil || len(open) == 0 {
		return err
	}
	e, params := ErrLegalEntityUnconfirmed, map[string]any{"key": open[0].Key}
	if open[0].Option != nil {
		e, params["option"] = ErrLegalEntityUnserved, *open[0].Option
	}
	if open[0].Status == "outdated" {
		e = ErrLegalEntityOutdated
	}
	return &platform.Error{Status: e.Status, Code: e.Code, Params: params}
}

// questions are those of the newest bundle, so they can be answered before it is in force.
func (r policyRules) questions() []pay.Question {
	if r.update != nil {
		return r.update.Questions
	}
	return r.bundle.Questions
}

// openFrom is the first day an answer to q may hold from: a closed payroll keeps the one it had.
func openFrom(q pay.Question, lastClosed pgtype.Date) string {
	if !lastClosed.Valid {
		return q.From
	}
	return max(q.From, lastClosed.Time.AddDate(0, 0, 1).Format(time.DateOnly))
}

// known tells that a legal entity's closed payrolls show an option right without its date.
func known(o pay.Option, firstClosed pgtype.Date) bool {
	return firstClosed.Valid && o.Proven(firstClosed.Time.Format(time.DateOnly))
}

// LegalEntityQuestions lists what the policy asks about each legal entity where the actor may
// read the policy, and what was answered.
func (s *Service) LegalEntityQuestions(ctx context.Context) (LegalEntityQuestions, error) {
	out := LegalEntityQuestions{Questions: []LegalEntityQuestion{}, Months: []LegalEntityMonths{}, AllowedActions: []string{}}
	if err := s.requirePolicyView(ctx); err != nil {
		return out, err
	}
	edit, err := s.d.IAM.Scope(ctx, "hrm", PermPolicyEdit)
	if err != nil {
		return out, err
	}
	approve, err := s.d.IAM.Scope(ctx, "hrm", PermPolicyApprove)
	if err != nil {
		return out, err
	}
	r, err := s.readPolicy(ctx)
	if err != nil {
		return out, err
	}
	entities, err := store.PolicyEntities.Run(ctx)
	if err != nil {
		return out, err
	}
	for _, q := range r.questions() {
		view := LegalEntityQuestion{Key: vn.LegalKey(q.ID, ""), Param: vn.LegalKey(q.Param, ""), From: q.From, Basis: q.Basis,
			Options: []QuestionOption{}, LegalEntities: []LegalEntityAnswers{}}
		for _, o := range q.Options {
			view.Options = append(view.Options, QuestionOption{ID: o.ID, Date: string(o.Date), From: platform.Optional(o.From), To: platform.Optional(o.To),
				Months: o.Months, UnservedFrom: platform.Optional(o.UnservedFrom), Usual: o.Usual})
		}
		rows, err := store.LegalEntityFacts.Run(ctx, view.Key)
		if err != nil {
			return out, err
		}
		for _, le := range entities {
			if !edit.Has(le.ID) && !approve.Has(le.ID) {
				continue
			}
			e := LegalEntityAnswers{ID: le.ID, Name: le.Name, OpenFrom: openFrom(q, le.LastClosed), Answers: []LegalEntityAnswer{},
				Known: slices.ContainsFunc(q.Options, func(o pay.Option) bool { return known(o, le.FirstClosed) })}
			for _, f := range rows {
				if f.LegalEntityID != le.ID {
					continue
				}
				a, err := answerView(q, f)
				if err != nil {
					return out, err
				}
				e.Answers = append(e.Answers, a)
				e.Last = new(max(f.ID, deref(e.Last)))
			}
			view.LegalEntities = append(view.LegalEntities, e)
		}
		out.Questions = append(out.Questions, view)
	}
	for _, le := range entities {
		if !edit.Has(le.ID) && !approve.Has(le.ID) {
			continue
		}
		months, _, err := s.watchedMonths(ctx, r, le.ID)
		if err != nil {
			return out, err
		}
		if len(months) > 0 {
			out.Months = append(out.Months, LegalEntityMonths{ID: le.ID, Name: le.Name, Months: months})
		}
	}
	may, err := s.policyRights(ctx)
	if may.edit {
		out.AllowedActions = append(out.AllowedActions, "answer")
	}
	return out, err
}

// answerView shows an answer as it was given, whatever q has come to ask.
func answerView(q pay.Question, f store.LegalEntityFactsRow) (LegalEntityAnswer, error) {
	var v pay.Answer
	if err := json.Unmarshal(f.Value, &v); err != nil {
		return LegalEntityAnswer{}, err
	}
	a := LegalEntityAnswer{Option: v.Option, DateKind: string(v.Kind), Date: platform.Optional(v.Date), From: *platform.DatePtr(f.FromDate), Basis: f.Basis,
		ConfirmedBy: f.ConfirmedBy, ConfirmedAt: *platform.Instant(f.ConfirmedAt)}
	o := q.Standing(v)
	a.Outdated = o == nil
	if o != nil && o.UnservedFrom != "" {
		from, to := max(o.UnservedFrom, a.From), o.Lasts(v.Date)
		if to == "" || from <= to {
			a.UnservedFrom, a.UnservedTo = &from, platform.Optional(to)
		}
	}
	return a, nil
}

// AnswerLegalEntities records one answer for each legal entity, in place of the one the caller
// read: anything given since refuses the whole. Several at once take a usual answer only, where
// their closed payrolls show it can be right, and never replace an answer that stands.
func (s *Service) AnswerLegalEntities(ctx context.Context, in LegalEntityAnswerInput) error {
	if err := s.d.IAM.RequireTenantWide(ctx, "hrm", PermPolicyEdit); err != nil {
		return err
	}
	invalid := func(field string) error {
		return &platform.Error{Status: http.StatusUnprocessableEntity, Code: "invalid_request", Params: map[string]any{"fields": []string{field}}}
	}
	naming := func(e *platform.Error, names []string) error {
		return &platform.Error{Status: e.Status, Code: e.Code, Params: map[string]any{"names": strings.Join(names, ", ")}}
	}
	if in.Basis = strings.TrimSpace(in.Basis); in.Basis == "" {
		return invalid("basis")
	}
	read := map[int64]int64{} // the answer replaced, 0 for none
	for _, e := range in.LegalEntities {
		if _, twice := read[e.ID]; twice {
			return invalid("legal_entities")
		}
		read[e.ID] = deref(e.Replaces)
	}
	several := len(read) > 1
	return platform.InTx(ctx, func(ctx context.Context) error {
		r, err := s.readPolicy(ctx)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(r.questions(), func(q pay.Question) bool { return vn.LegalKey(q.ID, "") == in.Key })
		if i < 0 {
			return platform.ErrNotFound
		}
		q := r.questions()[i]
		o := q.Option(in.Option)
		if o == nil || several && !o.Usual {
			return invalid("option")
		}
		if in.Date != nil && (several || !o.Allows(*in.Date)) || in.Date == nil && o.Date != "" && !o.Usual {
			return invalid("date")
		}
		// One answer at a time for each legal entity, and none of their payrolls closes meanwhile.
		for _, id := range slices.Sorted(maps.Keys(read)) {
			if err := s.checkLegalEntity(ctx, id); err != nil {
				return err
			}
			if err := store.EnsurePayrollLock.Run(ctx, id); err != nil {
				return err
			}
			if err := store.LockPayrollLock.Run(ctx, id); err != nil {
				return err
			}
		}
		facts, err := store.LegalEntityFacts.Run(ctx, in.Key)
		if err != nil {
			return err
		}
		last, stands := map[int64]int64{}, map[int64]bool{}
		for _, f := range facts {
			var a pay.Answer
			if err := json.Unmarshal(f.Value, &a); err != nil {
				return err
			}
			last[f.LegalEntityID] = max(last[f.LegalEntityID], f.ID)
			stands[f.LegalEntityID] = stands[f.LegalEntityID] || q.Standing(a) != nil
		}
		entities, err := store.PolicyEntities.Run(ctx)
		if err != nil {
			return err
		}
		entities = slices.DeleteFunc(entities, func(e store.PolicyEntitiesRow) bool { _, asked := read[e.ID]; return !asked })
		var answered, unknown []string
		for _, e := range entities {
			if last[e.ID] != read[e.ID] || several && stands[e.ID] {
				answered = append(answered, e.Name)
			}
			if in.Date == nil && o.Date != "" && !known(*o, e.FirstClosed) {
				unknown = append(unknown, e.Name)
			}
		}
		if answered != nil {
			return naming(ErrLegalEntityAnswered, answered)
		}
		if unknown != nil {
			return naming(ErrLegalEntityHistory, unknown)
		}
		actor, _ := platform.ActorFrom(ctx)
		given := map[int64]string{}
		for _, e := range entities {
			a := pay.Answer{Option: o.ID, Revision: o.Revision, Kind: o.Date, Date: deref(in.Date)}
			if in.Date == nil && o.Date != "" {
				a.ThereBy = e.FirstClosed.Time.Format(time.DateOnly)
			}
			value, err := json.Marshal(a)
			if err != nil {
				return err
			}
			from := openFrom(q, e.LastClosed)
			if in.FromMonth != nil {
				if *in.FromMonth+"-01" < from {
					return invalid("from_month")
				}
				from = *in.FromMonth + "-01"
			}
			if _, err := store.SaveLegalEntityFact.Run(ctx, store.SaveLegalEntityFactParams{LegalEntityID: e.ID, Key: in.Key, Value: value, FromDate: pgDate(dayOf(from)),
				Basis: in.Basis, ConfirmedBy: actor}); err != nil {
				return err
			}
			given[e.ID] = from
		}
		return s.d.Audit.Record(ctx, "hrm.legal_entity_fact_confirmed", map[string]any{"key": in.Key, "option": o.ID, "date": deref(in.Date), "from": given})
	})
}

// deref is what p points at, or the zero value.
func deref[T any](p *T) T {
	if p == nil {
		return *new(T)
	}
	return *p
}

// OpenQuestion is one about a payroll's legal entity that keeps it from being sent.
type OpenQuestion struct {
	Key    string  `json:"key"`
	Status string  `json:"status" enum:"unconfirmed,outdated,unserved" doc:"outdated: answered, and the policy has come to ask otherwise; unserved: the answer calls for a value the policy does not hold yet"`
	Option *string `json:"option" doc:"The answer; null while unconfirmed"`
}

// LegalEntityQuestions is what the policy asks about legal entities: allowed_actions has answer.
type LegalEntityQuestions struct {
	Questions      []LegalEntityQuestion `json:"questions" nullable:"false"`
	Months         []LegalEntityMonths   `json:"months" nullable:"false" doc:"Of legal entities whose rate turns on how many people they insured in earlier months"`
	AllowedActions []string              `json:"allowed_actions" nullable:"false"`
}

type LegalEntityMonths struct {
	ID     int64              `json:"id"`
	Name   string             `json:"name"`
	Months []LegalEntityMonth `json:"months" nullable:"false"`
}

type LegalEntityQuestion struct {
	Key           string               `json:"key"`
	Param         string               `json:"param" doc:"The value that turns on the answer"`
	From          string               `json:"from" format:"date" doc:"Payrolls of periods from this day need an answer"`
	Basis         string               `json:"basis"`
	Options       []QuestionOption     `json:"options" nullable:"false"`
	LegalEntities []LegalEntityAnswers `json:"legal_entities" nullable:"false"`
}

type QuestionOption struct {
	ID           string  `json:"id"`
	Date         string  `json:"date,omitempty" enum:"formed,until" doc:"The date given with it: formed or converted on, or holds until"`
	From         *string `json:"from" format:"date" doc:"The first day it may be formed on"`
	To           *string `json:"to" format:"date" doc:"The last day it may be formed on"`
	Months       int     `json:"months" doc:"Months it lasts from the month formed in; 0 for good"`
	UnservedFrom *string `json:"unserved_from" format:"date" doc:"Payrolls from this day are not sent while the answer lasts"`
	Usual        bool    `json:"usual" doc:"May be given for several legal entities at once, and without a date where known"`
}

type LegalEntityAnswers struct {
	ID       int64               `json:"id"`
	Name     string              `json:"name"`
	Known    bool                `json:"known" doc:"Its closed payrolls show it was there early enough for the usual answer"`
	OpenFrom string              `json:"open_from" format:"date" doc:"The first day a new answer may hold from"`
	Last     *int64              `json:"last" doc:"The answer given last, to send back as the one a new answer replaces"`
	Answers  []LegalEntityAnswer `json:"answers" nullable:"false" doc:"The one that holds last first"`
}

type LegalEntityAnswer struct {
	Option       string  `json:"option"`
	DateKind     string  `json:"date_kind,omitempty" enum:"formed,until"`
	Date         *string `json:"date" format:"date"`
	Outdated     bool    `json:"outdated" doc:"The policy has come to ask otherwise: it has to be given again"`
	From         string  `json:"from" format:"date"`
	Basis        string  `json:"basis"`
	ConfirmedBy  string  `json:"confirmed_by"`
	ConfirmedAt  string  `json:"confirmed_at" format:"date-time"`
	UnservedFrom *string `json:"unserved_from" format:"date" doc:"Payrolls are not sent from this day; null when all may be"`
	UnservedTo   *string `json:"unserved_to" format:"date" doc:"Through this day; null for no end"`
}

type LegalEntityAnswerInput struct {
	Key           string                `json:"key" maxLength:"100"`
	LegalEntities []AnsweredLegalEntity `json:"legal_entities" nullable:"false" minItems:"1" maxItems:"1000"`
	Option        string                `json:"option" maxLength:"100"`
	Date          *string               `json:"date,omitempty" nullable:"true" format:"date" doc:"Left out only on the usual answer, for legal entities known to have been there"`
	FromMonth     *string               `json:"from_month,omitempty" nullable:"true" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" doc:"The first pay period it holds for; left out: each one's first period still open"`
	Basis         string                `json:"basis" maxLength:"500" doc:"The document or fact it rests on"`
}

// AnsweredLegalEntity is one to answer for, with what was read of it.
type AnsweredLegalEntity struct {
	ID       int64  `json:"id"`
	Replaces *int64 `json:"replaces" doc:"last, as read; null when it had no answer. Another one since refuses the request"`
}
