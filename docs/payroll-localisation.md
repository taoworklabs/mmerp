# Payroll localisation

Why payroll is split the way it is, and what is still to build. How it behaves today is in [products/hrm.md](../products/hrm.md#localisation), the rules every module follows in [backend.md](./backend.md#localisation). When a part below is built, its behaviour moves to `products/hrm.md` and it leaves this page.

## The boundary

**Code defines the vocabulary, data writes the sentences.** Code holds what has a meaning: the calculation methods, the facts a condition may ask, the order of the phases, the invariants, the statutory forms. Data holds what is a choice: which funds exist, who joins them, on what base, by which method, at what rate, from which day.

A change belongs in configuration when all three hold; otherwise it is code:

1. It can be said by picking from a closed set, without writing logic.
2. A machine can refuse a meaningless one.
3. Its effect can be seen before it applies.

By that test tax brackets, a new fund and who joins it are data. The severance formula and the tax returns are code.

| Part | Holds | Never |
| --- | --- | --- |
| `hrm` | Tables, transactions, permissions, encryption, audit, storing and approving policy | A fund, a tax or a form by name, once the reports have moved into the pack |
| `hrm/pay` | Policy types, the methods, checking a bundle, the trace, the invariants | A database, a clock, a setting, a country |
| `hrm/localisation/<country>` | The country's bundle, and what its law needs in Go | Importing `hrm` or another country |
| Database | The bundles used, their approval, the organisation's own values | Expressions or scripts |

## Decisions

| Decision | Instead of | Why |
| --- | --- | --- |
| A country is a Go package in the binary, and needs one only for what its bundle cannot say | Plugins loaded at run time, a service, scripts in the database | Works without Internet, checked by the compiler and CI, runs no foreign code. New methods and forms need an upgrade |
| Funds, taxes and, later, pay components are one typed kind of data, the element | A Go type per scheme, or an engine made of metadata | A law that changes numbers or conditions is a row, and stays checkable |
| Bundles are never edited; the organisation's own values are a layer over them | Editable defaults | An edited copy loses where it came from, and every upgrade has to guess what is law and what is a choice |
| Whoever approves a statutory change did not propose it; this cannot be turned off | A setting | mmerp cannot know the law. It can make a wrong value take two people and stay visible |
| No formula language | CEL, Starlark, spreadsheet formulas | Methods and condition tables cover what has been asked. Reconsider when three real needs cannot be said and none deserves a method of its own; a formula would then be one more method, with the rest unchanged |
| Conditions are one table, first match wins; a classification never asks another | Rules that call rules | Explained by one row. An "or" is one more row |
| A released method never changes its meaning; another way to compute is another name | Versions of a method | Closed payrolls refer to it |
| A result is a list of items with a class | A field per fund | A country or a fund adds no column |
| Coverage is a reason, not a yes or no | A flag | Paid elsewhere and not due are both zero and owe the employee different things |
| A contribution is owed once for the period unless its bundle says on every payment; a tax always on every payment | Each element saying so | It is how Vietnam and most funds work, so released bundles need no new version. Singapore's fund, in the tests, says otherwise |
| The pay date is on the payroll, and required | A setting | It decides the tax, so it belongs on what is approved |
| A closed payroll keeps the policy it was computed with | Time travel over all configuration | It is explained without reading any setting |
| One payroll is one legal entity, one country, one currency | Payrolls over several countries | It is how the duties, the locks and the ledger work |
| What the policy cannot price is refused by name | A value in its place | A wrong amount that looks right is the worst outcome |

Hard to take back: the shape of items and of the kept policy (closed payrolls must stay readable), the ID of an element (never renamed or reused), the meaning of a released method, and tax by pay date (returns have been filed on it).

A closed payroll can be **explained** for as long as it exists. Computing it again to the same amounts is promised only with the same `pay.EngineVersion`. The steps shown of a payroll are computed again, so before that version goes up either the old engine stays beside the new one, or the steps are kept with the lines.

## Order of work

Done: the engine, Vietnam's bundle, items, approval by two people, the pay date (N1), who joins which insurance and on what base (N2), tax by class with the payments of a month added up (N3, bundle `2026-12.8`), several payments of one period (N8): bonuses on the monthly payroll or on a payroll of their own, entered by hand or from Excel, and all that someone who leaves is owed before their month closes; what a company paid before it used mmerp ([N10](../products/hrm.md#figures-from-before-mmerp)), which its first payrolls and the returns of that year stand on; several jobs of one person at different legal entities ([N4](../products/hrm.md#one-person-several-jobs)); a calendar of pay days ([N11](../products/hrm.md#pay-calendar)); and each step of anyone's pay shown on request ([N7](../products/hrm.md#how-pay-came-about)). Periods are still calendar months.

| | What | Needs |
| --- | --- | --- |
| N3 | A bundle that settles what `2026-12.8` leaves open. Not to be released to companies before K11 and K23 are answered | An accountant's answers, [below](#open-questions) |
| N5 | Pay components as elements, and amounts entered per period | |
| N6 | The element's ID in the ledger, [below](#accounting) | N5 |
| N9 | Minimum wage region by org unit instead of by legal entity | |
| T1 | Leave, severance, reports and reasons for leaving move into the country's package | |

Then, in this order:

1. **Configuration without a developer.** Comparing a new bundle with the one in force and with the organisation's own values; editing conditions and adding funds; the company's own policy within the limits of the law; importing a bundle as a file; retroactive differences.
2. **A second country**, when a customer or a partner brings one: choosing the country, currencies with decimals, pay periods other than the month, a fiscal year that is not the calendar year. Done when Xland, a country that exists only in tests, is paid through the API alone, with no Go written for it. Its statutory returns would still need Go.

Not without evidence that they are needed: a formula language, rules in several layers, a marketplace or signatures for bundles, a table of running totals, a separate payroll module, shadow payroll, net-to-gross.

## Designed, not built

### Changing more than statutory values

Today an organisation may change values, as a change of the law or a correction of the bundle. Two more kinds are planned:

| Kind | Says | May touch |
| --- | --- | --- |
| Company policy | "We chose this", for a legal entity | Only what the bundle leaves open, within its limits |
| Exception | "We are allowed to differ", for a legal entity | What the bundle marks as open to one, with the document and an end date |

The limit is the bundle's to set, per field: locked, bounded, or free. The *resolved* policy is checked as a whole, since changes that are each valid may not be together: a floor raised above a ceiling the law has just lowered.

### Comparing bundles

A new bundle (N) is compared with the one in force (P) and the organisation's own value (C), element by element.

- A value nobody changed follows N. One the organisation set stays, even where it equals N, until someone returns it.
- When P and N differ and C exists, someone decides. A merge is only ever proposed.
- A fund that N adds and the organisation had already added itself is asked about: both are valid, and people would be deducted twice.
- Approving a bundle takes all its decisions at once, or none.

### Retroactive differences

For a period already paid, three numbers are kept apart: what is **due** (computed again from the inputs it kept, by today's policy for that period), what was **recognised** (closed, with the adjustments closed since), and what was **paid**. mmerp does not know the last one.

- The difference is due less recognised, per element, never a sum of changes. Computing it twice gives nothing the second time, and withdrawing a change gives the opposite sign.
- It is proposed, approved by someone, and carried by an open payroll. The closed one never changes.
- When a payroll with one closes, both sides are read again under the lock; if either moved it is refused, not corrected.
- Each element says what becomes of a difference: paid as an adjustment, taxed when it is paid, or only listed. Insurance is only listed, since paying arrears is a procedure of its own.

### Accounting

A fund that is data has no business line type of its own. The plan is a few general types (pay, contribution, tax, other deduction) with the element's ID beside them, and account rules that may name either. The Vietnamese types stay.

A line of the ledger covers at least three paid people, so that it tells nobody's pay. By element that has to hold for each element and unit: with fewer, it rolls up to the legal entity, and then drops the ID.

## Limits

- A period is computed under one version of the policy and one place of work. Anything else is refused.
- Multiplying two quantities, or taking the larger of two components, needs a method in Go or an amount worked out elsewhere.
- mmerp cannot know whether a value matches the law. It asks for the document and a second person.
- A partner could pay people in another country, and not file its returns.

## Open questions

For an accountant. None is answered by a default: what the law leaves open is computed on trial and not sent, or left to a person.

| | Question | Until then |
| --- | --- | --- |
| K11 | Is insurance taken off before the 10%? A tax office wrote that it is not; form 05-2/BK has a column for it | `unsettled` where insurance is paid, computed without taking it off. For non-residents, taxed at 20%, it is not taken off and nothing waits: to be confirmed with the same question |
| K23 | Is pay for untaken leave exempt beyond the days the law gives? | `unsettled` where there are such days, computed as taxed |
| K10 | Is the threshold of 5,000,000 đồng compared with all that is paid, or with its taxable part? | `unsettled` where the two differ |
| K20 | Which rule holds for pay on the very last day of the contract? | `unsettled` |
| K21 | One payment for a separate probation contract and a contract of three months or more | `unsettled` |
| K26 | How is someone taxed who is still employed on the pay date with every contract run out and no other entered? | `unsettled`, computed by the schedule |
| K27 | A bonus for a year with contracts both under and over three months: by which class is it taxed? | By the contract of the pay date, like the salary |
| K28 | Is any bonus insured? The law insures what is agreed and paid regularly each pay period, and does not name bonuses | None is; what is paid regularly each month belongs in the contract |
| K15 | What becomes of tax withheld in excess between two payments of a month? | Someone chooses |
| K22 | How is tax put right that was withheld wrongly and paid? | Shown, never left to the settlement of the year by itself |
| K24 | Which form do the commitment not to have tax withheld and the year-end list use? | Listed on 05-2/BK |
| K25 | Does 10% withheld by the same company stay out of the finalisation? | HR confirms each person |
| K3 | Is the trade union fee due for a second contract? | `unsettled` |
| K29 | From when does the second employer insure someone whose first contract ends within a month? | From the month after, so that no month is insured twice |
| K30 | Who insures someone for a month in which the first employer pays nothing (14 unpaid days)? | HR says, for each such month |
| K31 | How does D02-LT declare someone insured against work accidents only? | Left out, and named on the reports page |
| K9 | Is someone on a separate probation contract in health insurance? | `unsettled` |
| K4 | Is a support payment made every month insured? | HR marks it |
| K5 | Is a retroactive insurance difference deducted, or only listed? | Only listed, once built |

What the accountant has still to check in what is built is in [products/hrm.md](../products/hrm.md#still-open).
