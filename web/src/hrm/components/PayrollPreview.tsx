import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { DocumentPreview } from '@/shared/document'
import { formatDate, formatMonth } from '@/shared/i18n'
import { orgUnit } from '@/shared/master'
import { Notice } from '@/shared/ui/Notice'
import { amount, dong, figure } from '@/shared/value'
import { usePayroll } from '../hooks/usePayroll'
import { payrollDocType } from '../keys'
import { employee, personOf } from '../values'

// PayrollPreview is the read-only summary of a payroll in the approval inbox: department totals
// only; its strings live in the meta translations, since it loads outside the hrm screens.
export default function PayrollPreview({ id }: { id: number }) {
  const { t } = useTranslation()
  return (
    <DocumentPreview
      docType={payrollDocType}
      query={usePayroll(id)}
      notice={(p) =>
        p.sources_changed && (
          <Notice tone="warning">{t('hrm.payroll.sources_changed')}</Notice>
        )
      }
      rows={(p) => {
        const sum = (k: 'gross' | 'net' | 'cost' | 'employees') => p.totals.reduce((n, x) => n + x[k], 0)
        return [
          [t('hrm.payroll.legal_entity'), orgUnit.as('reference').render({ name: p.legal_entity_name }, 'detail')],
          [t('hrm.payroll.kind'), t(`hrm.payroll.kind.${p.kind}`)],
          p.employee && [t('hrm.payroll.employee'), employee.as('reference').render(personOf(p.employee), 'detail')],
          ...(p.kind === 'separate' ? [] : [[t('hrm.payroll.month'), formatMonth(p.period_start.slice(0, 7))] as [string, string]]),
          [t('hrm.payroll.pay_date'), formatDate(p.pay_date)],
          ...(p.calendar_date && p.calendar_date !== p.pay_date ? [[t('hrm.payroll.calendar_date'), formatDate(p.calendar_date)] as [string, string]] : []),
          // Of one person, for who may see pay only.
          ...(p.kind === 'leaving' && p.totals.length === 0
            ? []
            : ([
          [t('hrm.payroll.employees'), figure.render({ value: String(sum('employees')) }, 'detail')],
          [t('hrm.payroll.gross'), amount.render(dong(sum('gross')), 'detail')],
          [t('hrm.payroll.net'), amount.render(dong(sum('net')), 'detail')],
          [t('hrm.payroll.cost'), amount.render(dong(sum('cost')), 'detail')],
              ] as [string, ReactNode][])),
        ]
      }}
    />
  )
}
