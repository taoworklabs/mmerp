package hrm

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/core/dataio"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
	"github.com/taoworklabs/mmerp/internal/platform"
	"github.com/taoworklabs/mmerp/internal/shared/posting"
)

var (
	// Amounts rest on what nobody stated.
	ErrAssumptionsUnconfirmed = &platform.Error{Status: http.StatusConflict, Code: "assumptions_unconfirmed"}
	// The rules in force on the pay date do not add payments up; params: date.
	ErrSeparateUnsupported = &platform.Error{Status: http.StatusConflict, Code: "separate_payroll_unsupported"}
	// A separate payroll of so few people would tell the ledger's readers what each was paid; params: min.
	ErrPayrollTooFew = &platform.Error{Status: http.StatusConflict, Code: "separate_payroll_too_few"}
	// Amounts rest on a rule the law leaves open.
	ErrPolicyUnsettled = &platform.Error{Status: http.StatusConflict, Code: "policy_unsettled"}
)

// What a payroll pays: the period's work, once a period, or only what is entered on it.
const (
	payrollMonthly  = "monthly"
	payrollSeparate = "separate"
	// All that one person who left is owed for their last month, before its monthly payroll closes.
	payrollLeaving = "leaving"
)

const (
	linesAAD       = "hrm.payroll_lines.data"
	adjustmentsAAD = "hrm.payroll_adjustments.data"
	overAAD        = "hrm.payroll_over_withheld.data"
)

// payrollComputeArgs computes a draft payroll at the version it was asked for, as its requester.
type payrollComputeArgs struct {
	ID      int64 `json:"id"`
	Version int32 `json:"version"`
}

func (payrollComputeArgs) Kind() string { return "hrm.payroll_compute" }

func (payrollComputeArgs) Spec() platform.JobSpec {
	return platform.JobSpec{Product: "hrm", Class: platform.ClassWrite, Notify: true}
}

// The requester waits for it: a few quick retries.
func (payrollComputeArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 3} }

type payrollWorker struct {
	river.WorkerDefaults[payrollComputeArgs]
	s *Service
}

func (w *payrollWorker) Work(ctx context.Context, j *river.Job[payrollComputeArgs]) error {
	return w.s.computePayroll(ctx, j)
}

// adjustment is the encrypted part of an adjustment.
type adjustment struct {
	Amount int64  `json:"amount"`
	Reason string `json:"reason"`
}

// PayrollActions lists what the actor may do before picking a payroll: create.
func (s *Service) PayrollActions(ctx context.Context) ([]string, error) {
	out := []string{}
	edit, err := s.d.IAM.Scope(ctx, "hrm", PermPayrollEdit)
	if err != nil {
		return nil, err
	}
	// Creating computes, which reads salaries: both are needed at one same legal entity.
	salary, err := s.d.IAM.Scope(ctx, "hrm", PermSalaryView)
	both := edit.All && salary.Any() || salary.All && edit.Any() || slices.ContainsFunc(edit.Units, salary.Has)
	if both && platform.ProductGate(ctx, "hrm", platform.ClassWrite) == nil {
		out = append(out, "create")
	}
	return out, err
}

// CreatePayroll adds a draft payroll of a legal entity and queues its computation; a separate one
// has nothing to compute before something is entered on it.
func (s *Service) CreatePayroll(ctx context.Context, in NewPayroll) (PayrollJob, error) {
	var out PayrollJob
	p := store.GetPayrollRow{LegalEntityID: in.LegalEntityID, Kind: cmp.Or(in.Kind, payrollMonthly)}
	var err error
	switch p.Kind {
	case payrollMonthly:
		p.PeriodStart, p.PeriodEnd, err = platform.MonthPeriod(in.Month)
	case payrollLeaving:
		err = s.payLeaving(ctx, &p, in.EmployeeID)
	}
	if err != nil {
		return out, err
	}
	if in.PayDate == "" && p.Kind == payrollMonthly {
		at, err := calendarDate(ctx, p.LegalEntityID, p.PeriodStart.Time)
		if err != nil {
			return out, err
		}
		in.PayDate = deref(at)
	}
	if err := s.payOn(ctx, &p, in.PayDate); err != nil {
		return out, err
	}
	if err := s.checkLegalEntity(ctx, p.LegalEntityID); err != nil {
		return out, err
	}
	// Create checks the payroll permission; computing also reads salaries.
	if err := s.require(ctx, PermSalaryView, p.LegalEntityID); err != nil {
		return out, err
	}
	if err := afterOpening(ctx, p); err != nil {
		return out, err
	}
	// Fail now rather than in the job when a timesheet or a parameter is missing.
	b, err := s.readBasis(ctx, p)
	if err != nil {
		return out, err
	}
	err = platform.InTx(ctx, func(ctx context.Context) error {
		d, err := s.d.Record.Create(ctx, payrollType, record.Header{Date: b.date(), OrgUnitID: p.LegalEntityID, RequestID: in.RequestID, Fields: approvalFields(p)})
		out.ID = d.ID
		if err != nil || d.Reused {
			return err
		}
		if p.Kind == payrollLeaving {
			others, err := store.LeavingPaymentsOf.Run(ctx, store.LeavingPaymentsOfParams{EmployeeID: p.EmployeeID, PeriodStart: p.PeriodStart})
			if err != nil {
				return err
			}
			for _, o := range others {
				return ofPayrolls(ErrLeavingExists, []string{o.Number})
			}
		}
		if err := store.CreatePayroll.Run(ctx, store.CreatePayrollParams{ID: d.ID, Kind: p.Kind, PeriodStart: p.PeriodStart, PeriodEnd: p.PeriodEnd, PayDate: p.PayDate, EmployeeID: p.EmployeeID}); err != nil || b.separate() {
			return err
		}
		out.JobID, err = platform.Enqueue(ctx, payrollComputeArgs{ID: d.ID, Version: d.Version})
		return err
	})
	return out, err
}

// approvalFields are what an approval rule may ask of a payroll.
func approvalFields(p store.GetPayrollRow) map[string]string {
	return map[string]string{"kind": p.Kind}
}

func (s *Service) payrollKindOptions(ctx context.Context) ([]record.Option, error) {
	loc, err := s.locale(ctx)
	if err != nil {
		return nil, err
	}
	out := []record.Option{}
	for _, k := range []string{payrollMonthly, payrollSeparate, payrollLeaving} {
		out = append(out, record.Option{Value: k, Label: platform.Translate(loc, "hrm.payroll.kind."+k, nil)})
	}
	return out, nil
}

