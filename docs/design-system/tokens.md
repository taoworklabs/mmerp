# Tokens

Every value below is defined in `packages/ui/src/tokens/tokens.ts` (`@mmerp/ui`), which generates the `--mmerp-*` CSS variables in `tokens.css`. If you change one there, change it here and in `docs/ui.md` in the same commit.

How to reach a token:

| From | Use |
| --- | --- |
| A `@mmerp/ui` prop in any component | The token key: `gap="xs"`, `padding="md"`, `tone="dimmed"`, `tone="danger"`, `size="xs"`, `weight={600}` |
| A CSS module in `shared/ui` | The CSS variable: `var(--mmerp-space-xs)`, `var(--mmerp-color-border)`, `var(--mmerp-color-elevation-surface-sunken)` |
| An icon | The `icon` constant: `<IconPlus {...icon.button} />` |

## Colour

A colour is named by its role: `--mmerp-color-<property>-<tone>[-<emphasis>]`, after [Atlassian's](https://atlassian.design/foundations/color). The tones are `neutral`, `primary`, `info`, `success`, `warning`, `danger` and `discovery`; a screen names the tone (`tone="success"`), the component picks the role. Each role takes a step of its tone's ten-step scale (`toneRole` in `tokens.ts`); the scales themselves are not CSS variables, and lint refuses a step's name.

| Role | Use for | Step (neutral) | Contrast |
| --- | --- | --- | --- |
| `background-<tone>-subtlest` | Tint behind alerts, lozenges, `variant="light"` buttons | 0 (1) | |
| `background-<tone>-subtler` | Badges; hover of a `light` button; a grid cell to check | 1 (2) | |
| `background-<tone>-bold`, `-bold-hovered` | Filled buttons, indicators, unread dots | 6, 7 | White on it ≥ 4.5:1 |
| `text-<tone>` | Coloured text on white or on a tint | 7 | ≥ 4.5:1 on both tints |
| `text-<tone>-bolder` | Lozenge and badge text | 8 | ≥ 7:1 on both tints |
| `border-<tone>-subtle` | Edge of a lozenge, a tinted box | 2 (4) | |
| `border-<tone>` | Edge of an outlined button, a timeline's bullet and line | 6 | |
| `icon-<tone>` | An icon that means something | 6 | ≥ 3:1 on white |

What the user does has roles of its own, so it can change apart from `primary`:

| Role | Use for | Value |
| --- | --- | --- |
| `background-selected`, `text-selected`, `border-selected` | A chosen row, option, tab, navigation item | `#E9F2FE`, `#1558BC`, `#1868DB` |
| `background-selected-bold` | A ticked checkbox or radio, the chosen day, the current page number | `#1868DB` |
| `border-focused` (`-quiet` on read-only fields) | The focus ring and a field being typed in; never what is chosen | `#1868DB` (`#7D818A`) |
| `background-hovered` | Hover of menu items, options, navigation | `#F0F1F2` |
| `link` | Links | `#1868DB` |
| `track`, `skeleton` | The unfilled part of a spinner or timeline; a loading placeholder | `#DDDEE1`, `#F0F1F2` |
| `background-tooltip`, `scrollbar`, `scrollbar-hovered` | A tooltip; scroll bars | `#292A2E`, `#B4B7BD`, `#6B6E76` |

`palette.ts` holds the whole palette of Atlassian's `@atlaskit/tokens` (nine hues, the neutrals of a light and a dark theme), shown in Storybook under `Foundations/Tokens/Palette`. It is what the scales are made of, not something to style with: a colour a new screen needs gets a role in `tokens.ts` first, pointing at a step of the palette. The values are Apache-2.0, credited in [`NOTICE`](../../NOTICE); copy nothing else of Atlassian's (text, icons, illustrations, logo), whose design system has a licence of its own.

### Neutrals and surfaces

| Token | How to use | Value | Use for |
| --- | --- | --- | --- |
| text | default, `var(--mmerp-color-text)` | `#292A2E` | Body text, values, identifiers (14.3:1) |
| text subtle | `tone="dimmed"`, `var(--mmerp-color-dimmed)` | `#505258` | Labels, captions, descriptions, column headers (7.8:1) |
| placeholder | automatic | `#6B6E76` | Input placeholders only (5.1:1) |
| border | `withBorder`, `var(--mmerp-color-border)` | `#0000001A` (translucent) | Dividers, table rules, frames, outlined buttons. Translucent so it reads on white and on the sunken tone alike |
| border subtle | `var(--mmerp-color-border-subtle)` | `#0000000F` (translucent) | Rules between the rows of a list page's table, a step lighter than `border` |
| input border | automatic on fields, `var(--mmerp-color-input-border)` | `#00000026` (translucent) | Edges of text fields and inline edit, a step stronger than `border`; the filter bar's search box uses `border`, like the chips and tool buttons beside it (`tables.md`) |
| control border | automatic, `var(--mmerp-color-border-control)` | `#B4B7BD` | Edges of checkboxes and radios: small, so they keep the stronger edge |
| surface | `var(--mmerp-color-elevation-surface)`, default `Paper` background | `#FFFFFF` | Tables, forms, cards, the page |
| card | `var(--mmerp-color-card)`, automatic on `Paper`, a framed `Panel`, `DataTable`, `DayGrid`, a framed feed | the surface | Every framed card; a theme fills them all here |
| section | `var(--mmerp-color-section)`, automatic on `Panel plain`, `FormSection`, `Section`, the page header, a list page's table, the inbox | the page's colour | A page's flat sections; see [Filling cards and sections](#filling-cards-and-sections) |
| on fill | automatic, `var(--mmerp-color-on-fill)` | `#FFFFFF` | Text and icons on a filled button, lozenge or checkbox, and on a tooltip |
| surface sunken | `var(--mmerp-color-elevation-surface-sunken)` | `#F8F8F8` | Group and total rows, tile hover, grid cells that take no value |
| table header | `var(--mmerp-color-table-header)` | `#F4F5F6` | A table's column header row (`DataTable`, `LinesTable`, `CellGrid`): a step deeper than the sunken rows. A list page's table (`ListPage`) sets it to its section's colour, so its header reads as part of the page |
| disabled | automatic | `#F0F1F2` | Disabled input background |
| neutral | `tone="neutral"` | tint `#F0F1F2`, text `#505258` (lozenges: text `#3B3D42`) | Neutral lozenges, quiet icon buttons, empty-state icon |

### Primary and semantic scales

| Colour | `tone=` | Bold background | Subtlest background | Text | Means |
| --- | --- | --- | --- | --- | --- |
| primary | default | `#1868DB` | `#E9F2FE` | `#1558BC` | The one primary action, links, focus, selected item |
| success | `"success"` | `#5B7F24` | `#EFFFD6` | `#4C6B1F` | Posted, active, done |
| warning | `"warning"` | `#BD5B00` | `#FFF5DB` | `#9E4C00` | Pending approval, needs attention |
| danger | `"danger"` | `#C9372C` | `#FFECEB` | `#AE2E24` | Errors, destructive actions, what failed or was refused |
| info | `"info"` | `#1868DB` | `#E9F2FE` | `#1558BC` | Neutral information; same scale as primary |
| discovery | `"discovery"` | `#964AC0` | `#F8EEFE` | `#803FA5` | Something new or in beta; nothing else |

Field errors and the required `*` use `var(--mmerp-color-error)` = `#AE2E24`.

Selected state, everywhere (navigation, menus, dropdown options, inbox rows): tint `var(--mmerp-color-background-selected)` and text `var(--mmerp-color-text-selected)`. Nothing else marks selection.

Colour that means something is `tone`, on every kit component (`Button`, `ActionIcon`, `Badge`, `Lozenge`, `ThemeIcon`, `Indicator`, `Timeline.Item`, `Alert`, toasts, `Menu.Item`, `Text`, `Anchor`); `Text` and `Anchor` also take `dimmed`, and without a tone show their own colour. An avatar's colour means nothing, so `Avatar` takes `accent` (a decorative hue) instead. Avatars take their colour from `PersonAvatar` (derived from the name); set no colour on a person yourself.

Do:

```tsx
<Text size="sm" tone="dimmed">{t('sales.customers.description')}</Text>
<Notice tone="warning">{t('hrm.payroll.sources_changed')}</Notice>
```

Don't:

```tsx
<Text style={{ color: '#666' }}>…</Text> // colour code and inline style: lint fails
<Text className={grey6}>…</Text>   // a step instead of a role: use tone="dimmed"
<Button tone="orange">…</Button>  // a hue instead of a meaning: use a role (tone="danger", tone="dimmed")
// Accent hues (grape, blue, teal, orange, red, green) only name a kind: PersonAvatar, OrgUnitIcon, the file-type icons of AttachmentPanel.
<Notice tone="discovery">…</Notice> // discovery for something that is not new
```

## Typography

Font: Inter Variable, self-hosted. Lines sit on a 4px grid.

| Key | Size / line | Use |
| --- | --- | --- |
| `xs` | 12 / 16 | Captions, column headers, lozenges, field labels, form section descriptions. The minimum size |
| `sm` | 14 / 20 | Body text, table cells, inputs, buttons, page descriptions |
| `md` | 14 / 20 | Same as `sm` (the default size) |
| `lg` | 16 / 24 | Larger body text |
| `xl` | 20 / 24 | Modal titles (weight 650), stat values in tiles |
| `h1` (`<Title order={1}>`) | 24 / 28, weight 650 | Page title, one per page, set by the page template |
| `h2` (`<Title order={2}>`) | 16 / 20, weight 650 | Section title |
| `h3` (`<Title order={3}>`) | 14 / 20, weight 650 | Sub-section title |

Weights: 400 body, 500 buttons, tabs, navigation, identifiers and read field values; 600 input labels, column headers, totals, emphasis; 650 headings and modal titles. In CSS: `var(--mmerp-font-weight-regular|medium|semibold|heading)`, never the number. At most three heading levels on a page.

Field labels are 12px, `dimmed`: weight 600 over an input, 400 over a value being read (`FieldValue`), whose value is weight 500 unless empty. The kit sets this; a screen sets nothing.

Numbers and money use `font-variant-numeric: tabular-nums` (`DataTable` `number`, `code` and `date` columns, `MoneyField` and `DecimalField` already do).

## Spacing

| Key | Value | Use |
| --- | --- | --- |
| `xxxs` | 2 | Between a line and its caption (a name over a date) |
| `xxs` | 4 | Icon to its text, label to its input |
| `xs` | 8 | Controls in one strip (filter bar, button group), rows of a `FieldList` |
| `sm` | 12 | Inside a dense block, between filter bar and table in a drawer |
| `md` | 16 | Between fields, around card content, header to divider |
| `lg` | 24 | Between page regions (the page template's gap), between form sections |
| `xl` | 32 | Page side padding from 1024px, empty-state padding |
| `xxl` | 48 | Page side padding from 1280px |

The scale is closed: if a gap seems to need 6, 10 or 20, the layout needs another level instead (a `Stack` inside a `Stack`).

```tsx
<Stack gap="xxxs">
  <Text size="sm">{name}</Text>
  <Text size="xs" tone="dimmed">{formatDate(day)}</Text>
</Stack>
```

## Radius

| Key | Value | Use |
| --- | --- | --- |
| `xs` | 2 | Not assigned to any component yet |
| `sm` | 4 | Lozenges, tooltips, small icon tiles (`ThemeIcon` up to 28px) |
| `md` | 6 | Default: buttons, inputs, navigation items, alerts, `Paper` (cards, tiles), table and feed frames, the activity feed's detail well, modals |
| `lg` | 8 | Menus, popovers, dropdowns, toasts |
| `full` | `9999px` | Anything round: avatars, page numbers in the paging bar, dots, count badges, pills (a box wider than tall becomes a pill) |

Components already carry their radius through theme defaults; set `radius` only on a new component, by this table.

## Elevation

| Level | Surface | Shadow | Use |
| --- | --- | --- | --- |
| Sunken | `--mmerp-color-elevation-surface-sunken` | none | A well inside the page: group and total rows, unavailable cells; a table's header row sits a step deeper (`--mmerp-color-table-header`) |
| Default | `--mmerp-color-elevation-surface` | none | The page and everything flat on it; framed with `withBorder` |
| Raised | surface | `shadow="xs"` | Reserved for a card that can be dragged; no screen has one yet |
| Overlay | surface | `md` (`0 8px 12px #1E1F2126, 0 0 1px #1E1F214F`) | Menus, popovers, modals, toasts: the kit applies it |

A card on the page is `Paper withBorder`, never a shadow.

### Filling cards and sections

Everything that holds information has a background it reads from a token, so a theme fills it without touching a component. By default cards are white and sections take the page's colour, so nothing looks filled. A theme is a CSS file in `packages/ui/src/tokens/` (the only place for colour values), imported in `styles/index.css` after `tokens.css`, that sets these on `:root[data-theme='<name>']`:

| Token | Default | Sets |
| --- | --- | --- |
| `--mmerp-color-body` | `#FFFFFF` | The page behind the cards |
| `--mmerp-color-card` | the surface | Framed cards |
| `--mmerp-color-section` | the page's colour | Flat sections |
| `--mmerp-section-padding` | 16px | Room at the sides of a section, of the page header's text and the first tab over it and of a page form's footer, so their text lines up |
| `--mmerp-section-gap` | `0` | Space between two sections |
| `--mmerp-section-radius` | `0` | A section's corners |
| `--mmerp-section-rule` | 1px `border` | The rule between two sections; `none` when they are filled |

Set them on `:root`, not on an element inside the page: tokens that follow another one are resolved there. `KeyFacts` tiles and the page's own sections in a context column (`SectionStack filled`, which sets the section tokens itself, none of them followed by another) keep the sunken surface. The page header, a list page's table with its paging, and the inbox are sections too. Sections inside a card, a dialog or a drawer stay flat on it.

A new card or section carries `data-mmerp-surface` (`card`, `section` or `overlay`) and paints `background: var(--mmerp-surface)`. What must cover something under it (a sticky cell or bar, a timeline bullet) paints `var(--mmerp-surface)` too, which is always the colour it sits on.

## Sizes

| What | Value | Where |
| --- | --- | --- |
| Control (button, input, select, pagination, `ActionIcon`), wherever it sits | 30px, `size="sm"` (default); 40px among a form section's fields and in a modal's body (a lines table and `ModalFooter` keep 30px) | `--mmerp-control-height`, raised to `--mmerp-control-height-lg` by the kit's form layout and dialog body |
| Small control (`Button`, `ActionIcon` with `size="xs"`) | 24px | `--mmerp-control-height-xs` |
| Touch target below 1024px | 44px | `--mmerp-touch-target`, the kit's `styles/global.css` |
| Header | 48px | `--mmerp-header-height`, the kit's `AppShell` |
| Navigation | 240px, 56px collapsed; items 32px | `app/AppLayout.tsx`, `AppLayout.module.css` |
| Table row / header row | 40px / 36px; `density="compact"` 32 / 28, `"comfortable"` 48 / 40 | `--mmerp-table-row-height[-compact\|-comfortable]`, `--mmerp-table-header-height[-compact\|-comfortable]`; the kit's `Table`, `LinesTable` |
| Grid cell (timesheet) | 30px | `CellGrid.module.css` |
| Scrollbar (`ScrollArea`) | 8px; in a table it runs between the sticky header and footer | the kit's `ScrollArea`, `DataTable.module.css` |
| Scrollbar (option list) | 8px, inside the popup and clear of its rounded corners; a search box above the list does not scroll | the kit's `options.module.css` |
| Inbox list | 360px | `--mmerp-side-width` |
| Content width (form sections, a form page) | 1200px | `--mmerp-content-width`, applied by `FormSection` and `Page centered` |
| A new master record's form (`NewRecordView`) | 840px, its section list 200px beside it from 1280px | `--mmerp-form-width`, `--mmerp-form-nav-width`, `layoutWidth.form`/`formNav`; `FormColumns` |
| Record or document page (`RecordPage`, `DocumentPage`) | The whole width, as a list, header included; the main column beside the context column, one column below 1024px | `packages/ui/src/blocks/page/RecordLayout.module.css` |
| A record's or document's context column (`RecordColumns`) | 30% of the columns, at least 340px and at most 560px | `--mmerp-context-width`, `--mmerp-context-width-max`, `layoutWidth.context`/`contextMax` |
| A record's value grid (`FieldGrid`) | Values: one column, two from 520px, three from 900px of the section's own width (container queries); inputs: one column, six from 520px (half a row, a third when short) | `packages/ui/src/blocks/detail/FieldGrid.module.css` |
| Side panel, side-column tab | 480px | `--mmerp-aside-width`, `readingWidth` (`page/Page.tsx`) |
| Breakpoints | `sm` 768, `md` 1024 (navigation becomes a drawer, tables become cards), `lg` 1280 (design size) | `breakpoint` (`@mmerp/ui`) |

Stacking order (`--mmerp-z-index-*`, `zIndex` in the kit tokens; the kit applies it, screens set none): `action-bar` 100 (a record's actions at the bottom of a narrow screen), `navigation` 101 (the navigation drawer, over that bar), `modal` 200 (dialogs and drawers), `popup` 300 (menus, option lists, tooltips, toasts, over any dialog they open from). A `z-index` of 1 or 2 inside one component (sticky table cells) stays a literal.

Filter bar sizes live in `--mmerp-filter-width-*` (`filterWidth` in the kit tokens) and only the filter components read them: `search` 280 and `searchMin` 160 (the search box, narrowing when the bar is full), `chip` 320 (the widest a filter chip grows before its value truncates), `menu` 240 (a chip's dropdown), `menuSearch` 320 (a chip's dropdown with a search box, whose names run longer). Areas set no size apart from the column widths of a lines table (`forms.md`).

## Icons

Tabler icons (`@tabler/icons-react`), outline, stroke 1.5, always through `icon`:

| Constant | Size | Use |
| --- | --- | --- |
| `icon.text` | 16 | In text, tables, inputs |
| `icon.button` | 18 | In every button, alerts, icon buttons |
| `icon.empty` | 24 | Empty-state illustration icon |

Decorative icons are `aria-hidden` and always sit next to text.

## Motion

The kit's own transitions only (menus, modals, toasts), `--mmerp-motion-duration` (150ms); reduced motion turns them off. No page transitions, no animation for decoration.
