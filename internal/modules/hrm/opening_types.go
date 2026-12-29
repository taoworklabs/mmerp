package hrm

import (
	"github.com/taoworklabs/mmerp/internal/modules/hrm/internal/store"
	"github.com/taoworklabs/mmerp/internal/platform"
	"github.com/taoworklabs/mmerp/internal/platform/data"
)

// NewOpening starts a legal entity's opening figures.
type NewOpening struct {
	RequestID     string `json:"request_id,omitempty" format:"uuid" doc:"Generated once per form: sending it again returns the first document"`
	LegalEntityID int64  `json:"legal_entity_id"`
	FirstMonth    string `json:"first_month" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" doc:"The first period paid by a payroll in mmerp, YYYY-MM"`
	NothingPaid   bool   `json:"nothing_paid" doc:"Nobody was paid in the year before it"`
}

// OpeningUpdate replaces them on a draft; nothing_paid drops the pay on it.
type OpeningUpdate struct {
	Version     int32  `json:"version"`
	FirstMonth  string `json:"first_month" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$"`
	NothingPaid bool   `json:"nothing_paid"`
}

// Opening is what a legal entity paid before it used mmerp, in the year it starts.
type Opening struct {
	ID              int64  `json:"id"`
	Number          string `json:"number"`
	Status          string `json:"status" enum:"draft,pending_approval,posted,cancelled"`
	Version         int32  `json:"version"`
	LegalEntityID   int64  `json:"legal_entity_id"`
	LegalEntityName string `json:"legal_entity_name"`
	FirstMonth      string `json:"first_month" doc:"YYYY-MM"`
	NothingPaid     bool   `json:"nothing_paid"`
	// Null without hrm.salary.view.
	Pays     []OpeningPay     `json:"pays"`
	People   []OpeningPerson  `json:"people"`
	Warnings []OpeningWarning `json:"warnings"`
	// edit, delete, submit, withdraw, cancel, import.
	AllowedActions []string `json:"allowed_actions" nullable:"false"`
}

// OpeningPay is what someone was paid in a calendar month, of one tax class.
type OpeningPay struct {
	Employee PersonRef `json:"employee"`
	Month    string    `json:"month" doc:"YYYY-MM, when the money was handed over"`
	Class    string    `json:"class" enum:"progressive,flat,non_resident"`
	OpenedAmounts
	TaxDue *int64 `json:"tax_due" doc:"What the policy gives, where the tax withheld is not that"`
}

// OpeningPerson is what else is carried over of someone.
type OpeningPerson struct {
	Employee      PersonRef `json:"employee"`
	InsuredSalary int64     `json:"insured_salary" doc:"Of the month before the first period; 0: not insured"`
	OvertimeHours string    `json:"overtime_hours" doc:"Of the year, before the first period"`
}

// OpeningWarning is something to look at: not_paid, someone employed before the first period without
// any pay.
type OpeningWarning struct {
	Code     string    `json:"code" enum:"not_paid"`
	Employee PersonRef `json:"employee"`
}

type OpeningListItem struct {
	ID              int64  `json:"id"`
	Number          string `json:"number"`
	Status          string `json:"status" enum:"draft,pending_approval,posted,cancelled"`
	LegalEntityID   int64  `json:"legal_entity_id"`
	LegalEntityName string `json:"legal_entity_name"`
	FirstMonth      string `json:"first_month"`
	NothingPaid     bool   `json:"nothing_paid"`
}

type OpeningList struct {
	Items []OpeningListItem `json:"items" nullable:"false"`
	Total int64             `json:"total"`
	// create, when the actor may start opening figures somewhere.
	AllowedActions []string `json:"allowed_actions" nullable:"false"`
}

type OpeningFilter struct {
	LegalEntityID int64  `query:"legal_entity_id"`
	Status        string `query:"status" enum:"draft,pending_approval,posted,cancelled"`
	platform.Paging
}

// OpeningParams names the opening figures of an import or an export, at the version its reader saw.
type OpeningParams struct {
	OpeningID int64 `json:"opening_id"`
	Version   int32 `json:"version"`
}

var openingList = data.Register(data.List[store.OpeningListBaseRow]{
	Name:     "hrm.OpeningList",
	Base:     store.OpeningListBase,
	Scope:    data.ByColumn("legal_entity_id"),
	Default:  []data.Order{data.Asc("legal_entity_name"), data.Desc("first_period")},
	Tiebreak: data.Desc("id"),
})

func openingQuery(sc data.Scope, f OpeningFilter) data.Query {
	return data.Query{
		Scope: sc, Paging: f.Paging,
		Where: data.And(
			data.When(f.Status != "", data.Eq("status", f.Status)),
			data.When(f.LegalEntityID != 0, data.Eq("legal_entity_id", f.LegalEntityID)),
		),
	}
}