// payOn sets the pay date of a payroll. A monthly one is not paid before its period begins, since
// its days are worked by then, nor someone who leaves before their last day; the period of a separate
// one is the month it is paid in. Over a year after the period, or from today, is a slip of the
// keyboard.
func (s *Service) payOn(ctx context.Context, p *store.GetPayrollRow, v string) error {
	d := platform.NullDate(&v)
	if !d.Valid {
		return ErrPayDate
	}
	first, last := p.PeriodStart, p.PeriodEnd
	switch p.Kind {
	case payrollLeaving:
		e, err := store.GetEmployee.Run(ctx, p.EmployeeID.Int64)
		if err != nil {
			return err
		}
		if e.TerminationDate.Valid {
			first = e.TerminationDate
		}
	case payrollSeparate:
		today, err := s.d.Setting.Today(ctx)
		if err != nil {
			return err
		}
		last = today
		if p.PeriodStart, p.PeriodEnd, err = platform.MonthPeriod(v[:7]); err != nil {
			return err
		}
		first = p.PeriodStart
	}
	if !payable(d.Time, first.Time, last.Time) {
		return ErrPayDate
	}
	p.PayDate = d
	return nil
}

// RecomputePayroll queues a computation of a draft at the version the actor saw.
func (s *Service) RecomputePayroll(ctx context.Context, id int64, version int32) (int64, error) {
	p, d, err := s.editablePayroll(ctx, id, version)
	if err != nil {
		return 0, err
	}
	if err := s.require(ctx, PermSalaryView, p.LegalEntityID); err != nil {
		return 0, err
	}
	var job int64
	err = platform.InTx(ctx, func(ctx context.Context) (err error) {
		job, err = s.queueCompute(ctx, p, d.Version)
		return err
	})
	return job, err
}

// queueCompute queues the computation of a payroll at a version. A separate one with no entries has
// nothing to compute: it goes back to how it was created, and there is no job.
func (s *Service) queueCompute(ctx context.Context, p store.GetPayrollRow, version int32) (int64, error) {
	if p.Kind == payrollSeparate {
		entries, err := s.entries(ctx, p.ID)
		if err != nil {
			return 0, err
		}
		if len(entries) == 0 {
			h := record.Header{Date: *platform.DatePtr(p.PayDate), OrgUnitID: p.LegalEntityID, Fields: approvalFields(p)}
			if _, err := s.d.Record.Edit(ctx, record.Ref{Type: payrollType, ID: p.ID}, version, h); err != nil {
				return 0, err
			}
			if err := store.DeletePayrollLines.Run(ctx, p.ID); err != nil {
				return 0, err
			}
			return 0, store.ClearPayrollComputed.Run(ctx, p.ID)
		}
	}
	return platform.Enqueue(ctx, payrollComputeArgs{ID: p.ID, Version: version})
}

// editablePayroll reads a draft the actor may edit, at the version they saw.
func (s *Service) editablePayroll(ctx context.Context, id int64, version int32) (store.GetPayrollRow, record.Doc, error) {
	d, err := s.d.Record.Read(ctx, record.Ref{Type: payrollType, ID: id})
	if err != nil {
		return store.GetPayrollRow{}, d, err
	}
	p, err := store.GetPayroll.Run(ctx, id)
	if err != nil {
		return p, d, err
	}
	if ok, err := s.d.Record.Can(ctx, payrollType, id, record.Edit); err != nil || !ok {
		return p, d, platform.OrErr(err, platform.ErrForbidden)
	}
	switch {
	case d.Status != record.Draft:
		return p, d, record.ErrNotEditable
	case d.Version != version:
		return p, d, record.ErrVersionConflict
	}
	return p, d, nil
}

// computePayroll gathers the inputs and computes every employee's pay, in one transaction
// that also completes the job. It is an edit at the version asked for, so the total cost
// becomes the document's amount and a page showing the old figures is stale.
func (s *Service) computePayroll(ctx context.Context, j *river.Job[payrollComputeArgs]) error {
	ref := record.Ref{Type: payrollType, ID: j.Args.ID}
	return platform.InTx(ctx, func(ctx context.Context) error {
		// Checked before any salary is decrypted; record.Edit checks again under its locks.
		if ok, err := s.d.Record.Can(ctx, payrollType, ref.ID, record.Edit); err != nil || !ok {
			return platform.OrErr(err, platform.ErrForbidden)
		}
		p, err := store.GetPayroll.Run(ctx, ref.ID)
		if err != nil {
			return err
		}
		if err := s.require(ctx, PermSalaryView, p.LegalEntityID); err != nil {
			return err
		}
		b, err := s.readBasis(ctx, p)
		if err != nil {
			return err
		}
		in, last, err := s.payInputs(ctx, b, ref.ID)
		if err != nil {
			return err
		}
		entries, addsUpTo, err := s.tellEarlier(ctx, b, ref.ID, in)
		if err != nil {
			return err
		}
		count, err := s.tellEmployer(ctx, b, in, last)
		if err != nil {
			return err
		}
		res, why, err := vn.CalcWhy(b.policy, b.Rounding, in)
		if err != nil {
			return explain(err, entries)
		}
		var cost int64
		for i := range b.Employees {
			cost += res[i].Cost
		}
		more, err := s.linesOf(ctx, b.Settled)
		if err != nil {
			return err
		}
		for _, l := range more {
			cost += l.Cost
		}
		amount := &cost
		if p.Kind == payrollLeaving {
			amount = nil // the total is one person's pay
		}
		if _, err := s.d.Record.Edit(ctx, ref, j.Args.Version, record.Header{Date: b.date(), OrgUnitID: p.LegalEntityID, Amount: amount, Fields: approvalFields(p)}); err != nil {
			return err
		}
		if err := store.DeletePayrollLines.Run(ctx, ref.ID); err != nil {
			return err
		}
		lines := make([]payrollLine, len(in))
		for i, e := range b.Employees {
			lines[i] = payrollLine{Format: lineFormat, Input: in[i], Result: res[i], Why: decisions(why[i]), Running: runnings(why[i])}
			if entries != nil {
				lines[i].keep(entries[i])
			}
			if p.Kind == payrollLeaving {
				lines[i].Last = last[i]
			}
			raw, err := json.Marshal(lines[i])
			if err != nil {
				return err
			}
			if err := store.InsertPayrollLine.Run(ctx, store.InsertPayrollLineParams{PayrollID: ref.ID, EmployeeID: e.ID, OrgUnitID: e.OrgUnitID,
				Data: platform.Encrypt(ctx, linesAAD, raw)}); err != nil {
				return err
			}
		}
		src := store.InsertPayrollSourcesParams{PayrollID: ref.ID}
		// Those added up are no source to compare: only what they leave to these lines counts.
		for _, x := range slices.Concat(b.Sources, b.withOvertimeBefore(used(entries, lines))) {
			src.DocTypes, src.DocIds, src.Versions = append(src.DocTypes, x.DocType), append(src.DocIds, x.DocID), append(src.Versions, x.Version)
		}
		if err := store.DeletePayrollSources.Run(ctx, ref.ID); err != nil {
			return err
		}
		if err := store.InsertPayrollSources.Run(ctx, src); err != nil {
			return err
		}
		hash, err := b.hash()
		if err != nil {
			return err
		}
		if err := keepBundle(ctx, b.rules); err != nil {
			return err
		}
		policy, err := json.Marshal(b.rules.snapshot(b))
		if err != nil {
			return err
		}
		if err := store.SavePayrollResult.Run(ctx, store.SavePayrollResultParams{ID: ref.ID, InputsHash: hash, Policy: policy, Headcount: count, AddsUpTo: addsUpTo, Settled: b.settledIDs()}); err != nil {
			return err
		}
		if err := s.d.Audit.RecordFor(ctx, "hrm.payroll_computed", audit.Ref(ref), map[string]any{"employees": len(b.Employees), "sources": len(b.Sources)}); err != nil {
			return err
		}
		return platform.CompleteJob(ctx, j, nil)
	})
}

