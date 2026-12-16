package app_test

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5"

	"github.com/taoworklabs/mmerp/internal/app"
	"github.com/taoworklabs/mmerp/internal/platform"
	"github.com/taoworklabs/mmerp/internal/platform/pgtest"
	"github.com/taoworklabs/mmerp/migrations"
)

// salesFixture: company C with teams A and B; staff of A, staff of B, a catalogue admin;
// a customer of A, an item, and a draft quotation of A.
type salesFixture struct {
	*jobsFixture
	staffA, staffB  *client
	catalog         *client
	company, a      int64
	customer, quote int64
	item            int64
}

func newSalesFixture(t *testing.T, products []string) *salesFixture {
	pool := pgtest.New(t)
	if err := app.CreateAdmin(t.Context(), pool, "admin", "Admin", "correct horse"); err != nil {
		t.Fatal(err)
	}
	e := env(t, pool, products)
	f := &salesFixture{jobsFixture: &jobsFixture{t: t, system: e.SystemPool, env: e}}
	f.admin = f.login("admin")
	f.company = f.id(f.admin, "/api/org-units", `{"parent_id":null,"kind":"company","name":"C","tax_code":"0100000001","legal_name":"Công ty TNHH C","address":"1 Tràng Tiền"}`)
	f.a = f.id(f.admin, "/api/org-units", fmt.Sprintf(`{"parent_id":%d,"kind":"department","name":"Kinh doanh A"}`, f.company))
	b := f.id(f.admin, "/api/org-units", fmt.Sprintf(`{"parent_id":%d,"kind":"department","name":"Kinh doanh B"}`, f.company))
	user := func(login string, unit any, roles ...string) *client {
		id := f.id(f.admin, "/api/users", fmt.Sprintf(`{"login":%q,"name":%q,"password":"correct horse"}`, login, login))
		for _, r := range roles {
			product, role, _ := strings.Cut(r, ".")
			f.id(f.admin, fmt.Sprintf("/api/users/%d/roles", id), fmt.Sprintf(`{"product":%q,"role":%q,"org_unit_id":%v}`, product, role, unit))
		}
		return f.login(login)
	}
	f.staffA, f.staffB = user("staff_a", f.a, "sales.staff", "partner.editor"), user("staff_b", b, "sales.staff", "partner.editor")
	catalog := user("catalog", "null", "item.admin")
	return f.withData(catalog)
}

func (f *salesFixture) withData(catalog *client) *salesFixture {
	f.catalog = catalog
	item := f.id(catalog, "/api/items", `{"code":"BUT","name":"Bút bi","unit":"hộp","price":10005,"vat_rate":"8","active":true}`)
	f.item = item
	f.customer = f.id(f.staffA, "/api/sales/customers", fmt.Sprintf(`{"code":"KH1","partner":{"name":"Công ty Ánh Dương","tax_code":"0312345678",
		"address":"5 Nguyễn Huệ","phone":null,"email":null,"contact_name":"Chị Hương"},"payment_terms":"30 ngày","org_unit_id":%d,"active":true}`, f.a))
	f.quote = f.id(f.staffA, "/api/sales/quotes", fmt.Sprintf(`{"request_id":"7d7c1a52-6c8e-4f7a-9d0e-1f2a3b4c5d6e","date":"2026-03-10",
		"org_unit_id":%d,"customer_id":%d,"valid_until":"2026-12-31","delivery_date":null,"payment_terms":"30 ngày","delivery_terms":null,"note":null,
		"lines":[{"item_id":%d,"description":"Bút bi xanh","quantity":"12","unit_price":10005,"discount_percent":"5","vat_rate":"8"}]}`, f.a, f.customer, item))
	return f
}

