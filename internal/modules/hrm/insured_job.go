package hrm

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strconv"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
)

const (
	insuredElsewhere = "insured_elsewhere"
	// insurancePlace says which of a person's employers insures them: a legal entity's ID, or one that
	// is not here.
	insurancePlace = "insurance_place"
)

// jobContract is a contract by which one of a person's jobs may insure them.
type jobContract struct {
	ID       int64  `json:"id"`
	Entity   int64  `json:"entity"`
	Start    string `json:"start"`
	Kind     string `json:"kind,omitempty"` // empty while nobody stated it
	PartTime bool   `json:"part_time,omitempty"`
	profile  int64
	end      *string // no later than the last day employed
}

func (c jobContract) meets(o jobContract) bool {
	return (c.end == nil || o.Start <= *c.end) && (o.end == nil || c.Start <= *o.end)
}

// severalJobs are the contracts of someone insured by one of several legal entities they work for at once,
// the earliest first, and the statements that may say which.
type severalJobs struct {
	Contracts []jobContract `json:"contracts"`
	Said      []int64       `json:"said,omitempty"`
	// Lapsed: they stated of this job that another insures them, and the one beside it has ended since.
	Lapsed bool `json:"lapsed,omitempty"`
	facts     []store.PayrollFactsRow
}

// readJobs finds them for the people of a legal entity in a period, with what was stated by a day. Who
// has one job, or moved from one to the next, is not in it, unless what was stated says otherwise.
func readJobs(ctx context.Context, entity int64, ids []int64, from, to, day string) (map[int64]*severalJobs, error) {
	rows, err := store.ContractsOfPeople.Run(ctx, store.ContractsOfPeopleParams{Ids: ids, PeriodStart: platform.NullDate(&from), PeriodEnd: platform.NullDate(&to)})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	all := map[int64][]jobContract{}
	for _, r := range rows {
		c := jobContract{ID: r.ID, Entity: r.LegalEntityID, Start: *platform.DatePtr(r.StartDate), Kind: r.Category.String, PartTime: r.PartTime,
			profile: r.Profile, end: platform.DatePtr(r.LastDay)}
		// Probation signed on its own, services and less than a month are outside social insurance.
		if c.Kind != "" && c.Kind != "employment" {
			continue
		}
		if end := platform.DatePtr(r.EndDate); end != nil && monthsWorked(c.Start, *end) < 1 {
			continue
		}
		all[r.EmployeeID] = append(all[r.EmployeeID], c)
	}
	// Where they are insured is of the person: it may be written on any profile, one left before too.
	places, err := store.StatedOfPeople.Run(ctx, store.StatedOfPeopleParams{Ids: slices.Collect(maps.Keys(all)), Key: insurancePlace, OnDate: platform.NullDate(&day)})
	if err != nil {
		return nil, err
	}
	outside := map[int64]bool{}
	for _, f := range places {
		v, err := openFact(ctx, f.Data)
		if err != nil {
			return nil, err
		}
		outside[f.EmployeeID] = v.Value == external
	}
	alone := map[int64][]jobContract{}
	out, profiles := map[int64]*severalJobs{}, []int64{}
	for id, contracts := range all {
		jobs := slices.DeleteFunc(slices.Clone(contracts), func(c jobContract) bool {
			return c.Entity != entity && !slices.ContainsFunc(contracts, func(o jobContract) bool { return o.Entity == entity && o.meets(c) })
		})
		if !slices.ContainsFunc(jobs, func(c jobContract) bool { return c.Entity != entity }) {
			if len(jobs) == 0 {
				continue
			}
			// An employer that is not here insures them, however many of their jobs here are left.
			if !outside[id] {
				alone[id] = jobs
				continue
			}
		}
		out[id] = &severalJobs{Contracts: jobs}
		for _, c := range jobs {
			profiles = append(profiles, c.profile)
		}
	}
	if err := lapsed(ctx, entity, alone, from, day, out); err != nil || len(out) == 0 {
		return nil, err
	}
	facts, err := store.PayrollFacts.Run(ctx, store.PayrollFactsParams{Ids: profiles, OnDate: platform.NullDate(&day)})
	if err != nil {
		return nil, err
	}
	for id, j := range out {
		if j.Lapsed {
			continue
		}
		for _, f := range places {
			if f.EmployeeID == id {
				j.facts = append(j.facts, store.PayrollFactsRow{ID: f.ID, EmployeeID: f.Profile, Key: insurancePlace, Data: f.Data, FromDate: f.FromDate})
			}
		}
		for _, f := range facts {
			if f.Key == insuredElsewhere && slices.ContainsFunc(j.Contracts, func(c jobContract) bool { return c.profile == f.EmployeeID }) {
				j.facts = append(j.facts, f)
			}
		}
		for _, f := range j.facts {
			j.Said = append(j.Said, f.ID)
		}
	}
	return out, nil
}