// sourcesChanged reports whether the payroll's sources differ from those it was computed from.
func (s *Service) sourcesChanged(ctx context.Context, p store.GetPayrollRow) (bool, error) {
	b, err := s.readBasis(ctx, p)
	if err != nil {
		// A timesheet cancelled since, for one, is a changed source; computing again says which.
		if e, ok := errors.AsType[*platform.Error](err); ok &&
			slices.Contains([]string{"payroll_timesheets_missing", errLegalParamMissing, errPolicyChangesWithinPeriod, ErrSeparateUnsupported.Code,
				ErrLeavingUnsupported.Code, ErrNotLeft.Code, ErrLeavingRehired.Code, ErrEntrySettled.Code, "payroll_period_closed"}, e.Code) {
			return true, nil
		}
		return false, err
	}
	hash, err := b.hash()
	if err != nil || !bytes.Equal(hash, p.InputsHash) {
		return true, err
	}
	if moved, err := insuranceMoved(ctx, b, p.ID); err != nil || moved {
		return moved, err
	}
	return ledgerMoved(ctx, b, p.ID)
}

// payrollBeforeSubmit sends only a payroll computed from its current sources.
func (s *Service) payrollBeforeSubmit(ctx context.Context, d record.Doc) error {
	p, err := store.GetPayroll.Run(ctx, d.ID)
	if err != nil {
		return err
	}
	if !p.ComputedAt.Valid {
		return ErrPayrollNotComputed
	}
	if err := checkOpened(ctx, p); err != nil {
		return err
	}
	if err := requireJoined(ctx, p); err != nil {
		return err
	}
	if changed, err := s.sourcesChanged(ctx, p); err != nil || changed {
		return platform.OrErr(err, ErrPayrollSourceChanged)
	}
	waiting, err := s.waitingUpdates(ctx, p)
	if err != nil {
		return err
	}
	if len(waiting) > 0 {
		return &platform.Error{Status: http.StatusConflict, Code: "policy_updates_waiting", Params: map[string]any{"count": len(waiting)}}
	}
	if err := s.requireAnswers(ctx, p); err != nil {
		return err
	}
	if err := s.requireMonths(ctx, p); err != nil {
		return err
	}
	if err := s.requireSettled(ctx, p); err != nil {
		return err
	}
	return requireEnough(ctx, p)
}