func (f *salesFixture) moveQuote(to string) {
	f.t.Helper()
	var d struct{ Version int32 }
	_ = json.Unmarshal(f.ok(f.staffA, "GET", fmt.Sprintf("/api/sales/quotes/%d", f.quote), "", 200), &d)
	f.ok(f.staffA, "POST", fmt.Sprintf("/api/documents/sales.quote/%d/transitions", f.quote), fmt.Sprintf(`{"to":%q,"version":%d}`, to, d.Version), 200)
}

// A posted quotation prints the same after its customer and the seller are edited; team B
// can neither print nor open it.
func TestPrintQuote(t *testing.T) {
	f := newSalesFixture(t, []string{"sales"})
	f.work([]string{"sales"})
	params := fmt.Sprintf(`{"id":%d}`, f.quote)
	draft := f.printed(f.staffA, "sales.quote", params)
	// 12 × 10,005 = 120,060, less 5 % (6,003) = 114,057, VAT 9,124.56 → 9,125: 123,182.
	for _, want := range []string{"BÁO GIÁ", "BG-2026-00001", "Công ty Ánh Dương", "Bút bi xanh", "114.057", "9.125", "123.182", "Công ty TNHH C", "BẢN NHÁP"} {
		if !strings.Contains(draft[0], want) {
			t.Errorf("no %q in %q", want, draft[0])
		}
	}
	if j := f.print(f.staffB, "sales.quote", params); j.Code == nil || *j.Code != "not_found" {
		t.Fatalf("B prints: %+v", j)
	}
	f.ok(f.staffB, "GET", fmt.Sprintf("/api/sales/quotes/%d", f.quote), "", 404)

	f.moveQuote("posted")
	first := f.printed(f.staffA, "sales.quote", params)
	f.ok(f.staffA, "PUT", fmt.Sprintf("/api/sales/customers/%d", f.customer), fmt.Sprintf(`{"partner":{"name":"Công ty Mới","tax_code":null,
		"address":null,"phone":null,"email":null,"contact_name":null},"payment_terms":null,"org_unit_id":%d,"active":true}`, f.a), 204)
	f.ok(f.admin, "PUT", fmt.Sprintf("/api/org-units/%d", f.company), `{"parent_id":null,"kind":"company","name":"C","legal_name":"Công ty Cổ phần C"}`, 204)
	if again := f.printed(f.staffA, "sales.quote", params); !slices.Equal(again, first) || strings.Contains(first[0], "BẢN NHÁP") {
		t.Fatalf("reprint differs:\n%q\n%q", again, first)
	}
}

// PATCH tells a left-out field from a null one by the keys of the body; the customer and its
// partner each check their own version.
func TestPatchCustomerAndPartner(t *testing.T) {
	f := newSalesFixture(t, []string{"sales"})
	path := fmt.Sprintf("/api/sales/customers/%d", f.customer)
	var c struct {
		PartnerID      int64   `json:"partner_id"`
		Version        int32   `json:"version"`
		PartnerVersion int32   `json:"partner_version"`
		PaymentTerms   *string `json:"payment_terms"`
		Active         bool    `json:"active"`
		Partner        struct {
			Name        string  `json:"name"`
			Phone       *string `json:"phone"`
			ContactName *string `json:"contact_name"`
		} `json:"partner"`
	}
	if err := json.Unmarshal(f.ok(f.staffA, "PATCH", path, `{"version":1,"payment_terms":null}`, 200), &c); err != nil ||
		c.PaymentTerms != nil || !c.Active || c.Version != 2 || c.PartnerVersion != 1 {
		t.Fatalf("patch customer: %+v %v", c, err)
	}
	wantCode(t, f.staffA.do("PATCH", path, `{"version":2,"active":null}`), 422, "invalid_request")
	wantCode(t, f.staffA.do("PATCH", path, `{"version":1,"active":false}`), 409, "version_conflict")

	partner := fmt.Sprintf("/api/partners/%d", c.PartnerID)
	var p struct {
		Name        string  `json:"name"`
		Phone       *string `json:"phone"`
		ContactName *string `json:"contact_name"`
		Version     int32   `json:"version"`
	}
	if err := json.Unmarshal(f.ok(f.staffA, "PATCH", partner, `{"version":1,"phone":"0909","contact_name":null}`, 200), &p); err != nil ||
		p.Name != "Công ty Ánh Dương" || p.Phone == nil || *p.Phone != "0909" || p.ContactName != nil || p.Version != 2 {
		t.Fatalf("patch partner: %+v %v", p, err)
	}
	wantCode(t, f.staffA.do("PATCH", partner, `{"version":2,"name":null}`), 422, "invalid_request")
	wantCode(t, f.staffA.do("PATCH", partner, `{"version":1,"name":"X"}`), 409, "version_conflict")
	if err := json.Unmarshal(f.ok(f.staffA, "GET", path, "", 200), &c); err != nil || c.Version != 2 || c.PartnerVersion != 2 || *c.Partner.Phone != "0909" {
		t.Fatalf("customer after both: %+v %v", c, err)
	}
	// B cannot see the customer.
	wantCode(t, f.staffB.do("PATCH", path, `{"version":2}`), 404, "not_found")
}

