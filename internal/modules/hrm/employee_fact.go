package hrm

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

// ErrEmployeeFactChanged: someone stated the fact since it was read.
var ErrEmployeeFactChanged = &platform.Error{Status: http.StatusConflict, Code: "employee_fact_changed"}

const factAAD = "hrm.employee_facts.data"

// stated are the facts every country shares that an employee states; the rest of those come from
// their profile, contract or timesheet.
var stated = []string{insuredElsewhere}

// stateable tells a fact an employee states from one read elsewhere.
func stateable(fact string) bool {
	return strings.Contains(fact, ".") || slices.Contains(stated, fact) || slices.Contains(placeKeys, fact)
}

// employeeFact is a statement as stored.
type employeeFact struct {
	pay.Statement
	Note string `json:"note,omitempty"`
}

// statedFacts are what the newest bundle has an employee state, so it can be entered before the
// bundle is in force: its own facts of a person or an employment, and those named above.
func (r policyRules) statedFacts() []pay.Fact {
	b := r.newest()
	var out []pay.Fact
	for _, f := range b.Facts {
		f, _ := b.Fact(f.ID)
		if f.Owner != pay.OfLegalEntity && stateable(f.ID) {
			out = append(out, f)
		}
	}
	return out
}

func (r policyRules) newest() pay.Bundle {
	if r.update != nil {
		return *r.update
	}
	return r.bundle
}

// anotherEntity stands for a legal entity the actor may not see employs the person.
const anotherEntity = "another"

var placeKeys = []string{insurancePlace, personalPlace, dependentsPlace}

// placeFacts are where a person's deductions may be registered, and who insures them when they have
// several jobs in a month from open on: a legal entity that employs or employed them, as far as the
// actor may know, or one that is not here. No deductions while the newest rules take them payment by
// payment.
func (s *Service) placeFacts(ctx context.Context, r policyRules, employee, unit int64, open string) ([]pay.Fact, map[string]string, error) {
	taken := map[string]bool{}
	if slices.ContainsFunc(r.statedFacts(), func(f pay.Fact) bool { return f.ID == insuredElsewhere }) {
		beside, err := store.ProfilesBeside.Run(ctx, []int64{employee})
		if err != nil {
			return nil, nil, err
		}
		taken[insurancePlace] = slices.ContainsFunc(beside, func(b store.ProfilesBesideRow) bool {
			return !b.TerminationDate.Valid || b.TerminationDate.Time.Format("2006-01") >= open
		})
		// What was stated goes on after a job ends: it has to be seen, and stated otherwise.
		if !taken[insurancePlace] {
			said, err := store.PersonFacts.Run(ctx, store.PersonFactsParams{EmployeeID: employee, Keys: []string{insurancePlace}})
			if err != nil {
				return nil, nil, err
			}
			taken[insurancePlace] = len(said) > 0
		}
	}
	for _, e := range r.newest().Elements {
		for _, w := range e.Who {
			base := e.Base
			if w.Base != nil {
				base = *w.Base
			}
			for _, a := range base.Allowances {
				taken[placeOf[a.Per]] = taken[placeOf[a.Per]] || w.Accumulate != nil
			}
		}
	}
	if !taken[personalPlace] && !taken[dependentsPlace] && !taken[insurancePlace] {
		return nil, nil, nil
	}
	le, err := s.d.IAM.LegalEntityOf(ctx, unit)
	if err != nil {
		return nil, nil, err
	}
	names := map[string]string{}
	own, err := store.OrgUnitNames.Run(ctx, []int64{le})
	if err != nil {
		return nil, nil, err
	}
	for _, o := range own {
		names[strconv.FormatInt(o.ID, 10)] = o.Name
	}
	rows, err := store.PersonLegalEntities.Run(ctx, employee)
	if err != nil {
		return nil, nil, err
	}
	for _, o := range rows {
		if ok, err := s.d.Record.Can(ctx, employeeType, o.Profile, record.View); err != nil {
			return nil, nil, err
		} else if !ok {
			continue
		}
		names[strconv.FormatInt(o.ID, 10)] = o.Name
	}
	options := []pay.Choice{}
	for _, id := range slices.Sorted(maps.Keys(names)) {
		options = append(options, pay.Choice{ID: id})
	}
	options = append(options, pay.Choice{ID: external})
	var out []pay.Fact
	for _, key := range placeKeys {
		if taken[key] {
			out = append(out, pay.Fact{ID: key, Kind: pay.ChoiceFact, Owner: pay.OfPerson, Options: options})
		}
	}
	return out, names, nil
}

