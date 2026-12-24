import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import type { Transfer } from '@/shared/api/hrm'
import { DocumentPreview } from '@/shared/document'
import { formatDate } from '@/shared/i18n'
import { orgUnit } from '@/shared/master'
import { Unavailable } from '@/shared/ui/value'
import { useTransfer } from '../hooks/useTransfer'
import { transferDocType } from '../keys'
import { employee, employeeOf } from '../values'

type Place = Transfer['next']

const unit = (p: Place) => orgUnit.as('reference').render({ name: p.org_unit_name }, 'detail')
const manager = (p: Place) => employee.as('reference').render(p.manager_name ? { name: p.manager_name, code: p.manager_code } : null, 'detail')

// change reads from what to what, or the value once when it stays. by tells two values apart.
function change({ previous, next }: Transfer, by: keyof Place, show: (p: Place) => ReactNode) {
  if (previous[by] === next[by]) return show(next)
  return (
    <>
      {show(previous)} → {show(next)}
    </>
  )
}

// TransferPreview is the read-only view of a transfer in the approval inbox: what changes, from
// what to what. It is loaded outside the hrm screens, so its strings live in the meta translations.
export default function TransferPreview({ id }: { id: number }) {
  const { t } = useTranslation()
  return (
    <DocumentPreview
      docType={transferDocType}
      query={useTransfer(id)}
      rows={(x) => [
        [t('hrm.transfer.employee'), employee.as('reference').render(employeeOf(x), 'detail')],
        [t('hrm.transfer.date'), formatDate(x.effective_date)],
        [t('hrm.transfer.org_unit'), change(x, 'org_unit_name', unit)],
        [t('hrm.transfer.job_title'), change(x, 'job_title_name', (p) => p.job_title_name ?? <Unavailable why="absent" />)],
        [t('hrm.transfer.manager'), change(x, 'manager_code', manager)],
        !!x.reason && [t('hrm.transfer.reason'), x.reason],
      ]}
    />
  )
}