// With Sales off, quotations and customers read and print; nothing writes, and no write
// action is offered.
func TestSalesProductOff(t *testing.T) {
	f := newSalesFixture(t, []string{"sales"})
	off := newSalesFixtureOn(f, nil)
	f.work(nil)
	var q struct {
		AllowedActions []string `json:"allowed_actions"`
	}
	_ = json.Unmarshal(f.ok(off, "GET", fmt.Sprintf("/api/sales/quotes/%d", f.quote), "", 200), &q)
	if !slices.Equal(q.AllowedActions, []string{"print"}) {
		t.Fatalf("actions with Sales off: %v", q.AllowedActions)
	}
	f.ok(off, "GET", fmt.Sprintf("/api/sales/customers/%d", f.customer), "", 200)
	customer := fmt.Sprintf(`{"code":"KH9","partner":{"name":"Khách 9","tax_code":null,"address":null,"phone":null,"email":null,
		"contact_name":null},"payment_terms":null,"org_unit_id":%d,"active":true}`, f.a)
	wantCode(t, off.do("POST", "/api/sales/customers", customer), 403, "product_not_enabled")
	wantCode(t, off.do("PUT", fmt.Sprintf("/api/sales/customers/%d", f.customer), strings.Replace(customer, `"code":"KH9",`, "", 1)), 403, "product_not_enabled")
	wantCode(t, off.do("POST", fmt.Sprintf("/api/sales/quotes/%d/order", f.quote), ""), 403, "product_not_enabled")
	wantCode(t, off.do("POST", fmt.Sprintf("/api/documents/sales.quote/%d/transitions", f.quote), `{"to":"posted","version":1}`), 403, "product_not_enabled")
	if pages := f.printed(off, "sales.quote", fmt.Sprintf(`{"id":%d}`, f.quote)); !strings.Contains(pages[0], "Công ty Ánh Dương") {
		t.Fatalf("print with Sales off: %q", pages[0])
	}
}

