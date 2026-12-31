package hrm

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/platform"
)

var (
	// ErrPersonEmployed: the person has another job at that legal entity in the same days.
	ErrPersonEmployed = &platform.Error{Status: http.StatusConflict, Code: "person_employed"}
	// ErrJobLeft: the job beside which another is added is over by then: that is a rehire.
	ErrJobLeft = &platform.Error{Status: http.StatusConflict, Code: "job_left"}
	// ErrPersonJoined: the two profiles are one person already.
	ErrPersonJoined = &platform.Error{Status: http.StatusConflict, Code: "person_joined"}
	// ErrPersonDiffers: a paper of the two profiles has different numbers.
	ErrPersonDiffers = &platform.Error{Status: http.StatusConflict, Code: "person_differs"}
	// ErrPersonUnproven: the two profiles have no number in common.
	ErrPersonUnproven = &platform.Error{Status: http.StatusConflict, Code: "person_unproven"}
	// ErrPersonPaid: payrolls closed since the profiles were joined may stand on it; params: legal_entities.
	ErrPersonPaid = &platform.Error{Status: http.StatusConflict, Code: "person_paid"}
	// ErrPersonAccount: the job to take apart and another one share an account, which is one person's.
	ErrPersonAccount = &platform.Error{Status: http.StatusConflict, Code: "person_account"}
	// ErrPersonAlone: the profile is joined to no other job.
	ErrPersonAlone = &platform.Error{Status: http.StatusConflict, Code: "person_alone"}
	// ErrNotJoined: people of the payroll have the national ID of another profile, joined to none.
	ErrNotJoined = &platform.Error{Status: http.StatusConflict, Code: "person_not_joined"}
)

// personPapers are the numbers that tell one person from another.
var personPapers = []string{"national_id", "social_insurance_no", "tax_code"}

// EmployeeJob is another job of the same person.
type EmployeeJob struct {
	EmployeeRef
	LegalEntityName string  `json:"legal_entity_name"`
	HireDate        string  `json:"hire_date" format:"date"`
	TerminationDate *string `json:"termination_date" format:"date" doc:"One still to come reads null without hrm.termination.view at the unit"`
	Status          string  `json:"status" enum:"active,terminated"`
}

// PersonMatch is what tells that two profiles are of one person.
type PersonMatch struct {
	Employee EmployeeJob `json:"employee"`
	FullName string      `json:"full_name"`
	// national_id, social_insurance_no, tax_code.
	Same          []string          `json:"same" nullable:"false"`
	Differs       []string          `json:"differs" nullable:"false" doc:"Papers with different numbers: they have to be put right first"`
	DeductedTwice bool              `json:"deducted_twice" doc:"Closed payrolls of this month took the personal deduction on both sides. Joining the profiles does not undo it"`
	DeductedOn    []DeductedPayroll `json:"deducted_on" nullable:"false" doc:"Those payrolls, as far as the actor may view them"`
}

// DeductedPayroll is a closed payroll that took someone's personal deduction.
type DeductedPayroll struct {
	ID              int64  `json:"id"`
	Number          string `json:"number"`
	LegalEntityName string `json:"legal_entity_name"`
}

// beside makes row, a new employee, another job of the person the profile id is, who keeps theirs.
func (s *Service) beside(ctx context.Context, row *store.HrmEmployee, in EmployeeInput, id int64) error {
	if _, err := s.visible(ctx, id); err != nil {
		return err
	}
	if err := store.LockPeople.Run(ctx, []int64{id}); err != nil {
		return err
	}
	other, err := store.LockEmployee.Run(ctx, id)
	if err != nil {
		return err
	}
	if ok, err := s.mayRehire(ctx, other.OrgUnitID, in.OrgUnitID); err != nil || !ok {
		return platform.OrErr(err, platform.ErrForbidden)
	}
	if !overlap(row.HireDate, row.TerminationDate, other.HireDate, other.TerminationDate) {
		return ErrJobLeft
	}
	row.PersonID, row.JoinedAt = other.PersonID, pgtype.Timestamptz{Time: time.Now(), Valid: true}
	if err := s.onlyJobThere(ctx, *row); err != nil {
		return err
	}
	fillSealed(row, in, other)
	if !row.UserID.Valid {
		row.UserID = other.UserID
	}
	return nil
}

