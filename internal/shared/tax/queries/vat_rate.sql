-- name: VatRates :many
-- Highest rate first, none last.
SELECT code, valid_from, valid_to FROM tax.vat_rates
ORDER BY CASE WHEN code = 'none' THEN NULL ELSE code::numeric END DESC NULLS LAST;

-- name: VatRatesOn :many
SELECT code FROM tax.vat_rates
WHERE (valid_from IS NULL OR valid_from <= sqlc.arg(on_date)::date) AND (valid_to IS NULL OR valid_to >= sqlc.arg(on_date)::date);

-- name: CreateVatRate :exec
INSERT INTO tax.vat_rates (code, valid_from, valid_to) VALUES ($1, $2, $3);

-- name: UpdateVatRate :execrows
UPDATE tax.vat_rates SET valid_from = $2, valid_to = $3 WHERE code = $1;