// saidOfPerson are the statements that count whichever profile they are written on, the one that holds
// first, with their keys: of the places, and of what is of the person while they have a job beside.
func saidOfPerson(ctx context.Context, r policyRules, employee int64, places []pay.Fact) ([]store.PersonFactsRow, []string, error) {
	var keys []string
	if len(places) > 0 {
		keys = slices.Clone(placeKeys)
	}
	beside, err := store.ProfilesBeside.Run(ctx, []int64{employee})
	if err != nil {
		return nil, nil, err
	}
	if len(beside) > 0 {
		for _, f := range r.statedFacts() {
			if f.Owner == pay.OfPerson {
				keys = append(keys, f.ID)
			}
		}
	}
	if len(keys) == 0 {
		return nil, nil, nil
	}
	rows, err := store.PersonFacts.Run(ctx, store.PersonFactsParams{EmployeeID: employee, Keys: keys})
	return slices.DeleteFunc(rows, func(f store.PersonFactsRow) bool {
		return !slices.Contains(placeKeys, f.Key) && f.EmployeeID != employee &&
			!slices.ContainsFunc(beside, func(b store.ProfilesBesideRow) bool { return b.Profile == f.EmployeeID })
	}), keys, err
}

// jobInsured is which job insures an employee this month; nil with one job.
func (s *Service) jobInsured(ctx context.Context, employee, unit int64, today time.Time) (*JobInsured, error) {
	le, err := s.d.IAM.LegalEntityOf(ctx, unit)
	if err != nil {
		return nil, err
	}
	first := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
	from, to := first.Format(time.DateOnly), first.AddDate(0, 1, -1).Format(time.DateOnly)
	jobs, err := readJobs(ctx, le, []int64{employee}, from, to, from)
	if err != nil || jobs[employee] == nil || jobs[employee].Lapsed {
		return nil, err
	}
	v, err := jobs[employee].insurer(ctx, le, from)
	if err != nil {
		return nil, err
	}
	out := &JobInsured{Here: v.Here, By: string(v.By), Since: platform.Optional(v.Since)}
	for _, c := range jobs[employee].Contracts {
		if c.Entity != v.Entity {
			continue
		}
		ok, err := s.d.Record.Can(ctx, employeeType, c.profile, record.View)
		if err != nil {
			return nil, err
		}
		if !ok {
			// When they started elsewhere is not theirs to know.
			out.Since = nil
			break
		}
		names, err := store.OrgUnitNames.Run(ctx, []int64{v.Entity})
		if err != nil {
			return nil, err
		}
		for _, n := range names {
			out.LegalEntityName = &n.Name
		}
		break
	}
	return out, nil
}

