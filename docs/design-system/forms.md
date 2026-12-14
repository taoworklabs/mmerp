# Forms

Forms use React Hook Form through `@/shared/ui/form`: `Form`, `FormSection`, `FormFields`, `FormRow`, `InputRow`, `FormActions` and the fields. A field is wired by `name`; the screen never renders a bare `@mmerp/ui` input inside a form.

## Page or modal

| The form | Where |
| --- | --- |
| Is the record itself (a document, an employee, a customer) | A page: `Page` + `Form` to create; a record is then read and edited on its own `DetailView`, a document on its `DocumentScreen` |
| One group of a record's or document's values (an employee's personal details, a leave request), on its page | Each value in its own popover (`FieldGroups`), saved with the record's version; values that only make sense together (a leave's dates and half days) are one field. Never a `FormModal` |
| Needs at most 6 fields, and the result is worked on its own page or lives in a list (timesheet period, payroll period, item, user, a setting) | `FormModal` on the list |
| Configuration with more than 6 fields or tables of its own (approval rules, mail server) | A page |
| One value of a master-data record, changed often | `InlineEditField` on the record page (below) |

There is no "Create another" option; series entry goes through Excel import.

## Structure

```
┌ FormSection ───────────────────────────────────────────────────────────┐
│ ▣ Section title          Label *                 Label                 │  title 16/650
│ One-sentence             [               ]       [               ]     │  description 12px
│ description              help text                                     │  half a row each
│                          Date        Choice      Phone                 │
│                          [▦ dd/mm/yyyy] [      ] [VD: 0912…]           │  short: a third
│                          Label                                         │
│                          [                                         ]   │  long text: wide
├────────────────────────────────────────────────────────────────────────┤  1px rule, 24px apart
│ FormSection wide: title and description on top, content full width      │
└────────────────────────────────────────────────────────────────────────┘
▔ FormActions (page):            ● Unsaved changes  [Discard] [Save] ▔ sticky
```

- Sections (`FormSection`) are unframed, separated by a rule; title 16px weight 650, description 12px `dimmed`. From 1280px the title column is on the left and the fields sit on six columns: half a row each by default, a third with `short` (dates, choices, phone numbers: values short whatever they hold), the whole row for long text (`wide` on `TextField`, `multiline`). A section is at most 1200px wide.
- `FormSection wide` puts the title on top and gives its content the full width: for a lines table or any table inside a form.
- `FormSection compact` puts the title on top with four fields to a row: a short request of a few fields (new leave, new overtime).
- `FormFields` lays out fields with no section title, two to a row: the edit view of an `EditablePanel` card.
- `FormRow` spans the field grid for something that is not a field (a table, totals). `InputRow` puts a checkbox or a remove button level with the inputs beside it.
- Order fields by how people fill them: what identifies the record first, with its required fields together, then what it is about, then terms and notes. Group what is filled together; at most about eight fields per section.
- A create form asks only what is known at creation: a field that only makes sense later (an employee's leaving date) shows on the record's page only, and a section usually filled later (sensitive details) keeps its title and description but shows, in place of its fields, a `variant="light"` "Add …" button in a `FormRow` that opens the fields there and focuses the first one.
- A field that depends on another appears or changes only after that one is set (contract kind decides whether an end date shows). Picking from a catalogue fills dependent fields that stay editable (item → description, price, VAT); fill only empty fields when the user may already have typed one (customer → payment terms).

## Labels, help, required

- Label above every field, always visible, 12px weight 600 `dimmed` (the theme does it); never a placeholder instead of a label.
- A placeholder shows a format, never a label or a value: date fields show `dd/mm/yyyy` (month fields `mm/yyyy`) and a calendar icon by themselves; a `TextField` takes `placeholder` for a sample starting "VD:" when the label does not make the format plain (phone). Read-only fields show none.
- A read-only field in a form is a grey fill without an edge, in the input's place, so rows keep their height and the layout does not move between viewing and editing: no `*`, no help text. Each shared field marks its wrapper `data-readonly` when `readOnly`, and `FormSection`/`FormFields` do the rest; a screen sets nothing. A custom field built on a kit input must pass `readOnly` through to it (as `OrgUnitField` does), or it counts as still editable.
- Values that are only read (a record, a document out of draft) are label–value pairs (`FieldGroups`), never a form of read-only inputs. Only `fullWidth` documents (payroll, timesheet, quotation, order) show their form read-only.
- `required` adds `*` after the label; no legend, no "(required)".
- `description` is one sentence under the input, only when the label is not enough.
- In a table cell, `bare` drops the visible label (kept as `aria-label`) and the description: the column header names the field.

## Validation

| When | What happens |
| --- | --- |
| Leaving a field (`mode: 'onBlur'`) | That field is checked; its error shows under it, linked by `aria-describedby` |
| Submit | Every field is checked; focus moves to the first invalid field; each `FormSection` title carries its error count; next to the submit button "N fields to fix · Go to next field" cycles through them |
| Server answers with a code that names a field | `errorFields` maps the code onto that field (`{ customer_code_taken: 'code' }`); for a line, `lines.*.<field>` |
| Server answers with anything else | A banner at the top of the form (`Form` does it); a document-level error (period locked) at the top of the page |
| Version conflict | The "Data has changed · Reload" dialog (`useDocumentMutation`) |

Error text says what is wrong without repeating the label: "Chưa nhập." (Not entered.). The submit button is never disabled to signal invalid input; it stays clickable and validation explains.

## Footer and saving

- **On a page**: `FormActions` without `onCancel`. It sticks to the bottom, right-aligned, under a neutral rule; while the form runs on under it, it casts a shadow upwards. Editing a record it is hidden while nothing changed; once dirty: "● Unsaved changes" (the error line takes its place after a failed submit), Discard (default button, asks first), Save. Creating one, pass `cancelTo` (the list): the footer shows from the start with Cancel and the create button, and no Discard. Ctrl/Cmd+S saves. Leaving the page with changes asks first.
- **In a modal or an `EditablePanel` card**: `FormActions` with `onCancel` (the card's `close`): Cancel and the submit button, right-aligned, not sticky; the two keep together and the error line wraps above them.
- The submit button names the outcome: "Lưu", "Tạo khách hàng", "Tạo bản nháp"; "Thêm" when a modal adds an entry to a record's list (a dependent), "Lưu" when it edits one.
- While saving the button is busy (spinner only after 300ms); after a successful save: `notifySuccess`, then a create navigates to the new record's page.
- `onSubmit` may return `false` when it has set field errors itself; the form then keeps its values and stays unsaved.

```tsx
<Page centered title={t('sales.customers.create')} breadcrumbs={[{ label: t('sales.customers.title'), to: '/sales/customers' }]}>
  <Form form={form} onSubmit={save} errorFields={{ customer_code_taken: 'code' }}>
    <FormSection title={t('sales.customer.section.general')} description={t('sales.customer.section.general_hint')} icon={IconAddressBook}>
      <TextField name="code" label={t('sales.customer.code')} required maxLength={50} />
      <TextField name="name" label={t('sales.customer.name')} required maxLength={300} />
      <TextField name="address" label={t('sales.customer.address')} maxLength={500} wide />
    </FormSection>
    <FormActions submitLabel={t('sales.customers.create')} cancelTo="/sales/customers" />
  </Form>
</Page>
```

## Saving a document

A document's form saves through `useDocumentMutation(docType, id, version)` (`@/shared/document`), which sends the version and handles a conflict:

```tsx
const mutation = useDocumentMutation(docType, doc?.id ?? 0, doc?.version ?? 0)
const [requestId] = useState(() => crypto.randomUUID())                 // one per form: a retried create is not a second document
async function save(v: Values) {
  if (doc) await mutation.run((version) => unwrap(api.PUT('/sales/quotes/{id}', { params: { path: { id: doc.id } }, body: { version, ...toBody(v) } })))
  else onCreated((await unwrap(api.POST('/sales/quotes', { body: { request_id: requestId, ...toBody(v) } }))).id)
}
…
<Form form={form} onSubmit={save} errorFields={errorFields}>… {mutation.dialog}</Form>  // render the conflict dialog
```

The page keys the form on the version (`<DocForm key={d.version} … />`), so a saved or reloaded document starts clean. Option lists that come from settings (VAT rates, units) come from the area's own hook (`useVatOptions()` in sales), never typed into the screen.

## Fields by data

| Data | Field |
| --- | --- |
| Text, long text | `TextField` (`multiline`, `wide`) |
| Password | `PasswordField` |
| Yes/no | `CheckboxField` (in `InputRow` beside inputs) |
| Date, month | `DateField`, `MonthField` |
| Whole number (port, year, count) | `IntegerField` (no digit grouping) |
| Fractional quantity, percent | `DecimalField` with its `scale` |
| Money | `MoneyField` (minor units, grouped, right-aligned) |
| One of a list | `SelectField` (search past 7 options; server search with `onSearch`) |
| Several of a list | `MultiSelectField` (wired to a `string[]`; `max` caps the selection) |
| A business record (customer, item, employee) | The owning area's picker (`EmployeeField`, `CustomerField`, `ItemField`), built on `RemoteSelectField`, label `code · name` |
| Org unit | `OrgUnitField` |
| Legal entity | `LegalEntityField` |
| File | `FileField` |
| Sensitive value | `SensitiveField` |

The same data uses the same field everywhere (a month is never a text input checked by a pattern).

## Document lines

A document with lines (quotation, order) edits them in `LinesTable`, inside a `FormSection wide`, on a `DocumentPage fullWidth` (the table needs the width; approval, attachments and the activity feed move to one "Activity" tab):

```
# │ Item *        │ Description *   │ Qty * │ Unit price * │ Disc. % │ VAT *  │
1 │ [MIN-LZ · …▾] │ [Máy in laser ] │ [  3] │ [ 3.900.000] │ [    0] │ [10%▾] │ 🗑
2 │ [          ▾] │ [            ]  │ [  1] │ [         0] │ [    0] │ [   ▾] │ 🗑
+ Add line
                                    Amounts as of the last save; save to recompute.
                                                      Subtotal (đ)     19.200.000
                                                      VAT (đ)           1.920.000
                                                      Total (đ)        21.120.000
```

```tsx
const lineColumns: LineColumn[] = [
  { key: 'item', header: t('sales.line.item_col'), required: true, width: 200,
    cell: (i, bare, line) => <ItemField name={`lines.${i}.item_id`} label={t('sales.line.item', { n: i + 1 })} bare={bare} onPicked={…} /> },
  { key: 'quantity', header: t('sales.line.quantity_col'), numeric: true, required: true, width: 96,
    cell: (i, bare) => <DecimalField name={`lines.${i}.quantity`} label={t('sales.line.quantity', { n: i + 1 })} bare={bare} required scale={3} min={0} /> },
  …
]
<FormSection title={t('sales.doc.section.lines')} description={…} icon={IconListDetails} wide>
  <FormRow>
    <LinesTable
      name="lines" label={t('sales.doc.section.lines')} columns={lineColumns}
      newLine={() => ({ ...emptyLine })} addLabel={t('sales.line.add')}
      lineLabel={(n) => t('sales.line.title', { n })} removeLabel={(n) => t('sales.line.remove', { n })}
      minLines={1}
      footer={doc && <LinesTotals note={t('sales.doc.totals_saved')} rows={[[t('sales.doc.subtotal'), formatNumber(doc.subtotal)], …, [t('sales.doc.total'), formatNumber(doc.total)]]} />}
    />
  </FormRow>
</FormSection>
```

- A column's `width` is kept as the frame grows; exactly one column, the widest text (description, item, name), has no width and takes the rest (200px at least). A frame too narrow scrolls sideways. Amounts go last, next to the remove button and the totals. The header marks required columns with `*`, unless every column is required.
- One row per line, `#` first, a grey remove button last (no confirmation: Discard covers mistakes; hidden at `minLines`). "Add line" appends an empty line at the end.
- Cells use the normal fields with `bare`; their `aria-label` names the line ("Số lượng (1)"). Numeric cells are right-aligned without spin buttons.
- Keyboard: Tab moves cell by cell; Enter moves to the next cell instead of submitting (an open dropdown keeps Enter to pick).
- **Totals are the server's.** Rounding happens only on the server, so the footer shows the stored totals with a note that they are as of the last save; a new document shows none. Never multiply, divide, apply a percentage or round money in the screen. Adding or subtracting stored amounts of one document (net = amount − discount) is exact and allowed only when the API sends no field for it.
- Line errors from the server map in `errorFields` to `lines.*.<field>`: `Form` puts the error on the line the server's `line` parameter names (1-based); without it the error is the form's banner.
- Below 1024px each line is a card with labelled fields.
- Rows saved on their own, apart from the document's form (a payroll's adjustments), sit in a `Section` holding its own `Form`, `LinesTable` and page `FormActions`; see `hrm/components/AdjustmentsSection.tsx`. A table never goes into a `FormModal`.
- A read-only document (no `edit` in `allowed_actions`) shows its lines with `LinesTable readOnly lines={…}`: the same columns, each column's `value` as text (a column without `cell`, such as the net amount, shows only there; one without `value` only while editing), all from the stored line; then `LinesTotals` without the note. It needs no form, so a document's card can show it too.

## Inline edit

`InlineEditField` edits one value of a master-data record on its page, without a form:

```tsx
<InlineEditField
  label={t('core.user.email')}
  value={email ?? ''}
  maxLength={254}
  validate={(v) => (v && !isEmail(v) ? t('core.user.email_invalid') : null)}
  onSave={(v) => unwrap(api.PUT('/users/{id}/email', { params: { path: { id } }, body: { email: v || null } }))} // its own endpoint
/>
```

| Interaction | Behaviour |
| --- | --- |
| Read view | The value as text under its label, in the input's exact box; a tint and border on hover and focus show it is editable |
| Start | Click, or Tab to it and Enter |
| Save | Enter or ✓: validates, saves, returns to the read view; the error shows under the input otherwise |
| Cancel | Esc or ✕: back to the read view, unchanged |
| Leaving the input | Keeps it open: a half-typed value is neither saved nor lost |
| No permission | `readOnly`: plain text, not a button |

Use it only for a single value of master data that saves on its own, apart from the record (a user's email, in `core/pages/UserPage.tsx`). A record on a `DetailView` edits each of its values in a popover instead (`FieldGroups`, `layout.md`), sensitive values included (a new value replaces the masked one) and values another depends on (a department, then its manager, each a field of its own). A document's draft is edited the same way while `allowed_actions` has `edit`: each value saves the whole draft with its version, so the server counts derived values again; documents edited as a table of lines (`fullWidth`) keep their form. Each record save is one request with the version, one audit entry, and no toast: "Đã lưu" shows by the value.

## Do / Don't

```tsx
// Do
<IntegerField name="port" label={t('core.mail.port')} required min={1} max={65535} />
<FormActions submitLabel={t('sales.common.save')} />                  // page form: no onCancel

// Don't
<TextField name="month" rules={{ pattern: /^\d{4}-\d{2}$/ }} … />     // use MonthField
<Button type="submit" disabled={!form.formState.isValid}>…</Button>   // never disable to signal errors
<Text size="xs" weight={600}>{t('…label')}</Text>                                    // labels come from the field
const total = lines.reduce((s, l) => s + l.qty * l.price, 0)          // totals are the server's
```
