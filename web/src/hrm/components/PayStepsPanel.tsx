import { Button } from '@mmerp/ui'
import { IconChevronLeft, IconChevronRight } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { api, unwrap, type PayrollLine } from '@/shared/api/hrm'
import { QueryView } from '@/shared/ui/QueryView'
import { SidePanel } from '@/shared/ui/SidePanel'
import { icon } from '@/shared/ui/theme'
import { hrmKeys } from '../keys'
import { PayStepsView } from './PayStepsView'

// PayStepsPanel tells how the pay of one line of a payroll came about, beside the table; lines are in the
// order the table has them, to go from one to the next.
export function PayStepsPanel({ payroll, version, lines, employee, onOpen, onClose }: { payroll: number; version: number; lines: PayrollLine[]; employee: number | null; onOpen: (id: number) => void; onClose: () => void }) {
  const { t } = useTranslation()
  const at = lines.findIndex((l) => l.employee_id === employee)
  const line = lines[at]
  const steps = useQuery({
    queryKey: [...hrmKeys.payrolls.steps(payroll, employee ?? 0), version],
    queryFn: () => unwrap(api.GET('/hrm/payrolls/{id}/lines/{employee_id}/steps', { params: { path: { id: payroll, employee_id: employee! } } })),
    enabled: !!line,
    // Each load is an audited read.
    refetchOnWindowFocus: false,
  })
  const go = (by: number) => {
    const to = lines[at + by]
    if (to) onOpen(to.employee_id)
  }
  return (
    <SidePanel
      title={line ? `${line.employee_code} · ${line.employee_name}` : ''}
      open={!!line}
      onOpenChange={(o) => !o && onClose()}
      actions={
        <>
          <Button variant="default" leftSection={<IconChevronLeft {...icon.button} />} disabled={at <= 0} onClick={() => go(-1)}>
            {t('hrm.steps.previous')}
          </Button>
          <Button variant="default" rightSection={<IconChevronRight {...icon.button} />} disabled={at < 0 || at >= lines.length - 1} onClick={() => go(1)}>
            {t('hrm.steps.next')}
          </Button>
        </>
      }
    >
      {line && <QueryView query={steps}>{(p) => <PayStepsView steps={p} />}</QueryView>}
    </SidePanel>
  )
}