// lapsed finds, among those with one job left, who stated of it that another job insures them while they
// had one beside it here that has ended since: that one may be the job they meant.
func lapsed(ctx context.Context, entity int64, alone map[int64][]jobContract, from, day string, out map[int64]*severalJobs) error {
	of := map[int64]int64{} // whose profile
	for id, jobs := range alone {
		for _, c := range jobs {
			of[c.profile] = id
		}
	}
	if len(of) == 0 {
		return nil
	}
	facts, err := store.PayrollFacts.Run(ctx, store.PayrollFactsParams{Ids: slices.Collect(maps.Keys(of)), OnDate: platform.NullDate(&day)})
	if err != nil {
		return err
	}
	since := map[int64]string{}
	for _, f := range facts {
		if f.Key != insuredElsewhere {
			continue
		}
		v, err := openFact(ctx, f.Data)
		if err != nil {
			return err
		}
		if v.Value == "1" {
			since[of[f.EmployeeID]] = *platform.DatePtr(f.FromDate)
		}
	}
	for id, said := range since {
		rows, err := store.ContractsOfPeople.Run(ctx, store.ContractsOfPeopleParams{Ids: []int64{id}, PeriodStart: platform.NullDate(&said), PeriodEnd: platform.NullDate(&from)})
		if err != nil {
			return err
		}
		for _, r := range rows {
			c := jobContract{Start: *platform.DatePtr(r.StartDate), end: platform.DatePtr(r.LastDay)}
			if r.LegalEntityID != entity && c.end != nil && *c.end < from && slices.ContainsFunc(alone[id], c.meets) {
				out[id] = &severalJobs{Contracts: alone[id], Lapsed: true}
			}
		}
	}
	return nil
}

// insurer works out which job insures them, seen from a legal entity: as was stated, else the
// contract that started first.
func (j *severalJobs) insurer(ctx context.Context, entity int64, from string) (vn.InsuringJob, error) {
	first := j.Contracts[0]
	out, open := vn.InsuringJob{By: vn.First, Entity: first.Entity, Since: first.Start}, first.Kind == "" || first.PartTime
	for _, c := range j.Contracts {
		// A second contract on the same day leaves open which was signed first.
		open = open || c.Entity != first.Entity && c.Start == first.Start
	}
	for _, f := range j.facts {
		v, err := openFact(ctx, f.Data)
		if err != nil {
			return out, err
		}
		if f.Key == insurancePlace {
			id, _ := strconv.ParseInt(v.Value, 10, 64)
			i := slices.IndexFunc(j.Contracts, func(c jobContract) bool { return c.Entity == id })
			if i < 0 && v.Value != external {
				continue // they do not work there any more
			}
			out = vn.InsuringJob{By: vn.Told, Entity: id, Decided: *platform.DatePtr(f.FromDate) >= from}
			if i >= 0 {
				out.Since = j.Contracts[i].Start
			}
			out.Here = id == entity
			return out, nil
		}
		// Of a job it says no more than that: which other one insures them is what has to be asked.
		i := slices.IndexFunc(j.Contracts, func(c jobContract) bool { return c.profile == f.EmployeeID })
		open = open || (v.Value == "1") == (j.Contracts[i].Entity == first.Entity)
	}
	if open {
		out.By = vn.Suggested
	}
	out.Here = first.Entity == entity
	return out, nil
}