// accountFree refuses an account linked to someone else.
func accountFree(ctx context.Context, user pgtype.Int8, person int64) error {
	if !user.Valid {
		return nil
	}
	if err := store.LockAccount.Run(ctx, user.Int64); err != nil {
		return err
	}
	taken, err := store.AccountOfAnother.Run(ctx, store.AccountOfAnotherParams{UserID: user.Int64, PersonID: person})
	if err == nil && taken {
		return ErrUserAlreadyLinked
	}
	return err
}

// onlyJobThere refuses a profile whose person has another at the same legal entity in the same days:
// insurance, the ledger and the reports know one job of a person at each.
func (s *Service) onlyJobThere(ctx context.Context, row store.HrmEmployee) error {
	others, err := store.ProfilesOfPerson.Run(ctx, row.PersonID)
	if err != nil {
		return err
	}
	entity := int64(0)
	for _, o := range others {
		if o.ID == row.ID || !overlap(row.HireDate, row.TerminationDate, o.HireDate, o.TerminationDate) {
			continue
		}
		if entity == 0 {
			if entity, err = s.d.IAM.LegalEntityOf(ctx, row.OrgUnitID); err != nil {
				return err
			}
		}
		if there, err := s.d.IAM.LegalEntityOf(ctx, o.OrgUnitID); err != nil || there == entity {
			return platform.OrErr(err, ErrPersonEmployed)
		}
	}
	return nil
}

// overlap tells whether two stretches of days share one; without an end they go on.
func overlap(from, to, from2, to2 pgtype.Date) bool {
	return (!to.Valid || !from2.Time.After(to.Time)) && (!to2.Valid || !from.Time.After(to2.Time))
}

// chainOf are the profiles that follow one another through one of them: one job, left and taken up again.
func chainOf(all []store.PersonProfilesRow, id int64) []store.PersonProfilesRow {
	in := map[int64]bool{id: true}
	for more := true; more; {
		more = false
		for _, p := range all {
			if p.PreviousID.Valid && in[p.ID] != in[p.PreviousID.Int64] {
				in[p.ID], in[p.PreviousID.Int64], more = true, true, true
			}
		}
	}
	return slices.DeleteFunc(slices.Clone(all), func(p store.PersonProfilesRow) bool { return !in[p.ID] })
}

// besideChain are the profiles of the person outside chain.
func besideChain(all, chain []store.PersonProfilesRow) []store.PersonProfilesRow {
	return slices.DeleteFunc(slices.Clone(all), func(p store.PersonProfilesRow) bool {
		return slices.ContainsFunc(chain, func(c store.PersonProfilesRow) bool { return c.ID == p.ID })
	})
}

// job is a profile as another job of the person.
func (s *Service) job(ctx context.Context, p store.PersonProfilesRow, l leaving) (EmployeeJob, error) {
	entity, err := s.d.IAM.LegalEntityOf(ctx, p.OrgUnitID)
	if err != nil {
		return EmployeeJob{}, err
	}
	names, err := store.OrgUnitNames.Run(ctx, []int64{entity})
	if err != nil {
		return EmployeeJob{}, err
	}
	out := EmployeeJob{EmployeeRef: EmployeeRef{ID: p.ID, Code: p.Code, OrgUnitName: p.OrgUnitName}, HireDate: *platform.DatePtr(p.HireDate),
		TerminationDate: l.date(p.OrgUnitID, p.TerminationDate), Status: status(p.TerminationDate, l.today)}
	for _, n := range names {
		out.LegalEntityName = n.Name
	}
	return out, nil
}

