import { ActionIcon, Group, Tooltip } from '@mmerp/ui'
import { IconMail, IconPhone } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'
import { icon } from './theme'

type Props = {
  // Left out when empty: the record has none, or the user may not read it.
  phone?: string | null
  email?: string | null
}

// ContactActions calls or writes to a record's contact from its page header, beside the subtitle:
// links (tel:, mailto:) as icons, each named in its tooltip; the values themselves are read and
// edited in the record's contact section.
export function ContactActions({ phone, email }: Props) {
  const { t } = useTranslation()
  if (!phone && !email) return null
  const call = phone && t('shared.contact.call', { phone })
  const write = email && t('shared.contact.email', { email })
  return (
    <Group gap="xxs" wrap={false} render={<span />}>
      {phone && call && (
        <Tooltip label={call}>
          <ActionIcon variant="subtle" tone="neutral" aria-label={call} render={<a href={`tel:${phone.replace(/\s/g, '')}`} />}>
            <IconPhone {...icon.button} />
          </ActionIcon>
        </Tooltip>
      )}
      {email && write && (
        <Tooltip label={write}>
          <ActionIcon variant="subtle" tone="neutral" aria-label={write} render={<a href={`mailto:${email}`} />}>
            <IconMail {...icon.button} />
          </ActionIcon>
        </Tooltip>
      )}
    </Group>
  )
}