// tell gives an input which job insures the person; from is the first day of its month.
func (j *severalJobs) tell(ctx context.Context, x *vn.PayInput, entity int64, from string, others map[int64]pay.Coverage) error {
	x.Insured = nil
	if j == nil {
		return nil
	}
	if j.Lapsed {
		delete(x.Stated.Facts, insuredElsewhere)
		if !slices.Contains(x.Stated.Lapsed, insuredElsewhere) {
			x.Stated.Lapsed = append(slices.Clone(x.Stated.Lapsed), insuredElsewhere)
		}
		return nil
	}
	v, err := j.insurer(ctx, entity, from)
	if err != nil {
		return err
	}
	v.Others = others
	x.Insured = &v
	if x.Stated == nil {
		x.Stated = &vn.Stated{Facts: map[string]decimal.Decimal{}, Choices: map[string]string{}}
	}
	x.Stated.Facts[insuredElsewhere] = decimal.NewFromInt(int64(boolIndex(!settled(v).Here)))
	x.Stated.Lapsed = slices.DeleteFunc(x.Stated.Lapsed, func(f string) bool { return f == insuredElsewhere })
	return nil
}

// insuredByOthers is what the payrolls of the other legal entities for a period say of the insurance of who
// has several jobs, by employee and legal entity, as far as it may matter: a closed one is final, an
// open one tells only that they are not insured there. It returns the payrolls it opened.
func insuredByOthers(ctx context.Context, jobs map[int64]*severalJobs, entity int64, end string) (map[int64]map[int64]pay.Coverage, []int64, error) {
	var profiles, read []int64
	for _, j := range jobs {
		for _, c := range j.Contracts {
			if c.Entity != entity {
				profiles = append(profiles, c.profile)
			}
		}
	}
	if len(profiles) == 0 {
		return nil, nil, nil
	}
	rows, err := store.InsuredLines.Run(ctx, store.InsuredLinesParams{Ids: profiles, LegalEntityID: entity, PeriodEnd: platform.NullDate(&end)})
	if err != nil {
		return nil, nil, err
	}
	out := map[int64]map[int64]pay.Coverage{}
	for _, r := range rows {
		line, err := openLine(ctx, r.Data)
		if err != nil {
			return nil, nil, err
		}
		read = append(read, r.PayrollID)
		d := line.of(vn.SocialInsurance)
		if d == nil || !r.Closed && d.Coverage != pay.Suspended && d.Coverage != pay.NotCovered {
			continue
		}
		for id, j := range jobs {
			if !slices.ContainsFunc(j.Contracts, func(c jobContract) bool { return c.profile == r.EmployeeID }) {
				continue
			}
			if out[id] == nil {
				out[id] = map[int64]pay.Coverage{}
			}
			if out[id][r.LegalEntityID] != pay.Covered {
				out[id][r.LegalEntityID] = d.Coverage
			}
		}
	}
	slices.Sort(read)
	return out, slices.Compact(read), nil
}

// settled is where someone is insured once the other legal entities' payrolls of the month are read.
// One closed with them insured has it. When the one to insure them did not, whether another does is
// open, until someone says so for that very month.
func settled(v vn.InsuringJob) vn.InsuringJob {
	for _, id := range slices.Sorted(maps.Keys(v.Others)) {
		if v.Others[id] == pay.Covered {
			return vn.InsuringJob{By: vn.Used, Entity: id, Since: v.Since}
		}
	}
	if c, ok := v.Others[v.Entity]; ok && !v.Here && !(v.Decided && c == pay.Suspended) {
		v.By = vn.Suggested
	}
	return v
}