// requireEnough refuses a separate payroll of fewer people than one line of the ledger may cover, or
// than the monthly payroll of a smaller legal entity.
func requireEnough(ctx context.Context, p store.GetPayrollRow) error {
	if p.Kind != payrollSeparate {
		return nil
	}
	n, err := peopleOn(ctx, p.ID)
	if err != nil || n >= postingMinLines {
		return err
	}
	least := postingMinLines
	last, err := store.LatestPostedPayroll.Run(ctx, p.LegalEntityID)
	if err == nil {
		if least, err = peopleOn(ctx, last.ID); err != nil {
			return err
		}
		least = min(max(least, 1), postingMinLines)
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if n < least {
		return &platform.Error{Status: ErrPayrollTooFew.Status, Code: ErrPayrollTooFew.Code, Params: map[string]any{"min": least}}
	}
	return nil
}

// peopleOn counts the people of a payroll: someone on two profiles is one.
func peopleOn(ctx context.Context, payroll int64) (int, error) {
	ids, err := store.PayrollPeople.Run(ctx, payroll)
	if err != nil {
		return 0, err
	}
	rows, err := store.PeopleOf.Run(ctx, ids)
	people := map[int64]bool{}
	for _, r := range rows {
		people[r.Person] = true
	}
	return len(people), err
}

// requireSettled refuses a payroll whose amounts rest on something nobody stated, or on a rule the
// law leaves open: they were computed on trial, to be seen, not paid. How many people is for the
// payroll itself to say, to whom it may.
func (s *Service) requireSettled(ctx context.Context, p store.GetPayrollRow) error {
	rows, err := store.PayrollLines.Run(ctx, p.ID)
	if err != nil {
		return err
	}
	law, over, unadded := false, false, []string{}
	for _, r := range rows {
		l, err := openLine(ctx, r.Data)
		if err != nil {
			return err
		}
		for _, key := range l.open() {
			if ofHistory(key) {
				missing, err := s.missingMonths(ctx, p)
				return platform.OrErr(err, ofMonths(ErrHeadcountMissing, missing))
			}
			if !strings.Contains(key, "/") {
				return ErrAssumptionsUnconfirmed
			}
			law = true
		}
		over = over || slices.ContainsFunc(l.Running, func(r pay.Running) bool { return r.Review })
		for _, numbers := range l.Unadded {
			unadded = append(unadded, numbers...)
		}
	}
	switch {
	case law:
		return ErrPolicyUnsettled
	case len(unadded) > 0:
		return ofPayrolls(ErrPaymentNotAdded, unadded)
	case over:
		return ErrOverWithheld
	}
	return nil
}

// payrollTransition closes the period when a monthly payroll is posted and reopens it when the
// payroll holding it is cancelled; a separate one leaves the period as it is. It holds the legal entity's payroll lock FOR UPDATE, so
// no source changes until commit, and checks the sources again under it.
func (s *Service) payrollTransition(ctx context.Context, d record.Doc, from record.Status) error {
	posted, ok := payrollEffect(d, from)
	if !ok {
		return nil
	}
	p, err := store.GetPayroll.Run(ctx, d.ID)
	if err != nil {
		return err
	}
	le := p.LegalEntityID
	if err := store.EnsurePayrollLock.Run(ctx, le); err != nil {
		return err
	}
	if err := store.LockPayrollLock.Run(ctx, le); err != nil {
		return err
	}
	monthly := p.Kind == payrollMonthly
	var holder pgtype.Int8
	if monthly || p.Kind == payrollLeaving {
		if err := store.EnsurePayrollPeriod.Run(ctx, store.EnsurePayrollPeriodParams{LegalEntityID: le, PeriodStart: p.PeriodStart, PeriodEnd: p.PeriodEnd}); err != nil {
			return err
		}
		if holder, err = store.PostedPayroll.Run(ctx, store.PostedPayrollParams{LegalEntityID: le, PeriodStart: p.PeriodStart}); err != nil {
			return err
		}
	}
	ref := record.Ref{Type: payrollType, ID: d.ID}
	// Marks what it closed: the period, or one person's.
	set := func(id pgtype.Int8) error {
		switch {
		case p.Kind == payrollLeaving && id.Valid:
			return store.AddSettlement.Run(ctx, store.AddSettlementParams{EmployeeID: p.EmployeeID.Int64, PeriodStart: p.PeriodStart, PeriodEnd: p.PeriodEnd, LegalEntityID: le, PayrollID: d.ID})
		case p.Kind == payrollLeaving:
			return store.DeleteSettlement.Run(ctx, d.ID)
		case !monthly:
			return nil
		}
		return store.SetPostedPayroll.Run(ctx, store.SetPostedPayrollParams{LegalEntityID: le, PeriodStart: p.PeriodStart, PostedPayrollID: id})
	}
	if !posted {
		if monthly && holder.Int64 != d.ID {
			return ErrPayrollNotHolding
		}
		if !monthly && holder.Valid {
			// The monthly payroll has it in its ledger lines and left them out of its own.
			by, err := s.d.Record.Get(ctx, record.Ref{Type: payrollType, ID: holder.Int64})
			return platform.OrErr(err, ofPayrolls(ErrSettlementBooked, []string{by.Number}))
		}
		later, err := store.AddedUpBy.Run(ctx, d.ID)
		if err != nil {
			return err
		}
		if len(later) > 0 {
			return ofPayrolls(ErrAddedUp, later)
		}
		if err := set(pgtype.Int8{}); err != nil || p.Kind == payrollLeaving {
			return err
		}
		return s.d.Posting.Void(ctx, ref)
	}
	if holder.Valid {
		return ErrPayrollAlreadyPosted
	}
	if !p.ComputedAt.Valid {
		return ErrPayrollNotComputed
	}
	// Another legal entity may be closing a payroll of the same people, whose deductions count once, or
	// posting the contract that insures them.
	people, err := store.PayrollPeople.Run(ctx, d.ID)
	if err != nil {
		return err
	}
	if err := store.LockPersonProfiles.Run(ctx, people); err != nil {
		return err
	}
	if changed, err := s.sourcesChanged(ctx, p); err != nil || changed {
		return platform.OrErr(err, ErrPayrollSourceChanged)
	}
	if err := checkOpened(ctx, p); err != nil {
		return err
	}
	if err := requireJoined(ctx, p); err != nil {
		return err
	}
	// An answer may have changed while it waited for approval.
	if err := s.requireAnswers(ctx, p); err != nil {
		return err
	}
	// So may what an earlier month's people make of this one.
	if err := s.requireMonths(ctx, p); err != nil {
		return err
	}
	if err := s.requireSettled(ctx, p); err != nil {
		return err
	}
	if err := requireEnough(ctx, p); err != nil {
		return err
	}
	if p.Kind == payrollLeaving {
		// The ledger is not encrypted and this is one person's pay: it goes in with the monthly payroll.
		return set(pgtype.Int8{Int64: d.ID, Valid: true})
	}
	lines, err := s.payrollLines(ctx, d.ID)
	if err != nil {
		return err
	}
	more, err := s.linesOf(ctx, p.Settled)
	if err != nil {
		return err
	}
	lines = append(lines, more...)
	units, err := store.OrgUnitParents.Run(ctx, pgtype.Int8{Int64: le, Valid: true})
	if err != nil {
		return err
	}
	parent := make(map[int64]int64, len(units))
	for _, u := range units {
		parent[u.ID] = u.ParentID
	}
	if err := s.d.Posting.Record(ctx, ref, postingLines(le, parent, lines)); err != nil {
		return err
	}
	return set(pgtype.Int8{Int64: d.ID, Valid: true})
}

// postingMinLines is the fewest people one posting line may cover, so no line gives
// away the pay of one or two people.
const postingMinLines = 3

// postingLines sums the pay by org unit, and what is owed to the state by legal entity.
// Only people with something to post count. A unit with fewer than postingMinLines of
// them rolls into its parent, deepest first, up to the legal entity; if the legal entity
// is left with one or two, it takes in the smallest units kept until it has enough.
// parent maps each unit under le to its parent, as a tree; a unit missing from it rolls
// straight to le.
func postingLines(le int64, parent map[int64]int64, lines []PayrollLine) []posting.Line {
	kinds := []posting.Kind{posting.SalaryExpense, posting.EmployerInsuranceExpense, posting.SalaryPayable}
	type group struct {
		count int
		sums  map[posting.Kind]int64
	}
	groups := map[int64]*group{}
	get := func(unit int64) *group {
		if _, known := parent[unit]; !known && unit != le {
			unit = le
		}
		g := groups[unit]
		if g == nil {
			g = &group{sums: map[posting.Kind]int64{}}
			groups[unit] = g
		}
		return g
	}
	owed := map[posting.Kind]int64{}
	for _, l := range lines {
		g := get(l.OrgUnitID)
		if l.Gross != 0 || l.Net != 0 || l.Sum(pay.EmployerItem) != 0 {
			g.count++
		}
		g.sums[posting.SalaryExpense] += l.Gross
		g.sums[posting.EmployerInsuranceExpense] += l.Sum(pay.EmployerItem)
		g.sums[posting.SalaryPayable] += l.Net
		for _, i := range l.Items {
			switch i.Class {
			case pay.ContributionItem, pay.EmployerItem:
				owed[fundKind(i.Code)] += i.Amount
			case pay.TaxItem:
				owed[posting.PitPayable] += i.Amount
			}
		}
	}
	depth := func(unit int64) int {
		d := 0
		for u := unit; u != le && d <= len(parent); d++ {
			u = parent[u]
		}
		return d
	}
	// Every unit a share may pass through, deepest first, so a parent has every
	// child's share before it is judged.
	seen := map[int64]bool{le: true}
	for u := range maps.Keys(groups) {
		for ; !seen[u]; u = parent[u] {
			seen[u] = true
		}
	}
	units := slices.Collect(maps.Keys(seen))
	slices.SortFunc(units, func(a, b int64) int {
		return cmp.Or(cmp.Compare(depth(b), depth(a)), cmp.Compare(a, b))
	})
	merge := func(from, into *group) {
		into.count += from.count
		for k, v := range from.sums {
			into.sums[k] += v
		}
	}
	var kept []int64
	for _, u := range units {
		g := groups[u]
		if g == nil || u == le {
			continue
		}
		if g.count < postingMinLines {
			merge(g, get(parent[u]))
			continue
		}
		kept = append(kept, u)
	}
	if top := groups[le]; top != nil && top.count > 0 && top.count < postingMinLines {
		for top.count < postingMinLines && len(kept) > 0 {
			i := 0
			for j, u := range kept {
				if groups[u].count < groups[kept[i]].count {
					i = j
				}
			}
			merge(groups[kept[i]], top)
			kept = slices.Delete(kept, i, i+1)
		}
	}
	out := []posting.Line{}
	for _, u := range append(kept, le) {
		g := groups[u]
		if g == nil {
			continue
		}
		for _, k := range kinds {
			if g.sums[k] != 0 {
				out = append(out, posting.Line{Kind: k, OrgUnitID: u, Amount: g.sums[k]})
			}
		}
	}
	for _, k := range []posting.Kind{posting.SocialInsurancePayable, posting.HealthInsurancePayable, posting.UnemploymentInsurancePayable,
		posting.UnionFeePayable, posting.InsurancePayable, posting.PitPayable} {
		if owed[k] != 0 {
			out = append(out, posting.Line{Kind: k, OrgUnitID: le, Amount: owed[k]})
		}
	}
	return out
}

// fundKind is the ledger's name for what is owed to a fund; one it has no name for goes with
// insurance as a whole.
func fundKind(element string) posting.Kind {
	switch element {
	case vn.SocialInsurance, vn.AccidentInsurance: // one account for both
		return posting.SocialInsurancePayable
	case vn.HealthInsurance:
		return posting.HealthInsurancePayable
	case vn.UnemploymentInsurance:
		return posting.UnemploymentInsurancePayable
	case vn.UnionFee:
		return posting.UnionFeePayable
	}
	return posting.InsurancePayable
}

// payrollLines decrypts every employee's pay of a payroll, by employee code.
func (s *Service) payrollLines(ctx context.Context, id int64) ([]PayrollLine, error) {
	out, _, _, err := s.readLines(ctx, id)
	return out, err
}

// readLines is payrollLines with the stored lines and what they hold.
func (s *Service) readLines(ctx context.Context, id int64) ([]PayrollLine, []store.PayrollLinesRow, []payrollLine, error) {
	rows, err := store.PayrollLines.Run(ctx, id)
	out, read := make([]PayrollLine, len(rows)), make([]payrollLine, len(rows))
	for i, r := range rows {
		l, err := openLine(ctx, r.Data)
		if err != nil {
			return nil, nil, nil, err
		}
		read[i] = l
		out[i] = PayrollLine{EmployeeID: r.EmployeeID, EmployeeCode: r.Code, EmployeeName: r.FullName, OrgUnitID: r.OrgUnitID,
			StandardDays: l.Input.StandardDays, PaidDays: l.Result.PaidDays.String(), OvertimeHours: l.Result.OvertimeHours.String(),
			Warnings: l.Result.Warnings, Coverage: []LineCoverage{}, Amounts: l.Result.Amounts}
		if out[i].Warnings == nil {
			out[i].Warnings = []string{}
		}
	}
	return out, rows, read, err
}

// openLine decrypts one stored payroll line.
func openLine(ctx context.Context, data []byte) (payrollLine, error) {
	raw, err := platform.Decrypt(ctx, linesAAD, data)
	if err != nil {
		return payrollLine{}, err
	}
	return decodeLine(raw)
}

// adjustments decrypts the adjustments of a payroll.
func (s *Service) adjustments(ctx context.Context, id int64) ([]PayrollAdjustment, error) {
	rows, err := store.PayrollAdjustments.Run(ctx, id)
	out := make([]PayrollAdjustment, len(rows))
	for i, r := range rows {
		raw, err := platform.Decrypt(ctx, adjustmentsAAD, r.Data)
		if err != nil {
			return nil, err
		}
		var a adjustment
		if err := json.Unmarshal(raw, &a); err != nil {
			return nil, err
		}
		out[i] = PayrollAdjustment{EmployeeCode: r.Code, EmployeeName: r.FullName, PayrollAdjustmentInput: PayrollAdjustmentInput{
			EmployeeID: r.EmployeeID, Amount: a.Amount, SourcePeriod: (*platform.DatePtr(r.SourcePeriod))[:7], Reason: a.Reason}}
	}
	return out, err
}

// SetPayDate moves the pay date of a draft at the version the actor saw and queues a new
// computation, since tax goes by it; until it is done the payroll counts as not computed.
func (s *Service) SetPayDate(ctx context.Context, id int64, in PayDateUpdate) (int64, error) {
	var job int64
	err := platform.InTx(ctx, func(ctx context.Context) error {
		ref := record.Ref{Type: payrollType, ID: id}
		if _, err := s.d.Record.Read(ctx, ref); err != nil {
			return err
		}
		version, err := s.d.Record.Touch(ctx, ref, in.Version)
		if err != nil {
			return err
		}
		p, err := store.GetPayroll.Run(ctx, id)
		if err != nil {
			return err
		}
		// Computing reads salaries.
		if err := s.require(ctx, PermSalaryView, p.LegalEntityID); err != nil {
			return err
		}
		was := p.PayDate
		if err := s.payOn(ctx, &p, in.PayDate); err != nil {
			return err
		}
		if err := afterOpening(ctx, p); err != nil {
			return err
		}
		if p.Kind != payrollMonthly {
			// As on creation: rules that do not add payments up are refused now, not in the job.
			if _, err := s.readBasis(ctx, p); err != nil {
				return err
			}
		}
		if err := store.SetPayDate.Run(ctx, store.SetPayDateParams{ID: id, PayDate: p.PayDate, PeriodStart: p.PeriodStart, PeriodEnd: p.PeriodEnd}); err != nil {
			return err
		}
		if err := s.d.Audit.RecordChanges(ctx, "hrm.payroll_pay_date_changed", audit.Ref(ref), []audit.Change{
			{Field: "pay_date", Old: platform.DatePtr(was), New: platform.DatePtr(p.PayDate)},
		}); err != nil {
			return err
		}
		job, err = s.queueCompute(ctx, p, version)
		return err
	})
	return job, err
}

// SavePayrollAdjustments replaces the adjustments of a draft at the version the actor saw and
// queues a new computation; until it is done the payroll counts as not computed.
func (s *Service) SavePayrollAdjustments(ctx context.Context, id int64, in PayrollAdjustments) (int64, error) {
	var job int64
	err := platform.InTx(ctx, func(ctx context.Context) error {
		ref := record.Ref{Type: payrollType, ID: id}
		if _, err := s.d.Record.Read(ctx, ref); err != nil {
			return err
		}
		p, err := store.GetPayroll.Run(ctx, id)
		if err != nil {
			return err
		}
		if p.Kind == payrollSeparate {
			return ErrAdjustment
		}
		version, err := s.d.Record.Touch(ctx, ref, in.Version)
		if err != nil {
			return err
		}
		if err := s.require(ctx, PermSalaryView, p.LegalEntityID); err != nil {
			return err
		}
		before, err := s.adjustments(ctx, id)
		if err != nil {
			return err
		}
		if err := store.DeletePayrollAdjustments.Run(ctx, id); err != nil {
			return err
		}
		for _, a := range in.Items {
			if p.Kind == payrollLeaving && a.EmployeeID != p.EmployeeID.Int64 {
				return ErrAdjustment
			}
			start, _, err := platform.MonthPeriod(a.SourcePeriod)
			if err != nil || a.Amount == 0 || !start.Time.Before(p.PeriodStart.Time) {
				return ErrAdjustment
			}
			// Only an employee of the payroll's legal entity: their pay is read into it.
			e, err := store.GetEmployee.Run(ctx, a.EmployeeID)
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrAdjustment
			}
			if err != nil {
				return err
			}
			if le, err := s.d.IAM.LegalEntityOf(ctx, e.OrgUnitID); err != nil || le != p.LegalEntityID {
				return platform.OrErr(err, ErrAdjustment)
			}
			raw, err := json.Marshal(adjustment{Amount: a.Amount, Reason: a.Reason})
			if err != nil {
				return err
			}
			if err := store.InsertPayrollAdjustment.Run(ctx, store.InsertPayrollAdjustmentParams{PayrollID: id, EmployeeID: a.EmployeeID, SourcePeriod: start,
				Data: platform.Encrypt(ctx, adjustmentsAAD, raw)}); err != nil {
				return err
			}
		}
		if err := store.ClearPayrollComputed.Run(ctx, id); err != nil {
			return err
		}
		oldItems := make([]PayrollAdjustmentInput, len(before))
		for i, a := range before {
			oldItems[i] = a.PayrollAdjustmentInput
		}
		if err := s.d.Audit.RecordChanges(ctx, "hrm.payroll_adjusted", audit.Ref(ref), []audit.Change{
			{Field: "adjustments", Old: oldItems, New: in.Items, Sensitive: true},
		}); err != nil {
			return err
		}
		job, err = platform.Enqueue(ctx, payrollComputeArgs{ID: id, Version: version})
		return err
	})
	return job, err
}

