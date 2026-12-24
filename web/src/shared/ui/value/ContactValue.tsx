import { ActionIcon, Anchor, Tooltip } from '@mmerp/ui'
import { IconCheck, IconCopy } from '@tabler/icons-react'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { ContactActions } from '../ContactActions'
import { icon } from '../theme'
import type { Maybe, Place } from './types'
import { whenPresent } from './Unavailable'
import { shortCode } from './entity'
import classes from './value.module.css'

const scheme = { phone: 'tel:', email: 'mailto:' }

// ContactValue is a phone or an email, written out to be read and copied; on a record's page it also
// calls or writes, and on a line under a title it is the action alone.
export function ContactValue({ kind, value, place }: { kind: keyof typeof scheme; value: string; place: Place }) {
  if (place === 'inline') return <ContactActions {...{ [kind]: value }} />
  const href = scheme[kind] + (kind === 'phone' ? value.replace(/\s/g, '') : value)
  return (
    <span className={classes.contact}>
      {place === 'detail' ? <Anchor render={<a href={href} />}>{value}</Anchor> : <span>{value}</span>}
      <CopyButton value={value} />
    </span>
  )
}

// CodeValue is a code in a column of its own. A phone's card leaves out one that is not there: with
// no heading beside it, a dash would not say what is missing.
export function CodeValue({ value, place }: { value: Maybe<string>; place: Place }) {
  const shown = whenPresent(value, (code) => {
    const short = place === 'detail' ? code : shortCode(code)
    return (
      <span className={classes.code} title={short === code ? undefined : code}>
        {short}
      </span>
    )
  })
  return value === null || value === '' ? <span className={classes.noCode}>{shown}</span> : shown
}

// CopyButton copies a value and says so. Browsers offer the clipboard only over HTTPS: without it there
// is no button, and the text is still there to select.
function CopyButton({ value }: { value: string }) {
  const { t } = useTranslation()
  const [copied, setCopied] = useState(false)
  useEffect(() => {
    if (!copied) return
    const timer = setTimeout(() => setCopied(false), 1500)
    return () => clearTimeout(timer)
  }, [copied])
  if (!navigator.clipboard) return null
  const label = copied ? t('shared.value.copied') : t('shared.value.copy', { value })
  return (
    <span className={classes.copy}>
      <Tooltip label={label}>
        <ActionIcon
          variant="subtle"
          tone="neutral"
          size="xs"
          aria-label={label}
          onClick={() =>
            void navigator.clipboard.writeText(value).then(
              () => setCopied(true),
              // Refused by the browser: the text can still be selected.
              () => setCopied(false),
            )
          }
        >
          {copied ? <IconCheck {...icon.text} /> : <IconCopy {...icon.text} />}
        </ActionIcon>
      </Tooltip>
    </span>
  )
}