// otherJobs are the person's jobs beside e's own, those the actor may view, and how many more there
// are; it adds what the actor may do about them.
func (s *Service) otherJobs(ctx context.Context, e store.GetEmployeeRow, l leaving, actions []string) (jobs []EmployeeJob, hidden int, _ []string, err error) {
	jobs = []EmployeeJob{}
	all, err := store.PersonProfiles.Run(ctx, e.ID)
	if err != nil {
		return jobs, 0, actions, err
	}
	others := besideChain(all, chainOf(all, e.ID))
	units := []int64{}
	for _, p := range others {
		units = append(units, p.OrgUnitID)
		if ok, err := s.d.Record.Can(ctx, employeeType, p.ID, record.View); err != nil {
			return jobs, 0, actions, err
		} else if !ok {
			hidden++
			continue
		}
		j, err := s.job(ctx, p, l)
		if err != nil {
			return jobs, 0, actions, err
		}
		jobs = append(jobs, j)
	}
	// Who may not read statements is not told that there is another job.
	if !slices.Contains(actions, "view_sensitive") {
		hidden = 0
	}
	if platform.ProductGate(ctx, "hrm", platform.ClassWrite) != nil {
		return jobs, hidden, actions, nil
	}
	ok, err := s.mayRehire(ctx, e.OrgUnitID)
	if err != nil || !ok {
		return jobs, hidden, actions, err
	}
	if status(e.TerminationDate, l.today) == "active" {
		actions = append(actions, "add_job")
	}
	actions = append(actions, "join_person")
	if len(others) > 0 {
		if ok, err = s.mayRehire(ctx, e.OrgUnitID, units...); ok {
			actions = append(actions, "split_person")
		}
	}
	return jobs, hidden, actions, err
}

// papersOf reads the numbers on the papers of profiles, by field, without the spaces and marks
// people type in them.
func papersOf(ctx context.Context, profiles []store.PersonProfilesRow) (map[string][]string, error) {
	out := map[string][]string{}
	for _, p := range profiles {
		sealed := sealedOf(store.HrmEmployee{NationalID: p.NationalID, SocialInsuranceNo: p.SocialInsuranceNo, TaxCode: p.TaxCode})
		for _, field := range personPapers {
			v, err := open(ctx, field, sealed[field])
			if err != nil {
				return nil, err
			}
			if v == nil {
				continue
			}
			if n := plainNumber(*v); n != "" && !slices.Contains(out[field], n) {
				out[field] = append(out[field], n)
			}
		}
	}
	return out, nil
}

func plainNumber(v string) string {
	return strings.ToUpper(strings.Map(func(r rune) rune {
		if strings.ContainsRune(" .-\t\u00a0", r) {
			return -1
		}
		return r
	}, v))
}

// matchPeople compares the papers of two people.
func matchPeople(ctx context.Context, one, two []store.PersonProfilesRow) (same, differs []string, err error) {
	same, differs = []string{}, []string{}
	a, err := papersOf(ctx, one)
	if err != nil {
		return nil, nil, err
	}
	b, err := papersOf(ctx, two)
	if err != nil {
		return nil, nil, err
	}
	for _, field := range personPapers {
		switch {
		case len(a[field]) == 0 || len(b[field]) == 0:
		case slices.ContainsFunc(b[field], func(v string) bool { return slices.Contains(a[field], v) }):
			same = append(same, field)
		default:
			differs = append(differs, field)
		}
	}
	return same, differs, nil
}

// twoPeople reads the people two profiles are, for who may edit both and see their papers.
func (s *Service) twoPeople(ctx context.Context, id, other int64) (one, two []store.PersonProfilesRow, err error) {
	units := []int64{}
	for _, e := range []int64{id, other} {
		r, err := s.visible(ctx, e)
		if err != nil {
			return nil, nil, err
		}
		units = append(units, r.OrgUnitID)
	}
	if ok, err := s.mayRehire(ctx, units[0], units[1]); err != nil || !ok {
		return nil, nil, platform.OrErr(err, platform.ErrForbidden)
	}
	if one, err = store.PersonProfiles.Run(ctx, id); err != nil {
		return nil, nil, err
	}
	if two, err = store.PersonProfiles.Run(ctx, other); err != nil {
		return nil, nil, err
	}
	if one[0].PersonID == two[0].PersonID {
		return nil, nil, ErrPersonJoined
	}
	return one, two, nil
}

