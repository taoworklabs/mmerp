// Every colour, size and spacing of the app; gen-tokens turns these into the --mmerp-* CSS variables.
// The ramps take their values from @atlaskit/tokens, Copyright 2019 Atlassian Pty Ltd, Apache-2.0.
// Ramps run from palest (0) to darkest (9). Only the roles below read a step, so CSS never names one.
const primary = ['#E9F2FE', '#CFE1FD', '#8FB8F6', '#669DF1', '#4688EC', '#357DE8', '#1868DB', '#1558BC', '#123263', '#1C2B42'] as const
const success = ['#EFFFD6', '#D3F1A7', '#B3DF72', '#94C748', '#82B536', '#6A9A23', '#5B7F24', '#4C6B1F', '#37471F', '#28311B'] as const
const warning = ['#FFF5DB', '#FCE4A6', '#FBC828', '#FCA700', '#F68909', '#E06C00', '#BD5B00', '#9E4C00', '#693200', '#3A2C1F'] as const
const danger = ['#FFECEB', '#FFD5D2', '#FD9891', '#F87168', '#F15B50', '#E2483D', '#C9372C', '#AE2E24', '#5D1F1A', '#42221F'] as const
const info = primary
// Discovery marks what is new or in beta, nothing else.
const discovery = ['#F8EEFE', '#EED7FC', '#D8A0F7', '#C97CF4', '#BF63F3', '#AF59E1', '#964AC0', '#803FA5', '#48245D', '#35243F'] as const
// The one neutral ramp; its first two steps double as borders, so tints start one step darker.
const gray = ['#F8F8F8', '#F0F1F2', '#DDDEE1', '#DDDEE1', '#B4B7BD', '#7D818A', '#6B6E76', '#505258', '#3B3D42', '#292A2E'] as const

export type ColorName = 'primary' | 'success' | 'warning' | 'danger' | 'info' | 'discovery' | 'gray'

// The step each role takes from its tone's ramp. Gray's palest step vanishes on white, so the neutral
// tone's tints and edge sit deeper.
const toneRole = {
  'background-subtlest': { step: 0, neutral: 1 },
  'background-subtler': { step: 1, neutral: 2 },
  'background-bold': { step: 6 },
  'background-bold-hovered': { step: 7 },
  text: { step: 7 },
  'text-bolder': { step: 8 },
  'border-subtle': { step: 2, neutral: 4 },
  border: { step: 6 },
  icon: { step: 6 },
} as const satisfies Record<string, { step: number; neutral?: number }>

