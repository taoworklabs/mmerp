import { IconCircle, IconCircleCheckFilled, IconCircleHalf2 } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'
import { icon } from '../theme'
import type { Maybe, Place, Stage } from './types'
import { whenPresent } from './Unavailable'
import classes from './value.module.css'

const looks = {
  none: { mark: IconCircle, color: 'neutral', word: 'shared.progress.none' },
  partial: { mark: IconCircleHalf2, color: 'info', word: 'shared.progress.partial' },
  full: { mark: IconCircleCheckFilled, color: 'success', word: 'shared.progress.full' },
} as const satisfies Record<Stage, unknown>

// ProgressValue is how far something has come: an empty, half or full ring and its word. what and
// notApplicable are i18n keys. A column's heading or a field's label says what it is; on a phone's
// card and on a line among others nothing does, so its name leads.
export function ProgressValue({ value, place, what, notApplicable }: { value: Maybe<Stage>; place: Place; what: string; notApplicable?: string }) {
  const { t } = useTranslation()
  const shown = whenPresent(
    value,
    (stage) => {
      const { mark: Mark, color, word } = looks[stage]
      return (
        <span className={classes.stage}>
          <Mark {...icon.text} color={`var(--mmerp-color-icon-${color})`} aria-hidden />
          {t(word)}
        </span>
      )
    },
    notApplicable,
  )
  if (place === 'detail') return shown
  return (
    <span className={classes.progress} data-place={place} data-absent={value === null || undefined}>
      <span className={classes.what}>{t(what)}:</span>
      {shown}
    </span>
  )
}