// Customers alone are Sales data: with Sales off, its area still shows. Items belong
// to no product, so they alone are nobody's data.
func TestSalesCatalogueIsData(t *testing.T) {
	pool := pgtest.New(t)
	if err := app.CreateAdmin(t.Context(), pool, "admin", "Admin", "correct horse"); err != nil {
		t.Fatal(err)
	}
	e := env(t, pool, []string{"sales"})
	f := &jobsFixture{t: t, system: e.SystemPool, env: e}
	admin := f.login("admin")
	// Without a code, the item gets one issued.
	f.id(admin, "/api/items", `{"name":"Bút bi","unit":"hộp","price":10005,"vat_rate":"8","active":true}`)
	unit := f.id(admin, "/api/org-units", `{"parent_id":null,"kind":"company","name":"C"}`)
	withData := func() []string {
		f.env = env(t, pool, nil)
		var me struct {
			ProductsWithData []string `json:"products_with_data"`
		}
		_ = json.Unmarshal(f.ok(f.login("admin"), "GET", "/api/me", "", 200), &me)
		return me.ProductsWithData
	}
	if got := withData(); len(got) != 0 {
		t.Fatalf("products with data, items only: %v", got)
	}
	f.env = env(t, pool, []string{"sales"})
	f.id(f.login("admin"), "/api/sales/customers", fmt.Sprintf(`{"partner":{"name":"Khách","tax_code":null,"address":null,"phone":null,"email":null,
		"contact_name":null},"payment_terms":null,"org_unit_id":%d,"active":true}`, unit))
	if got := withData(); !slices.Equal(got, []string{"sales"}) {
		t.Fatalf("products with data: %v", got)
	}
}

// newSalesFixtureOn signs staff of A in again on a server running with products.
func newSalesFixtureOn(f *salesFixture, products []string) *client {
	f.env = env(f.t, f.env.Pool, products)
	return f.login("staff_a")
}

// The tenant administrator works in every product with no role of its own, but sees no
// salary without one.
func TestAdminHoldsBusinessPermissions(t *testing.T) {
	f := newSalesFixture(t, []string{"hrm", "sales"})
	var me struct{ Permissions map[string][]string }
	_ = json.Unmarshal(f.ok(f.admin, "GET", "/api/me", "", 200), &me)
	if !slices.Contains(me.Permissions["sales"], "sales.quote.edit") || !slices.Contains(me.Permissions["hrm"], "hrm.employee.edit") ||
		slices.Contains(me.Permissions["hrm"], "hrm.salary.view") || slices.Contains(me.Permissions["hrm"], "hrm.employee.sensitive") {
		t.Fatalf("admin permissions: %v", me.Permissions)
	}
	f.ok(f.admin, "GET", fmt.Sprintf("/api/sales/quotes/%d", f.quote), "", 200)
	f.id(f.admin, "/api/sales/customers", fmt.Sprintf(`{"code":"KH2","partner":{"name":"Khách 2","tax_code":null,"address":null,"phone":null,"email":null,
		"contact_name":null},"payment_terms":null,"org_unit_id":%d,"active":true}`, f.a))
}