// EmployeeFacts lists what the policy has an employee state for insurance and tax, with every
// statement made. All of it is sensitive, and every read is audited.
func (s *Service) EmployeeFacts(ctx context.Context, employeeID int64) (EmployeeFacts, error) {
	out := EmployeeFacts{Facts: []EmployeeFact{}}
	err := platform.InTx(ctx, func(ctx context.Context) error {
		if err := s.dependentAccess(ctx, employeeID, PermView); err != nil {
			return err
		}
		if err := s.d.Audit.RecordFor(ctx, "hrm.employee_facts_viewed", audit.Ref{Type: employeeType, ID: employeeID}, nil); err != nil {
			return err
		}
		e, err := store.GetEmployee.Run(ctx, employeeID)
		if err != nil {
			return err
		}
		if out.OpenFrom, err = s.factsOpenFrom(ctx, e.ID, e.OrgUnitID, e.HireDate.Time); err != nil {
			return err
		}
		r, err := s.readPolicy(ctx)
		if err != nil {
			return err
		}
		loc, err := s.locale(ctx)
		if err != nil {
			return err
		}
		today, err := s.d.Setting.Today(ctx)
		if err != nil {
			return err
		}
		rows, err := store.EmployeeFacts.Run(ctx, employeeID)
		if err != nil {
			return err
		}
		places, entities, err := s.placeFacts(ctx, r, employeeID, e.OrgUnitID, out.OpenFrom)
		if err != nil {
			return err
		}
		theirs, veiled := map[int64]bool{}, map[int64]bool{} // by profile, by statement
		said, shared, err := saidOfPerson(ctx, r, employeeID, places)
		if err != nil {
			return err
		}
		if len(shared) > 0 {
			rows = slices.DeleteFunc(rows, func(f store.EmployeeFactsRow) bool { return slices.Contains(shared, f.Key) })
			for _, f := range said {
				rows = append(rows, store.EmployeeFactsRow{ID: f.ID, Key: f.Key, Data: f.Data, FromDate: f.FromDate, CreatedAt: f.CreatedAt, CreatedBy: f.CreatedBy})
				if f.EmployeeID == employeeID {
					continue
				}
				mine, seen := theirs[f.EmployeeID]
				if !seen {
					err := s.dependentAccess(ctx, f.EmployeeID, PermView)
					if e, ok := errors.AsType[*platform.Error](err); err != nil && (!ok || e.Status == http.StatusInternalServerError) {
						return err
					}
					mine = err == nil
					theirs[f.EmployeeID] = mine
					if err := s.d.Audit.RecordFor(ctx, "hrm.employee_facts_viewed", audit.Ref{Type: employeeType, ID: f.EmployeeID}, nil); err != nil {
						return err
					}
				}
				if !mine {
					veiled[f.ID] = true
				}
			}
		}
		for _, f := range slices.Concat(r.statedFacts(), places) {
			view := EmployeeFact{Key: f.ID, Name: platform.Optional(nameIn(f.Names, loc)), Kind: string(f.Kind), Options: []FactOption{},
				Unstated: platform.Optional(f.Unstated), Trial: platform.Optional(f.Trial), Statements: []FactStatement{}}
			if f.Flag() {
				view.Kind = "flag"
			}
			if f.Lasts != nil {
				view.Lasts = new(string(f.Lasts.Every))
			}
			for _, o := range f.Options {
				view.Options = append(view.Options, FactOption{ID: o.ID, Name: cmp.Or(nameIn(o.Names, loc), entities[o.ID])})
			}
			for _, row := range rows {
				if row.Key != f.ID {
					continue
				}
				v, err := openFact(ctx, row.Data)
				if err != nil {
					return err
				}
				outdated := !f.Standing(v.Statement)
				if slices.Contains(placeKeys, f.ID) && !f.Allows(v.Value) {
					v.Value, outdated = anotherEntity, false
				}
				if veiled[row.ID] {
					v.Note, row.CreatedBy = "", ""
				}
				from := *platform.DatePtr(row.FromDate)
				until := f.Until(from)
				view.Statements = append(view.Statements, FactStatement{Value: v.Value, From: from, Until: platform.Optional(until), Note: platform.Optional(v.Note),
					Outdated: outdated, Expired: until != "" && until < *platform.DatePtr(today), CreatedBy: row.CreatedBy, CreatedAt: *platform.Instant(row.CreatedAt)})
				view.Last = new(max(row.ID, deref(view.Last)))
			}
			out.Facts = append(out.Facts, view)
		}
		if slices.ContainsFunc(places, func(f pay.Fact) bool { return f.ID == insurancePlace }) {
			out.Insured, err = s.jobInsured(ctx, employeeID, e.OrgUnitID, today.Time)
		}
		return err
	})
	return out, err
}

// factsOpenFrom is the first month a statement may hold from: a closed payroll keeps what it was
// computed with.
func (s *Service) factsOpenFrom(ctx context.Context, employee, unit int64, hired time.Time) (string, error) {
	le, err := s.d.IAM.LegalEntityOf(ctx, unit)
	if err != nil {
		return "", err
	}
	from := time.Date(hired.Year(), hired.Month(), 1, 0, 0, 0, 0, time.UTC)
	closed, err := store.LastClosedDay.Run(ctx, store.LastClosedDayParams{LegalEntityID: le, EmployeeID: employee})
	if err != nil {
		return "", err
	}
	if next := closed.Time.AddDate(0, 0, 1); closed.Valid && next.After(from) {
		from = next
	}
	return from.Format("2006-01"), nil
}

