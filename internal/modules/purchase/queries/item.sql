-- name: ItemsByID :many
SELECT * FROM item.items WHERE id = ANY(@ids::bigint[]);

-- name: ItemOptionsBase :many
-- data:base
SELECT id, code, name FROM item.items;

-- name: LineItemsBase :many
-- data:base
SELECT id, code, name, unit, price, vat_rate, active, tracking, allow_negative, version FROM item.items;

-- name: OrderItemIDs :many
-- The items an order's stored lines hold.
SELECT DISTINCT item_id FROM purchase.order_lines WHERE order_id = $1;