// The partner migration, run on customers made before it: one tax code (trimmed) is one
// partner, named after its newest customer; a later customer of that tax code in the same
// org unit gets a partner of its own; Sales roles get the matching partner roles.
func TestPartnerMigration(t *testing.T) {
	const partnerInit = "20261023090622_partner_init.sql"
	pool := pgtest.Empty(t)
	ctx := t.Context()
	before := fstest.MapFS{}
	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() >= partnerInit || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		b, err := fs.ReadFile(migrations.FS, e.Name())
		if err != nil {
			t.Fatal(err)
		}
		before[e.Name()] = &fstest.MapFile{Data: b}
	}
	if err := platform.Migrate(ctx, pool, before); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO iam.org_units (id, kind, name) OVERRIDING SYSTEM VALUE VALUES (1, 'company', 'U1'), (2, 'company', 'U2');
		INSERT INTO iam.users (id, login, name, password_hash) OVERRIDING SYSTEM VALUE VALUES (1, 'staff', 'staff', 'x'), (2, 'viewer', 'viewer', 'x');
		INSERT INTO iam.user_roles (user_id, product, role, org_unit_id) VALUES (1, 'sales', 'staff', 1), (2, 'sales', 'viewer', NULL);
		INSERT INTO sales.customers (id, code, name, tax_code, org_unit_id) OVERRIDING SYSTEM VALUE VALUES
			(1, 'KHA', 'A', '0101 ', 1), (2, 'KHB', 'B', '0101', 2), (3, 'KHC', 'C', NULL, 1), (4, 'KHD', 'D', '0101', 1);
		UPDATE sales.customers SET phone = '', address = ' x ' WHERE id = 3`); err != nil {
		t.Fatal(err)
	}
	if err := platform.Migrate(ctx, pool, migrations.FS); err != nil {
		t.Fatal(err)
	}
	rows, _ := pool.Query(ctx, `SELECT c.code || ':' || p.code || ':' || p.name || ':' || coalesce(p.tax_code, '-')
		FROM sales.customers c JOIN partner.partners p ON p.id = c.partner_id ORDER BY c.id`)
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if want := []string{"KHA:DT00001:B:0101", "KHB:DT00001:B:0101", "KHC:DT00002:C:-", "KHD:DT00003:D:-"}; err != nil || !slices.Equal(got, want) {
		t.Fatalf("customers %v %v, want %v", got, err, want)
	}
	var phone, address *string
	if err := pool.QueryRow(ctx, `SELECT p.phone, p.address FROM partner.partners p JOIN sales.customers c ON c.partner_id = p.id WHERE c.id = 3`).Scan(&phone, &address); err != nil ||
		phone != nil || address == nil || *address != "x" {
		t.Fatalf("C's identity not cleaned: phone %v, address %v, %v", phone, address, err)
	}
	rows, _ = pool.Query(ctx, `SELECT user_id || ':' || role || ':' || coalesce(org_unit_id::text, '*') FROM iam.user_roles WHERE product = 'partner' ORDER BY user_id`)
	roles, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if want := []string{"1:editor:1", "2:viewer:*"}; err != nil || !slices.Equal(roles, want) {
		t.Fatalf("roles %v %v", roles, err)
	}
	var last int64
	if err := pool.QueryRow(ctx, `SELECT last FROM numbering.series WHERE code = 'partner.partner' AND prefix = 'DT'`).Scan(&last); err != nil || last != 3 {
		t.Fatalf("series %d %v", last, err)
	}
}

func TestItemMigration(t *testing.T) {
	const itemInit = "20261023084903_item_init.sql"
	pool := pgtest.Empty(t)
	ctx := t.Context()
	before := fstest.MapFS{}
	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() >= itemInit || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		b, err := fs.ReadFile(migrations.FS, e.Name())
		if err != nil {
			t.Fatal(err)
		}
		before[e.Name()] = &fstest.MapFile{Data: b}
	}
	if err := platform.Migrate(ctx, pool, before); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO iam.org_units (id, kind, name) OVERRIDING SYSTEM VALUE VALUES (1, 'company', 'U1'), (2, 'company', 'U2');
		INSERT INTO iam.users (id, login, name, password_hash) OVERRIDING SYSTEM VALUE VALUES
			(1, 'staff', 'staff', 'x'), (2, 'manager', 'manager', 'x'), (3, 'viewer', 'viewer', 'x'), (4, 'admin', 'admin', 'x');
		INSERT INTO iam.user_roles (user_id, product, role, org_unit_id) VALUES
			(1, 'sales', 'staff', 1), (2, 'sales', 'manager', 2), (3, 'sales', 'viewer', NULL), (4, 'sales', 'catalog_admin', 2);
		INSERT INTO sales.items (id, code, name, unit, price, vat_rate) OVERRIDING SYSTEM VALUE VALUES
			(7, 'HH7', 'A', 'cái', 100, '10'), (9, 'HH9', 'B', 'cái', 200, 'none');
		INSERT INTO numbering.series (code, prefix, last) VALUES ('sales.item', 'SP', 9)`); err != nil {
		t.Fatal(err)
	}
	if err := platform.Migrate(ctx, pool, migrations.FS); err != nil {
		t.Fatal(err)
	}
	rows, _ := pool.Query(ctx, `SELECT id::text || ':' || code FROM item.items ORDER BY id`)
	items, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if want := []string{"7:HH7", "9:HH9"}; err != nil || !slices.Equal(items, want) {
		t.Fatalf("items %v %v, want %v", items, err, want)
	}
	rows, _ = pool.Query(ctx, `SELECT user_id || ':' || role || ':' || coalesce(org_unit_id::text, '*') FROM iam.user_roles
		WHERE product = 'item' ORDER BY user_id, role`)
	roles, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if want := []string{"1:viewer:1", "2:viewer:2", "3:viewer:*", "4:admin:*", "4:viewer:2"}; err != nil || !slices.Equal(roles, want) {
		t.Fatalf("roles %v %v, want %v", roles, err, want)
	}
	var left int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM iam.user_roles WHERE product = 'sales' AND role = 'catalog_admin'`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("catalog_admin rows left %d %v", left, err)
	}
	var prefix string
	var last int64
	if err := pool.QueryRow(ctx, `SELECT prefix, last FROM numbering.series WHERE code = 'item.item'`).Scan(&prefix, &last); err != nil || prefix != "SP" || last != 9 {
		t.Fatalf("series %q %d %v", prefix, last, err)
	}
	var old int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM numbering.series WHERE code = 'sales.item'`).Scan(&old); err != nil || old != 0 {
		t.Fatalf("sales.item series left %d %v", old, err)
	}
}

