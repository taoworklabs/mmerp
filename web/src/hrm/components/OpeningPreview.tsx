import { useTranslation } from 'react-i18next'
import { DocumentPreview } from '@/shared/document'
import { formatMonth } from '@/shared/i18n'
import { orgUnit } from '@/shared/master'
import { amount, dong, figure } from '@/shared/value'
import { useOpening } from '../hooks/useOpening'
import { openingDocType } from '../keys'

// OpeningPreview is the summary of a legal entity's opening figures in the approval inbox; its strings
// live in the meta translations, since it loads outside the hrm screens.
export default function OpeningPreview({ id }: { id: number }) {
  const { t } = useTranslation()
  return (
    <DocumentPreview
      docType={openingDocType}
      query={useOpening(id)}
      rows={(o) => {
        const sum = (k: 'taxable' | 'tax') => (o.pays ?? []).reduce((n, x) => n + x[k], 0)
        return [
          [t('hrm.payroll.legal_entity'), orgUnit.as('reference').render({ name: o.legal_entity_name }, 'detail')],
          [t('hrm.opening.first_month'), formatMonth(o.first_month)],
          o.nothing_paid && [t('hrm.opening.paid_before'), t('hrm.opening.nothing_paid')],
          o.pays === null && [t('hrm.payroll_opening.name'), t('hrm.opening.cannot_approve')],
          // Only for who may see pay.
          !!o.pays?.length && [t('hrm.opening.people_paid'), figure.render({ value: String(new Set(o.pays.map((x) => x.employee.id)).size) }, 'detail')],
          !!o.pays?.length && [t('hrm.opening.taxable'), amount.render(dong(sum('taxable')), 'detail')],
          !!o.pays?.length && [t('hrm.opening.tax'), amount.render(dong(sum('tax')), 'detail')],
        ]
      }}
    />
  )
}
