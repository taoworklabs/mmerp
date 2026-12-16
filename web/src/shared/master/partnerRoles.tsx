import { Anchor, Panel, RecordLink, Stack } from '@mmerp/ui'
import { IconBuildingCommunity, IconBuildingStore, IconTruckDelivery, type Icon as TablerIcon } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { api, unwrap, type PartnerRole } from '@/shared/api/core'
import { useCan } from '@/shared/auth/me'
import { StatusBadge } from '@/shared/ui/StatusBadge'
import { icon } from '@/shared/ui/theme'
import { masterKeys } from './keys'

// Where each role's page is and how it reads; a link is only a URL, so no area is imported.
const roleKinds: Record<string, { path: string; label: string; icon: TablerIcon }> = {
  'sales.customer': { path: '/sales/customers', label: 'shared.partner.role.customer', icon: IconBuildingStore },
  'purchase.supplier': { path: '/purchase/suppliers', label: 'shared.partner.role.supplier', icon: IconTruckDelivery },
}

// usePartnerRoles: the customers and suppliers made over the partner that the user may see.
export function usePartnerRoles(partner: number) {
  return useQuery({
    queryKey: masterKeys.partners.roles(partner),
    queryFn: () => unwrap(api.GET('/partners/{id}/roles', { params: { path: { id: partner } } })),
  })
}

function RoleLink({ role }: { role: PartnerRole }) {
  const { t } = useTranslation()
  const kind = roleKinds[role.type]
  if (!kind) return null
  return (
    <RecordLink
      leading={<kind.icon {...icon.text} aria-hidden />}
      title={<Anchor render={<Link to={`${kind.path}/${role.id}`} />}>{role.code}</Anchor>}
      badge={<StatusBadge tone={role.active ? 'success' : 'neutral'}>{t(role.active ? 'shared.partner.role.active' : 'shared.partner.role.inactive')}</StatusBadge>}
      meta={`${t(kind.label)} · ${role.org_unit_name}`}
    />
  )
}

// PartnerRoles is a record aside's list of the partner's roles: on a partner's page all of them,
// on a customer's or supplier's the others (`except` the record itself). It leaves no trace while
// loading, failing or with none to show.
export function PartnerRoles({ partner, title, except }: { partner: number; title: string; except?: { type: string; id: number } }) {
  const roles = usePartnerRoles(partner)
  const shown = (roles.data?.items ?? []).filter((r) => roleKinds[r.type] && !(r.type === except?.type && r.id === except.id))
  if (!shown.length) return null
  return (
    <Panel plain title={title}>
      <Stack gap="md" role="list" aria-label={title}>
        {shown.map((r) => (
          <div key={`${r.type}-${r.id}`} role="listitem">
            <RoleLink role={r} />
          </div>
        ))}
      </Stack>
    </Panel>
  )
}

// PartnerLink is the partner a customer or supplier is made over, as its relations show it: its
// code, opening the partner's page for who may see partners.
export function PartnerLink({ id, code }: { id: number; code: string }) {
  const { t } = useTranslation()
  const canSee = useCan('partner.view')
  return (
    <RecordLink
      leading={<IconBuildingCommunity {...icon.text} aria-hidden />}
      title={canSee ? <Anchor render={<Link to={`/sales/partners/${id}`} />}>{code}</Anchor> : code}
      meta={t('shared.partner.shared_identity')}
    />
  )
}