// StateEmployeeFact records what an employee states, in place of the statement its author read.
// The earlier ones stay.
func (s *Service) StateEmployeeFact(ctx context.Context, employeeID int64, in EmployeeFactInput) error {
	invalid := func(field string) error {
		return &platform.Error{Status: http.StatusUnprocessableEntity, Code: "invalid_request", Params: map[string]any{"fields": []string{field}}}
	}
	return platform.InTx(ctx, func(ctx context.Context) error {
		if err := s.dependentAccess(ctx, employeeID, PermEdit); err != nil {
			return err
		}
		e, err := store.GetEmployee.Run(ctx, employeeID)
		if err != nil {
			return err
		}
		le, err := s.d.IAM.LegalEntityOf(ctx, e.OrgUnitID)
		if err != nil {
			return err
		}
		// No payroll closes meanwhile, and one statement at a time for each employee.
		if err := sharePayrollLock(ctx, le); err != nil {
			return err
		}
		// Where deductions are registered is of the person, whichever profile it is written on.
		if err := store.LockPersonProfiles.Run(ctx, []int64{employeeID}); err != nil {
			return err
		}
		if _, err := store.LockEmployee.Run(ctx, employeeID); err != nil {
			return err
		}
		r, err := s.readPolicy(ctx)
		if err != nil {
			return err
		}
		open, err := s.factsOpenFrom(ctx, e.ID, e.OrgUnitID, e.HireDate.Time)
		if err != nil {
			return err
		}
		places, _, err := s.placeFacts(ctx, r, employeeID, e.OrgUnitID, open)
		if err != nil {
			return err
		}
		facts := slices.Concat(r.statedFacts(), places)
		i := slices.IndexFunc(facts, func(f pay.Fact) bool { return f.ID == in.Key })
		if i < 0 {
			return platform.ErrNotFound
		}
		if !facts[i].Allows(in.Value) {
			return invalid("value")
		}
		if in.FromMonth < open {
			return invalid("from_month")
		}
		rows, err := store.EmployeeFacts.Run(ctx, employeeID)
		if err != nil {
			return err
		}
		said, shared, err := saidOfPerson(ctx, r, employeeID, places)
		if err != nil {
			return err
		}
		if slices.Contains(shared, in.Key) {
			rows = rows[:0]
			for _, f := range said {
				rows = append(rows, store.EmployeeFactsRow{ID: f.ID, Key: f.Key})
			}
		}
		var last int64
		for _, row := range rows {
			if row.Key == in.Key {
				last = max(last, row.ID)
			}
		}
		if last != deref(in.Replaces) {
			return ErrEmployeeFactChanged
		}
		v := employeeFact{Statement: pay.Statement{Kind: facts[i].Kind, Revision: facts[i].Revision, Value: in.Value}, Note: strings.TrimSpace(in.Note)}
		raw, err := json.Marshal(v)
		if err != nil {
			return err
		}
		return s.saveFact(ctx, employeeID, in.Key, store.EmployeeFactsRow{Data: platform.Encrypt(ctx, factAAD, raw), FromDate: pgDate(dayOf(in.FromMonth + "-01"))}, v)
	})
}

func (s *Service) saveFact(ctx context.Context, employeeID int64, key string, row store.EmployeeFactsRow, v employeeFact) error {
	actor, _ := platform.ActorFrom(ctx)
	if _, err := store.SaveEmployeeFact.Run(ctx, store.SaveEmployeeFactParams{EmployeeID: employeeID, Key: key, Data: row.Data, FromDate: row.FromDate, CreatedBy: actor}); err != nil {
		return err
	}
	return s.d.Audit.RecordChanges(ctx, "hrm.employee_fact_stated", audit.Ref{Type: employeeType, ID: employeeID},
		[]audit.Change{{Field: "fact", New: map[string]any{"key": key, "value": v.Value, "from": *platform.DatePtr(row.FromDate), "note": v.Note}, Sensitive: true}})
}

