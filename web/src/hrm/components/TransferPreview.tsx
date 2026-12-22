import { useTranslation } from 'react-i18next'
import { DocumentPreview } from '@/shared/document'
import { formatDate } from '@/shared/i18n'
import { useTransfer } from '../hooks/useTransfer'
import { transferDocType } from '../keys'

// TransferPreview is the read-only view of a transfer in the approval inbox: what changes, from
// what to what. It is loaded outside the hrm screens, so its strings live in the meta translations.
export default function TransferPreview({ id }: { id: number }) {
  const { t } = useTranslation()
  const change = (from: string | null, to: string | null) => (from === to ? (to ?? '—') : `${from ?? '—'} → ${to ?? '—'}`)
  return (
    <DocumentPreview
      docType={transferDocType}
      query={useTransfer(id)}
      rows={(x) => [
        [t('hrm.transfer.employee'), `${x.employee_code} · ${x.employee_name}`],
        [t('hrm.transfer.date'), formatDate(x.effective_date)],
        [t('hrm.transfer.org_unit'), change(x.previous.org_unit_name, x.next.org_unit_name)],
        [t('hrm.transfer.job_title'), change(x.previous.job_title_name, x.next.job_title_name)],
        [t('hrm.transfer.manager'), change(x.previous.manager_name, x.next.manager_name)],
        !!x.reason && [t('hrm.transfer.reason'), x.reason],
      ]}
    />
  )
}
