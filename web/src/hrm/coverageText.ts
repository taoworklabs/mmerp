import type { TFunction } from 'i18next'
import type { LineCoverage } from '@/shared/api/hrm'

// coverageText says of one contribution what became of it, and why as far as the reader may know.
export function coverageText(t: TFunction, c: LineCoverage) {
  const what = c.open ? t('hrm.payroll.coverage.open') : c.by ? t('hrm.payroll.coverage.covered_by', { by: c.by }) : t(`hrm.payroll.coverage.${c.coverage}`)
  return t('hrm.payroll.coverage.item', { name: c.name, what: c.reason ? t('hrm.payroll.coverage.because', { what, reason: c.reason }) : what })
}