// MatchPerson compares two profiles before they are joined.
func (s *Service) MatchPerson(ctx context.Context, id, other int64) (PersonMatch, error) {
	var out PersonMatch
	err := platform.InTx(ctx, func(ctx context.Context) error {
		one, two, err := s.twoPeople(ctx, id, other)
		if err != nil {
			return err
		}
		l, err := s.leaving(ctx)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(two, func(p store.PersonProfilesRow) bool { return p.ID == other })
		out.FullName = two[i].FullName
		if out.Employee, err = s.job(ctx, two[i], l); err != nil {
			return err
		}
		if out.Same, out.Differs, err = matchPeople(ctx, one, two); err != nil {
			return err
		}
		out.DeductedTwice, out.DeductedOn, err = s.deductedTwice(ctx, one, two, l.today.Time)
		return err
	})
	return out, err
}

// deductedTwice tells whether closed payrolls paid in the month of a day took the personal deduction
// on both sides, and names those the actor may view.
func (s *Service) deductedTwice(ctx context.Context, one, two []store.PersonProfilesRow, day time.Time) (bool, []DeductedPayroll, error) {
	first := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
	on := []DeductedPayroll{}
	took := func(profiles []store.PersonProfilesRow) (found bool, err error) {
		rows, err := store.ClosedLinesPaid.Run(ctx, store.ClosedLinesPaidParams{Ids: idsOf(profiles),
			FromDate: pgtype.Date{Time: first, Valid: true}, ToDate: pgtype.Date{Time: first.AddDate(0, 1, -1), Valid: true}})
		if err != nil {
			return false, err
		}
		for _, r := range rows {
			if err := s.d.Audit.RecordFor(ctx, "hrm.payroll_lines_viewed", audit.Ref{Type: payrollType, ID: r.ID}, nil); err != nil {
				return false, err
			}
			line, err := openLine(ctx, r.Data)
			if err != nil {
				return false, err
			}
			if yes, _ := line.takes(vn.PersonalAllowances); !yes {
				continue
			}
			found = true
			if ok, err := s.d.Record.Can(ctx, payrollType, r.ID, record.View); err != nil {
				return false, err
			} else if ok && !slices.ContainsFunc(on, func(p DeductedPayroll) bool { return p.ID == r.ID }) {
				names, err := entityNames(ctx, r.LegalEntityID)
				if err != nil {
					return false, err
				}
				on = append(on, DeductedPayroll{ID: r.ID, Number: r.Number, LegalEntityName: names})
			}
		}
		return found, nil
	}
	a, err := took(one)
	if err != nil {
		return false, on[:0], err
	}
	b, err := took(two)
	if err != nil || !a || !b {
		return false, on[:0], err
	}
	return true, on, nil
}

func entityNames(ctx context.Context, ids ...int64) (string, error) {
	rows, err := store.OrgUnitNames.Run(ctx, ids)
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.Name
	}
	return strings.Join(out, ", "), err
}

func idsOf(profiles []store.PersonProfilesRow) []int64 {
	out := make([]int64, len(profiles))
	for i, p := range profiles {
		out[i] = p.ID
	}
	return out
}