// copyFacts gives the new profile what is of the person, not of the job they left.
func (s *Service) copyFacts(ctx context.Context, from, to int64) error {
	r, err := s.readPolicy(ctx)
	if err != nil {
		return err
	}
	rows, err := store.EmployeeFacts.Run(ctx, from)
	if err != nil {
		return err
	}
	slices.SortFunc(rows, func(a, b store.EmployeeFactsRow) int { return int(a.ID - b.ID) }) // as they were made
	for _, f := range r.statedFacts() {
		for _, row := range rows {
			if f.Owner != pay.OfPerson || row.Key != f.ID {
				continue
			}
			v, err := openFact(ctx, row.Data)
			if err != nil {
				return err
			}
			if err := s.saveFact(ctx, to, row.Key, row, v); err != nil {
				return err
			}
		}
	}
	return nil
}

func openFact(ctx context.Context, data []byte) (employeeFact, error) {
	var v employeeFact
	raw, err := platform.Decrypt(ctx, factAAD, data)
	if err != nil {
		return v, err
	}
	return v, json.Unmarshal(raw, &v)
}

// EmployeeFacts is what an employee states for insurance and tax.
type EmployeeFacts struct {
	OpenFrom string         `json:"open_from" doc:"YYYY-MM: the first month a new statement may hold from"`
	Facts    []EmployeeFact `json:"facts" nullable:"false"`
	Insured  *JobInsured    `json:"insured" doc:"Null for who has one job"`
}

// JobInsured is which of someone's jobs with several legal entities insures them this month, as far as
// contracts and statements tell: a payroll also goes by what the other legal entity's one did.
type JobInsured struct {
	Here            bool    `json:"here"`
	By              string  `json:"by" enum:"first,stated,suggested" doc:"first: the contract that started first; suggested: that leaves it open, and insurance_place has to be stated"`
	LegalEntityName *string `json:"legal_entity_name" doc:"Null for an employer that is not here, or one the actor may not view"`
	Since           *string `json:"since" format:"date" doc:"When that contract started"`
}

type EmployeeFact struct {
	Key      string       `json:"key"`
	Name     *string      `json:"name" doc:"Null for a fact every country shares, which the app names"`
	Kind     string       `json:"kind" enum:"choice,flag,number" doc:"flag: 1 or 0"`
	Options  []FactOption `json:"options" nullable:"false"`
	Unstated *string      `json:"unstated" doc:"What counts while nothing is stated"`
	Trial    *string      `json:"trial" doc:"What amounts assume while nothing is stated, before they may count"`
	Lasts    *string      `json:"lasts" enum:"month,quarter,year" doc:"A statement holds to the end of the one it starts in; null: until another is made"`
	Last     *int64       `json:"last" doc:"The statement made last, to send back as the one a new one replaces"`
	// The one that holds last first.
	Statements []FactStatement `json:"statements" nullable:"false"`
}

type FactOption struct {
	ID   string `json:"id"`
	Name string `json:"name" doc:"Empty for one the app names"`
}

type FactStatement struct {
	Value     string  `json:"value" doc:"An option's ID, or a plain decimal"`
	From      string  `json:"from" format:"date"`
	Until     *string `json:"until" format:"date" doc:"The last day it holds, unless another takes its place before; null when nothing ends it"`
	Note      *string `json:"note"`
	Outdated  bool    `json:"outdated" doc:"The policy has come to ask otherwise: it has to be stated again"`
	Expired   bool    `json:"expired" doc:"Its last day is past"`
	CreatedBy string  `json:"created_by" doc:"Empty when stated on a profile the actor may not read"`
	CreatedAt string  `json:"created_at" format:"date-time"`
}

type EmployeeFactInput struct {
	Key       string `json:"key" maxLength:"100"`
	Value     string `json:"value" maxLength:"100"`
	FromMonth string `json:"from_month" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$"`
	Note      string `json:"note,omitempty" maxLength:"500" doc:"The document it rests on"`
	Replaces  *int64 `json:"replaces" doc:"last, as read; null when nothing was stated. Another one since refuses the request"`
}