// move sends a document of the sales area to a status, reading its version first.
func (f *salesFixture) move(docType, path string, id int64, to string) {
	f.t.Helper()
	var d struct{ Version int32 }
	_ = json.Unmarshal(f.ok(f.staffA, "GET", fmt.Sprintf("/api/sales/%s/%d", path, id), "", 200), &d)
	f.ok(f.staffA, "POST", fmt.Sprintf("/api/documents/%s/%d/transitions", docType, id), fmt.Sprintf(`{"to":%q,"version":%d}`, to, d.Version), 200)
}

// A posted invoice and a posted receipt print the same after the customer and the seller are
// edited; team B can print neither.
func TestPrintInvoiceAndReceipt(t *testing.T) {
	f := newSalesFixture(t, []string{"sales"})
	f.work([]string{"sales"})
	inv, rc, year := f.paid()

	invParams, rcParams := fmt.Sprintf(`{"id":%d}`, inv), fmt.Sprintf(`{"id":%d}`, rc)
	invoice, receipt := f.printed(f.staffA, "sales.invoice", invParams), f.printed(f.staffA, "sales.receipt", rcParams)
	for _, want := range []string{"HOÁ ĐƠN BÁN HÀNG", "HB-" + year + "-00001", "DH-" + year + "-00001", "Công ty Ánh Dương", "Bút bi xanh", "123.182", "Công ty TNHH C"} {
		if !strings.Contains(invoice[0], want) {
			t.Errorf("no %q in invoice %q", want, invoice[0])
		}
	}
	for _, want := range []string{"PHIẾU THU", "PT-" + year + "-00001", "Công ty Ánh Dương", "Chuyển khoản", "100.000", "HB-" + year + "-00001"} {
		if !strings.Contains(receipt[0], want) {
			t.Errorf("no %q in receipt %q", want, receipt[0])
		}
	}
	for _, c := range [][2]string{{"sales.invoice", invParams}, {"sales.receipt", rcParams}} {
		if j := f.print(f.staffB, c[0], c[1]); j.Code == nil || *j.Code != "not_found" {
			t.Fatalf("B prints %s: %+v", c[0], j)
		}
	}
	f.ok(f.staffA, "PUT", fmt.Sprintf("/api/sales/customers/%d", f.customer), fmt.Sprintf(`{"partner":{"name":"Công ty Mới","tax_code":null,
		"address":null,"phone":null,"email":null,"contact_name":null},"payment_terms":null,"org_unit_id":%d,"active":true}`, f.a), 204)
	f.ok(f.admin, "PUT", fmt.Sprintf("/api/org-units/%d", f.company), `{"parent_id":null,"kind":"company","name":"C","legal_name":"Công ty Cổ phần C"}`, 204)
	if again := f.printed(f.staffA, "sales.invoice", invParams); !slices.Equal(again, invoice) {
		t.Fatalf("invoice reprint differs:\n%q\n%q", again, invoice)
	}
	if again := f.printed(f.staffA, "sales.receipt", rcParams); !slices.Equal(again, receipt) {
		t.Fatalf("receipt reprint differs:\n%q\n%q", again, receipt)
	}

}

