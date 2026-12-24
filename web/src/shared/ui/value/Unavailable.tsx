import { VisuallyHidden } from '@mmerp/ui'
import { IconLock } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { icon } from '../theme'
import type { Maybe, Missing } from './types'
import classes from './value.module.css'

const isMissing = (v: unknown): v is Missing => typeof v === 'object' && v !== null && 'missing' in v

// whenPresent draws a value that is there, else says why it is not, so no kind of value repeats the cases.
// notApplicable is an i18n key, for a kind that has words of its own for it ("Không cần giao").
export function whenPresent<V>(value: Maybe<V>, draw: (value: V) => ReactNode, notApplicable?: string): ReactNode {
  if (value === null || value === '') return <Unavailable why="absent" />
  if (isMissing(value)) return <Unavailable why={value.missing} notApplicable={notApplicable} />
  return draw(value)
}

// Unavailable says why there is no value: never filled in, not something this record has, or not for
// this viewer. Only the first is a dash.
export function Unavailable({ why, notApplicable = 'shared.value.not_applicable' }: { why: Missing['missing']; notApplicable?: string }) {
  const { t } = useTranslation()
  switch (why) {
    case 'absent':
      return (
        <span className={classes.quiet}>
          <span aria-hidden>–</span>
          <VisuallyHidden>{t('shared.value.absent')}</VisuallyHidden>
        </span>
      )
    case 'notApplicable':
      return <span className={classes.quiet}>{t(notApplicable)}</span>
    case 'restricted':
      return (
        <span className={classes.missing}>
          <IconLock {...icon.text} aria-hidden />
          {t('shared.sensitive.no_permission')}
        </span>
      )
  }
}
