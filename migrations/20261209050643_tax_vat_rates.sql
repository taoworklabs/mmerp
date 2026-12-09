CREATE SCHEMA tax;

-- The VAT rates a line or item may carry. The code is the percent in its shortest form, or
-- none (not subject to VAT); a line may use a rate only on dates within its validity.
CREATE TABLE tax.vat_rates (
    code       text PRIMARY KEY CONSTRAINT vat_rates_code_check CHECK (code = 'none' OR code ~ '^(0|[1-9][0-9]?)(\.[0-9]?[1-9])?$'),
    valid_from date,
    valid_to   date,
    CONSTRAINT vat_rates_dates_check CHECK (valid_to >= valid_from)
);

INSERT INTO tax.vat_rates (code) VALUES ('none'), ('0'), ('5'), ('8'), ('10');

ALTER TABLE item.items DROP CONSTRAINT items_vat_rate_check,
    ADD CONSTRAINT items_vat_rate_fkey FOREIGN KEY (vat_rate) REFERENCES tax.vat_rates;
ALTER TABLE sales.lines DROP CONSTRAINT lines_vat_rate_check,
    ADD CONSTRAINT lines_vat_rate_fkey FOREIGN KEY (vat_rate) REFERENCES tax.vat_rates;
ALTER TABLE sales.invoice_lines DROP CONSTRAINT invoice_lines_vat_rate_check,
    ADD CONSTRAINT invoice_lines_vat_rate_fkey FOREIGN KEY (vat_rate) REFERENCES tax.vat_rates;
ALTER TABLE purchase.order_lines DROP CONSTRAINT order_lines_vat_rate_check,
    ADD CONSTRAINT order_lines_vat_rate_fkey FOREIGN KEY (vat_rate) REFERENCES tax.vat_rates;
ALTER TABLE purchase.invoice_lines DROP CONSTRAINT invoice_lines_vat_rate_check,
    ADD CONSTRAINT invoice_lines_vat_rate_fkey FOREIGN KEY (vat_rate) REFERENCES tax.vat_rates;
