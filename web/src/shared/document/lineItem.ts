// An item as the catalogue gives it to a document line.
export type CatalogueItem = { id: number; code: string; name: string; unit: string; price: number; vat_rate: string }

// The fields of a line an item decides. catalogue is the item as picked in this form; a line
// read from a saved draft has none, so what the catalogue gave it is unknown.
export type ItemLine = {
  item_id: string | null
  item_code: string
  description: string
  quantity: string
  unit_price: number | null
  vat_rate: string | null
  unit?: string
  catalogue?: CatalogueItem
}

// A value the user typed rather than took from the item: lost when another item replaces it.
export type Replaced = 'description' | 'unit_price' | 'vat_rate'

export type ItemChange<L extends ItemLine> = {
  next: L
  // What the user had typed that the new item's values replace.
  replaced: Replaced[]
  // The unit before and after, when the quantity kept is now in another unit.
  unit?: { from: string; to: string }
}

const defaultOf = (item: CatalogueItem, f: Replaced) => (f === 'description' ? item.name : f === 'unit_price' ? item.price : item.vat_rate)

// replaceItem puts `item` on a line. Price, VAT rate, unit and code follow the item; so does the
// description, which is printed for the customer and must not describe the previous item.
// Quantity and discount are the user's and stay. Values the user had typed are reported, so the
// change can offer to undo.
export function replaceItem<L extends ItemLine>(line: L, item: CatalogueItem): ItemChange<L> {
  const before = line.catalogue
  const next: L = {
    ...line,
    item_id: String(item.id),
    item_code: item.code,
    description: item.name,
    unit_price: item.price,
    vat_rate: item.vat_rate,
    unit: item.unit,
    catalogue: item,
  }
  const replaced = (['description', 'unit_price', 'vat_rate'] as const).filter((f) => {
    const was = line[f]
    if (was === null || was === '' || was === defaultOf(item, f)) return false
    // Unknown origin (a saved line, or typed before any item): the user's, to be safe.
    return !before || was !== defaultOf(before, f)
  })
  const unit = line.item_id && line.unit && line.unit !== item.unit ? { from: line.unit, to: item.unit } : undefined
  return { next, replaced, unit }
}