// Payrolls lists the payrolls of the legal entities in the actor's scope, latest period first.
func (s *Service) Payrolls(ctx context.Context, f PayrollFilter) (PayrollList, error) {
	out := PayrollList{Items: []PayrollListItem{}}
	sc, err := s.d.IAM.DataScope(ctx, "hrm", PermPayrollView)
	if err != nil {
		return out, err
	}
	var start pgtype.Date
	if f.Month != "" {
		if start, _, err = platform.MonthPeriod(f.Month); err != nil {
			return out, err
		}
	}
	page, err := payrollList.Run(ctx, payrollQuery(sc, f, start))
	if err != nil {
		return out, err
	}
	out.Total = page.Total
	l, err := s.leaving(ctx)
	if err != nil {
		return out, err
	}
	for _, r := range page.Items {
		out.Items = append(out.Items, PayrollListItem{Employee: l.who(r.EmployeeID, r.EmployeeCode, r.EmployeeName, r.EmployeeUnitID, r.TerminationDate),
			ID: r.ID, Number: r.Number, Status: r.Status, Kind: r.Kind, LegalEntityID: r.LegalEntityID,
			LegalEntityName: r.LegalEntityName, PeriodStart: *platform.DatePtr(r.PeriodStart), PeriodEnd: *platform.DatePtr(r.PeriodEnd),
			PayDate: *platform.DatePtr(r.PayDate), ComputedAt: platform.Instant(r.ComputedAt)})
	}
	return out, nil
}

