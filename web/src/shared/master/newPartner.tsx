import { Button, Stack, Text } from '@mmerp/ui'
import { useEffect, useRef, useState, type ReactNode } from 'react'
import { useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { api, ApiError, unwrap, type Partner, type PartnerIdentity, type PartnerPatch } from '@/shared/api/core'
import { useCan } from '@/shared/auth/me'
import { defineFields, defineKind, type Access, type EditorProps, type Field, type RecordForm } from '@/shared/detail'
import { RemoteSelect, type RemoteRow } from '@/shared/ui/form'
import { Notice } from '@/shared/ui/Notice'
import { masterKeys, usePartner } from './keys'

// NewPartnerRole is a new customer or supplier as its form holds it: the identity typed in, or the
// partner picked to build on.
export type NewPartnerRole = Omit<PartnerPatch, 'version' | '$schema'> & { partner_id?: number | null }

const identityKeys = ['name', 'tax_code', 'address', 'phone', 'email', 'contact_name'] as const

// partnerOf is what creating the role sends for its partner: the one picked, or a new one with the
// identity typed in (already normalised by its fields).
export function partnerOf(v: NewPartnerRole): { partner_id: number } | { partner: PartnerIdentity } {
  if (v.partner_id) return { partner_id: v.partner_id }
  return {
    partner: {
      name: v.name ?? '',
      tax_code: v.tax_code ?? null,
      address: v.address ?? null,
      phone: v.phone ?? null,
      email: v.email ?? null,
      contact_name: v.contact_name ?? null,
    },
  }
}

// takenPartnerId: the partner already holding the typed tax code, when that is why creating failed.
export function takenPartnerId(err: unknown): number | undefined {
  if (!(err instanceof ApiError) || err.code !== 'partner_tax_code_taken') return undefined
  const id = err.params.partner_id
  return typeof id === 'number' ? id : undefined
}

const searchPartners = async (q: string) => (await unwrap(api.GET('/partners', { params: { query: { q: q || undefined, page_size: 20 } } }))).items

function PartnerEditor({ id, label, value, onChange, error, options }: EditorProps<number | null | undefined>) {
  return (
    <RemoteSelect
      id={id}
      label={label}
      error={error}
      value={value ?? null}
      onChange={onChange}
      current={options.current as RemoteRow | undefined}
      queryKey={masterKeys.partners.picker}
      search={searchPartners}
    />
  )
}

const f = defineFields<NewPartnerRole>()

type Text = {
  // The picker's label ("Đối tác có sẵn").
  pick: string
  takenTitle: string
  // Names the partner holding the tax code.
  taken: (p: Partner) => string
  use: string
}

// useNewPartnerRole is the partner side of a new customer's or supplier's form. Who may see partners
// may pick one, which fills the identity and locks it; a tax code another partner holds is refused
// by the API, and the notice offers that partner instead. refused tells the adapter's create a
// failure it has handled.
export function useNewPartnerRole(form: RecordForm, text: Text): { identity: Access; pick: Field<NewPartnerRole>[]; notice: ReactNode; refused: (err: unknown) => boolean } {
  const canPick = useCan('partner.view')
  const [taken, setTaken] = useState<number>()
  const picked = useWatch({ control: form.control, name: 'partner_id' }) as number | null | undefined
  const partner = usePartner(picked ?? undefined)
  const filled = useRef<number | null>(null)
  useEffect(() => {
    const p = partner.data
    if (picked && p && filled.current !== picked) {
      for (const k of identityKeys) form.setValue(k, p[k] ?? (k === 'name' ? '' : null), { shouldDirty: true })
      form.clearErrors()
      filled.current = picked
    } else if (!picked && filled.current) {
      // A cleared pick leaves blank inputs for a new company, not the dropped partner's identity.
      for (const k of identityKeys) form.setValue(k, k === 'name' ? '' : null, { shouldDirty: true })
      filled.current = null
    }
  }, [picked, partner.data, form])

  const kind = defineKind<number | null | undefined>({ display: (v) => String(v), Editor: PartnerEditor, options: { current: partner.data }, width: 420 })
  const pick = canPick ? [f.field('partner_id', kind, { label: text.pick, access: 'editable' })] : []
  // The notice stays until the next answer: removed now, its button would no longer submit.
  const use = (p: Partner) => form.setValue('partner_id', p.id, { shouldDirty: true })
  return {
    identity: picked ? 'readonly' : 'editable',
    pick,
    notice: taken !== undefined && <TakenPartner id={taken} text={text} onUse={use} />,
    refused: (err) => {
      const id = takenPartnerId(err)
      setTaken(id)
      return id !== undefined
    },
  }
}

// TakenPartner names the partner holding the typed tax code and offers to make the role over it;
// the button submits the form once the partner is in place.
function TakenPartner({ id, text, onUse }: { id: number; text: Text; onUse: (p: Partner) => void }) {
  const { t } = useTranslation()
  const partner = usePartner(id)
  if (partner.isPending) return null
  if (partner.isError) return <Notice tone="danger">{t('shared.error.partner_tax_code_taken')}</Notice>
  const p = partner.data
  return (
    <Notice tone="warning" announce="alert" title={text.takenTitle}>
      <Stack gap="sm" align="start">
        <Text size="sm">{text.taken(p)}</Text>
        <Button type="submit" variant="default" onClick={() => onUse(p)}>
          {text.use}
        </Button>
      </Stack>
    </Notice>
  )
}