// JoinPerson makes the people two profiles are one. Closed payrolls stay as they are.
func (s *Service) JoinPerson(ctx context.Context, id, other int64) error {
	return platform.InTx(ctx, func(ctx context.Context) error {
		if err := store.LockPeople.Run(ctx, []int64{id, other}); err != nil {
			return err
		}
		one, two, err := s.twoPeople(ctx, id, other)
		if err != nil {
			return err
		}
		same, differs, err := matchPeople(ctx, one, two)
		switch {
		case err != nil:
			return err
		case len(differs) > 0:
			return &platform.Error{Status: ErrPersonDiffers.Status, Code: ErrPersonDiffers.Code, Params: map[string]any{"fields": strings.Join(differs, ",")}}
		case len(same) == 0:
			return ErrPersonUnproven
		}
		// The one with the first profile stays.
		if two[0].PersonID < one[0].PersonID {
			one, two = two, one
		}
		// Jobs joined to one another before keep since when, whichever of them came first.
		now := joinedSince(two)
		if !now.Valid {
			now = pgtype.Timestamptz{Time: time.Now(), Valid: true}
		}
		for _, p := range two {
			at := p.JoinedAt
			if !at.Valid {
				at = now
			}
			if err := store.SetPerson.Run(ctx, store.SetPersonParams{ID: p.ID, PersonID: one[0].PersonID, JoinedAt: at}); err != nil {
				return err
			}
			if err := s.onlyJobThere(ctx, store.HrmEmployee{ID: p.ID, PersonID: one[0].PersonID, OrgUnitID: p.OrgUnitID, HireDate: p.HireDate, TerminationDate: p.TerminationDate}); err != nil {
				return err
			}
		}
		if err := store.DeletePerson.Run(ctx, two[0].PersonID); err != nil {
			return err
		}
		return s.recordPerson(ctx, "hrm.employee_joined", one, two)
	})
}

// SplitPerson takes a job joined by mistake apart from the person's others, with the profiles before
// and after it, unless a payroll closed since may stand on their being one.
func (s *Service) SplitPerson(ctx context.Context, id int64) error {
	return platform.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.visible(ctx, id); err != nil {
			return err
		}
		if err := store.LockPeople.Run(ctx, []int64{id}); err != nil {
			return err
		}
		all, err := store.PersonProfiles.Run(ctx, id)
		if err != nil {
			return err
		}
		units := make([]int64, len(all))
		for i, p := range all {
			units[i] = p.OrgUnitID
		}
		if ok, err := s.mayRehire(ctx, units[0], units[1:]...); err != nil || !ok {
			return platform.OrErr(err, platform.ErrForbidden)
		}
		own := chainOf(all, id)
		rest := besideChain(all, own)
		if len(rest) == 0 {
			return ErrPersonAlone
		}
		if slices.ContainsFunc(own, func(p store.PersonProfilesRow) bool {
			return p.UserID.Valid && slices.ContainsFunc(rest, func(o store.PersonProfilesRow) bool { return o.UserID == p.UserID })
		}) {
			return ErrPersonAccount
		}
		since := joinedSince(own)
		if !since.Valid {
			since = joinedSince(rest)
		}
		closed, err := store.PaidSince.Run(ctx, store.PaidSinceParams{Since: since, Ids: idsOf(all)})
		if err != nil {
			return err
		}
		if len(closed) > 0 {
			names, err := entityNames(ctx, closed...)
			if err != nil {
				return err
			}
			return &platform.Error{Status: ErrPersonPaid.Status, Code: ErrPersonPaid.Code, Params: map[string]any{"legal_entities": names}}
		}
		person, err := store.NewPerson.Run(ctx)
		if err != nil {
			return err
		}
		for _, p := range own {
			if err := store.SetPerson.Run(ctx, store.SetPersonParams{ID: p.ID, PersonID: person}); err != nil {
				return err
			}
		}
		if len(chainOf(rest, rest[0].ID)) == len(rest) {
			for _, p := range rest {
				if err := store.SetPerson.Run(ctx, store.SetPersonParams{ID: p.ID, PersonID: p.PersonID}); err != nil {
					return err
				}
			}
		}
		return s.recordPerson(ctx, "hrm.employee_split", own, rest)
	})
}

// joinedSince is when the first of profiles was joined to another job.
func joinedSince(profiles []store.PersonProfilesRow) (out pgtype.Timestamptz) {
	for _, p := range profiles {
		if p.JoinedAt.Valid && (!out.Valid || p.JoinedAt.Time.Before(out.Time)) {
			out = p.JoinedAt
		}
	}
	return out
}