// Payroll returns a payroll with its department totals; one the actor may not view does not
// exist. Each employee's pay and the adjustments come only with hrm.salary.view, audited.
func (s *Service) Payroll(ctx context.Context, id int64) (Payroll, error) {
	var out Payroll
	err := platform.InTx(ctx, func(ctx context.Context) error {
		ref := record.Ref{Type: payrollType, ID: id}
		d, err := s.d.Record.Read(ctx, ref)
		if err != nil {
			return err
		}
		p, err := store.GetPayroll.Run(ctx, id)
		if err != nil {
			return err
		}
		actions, err := s.d.Record.Actions(ctx, d)
		if err != nil {
			return err
		}
		salary, err := s.allowed(ctx, PermSalaryView, p.LegalEntityID)
		if err != nil {
			return err
		}
		if salary && slices.Contains(actions, "edit") {
			actions = append(actions, "compute", "adjust")
		}
		out = Payroll{ID: id, Number: d.Number, Status: string(d.Status), Kind: p.Kind, Version: d.Version, LegalEntityID: p.LegalEntityID,
			LegalEntityName: p.LegalEntityName, PeriodStart: *platform.DatePtr(p.PeriodStart), PeriodEnd: *platform.DatePtr(p.PeriodEnd),
			PayDate: *platform.DatePtr(p.PayDate), ComputedAt: platform.Instant(p.ComputedAt), PolicyUpdates: []WaitingUpdate{},
			Settled: []SettledEmployee{}, NotJoined: []string{}, PaidSameMonth: []OtherPayroll{}, OpenQuestions: []OpenQuestion{}, OpenItems: []OpenItem{}, AllowedActions: actions}
		if err := s.ofLeaving(ctx, p, &out); err != nil {
			return err
		}
		// Where the rules add them up, as they do for every payroll beside the monthly one, there is nothing to warn of.
		if (d.Status == record.Draft || d.Status == record.PendingApproval) && !p.AddsUpTo.Valid && p.Kind == payrollMonthly {
			others, err := store.PaidSameMonth.Run(ctx, store.PaidSameMonthParams{LegalEntityID: p.LegalEntityID, PeriodStart: p.PeriodStart, PayDate: p.PayDate})
			if err != nil {
				return err
			}
			for _, o := range others {
				out.PaidSameMonth = append(out.PaidSameMonth, OtherPayroll{ID: o.ID, Number: o.Number, PeriodStart: *platform.DatePtr(o.PeriodStart)})
			}
			before, err := store.OpenedInMonth.Run(ctx, store.OpenedInMonthParams{LegalEntityID: p.LegalEntityID, PayDate: p.PayDate})
			if err != nil {
				return err
			}
			for _, o := range before {
				out.PaidSameMonth = append(out.PaidSameMonth, OtherPayroll{ID: o.ID, Number: o.Number, PeriodStart: *platform.DatePtr(o.Month)})
			}
		}
		if p.Kind == payrollMonthly && (d.Status == record.Draft || d.Status == record.PendingApproval) {
			if out.CalendarDate, err = calendarDate(ctx, p.LegalEntityID, p.PeriodStart.Time); err != nil {
				return err
			}
		}
		if d.Status == record.Draft || d.Status == record.PendingApproval {
			if out.OpenQuestions, err = s.openQuestions(ctx, p); err != nil {
				return err
			}
			switch err := requireOpening(ctx, p); {
			case errors.Is(err, ErrOpeningMissing):
				out.OpeningMissing = true
			case err != nil:
				return err
			}
			if salary {
				if out.NotJoined, err = notJoined(ctx, p); err != nil {
					return err
				}
			}
		}
		if p.ComputedAt.Valid && (d.Status == record.Draft || d.Status == record.PendingApproval) {
			if out.SourcesChanged, err = s.sourcesChanged(ctx, p); err != nil {
				return err
			}
			if d.Status == record.Draft && !out.SourcesChanged {
				if out.PolicyUpdates, err = s.waitingUpdates(ctx, p); err != nil {
					return err
				}
			}
		}
		lines, rows, read, err := s.readLines(ctx, id)
		if err != nil {
			return err
		}
		why, err := s.reasonsOf(ctx, p.Policy)
		if err != nil {
			return err
		}
		sensitive, err := s.allowed(ctx, PermSensitive, p.LegalEntityID)
		if err != nil {
			return err
		}
		if d.Status == record.Draft || d.Status == record.PendingApproval {
			out.OpenItems = why.openItems(rows, read, salary, sensitive)
		}
		if out.LegalEntity, err = s.entityStanding(ctx, p, d.Status, why, read, salary, sensitive); err != nil {
			return err
		}
		booked := lines
		if !salary {
			// The ledger has those paid as they left: without them here, the difference is their pay.
			more, err := s.linesOf(ctx, p.Settled)
			if err != nil {
				return err
			}
			booked = append(booked, more...)
		}
		if out.Totals, err = payrollTotals(ctx, booked); err != nil {
			return err
		}
		names, err := elementNames(p.Policy)
		if err != nil {
			return err
		}
		loc, err := s.locale(ctx)
		if err != nil {
			return err
		}
		if !salary {
			for i := range out.Totals {
				out.Totals[i].Amounts = withoutPay(out.Totals[i].Amounts)
			}
		}
		if p.Kind == payrollLeaving && !salary {
			out.Totals, out.OpenItems = []PayrollTotal{}, []OpenItem{} // one person's
		}
		out.Columns = payColumns(withEntryNames(names, read...), loc, amountsOf(out.Totals)...)
		if !salary {
			return nil
		}
		for i := range lines {
			lines[i].Coverage, lines[i].Warnings = why.coverage(read[i], sensitive), why.warnings(read[i], lines[i].Warnings, sensitive)
		}
		if err := s.d.Audit.RecordFor(ctx, "hrm.payroll_lines_viewed", audit.Ref(ref), nil); err != nil {
			return err
		}
		out.Lines = lines
		if out.OverWithheld, err = overWithheldOf(ctx, id, why, rows, read); err != nil {
			return err
		}
		if d.Status == record.Draft || d.Status == record.PendingApproval {
			out.Unadded = unaddedOf(rows, read)
		}
		if d.Status == record.Posted {
			if out.PaidOnOtherFacts, err = s.paidOnOtherFacts(ctx, p, rows, read, sensitive); err != nil {
				return err
			}
		}
		if out.Adjustments, err = s.adjustments(ctx, id); err != nil {
			return err
		}
		if out.Entries, err = s.entries(ctx, id); err != nil {
			return err
		}
		// Under the name it was computed with, like the lines.
		computed := withEntryNames(map[string]map[string]string{}, read...)
		for i, x := range out.Entries {
			if n := computed[vn.EntryCode(x.ComponentID)]; n != nil && p.ComputedAt.Valid {
				out.Entries[i].ComponentName = nameIn(n, loc)
			}
		}
		if p.Kind == payrollSeparate && (d.Status == record.Draft || d.Status == record.PendingApproval) {
			out.Leaving, err = s.leavingUnpaid(ctx, p.LegalEntityID, out.Entries)
		}
		return err
	})
	return out, err
}

