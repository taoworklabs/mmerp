import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { api, unwrap } from '@/shared/api/core'
import { masterKeys } from './keys'

// useVatRates names the VAT rates of the catalogue; `options(date)` keeps those a line dated
// `date` may carry (all without a date). The server checks the date again on save.
export function useVatRates() {
  const { t } = useTranslation()
  const list = useQuery({ queryKey: masterKeys.vatRates(), queryFn: () => unwrap(api.GET('/vat-rates')) })
  const label = (code: string) => (code === 'none' ? t('shared.vat.none') : t('shared.vat.rate', { rate: code }))
  const options = (date?: string | null) =>
    (list.data?.rates ?? [])
      .filter((r) => !date || ((!r.valid_from || r.valid_from <= date) && (!r.valid_to || r.valid_to >= date)))
      .map((r) => ({ value: r.code, label: label(r.code) }))
  return { label, options, query: list }
}