// jobsOf are those of a payroll's people with several.
func (b payrollBasis) jobsOf() map[int64]*severalJobs {
	out := map[int64]*severalJobs{}
	for _, e := range b.Employees {
		if e.Jobs != nil && !e.Jobs.Lapsed {
			out[e.ID] = e.Jobs
		}
	}
	return out
}

// insuranceMoved reports whether the other legal entities' payrolls have come to say something else of
// where its people are insured than when a payroll was computed.
func insuranceMoved(ctx context.Context, b payrollBasis, payroll int64) (bool, error) {
	jobs := b.jobsOf()
	if len(jobs) == 0 {
		return false, nil
	}
	others, _, err := insuredByOthers(ctx, jobs, b.LegalEntity, b.End)
	if err != nil {
		return false, err
	}
	rows, err := store.PayrollLines.Run(ctx, payroll)
	if err != nil {
		return false, err
	}
	for _, r := range rows {
		if jobs[r.EmployeeID] == nil {
			continue
		}
		line, err := openLine(ctx, r.Data)
		if err != nil || line.Input.Insured == nil {
			return err == nil, err
		}
		then := line
		told := *line.Input.Insured
		told.Others = others[r.EmployeeID]
		then.Input.Insured = &told
		was, now := settled(*line.Input.Insured), settled(told)
		if was.Here != now.Here || (was.By == vn.Suggested) != (now.By == vn.Suggested) || line.uninsured() != then.uninsured() {
			return true, nil
		}
	}
	return false, nil
}

// assumes tells that a decision goes by where the person is insured, which nobody said.
func (l payrollLine) assumes(d decision) bool {
	return l.Input.Insured != nil && d.Why.Asks(insuredElsewhere) && settled(*l.Input.Insured).By == vn.Suggested || d.Element == vn.SocialInsurance && l.uninsured()
}

// uninsured tells that this job was to insure the person and does not, while another legal entity has
// closed the month leaving it to this one. Who does has to be said, unless it was for that very month.
func (l payrollLine) uninsured() bool {
	if l.Input.Insured == nil {
		return false
	}
	v, d := settled(*l.Input.Insured), l.of(vn.SocialInsurance)
	return v.Here && !v.Decided && d != nil && (d.Coverage == pay.NotCovered || d.Coverage == pay.Suspended) &&
		slices.Contains(slices.Collect(maps.Values(v.Others)), pay.CoveredElsewhere)
}

// factsOn are the statements in force on a day, by employee. What is of the person is read from the jobs
// they have, or had, beside this one too: the latest counts, wherever it is written.
func factsOn(ctx context.Context, ids []int64, day string, personal func(key string) bool) (map[int64][]store.PayrollFactsRow, error) {
	beside, err := store.ProfilesBeside.Run(ctx, ids)
	if err != nil {
		return nil, err
	}
	of := slices.Clone(ids)
	for _, b := range beside {
		of = append(of, b.Profile)
	}
	rows, err := store.PayrollFacts.Run(ctx, store.PayrollFactsParams{Ids: of, OnDate: platform.NullDate(&day)})
	if err != nil {
		return nil, err
	}
	written := map[int64][]store.PayrollFactsRow{}
	for _, r := range rows {
		written[r.EmployeeID] = append(written[r.EmployeeID], r)
	}
	out := map[int64][]store.PayrollFactsRow{}
	for _, id := range ids {
		if _, ok := out[id]; !ok && written[id] != nil {
			out[id] = slices.Clone(written[id])
		}
	}
	for _, b := range beside {
		for _, r := range written[b.Profile] {
			if !personal(r.Key) {
				continue
			}
			i := slices.IndexFunc(out[b.EmployeeID], func(o store.PayrollFactsRow) bool { return o.Key == r.Key })
			switch {
			case i < 0:
				out[b.EmployeeID] = append(out[b.EmployeeID], r)
			case cmp.Or(r.FromDate.Time.Compare(out[b.EmployeeID][i].FromDate.Time), cmp.Compare(r.ID, out[b.EmployeeID][i].ID)) > 0:
				out[b.EmployeeID][i] = r
			}
		}
	}
	return out, nil
}