// leavingUnpaid finds who of those entered on a separate payroll left in a month not closed yet, as
// far as the actor may know: entering their allowance here would pay it twice.
func (s *Service) leavingUnpaid(ctx context.Context, entity int64, entries []PayrollEntry) ([]LeavingEmployee, error) {
	var ids []int64
	for _, x := range entries {
		ids = append(ids, x.EmployeeID)
	}
	slices.Sort(ids)
	ids = slices.Compact(ids)
	l, err := s.leaving(ctx)
	if err != nil {
		return nil, err
	}
	earlier, err := store.ProfilesBefore.Run(ctx, ids)
	if err != nil {
		return nil, err
	}
	rows, err := store.LeftUnpaid.Run(ctx, store.LeftUnpaidParams{Ids: ids, Earlier: earlier, LegalEntityID: entity})
	out := []LeavingEmployee{}
	for _, r := range rows {
		if day := l.date(r.OrgUnitID, r.TerminationDate); day != nil {
			out = append(out, LeavingEmployee{EmployeeID: r.ID, EmployeeCode: r.Code, EmployeeName: r.FullName, LastDay: *day})
		}
	}
	return out, err
}

// payrollTotals sums the decrypted lines by department, in department id order.
func payrollTotals(ctx context.Context, lines []PayrollLine) ([]PayrollTotal, error) {
	byUnit := map[int64]*PayrollTotal{}
	for _, l := range lines {
		t, ok := byUnit[l.OrgUnitID]
		if !ok {
			t = &PayrollTotal{OrgUnitID: l.OrgUnitID, Amounts: pay.NewAmounts([]pay.PayItem{})}
			byUnit[l.OrgUnitID] = t
		}
		t.Employees++
		t.Amounts = t.Plus(l.Amounts)
	}
	out := []PayrollTotal{}
	for _, k := range slices.Sorted(maps.Keys(byUnit)) {
		out = append(out, *byUnit[k])
	}
	ids := make([]int64, len(out))
	for i, t := range out {
		ids[i] = t.OrgUnitID
	}
	names, err := store.OrgUnitNames.Run(ctx, ids)
	for i := range out {
		for _, n := range names {
			if n.ID == out[i].OrgUnitID {
				out[i].OrgUnitName = n.Name
			}
		}
	}
	return out, err
}