// paid posts an order from the quotation, an invoice of all of it and a receipt of 100 000 đ,
// all dated as the order; it returns the invoice, the receipt and their year.
func (f *salesFixture) paid() (inv, rc int64, year string) {
	f.t.Helper()
	f.moveQuote("posted")
	var o struct {
		ID   int64
		Date string
	}
	_ = json.Unmarshal(f.ok(f.staffA, "POST", fmt.Sprintf("/api/sales/quotes/%d/order", f.quote), "", 200), &o)
	_ = json.Unmarshal(f.ok(f.staffA, "GET", fmt.Sprintf("/api/sales/orders/%d", o.ID), "", 200), &o)
	f.move("sales.order", "orders", o.ID, "posted")
	year = o.Date[:4]
	inv = f.id(f.staffA, "/api/sales/invoices", fmt.Sprintf(`{"request_id":"0d7c1a52-6c8e-4f7a-9d0e-1f2a3b4c5d6e","order_id":%d,
		"date":%q,"note":null,"lines":[{"order_position":1,"quantity":"12"}]}`, o.ID, o.Date))
	f.move("sales.invoice", "invoices", inv, "posted")
	rc = f.id(f.staffA, "/api/sales/receipts", fmt.Sprintf(`{"request_id":"1d7c1a52-6c8e-4f7a-9d0e-1f2a3b4c5d6e","date":%q,
		"org_unit_id":%d,"customer_id":%d,"method":"bank","note":null,"allocations":[{"invoice_id":%d,"amount":100000}]}`, o.Date, f.a, f.customer, inv))
	f.move("sales.receipt", "receipts", rc, "posted")
	return inv, rc, year
}

// With Sales off, a posted invoice and receipt read and print, and offer nothing else.
func TestInvoiceAndReceiptProductOff(t *testing.T) {
	f := newSalesFixture(t, []string{"sales"})
	inv, rc, year := f.paid()
	// The worker starts on the Sales-off env, so the prints land where it serves files.
	off := newSalesFixtureOn(f, nil)
	f.work(nil)
	invParams, rcParams := fmt.Sprintf(`{"id":%d}`, inv), fmt.Sprintf(`{"id":%d}`, rc)
	for _, c := range []struct{ path, template, params, number string }{
		{fmt.Sprintf("/api/sales/invoices/%d", inv), "sales.invoice", invParams, "HB-" + year + "-00001"},
		{fmt.Sprintf("/api/sales/receipts/%d", rc), "sales.receipt", rcParams, "PT-" + year + "-00001"},
	} {
		var d struct {
			AllowedActions []string `json:"allowed_actions"`
		}
		_ = json.Unmarshal(f.ok(off, "GET", c.path, "", 200), &d)
		if !slices.Equal(d.AllowedActions, []string{"print"}) {
			t.Errorf("%s with Sales off: %v", c.template, d.AllowedActions)
		}
		if pages := f.printed(off, c.template, c.params); !strings.Contains(pages[0], c.number) {
			t.Errorf("%s print with Sales off: %q", c.template, pages[0])
		}
	}
}