export const tokens = {
  color: {
    ramp: { primary, success, warning, danger, info, discovery, gray },
    toneRole,
    semantic: {
      text: gray[9],
      dimmed: gray[7],
      placeholder: gray[6],
      disabled: gray[1],
      border: '#0000001A',
      'border-subtle': '#0000000F',
      body: '#FFFFFF',
      // Text and icons on a filled control, apart from body so a theme can tint the page alone.
      'on-fill': '#FFFFFF',
      error: danger[7],
      'elevation-surface': '#FFFFFF',
      'elevation-surface-sunken': gray[0],
      // A framed card and a flat section of a page; a theme fills either by giving it its own colour.
      card: 'var(--mmerp-color-elevation-surface)',
      section: 'var(--mmerp-color-body)',
      'table-header': '#F4F5F6',
      'input-border': '#00000026',
      'overlay-backdrop': '#1E1F2166',
      link: primary[6],
      // What is chosen (a row, a day, a tab), apart from primary so either can change alone.
      'background-selected': primary[0],
      'background-selected-bold': primary[6],
      'text-selected': primary[7],
      'border-selected': primary[6],
      // Where the keyboard or an open list is, never what is chosen.
      'border-focused': primary[6],
      'border-focused-quiet': gray[5],
      'background-hovered': gray[1],
      // Checkboxes and radios are small, so their edge is stronger than an input's.
      'border-control': gray[4],
      // The unfilled part of a line or ring: a spinner, a timeline.
      track: gray[2],
      skeleton: gray[1],
      'background-tooltip': gray[9],
      scrollbar: gray[4],
      'scrollbar-hovered': gray[6],
    },
    // Decorative: picked for distinctness in avatars/tags, never meaning. Each pair is tuned for AA text contrast.
    decorative: {
      blue: { bg: '#E7F5FF', text: '#1864AB' },
      teal: { bg: '#E6FCF5', text: '#087F5B' },
      violet: { bg: '#F3F0FF', text: '#5F3DC4' },
      // Darkened from #D9480F (3.95:1, fails AA at Avatar's 12px text): #BF3F0D clears 4.5:1.
      orange: { bg: '#FFF4E6', text: '#BF3F0D' },
      pink: { bg: '#FFF0F6', text: '#A61E4D' },
      cyan: { bg: '#E3FAFC', text: '#0B7285' },
      grape: { bg: '#F8F0FC', text: '#862E9C' },
      indigo: { bg: '#EDF2FF', text: '#364FC7' },
    },
  },
  fontFamily: "'Inter Variable', system-ui, sans-serif",
  fontWeight: { regular: 400, medium: 500, semibold: 600, heading: 650 },
  // Lines sit on a 4px grid: 12/16, 14/20, 16/24, 20/24.
  fontSize: { xs: 12, sm: 14, md: 14, lg: 16, xl: 20 },
  lineHeight: { xs: 1.34, sm: 1.43, md: 1.43, lg: 1.5, xl: 1.2 },
  heading: {
    h1: { size: 24, lineHeight: 1.17 },
    h2: { size: 16, lineHeight: 1.25 },
    h3: { size: 14, lineHeight: 1.43 },
  },
  space: { xxxs: 2, xxs: 4, xs: 8, sm: 12, md: 16, lg: 24, xl: 32, xxl: 48 },
  // Radius follows role: tags 4; controls, frames and modals 6; menus 8; full for anything round
  // (avatars, dots, pills), a pill when the box is wider than tall.
  radius: { xs: 2, sm: 4, md: 6, lg: 8, full: '9999px' },
  // A page's sections are flat, parted by a rule; their text sits in from the page's edge, level with
  // the first tab's. A theme that fills them gives them a gap and a radius, and drops the rule.
  section: { padding: 16, gap: 0, radius: 0, rule: '1px solid var(--mmerp-color-border)' },
  // Only overlays cast a shadow.
  shadow: {
    xs: '0 1px 1px #1E1F2140, 0 0 1px #1E1F214F',
    sm: '0 1px 1px #1E1F2140, 0 0 1px #1E1F214F',
    md: '0 8px 12px #1E1F2126, 0 0 1px #1E1F214F',
  },
  controlHeight: { xs: 24, sm: 30, lg: 40 },
  // Table rows per density; the header row is a step shorter than a body row.
  tableRowHeight: { compact: 32, standard: 40, comfortable: 48 },
  tableHeaderHeight: { compact: 28, standard: 36, comfortable: 40 },
  // form and formNav are a new record's form and the section list beside it.
  // context and contextMax bound a record page's aside (relations, files, activity), which grows with the page.
  layoutWidth: { content: 1200, form: 840, formNav: 200, side: 360, aside: 480, context: 340, contextMax: 560 },
  filterWidth: { search: 280, searchMin: 160, chip: 320, menu: 240, menuSearch: 320 },
  // The app's top bar; toasts sit right under it.
  headerHeight: 48,
  motionDuration: 150,
  touchTarget: 44,
  // Stacking of what floats over the page: a narrow screen's action bar, the navigation drawer over
  // it, dialogs and drawers over both, then floating lists, menus, tooltips and toasts over any
  // dialog they open from.
  zIndex: { actionBar: 100, navigation: 101, modal: 200, popup: 300 },
} as const

// md is where navigation becomes a drawer (1024px), lg where it stops auto-collapsing (1280px).
export const breakpoint = { xs: '36em', sm: '48em', md: '64em', lg: '80em', xl: '96em' } as const

// Icon sizes: 16px in text, tables and xs buttons, 18px in sm buttons, 24px in empty states.
export const icon = {
  text: { size: 16, stroke: 1.5 },
  button: { size: 18, stroke: 1.5 },
  empty: { size: 24, stroke: 1.5 },
} as const

export type Space = keyof typeof tokens.space
export type Radius = keyof typeof tokens.radius
export type FontSize = keyof typeof tokens.fontSize
export type DecorativeColor = keyof typeof tokens.color.decorative