func amountsOf(totals []PayrollTotal) []pay.Amounts {
	out := make([]pay.Amounts, len(totals))
	for i, t := range totals {
		out[i] = t.Amounts
	}
	return out
}

func deletePayroll(ctx context.Context, id int64) error {
	return store.DeletePayroll.Run(ctx, id)
}

// exportablePayroll reads the params of a payroll export the actor may run: it needs
// hrm.salary.view.
func (s *Service) exportablePayroll(ctx context.Context, params json.RawMessage) (store.GetPayrollRow, error) {
	var in PayrollParams
	if err := json.Unmarshal(params, &in); err != nil || in.PayrollID == 0 {
		return store.GetPayrollRow{}, dataio.ErrInvalidParams
	}
	// Export is refined by the salary permission; the requester named the payroll, so one
	// they may not export is a permission error.
	if ok, err := s.d.Record.Can(ctx, payrollType, in.PayrollID, record.Export); err != nil || !ok {
		return store.GetPayrollRow{}, platform.OrErr(err, platform.ErrForbidden)
	}
	return store.GetPayroll.Run(ctx, in.PayrollID)
}

// exportPayroll writes one row per employee with every amount, department by department,
// each followed by its total, then the grand total.
func (s *Service) exportPayroll(ctx context.Context, params json.RawMessage) (dataio.Sheet, error) {
	p, err := s.exportablePayroll(ctx, params)
	if err != nil {
		return dataio.Sheet{}, err
	}
	if !p.ComputedAt.Valid {
		return dataio.Sheet{}, ErrPayrollNotComputed
	}
	d, err := s.d.Record.Get(ctx, record.Ref{Type: payrollType, ID: p.ID})
	if err != nil {
		return dataio.Sheet{}, err
	}
	loc, err := s.locale(ctx)
	if err != nil {
		return dataio.Sheet{}, err
	}
	tr := func(k string, params map[string]any) string {
		return platform.Translate(loc, "hrm.export.payroll."+k, params)
	}
	lines, _, read, err := s.readLines(ctx, p.ID)
	if err != nil {
		return dataio.Sheet{}, err
	}
	why, err := s.reasonsOf(ctx, p.Policy)
	if err != nil {
		return dataio.Sheet{}, err
	}
	totals, err := payrollTotals(ctx, lines)
	if err != nil {
		return dataio.Sheet{}, err
	}
	names, err := elementNames(p.Policy)
	if err != nil {
		return dataio.Sheet{}, err
	}
	titles, cells := exportColumns(payColumns(withEntryNames(names, read...), loc, amountsOf(totals)...), tr)
	// A separate payroll knows no attendance.
	head, attendance := []string{tr("code", nil), tr("name", nil), tr("org_unit", nil)}, func(cells ...any) []any { return cells }
	if p.Kind == payrollSeparate {
		attendance = func(...any) []any { return nil }
	} else {
		head = append(head, tr("standard_days", nil), tr("paid_days", nil), tr("overtime_hours", nil))
	}
	header := slices.Concat(head, titles)
	// A column of its own for contributions not simply paid, when anyone has one. A file goes from
	// hand to hand: it never tells what an employee stated, whoever made it.
	explained := slices.ContainsFunc(read, func(l payrollLine) bool { return len(why.coverage(l, false)) > 0 })
	if explained {
		header = append(header, tr("coverage", nil))
	}
	note := func(l payrollLine) string {
		var out []string
		for _, c := range why.coverage(l, false) {
			s := c.Name + ": " + tr("coverage."+c.Coverage, nil)
			if c.Open {
				s = c.Name + ": " + tr("coverage.open", nil)
			}
			if c.Reason != nil {
				s += " (" + *c.Reason + ")"
			}
			out = append(out, s)
		}
		return strings.Join(out, "; ")
	}
	var rows [][]any
	var all pay.Amounts
	for _, t := range totals {
		for i, l := range lines {
			if l.OrgUnitID != t.OrgUnitID {
				continue
			}
			paid, _ := record.ParseNumber(l.PaidDays)
			hours, _ := record.ParseNumber(l.OvertimeHours)
			rows = append(rows, slices.Concat([]any{l.EmployeeCode, l.EmployeeName, t.OrgUnitName}, attendance(int64(l.StandardDays), paid, hours), cells(l.Amounts)))
			if explained {
				rows[len(rows)-1] = append(rows[len(rows)-1], note(read[i]))
			}
		}
		rows = append(rows, slices.Concat([]any{"", tr("org_unit_total", map[string]any{"name": t.OrgUnitName}), t.OrgUnitName}, attendance("", "", ""), cells(t.Amounts)))
		all = all.Plus(t.Amounts)
	}
	rows = append(rows, slices.Concat([]any{"", tr("total", nil), ""}, attendance("", "", ""), cells(all)))
	return dataio.Sheet{Name: d.Number, Header: header, Rows: rows}, nil
}
