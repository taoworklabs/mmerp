package printing

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	pdfread "github.com/ledongthuc/pdf"

	"github.com/taoworklabs/mmerp/internal/core/audit"
	"github.com/taoworklabs/mmerp/internal/core/dataio"
	"github.com/taoworklabs/mmerp/internal/core/iam"
	"github.com/taoworklabs/mmerp/internal/core/numbering"
	"github.com/taoworklabs/mmerp/internal/core/record"
	"github.com/taoworklabs/mmerp/internal/core/setting"
	"github.com/taoworklabs/mmerp/internal/platform"
	"github.com/taoworklabs/mmerp/internal/platform/pgtest"
)

func must[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

type harness struct {
	pool  platform.Conn
	ids   *iam.Service
	rec   *record.Service
	prn   *Service
	admin context.Context
	// a draft of the printable type test.doc
	doc record.Doc
}

// setup prints the document type test.doc, which the administrator may do anything with, from data.
func setup(t *testing.T, data func(context.Context, int64) ([]Part, error), layout Layout) harness {
	t.Helper()
	pool := pgtest.New(t)
	ctx := platform.WithKeyring(platform.WithProducts(platform.WithDB(t.Context(), pool), []string{"test"}), pgtest.Keyring())
	ids := iam.NewService(iam.Deps{Setting: setting.NewService(), Audit: audit.NewService()})
	rec := record.NewService(record.Deps{IAM: ids, Numbering: numbering.NewService(numbering.Deps{}), Audit: audit.NewService()})
	ids.SetTreeHook(rec)
	ids.RegisterRoles("test", map[string][]string{"member": {"test.all"}})
	rec.Register(record.Type{Code: "test.doc", Product: "test", Kind: record.Document, NumberPrefix: "T",
		Perms:    record.Perms{View: "test.all", Edit: "test.all", ViewFiles: "test.all", Attach: "test.all"},
		OnDelete: func(context.Context, int64) error { return nil }})
	prn := NewService(Deps{Record: rec, Audit: audit.NewService(), IAM: ids,
		DataIO: dataio.NewService(dataio.Deps{IAM: ids, Audit: audit.NewService(), Record: rec})})
	prn.Register(Template{Code: "test.doc", DocType: "test.doc", Data: data, Layouts: []Layout{layout}})
	admin := platform.WithActor(ctx, must[int64](t)(ids.CreateAdmin(ctx, "admin", "Admin", "long enough")))
	c := must[int64](t)(ids.CreateOrgUnit(admin, iam.OrgUnitInput{Kind: "company", Name: "C"}))
	d := must[record.Doc](t)(rec.Create(admin, "test.doc", record.Header{Date: "2026-03-10", OrgUnitID: c}))
	return harness{pool: pool, ids: ids, rec: rec, prn: prn, admin: admin, doc: d}
}

// Posting a printable document freezes its print data in the same transaction: if
// freezing fails, the document stays a draft.
func TestPostingFreezesThePrint(t *testing.T) {
	broken := errors.New("data broken")
	fail := true
	h := setup(t, func(context.Context, int64) ([]Part, error) {
		if fail {
			return nil, broken
		}
		return []Part{{Key: 7, Data: json.RawMessage(`{"amount":12345678}`)}}, nil
	}, func(*Page, json.RawMessage) error { return nil })
	snapshots := func() (n int) {
		t.Helper()
		if err := h.pool.QueryRow(h.admin, `SELECT count(*) FROM printing.snapshots WHERE doc_id = $1`, h.doc.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	if _, err := h.rec.Transition(h.admin, h.doc.Ref, h.doc.Version, record.Posted); !errors.Is(err, broken) {
		t.Fatalf("post with broken data: %v", err)
	}
	if got := must[record.Doc](t)(h.rec.Get(h.admin, h.doc.Ref)); got.Status != record.Draft || snapshots() != 0 {
		t.Fatalf("after a failed freeze: %s, %d snapshots", got.Status, snapshots())
	}

	fail = false
	if _, err := h.rec.Transition(h.admin, h.doc.Ref, h.doc.Version, record.Posted); err != nil {
		t.Fatal(err)
	}
	if snapshots() != 1 {
		t.Fatal("no snapshot")
	}
	// Encrypted: the amount is not stored in clear.
	var leaked bool
	if err := h.pool.QueryRow(h.admin, `SELECT position('12345678' IN encode(data, 'escape')) > 0 FROM printing.snapshots WHERE doc_id = $1`, h.doc.ID).Scan(&leaked); err != nil || leaked {
		t.Fatalf("snapshot in clear: %v %v", leaked, err)
	}
}

// A payroll's worth of payslips prints into one PDF, a page each.
func TestPrintManyParts(t *testing.T) {
	const n = 3000
	h := setup(t, func(context.Context, int64) ([]Part, error) {
		parts := make([]Part, n)
		for i := range parts {
			parts[i] = Part{Key: int64(i + 1), Data: json.RawMessage(fmt.Sprintf(`{"name":"Nhân viên %d","net":%d}`, i+1, 15_000_000+i))}
		}
		return parts, nil
	}, func(p *Page, raw json.RawMessage) error {
		var d struct {
			Name string
			Net  int64
		}
		if err := json.Unmarshal(raw, &d); err != nil {
			return err
		}
		p.Title("PHIẾU LƯƠNG")
		p.Field("Họ và tên", d.Name)
		p.Table([]Column{{Title: "Khoản", Share: 0.7}, {Title: "Số tiền", Share: 0.3, Right: true}}, [][]string{{"Thực lĩnh", p.Money(d.Net)}}, true)
		return nil
	})
	f, err := h.prn.render(h.admin, h.prn.templates["test.doc"], json.RawMessage(fmt.Sprintf(`{"id":%d}`, h.doc.ID)))
	if err != nil {
		t.Fatal(err)
	}
	r, err := pdfread.NewReader(bytes.NewReader(f.Body), int64(len(f.Body)))
	if err != nil || r.NumPage() != n {
		t.Fatalf("pages: %v %v", r.NumPage(), err)
	}
}

// A legal entity prints its legal name, or its name when it has none.
func TestLegalEntity(t *testing.T) {
	var shown LegalEntity
	h := setup(t, func(context.Context, int64) ([]Part, error) {
		b, err := json.Marshal(shown)
		return []Part{{Data: b}}, err
	}, func(p *Page, raw json.RawMessage) error {
		var le LegalEntity
		if err := json.Unmarshal(raw, &le); err != nil {
			return err
		}
		p.LegalEntity("Seller", "Name", le)
		return nil
	})
	ids := iam.NewService(iam.Deps{Setting: setting.NewService(), Audit: audit.NewService()})
	tax, legal, addr := "0101234567", "Công ty TNHH Một", "1 Tràng Tiền"
	one := must[int64](t)(ids.CreateOrgUnit(h.admin, iam.OrgUnitInput{Kind: "company", Name: "Một", TaxCode: &tax, LegalName: &legal, Address: &addr}))
	two := must[int64](t)(ids.CreateOrgUnit(h.admin, iam.OrgUnitInput{Kind: "company", Name: "Hai"}))

	if le := must[LegalEntity](t)(h.prn.LegalEntity(h.admin, one)); le.Name != legal || *le.TaxCode != tax || *le.Address != addr {
		t.Fatalf("with legal fields: %+v", le)
	}
	shown = must[LegalEntity](t)(h.prn.LegalEntity(h.admin, two))
	if shown.Name != "Hai" || shown.TaxCode != nil || shown.Address != nil {
		t.Fatalf("name only: %+v", shown)
	}
	if _, err := h.prn.render(h.admin, h.prn.templates["test.doc"], json.RawMessage(fmt.Sprintf(`{"id":%d}`, h.doc.ID))); err != nil {
		t.Fatal(err)
	}
}

// One without rights on a posted record prints exactly the one part it owns; anything else
// fails as for a record it cannot see.
func TestOwnPartPrint(t *testing.T) {
	h := setup(t, func(context.Context, int64) ([]Part, error) {
		return []Part{{Key: 7, Data: json.RawMessage(`{}`)}, {Key: 8, Data: json.RawMessage(`{}`)}}, nil
	}, func(p *Page, _ json.RawMessage) error {
		p.Title("PHIẾU LƯƠNG")
		return nil
	})
	stranger := platform.WithActor(h.admin, must[int64](t)(h.ids.CreateUser(h.admin, "stranger", "Stranger", "long enough")))
	plain := h.prn.templates["test.doc"]
	owned := plain
	owned.Owner = func(context.Context, int64) ([]int64, error) { return []int64{6, 7}, nil }
	nobody := plain
	nobody.Owner = func(context.Context, int64) ([]int64, error) { return nil, nil }
	raw := func(parts string) json.RawMessage {
		return json.RawMessage(fmt.Sprintf(`{"id":%d%s}`, h.doc.ID, parts))
	}
	refused := func(name string, tpl Template, in json.RawMessage) {
		t.Helper()
		if _, err := h.prn.check(stranger, tpl, in); !errors.Is(err, platform.ErrNotFound) {
			t.Fatalf("%s: check %v", name, err)
		}
		if _, err := h.prn.render(stranger, tpl, in); !errors.Is(err, platform.ErrNotFound) {
			t.Fatalf("%s: render %v", name, err)
		}
	}

	refused("draft", owned, raw(`,"parts":[7]`))
	if _, err := h.rec.Transition(h.admin, h.doc.Ref, h.doc.Version, record.Posted); err != nil {
		t.Fatal(err)
	}
	refused("no owner", plain, raw(`,"parts":[7]`))
	refused("owns none", nobody, raw(`,"parts":[0]`))
	refused("another part", owned, raw(`,"parts":[8]`))
	refused("no parts", owned, raw(`,"parts":[]`))
	refused("all parts", owned, raw(``))
	refused("more parts", owned, raw(`,"parts":[7,8]`))

	if _, err := h.prn.check(stranger, owned, raw(`,"parts":[7]`)); err != nil {
		t.Fatal(err)
	}
	f, err := h.prn.render(stranger, owned, raw(`,"parts":[7]`))
	if err != nil {
		t.Fatal(err)
	}
	if r, err := pdfread.NewReader(bytes.NewReader(f.Body), int64(len(f.Body))); err != nil || r.NumPage() != 1 {
		t.Fatalf("own part: %v", err)
	}
	var n int
	actor, _ := platform.ActorFrom(stranger)
	if err := h.pool.QueryRow(h.admin, `SELECT count(*) FROM audit.log WHERE action = 'printing.printed' AND doc_id = $1
		AND actor_id = $2 AND data->'parts' = '[7]'::jsonb`, h.doc.ID, actor).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audited %d: %v", n, err)
	}
}

// Wherever the text above ends, both parties and the space they sign in stay on one page.
func TestSignaturesStayTogether(t *testing.T) {
	for lines := range 60 {
		p := must[*Page](t)(newPage("vi", "", nil))
		p.next()
		for range lines {
			p.Text("Dòng")
		}
		p.Signatures("EMPLOYEE", "COMPANY")
		if p.y > pageH-margin {
			t.Fatalf("after %d lines the space to sign ends at %.0f, below the margin", lines, p.y)
		}
		b := must[[]byte](t)(p.bytes())
		r := must[*pdfread.Reader](t)(pdfread.NewReader(bytes.NewReader(b), int64(len(b))))
		last := must[string](t)(r.Page(r.NumPage()).GetPlainText(nil))
		if !strings.Contains(last, "EMPLOYEE") || !strings.Contains(last, "COMPANY") {
			t.Fatalf("after %d lines the last page reads %q", lines, last)
		}
	}
}
