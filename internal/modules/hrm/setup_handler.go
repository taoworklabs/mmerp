package hrm

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type calendarInput struct {
	LegalEntity int64 `path:"legal_entity"`
	Year        int   `query:"year" minimum:"2000" maximum:"2100" required:"true"`
}

type calendarOutput struct{ Body WorkCalendar }

type workWeekInput struct {
	LegalEntity   int64  `path:"legal_entity"`
	EffectiveFrom string `path:"effective_from" format:"date"`
	Body          struct {
		OffDays []int `json:"off_days" nullable:"false" maxItems:"7"`
	}
}

type workWeekRefInput struct {
	LegalEntity   int64  `path:"legal_entity"`
	EffectiveFrom string `path:"effective_from" format:"date"`
}

type holidayInput struct {
	LegalEntity int64  `path:"legal_entity"`
	Date        string `path:"date" format:"date"`
	Body        struct {
		Name string `json:"name" minLength:"1" maxLength:"200"`
	}
}

type holidayRefInput struct {
	LegalEntity int64  `path:"legal_entity"`
	Date        string `path:"date" format:"date"`
}

type payCalendarOutput struct{ Body PayCalendar }

type payPeriodRefInput struct {
	LegalEntity int64  `path:"legal_entity"`
	Month       string `path:"month" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" doc:"A period, YYYY-MM"`
}

type payDayRuleInput struct {
	LegalEntity int64  `path:"legal_entity"`
	Month       string `path:"month" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" doc:"A period, YYYY-MM"`
	Body        PayDayRuleInput
}

type payDayInput struct {
	LegalEntity int64  `path:"legal_entity"`
	Month       string `path:"month" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" doc:"A period, YYYY-MM"`
	Body        PayDayInput
}

type payDateSuggestionOutput struct{ Body PayDateSuggestion }

func registerPayCalendarHandlers(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{OperationID: "get-pay-calendar", Method: http.MethodGet, Path: "/hrm/pay-calendars/{legal_entity}",
		Description: "When the periods of a year are paid. Needs hrm.payroll.view at the legal entity; allowed_actions has manage with hrm.calendar.manage."},
		func(ctx context.Context, in *calendarInput) (*payCalendarOutput, error) {
			c, err := s.PayCalendar(ctx, in.LegalEntity, in.Year)
			return &payCalendarOutput{Body: c}, err
		})
	huma.Register(api, huma.Operation{OperationID: "suggest-pay-date", Method: http.MethodGet, Path: "/hrm/pay-calendars/{legal_entity}/periods/{month}/pay-date",
		Description: "The pay date to start the monthly payroll of a period with."},
		func(ctx context.Context, in *payPeriodRefInput) (*payDateSuggestionOutput, error) {
			d, err := s.SuggestPayDate(ctx, in.LegalEntity, in.Month)
			return &payDateSuggestionOutput{Body: d}, err
		})
	huma.Register(api, huma.Operation{OperationID: "save-pay-day-rule", Method: http.MethodPut, Path: "/hrm/pay-calendars/{legal_entity}/rules/{month}", DefaultStatus: http.StatusNoContent,
		Description: "Sets the rule from a period on. Payrolls keep their pay dates."},
		func(ctx context.Context, in *payDayRuleInput) (*struct{}, error) {
			return nil, s.SavePayDayRule(ctx, in.LegalEntity, in.Month, in.Body)
		})
	huma.Register(api, huma.Operation{OperationID: "delete-pay-day-rule", Method: http.MethodDelete, Path: "/hrm/pay-calendars/{legal_entity}/rules/{month}", DefaultStatus: http.StatusNoContent},
		func(ctx context.Context, in *payPeriodRefInput) (*struct{}, error) {
			return nil, s.DeletePayDayRule(ctx, in.LegalEntity, in.Month)
		})
	huma.Register(api, huma.Operation{OperationID: "save-pay-day", Method: http.MethodPut, Path: "/hrm/pay-calendars/{legal_entity}/periods/{month}", DefaultStatus: http.StatusNoContent,
		Description: "Sets the day one period is paid on. Errors: invalid_pay_date."},
		func(ctx context.Context, in *payDayInput) (*struct{}, error) {
			return nil, s.SavePayDay(ctx, in.LegalEntity, in.Month, in.Body)
		})
	huma.Register(api, huma.Operation{OperationID: "delete-pay-day", Method: http.MethodDelete, Path: "/hrm/pay-calendars/{legal_entity}/periods/{month}", DefaultStatus: http.StatusNoContent,
		Description: "Gives the period back to the rule."},
		func(ctx context.Context, in *payPeriodRefInput) (*struct{}, error) {
			return nil, s.DeletePayDay(ctx, in.LegalEntity, in.Month)
		})
}

func registerSetupHandlers(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{OperationID: "get-work-calendar", Method: http.MethodGet, Path: "/hrm/calendars/{legal_entity}",
		Description: "Weekly days off by version and the holidays of a year; allowed_actions has manage."},
		func(ctx context.Context, in *calendarInput) (*calendarOutput, error) {
			c, err := s.WorkCalendar(ctx, in.LegalEntity, in.Year)
			return &calendarOutput{Body: c}, err
		})
	huma.Register(api, huma.Operation{OperationID: "save-work-week", Method: http.MethodPut, Path: "/hrm/calendars/{legal_entity}/weeks/{effective_from}", DefaultStatus: http.StatusNoContent},
		func(ctx context.Context, in *workWeekInput) (*struct{}, error) {
			return nil, s.SaveWorkWeek(ctx, in.LegalEntity, WorkWeek{EffectiveFrom: in.EffectiveFrom, OffDays: in.Body.OffDays})
		})
	huma.Register(api, huma.Operation{OperationID: "delete-work-week", Method: http.MethodDelete, Path: "/hrm/calendars/{legal_entity}/weeks/{effective_from}", DefaultStatus: http.StatusNoContent},
		func(ctx context.Context, in *workWeekRefInput) (*struct{}, error) {
			return nil, s.DeleteWorkWeek(ctx, in.LegalEntity, in.EffectiveFrom)
		})
	huma.Register(api, huma.Operation{OperationID: "save-holiday", Method: http.MethodPut, Path: "/hrm/calendars/{legal_entity}/holidays/{date}", DefaultStatus: http.StatusNoContent},
		func(ctx context.Context, in *holidayInput) (*struct{}, error) {
			return nil, s.SaveHoliday(ctx, in.LegalEntity, Holiday{Date: in.Date, Name: in.Body.Name})
		})
	huma.Register(api, huma.Operation{OperationID: "delete-holiday", Method: http.MethodDelete, Path: "/hrm/calendars/{legal_entity}/holidays/{date}", DefaultStatus: http.StatusNoContent},
		func(ctx context.Context, in *holidayRefInput) (*struct{}, error) {
			return nil, s.DeleteHoliday(ctx, in.LegalEntity, in.Date)
		})
}
