import { Text, Tooltip } from '@mmerp/ui'
import { IconInfoCircle } from '@tabler/icons-react'
import { useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { formatNumber } from '@/shared/i18n'
import { icon } from '@/shared/ui/theme'
import type { CatalogueItem } from './lineItem'
import classes from './LineCells.module.css'

// LineUnit is a line's unit after its quantity: the item's, as picked or as saved.
export function LineUnit({ index, lines = 'lines' }: { index: number; lines?: string }) {
  const unit = useWatch({ name: `${lines}.${index}.unit` }) as string | undefined
  return (
    unit && (
      <Text size="sm" tone="dimmed">
        {unit}
      </Text>
    )
  )
}

// LinePrice marks a unit price that differs from the catalogue's, known for an item picked in
// this form: in Sales a lower price counts as a discount when the document goes for approval.
export function LinePrice({ index, lines = 'lines' }: { index: number; lines?: string }) {
  const { t } = useTranslation()
  const [price, item] = useWatch({ name: [`${lines}.${index}.unit_price`, `${lines}.${index}.catalogue`] }) as [number | null, CatalogueItem | undefined]
  if (!item || price == null || price === item.price) return null
  const label = t('shared.lines.list_price', { price: formatNumber(item.price) })
  return (
    <Tooltip label={label}>
      <Text render={<span />} role="img" tone="dimmed" aria-label={label} className={classes.mark}>
        <IconInfoCircle {...icon.text} />
      </Text>
    </Tooltip>
  )
}
