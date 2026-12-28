import { TreeList as KitTreeList, type TreeListProps } from '@mmerp/ui'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { MoreActions } from './MoreActions'

export type { TreeNode } from '@mmerp/ui'

type Props<T> = Omit<TreeListProps<T>, 'actions' | 'hiddenLabel'> & {
  // Secondary actions of a node, as menu items of the "…" menu at its end.
  menu?: (item: T) => ReactNode
}

// TreeList shows a hierarchy as indented rows joined by guide lines; every branch folds.
export function TreeList<T>({ menu, ...props }: Props<T>) {
  const { t } = useTranslation()
  return <KitTreeList {...props} actions={menu && ((item) => <MoreActions>{menu(item)}</MoreActions>)} hiddenLabel={(count) => t('shared.tree.hidden', { count })} />
}