// recordPerson audits on each side who the others are. Masked, as for a previous profile: who may
// view one may not be allowed to know of the other.
func (s *Service) recordPerson(ctx context.Context, action string, one, two []store.PersonProfilesRow) error {
	codes := func(ps []store.PersonProfilesRow) string {
		out := make([]string, len(ps))
		for i, p := range ps {
			out[i] = p.Code
		}
		return strings.Join(out, ", ")
	}
	for _, side := range []struct{ on, others []store.PersonProfilesRow }{{one, two}, {two, one}} {
		for _, p := range side.on {
			c := audit.Change{Field: "person", Old: nil, New: codes(side.others), Sensitive: true}
			if action == "hrm.employee_split" {
				c.Old, c.New = c.New, nil
			}
			if err := s.d.Audit.RecordChanges(ctx, action, audit.Ref{Type: employeeType, ID: p.ID}, []audit.Change{c}); err != nil {
				return err
			}
		}
	}
	return nil
}

// sameNumbers finds the profiles whose national ID is also on a profile of someone else, each with
// those. The numbers are compared in memory: no print of them is kept.
func sameNumbers(ctx context.Context, rows []store.NationalIDsRow) (map[int64][]store.NationalIDsRow, error) {
	by := map[string][]store.NationalIDsRow{}
	for _, r := range rows {
		v, err := open(ctx, "national_id", r.NationalID)
		if err != nil {
			return nil, err
		}
		if n := plainNumber(*v); n != "" {
			by[n] = append(by[n], r)
		}
	}
	out := map[int64][]store.NationalIDsRow{}
	for _, same := range by {
		for _, r := range same {
			for _, o := range same {
				if o.PersonID != r.PersonID {
					out[r.ID] = append(out[r.ID], o)
				}
			}
		}
	}
	return out, nil
}

// SameNationalID lists the profiles with the national ID of an employee that are not joined to them:
// those the actor may view, and how many more.
type SameNationalID struct {
	Employees []EmployeeRef `json:"employees" nullable:"false"`
	Hidden    int           `json:"hidden"`
}

func (s *Service) SameNationalID(ctx context.Context, id int64) (SameNationalID, error) {
	out := SameNationalID{Employees: []EmployeeRef{}}
	e, err := s.visible(ctx, id)
	if err != nil {
		return out, err
	}
	if err := s.require(ctx, PermSensitive, e.OrgUnitID); err != nil || e.NationalID == nil {
		return out, err
	}
	rows, err := store.NationalIDs.Run(ctx, store.NationalIDsParams{})
	if err != nil {
		return out, err
	}
	same, err := sameNumbers(ctx, rows)
	if err != nil {
		return out, err
	}
	for _, o := range same[id] {
		if ok, err := s.d.Record.Can(ctx, employeeType, o.ID, record.View); err != nil {
			return out, err
		} else if !ok {
			out.Hidden++
			continue
		}
		r, err := store.GetEmployee.Run(ctx, o.ID)
		if err != nil {
			return out, err
		}
		out.Employees = append(out.Employees, EmployeeRef{ID: r.ID, Code: r.Code, OrgUnitName: r.OrgUnitName})
	}
	return out, nil
}

// notJoined are the codes of the payroll's people who are also employed in its period on a profile
// with the same national ID, not joined to theirs: insurance and deductions would count twice.
func notJoined(ctx context.Context, p store.GetPayrollRow) ([]string, error) {
	people, err := store.PayrollPeople.Run(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	rows, err := store.NationalIDs.Run(ctx, store.NationalIDsParams{PeriodStart: p.PeriodStart, PeriodEnd: p.PeriodEnd})
	if err != nil {
		return nil, err
	}
	same, err := sameNumbers(ctx, rows)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, r := range rows {
		if len(same[r.ID]) > 0 && slices.Contains(people, r.ID) {
			out = append(out, r.Code)
		}
	}
	slices.Sort(out)
	return out, nil
}

func requireJoined(ctx context.Context, p store.GetPayrollRow) error {
	codes, err := notJoined(ctx, p)
	if err != nil || len(codes) == 0 {
		return err
	}
	return &platform.Error{Status: ErrNotJoined.Status, Code: ErrNotJoined.Code, Params: map[string]any{"employees": strings.Join(codes, ", ")}}
}
