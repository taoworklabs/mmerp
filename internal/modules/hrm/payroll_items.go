package hrm

import (
	"cmp"
	"encoding/json"
	"maps"
	"slices"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn"
	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

// lineFormat is the shape of payrollLine; a stored line without one is the first, a field per fund.
const lineFormat = 2

// payrollLine is what a payroll line keeps, encrypted: the inputs read and the result.
type payrollLine struct {
	Format int          `json:"format"`
	Input  vn.PayInput  `json:"input"`
	Result vn.PayResult `json:"result"`
	// Why each element is what it is; none on a line from before it was kept.
	Why []decision `json:"why,omitempty"`
	// Where the windows stand that its rules add payments up in: what later payrolls read.
	Running []pay.Running `json:"running,omitempty"`
	// The closed payrolls of such a window that kept nothing to add, by window.
	Unadded map[string][]string `json:"unadded,omitempty"`
	// What was paid before, as far as a rule may ask it.
	Earlier map[string]string `json:"earlier,omitempty"`
	// On a leaving payment, the last day under the kind of contract the month goes by: the monthly
	// payroll counts them among the legal entity's people.
	Last string `json:"last,omitempty"`
}

// decodeLine reads a stored line of any format.
func decodeLine(raw []byte) (payrollLine, error) {
	var l payrollLine
	var probe struct {
		Format int `json:"format"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return l, err
	}
	if probe.Format == lineFormat {
		return l, json.Unmarshal(raw, &l)
	}
	var old struct {
		Input  vn.PayInput `json:"input"`
		Result struct {
			vn.AmountsV1
			PaidDays      decimal.Decimal `json:"paid_days"`
			OvertimeHours decimal.Decimal `json:"overtime_hours"`
			Warnings      []string        `json:"warnings"`
		} `json:"result"`
	}
	err := json.Unmarshal(raw, &old)
	return payrollLine{Format: lineFormat, Input: old.Input, Result: vn.PayResult{Amounts: old.Result.Amounts(),
		PaidDays: old.Result.PaidDays, OvertimeHours: old.Result.OvertimeHours, Warnings: old.Result.Warnings}}, err
}

// payColumns are the items of a payroll, each once, in the order the calculation gives them;
// names in locale for those the app has no word of its own for. What was entered follows the
// adjustments, whoever has it: most lines have none.
func payColumns(names map[string]map[string]string, locale string, amounts ...pay.Amounts) []PayColumn {
	out := []PayColumn{}
	for _, a := range amounts {
		for _, i := range a.Items {
			if slices.ContainsFunc(out, func(c PayColumn) bool { return c.Code == i.Code && c.Class == i.Class }) {
				continue
			}
			c := PayColumn{Code: i.Code, Class: i.Class}
			if n := names[i.Code]; n != nil {
				c.Name = new(nameIn(n, locale))
			}
			at := len(out)
			if vn.IsEntry(i.Code) {
				for j, o := range out {
					if o.Code == vn.Adjustment || vn.IsEntry(o.Code) {
						at = j + 1
					}
				}
			}
			out = slices.Insert(out, at, c)
		}
	}
	return out
}

// nameIn is the name in locale, else in English, else in whatever language comes first.
func nameIn(names map[string]string, locale string) string {
	first := ""
	for _, k := range slices.Sorted(maps.Keys(names)) {
		first = cmp.Or(first, names[k])
	}
	return cmp.Or(names[locale], names["en"], first)
}

// exportColumns are the money columns of the export: the items in their order, with gross
// after the first run of earnings, net before what the employer pays, cost after it.
func exportColumns(columns []PayColumn, tr func(key string, params map[string]any) string) (titles []string, cells func(pay.Amounts) []any) {
	var values []func(pay.Amounts) int64
	add := func(title string, v func(pay.Amounts) int64) {
		titles, values = append(titles, title), append(values, v)
	}
	gross := func() { add(tr("gross", nil), func(a pay.Amounts) int64 { return a.Gross }) }
	net := func() { add(tr("net", nil), func(a pay.Amounts) int64 { return a.Net }) }
	cost := func() { add(tr("cost", nil), func(a pay.Amounts) int64 { return a.Cost }) }
	earnings := true
	onTop := slices.IndexFunc(columns, func(c PayColumn) bool { return c.Class == pay.EmployerItem })
	lastOnTop := -1
	for i, c := range columns {
		if c.Class == pay.EmployerItem {
			lastOnTop = i
		}
	}
	for i, c := range columns {
		if earnings && c.Class != pay.EarningItem {
			earnings = false
			gross()
		}
		if i == onTop {
			net()
		}
		title := tr(c.Code, nil)
		if c.Name != nil {
			title = *c.Name
			if c.Class == pay.EmployerItem {
				title = tr("employer", map[string]any{"name": title})
			}
		}
		add(title, func(a pay.Amounts) int64 { return a.Of(c.Code, c.Class) })
		if i == lastOnTop {
			cost()
		}
	}
	if earnings {
		gross()
	}
	if onTop < 0 {
		net()
		cost()
	}
	return titles, func(a pay.Amounts) []any {
		out := make([]any, len(values))
		for i, v := range values {
			out[i] = v(a)
		}
		return out
	}
}
