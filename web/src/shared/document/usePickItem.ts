import type { FieldValues, UseFormReturn } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { notifyUndo } from '@/shared/ui/notify'
import { replaceItem, type CatalogueItem, type ItemLine } from './lineItem'

// usePickItem is what picking an item in line i's cell does: the line takes the item's values
// (replaceItem), a toast offers to undo when that replaced what the user typed or changed the
// unit under the quantity, and focus moves on to the quantity, its value selected to type over
// (to the description first if that is still empty).
export function usePickItem<T extends FieldValues>(form: UseFormReturn<T>, lines = 'lines') {
  const { t } = useTranslation()
  const { setValue, getValues, setFocus, formState } = form as unknown as UseFormReturn<FieldValues>
  const put = (path: string, line: object) => {
    for (const [k, v] of Object.entries(line)) setValue(`${path}.${k}`, v, { shouldDirty: true, shouldValidate: formState.isSubmitted })
  }
  const focus = (path: string) =>
    requestAnimationFrame(() => {
      const description = getValues(`${path}.description`) as string | undefined
      setFocus(description ? `${path}.quantity` : `${path}.description`, { shouldSelect: true })
    })

  // previous is the item id the line held before this pick: the item field has already taken
  // the new one, while the line's other values are still the old item's.
  return (i: number, item: CatalogueItem, previous: string | null) => {
    const path = `${lines}.${i}`
    const before = { ...(getValues(path) as ItemLine) }
    const was: ItemLine = { ...before, item_id: previous }
    if (previous === String(item.id)) return focus(path)
    const { next, replaced, unit } = replaceItem(was, item)
    put(path, next)
    focus(path)
    const said = [
      replaced.length > 0 && t('shared.lines.replaced', { n: i + 1, item: item.code, fields: replaced.map((f) => t(`shared.lines.field.${f}`)).join(', ') }),
      unit && t('shared.lines.unit_changed', { n: i + 1, ...unit }),
    ].filter(Boolean)
    if (said.length === 0) return
    notifyUndo(said.join(' '), t('shared.undo'), () => {
      put(path, { ...was, catalogue: before.catalogue })
      requestAnimationFrame(() => setFocus(`${path}.item_id`))
    })
  }
}