// A partner's roles are the customers and suppliers over it that the caller may view: the
// admin sees both, staff of A only the customer, staff of B none.
func TestPartnerRoles(t *testing.T) {
	f := newSalesFixture(t, []string{"sales", "purchase"})
	var c struct {
		PartnerID int64 `json:"partner_id"`
	}
	if err := json.Unmarshal(f.ok(f.staffA, "GET", fmt.Sprintf("/api/sales/customers/%d", f.customer), "", 200), &c); err != nil {
		t.Fatal(err)
	}
	supplier := f.id(f.admin, "/api/purchase/suppliers", fmt.Sprintf(`{"code":"NCC1","partner_id":%d,"payment_terms":null,"org_unit_id":%d,"active":false}`, c.PartnerID, f.a))
	path := fmt.Sprintf("/api/partners/%d/roles", c.PartnerID)
	type role struct {
		Type        string `json:"type"`
		ID          int64  `json:"id"`
		Code        string `json:"code"`
		OrgUnitName string `json:"org_unit_name"`
		Active      bool   `json:"active"`
	}
	roles := func(cl *client) []role {
		t.Helper()
		var l struct{ Items []role }
		if err := json.Unmarshal(f.ok(cl, "GET", path, "", 200), &l); err != nil {
			t.Fatal(err)
		}
		return l.Items
	}
	want := []role{
		{Type: "purchase.supplier", ID: supplier, Code: "NCC1", OrgUnitName: "Kinh doanh A", Active: false},
		{Type: "sales.customer", ID: f.customer, Code: "KH1", OrgUnitName: "Kinh doanh A", Active: true},
	}
	if got := roles(f.admin); !slices.Equal(got, want) {
		t.Errorf("admin: got %+v, want %+v", got, want)
	}
	if got := roles(f.staffA); !slices.Equal(got, want[1:]) {
		t.Errorf("staff A: got %+v, want %+v", got, want[1:])
	}
	if got := roles(f.staffB); len(got) != 0 {
		t.Errorf("staff B: got %+v, want none", got)
	}
	wantCode(t, f.staffA.do("GET", "/api/partners/999999/roles", ""), 404, "not_found")
}

// An item's page: read and patched at its version through the API, and its stock with what the
// posted orders hold, handed in by Sales.
func TestItemPageAPI(t *testing.T) {
	f := newSalesFixture(t, []string{"sales"})
	path := fmt.Sprintf("/api/items/%d", f.item)
	var it struct {
		Version        int32
		Tracking       string
		AllowedActions []string `json:"allowed_actions"`
	}
	if err := json.Unmarshal(f.ok(f.catalog, "GET", path, "", 200), &it); err != nil || it.Version != 1 || !slices.Contains(it.AllowedActions, "edit") {
		t.Fatalf("read %+v %v", it, err)
	}
	// The quotation's pens are counted once the item is kept in stock.
	if err := json.Unmarshal(f.ok(f.catalog, "PATCH", path, `{"version":1,"tracking":"quantity"}`, 200), &it); err != nil || it.Version != 2 || it.Tracking != "quantity" {
		t.Fatalf("patch %+v %v", it, err)
	}
	wantCode(t, f.catalog.do("PATCH", path, `{"version":1,"name":"X"}`), 409, "version_conflict")
	wantCode(t, f.catalog.do("PATCH", path, `{"version":2,"name":null}`), 422, "invalid_request")

	f.moveQuote("posted")
	var o struct{ ID int64 }
	_ = json.Unmarshal(f.ok(f.staffA, "POST", fmt.Sprintf("/api/sales/quotes/%d/order", f.quote), "", 200), &o)
	f.move("sales.order", "orders", o.ID, "posted")
	var s struct {
		OnHand    string `json:"on_hand"`
		Committed string
		Available string
	}
	if err := json.Unmarshal(f.ok(f.admin, "GET", fmt.Sprintf("/api/stock/items/%d", f.item), "", 200), &s); err != nil ||
		s.OnHand != "0.000" || s.Committed != "12.000" || s.Available != "-12.000" {
		t.Fatalf("stock %+v %v", s, err)
	}
	wantCode(t, f.staffA.do("GET", fmt.Sprintf("/api/stock/items/%d", f.item), ""), 403, "forbidden")
}
