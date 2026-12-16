-- name: OnHandListBase :many
-- data:base
-- Zero balances stay hidden; "key" is unique per balance row, for stable pages.
SELECT b.warehouse_id || ':' || b.item_id || ':' || coalesce(b.lot_id, 0) || ':' || coalesce(b.serial_id, 0) AS key,
       b.warehouse_id, w.code AS warehouse_code, b.item_id, i.code AS item_code, i.name AS item_name, i.unit,
       l.code AS lot_code, l.expiry AS lot_expiry, s.code AS serial_code, b.quantity::text AS quantity
FROM stock.balances b
JOIN stock.warehouses w ON w.id = b.warehouse_id
JOIN item.items i ON i.id = b.item_id
LEFT JOIN stock.lots l ON l.id = b.lot_id
LEFT JOIN stock.serials s ON s.id = b.serial_id
WHERE b.quantity <> 0;

-- name: StockCardOpening :one
SELECT coalesce(sum(quantity), 0)::text AS quantity
FROM stock.moves
WHERE warehouse_id = @warehouse_id::bigint AND item_id = @item_id AND date < @from_date::date;

-- name: StockCardMoves :many
SELECT m.id, m.date, m.doc_type, m.doc_id, coalesce(d.number, '') AS number, l.code AS lot_code, s.code AS serial_code,
       m.quantity::text AS quantity, m.value
FROM stock.moves m
LEFT JOIN record.documents d ON d.id = m.doc_id AND d.doc_type = m.doc_type
LEFT JOIN stock.lots l ON l.id = m.lot_id
LEFT JOIN stock.serials s ON s.id = m.serial_id
WHERE m.warehouse_id = @warehouse_id::bigint AND m.item_id = @item_id AND m.date BETWEEN @from_date::date AND @to_date::date
ORDER BY m.date, m.id;

-- name: ItemLevels :many
-- What each warehouse holds of an item, lots and serials summed; warehouses holding none are left out.
SELECT w.id, w.code, w.name, sum(b.quantity)::numeric(15, 3)::text AS on_hand
FROM stock.balances b JOIN stock.warehouses w ON w.id = b.warehouse_id
WHERE b.item_id = @item_id
GROUP BY w.id
HAVING sum(b.quantity) <> 0
ORDER BY lower(w.code), w.id;

-- name: ItemExists :one
SELECT EXISTS (SELECT 1 FROM item.items WHERE id = @item_id);

-- name: StockItems :many
-- Active items with stock matching q in code or name, for stock document lines.
SELECT id, code, name, unit, tracking FROM item.items
WHERE active AND tracking <> 'none' AND (@q::text = '' OR code ILIKE '%' || @q || '%' OR name ILIKE '%' || @q || '%')
ORDER BY code, id
LIMIT 50;
