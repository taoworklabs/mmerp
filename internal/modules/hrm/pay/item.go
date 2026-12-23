package pay

import "slices"

// PayItem is one amount of a person's pay. Its code and class together name it: the two sides
// of a contribution share the element's ID and differ in class.
type PayItem struct {
	Code   string    `json:"code" doc:"What it is: an element's ID, or a code of the app such as earned"`
	Class  ItemClass `json:"class" enum:"earning,contribution_base,contribution,tax_base,tax,employer" doc:"earning adds to gross; contribution and tax are withheld from it; employer is paid on top; the bases explain and add to nothing"`
	Amount int64     `json:"amount" doc:"In the minor unit; an earning may be negative"`
}

// ItemClass says how an item counts.
type ItemClass string

const (
	EarningItem          ItemClass = "earning"
	ContributionBaseItem ItemClass = "contribution_base"
	ContributionItem     ItemClass = "contribution"
	TaxBaseItem          ItemClass = "tax_base"
	TaxItem              ItemClass = "tax"
	EmployerItem         ItemClass = "employer"
)

// Amounts are the items of one person's pay, or of several summed, and what they come to.
type Amounts struct {
	Items []PayItem `json:"items" nullable:"false"`
	Gross int64     `json:"gross" doc:"Every earning"`
	Net   int64     `json:"net" doc:"Gross less contributions and taxes"`
	Cost  int64     `json:"cost" doc:"Gross plus what the employer pays on top"`
}

// NewAmounts adds up items. It is the only place the totals are worked out, so they cannot
// disagree with the items.
func NewAmounts(items []PayItem) Amounts {
	a := Amounts{Items: items}
	a.Gross = a.Sum(EarningItem)
	a.Net = a.Gross - a.Sum(ContributionItem) - a.Sum(TaxItem)
	a.Cost = a.Gross + a.Sum(EmployerItem)
	return a
}

// Of is the amount of one item, 0 without it.
func (a Amounts) Of(code string, class ItemClass) int64 {
	for _, i := range a.Items {
		if i.Code == code && i.Class == class {
			return i.Amount
		}
	}
	return 0
}

// Sum adds up the items of a class.
func (a Amounts) Sum(class ItemClass) int64 {
	var n int64
	for _, i := range a.Items {
		if i.Class == class {
			n += i.Amount
		}
	}
	return n
}

// Plus adds b item by item; an item only b has goes last. Neither side changes.
func (a Amounts) Plus(b Amounts) Amounts {
	items := slices.Clone(a.Items)
	for _, x := range b.Items {
		i := slices.IndexFunc(items, func(y PayItem) bool { return y.Code == x.Code && y.Class == x.Class })
		if i < 0 {
			items = append(items, x)
			continue
		}
		items[i].Amount += x.Amount
	}
	if items == nil {
		items = []PayItem{}
	}
	return NewAmounts(items)
}
